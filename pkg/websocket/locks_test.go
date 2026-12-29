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
	"time"

	"github.com/stretchr/testify/assert"
)

func TestLockTask(t *testing.T) {
	t.Run("the same task waits", func(t *testing.T) {
		unlock := lockTask(42)
		acquired := make(chan struct{})
		go func() {
			defer lockTask(42)()
			close(acquired)
		}()

		select {
		case <-acquired:
			t.Error("second lock on the same task must wait")
		case <-time.After(50 * time.Millisecond):
		}

		unlock()
		select {
		case <-acquired:
		case <-time.After(5 * time.Second):
			t.Fatal("lock was not released")
		}
	})

	t.Run("another task does not wait", func(t *testing.T) {
		defer lockTask(42)()
		acquired := make(chan struct{})
		go func() {
			defer lockTask(43)()
			close(acquired)
		}()

		select {
		case <-acquired:
		case <-time.After(5 * time.Second):
			t.Fatal("a different task must not wait")
		}
	})

	t.Run("accepts any id", func(t *testing.T) {
		assert.NotPanics(t, func() {
			lockTask(-1)()
			lockTask(0)()
		})
	})
}
