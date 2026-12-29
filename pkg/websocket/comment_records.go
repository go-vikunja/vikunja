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

package websocket

import (
	"fmt"

	"code.vikunja.io/api/pkg/models"

	"xorm.io/xorm"
)

func registerCommentRecordEvents() {
	registerRecordEvent(func(e *models.TaskCommentCreatedEvent) recordChange {
		return changeOfComment(recordCreated, e.Task, e.Comment)
	}, loadComment)
	registerRecordEvent(func(e *models.TaskCommentUpdatedEvent) recordChange {
		return changeOfComment(recordUpdated, e.Task, e.Comment)
	}, loadComment)
	registerRecordEvent(func(e *models.TaskCommentDeletedEvent) recordChange {
		return changeOfComment(recordDeleted, e.Task, e.Comment)
	}, loadComment)
}

func changeOfComment(event recordEvent, task *models.Task, comment *models.TaskComment) recordChange {
	change := changeOfTask(event, task)
	change.recordID = 0
	if comment != nil {
		change.recordID = comment.ID
	}
	return change
}

func loadComment(s *xorm.Session, change recordChange) (*currentRecord, error) {
	task, err := models.GetTaskByIDSimple(s, change.taskID)
	if models.IsErrTaskDoesNotExist(err) {
		// The deletion of the task has its own message.
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("load task of comment %d: %w", change.recordID, err)
	}

	record, err := models.LoadCommentRecord(s, change.taskID, change.recordID)
	if err != nil {
		return nil, fmt.Errorf("load comment %d: %w", change.recordID, err)
	}
	count, err := models.CountTaskComments(s, change.taskID)
	if err != nil {
		return nil, fmt.Errorf("count comments: %w", err)
	}

	return &currentRecord{
		exists:    record != nil,
		projectID: task.ProjectID,
		message: func(delivery recordDelivery) RecordMessage {
			msg := RecordMessage{
				Resource:     resourceComment,
				ID:           change.recordID,
				TaskID:       change.taskID,
				CommentCount: &count,
			}
			if delivery.event != recordDeleted {
				msg.Record = record
			}
			return msg
		},
	}, nil
}
