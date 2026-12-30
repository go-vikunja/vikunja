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
	"net/http"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestWebhookFailingSiblingDoesNotBlockOthers reproduces bug #2569:
// When two webhooks are configured on a project and the first one fails,
// the second one must still receive its payload.
func TestWebhookFailingSiblingDoesNotBlockOthers(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	e, err := setupE2ETestEnv(ctx)
	require.NoError(t, err)

	good := newWebhookCapture()
	defer good.Close()
	bad := newWebhookCapture(func(int32) int { return http.StatusInternalServerError })
	defer bad.Close()

	// Explicit ids order the bad webhook (id=10) before the good one (id=11)
	// once WebhookListener.Handle applies its ORDER BY id, independent of
	// auto-increment state.
	deleteFixtureWebhook(t)
	insertWebhook(t, models.Webhook{
		ID:        10,
		TargetURL: bad.URL(),
		Events:    []string{"task.updated"},
		ProjectID: 1,
	})
	insertWebhook(t, models.Webhook{
		ID:        11,
		TargetURL: good.URL(),
		Events:    []string{"task.updated"},
		ProjectID: 1,
	})

	// Trigger task.updated — this drives the full async pipeline.
	updateTaskTitle(t, e, "2569 sibling test")

	// The good webhook MUST receive the payload, even though the bad one
	// is iterated first and fails (#2569).
	good.waitForPayload(t)
}

// TestWebhookGoodDeliveredOnceDespiteSiblingRetries verifies that when one
// webhook keeps failing and retries via the watermill middleware, a
// sibling webhook that succeeds on the first attempt is NOT re-delivered
// as a side effect of those retries.
func TestWebhookGoodDeliveredOnceDespiteSiblingRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	e, err := setupE2ETestEnv(ctx)
	require.NoError(t, err)

	good := newWebhookCapture()
	defer good.Close()
	// Always 500, so it exhausts all retries.
	bad := newWebhookCapture(func(int32) int { return http.StatusInternalServerError })
	defer bad.Close()

	deleteFixtureWebhook(t)
	insertWebhook(t, models.Webhook{
		TargetURL: good.URL(),
		Events:    []string{"task.updated"},
		ProjectID: 1,
	})
	insertWebhook(t, models.Webhook{
		TargetURL: bad.URL(),
		Events:    []string{"task.updated"},
		ProjectID: 1,
	})

	updateTaskTitle(t, e, "2569 no-duplicate test")

	// Wait long enough for the bad webhook to exhaust its retries.
	// InitEventsForTesting configures 3 retries at 50ms initial, 2x multiplier,
	// max 1s — so the total window is ~350ms. Wait 3s to be safe.
	time.Sleep(3 * time.Second)

	got := good.hits.Load()
	assert.Equal(t, int32(1), got,
		"good webhook should be delivered exactly once; got %d deliveries", got)

	// The bad webhook should have been retried by the watermill retry
	// middleware. We assert at least 3 attempts (1 initial + 2 retries) to
	// prove retries actually fired — we don't assert an exact count because
	// watermill's gochannel pubsub resends nacked messages, so a permanently
	// failing delivery runs through multiple retry cycles within the wait
	// window rather than stopping at MaxRetries+1.
	gotBad := bad.hits.Load()
	assert.GreaterOrEqual(t, gotBad, int32(3),
		"bad webhook should be retried at least 3 times; got %d", gotBad)
}

// TestWebhookFlakyRetriesSucceed verifies that a webhook which fails a
// couple of times before succeeding is eventually delivered via the
// watermill retry middleware — proving that returning an error from the
// delivery listener still triggers retries.
func TestWebhookFlakyRetriesSucceed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	e, err := setupE2ETestEnv(ctx)
	require.NoError(t, err)

	flaky := newWebhookCapture(func(hit int32) int {
		if hit < 3 {
			return http.StatusInternalServerError
		}
		return http.StatusOK
	})
	defer flaky.Close()

	deleteFixtureWebhook(t)
	insertWebhook(t, models.Webhook{
		TargetURL: flaky.URL(),
		Events:    []string{"task.updated"},
		ProjectID: 1,
	})

	updateTaskTitle(t, e, "2569 flaky test")

	// The third attempt succeeds.
	for range 3 {
		flaky.waitForPayload(t)
	}

	// A little grace for any late in-flight retries before we drop the server.
	time.Sleep(200 * time.Millisecond)
	assert.Equal(t, int32(3), flaky.hits.Load(),
		"expected exactly 3 attempts (2 failures + 1 success)")
}
