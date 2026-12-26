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
	"strconv"
	"strings"
)

// Scopes select which records a connection hears about, unlike event names, which select a message type.
const (
	ScopeProjects = "projects"
	ScopeTasks    = "tasks"
)

func projectScope(id int64) string {
	return "project:" + strconv.FormatInt(id, 10)
}

func taskScope(id int64) string {
	return "task:" + strconv.FormatInt(id, 10)
}

func isScope(event string) bool {
	if event == ScopeProjects || event == ScopeTasks {
		return true
	}
	_, rawID, _ := strings.Cut(event, ":")
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id < 1 {
		return false
	}
	// ParseInt accepts "+1" and "01"; comparing the rebuilt name leaves one spelling per scope.
	return event == projectScope(id) || event == taskScope(id)
}

func (c *Connection) hasScope() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for event := range c.subscriptions {
		if isScope(event) {
			return true
		}
	}
	return false
}

func (c *Connection) sendSubscribed(scope string) {
	c.enqueue(OutgoingMessage{
		Action: ActionSubscribed,
		Event:  scope,
	})
}
