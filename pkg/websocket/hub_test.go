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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHubRegisterUnregister(t *testing.T) {
	h := NewHub()
	conn := &Connection{
		userID:        1,
		subscriptions: make(map[string]bool),
		send:          make(chan OutgoingMessage, 16),
	}
	h.Register(conn)
	assert.Len(t, h.connections[1], 1)

	h.Unregister(conn)
	assert.Empty(t, h.connections[1])
	_, exists := h.connections[1]
	assert.False(t, exists, "map entry should be deleted when last connection is removed")
}

func TestHubPublishToSubscribedConnection(t *testing.T) {
	h := NewHub()
	conn := &Connection{
		userID:        1,
		subscriptions: make(map[string]bool),
		send:          make(chan OutgoingMessage, 16),
	}
	h.Register(conn)
	conn.subscriptions["notification.created"] = true

	h.PublishForUser(1, "notification.created", map[string]string{"id": "1"})

	msg := <-conn.send
	assert.Equal(t, "notification.created", msg.Event)
}

func TestHubPublishSkipsUnsubscribedConnection(t *testing.T) {
	h := NewHub()
	conn := &Connection{
		userID:        1,
		subscriptions: make(map[string]bool),
		send:          make(chan OutgoingMessage, 16),
	}
	h.Register(conn)
	// Not subscribed to "notification.created"

	h.PublishForUser(1, "notification.created", map[string]string{"id": "1"})

	assert.Empty(t, conn.send)
}

func TestHubPublishSkipsOtherUsers(t *testing.T) {
	h := NewHub()
	conn := &Connection{
		userID:        2,
		subscriptions: make(map[string]bool),
		send:          make(chan OutgoingMessage, 16),
	}
	h.Register(conn)
	conn.subscriptions["notification.created"] = true

	h.PublishForUser(1, "notification.created", map[string]string{"id": "1"})

	assert.Empty(t, conn.send)
}

func TestHubConnectionsForScopes(t *testing.T) {
	h := NewHub()
	newConn := func(userID int64, scopes ...string) *Connection {
		conn := &Connection{
			userID:        userID,
			subscriptions: make(map[string]bool),
			send:          make(chan OutgoingMessage, 16),
		}
		for _, scope := range scopes {
			conn.subscriptions[scope] = true
		}
		h.Register(conn)
		return conn
	}
	both := newConn(1, "project:12", "task:42")
	sameUserElsewhere := newConn(1, "project:99")
	otherUser := newConn(2, "tasks")
	newConn(3)

	assert.ElementsMatch(t, []*Connection{
		both,
		otherUser,
	}, h.connectionsForScopes("tasks", "task:42", "project:12"))
	assert.ElementsMatch(t, []*Connection{sameUserElsewhere}, h.connectionsForScopes("project:99"))
	assert.Empty(t, h.connectionsForScopes("project:1"))
	assert.Empty(t, h.connectionsForScopes())
}

func TestHubConnectionsWithScope(t *testing.T) {
	h := NewHub()
	newConn := func(userID int64, events ...string) *Connection {
		conn := NewConnection(nil, h)
		conn.userID = userID
		for _, event := range events {
			conn.subscriptions[event] = true
		}
		h.Register(conn)
		return conn
	}
	task := newConn(1, "task:42")
	mixed := newConn(1, "notification.created", "projects")
	newConn(1, "notification.created", "timer.created")
	newConn(1)
	newConn(2, "tasks")

	assert.Equal(t, []*Connection{
		task,
		mixed,
	}, h.connectionsWithScope(1))
	assert.Empty(t, h.connectionsWithScope(3))
}
