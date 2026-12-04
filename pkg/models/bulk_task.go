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

// BulkTaskSelector picks tasks the way the task list of a project view does.
type BulkTaskSelector struct {
	ProjectID          int64  `json:"project_id" required:"true" doc:"The project to select tasks from. Needs read access. Saved filters are not accepted."`
	ProjectViewID      int64  `json:"project_view_id" required:"true" doc:"The view of that project to select tasks from. Its own filter and search apply on top of the rest of the selector."`
	Filter             string `json:"filter" doc:"The filter query to match tasks by, as for the task list, e.g. \"done = false\"."`
	Search             string `json:"s" doc:"A search term to match tasks by their title or description, as for the task list."`
	FilterIncludeNulls bool   `json:"filter_include_nulls" doc:"If true, the selection also includes tasks whose filtered field is null."`
	IncludeSubprojects bool   `json:"include_subprojects" doc:"If true, also selects tasks from the descendant subprojects the user can access."`
	FilterTimezone     string `json:"filter_timezone" doc:"The time zone in which dates like \"now\" in the filter are resolved, e.g. Europe/Berlin."`
}

// BulkTask represents a bulk task update payload.
type BulkTask struct {
	TaskIDs  []int64           `json:"task_ids,omitempty" doc:"The ids of the tasks to update. Exactly one of task_ids and selector is required. The user needs write access to every project these tasks belong to, or the whole request is rejected."`
	Selector *BulkTaskSelector `json:"selector,omitempty" doc:"Selects the tasks to update by what a task list request for a project view would return, across all pages. Exactly one of task_ids and selector is required. The selection is whatever matches when the request runs, and the same write checks as for task_ids apply to it. Echoed back with the resolved task_ids."`
	Fields   []string          `json:"fields" doc:"The names of the task fields to apply from values; only these fields are written, the rest of each task is left untouched. Besides the task columns, assignees, reminders and is_favorite may be named. At least one field is required. When project_id is named, naming bucket_id as well chooses the bucket tasks land in (see values)."`
	Values   *Task             `json:"values" doc:"The task carrying the values to set. Only the fields named in fields are read from it and applied to every task. For a move, a non-zero bucket_id names the bucket of a kanban view with manual buckets in the target project where the moved tasks land, at the end; other kanban views of the target use their default bucket. Done tasks go to the view's done bucket, and choosing the done bucket marks open tasks done. Tasks already in the target project are not affected by bucket_id."`
	Tasks    []*Task           `json:"tasks,omitempty" readOnly:"true" doc:"The updated tasks, returned in the response."`

	selectionResolved bool

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// resolveSelection turns the selector into TaskIDs, once. Update calls it too,
// so it never runs on an unresolved selector.
func (bt *BulkTask) resolveSelection(s *xorm.Session, a web.Auth) error {
	if bt.selectionResolved || bt.Selector == nil {
		return nil
	}
	if len(bt.TaskIDs) > 0 {
		return ErrBulkTaskSelectionConflict{}
	}

	sel := bt.Selector
	if sel.ProjectID == 0 || sel.ProjectViewID == 0 {
		return ErrInvalidData{Message: "A selector needs a project id and a project view id."}
	}
	if sel.ProjectID < -1 {
		return ErrInvalidData{Message: "A selector cannot target a saved filter."}
	}

	tc := &TaskCollection{
		ProjectID:          sel.ProjectID,
		ProjectViewID:      sel.ProjectViewID,
		Filter:             sel.Filter,
		FilterTimezone:     sel.FilterTimezone,
		FilterIncludeNulls: sel.FilterIncludeNulls,
		IncludeSubprojects: sel.IncludeSubprojects,
	}
	tasks, err := tc.AllFlatTasks(s, a, sel.Search)
	if err != nil {
		return err
	}
	bt.TaskIDs = make([]int64, 0, len(tasks))
	for _, t := range tasks {
		bt.TaskIDs = append(bt.TaskIDs, t.ID)
	}
	bt.selectionResolved = true
	return nil
}

// CanUpdate checks if the user can update all provided tasks.
func (bt *BulkTask) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	// Without fields, updateSingleTask would replace every task wholesale with values.
	if len(bt.Fields) == 0 {
		return false, ErrBulkTaskFieldsRequired{}
	}

	if err := bt.resolveSelection(s, a); err != nil {
		return false, err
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
	if err := bt.resolveSelection(s, a); err != nil {
		return err
	}
	if bt.Values == nil {
		bt.Values = &Task{}
	}
	tasks, err := updateTasks(s, a, bt.Values, bt.TaskIDs, bt.Fields)
	if err != nil {
		return err
	}
	bt.Tasks = tasks
	return nil
}
