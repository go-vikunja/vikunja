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
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// MaxTasksPerBulkUpdate is the maximum number of tasks one bulk update request may contain.
// The maxItems tag on BulkTask.TaskIDs cannot reference it; TestBulkTask_TaskLimitTag pins them together.
const MaxTasksPerBulkUpdate = 250

// MaxTasksPerBulkSelectorUpdate is the maximum number of tasks a bulk update selector may resolve to.
const MaxTasksPerBulkSelectorUpdate = 1000

// BulkTask represents a bulk task update payload.
type BulkTask struct {
	TaskIDs []int64  `json:"task_ids" maxItems:"250" doc:"The ids of the tasks to update. Exactly one of task_ids and selector is required. The user needs write access to every project these tasks belong to, or the whole request is rejected."`
	Fields  []string `json:"fields" doc:"The names of the task fields to apply from values; only these fields are written, the rest of each task is left untouched. Besides the task columns, assignees, reminders and is_favorite may be named. Provide at least one field for a field update. When project_id is named, naming bucket_id as well chooses the bucket tasks land in (see values)."`
	Values  *Task    `json:"values" doc:"The task carrying the values to set. Only the fields named in fields are read from it and applied to every task. For a move, a non-zero bucket_id names the bucket of a kanban view with manual buckets in the target project where the moved tasks land, at the top; other kanban views of the target use their default bucket. Done tasks go to the view's done bucket, and choosing the done bucket marks open tasks done. Tasks already in the target project are not affected by bucket_id."`
	Tasks   []*Task  `json:"tasks,omitempty" readOnly:"true" doc:"The updated tasks, returned in the response."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// CanUpdate checks if the user can update all provided tasks.
func (bt *BulkTask) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	return bt.canUpdate(s, a, MaxTasksPerBulkUpdate)
}

func (bt *BulkTask) canUpdate(s *xorm.Session, a web.Auth, maxTasks int) (bool, error) {
	// Without fields, updateSingleTask would replace every task wholesale with values.
	if len(bt.Fields) == 0 {
		return false, ErrBulkTaskFieldsRequired{}
	}

	return bt.canWriteTasks(s, a, maxTasks)
}

func (bt *BulkTask) canWriteTasks(s *xorm.Session, a web.Auth, maxTasks int) (bool, error) {
	if len(bt.TaskIDs) > maxTasks {
		return false, ErrBulkTaskUpdateTooManyTasks{
			Count: len(bt.TaskIDs),
			Max:   maxTasks,
		}
	}

	tasks, err := GetTasksSimpleByIDs(s, bt.TaskIDs)
	if err != nil {
		return false, err
	}
	if len(tasks) == 0 {
		return false, ErrBulkTasksNeedAtLeastOne{}
	}

	// ensure user can write to each involved project
	projects := map[int64]struct{}{}
	for _, t := range tasks {
		projects[t.ProjectID] = struct{}{}
	}
	for pid := range projects {
		p := &Project{ID: pid}
		can, err := p.CanWrite(s, a)
		if err != nil || !can {
			return false, err
		}
	}

	// if tasks are moved to another project, check destination permission
	if bt.Values != nil && bt.Values.ProjectID != 0 {
		p := &Project{ID: bt.Values.ProjectID}
		can, err := p.CanWrite(s, a)
		if err != nil || !can {
			return false, err
		}
	}
	return true, nil
}

// Update updates multiple tasks at once.
// @Summary Update multiple tasks
// @Description Updates multiple tasks atomically. All provided tasks must be writable by the user.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param bulkTask body models.BulkTask true "Bulk task update payload"
// @Success 200 {array} models.Task "Updated tasks"
// @Failure 400 {object} web.HTTPError "Invalid request"
// @Failure 403 {object} web.HTTPError "The user does not have access to the tasks"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/bulk [post]
func (bt *BulkTask) Update(s *xorm.Session, a web.Auth) (err error) {
	return bt.update(s, a, nil, false)
}

func (bt *BulkTask) update(s *xorm.Session, a web.Auth, changes *BulkTaskLabelChanges, chooseBucket bool) error {
	if changes.empty() {
		if len(bt.Fields) == 0 {
			return ErrBulkTaskFieldsRequired{}
		}
		changes = nil
	}
	if bt.Values == nil {
		bt.Values = &Task{}
	}
	tasks, err := updateTasks(s, a, bt.Values, bt.TaskIDs, bt.Fields, changes, chooseBucket)
	if err != nil {
		return err
	}
	bt.Tasks = tasks
	return nil
}
