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
	"context"
	"maps"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newAuthenticatedConnection() *Connection {
	conn := NewConnection(nil, NewHub())
	conn.userID = 1
	conn.authenticated = true
	return conn
}

func subscribe(conn *Connection, event string) {
	conn.handleMessage(context.Background(), IncomingMessage{
		Action: ActionSubscribe,
		Event:  event,
	})
}

func assertNextMessage(t *testing.T, conn *Connection, expected OutgoingMessage) {
	t.Helper()
	select {
	case msg := <-conn.send:
		assert.Equal(t, expected, msg)
	default:
		t.Fatalf("no message queued, expected %+v", expected)
	}
}

func subscribedTo(scope string) OutgoingMessage {
	return OutgoingMessage{
		Action: ActionSubscribed,
		Event:  scope,
	}
}

func fillSubscriptions(t *testing.T, conn *Connection) {
	t.Helper()
	for id := int64(1); id <= maxSubscriptions; id++ {
		subscribe(conn, projectScope(id))
		assertNextMessage(t, conn, subscribedTo(projectScope(id)))
	}
}

func TestScopeNames(t *testing.T) {
	assert.Equal(t, "project:12", projectScope(12))
	assert.Equal(t, "task:42", taskScope(42))
}

func TestIsScope(t *testing.T) {
	for _, scope := range []string{
		"projects",
		"tasks",
		"project:1",
		"task:42",
		"task:9223372036854775807",
	} {
		assert.True(t, isScope(scope), "%q must be a scope", scope)
	}

	for _, event := range []string{
		"",
		"project",
		"task",
		"project:",
		"task:",
		":1",
		"projects:1",
		"tasks:1",
		"comment:1",
		"Project:1",
		"project:0",
		"project:-1",
		"project:+1",
		"project:01",
		"project:1.0",
		"project:1e3",
		"project:1_000",
		"project:0x1",
		"project: 1",
		"project:1 ",
		"project:1:2",
		"project:abc",
		"project:\u0661",
		"project:9223372036854775808",
		"notification.created",
	} {
		assert.False(t, isScope(event), "%q must not be a scope", event)
	}
}

func TestConnectionAcknowledgesScopes(t *testing.T) {
	for _, scope := range []string{"projects", "tasks", "project:12", "task:42"} {
		t.Run(scope, func(t *testing.T) {
			conn := newAuthenticatedConnection()

			subscribe(conn, scope)

			assert.True(t, conn.IsSubscribed(scope))
			assertNextMessage(t, conn, subscribedTo(scope))
			assert.Empty(t, conn.send)
		})
	}
}

func TestConnectionDoesNotAcknowledgeEvents(t *testing.T) {
	for event := range validEvents {
		t.Run(event, func(t *testing.T) {
			conn := newAuthenticatedConnection()

			subscribe(conn, event)

			assert.True(t, conn.IsSubscribed(event))
			assert.Empty(t, conn.send)
		})
	}
}

func TestConnectionKeepsOverlappingScopesApart(t *testing.T) {
	conn := newAuthenticatedConnection()
	for _, scope := range []string{"tasks", "project:12", "task:12"} {
		subscribe(conn, scope)
		assertNextMessage(t, conn, subscribedTo(scope))
	}

	conn.handleMessage(context.Background(), IncomingMessage{
		Action: ActionUnsubscribe,
		Event:  "project:12",
	})

	assert.Empty(t, conn.send)
	assert.False(t, conn.IsSubscribed("project:12"))
	assert.True(t, conn.IsSubscribed("tasks"))
	assert.True(t, conn.IsSubscribed("task:12"))
}

func TestConnectionInvalidScopeChangesNothing(t *testing.T) {
	conn := newAuthenticatedConnection()
	conn.Subscribe("project:1")
	conn.Subscribe("notification.created")
	before := maps.Clone(conn.subscriptions)

	for _, event := range []string{"project:01", "project:0", "task:abc"} {
		subscribe(conn, event)
		assertNextMessage(t, conn, OutgoingMessage{
			Error: "invalid_event",
			Event: event,
		})
	}

	assert.Equal(t, before, conn.subscriptions)
	assert.Empty(t, conn.send)
}

func TestConnectionLimitsSubscriptions(t *testing.T) {
	t.Run("rejects a new scope or event above the limit", func(t *testing.T) {
		conn := newAuthenticatedConnection()
		fillSubscriptions(t, conn)

		for _, event := range []string{"task:1", "notification.created"} {
			subscribe(conn, event)
			assertNextMessage(t, conn, OutgoingMessage{
				Error: "too_many_subscriptions",
				Event: event,
			})
			assert.False(t, conn.IsSubscribed(event))
		}
		assert.Len(t, conn.subscriptions, maxSubscriptions)
	})
	t.Run("acknowledges an existing scope again at the limit", func(t *testing.T) {
		conn := newAuthenticatedConnection()
		fillSubscriptions(t, conn)

		subscribe(conn, "project:1")

		assertNextMessage(t, conn, subscribedTo("project:1"))
		assert.Len(t, conn.subscriptions, maxSubscriptions)
	})
	t.Run("unsubscribing makes room", func(t *testing.T) {
		conn := newAuthenticatedConnection()
		fillSubscriptions(t, conn)
		conn.handleMessage(context.Background(), IncomingMessage{
			Action: ActionUnsubscribe,
			Event:  "project:1",
		})

		subscribe(conn, "task:1")

		assertNextMessage(t, conn, subscribedTo("task:1"))
	})
	t.Run("holds under concurrent subscribes", func(t *testing.T) {
		conn := newAuthenticatedConnection()
		var accepted atomic.Int64
		var wg sync.WaitGroup
		for id := int64(1); id <= 4*maxSubscriptions; id++ {
			wg.Go(func() {
				if conn.Subscribe(taskScope(id)) {
					accepted.Add(1)
				}
			})
		}
		wg.Wait()

		assert.EqualValues(t, maxSubscriptions, accepted.Load())
		assert.Len(t, conn.subscriptions, maxSubscriptions)
	})
}

func TestConnectionRequiresAuthForScopes(t *testing.T) {
	conn := NewConnection(nil, NewHub())

	subscribe(conn, "project:1")

	assertNextMessage(t, conn, OutgoingMessage{Error: "auth_required"})
	assert.False(t, conn.IsSubscribed("project:1"))
}

func TestConnectionReauthKeepsScopes(t *testing.T) {
	setupDBTest(t)
	url := startSocketServer(t)
	c, _ := dialAndAuth(t, url, userToken(t, 1, sessionUser1A))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, scope := range []string{"tasks", "project:1"} {
		require.NoError(t, wsjson.Write(ctx, c, IncomingMessage{
			Action: ActionSubscribe,
			Event:  scope,
		}))
		var ack OutgoingMessage
		require.NoError(t, wsjson.Read(ctx, c, &ack))
		require.Equal(t, subscribedTo(scope), ack)
	}

	reply, err := reauth(t, c, userToken(t, 1, sessionUser1A))
	require.NoError(t, err)
	require.Equal(t, ActionAuthSuccess, reply.Action)

	GetHub().mu.RLock()
	defer GetHub().mu.RUnlock()
	require.Len(t, GetHub().connections[1], 1)
	for _, scope := range []string{"tasks", "project:1"} {
		assert.True(t, GetHub().connections[1][0].IsSubscribed(scope), "%s must survive token renewal", scope)
	}
}
