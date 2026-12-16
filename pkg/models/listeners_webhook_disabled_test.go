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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookListener_ChecksOwnerAccess(t *testing.T) {
	f := setupAccessLoss(t)
	_, err := f.s.ID(f.webhookC).Cols("owner_id").Update(&Webhook{OwnerID: f.owner.ID})
	require.NoError(t, err)
	createdByOwner := &Webhook{
		ProjectID:   f.child.ID,
		CreatedByID: f.owner.ID,
		OwnerID:     f.member.ID,
		TargetURL:   "https://example.com/owned-by-member",
		Events:      []string{"task.updated"},
	}
	_, err = f.s.Insert(createdByOwner)
	require.NoError(t, err)
	require.NoError(t, f.s.Commit())

	events.ClearDispatchedEvents()
	events.TestListener(t, &TaskUpdatedEvent{
		Task: f.task,
		Doer: f.owner,
	}, &WebhookListener{EventName: "task.updated"})
	deliveries := webhookDeliveriesByID(t)
	assert.Contains(t, deliveries, f.webhookC)
	assert.NotContains(t, deliveries, createdByOwner.ID)
}
