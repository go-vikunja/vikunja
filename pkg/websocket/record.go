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

import "code.vikunja.io/api/pkg/models"

type recordEvent string

const (
	recordCreated     recordEvent = "record.created"
	recordUpdated     recordEvent = "record.updated"
	recordDeleted     recordEvent = "record.deleted"
	recordInvalidated recordEvent = "record.invalidated"
)

type recordResource string

const (
	resourceTask    recordResource = "task"
	resourceProject recordResource = "project"
	resourceComment recordResource = "comment"
)

// RecordMessage is the data of every record.* message.
type RecordMessage struct {
	Resource      recordResource          `json:"resource"`
	ID            int64                   `json:"id"`
	ProjectID     int64                   `json:"project_id,omitempty"`
	TaskID        int64                   `json:"task_id,omitempty"`
	CommentCount  *int64                  `json:"comment_count,omitempty"`
	Record        any                     `json:"record,omitempty"`
	Placements    []*models.TaskPlacement `json:"placements,omitzero"`
	ChangedFields []string                `json:"changed_fields,omitempty"`
}

// taskChange is a change of a task or of something belonging to it, as currently stored.
type taskChange struct {
	event     recordEvent
	taskID    int64
	projectID int64
	// 0 unless the task moved.
	previousProjectID int64
}

func (c taskChange) moved() bool {
	return c.previousProjectID != 0 && c.previousProjectID != c.projectID
}

func (c taskChange) projects() []int64 {
	if c.moved() {
		return []int64{
			c.projectID,
			c.previousProjectID,
		}
	}
	return []int64{c.projectID}
}

func (c taskChange) scopes() []string {
	scopes := []string{
		ScopeTasks,
		taskScope(c.taskID),
	}
	for _, projectID := range c.projects() {
		scopes = append(scopes, projectScope(projectID))
	}
	return scopes
}

// follows reports whether the connection heard about the task while it was in the project.
func (c taskChange) follows(projectID int64, subscribed func(scope string) bool, access models.ProjectReadAccess) bool {
	switch access {
	case models.ProjectReadAccessGranted:
		return subscribed(ScopeTasks) || subscribed(projectScope(projectID)) || subscribed(taskScope(c.taskID))
	case models.ProjectReadAccessAdminBypass:
		// ScopeTasks serves lists across projects, which leave these projects out for admins as well.
		return subscribed(projectScope(projectID)) || subscribed(taskScope(c.taskID))
	case models.ProjectReadAccessNone:
	}
	return false
}

type recordDelivery struct {
	event     recordEvent
	projectID int64
}

// deliveryFor decides what one connection hears about the change, if anything.
func (c taskChange) deliveryFor(subscribed func(scope string) bool, access map[int64]models.ProjectReadAccess) (d recordDelivery, deliver bool) {
	followsCurrent := c.follows(c.projectID, subscribed, access[c.projectID])
	followsPrevious := c.moved() && c.follows(c.previousProjectID, subscribed, access[c.previousProjectID])

	switch {
	case !followsCurrent && !followsPrevious:
		return recordDelivery{}, false
	case !followsCurrent:
		return recordDelivery{
			event:     recordDeleted,
			projectID: c.previousProjectID,
		}, true
	}

	event := c.event
	if c.moved() && event != recordDeleted {
		event = recordCreated
		if followsPrevious || subscribed(taskScope(c.taskID)) {
			event = recordUpdated
		}
	}
	return recordDelivery{
		event:     event,
		projectID: c.projectID,
	}, true
}
