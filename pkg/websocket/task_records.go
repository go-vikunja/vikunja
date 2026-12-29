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
	"code.vikunja.io/api/pkg/models"

	"xorm.io/xorm"
)

func registerTaskRecordEvents() {
	registerRecordEvent(func(e *models.TaskCreatedEvent) recordChange {
		return changeOfTask(recordCreated, e.Task)
	}, loadTask)
	registerRecordEvent(func(e *models.TaskRestoredEvent) recordChange {
		return changeOfTask(recordCreated, e.Task)
	}, loadTask)
	registerRecordEvent(changeOfUpdatedTask, loadTask)
	registerRecordEvent(func(e *models.TaskDeletedEvent) recordChange {
		return changeOfTask(recordDeleted, e.Task)
	}, loadTask)
}

func changeOfTask(event recordEvent, task *models.Task) recordChange {
	change := recordChange{taskChange: taskChange{event: event}}
	if task != nil {
		change.recordID = task.ID
		change.taskID = task.ID
		change.projectID = task.ProjectID
	}
	return change
}

func changeOfUpdatedTask(e *models.TaskUpdatedEvent) recordChange {
	change := changeOfTask(recordUpdated, e.Task)
	change.previousProjectID = e.PreviousProjectID
	change.changedFields = e.ChangedFields
	return change
}

func loadTask(s *xorm.Session, change recordChange) (*currentRecord, error) {
	record, placements, err := models.LoadTaskRecord(s, change.taskID)
	if err != nil {
		return nil, err
	}

	current := &currentRecord{
		exists: record != nil,
		message: func(delivery recordDelivery) RecordMessage {
			msg := RecordMessage{
				Resource:  resourceTask,
				ID:        change.taskID,
				ProjectID: delivery.projectID,
			}
			if delivery.event == recordDeleted {
				return msg
			}
			msg.Record = record
			msg.Placements = placements
			if delivery.event == recordUpdated {
				msg.ChangedFields = change.changedFields
			}
			return msg
		},
	}
	if record != nil {
		current.projectID = record.ProjectID
	}
	return current, nil
}
