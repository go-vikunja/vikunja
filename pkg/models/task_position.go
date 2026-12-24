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
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"xorm.io/builder"
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
)

// MinPositionSpacing is the smallest gap we allow between positions.
const MinPositionSpacing = 0.01

type TaskPosition struct {
	// The ID of the task this position is for
	TaskID int64 `xorm:"bigint not null index unique(task_view)" json:"task_id" param:"task" readOnly:"true" doc:"The numeric id of the task this position belongs to. Taken from the URL; ignored in the request body."`
	// The project view this task is related to
	ProjectViewID int64 `xorm:"bigint not null index unique(task_view) index(view_position)" json:"project_view_id" doc:"The id of the project view this position applies to. Positions are stored per view, so the same task has an independent position in each of its project's views. A view of an ancestor project (except kanban) is accepted too, for tasks listed there through include_subprojects."`
	// The position of the task - any task project can be sorted as usual by this parameter.
	// When accessing tasks via kanban buckets, this is primarily used to sort them based on a range
	// We're using a float64 here to make it possible to put any task within any two other tasks (by changing the number).
	// You would calculate the new position between two tasks with something like task3.position = (task2.position - task1.position) / 2.
	// A 64-Bit float leaves plenty of room to initially give tasks a position with 2^16 difference to the previous task
	// which also leaves a lot of room for rearranging and sorting later.
	// Positions are always saved per view. They will automatically be set if you request the tasks through a view
	// endpoint, otherwise they will always be 0. To update them, take a look at the Task Position endpoint.
	Position float64 `xorm:"double not null index(view_position)" json:"position" doc:"The task's sort position within the view, as a float so a task can be placed between any two others. To drop a task between two neighbours, set this to their midpoint. Values below the minimum spacing trigger a server-side recalculation of all positions in the view, so the stored value may differ from what you sent."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

func (tp *TaskPosition) TableName() string {
	return "task_positions"
}

func (tp *TaskPosition) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	t := &Task{ID: tp.TaskID}
	can, err := t.CanUpdate(s, a)
	if err != nil {
		return false, err
	}
	if !can {
		return false, nil
	}

	view, err := GetProjectViewByID(s, tp.ProjectViewID)
	if err != nil {
		return false, err
	}

	fits, err := taskFitsView(s, a, view, tp.TaskID)
	if err != nil || !fits {
		return false, err
	}
	canRead, _, err := view.CanRead(s, a)
	if err != nil {
		return false, err
	}
	return canRead, nil
}

func lockTaskInView(s *xorm.Session, a web.Auth, view *ProjectView, taskID int64) error {
	if _, err := lockTaskForWrite(s, a, taskID); err != nil {
		return err
	}
	fits, err := taskFitsView(s, a, view, taskID)
	if err != nil {
		return err
	}
	if !fits {
		return ErrGenericForbidden{}
	}
	return nil
}

func taskFitsView(s *xorm.Session, a web.Auth, view *ProjectView, taskID int64) (bool, error) {
	task, err := GetTaskByIDSimple(s, taskID)
	if err != nil {
		return false, err
	}
	return tasksFitView(s, a, view, []*Task{&task})
}

func tasksFitView(s *xorm.Session, a web.Auth, view *ProjectView, tasks []*Task) (bool, error) {
	if filterID := GetSavedFilterIDFromProjectID(view.ProjectID); filterID > 0 {
		return tasksMatchSavedFilterView(s, a, view, filterID, tasks)
	}

	checked := map[int64]bool{view.ProjectID: true}
	for _, task := range tasks {
		if checked[task.ProjectID] {
			continue
		}
		checked[task.ProjectID] = true

		// include_subprojects lists descendants' tasks in the parent's views, except kanban,
		// where they have no bucket.
		if view.ViewKind == ProjectViewKindKanban {
			return false, nil
		}
		isDescendant, err := s.Exist(&ProjectAncestor{AncestorID: view.ProjectID, ProjectID: task.ProjectID})
		if err != nil || !isDescendant {
			return false, err
		}
	}
	return true, nil
}

// Reuse fetch matching so relative dates use the saved filter owner's timezone.
func tasksMatchSavedFilterView(s *xorm.Session, a web.Auth, view *ProjectView, filterID int64, tasks []*Task) (bool, error) {
	sf := &SavedFilter{ID: filterID}
	canRead, _, err := sf.CanRead(s, a)
	if err != nil {
		return false, err
	}
	if !canRead {
		return false, nil
	}

	filter, err := GetSavedFilterSimpleByID(s, filterID)
	if err != nil {
		return false, err
	}

	accessByProject, _, err := getProjectAccessForTasks(s, tasks)
	if err != nil {
		return false, err
	}

	owner, err := user.GetUserByID(s, filter.OwnerID)
	if err != nil {
		return false, err
	}

	matched, err := matchTasksToViewsOfFilter(s, tasks, filter, []*ProjectView{view}, accessByProject, owner.Timezone)
	if err != nil {
		return false, err
	}
	for _, task := range tasks {
		if _, matches := matched[task.ID]; !matches {
			return false, nil
		}
	}
	return true, nil
}

func (tp *TaskPosition) refresh(s *xorm.Session) (err error) {
	updatedPosition := &TaskPosition{}
	_, err = s.Where("task_id = ? AND project_view_id = ?", tp.TaskID, tp.ProjectViewID).Get(updatedPosition)
	if err != nil {
		return err
	}

	tp.Position = updatedPosition.Position
	return nil
}

// upsertTaskPosition atomically inserts or updates the position row for the
// given task and view. A separate exists-check followed by an insert races
// with concurrent requests doing the same and violates the unique index on
// (task_id, project_view_id).
func upsertTaskPosition(s *xorm.Session, tp *TaskPosition) (err error) {
	onConflict := "ON CONFLICT (task_id, project_view_id) DO UPDATE SET position = excluded.position"
	if db.Type() == schemas.MYSQL {
		onConflict = "ON DUPLICATE KEY UPDATE position = VALUES(position)"
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	table := s.Engine().TableName(tp, true)
	_, err = s.Exec(
		"INSERT INTO "+table+" (task_id, project_view_id, position) VALUES (?, ?, ?) "+onConflict,
		tp.TaskID, tp.ProjectViewID, tp.Position)
	return
}

// bulkInsertTaskPositions inserts position rows in batches, tolerating rows
// whose (task_id, project_view_id) pair already exists because a concurrent
// transaction created them in the meantime. The overwrite flag decides who
// wins such a conflict:
//
// Callers which only add rows for tasks that had none (saved filter healing,
// the task-created listener) pass false: if another transaction beat them to
// it, the existing row is the correct state — e.g. a position the user set
// via drag & drop in between — and the caller's value is stale, so the row is
// kept as is.
//
// The recalculation paths pass true: their values are authoritative and win
// over a row committed between the recalculation's delete and reinsert
// (invisible to the delete's snapshot under READ COMMITTED), which a plain
// insert would trip over on the unique index.
func bulkInsertTaskPositions(s *xorm.Session, positions []*TaskPosition, overwrite bool) (err error) {
	// Keep statements well below the parameter limits of all supported databases.
	const batchSize = 100

	var onConflict string
	switch {
	case db.Type() == schemas.MYSQL && overwrite:
		onConflict = "ON DUPLICATE KEY UPDATE position = VALUES(position)"
	case db.Type() == schemas.MYSQL:
		// The self-assignment is a no-op update which only ignores duplicate
		// keys, unlike INSERT IGNORE which would swallow unrelated errors too.
		onConflict = "ON DUPLICATE KEY UPDATE position = position"
	case overwrite:
		onConflict = "ON CONFLICT (task_id, project_view_id) DO UPDATE SET position = excluded.position"
	default:
		onConflict = "ON CONFLICT (task_id, project_view_id) DO NOTHING"
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	table := s.Engine().TableName(&TaskPosition{}, true)

	for start := 0; start < len(positions); start += batchSize {
		batch := positions[start:min(start+batchSize, len(positions))]

		placeholders := make([]string, 0, len(batch))
		args := make([]interface{}, 1, len(batch)*3+1)
		for _, p := range batch {
			placeholders = append(placeholders, "(?, ?, ?)")
			args = append(args, p.TaskID, p.ProjectViewID, p.Position)
		}

		args[0] = "INSERT INTO " + table + " (task_id, project_view_id, position) VALUES " + strings.Join(placeholders, ", ") + " " + onConflict

		_, err = s.Exec(args...)
		if err != nil {
			return err
		}
	}

	return nil
}

// lockPositionsForViewUpdate takes a row lock on the view, serializing
// concurrent transactions which rewrite the positions of the same view.
// Without it, two transactions can both delete the old position rows and then
// insert overlapping new ones, violating the unique index on
// (task_id, project_view_id). Every transaction writing positions of a view has
// to take this lock before its first write, see lockViewsForPositionUpdate.
// SQLite allows only a single writer at a time and does not support FOR UPDATE,
// so no explicit lock is needed there.
func lockPositionsForViewUpdate(s *xorm.Session, viewID int64) (err error) {
	if db.Type() == schemas.SQLITE {
		return nil
	}

	table := s.Engine().TableName(&ProjectView{}, true)
	_, err = s.Exec("SELECT id FROM "+table+" WHERE id = ? FOR UPDATE", viewID)
	return
}

// lockViewsForPositionUpdate takes the lock of lockPositionsForViewUpdate for a
// whole set of views, always by ascending view id. Every transaction writing
// task_positions must lock all views it touches up front and in this order —
// writing a row first and taking a view lock later inverts the order against a
// concurrent recalculation and deadlocks (Sentry API-CLOUD-48).
func lockViewsForPositionUpdate(s *xorm.Session, views []*ProjectView) (err error) {
	for _, id := range viewLockOrder(views) {
		err = lockPositionsForViewUpdate(s, id)
		if err != nil {
			return err
		}
	}

	return nil
}

// viewLockOrder returns the view ids to lock, ascending and deduplicated.
func viewLockOrder(views []*ProjectView) []int64 {
	ids := make([]int64, 0, len(views))
	for _, view := range views {
		ids = append(ids, view.ID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func lockProjectViewsForPositionUpdate(s *xorm.Session, projectIDs ...int64) (views []*ProjectView, err error) {
	seen := make(map[int64]bool, len(projectIDs))
	for _, projectID := range projectIDs {
		if seen[projectID] {
			continue
		}
		seen[projectID] = true

		projectViews, err := getViewsForProject(s, projectID)
		if err != nil {
			return nil, err
		}
		views = append(views, projectViews...)
	}

	return views, lockViewsForPositionUpdate(s, views)
}

// updateTaskPosition is the internal function that performs the task position update logic
// without dispatching events. This is used by moveTaskToDoneBuckets to avoid duplicate events.
func updateTaskPosition(s *xorm.Session, a web.Auth, tp *TaskPosition) (err error) {
	err = lockPositionsForViewUpdate(s, tp.ProjectViewID)
	if err != nil {
		return err
	}

	err = upsertTaskPosition(s, tp)
	if err != nil {
		return err
	}

	if tp.Position < MinPositionSpacing {
		view, err := GetProjectViewByID(s, tp.ProjectViewID)
		if err != nil {
			return err
		}
		err = RecalculateTaskPositions(s, view, a)
		if err != nil {
			return err
		}

		return tp.refresh(s)
	}

	// Check for and resolve position conflicts
	conflicts, err := findPositionConflicts(s, tp.ProjectViewID, tp.Position)
	if err != nil {
		return err
	}

	if len(conflicts) > 1 {
		err = resolveTaskPositionConflicts(s, tp.ProjectViewID, conflicts)
		if IsErrNeedsFullRecalculation(err) {
			err = recalculateTaskPositionsForRepair(s, &ProjectView{ID: tp.ProjectViewID})
		}
		if err != nil {
			return err
		}

		return tp.refresh(s)
	}

	return nil
}

// Update is the handler to update a task position
// @Summary Updates a task position
// @Description Updates a task position.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param id path int true "Task ID"
// @Param view body models.TaskPosition true "The task position with updated values you want to change."
// @Success 200 {object} models.TaskPosition "The updated task position."
// @Failure 400 {object} web.HTTPError "Invalid task position object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{id}/position [post]
func (tp *TaskPosition) Update(s *xorm.Session, a web.Auth) (err error) {
	view, err := GetProjectViewByID(s, tp.ProjectViewID)
	if err != nil {
		return err
	}
	if err = lockViewsForPositionUpdate(s, []*ProjectView{view}); err != nil {
		return err
	}
	if err = lockTaskInView(s, a, view, tp.TaskID); err != nil {
		return err
	}

	err = updateTaskPosition(s, a, tp)
	if err != nil {
		return err
	}

	return triggerTaskUpdatedEventForTaskID(s, a, tp.TaskID)
}

func RecalculateTaskPositions(s *xorm.Session, view *ProjectView, a web.Auth) (err error) {

	log.Debugf("Recalculating task positions for view %d", view.ID)

	err = lockPositionsForViewUpdate(s, view.ID)
	if err != nil {
		return err
	}

	opts := &taskSearchOptions{
		projectViewID: view.ID,
		sortby: []*sortParam{
			{
				projectViewID: view.ID,
				sortBy:        taskPropertyPosition,
				orderBy:       orderAscending,
			},
			{
				sortBy:  taskPropertyID,
				orderBy: orderAscending,
			},
		},
	}

	// Using the collection so that we get all tasks, even in cases where we're dealing with a saved filter underneath
	tc := &TaskCollection{
		ProjectID: view.ProjectID,
	}
	if view.ProjectID < -1 {
		tc.ProjectID = 0

		sf, err := GetSavedFilterSimpleByID(s, GetSavedFilterIDFromProjectID(view.ProjectID))
		if err != nil {
			return err
		}

		opts.filterIncludeNulls = sf.Filters.FilterIncludeNulls
		opts.filterTimezone = sf.Filters.FilterTimezone
		if opts.filterTimezone == "" {
			owner, err := user.GetUserByID(s, sf.OwnerID)
			if err != nil {
				return err
			}
			opts.filterTimezone = owner.Timezone
		}
		opts.filter = sf.Filters.Filter
		opts.parsedFilters, err = getTaskFiltersFromFilterString(opts.filter, opts.filterTimezone)
		if err != nil {
			return err
		}
	}

	projects, err := getRelevantProjectsFromCollection(s, a, tc)
	if err != nil {
		return err
	}
	if len(projects) == 0 {
		return nil
	}

	for _, p := range projects {
		opts.projectIDs = append(opts.projectIDs, p.ID)
	}

	if view.ProjectID > 0 && view.ViewKind != ProjectViewKindKanban {
		// Ignores access so the rows do not depend on who triggers the recalc.
		descendantIDs, err := subtreeIDs(s, view.ProjectID, builder.And(
			builder.Gt{"project_ancestors.depth": 0},
			builder.IsNull{"projects.deleted_at"},
		))
		if err != nil {
			return err
		}
		opts.projectIDs = append(opts.projectIDs, descendantIDs...)
	}

	dbSearcher := &dbTaskSearcher{
		s: s,
		a: a,
	}

	allTasks, _, err := dbSearcher.Search(opts)
	if err != nil {
		return
	}
	if len(allTasks) == 0 {
		return
	}

	maxPosition := math.Pow(2, 32)
	newPositions := make([]*TaskPosition, 0, len(allTasks))
	seenTasks := make(map[int64]bool, len(allTasks))

	for i, task := range allTasks {
		// The search can return a task more than once, but the unique index
		// on (task_id, project_view_id) allows only one row per task and view.
		if seenTasks[task.ID] {
			continue
		}
		seenTasks[task.ID] = true

		currentPosition := maxPosition / float64(len(allTasks)) * (float64(i + 1))

		newPositions = append(newPositions, &TaskPosition{
			TaskID:        task.ID,
			ProjectViewID: view.ID,
			Position:      currentPosition,
		})
	}

	_, err = s.
		Where("project_view_id = ?", view.ID).
		Delete(&TaskPosition{})
	if err != nil {
		return
	}

	err = bulkInsertTaskPositions(s, newPositions, true)
	if err != nil {
		return
	}

	log.Debugf("Inserted %d new positions for %d total tasks in view %d", len(newPositions), len(allTasks), view.ID)

	events.DispatchOnCommit(s, &TaskPositionsRecalculatedEvent{
		NewTaskPositions: newPositions,
	})
	return nil
}

func getPositionsForView(s *xorm.Session, view *ProjectView) (positions []*TaskPosition, err error) {
	positions = []*TaskPosition{}
	err = s.
		Where("project_view_id = ?", view.ID).
		Find(&positions)
	return
}

// AddPositionsToTasks fills Positions with each task's stored position in every
// view of its own project.
func AddPositionsToTasks(s *xorm.Session, tasks []*Task) error {
	taskMap := make(map[int64]*Task, len(tasks))
	ids := make([]int64, 0, len(tasks))
	for _, t := range tasks {
		if t == nil {
			continue
		}
		taskMap[t.ID] = t
		ids = append(ids, t.ID)
	}
	if len(ids) == 0 {
		return nil
	}
	positions := []*TaskPosition{}
	err := s.
		Select("task_positions.*").
		Join("INNER", "tasks", "tasks.id = task_positions.task_id").
		Join("INNER", "project_views", "project_views.id = task_positions.project_view_id AND project_views.project_id = tasks.project_id").
		In("task_positions.task_id", ids).
		Find(&positions)
	if err != nil {
		return err
	}
	for _, p := range positions {
		if t := taskMap[p.TaskID]; t != nil {
			t.Positions = append(t.Positions, p)
		}
	}
	return nil
}

// recalculateTaskPositionsForRepair recalculates positions for all tasks in a view
// without requiring auth. Used by CLI repair when localized repair fails.
// Unlike RecalculateTaskPositions, this only operates on tasks that already have
// positions in the view (doesn't discover new tasks).
func recalculateTaskPositionsForRepair(s *xorm.Session, view *ProjectView) error {
	log.Debugf("Recalculating task positions for view %d (repair mode)", view.ID)

	err := lockPositionsForViewUpdate(s, view.ID)
	if err != nil {
		return err
	}

	// Get all existing positions for this view, ordered by current position then task ID
	var existingPositions []*TaskPosition
	err = s.Where("project_view_id = ?", view.ID).
		OrderBy("position ASC, task_id ASC").
		Find(&existingPositions)
	if err != nil {
		return err
	}

	if len(existingPositions) == 0 {
		return nil
	}

	// Delete all existing positions
	_, err = s.Where("project_view_id = ?", view.ID).Delete(&TaskPosition{})
	if err != nil {
		return err
	}

	// Reassign evenly spaced positions
	maxPosition := math.Pow(2, 32)
	newPositions := make([]*TaskPosition, 0, len(existingPositions))

	for i, pos := range existingPositions {
		currentPosition := maxPosition / float64(len(existingPositions)) * float64(i+1)
		newPositions = append(newPositions, &TaskPosition{
			TaskID:        pos.TaskID,
			ProjectViewID: view.ID,
			Position:      currentPosition,
		})
	}

	err = bulkInsertTaskPositions(s, newPositions, true)
	if err != nil {
		return err
	}

	log.Debugf("Repair: inserted %d new positions for view %d", len(newPositions), view.ID)

	events.DispatchOnCommit(s, &TaskPositionsRecalculatedEvent{
		NewTaskPositions: newPositions,
	})
	return nil
}

func calculateNewPositionForTask(s *xorm.Session, a web.Auth, t *Task, view *ProjectView) (*TaskPosition, error) {
	positions, err := calculateNewPositionsForTasks(s, a, []*Task{t}, view)
	if err != nil {
		return nil, err
	}
	if len(positions) == 0 {
		// Unreachable: the batch returns one position per task.
		return nil, fmt.Errorf("no position calculated for task %d in view %d", t.ID, view.ID)
	}

	return positions[0], nil
}

// defaultPositionsForEmptyView derives positions from task indexes, falling back to payload order because indexes only collide-free within one project.
func defaultPositionsForEmptyView(tasks []*Task, viewID int64) []*TaskPosition {
	positions := make([]*TaskPosition, 0, len(tasks))
	seen := make(map[float64]bool, len(tasks))
	collides := false

	for _, t := range tasks {
		position := calculateDefaultPosition(t.Index, 0)
		if position == 0 || seen[position] {
			collides = true
		}
		seen[position] = true
		positions = append(positions, &TaskPosition{
			TaskID:        t.ID,
			ProjectViewID: viewID,
			Position:      position,
		})
	}

	if collides {
		for i, p := range positions {
			p.Position = calculateDefaultPosition(int64(i+1), 0)
		}
	}

	return positions
}

// calculateNewPositionsForTasks places a batch on top of one view, keeping explicit positions the migration importer seeds to preserve export order (#3297).
func calculateNewPositionsForTasks(s *xorm.Session, a web.Auth, tasks []*Task, view *ProjectView) ([]*TaskPosition, error) {
	positions := make([]*TaskPosition, 0, len(tasks))
	needDefault := make([]*Task, 0, len(tasks))
	for _, t := range tasks {
		if t.Position != 0 {
			positions = append(positions, &TaskPosition{
				TaskID:        t.ID,
				ProjectViewID: view.ID,
				Position:      calculateDefaultPosition(t.Index, t.Position),
			})
			continue
		}
		needDefault = append(needDefault, t)
	}

	if len(needDefault) == 0 {
		return positions, nil
	}

	lowestPosition := &TaskPosition{}
	exists, err := s.Where("project_view_id = ?", view.ID).
		OrderBy("position asc").
		Get(lowestPosition)
	if err != nil {
		return nil, err
	}

	if !exists {
		return append(positions, defaultPositionsForEmptyView(needDefault, view.ID)...), nil
	}

	step := lowestPosition.Position / float64(len(needDefault)+1)
	if step < MinPositionSpacing {
		// The recalculation persists positions for the batch's own rows too; drop only the ones it did not have before, so rows written earlier in this creation (moveTaskToDoneBuckets) survive.
		batchIDs := make([]int64, 0, len(tasks))
		for _, t := range tasks {
			batchIDs = append(batchIDs, t.ID)
		}

		preexisting := []*TaskPosition{}
		err = s.Where("project_view_id = ?", view.ID).In("task_id", batchIDs).Find(&preexisting)
		if err != nil {
			return nil, err
		}
		hadPosition := make(map[int64]bool, len(preexisting))
		for _, p := range preexisting {
			hadPosition[p.TaskID] = true
		}

		err = RecalculateTaskPositions(s, view, a)
		if err != nil {
			return nil, err
		}

		recalculated := make([]int64, 0, len(batchIDs))
		for _, id := range batchIDs {
			if !hadPosition[id] {
				recalculated = append(recalculated, id)
			}
		}
		if len(recalculated) > 0 {
			_, err = s.Where("project_view_id = ?", view.ID).In("task_id", recalculated).Delete(&TaskPosition{})
			if err != nil {
				return nil, err
			}
		}

		lowestPosition = &TaskPosition{}
		exists, err = s.Where("project_view_id = ?", view.ID).
			OrderBy("position asc").
			Get(lowestPosition)
		if err != nil {
			return nil, err
		}
		if !exists {
			return append(positions, defaultPositionsForEmptyView(needDefault, view.ID)...), nil
		}

		step = lowestPosition.Position / float64(len(needDefault)+1)
	}

	for i, t := range needDefault {
		positions = append(positions, &TaskPosition{
			TaskID:        t.ID,
			ProjectViewID: view.ID,
			Position:      step * float64(i+1),
		})
	}

	return positions, nil
}

type taskPositionKey struct {
	taskID int64
	viewID int64
}

// filterNewTaskPositions returns the positions whose (task_id, project_view_id)
// row does not exist yet, also deduplicating within the slice. Position creation
// during task creation can trigger a full recalculation (calculateNewPositionsForTasks
// or moveTaskToDoneBuckets) that already persists rows for the new task, so inserting
// the queued positions unconditionally would violate the unique index on
// (task_id, project_view_id).
func filterNewTaskPositions(s *xorm.Session, positions []*TaskPosition) ([]*TaskPosition, error) {
	if len(positions) == 0 {
		return positions, nil
	}

	taskIDs := make([]int64, 0, len(positions))
	seenTask := make(map[int64]bool, len(positions))
	for _, p := range positions {
		if seenTask[p.TaskID] {
			continue
		}
		seenTask[p.TaskID] = true
		taskIDs = append(taskIDs, p.TaskID)
	}

	// Fetch all existing rows for the involved tasks in one query so this stays
	// cheap when createTask runs in a loop (bulk import, project duplication).
	existing := []*TaskPosition{}
	err := s.In("task_id", taskIDs).Find(&existing)
	if err != nil {
		return nil, err
	}

	seen := make(map[taskPositionKey]bool, len(positions)+len(existing))
	for _, e := range existing {
		seen[taskPositionKey{taskID: e.TaskID, viewID: e.ProjectViewID}] = true
	}

	filtered := make([]*TaskPosition, 0, len(positions))
	for _, p := range positions {
		key := taskPositionKey{taskID: p.TaskID, viewID: p.ProjectViewID}
		if seen[key] {
			continue
		}
		seen[key] = true
		filtered = append(filtered, p)
	}
	return filtered, nil
}

// DeleteOrphanedTaskPositions removes task position records that reference
// tasks or project views that no longer exist.
// If dryRun is true, it counts the orphaned records without deleting them.
func DeleteOrphanedTaskPositions(s *xorm.Session, dryRun bool) (count int64, err error) {
	whereClause := "task_id not in (select id from tasks) OR project_view_id not in (select id from project_views)"

	if dryRun {
		return s.Where(whereClause).Count(&TaskPosition{})
	}

	return s.Where(whereClause).Delete(&TaskPosition{})
}

// ensureTaskPositionsForView creates position rows in view for all tasks of projects matching
// the filter which don't have one there yet. This must run before the fetch query: healing
// afterwards means the query sorts fresh matches last (NULL position) and they jump to the top
// on the next fetch once the position row exists.
func ensureTaskPositionsForView(s *xorm.Session, a web.Auth, projects []*Project, view *ProjectView, opts *taskSearchOptions) (err error) {
	if len(projects) == 0 {
		return nil
	}

	// Cloned: converting rewrites the field names in place, which would break the fetch query.
	filters := cloneTaskFilters(opts.parsedFilters)
	joinTaskBuckets := hasBucketIDInParsedFilter(filters)
	filterCond, err := convertFiltersToDBFilterCond(filters, opts.filterIncludeNulls)
	if err != nil {
		return err
	}

	projectIDs, _ := getProjectIDsFromProjects(projects)
	if len(projectIDs) == 0 {
		return nil
	}

	query := s.
		Select("tasks.*").
		Join("LEFT", "task_positions", "task_positions.task_id = tasks.id AND task_positions.project_view_id = ?", view.ID).
		Where(builder.And(builder.In("tasks.project_id", projectIDs), filterCond)).
		And("task_positions.task_id IS NULL")

	if joinTaskBuckets {
		query = query.Join("LEFT", "task_buckets", "task_buckets.task_id = tasks.id AND task_buckets.project_view_id = ?", view.ID)
	}

	tasks := []*Task{}
	// Ordering by id keeps position assignment deterministic when multiple tasks are healed at once.
	err = query.
		OrderBy("tasks.id ASC").
		Find(&tasks)
	if err != nil {
		sql, vals := query.LastSQL()
		return fmt.Errorf("could not fetch unpositioned tasks, error was '%w', sql: '%v', values: %v", err, sql, vals)
	}

	if len(tasks) == 0 {
		return nil
	}

	// Taken only once there is something to write so plain reads don't serialize.
	err = lockPositionsForViewUpdate(s, view.ID)
	if err != nil {
		return err
	}

	positions, err := calculateNewPositionsForTasks(s, a, tasks, view)
	if err != nil {
		return err
	}

	// A concurrent heal of the same view may have inserted rows already; those are as good as these.
	return bulkInsertTaskPositions(s, positions, false)
}

// findPositionConflicts returns all task positions that share the same position value
// within a given project view. Returns an empty slice if no conflicts exist.
func findPositionConflicts(s *xorm.Session, projectViewID int64, position float64) (conflicts []*TaskPosition, err error) {
	conflicts = []*TaskPosition{}
	err = s.
		Where("project_view_id = ? AND position = ?", projectViewID, position).
		Find(&conflicts)
	if err != nil {
		return nil, err
	}
	return conflicts, nil
}

// RepairResult contains the summary of a repair operation.
type RepairResult struct {
	ViewsScanned    int
	ViewsRepaired   int
	TasksAffected   int
	FullRecalcViews int      // Views that needed full recalculation
	Errors          []string // Views that couldn't be repaired
}

// RepairTaskPositions scans all project views for duplicate task positions
// and repairs them using localized conflict resolution or full recalculation.
// If dryRun is true, it reports what would be fixed without making changes.
func RepairTaskPositions(s *xorm.Session, dryRun bool) (*RepairResult, error) {
	result := &RepairResult{}

	// Get all task positions in a single query
	var allPositions []*TaskPosition
	err := s.OrderBy("project_view_id ASC, position ASC").Find(&allPositions)
	if err != nil {
		return nil, err
	}

	if len(allPositions) == 0 {
		return result, nil
	}

	// Group positions by view ID
	positionsByView := make(map[int64][]*TaskPosition)
	for _, pos := range allPositions {
		positionsByView[pos.ProjectViewID] = append(positionsByView[pos.ProjectViewID], pos)
	}

	viewIDs := []int64{}
	for viewID := range positionsByView {
		viewIDs = append(viewIDs, viewID)
	}

	viewsByID := make(map[int64]*ProjectView)
	err = s.In("id", viewIDs).Find(&viewsByID)
	if err != nil {
		return nil, err
	}

	slices.Sort(viewIDs)

	// Process each view
	for _, viewID := range viewIDs {
		positions := positionsByView[viewID]
		result.ViewsScanned++

		// Find duplicate positions within this view's positions
		duplicates := findDuplicatesInPositions(positions)
		if len(duplicates) == 0 {
			continue
		}

		if dryRun {
			// Count affected tasks without making changes
			for _, dup := range duplicates {
				result.TasksAffected += len(dup)
			}
			result.ViewsRepaired++
			log.Infof("[dry-run] Would repair %d position conflicts in view %d", len(duplicates), viewID)
			continue
		}

		view, has := viewsByID[viewID]
		if !has {
			continue
		}

		err = lockPositionsForViewUpdate(s, viewID)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("view %d: locking failed: %v", viewID, err))
			continue
		}

		viewRepaired := false
		for _, conflicts := range duplicates {
			result.TasksAffected += len(conflicts)

			err = resolveTaskPositionConflicts(s, viewID, conflicts)
			if IsErrNeedsFullRecalculation(err) {
				// Fall back to full recalculation for this view
				err = recalculateTaskPositionsForRepair(s, view)
				if err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("view %d: recalculation failed: %v", viewID, err))
					continue
				}
				result.FullRecalcViews++
				viewRepaired = true
				// After full recalculation, no need to process more duplicates in this view
				break
			} else if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("view %d: %v", viewID, err))
				continue
			}
			viewRepaired = true
		}

		if viewRepaired {
			result.ViewsRepaired++
		}
	}

	return result, nil
}

// findDuplicatesInPositions finds groups of positions that share the same position value.
func findDuplicatesInPositions(positions []*TaskPosition) [][]*TaskPosition {
	// Group by position
	positionGroups := make(map[float64][]*TaskPosition)
	for _, tp := range positions {
		positionGroups[tp.Position] = append(positionGroups[tp.Position], tp)
	}

	// Filter to only duplicates (groups with more than 1 task)
	var duplicates [][]*TaskPosition
	for _, group := range positionGroups {
		if len(group) > 1 {
			duplicates = append(duplicates, group)
		}
	}

	return duplicates
}

// resolveTaskPositionConflicts redistributes conflicting task positions within the
// available gap between their neighbors. Returns ErrNeedsFullRecalculation if there
// is insufficient spacing to assign unique positions.
func resolveTaskPositionConflicts(s *xorm.Session, projectViewID int64, conflicts []*TaskPosition) error {
	if len(conflicts) <= 1 {
		return nil // No conflict to resolve
	}

	conflictPosition := conflicts[0].Position

	// Find the nearest distinct neighbor positions
	var leftNeighbor, rightNeighbor *TaskPosition
	var lowerBound, upperBound float64

	// Get the position immediately before the conflict position
	leftNeighbor = &TaskPosition{}
	hasLeft, err := s.
		Where("project_view_id = ? AND position < ?", projectViewID, conflictPosition).
		OrderBy("position DESC").
		Get(leftNeighbor)
	if err != nil {
		return err
	}
	if hasLeft {
		lowerBound = leftNeighbor.Position
	}

	// Get the position immediately after the conflict position
	rightNeighbor = &TaskPosition{}
	hasRight, err := s.
		Where("project_view_id = ? AND position > ?", projectViewID, conflictPosition).
		OrderBy("position ASC").
		Get(rightNeighbor)
	if err != nil {
		return err
	}
	if hasRight {
		upperBound = rightNeighbor.Position
	} else {
		upperBound = math.Pow(2, 32)
	}

	// Calculate spacing needed
	availableGap := upperBound - lowerBound
	spacing := availableGap / float64(len(conflicts)+1)

	// Check if we have enough spacing
	if spacing < MinPositionSpacing {
		return &ErrNeedsFullRecalculation{ProjectViewID: projectViewID}
	}

	// Sort conflicts by task ID for deterministic ordering
	sort.Slice(conflicts, func(i, j int) bool {
		return conflicts[i].TaskID < conflicts[j].TaskID
	})

	// Assign new positions
	for i, tp := range conflicts {
		newPosition := lowerBound + spacing*float64(i+1)
		_, err = s.
			Where("task_id = ? AND project_view_id = ?", tp.TaskID, projectViewID).
			Cols("position").
			Update(&TaskPosition{Position: newPosition})
		if err != nil {
			return err
		}
	}

	log.Debugf("Repaired position conflict in view %d: %d tasks respaced from position %.6f", projectViewID, len(conflicts), conflictPosition)

	return nil
}

// resolvePositionConflictsAfterInsert checks a batch of newly inserted task positions
// for conflicts (duplicate position values within the same view) and resolves them.
// This is called after bulk-inserting positions during task creation.
// If resolveTaskPositionConflicts returns ErrNeedsFullRecalculation for a view,
// it falls back to a full recalculation of all positions in that view.
func resolvePositionConflictsAfterInsert(s *xorm.Session, positions []*TaskPosition) error {
	// Track which (viewID, position) pairs we've already checked to avoid
	// resolving the same conflict group twice.
	checked := make(map[int64]map[float64]bool)
	// Track views that have already been fully recalculated so we skip
	// further conflict checks for them.
	recalculated := make(map[int64]bool)

	for _, pos := range positions {
		if recalculated[pos.ProjectViewID] {
			continue
		}
		if checked[pos.ProjectViewID] != nil && checked[pos.ProjectViewID][pos.Position] {
			continue
		}
		if checked[pos.ProjectViewID] == nil {
			checked[pos.ProjectViewID] = make(map[float64]bool)
		}
		checked[pos.ProjectViewID][pos.Position] = true

		conflicts, err := findPositionConflicts(s, pos.ProjectViewID, pos.Position)
		if err != nil {
			return err
		}

		if len(conflicts) <= 1 {
			continue
		}

		err = resolveTaskPositionConflicts(s, pos.ProjectViewID, conflicts)
		if IsErrNeedsFullRecalculation(err) {
			view := &ProjectView{ID: pos.ProjectViewID}
			err = recalculateTaskPositionsForRepair(s, view)
			if err != nil {
				return err
			}
			recalculated[pos.ProjectViewID] = true
			continue
		}
		if err != nil {
			return err
		}
	}

	return nil
}
