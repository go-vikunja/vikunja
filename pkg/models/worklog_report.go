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
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.

package models

import (
	"maps"
	"slices"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/builder"
	"xorm.io/xorm"
)

type WorklogDay struct {
	WorkDate     string `json:"work_date" doc:"Calendar date in YYYY-MM-DD format."`
	ProjectID    int64  `json:"project_id" doc:"Project containing these hours."`
	ProjectTitle string `xorm:"-" json:"project_title" doc:"Project name, if readable."`
	UserID       int64  `json:"user_id" doc:"Person's user id."`
	Username     string `xorm:"-" json:"username" doc:"Person's username."`
	Minutes      int    `json:"minutes" doc:"Minutes logged by this person on this date."`
	RecordCount  int    `json:"-"`
}

type WorklogPerson struct {
	UserID   int64  `json:"user_id" doc:"Person's user id."`
	Username string `json:"username" doc:"Person's username."`
	Name     string `json:"name" doc:"Person's display name."`
}

const MaxProjectWorklogBudgetMinutes = 60_000_000

type ProjectWorklogBudget struct {
	BudgetMinutes int64 `json:"budget_minutes" minimum:"0" maximum:"60000000" doc:"Planned minutes for this project only. Zero means no budget."`
	LoggedMinutes int64 `json:"logged_minutes" readOnly:"true" doc:"Lifetime minutes on the project's worklogs the caller can read, excluding child project totals."`
}

// ReadProjectWorklogBudget uses the same historical project attribution and
// current task visibility as a project-filtered worklog report.
func ReadProjectWorklogBudget(s *xorm.Session, a web.Auth, projectID int64) (ProjectWorklogBudget, error) {
	var out ProjectWorklogBudget
	if _, share := a.(*LinkSharing); share || projectID <= 0 {
		return out, ErrGenericForbidden{}
	}
	scope, err := readableWorklogScope(s, a, isInstanceAdmin(s, a), WorklogFilter{ProjectID: projectID})
	if err != nil {
		return out, err
	}
	project, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		return out, err
	}
	// Scan the aggregate separately so a query cannot overwrite the budget.
	var totals struct {
		LoggedMinutes int64
	}
	_, err = s.SQL(builder.Select("COALESCE(SUM(minutes), 0) AS logged_minutes").
		From("worklogs").Where(scope)).Get(&totals)
	return ProjectWorklogBudget{BudgetMinutes: project.WorklogBudgetMinutes, LoggedMinutes: totals.LoggedMinutes}, err
}

// UpdateProjectWorklogBudget changes only the budget and cannot unarchive a project.
func UpdateProjectWorklogBudget(s *xorm.Session, a web.Auth, projectID, minutes int64) error {
	if _, share := a.(*LinkSharing); share || projectID <= 0 {
		return ErrGenericForbidden{}
	}
	if minutes < 0 || minutes > MaxProjectWorklogBudgetMinutes {
		return ErrInvalidData{Message: "Invalid project worklog budget."}
	}
	project := &Project{ID: projectID}
	allowed, err := project.CanWrite(s, a)
	if err != nil && !IsErrProjectIsArchived(err) {
		return err
	}
	if !allowed {
		return ErrGenericForbidden{}
	}
	if err != nil {
		return err
	}
	// Instance admins bypass CanWrite's archive check.
	if err := project.CheckIsArchived(s); err != nil {
		return err
	}
	_, err = s.ID(projectID).Cols("worklog_budget_minutes").Update(&Project{WorklogBudgetMinutes: minutes})
	return err
}

// SummarizeReadableWorklogs groups in the database so report requests do not
// load individual notes or enrich thousands of source rows.
func SummarizeReadableWorklogs(s *xorm.Session, a web.Auth, filter WorklogFilter) ([]WorklogDay, error) {
	admin, scope, err := readableDatedWorklogScope(s, a, filter)
	if err != nil {
		return nil, err
	}
	// DATE works on supported engines and groups legacy SQLite timestamps by
	// calendar day even when their string encodings differ.
	q := builder.Select("CAST(DATE(work_date) AS CHAR(10)) AS work_date", "project_id", "user_id", "SUM(minutes) AS minutes", "COUNT(*) AS record_count").
		From("worklogs").Where(scope).GroupBy("DATE(work_date), project_id, user_id").
		OrderBy("work_date ASC, project_id ASC, user_id ASC")
	days := make([]WorklogDay, 0)
	if err := s.SQL(q).Find(&days); err != nil {
		return nil, err
	}
	if len(days) == 0 {
		return days, nil
	}
	authorIDs, projectIDs := make(map[int64]struct{}), make(map[int64]struct{})
	for i := range days {
		authorIDs[days[i].UserID] = struct{}{}
		projectIDs[days[i].ProjectID] = struct{}{}
	}
	people, err := user.GetUsersByIDs(s, slices.Collect(maps.Keys(authorIDs)))
	if err != nil {
		return nil, err
	}
	projects, err := worklogReportProjects(s, a, admin, filter.TaskID > 0, slices.Collect(maps.Keys(projectIDs)))
	if err != nil {
		return nil, err
	}
	for i := range days {
		if person := people[days[i].UserID]; person != nil {
			days[i].Username = person.Username
		}
		if project := projects[days[i].ProjectID]; project != nil {
			days[i].ProjectTitle = project.Title
		}
	}
	return days, nil
}

func ListReadableWorklogPeople(s *xorm.Session, a web.Auth, filter WorklogFilter) ([]WorklogPerson, error) {
	_, scope, err := readableDatedWorklogScope(s, a, filter)
	if err != nil {
		return nil, err
	}
	// Qualify the outer query through a derived list of eligible author IDs.
	q := builder.Select("DISTINCT user_id").From("worklogs").Where(scope)
	query := builder.Select("authors.user_id", "COALESCE(users.username, '') AS username", "COALESCE(users.name, '') AS name").
		From(q, "authors").
		Join("LEFT", "users", "users.id = authors.user_id").
		OrderBy("name ASC, username ASC, authors.user_id ASC")
	people := make([]WorklogPerson, 0)
	err = s.SQL(query).Find(&people)
	return people, err
}
