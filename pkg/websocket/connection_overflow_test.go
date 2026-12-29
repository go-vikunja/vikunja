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
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const overflowEvent = "timer.updated"

type numberedMessage struct {
	Event string `json:"event"`
	Data  struct {
		Number  int    `json:"number"`
		Padding string `json:"padding"`
	} `json:"data"`
}

func dialSubscribed(t *testing.T, url, sessionID string) *websocket.Conn {
	t.Helper()
	c, reply := dialAndAuth(t, url, userToken(t, 1, sessionID))
	require.Equal(t, ActionAuthSuccess, reply.Action)
	c.SetReadLimit(1 << 20)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	require.NoError(t, wsjson.Write(ctx, c, IncomingMessage{Action: ActionSubscribe, Event: overflowEvent}))
	require.Eventually(t, func() bool {
		conn := findConnection(sessionID)
		return conn != nil && conn.IsSubscribed(overflowEvent)
	}, 2*time.Second, 10*time.Millisecond)
	return c
}

func findConnection(sessionID string) *Connection {
	GetHub().mu.RLock()
	defer GetHub().mu.RUnlock()
	for _, conn := range GetHub().connections[1] {
		if conn.SessionID() == sessionID {
			return conn
		}
	}
	return nil
}

func readNumbered(ctx context.Context, c *websocket.Conn) (int, error) {
	var msg numberedMessage
	err := wsjson.Read(ctx, c, &msg)
	return msg.Data.Number, err
}

// Publishes far more than the kernel's socket buffers and the send buffer can hold together.
func publishFlood(afterEach func(number int)) {
	padding := strings.Repeat("x", 64*1024)
	for number := range 1000 {
		GetHub().PublishForUser(1, overflowEvent, map[string]any{"number": number, "padding": padding})
		afterEach(number)
	}
}

func TestConnectionOverflow(t *testing.T) {
	t.Run("a stuck client is closed without affecting the user's other connection", func(t *testing.T) {
		setupDBTest(t)
		url := startSocketServer(t)
		dialSubscribed(t, url, sessionUser1A) // never reads
		healthy := dialSubscribed(t, url, sessionUser1B)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		goroutines := runtime.NumGoroutine()
		publishFlood(func(number int) {
			received, err := readNumbered(ctx, healthy)
			require.NoError(t, err)
			require.Equal(t, number, received)
		})
		assert.Less(t, runtime.NumGoroutine(), goroutines+50, "every overflowing message spawned a goroutine")

		// Shorter than writeTimeout, which would end the connection as well.
		require.Eventually(t, func() bool {
			return findConnection(sessionUser1A) == nil
		}, 8*time.Second, 50*time.Millisecond)
		assert.NotNil(t, findConnection(sessionUser1B))
		assertOpen(t, healthy, 1)
	})
	t.Run("a client that catches up is told to retry and sees no gap before the close", func(t *testing.T) {
		setupDBTest(t)
		url := startSocketServer(t)
		slow := dialSubscribed(t, url, sessionUser1A)

		publishFlood(func(int) {})

		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		for expected := 0; ; expected++ {
			received, err := readNumbered(ctx, slow)
			if err != nil {
				assert.Equal(t, websocket.StatusTryAgainLater, websocket.CloseStatus(err), "unexpected close: %v", err)
				break
			}
			require.Equal(t, expected, received)
		}
		assertUnregistered(t, 1)
	})
}
