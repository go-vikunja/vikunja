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
	"time"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/xorm"
)

// WorklogRevision is an append-only snapshot of one successful worklog edit.
type WorklogRevision struct {
	ID               int64     `xorm:"bigint autoincr not null unique pk" json:"id" doc:"Unique worklog revision id."`
	WorklogID        int64     `xorm:"bigint not null index" json:"worklog_id" doc:"The record this revision belongs to."`
	EditorID         int64     `xorm:"bigint not null" json:"editor_id" doc:"The user who made the edit."`
	Created          time.Time `xorm:"created not null" json:"created" doc:"When the edit was saved."`
	PreviousWorkDate time.Time `xorm:"not null" json:"previous_work_date" doc:"Work date before the edit."`
	WorkDate         time.Time `xorm:"not null" json:"work_date" doc:"Work date after the edit."`
	PreviousMinutes  int       `xorm:"int not null" json:"previous_minutes" doc:"Minutes before the edit."`
	Minutes          int       `xorm:"int not null" json:"minutes" doc:"Minutes after the edit."`
	PreviousComment  string    `xorm:"text" json:"previous_comment" doc:"Note before the edit."`
	Comment          string    `xorm:"text" json:"comment" doc:"Note after the edit."`

	EditorUsername string `xorm:"-" json:"editor_username" doc:"The editor's current username, if available."`
}

func (*WorklogRevision) TableName() string { return "worklog_revisions" }

// ListWorklogRevisions requires the same access as reading the task's worklog.
func ListWorklogRevisions(s *xorm.Session, a web.Auth, id int64, page, perPage int) ([]*WorklogRevision, int64, error) {
	if _, share := a.(*LinkSharing); share {
		return nil, 0, ErrGenericForbidden{}
	}
	w, err := getWorklog(s, id)
	if err != nil {
		return nil, 0, err
	}
	_, allowed, err := readableWorklogTask(s, a, w.TaskID)
	if err != nil {
		return nil, 0, err
	}
	if !allowed {
		return nil, 0, ErrGenericForbidden{}
	}

	total, err := s.Where("worklog_id = ?", id).Count(&WorklogRevision{})
	if err != nil {
		return nil, 0, err
	}
	rows := make([]*WorklogRevision, 0)
	// Out-of-range pages must not overflow the SQL offset or alias a real page.
	if total == 0 || int64(page-1) > (total-1)/int64(perPage) {
		return rows, total, nil
	}
	if err := s.Where("worklog_id = ?", id).Desc("id").Limit(getLimitFromPageIndex(page, perPage)).Find(&rows); err != nil {
		return nil, 0, err
	}
	editors := make([]int64, 0, len(rows))
	for _, row := range rows {
		editors = append(editors, row.EditorID)
	}
	people, err := user.GetUsersByIDs(s, editors)
	if err != nil {
		return nil, 0, err
	}
	for _, row := range rows {
		if editor := people[row.EditorID]; editor != nil {
			row.EditorUsername = editor.Username
		}
	}
	return rows, total, nil
}
