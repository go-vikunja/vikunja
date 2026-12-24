// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"maps"
	"slices"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// BulkTaskBucketMove moves all tasks of a bulk update into one bucket.
type BulkTaskBucketMove struct {
	BucketID    int64 `json:"bucket_id" doc:"The bucket to move the tasks into. It must be in a kanban view with manual buckets, whose project the user can write to. Every task must be listed in that view."`
	AfterTaskID int64 `json:"after_task_id,omitempty" doc:"The task of that bucket the moved tasks are placed after. It cannot be one of the moved tasks. Omit it or send 0 to place them at the top."`
}

func (bt *BulkTaskUpdate) validateBucketMove() error {
	if len(bt.Fields) > 0 || !bt.LabelChanges.empty() {
		return ErrInvalidData{Message: "A bucket move cannot be combined with fields or label changes."}
	}
	if after := bt.BucketMove.AfterTaskID; after != 0 && slices.Contains(bt.TaskIDs, after) {
		return ErrInvalidData{Message: "Tasks cannot be moved after one of the moved tasks."}
	}
	return nil
}

func (move *BulkTaskBucketMove) canMove(s *xorm.Session, a web.Auth, taskIDs []int64) (bool, error) {
	bucket, view, err := getBucketAndView(s, move.BucketID)
	if err != nil {
		return false, err
	}
	can, err := canWriteBucketProject(s, view.ProjectID, a)
	if err != nil || !can {
		return false, err
	}
	if err := checkBucketInManualKanbanView(bucket, view); err != nil {
		return false, err
	}
	tasks, err := GetTasksSimpleByIDs(s, taskIDs)
	if err != nil {
		return false, err
	}
	return tasksFitView(s, a, view, tasks)
}

func (bt *BulkTaskUpdate) moveToBucket(s *xorm.Session, a web.Auth) error {
	if err := bt.validateBucketMove(); err != nil {
		return err
	}
	bucket, view, tasks, err := bt.lockBucketMove(s, a)
	if err != nil {
		return err
	}

	taskMap := make(map[int64]*Task, len(tasks))
	for _, task := range tasks {
		taskMap[task.ID] = task
	}
	if err := addMoreInfoToTasks(s, taskMap, a, nil, nil); err != nil {
		return err
	}

	current, err := bucketsInView(s, view.ID, bt.TaskIDs)
	if err != nil {
		return err
	}
	plan, err := planBucketMove(s, view, bucket, tasks, current)
	if err != nil {
		return err
	}
	if _, err := checkBatchBucketLimit(s, a, bucket, view, plan.entering); err != nil {
		return err
	}
	positions, err := positionsInBucket(s, a, view, bucket.ID, bt.BucketMove.AfterTaskID, plan.landing)
	if err != nil {
		return err
	}
	if err := plan.save(s, view, positions); err != nil {
		return err
	}
	if err := setPositionsInView(s, view.ID, taskMap); err != nil {
		return err
	}

	doer := doerFromAuth(s, a)
	for _, task := range plan.changed {
		events.DispatchOnCommit(s, &TaskUpdatedEvent{Task: task, Doer: doer})
	}

	if bt.Values == nil {
		bt.Values = &Task{}
	}
	bt.Tasks = tasks
	return nil
}

// lockBucketMove returns each task once, in request order.
func (bt *BulkTaskUpdate) lockBucketMove(s *xorm.Session, a web.Auth) (bucket *Bucket, view *ProjectView, tasks []*Task, err error) {
	_, view, err = getBucketAndView(s, bt.BucketMove.BucketID)
	if err != nil {
		return nil, nil, nil, err
	}
	locked, _, err := lockViewsAndTasksForWrite(s, a, bt.TaskIDs, view.ProjectID)
	if err != nil {
		return nil, nil, nil, err
	}

	// Everything read before the locks may have changed since.
	bucket, view, err = getBucketAndView(s, bt.BucketMove.BucketID)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := checkBucketInManualKanbanView(bucket, view); err != nil {
		return nil, nil, nil, err
	}
	tasks = make([]*Task, 0, len(locked))
	for _, id := range bt.TaskIDs {
		if task, pending := locked[id]; pending {
			delete(locked, id)
			tasks = append(tasks, &task)
		}
	}
	fits, err := tasksFitView(s, a, view, tasks)
	if err != nil {
		return nil, nil, nil, err
	}
	if !fits {
		return nil, nil, nil, ErrGenericForbidden{}
	}
	return bucket, view, tasks, nil
}

type bucketMovePlan struct {
	// landing are the tasks which end up in the target bucket, entering those of them which are new to it.
	landing     []*Task
	entering    []*Task
	doneChanged []*Task
	// changed are the tasks whose bucket or done state changes.
	changed     []*Task
	taskBuckets []*TaskBucket
}

// planBucketMove writes nothing, it sets the bucket and done state on the tasks only.
func planBucketMove(s *xorm.Session, view *ProjectView, bucket *Bucket, tasks []*Task, current map[int64]int64) (*bucketMovePlan, error) {
	plan := &bucketMovePlan{}
	for _, task := range tasks {
		from := current[task.ID]
		task.BucketID = bucket.ID
		if from == bucket.ID {
			plan.landing = append(plan.landing, task)
			continue
		}

		to, doneChanged, err := task.applyDoneBucketRules(s, view, from, bucket.ID)
		if err != nil {
			return nil, err
		}
		task.BucketID = to
		if to == bucket.ID {
			plan.landing = append(plan.landing, task)
			plan.entering = append(plan.entering, task)
		}
		if to != from {
			plan.taskBuckets = append(plan.taskBuckets, &TaskBucket{
				TaskID:        task.ID,
				ProjectViewID: view.ID,
				BucketID:      to,
			})
		}
		if doneChanged {
			plan.doneChanged = append(plan.doneChanged, task)
		}
		if doneChanged || to != from {
			plan.changed = append(plan.changed, task)
		}
	}
	return plan, nil
}

func (plan *bucketMovePlan) save(s *xorm.Session, view *ProjectView, positions []*TaskPosition) error {
	done := make([]*Task, 0, len(plan.doneChanged))
	for _, task := range plan.doneChanged {
		if err := task.saveDoneChange(s); err != nil {
			return err
		}
		if task.Done {
			done = append(done, task)
		}
	}
	if err := moveToOtherDoneBuckets(s, view, done); err != nil {
		return err
	}
	if err := upsertTaskBuckets(s, plan.taskBuckets); err != nil {
		return err
	}
	return bulkInsertTaskPositions(s, positions, true)
}

func bucketsInView(s *xorm.Session, viewID int64, taskIDs []int64) (map[int64]int64, error) {
	buckets := make(map[int64]int64, len(taskIDs))
	for batch := range slices.Chunk(taskIDs, idChunkSize) {
		rows := []*TaskBucket{}
		err := s.Where("project_view_id = ?", viewID).In("task_id", batch).Find(&rows)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			buckets[row.TaskID] = row.BucketID
		}
	}
	return buckets, nil
}

func setPositionsInView(s *xorm.Session, viewID int64, tasks map[int64]*Task) error {
	for batch := range slices.Chunk(slices.Collect(maps.Keys(tasks)), idChunkSize) {
		rows := []*TaskPosition{}
		err := s.Where("project_view_id = ?", viewID).In("task_id", batch).Find(&rows)
		if err != nil {
			return err
		}
		for _, row := range rows {
			tasks[row.TaskID].Position = row.Position
		}
	}
	return nil
}

// positionsInBucket needs the lock on the view, as it depends on the neighbours.
func positionsInBucket(s *xorm.Session, a web.Auth, view *ProjectView, bucketID, afterTaskID int64, tasks []*Task) ([]*TaskPosition, error) {
	g := &bucketGap{
		view:        view,
		bucketID:    bucketID,
		afterTaskID: afterTaskID,
		moved:       make(map[int64]bool, len(tasks)),
	}
	for _, task := range tasks {
		g.moved[task.ID] = true
	}

	unpositioned, err := g.bucketTasks(s, "LEFT").And("task_positions.task_id IS NULL").Exist()
	if err != nil {
		return nil, err
	}
	if unpositioned {
		if err := addMissingPositions(s, a, view); err != nil {
			return nil, err
		}
	}

	values, err := g.spread(s)
	if IsErrNeedsFullRecalculation(err) {
		if err := RecalculateTaskPositions(s, view, a); err != nil {
			return nil, err
		}
		values, err = g.spread(s)
	}
	if err != nil {
		return nil, err
	}

	positions := make([]*TaskPosition, 0, len(tasks))
	for i, task := range tasks {
		positions = append(positions, &TaskPosition{
			TaskID:        task.ID,
			ProjectViewID: view.ID,
			Position:      values[i],
		})
	}
	return positions, nil
}

// addMissingPositions keeps the order the board shows.
func addMissingPositions(s *xorm.Session, a web.Auth, view *ProjectView) error {
	if view.ProjectID > 0 {
		return RecalculateTaskPositions(s, view, a)
	}
	// Reading a filter's view adds them. Tasks which stopped matching never get one, so recalculating would repeat on every move.
	tc := &TaskCollection{
		ProjectID:      view.ProjectID,
		ProjectViewID:  view.ID,
		forceFlatTasks: true,
	}
	_, _, _, err := tc.ReadAll(s, a, "", 1, 1)
	return err
}

// bucketGap is the place in a bucket the moved tasks go to.
type bucketGap struct {
	view        *ProjectView
	bucketID    int64
	afterTaskID int64
	moved       map[int64]bool
}

func (g *bucketGap) bucketTasks(s *xorm.Session, positionJoin string) *xorm.Session {
	return s.Table("task_buckets").
		Join("INNER", "tasks", "tasks.id = task_buckets.task_id").
		Join(positionJoin, "task_positions", "task_positions.task_id = task_buckets.task_id AND task_positions.project_view_id = task_buckets.project_view_id").
		Where("task_buckets.project_view_id = ? AND task_buckets.bucket_id = ?", g.view.ID, g.bucketID).
		And(taskNotDeletedCond("tasks"))
}

// spread returns one free position per moved task, or ErrNeedsFullRecalculation if the gap is too small.
func (g *bucketGap) spread(s *xorm.Session) ([]float64, error) {
	after := &TaskPosition{}
	if g.afterTaskID != 0 {
		exists, err := g.bucketTasks(s, "INNER").
			And("task_buckets.task_id = ?", g.afterTaskID).
			Select("task_positions.*").
			Get(after)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrInvalidData{Message: "The task to move the tasks after is not in the bucket."}
		}
	}
	if len(g.moved) == 0 {
		return nil, nil
	}

	following := g.bucketTasks(s, "INNER")
	if g.afterTaskID != 0 {
		following.And("(task_positions.position > ? OR (task_positions.position = ? AND task_positions.task_id > ?))",
			after.Position, after.Position, after.TaskID)
	}
	values, err := g.spreadUpToNext(following, after.Position)
	if err != nil {
		return nil, err
	}

	taken, err := g.taken(s, values)
	if err != nil || !taken {
		return values, err
	}
	// Buckets share the positions of the view, but nothing is taken before the view's next task.
	return g.spreadUpToNext(s.Table("task_positions").
		Where("task_positions.project_view_id = ? AND task_positions.position > ?", g.view.ID, after.Position), after.Position)
}

func (g *bucketGap) spreadUpToNext(following *xorm.Session, lower float64) ([]float64, error) {
	rows := []*TaskPosition{}
	err := following.
		Select("task_positions.*").
		OrderBy("task_positions.position ASC, task_positions.task_id ASC").
		// Skipping moved tasks here instead of in SQL avoids binding up to 1000 ids.
		Limit(len(g.moved) + 1).
		Find(&rows)
	if err != nil {
		return nil, err
	}

	step := calculateDefaultPosition(1, 0)
	if next := slices.IndexFunc(rows, func(tp *TaskPosition) bool { return !g.moved[tp.TaskID] }); next >= 0 {
		step = (rows[next].Position - lower) / float64(len(g.moved)+1)
	}
	if step < MinPositionSpacing {
		return nil, &ErrNeedsFullRecalculation{ProjectViewID: g.view.ID}
	}

	values := make([]float64, 0, len(g.moved))
	for i := range len(g.moved) {
		values = append(values, lower+step*float64(i+1))
	}
	return values, nil
}

func (g *bucketGap) taken(s *xorm.Session, values []float64) (bool, error) {
	for batch := range slices.Chunk(values, idChunkSize) {
		rows := []*TaskPosition{}
		err := s.Where("project_view_id = ?", g.view.ID).In("position", batch).Find(&rows)
		if err != nil {
			return false, err
		}
		if slices.ContainsFunc(rows, func(tp *TaskPosition) bool { return !g.moved[tp.TaskID] }) {
			return true, nil
		}
	}
	return false, nil
}
