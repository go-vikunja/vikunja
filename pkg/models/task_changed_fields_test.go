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
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookListener_StripsTaskChangeMetadata(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	events.ClearDispatchedEvents()

	event := NewTaskUpdatedEvent(
		&Task{
			ID:        1,
			ProjectID: 1,
		},
		&user.User{ID: 1},
		[]string{"project_id"},
		2,
	)
	events.TestListener(t, event, &WebhookListener{EventName: event.Name()})

	delivery := webhookDeliveriesByID(t)[1]
	require.NotNil(t, delivery)
	payload, err := json.Marshal(delivery.Payload.Data)
	require.NoError(t, err)
	var data map[string]any
	require.NoError(t, json.Unmarshal(payload, &data))
	assert.ElementsMatch(t, []string{"task", "doer", "project"}, slices.Collect(maps.Keys(data)))
}
