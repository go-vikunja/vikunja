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
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// Worklog is a self-contained daily manual work record. It deliberately does not
// use or change the separately licensed time_entries resource.
type Worklog struct {
	ID           int64     `xorm:"bigint autoincr not null unique pk" json:"id" readOnly:"true" doc:"Unique worklog id."`
	UserID       int64     `xorm:"bigint not null index" json:"user_id" readOnly:"true" doc:"Person who logged the work; assigned by the server."`
	ProjectID    int64     `xorm:"bigint not null index" json:"project_id" doc:"Historical project attribution. Cannot be changed after creation."`
	TaskID       int64     `xorm:"bigint not null default 0 index" json:"task_id" minimum:"1" doc:"Required task id in this project. Cannot be changed after creation."`
	WorkDate     time.Time `xorm:"not null index" json:"work_date" doc:"Work day, stored as midnight UTC. Clients should send a UTC midnight timestamp for the selected calendar day."`
	Minutes      int       `xorm:"int not null" json:"minutes" minimum:"1" maximum:"1440" doc:"Actual minutes spent on the selected day, from 1 to 1440 per record."`
	Comment      string    `xorm:"text" json:"comment" doc:"Optional note of what was done, up to 2000 Unicode characters."`
	Created      time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"Creation timestamp."`
	Updated      time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"Last modification timestamp."`
	Username     string    `xorm:"-" json:"username" readOnly:"true" doc:"Display username, resolved from the user table."`
	ProjectTitle string    `xorm:"-" json:"project_title" readOnly:"true" doc:"Project title, resolved at report time."`
	CanEdit      bool      `xorm:"-" json:"can_edit" readOnly:"true" doc:"Whether the requesting user may edit this record."`

	// Export metadata uses the same visibility checks as the report display fields.
	PersonName           string `xorm:"-" json:"-"`
	PersonEmployeeNumber string `xorm:"-" json:"-"`
	ProjectIdentifier    string `xorm:"-" json:"-"`

	previous        *Worklog `xorm:"-" json:"-"`
	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

func (*Worklog) TableName() string { return "worklogs" }

var (
	ErrWorklogInvalid  = errors.New("invalid daily worklog")
	ErrWorklogNotFound = errors.New("worklog not found")
)

func ValidateWorklog(w *Worklog) error {
	if w.ProjectID <= 0 || w.TaskID <= 0 || w.Minutes < 1 || w.Minutes > 1440 ||
		w.WorkDate.IsZero() || w.WorkDate.Location() != time.UTC ||
		w.WorkDate.Hour() != 0 || w.WorkDate.Minute() != 0 ||
		w.WorkDate.Second() != 0 || w.WorkDate.Nanosecond() != 0 ||
		utf8.RuneCountInString(w.Comment) > 2000 {
		return ErrWorklogInvalid
	}
	w.Comment = strings.TrimSpace(w.Comment)
	return nil
}

// readableWorklogTask uses the same permissions as the task detail.
func readableWorklogTask(s *xorm.Session, a web.Auth, taskID int64) (*Task, bool, error) {
	if _, share := a.(*LinkSharing); share {
		return nil, false, nil
	}
	task := &Task{ID: taskID}
	allowed, _, err := task.CanRead(s, a)
	return task, allowed, err
}

func (w *Worklog) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	if err := ValidateWorklog(w); err != nil {
		return false, err
	}
	task, allowed, err := readableWorklogTask(s, a, w.TaskID)
	return allowed && task.ProjectID == w.ProjectID, err
}

func (w *Worklog) Create(s *xorm.Session, a web.Auth) error {
	entry := &Worklog{
		UserID: a.GetID(), ProjectID: w.ProjectID, TaskID: w.TaskID,
		WorkDate: w.WorkDate, Minutes: w.Minutes, Comment: w.Comment,
	}
	if _, err := s.Insert(entry); err != nil {
		return err
	}
	entry.CanEdit = true
	*w = *entry
	return nil
}

func getWorklog(s *xorm.Session, id int64) (*Worklog, error) {
	old := &Worklog{}
	found, err := s.ID(id).Get(old)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrWorklogNotFound
	}
	return old, nil
}

// CanUpdate permits edits only by the author or a DB-verified instance admin.
// Lock the record before capturing the previous values for the revision.
func (w *Worklog) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	if _, share := a.(*LinkSharing); share {
		return false, nil
	}
	old, err := getWorklog(lockingSession(s), w.ID)
	if err != nil {
		return false, err
	}
	if old.UserID != a.GetID() && !isInstanceAdmin(s, a) {
		return false, nil
	}
	_, allowed, err := readableWorklogTask(s, a, old.TaskID)
	if err != nil || !allowed {
		return false, err
	}
	if w.TaskID != old.TaskID {
		return false, ErrWorklogInvalid
	}
	w.ProjectID = old.ProjectID
	if err := ValidateWorklog(w); err != nil {
		return false, err
	}
	w.previous = old
	return true, nil
}

func (w *Worklog) Update(s *xorm.Session, a web.Auth) error {
	old := w.previous
	if old == nil {
		return ErrGenericForbidden{}
	}
	if old.Minutes != w.Minutes || old.Comment != w.Comment || !old.WorkDate.Equal(w.WorkDate) {
		revision := &WorklogRevision{
			WorklogID: old.ID, EditorID: a.GetID(),
			PreviousWorkDate: old.WorkDate, WorkDate: w.WorkDate,
			PreviousMinutes: old.Minutes, Minutes: w.Minutes,
			PreviousComment: old.Comment, Comment: w.Comment,
		}
		old.WorkDate, old.Minutes, old.Comment = w.WorkDate, w.Minutes, w.Comment
		if _, err := s.ID(old.ID).Cols("work_date", "minutes", "comment").Update(old); err != nil {
			return err
		}
		// Both writes run in the request transaction. A failed history insert
		// rolls back the update rather than silently losing its audit record.
		if _, err := s.Insert(revision); err != nil {
			return err
		}
	}
	old.CanEdit = true
	*w = *old
	return nil
}

func (w *Worklog) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	if _, share := a.(*LinkSharing); share {
		return false, nil
	}
	old, err := getWorklog(s, w.ID)
	if err != nil || old.UserID != a.GetID() {
		return false, err
	}
	_, allowed, err := readableWorklogTask(s, a, old.TaskID)
	return allowed, err
}

func (w *Worklog) Delete(s *xorm.Session, _ web.Auth) error {
	_, err := s.ID(w.ID).Delete(&Worklog{})
	return err
}

type WorklogFilter struct {
	ProjectID int64
	UserID    int64
	TaskID    int64
	From      time.Time
	To        time.Time
	// Page zero returns all matching records for summaries and exports.
	Page    int
	PerPage int
	// Employee numbers are only requested by the personnel workbook.
	IncludeEmployeeNumbers bool
}

// ListReadableWorklogs returns visible records and their total before pagination.
// Task filters follow moved tasks; project reports keep historical attribution.
func ListReadableWorklogs(s *xorm.Session, a web.Auth, filter WorklogFilter) ([]*Worklog, int64, error) {
	admin, scope, err := readableDatedWorklogScope(s, a, filter)
	if err != nil {
		return nil, 0, err
	}

	rows := make([]*Worklog, 0)
	var total int64
	if filter.Page > 0 {
		total, err = s.Where(scope).Count(&Worklog{})
		if err != nil {
			return nil, 0, err
		}
		// Check the page before calculating its offset to avoid overflow.
		if filter.PerPage <= 0 || total == 0 || int64(filter.Page-1) > (total-1)/int64(filter.PerPage) {
			return rows, total, nil
		}
		s.Limit(filter.PerPage, (filter.Page-1)*filter.PerPage)
	}
	if err := s.Where(scope).OrderBy("work_date ASC, project_id ASC, id ASC").Find(&rows); err != nil {
		return nil, 0, err
	}
	if err := populateWorklogMetadata(s, a, admin, filter, rows); err != nil {
		return nil, 0, err
	}
	if filter.Page == 0 {
		total = int64(len(rows))
	}
	return rows, total, nil
}

// readableDatedWorklogScope is shared by records, aggregates and person options.
func readableDatedWorklogScope(s *xorm.Session, a web.Auth, filter WorklogFilter) (bool, builder.Cond, error) {
	if _, share := a.(*LinkSharing); share {
		return false, nil, ErrGenericForbidden{}
	}
	admin := isInstanceAdmin(s, a)
	scope, err := readableWorklogScope(s, a, admin, filter)
	if err != nil {
		return false, nil, err
	}
	// ISO day prefixes also work with the timestamp strings stored by SQLite.
	scope = scope.And(builder.Gte{"work_date": filter.From.UTC().Format(time.DateOnly)}).
		And(builder.Lt{"work_date": filter.To.UTC().Format(time.DateOnly)})
	return admin, scope, nil
}

func readableWorklogScope(s *xorm.Session, a web.Auth, admin bool, filter WorklogFilter) (builder.Cond, error) {
	projectID, userID, taskID := filter.ProjectID, filter.UserID, filter.TaskID
	var scope builder.Cond
	if taskID > 0 {
		task, allowed, err := readableWorklogTask(s, a, taskID)
		if err != nil {
			return nil, err
		}
		if !allowed || (projectID > 0 && task.ProjectID != projectID) {
			return nil, ErrGenericForbidden{}
		}
		scope = builder.Eq{"task_id": task.ID}
	} else {
		if projectID > 0 {
			project := &Project{ID: projectID}
			allowed, _, err := project.CanRead(s, a)
			if err != nil {
				return nil, err
			}
			if !allowed {
				return nil, ErrGenericForbidden{}
			}
		}
		var projectsScope builder.Cond
		if admin {
			projectsScope = builder.In("project_id", builder.Select("id").From("projects"))
		} else {
			var err error
			projectsScope, err = accessibleProjectIDsCond(s, a, "project_id")
			if err != nil {
				return nil, err
			}
		}
		scope = projectsScope.And(builder.In("task_id", builder.Select("id").From("tasks").Where(projectsScope)))
		if projectID > 0 {
			scope = scope.And(builder.Eq{"project_id": projectID})
		}
	}
	if userID > 0 {
		scope = scope.And(builder.Eq{"user_id": userID})
	}

	return scope, nil
}

// worklogReportProjects keeps reports that follow a moved task from leaking
// the title of its former project to readers who only have the new project.
func worklogReportProjects(s *xorm.Session, a web.Auth, admin, taskFiltered bool, ids []int64) (map[int64]*Project, error) {
	if taskFiltered && !admin {
		access, err := getProjectAccessForUser(s, a.GetID())
		if err != nil {
			return nil, err
		}
		readableIDs := make([]int64, 0, len(ids))
		for _, id := range ids {
			if _, allowed := access.permission(id); allowed {
				readableIDs = append(readableIDs, id)
			}
		}
		ids = readableIDs
	}
	return GetProjectsMapByIDs(s, ids)
}

func populateWorklogMetadata(s *xorm.Session, a web.Auth, admin bool, filter WorklogFilter, rows []*Worklog) error {
	if len(rows) == 0 {
		return nil
	}
	authors, projects := make([]int64, 0), make([]int64, 0)
	authorSeen, projectSeen := make(map[int64]bool), make(map[int64]bool)
	for _, row := range rows {
		row.CanEdit = row.UserID == a.GetID() || admin
		if !authorSeen[row.UserID] {
			authors = append(authors, row.UserID)
			authorSeen[row.UserID] = true
		}
		if !projectSeen[row.ProjectID] {
			projects = append(projects, row.ProjectID)
			projectSeen[row.ProjectID] = true
		}
	}
	people, err := user.GetUsersByIDs(s, authors)
	if err != nil {
		return err
	}
	projectMap, err := worklogReportProjects(s, a, admin, filter.TaskID > 0, projects)
	if err != nil {
		return err
	}
	var employeeNumbers map[int64]map[int64]string
	if filter.IncludeEmployeeNumbers && !admin {
		viewer, err := user.GetFromAuth(a)
		if err != nil {
			return err
		}
		employeeNumbers, err = worklogProjectEmployeeNumbers(s, viewer, rows, people, projectMap)
		if err != nil {
			return err
		}
	}
	for _, row := range rows {
		if person := people[row.UserID]; person != nil {
			row.Username = person.Username
			row.PersonName = person.GetName()
			if filter.IncludeEmployeeNumbers && person.EmployeeNumber != nil {
				if admin || row.UserID == a.GetID() {
					row.PersonEmployeeNumber = *person.EmployeeNumber
				} else {
					row.PersonEmployeeNumber = employeeNumbers[row.ProjectID][row.UserID]
				}
			}
		}
		if project := projectMap[row.ProjectID]; project != nil {
			row.ProjectTitle = project.Title
			row.ProjectIdentifier = project.Identifier
		}
	}
	return nil
}

// worklogProjectEmployeeNumbers uses the same audience as the project user
// picker. A worklog from a previously shared project must not expand that
// directory when a task is moved.
func worklogProjectEmployeeNumbers(s *xorm.Session, viewer *user.User, rows []*Worklog, people map[int64]*user.User, projects map[int64]*Project) (map[int64]map[int64]string, error) {
	visible := make(map[int64]map[int64]string)
	for _, row := range rows {
		project := projects[row.ProjectID]
		person := people[row.UserID]
		if project == nil || person == nil || person.EmployeeNumber == nil || row.UserID == viewer.ID {
			continue
		}
		if _, loaded := visible[project.ID]; loaded {
			continue
		}
		members, err := listUsersFromProject(s, project, viewer, "", true)
		if err != nil {
			return nil, err
		}
		numbers := make(map[int64]string)
		for _, member := range members {
			if member.EmployeeNumber != nil {
				numbers[member.ID] = *member.EmployeeNumber
			}
		}
		visible[project.ID] = numbers
	}
	return visible, nil
}
