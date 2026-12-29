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
	"encoding/json"
	"sync"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"

	"github.com/ThreeDotsLabs/watermill/message"
	"xorm.io/xorm"
)

// Keeps an older state from being sent after a newer one, such as a project trashed and restored at once.
var projectAccessMu sync.Mutex

type projectAccessListener struct{}

func (*projectAccessListener) Name() string { return "websocket.project.access.push" }

type accessFollower struct {
	userID     int64
	conns      []*Connection
	projectIDs []int64
}

func accessFollowers(hub *Hub, changes []*models.ProjectAccessChange) []*accessFollower {
	followers := []*accessFollower{}
	for _, change := range changes {
		for _, userID := range change.UserIDs {
			conns := hub.connectionsWithScope(userID)
			if len(conns) == 0 {
				continue
			}
			followers = append(followers, &accessFollower{
				userID:     userID,
				conns:      conns,
				projectIDs: change.ProjectIDs,
			})
		}
	}
	return followers
}

func (*projectAccessListener) Handle(msg *message.Message) error {
	hub := GetHub()
	if hub == nil {
		return nil
	}

	var event models.ProjectAccessChangedEvent
	err := json.Unmarshal(msg.Payload, &event)
	// After an error, for the users that could still be decoded.
	followers := accessFollowers(hub, event.Changes)
	if err == nil && len(followers) > 0 {
		projectAccessMu.Lock()
		defer projectAccessMu.Unlock()
		err = withSession(func(s *xorm.Session) error {
			return deliverProjectAccess(s, followers)
		})
	}
	if err != nil {
		log.Errorf("WebSocket: could not deliver a project access change: %v", err)
		for _, follower := range followers {
			resync(follower.conns)
		}
	}
	return nil
}

func deliverProjectAccess(s *xorm.Session, followers []*accessFollower) error {
	for _, follower := range followers {
		access, err := models.GetProjectsReadAccess(s, follower.userID, follower.projectIDs)
		if err != nil {
			return err
		}
		for _, projectID := range follower.projectIDs {
			// The admin bypass counts as access: refetching drops the project from lists, but keeps an open one.
			event := recordInvalidated
			if access[projectID] == models.ProjectReadAccessNone {
				event = recordDeleted
			}
			for _, conn := range follower.conns {
				conn.enqueue(OutgoingMessage{
					Event: string(event),
					Data: RecordMessage{
						Resource: resourceProject,
						ID:       projectID,
					},
				})
			}
		}
	}
	return nil
}
