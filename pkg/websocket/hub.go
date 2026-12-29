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
	"slices"
	"sync"

	"code.vikunja.io/api/pkg/log"

	"github.com/coder/websocket"
)

// Hub maintains the set of active connections and delivers messages to them.
type Hub struct {
	mu          sync.RWMutex
	connections map[int64][]*Connection // userID -> connections
}

// NewHub creates a new Hub.
func NewHub() *Hub {
	return &Hub{
		connections: make(map[int64][]*Connection),
	}
}

// Register adds a connection to the hub.
func (h *Hub) Register(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connections[conn.userID] = append(h.connections[conn.userID], conn)
	log.Debugf("WebSocket: registered connection for user %d (total: %d)", conn.userID, len(h.connections[conn.userID]))
}

// Unregister removes a connection from the hub.
func (h *Hub) Unregister(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	conns := h.connections[conn.userID]
	for i, c := range conns {
		if c == conn {
			h.connections[conn.userID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	remaining := len(h.connections[conn.userID])
	if remaining == 0 {
		delete(h.connections, conn.userID)
	}
	log.Debugf("WebSocket: unregistered connection for user %d (remaining: %d)", conn.userID, remaining)
}

func (h *Hub) DisconnectSession(userID int64, sessionID string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, conn := range h.connections[userID] {
		if conn.SessionID() == sessionID {
			conn.close(websocket.StatusPolicyViolation, "session revoked")
		}
	}
}

func (h *Hub) DisconnectUser(userID int64) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, conn := range h.connections[userID] {
		conn.close(websocket.StatusPolicyViolation, "session revoked")
	}
}

// PublishForUser sends an event to all connections of a specific user that are subscribed to the given event.
func (h *Hub) PublishForUser(userID int64, event string, data any) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	conns := h.connections[userID]
	msg := OutgoingMessage{
		Event: event,
		Data:  data,
	}

	for _, conn := range conns {
		if !conn.IsSubscribed(event) {
			continue
		}
		conn.enqueue(msg)
	}
}

// connectionsForScopes returns every connection subscribed to at least one of the scopes, once.
func (h *Hub) connectionsForScopes(scopes ...string) []*Connection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var matching []*Connection
	for _, conns := range h.connections {
		for _, conn := range conns {
			if slices.ContainsFunc(scopes, conn.IsSubscribed) {
				matching = append(matching, conn)
			}
		}
	}
	return matching
}

// connectionsWithScope returns the user's connections subscribed to any scope, whichever it is.
func (h *Hub) connectionsWithScope(userID int64) []*Connection {
	h.mu.RLock()
	defer h.mu.RUnlock()

	var matching []*Connection
	for _, conn := range h.connections[userID] {
		if conn.hasScope() {
			matching = append(matching, conn)
		}
	}
	return matching
}
