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

package e2etests

import (
	"context"
	"testing"

	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskUpdateWebhookE2E(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	e, err := setupE2ETestEnv(ctx)
	require.NoError(t, err)

	capture := newWebhookCapture()
	defer capture.Close()

	deleteFixtureWebhook(t)
	insertWebhook(t, models.Webhook{
		TargetURL: capture.URL(),
		Events:    []string{"task.updated"},
		ProjectID: 1,
	})

	// The full pipeline: API route → Task.Update() → DispatchOnCommit → s.Commit() →
	// DispatchPending → watermill → WebhookListener.Handle → HTTP POST
	updateTaskTitle(t, e, "E2E webhook test")

	payload := parseWebhookPayload(t, capture.waitForPayload(t))
	assert.Equal(t, "task.updated", payload["event_name"])

	data, ok := payload["data"].(map[string]interface{})
	require.True(t, ok, "payload.data should be a map")
	task, ok := data["task"].(map[string]interface{})
	require.True(t, ok, "payload.data.task should be a map")
	assert.Equal(t, "E2E webhook test", task["title"])
}
