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

import "sync"

var taskLocks [64]sync.Mutex

// lockTask orders loading and queueing per task, so a later message never carries older state.
// Tasks sharing a slot wait for each other, so never hold two.
func lockTask(id int64) (unlock func()) {
	// #nosec G115 -- a negative id only needs some slot
	mu := &taskLocks[uint64(id)%uint64(len(taskLocks))]
	mu.Lock()
	return mu.Unlock
}
