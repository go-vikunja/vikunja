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
	"slices"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

// TaskBucket represents the relation between a task and a kanban bucket.
// A task can only appear once per project view which is ensured by a
// unique index on the combination of task_id and project_view_id.
type TaskBucket struct {
	BucketID int64   `xorm:"bigint not null index" json:"bucket_id" param:"bucket" doc:"The bucket to move the task into. On /api/v2 this is taken from the URL; a value in the body is ignored."`
	Bucket   *Bucket `xorm:"-" json:"bucket" readOnly:"true" doc:"The resolved target bucket, including its updated task count."`
	// The task which belongs to the bucket. Together with ProjectViewID
	// this field is part of a unique index to prevent duplicates.
	TaskID int64 `xorm:"bigint not null index unique(task_view)" json:"task_id" doc:"The id of the task to place in the bucket."`
	// The view this bucket belongs to. Combined with TaskID this forms a
	// unique index.
	ProjectViewID int64 `xorm:"bigint not null index unique(task_view)" json:"project_view_id" param:"view" doc:"The view the bucket belongs to. On /api/v2 this is taken from the URL; a value in the body is ignored."`
	ProjectID     int64 `xorm:"-" json:"-" param:"project"`
	Task          *Task `xorm:"-" json:"task" readOnly:"true" doc:"The task as it stands after the move, reflecting any done-state change."`

	web.Permissions `xorm:"-" json:"-"`
	web.CRUDable    `xorm:"-" json:"-"`
}

func (b *TaskBucket) TableName() string {
	return "task_buckets"
}

func (b *TaskBucket) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	bucket := Bucket{
		ID:            b.BucketID,
		ProjectID:     b.ProjectID,
		ProjectViewID: b.ProjectViewID,
	}
	view, err := bucket.getOwnView(s)
	if err != nil {
		return false, err
	}
	can, err := canWriteBucketProject(s, view.ProjectID, a)
	if err != nil || !can {
		return false, err
	}

	// The task comes from the request body and may live in a different
	// project than the bucket, so it needs its own write check.
	task := &Task{ID: b.TaskID}
	can, err = task.CanWrite(s, a)
	if err != nil || !can {
		return false, err
	}

	return taskFitsView(s, a, view, b.TaskID)
}

func (b *TaskBucket) upsert(s *xorm.Session) (err error) {
	return upsertTaskBuckets(s, []*TaskBucket{b})
}

// A task may appear only once per view; postgres rejects a statement updating a row twice.
func upsertTaskBuckets(s *xorm.Session, taskBuckets []*TaskBucket) (err error) {
	// A native upsert moves the task in one atomic statement, without
	// depending on the affected-row count (MySQL/MariaDB report 0 affected
	// rows for an unchanged value).
	onConflict := "ON CONFLICT (task_id, project_view_id) DO UPDATE SET bucket_id = excluded.bucket_id"
	if db.Type() == schemas.MYSQL {
		onConflict = "ON DUPLICATE KEY UPDATE bucket_id = VALUES(bucket_id)"
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	table := s.Engine().TableName(&TaskBucket{}, true)
	for batch := range slices.Chunk(taskBuckets, idChunkSize) {
		values := strings.TrimSuffix(strings.Repeat("(?, ?, ?), ", len(batch)), ", ")
		args := make([]any, 0, len(batch)*3+1)
		args = append(args, "INSERT INTO "+table+" (task_id, project_view_id, bucket_id) VALUES "+values+" "+onConflict)
		for _, tb := range batch {
			args = append(args, tb.TaskID, tb.ProjectViewID, tb.BucketID)
		}
		if _, err = s.Exec(args...); err != nil {
			return err
		}
	}
	return nil
}

// A repeating task doesn't stay in the done bucket; route
// it back to the view's default bucket so the user sees
// the next iteration waiting in the "To-Do" column.
func nextIterationBucketID(s *xorm.Session, view *ProjectView, oldBucketID int64) (int64, error) {
	if view.DefaultBucketID != 0 || oldBucketID == 0 {
		return getDefaultBucketID(s, view)
	}
	return oldBucketID, nil
}

// applyDoneBucketRules changes only t; bucketID is where the task ends up, as repeating tasks don't stay in the done bucket.
func (t *Task) applyDoneBucketRules(s *xorm.Session, view *ProjectView, oldBucketID, newBucketID int64) (bucketID int64, doneChanged bool, err error) {
	if view.DoneBucketID == 0 {
		return newBucketID, false, nil
	}

	bucketID = newBucketID
	if view.DoneBucketID == newBucketID && !t.Done {
		doneChanged = true
		t.Done = true
		if t.isRepeating() {
			oldTask := *t
			oldTask.Done = false
			updateDone(&oldTask, t)
			bucketID, err = nextIterationBucketID(s, view, oldBucketID)
			if err != nil {
				return 0, false, err
			}
		}
	}

	if oldBucketID == view.DoneBucketID && t.Done && bucketID != view.DoneBucketID {
		doneChanged = true
		t.Done = false
	}

	if doneChanged {
		t.DoneAt = time.Time{}
		if t.Done {
			t.DoneAt = time.Now()
		}
	}
	return bucketID, doneChanged, nil
}

func (t *Task) saveDoneChange(s *xorm.Session) error {
	_, err := s.Where("id = ?", t.ID).
		Cols(
			"done",
			"due_date",
			"start_date",
			"end_date",
			"done_at",
		).
		Update(t)
	if err != nil {
		return err
	}

	return t.updateReminders(s, t)
}

// moveToOtherDoneBuckets moves done tasks into the done buckets of view's sibling views.
func moveToOtherDoneBuckets(s *xorm.Session, view *ProjectView, doneTasks []*Task) error {
	if len(doneTasks) == 0 {
		return nil
	}

	viewsWithDoneBucket := []*ProjectView{}
	err := s.
		Where("project_id = ? AND view_kind = ? AND bucket_configuration_mode = ? AND id != ? AND done_bucket_id != 0",
			view.ProjectID, ProjectViewKindKanban, BucketConfigurationModeManual, view.ID).
		Find(&viewsWithDoneBucket)
	if err != nil {
		return err
	}

	taskBuckets := make([]*TaskBucket, 0, len(viewsWithDoneBucket)*len(doneTasks))
	for _, v := range viewsWithDoneBucket {
		for _, task := range doneTasks {
			taskBuckets = append(taskBuckets, &TaskBucket{
				TaskID:        task.ID,
				ProjectViewID: v.ID,
				BucketID:      v.DoneBucketID,
			})
		}
	}
	return upsertTaskBuckets(s, taskBuckets)
}

// updateTaskBucket is internally used to actually do the update.
func updateTaskBucket(s *xorm.Session, a web.Auth, b *TaskBucket) (err error) {
	oldTaskBucket := &TaskBucket{}
	_, err = s.
		Where("task_id = ? AND project_view_id = ?", b.TaskID, b.ProjectViewID).
		Get(oldTaskBucket)
	if err != nil {
		return
	}

	if oldTaskBucket.BucketID == b.BucketID {
		// no need to do anything
		return
	}

	view, err := GetProjectViewByIDAndProject(s, b.ProjectViewID, b.ProjectID)
	if err != nil {
		return err
	}

	bucket, err := getBucketByID(s, b.BucketID)
	if err != nil {
		return err
	}

	// If there is a bucket set, make sure they belong to the same project as the task
	if view.ID != bucket.ProjectViewID {
		return ErrBucketDoesNotBelongToProjectView{
			ProjectViewID: view.ID,
			BucketID:      bucket.ID,
		}
	}

	task := &Task{ID: b.TaskID}
	err = task.ReadOne(s, a)
	if err != nil {
		return err
	}

	// Check the bucket limit
	// Only check the bucket limit if the task is being moved between buckets, allow reordering the task within a bucket
	if b.BucketID != 0 && b.BucketID != oldTaskBucket.BucketID {
		taskCount, err := checkBucketLimit(s, a, task, bucket, view, 0)
		if err != nil {
			return err
		}
		bucket.Count = taskCount
	}

	var doneChanged bool
	b.BucketID, doneChanged, err = task.applyDoneBucketRules(s, view, oldTaskBucket.BucketID, b.BucketID)
	if err != nil {
		return err
	}

	if doneChanged {
		err = task.saveDoneChange(s)
		if err != nil {
			return
		}

		// Since the done state of the task was changed, we need to move the task into all done buckets everywhere
		if task.Done {
			err = moveToOtherDoneBuckets(s, view, []*Task{task})
			if err != nil {
				return
			}
		}
	}

	// A repeating task may have been routed back to where it already is.
	if b.BucketID != oldTaskBucket.BucketID {
		err = b.upsert(s)
		if err != nil {
			return
		}
		bucket.Count++
	}

	b.Task = task
	b.Bucket = bucket

	return
}

// Update is the handler to update a task bucket
// @Summary Update a task bucket
// @Description Updates a task in a bucket
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param project path int true "Project ID"
// @Param view path int true "Project View ID"
// @Param bucket path int true "Bucket ID"
// @Param taskBucket body models.TaskBucket true "The id of the task you want to move into the bucket."
// @Success 200 {object} models.TaskBucket "The updated task bucket."
// @Failure 400 {object} web.HTTPError "Invalid task bucket object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /projects/{project}/views/{view}/buckets/{bucket}/tasks [post]
func (b *TaskBucket) Update(s *xorm.Session, a web.Auth) (err error) {
	// Bound from the body; a no-op move would otherwise dispatch the client's task object.
	b.Task = nil
	b.Bucket = nil

	view, err := GetProjectViewByID(s, b.ProjectViewID)
	if err != nil {
		return err
	}
	if _, err = lockProjectViewsForPositionUpdate(s, view.ProjectID); err != nil {
		return err
	}
	if err = lockTaskInView(s, a, view, b.TaskID); err != nil {
		return err
	}

	err = updateTaskBucket(s, a, b)
	if err != nil {
		return err
	}

	if b.Task != nil {
		events.DispatchOnCommit(s, &TaskUpdatedEvent{
			Task: b.Task,
			Doer: doerFromAuth(s, a),
		})
	}
	return nil
}
