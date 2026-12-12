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
	"time"

	"code.vikunja.io/api/pkg/web"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// ProjectTaskCounts counts tasks directly in a project, not in its children.
type ProjectTaskCounts struct {
	Total   int64 `json:"total" doc:"All tasks in the project."`
	Done    int64 `json:"done" doc:"Completed tasks."`
	Overdue int64 `json:"overdue" doc:"Incomplete tasks with a past due date."`
	DueSoon int64 `json:"due_soon" doc:"Incomplete tasks due within the next seven days."`
}

type ProjectTaskOverview struct {
	Total     int64     `json:"total" doc:"All tasks in the project."`
	Done      int64     `json:"done" doc:"Completed tasks."`
	Overdue   int64     `json:"overdue" doc:"Incomplete tasks with a past due date."`
	DueSoon   int64     `json:"due_soon" doc:"Incomplete tasks due within the next seven days."`
	AsOf      time.Time `xorm:"-" json:"as_of" doc:"Inclusive start of the upcoming window."`
	DueBefore time.Time `xorm:"-" json:"due_before" doc:"Exclusive end of the upcoming window."`
}

type ProjectTaskOverviewRow struct {
	ProjectID         int64 `json:"project_id" doc:"ID of the project the counts describe."`
	ProjectTaskCounts `xorm:"extends"`
}

type ProjectTaskDirectoryOverview struct {
	AsOf      time.Time                `json:"as_of" doc:"Inclusive start of the upcoming window."`
	DueBefore time.Time                `json:"due_before" doc:"Exclusive end of the upcoming window."`
	Items     []ProjectTaskOverviewRow `json:"items" doc:"Task counts for accessible projects with tasks; absent accessible projects have zero tasks."`
}

const projectTaskCountsSQL = `COUNT(*) AS total,
	COUNT(CASE WHEN done = TRUE THEN 1 END) AS done,
	COUNT(CASE WHEN done = FALSE AND due_date > ? AND due_date < ? THEN 1 END) AS overdue,
	COUNT(CASE WHEN done = FALSE AND due_date >= ? AND due_date < ? THEN 1 END) AS due_soon`

type projectTaskWindow struct {
	start, end time.Time
}

func newProjectTaskWindow(now time.Time) projectTaskWindow {
	now = now.UTC().Truncate(time.Second)
	return projectTaskWindow{start: now, end: now.AddDate(0, 0, 7)}
}

func (window projectTaskWindow) countArgs() []any {
	return []any{time.Time{}, window.start, window.start, window.end}
}

func ReadProjectTaskOverview(s *xorm.Session, a web.Auth, projectID int64, now time.Time) (ProjectTaskOverview, error) {
	if _, err := getRelevantProjectsFromCollection(s, a, &TaskCollection{ProjectID: projectID}); err != nil {
		return ProjectTaskOverview{}, err
	}
	window := newProjectTaskWindow(now)
	out := ProjectTaskOverview{AsOf: window.start, DueBefore: window.end}
	_, err := s.SQL("SELECT "+projectTaskCountsSQL+" FROM tasks WHERE project_id = ? AND deleted_at IS NULL",
		append(window.countArgs(), projectID)...).Get(&out)
	return out, err
}

func ReadProjectTaskDirectoryOverview(s *xorm.Session, a web.Auth, now time.Time) (ProjectTaskDirectoryOverview, error) {
	if _, share := a.(*LinkSharing); share {
		return ProjectTaskDirectoryOverview{}, ErrGenericForbidden{}
	}
	// Use the same reachable-project scope as the directory, including
	// inherited shares. Instance administration does not widen this list.
	cond, err := accessibleProjectIDsCond(s, a, "project_id")
	if err != nil {
		return ProjectTaskDirectoryOverview{}, err
	}
	cond = cond.And(
		builder.In("project_id", builder.Select("id").From("projects")),
		taskNotDeletedCond("tasks"),
	)
	where, args, err := builder.ToSQL(cond)
	if err != nil {
		return ProjectTaskDirectoryOverview{}, err
	}
	window := newProjectTaskWindow(now)
	out := ProjectTaskDirectoryOverview{AsOf: window.start, DueBefore: window.end, Items: make([]ProjectTaskOverviewRow, 0)}
	err = s.SQL("SELECT project_id, "+projectTaskCountsSQL+" FROM tasks WHERE "+where+" GROUP BY project_id ORDER BY project_id",
		append(window.countArgs(), args...)...).Find(&out.Items)
	return out, err
}
