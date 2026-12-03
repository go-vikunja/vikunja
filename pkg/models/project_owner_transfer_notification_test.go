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

package models

import (
	"testing"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
)

func TestTransferProjectOwnership_Notification(t *testing.T) {
	adminActionsSetup(t)
	events.Fake()
	notifications.Fake()
	t.Cleanup(notifications.Unfake)

	events.TestListener(t, &ProjectOwnerTransferredEvent{
		Project:    &Project{ID: transferProjectID, Title: "Test3"},
		Doer:       &user.User{ID: 3, Username: "user3"},
		OldOwnerID: 3,
		NewOwnerID: 2,
	}, &SendProjectOwnerTransferredNotification{})

	notifications.AssertSent(t, &ProjectOwnerTransferredNotification{})
}

func TestProjectOwnerTransferredNotificationText(t *testing.T) {
	n := &ProjectOwnerTransferredNotification{
		Doer:    &user.User{Username: "alice"},
		Project: &Project{ID: 5, Title: "Plans"},
	}
	assert.Equal(t, `alice transferred ownership of the project "Plans" to you`, n.ToTitle("en"))
}
