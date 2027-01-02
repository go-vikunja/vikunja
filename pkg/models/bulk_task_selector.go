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

type BulkTaskSelector struct {
	ProjectID          int64  `json:"project_id" required:"true" doc:"The project to select tasks from. Needs read access. Saved filters are not accepted."`
	ProjectViewID      int64  `json:"project_view_id" required:"true" doc:"The view of that project to select tasks from. Its own filter and search apply on top of the rest of the selector."`
	Filter             string `json:"filter" doc:"The filter query to match tasks by, as for the task list, e.g. \"done = false\"."`
	Search             string `json:"s" doc:"A search term to match tasks by their title or description, as for the task list."`
	FilterIncludeNulls bool   `json:"filter_include_nulls" doc:"If true, the selection also includes tasks whose filtered field is null."`
	IncludeSubprojects bool   `json:"include_subprojects" doc:"If true, also selects tasks from the descendant subprojects the user can access."`
	FilterTimezone     string `json:"filter_timezone" doc:"The time zone in which dates like \"now\" in the filter are resolved, e.g. Europe/Berlin."`
}

func (bt *BulkTaskUpdate) resolveSelection(s *xorm.Session, a web.Auth) error {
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

	// A filter condition the task list silently ignores (e.g. assignees/created_by with like)
	// would otherwise select every task in the view, so reject it before resolving.
	parsedFilters, err := getTaskFiltersFromFilterString(sel.Filter, sel.FilterTimezone)
	if err != nil {
		return err
	}
	if dropped := findDroppedFilterCondition(parsedFilters); dropped != nil {
		return ErrBulkTaskSelectorDroppedFilter{Field: dropped.field, Comparator: dropped.comparator}
	}

	tc := &TaskCollection{
		ProjectID:          sel.ProjectID,
		ProjectViewID:      sel.ProjectViewID,
		Filter:             sel.Filter,
		FilterTimezone:     sel.FilterTimezone,
		FilterIncludeNulls: sel.FilterIncludeNulls,
		IncludeSubprojects: sel.IncludeSubprojects,
		forceFlatTasks:     true,
	}
	result, _, total, err := tc.ReadAll(s, a, sel.Search, 1, MaxTasksPerBulkSelectorUpdate)
	if err != nil {
		return err
	}
	if total > MaxTasksPerBulkSelectorUpdate {
		return ErrBulkTaskUpdateTooManyTasks{
			Count: int(total),
			Max:   MaxTasksPerBulkSelectorUpdate,
		}
	}
	tasks := result.([]*Task)
	bt.TaskIDs = make([]int64, 0, len(tasks))
	for _, t := range tasks {
		bt.TaskIDs = append(bt.TaskIDs, t.ID)
	}
	return nil
}
