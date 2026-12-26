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
	"fmt"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/coder/websocket"
	"xorm.io/xorm"
)

var openSession = db.NewSession

// recordChange is what a domain event says about a record. It only hints that something changed:
// events overtake each other, so the state always comes from the loader.
type recordChange struct {
	taskChange
	// Equals taskID for a change of the task itself.
	recordID      int64
	changedFields []string
}

type currentRecord struct {
	exists bool
	// The task's project. 0 if the task is gone, which leaves the one from the event.
	projectID int64
	message   func(delivery recordDelivery) RecordMessage
}

// recordLoader returns nil when there is nothing to tell anyone.
type recordLoader func(s *xorm.Session, change recordChange) (*currentRecord, error)

type recordListener struct {
	// Returns whatever could be decoded along with the error.
	decode func(payload []byte) (recordChange, error)
	load   recordLoader
}

// registerRecordEvent delivers the record behind an event to every connection following its task.
func registerRecordEvent[T any, PT interface {
	*T
	events.Event
}](toChange func(PT) recordChange, load recordLoader) {
	events.RegisterListener(PT(new(T)).Name(), newRecordListener(toChange, load))
}

func newRecordListener[T any, PT interface {
	*T
	events.Event
}](toChange func(PT) recordChange, load recordLoader) *recordListener {
	return &recordListener{
		decode: func(payload []byte) (recordChange, error) {
			event := PT(new(T))
			err := json.Unmarshal(payload, event)
			return toChange(event), err
		},
		load: load,
	}
}

func (l *recordListener) Name() string { return "websocket.record.push" }

// Handle never returns an error: giving up after some retries would leave connections stale without
// them noticing, while closed ones refresh when they reconnect.
func (l *recordListener) Handle(msg *message.Message) error {
	hub := GetHub()
	if hub == nil {
		return nil
	}

	change, err := l.decode(msg.Payload)
	if err != nil {
		log.Errorf("WebSocket: could not decode the change of task %d: %v", change.taskID, err)
		hub.resyncFollowers(change.taskChange)
		return nil
	}
	if len(hub.connectionsForScopes(change.scopes()...)) == 0 {
		return nil
	}

	// Before opening the session, whose snapshot could otherwise predate what the previous holder sent.
	defer lockTask(change.taskID)()

	err = withSession(func(s *xorm.Session) error {
		return l.deliver(s, hub, &change)
	})
	if err != nil {
		log.Errorf("WebSocket: could not deliver the change of task %d: %v", change.taskID, err)
		hub.resyncFollowers(change.taskChange)
	}
	return nil
}

func withSession(deliver func(s *xorm.Session) error) (err error) {
	defer func() {
		// Opening a session panics when the database is unreachable.
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()

	s := openSession()
	defer s.Close()
	return deliver(s)
}

// deliver updates change to the current state, so that a failure reaches the current followers.
func (l *recordListener) deliver(s *xorm.Session, hub *Hub, change *recordChange) error {
	current, err := l.load(s, *change)
	if err != nil {
		return err
	}
	if current == nil {
		return nil
	}
	switch {
	case !current.exists:
		change.event = recordDeleted
	case change.event == recordDeleted:
		// Restored since, which has its own event.
		change.event = recordUpdated
	}
	if current.projectID != 0 {
		change.projectID = current.projectID
	}

	conns := hub.connectionsForScopes(change.scopes()...)
	access, err := loadProjectAccess(s, conns, change.projects())
	if err != nil {
		return err
	}

	for _, conn := range conns {
		delivery, deliver := change.deliveryFor(conn.IsSubscribed, access[conn.UserID()])
		if !deliver {
			continue
		}
		conn.enqueue(OutgoingMessage{
			Event: string(delivery.event),
			Data:  current.message(delivery),
		})
	}
	return nil
}

// loadProjectAccess returns each connected user's access by project.
func loadProjectAccess(s *xorm.Session, conns []*Connection, projectIDs []int64) (map[int64]map[int64]models.ProjectReadAccess, error) {
	byUser := make(map[int64]map[int64]models.ProjectReadAccess, len(conns))
	userIDs := make([]int64, 0, len(conns))
	for _, conn := range conns {
		userID := conn.UserID()
		if _, seen := byUser[userID]; seen {
			continue
		}
		byUser[userID] = make(map[int64]models.ProjectReadAccess, len(projectIDs))
		userIDs = append(userIDs, userID)
	}

	for _, projectID := range projectIDs {
		access, err := models.GetProjectReadAccess(s, projectID, userIDs)
		if err != nil {
			return nil, err
		}
		for userID, userAccess := range access {
			byUser[userID][projectID] = userAccess
		}
	}
	return byUser, nil
}

// resyncFollowers makes everyone following the change refresh, because they missed a message.
func (h *Hub) resyncFollowers(change taskChange) {
	resync(h.connectionsForScopes(change.scopes()...))
}

func resync(conns []*Connection) {
	for _, conn := range conns {
		conn.close(websocket.StatusTryAgainLater, "missed a change")
	}
}
