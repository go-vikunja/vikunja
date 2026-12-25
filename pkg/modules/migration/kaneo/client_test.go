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

package kaneo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/modules/migration"
	"code.vikunja.io/api/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	// A later test's server may reuse the port and so the limiter key.
	t.Cleanup(func() {
		kaneoLimits.Lock()
		defer kaneoLimits.Unlock()
		clear(kaneoLimits.m)
	})
	return srv
}
func TestKaneoCredentials(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		want       error
	}{
		{"ok", `[{"id":"a","name":"Acme","slug":"acme"}]`, 200, nil},
		{"empty", "[]", 200, nil},
		{"invalid", "", 401, ErrInvalidCredentials},
		{"html", "<html>", 200, ErrNoKaneo},
		{"json", `[{"unrelated":true}]`, 200, ErrNoKaneo},
		{"null", "null", 200, ErrNoKaneo},
		{"not found", "", 404, ErrNoKaneo},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			})
			m := Migrator{URL: srv.URL, Token: "secret"}
			require.ErrorIs(t, m.CheckCredentials(t.Context()), tc.want)
		})
	}
	t.Run("url suffixes", func(t *testing.T) {
		srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/prefix/api/workspace", r.URL.Path)
			assert.Equal(t, "secret", r.Header.Get("X-Api-Key"))
			fmt.Fprint(w, `[{"id":"a","name":"Acme","slug":"acme"}]`)
		})
		for _, suffix := range []string{"", "/", "/api", "/api/"} {
			m := Migrator{URL: srv.URL + "/prefix" + suffix, Token: "secret"}
			require.NoError(t, m.CheckCredentials(t.Context()), suffix)
		}
	})
	require.ErrorIs(t, (&Migrator{URL: "https://example.com"}).CheckCredentials(t.Context()), ErrInvalidConfig)
	require.ErrorIs(t, (&Migrator{Token: "secret"}).CheckCredentials(t.Context()), ErrInvalidConfig)
}
func TestKaneoRefusesCrossHostRedirect(t *testing.T) {
	other := serve(t, func(http.ResponseWriter, *http.Request) { t.Error("redirect followed") })
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, other.URL, http.StatusFound) })
	m := Migrator{URL: srv.URL, Token: "secret"}
	require.ErrorIs(t, m.CheckCredentials(t.Context()), ErrNoKaneo)
}

func TestKaneoRateLimits(t *testing.T) {
	for _, tc := range []struct {
		name    string
		headers http.Header
		want    time.Duration
	}{
		{"retry after", http.Header{"Retry-After": {"7"}}, 7 * time.Second},
		{"clamp", http.Header{"Retry-After": {"31536000"}}, time.Minute},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tries := 0
			srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
				tries++
				if tries == 1 {
					for k := range tc.headers {
						w.Header().Set(k, tc.headers.Get(k))
					}
					w.WriteHeader(429)
					return
				}
				fmt.Fprint(w, "[]")
			})
			c, err := newClient(srv.URL, "key")
			require.NoError(t, err)
			now := time.Unix(1000, 0)
			c.now = func() time.Time { return now }
			var waits []time.Duration
			c.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); now = now.Add(d); return nil }
			_, err = c.workspaces(t.Context())
			require.NoError(t, err)
			require.Equal(t, []time.Duration{tc.want}, waits)
		})
	}
}

func TestKaneoRetryAfterHoldsSharedKey(t *testing.T) {
	now := time.Unix(1000, 0)
	var throttled *client
	var calls atomic.Int32
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			// A same-key 429 lands while this request is in flight.
			_, err := throttled.workspaces(r.Context())
			assert.ErrorIs(t, err, context.Canceled)
		case 2:
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		fmt.Fprint(w, "[]")
	})
	throttled = testClient(t, srv)
	throttled.now = func() time.Time { return now }
	throttled.sleep = func(context.Context, time.Duration) error { return context.Canceled }

	other := testClient(t, srv)
	other.now = func() time.Time { return now }
	var waits []time.Duration
	other.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); now = now.Add(d); return nil }
	_, err := other.workspaces(t.Context())
	require.NoError(t, err)
	_, err = other.workspaces(t.Context())
	require.NoError(t, err)
	require.Equal(t, []time.Duration{7 * time.Second}, waits)
}

func TestKaneoPersistentRateLimitFails(t *testing.T) {
	calls := 0
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.Header().Set("Retry-After", "1")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	_, err := testClient(t, srv).workspaces(t.Context())
	var upstream *migration.ErrUpstreamRequestFailed
	require.ErrorAs(t, err, &upstream)
	require.Equal(t, http.StatusTooManyRequests, upstream.StatusCode)
	require.Equal(t, 3, calls)
}

func TestKaneoHeaderlessRateLimitBacksOff(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	c := testClient(t, srv)
	slept := false
	c.sleep = func(context.Context, time.Duration) error { slept = true; return nil }
	_, err := c.workspaces(t.Context())
	var upstream *migration.ErrUpstreamRequestFailed
	require.ErrorAs(t, err, &upstream)
	require.Equal(t, http.StatusTooManyRequests, upstream.StatusCode)
	require.True(t, slept)
}

func TestKaneoRetries(t *testing.T) {
	status := 200
	calls := 0
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(status)
		fmt.Fprint(w, "[]")
	})
	c, err := newClient(srv.URL, "key")
	require.NoError(t, err)
	var waits []time.Duration
	c.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); return nil }
	_, err = c.workspaces(t.Context())
	require.NoError(t, err)
	status = 503
	_, err = c.workspaces(t.Context())
	var upstream *migration.ErrUpstreamRequestFailed
	require.ErrorAs(t, err, &upstream)
	require.Equal(t, 503, upstream.StatusCode)
	require.Equal(t, 4, calls)
	require.Equal(t, []time.Duration{time.Second, 2 * time.Second}, waits)
	status = 401
	_, err = c.workspaces(t.Context())
	require.ErrorIs(t, err, ErrInvalidCredentials)
	require.Equal(t, 5, calls)
}

func TestKaneoClientsShareKeyLimit(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "[]") })
	now := time.Unix(1000, 0)
	var waits []time.Duration
	clients := make([]*client, 2)
	for i := range clients {
		c, err := newClient(srv.URL, "key")
		require.NoError(t, err)
		c.now = func() time.Time { return now }
		c.sleep = func(_ context.Context, d time.Duration) error { waits = append(waits, d); now = now.Add(d); return nil }
		clients[i] = c
	}
	// One request per second never lets Kaneo's window go idle, so the count never resets.
	for range 100 {
		_, err := clients[0].workspaces(t.Context())
		require.NoError(t, err)
		now = now.Add(time.Second)
	}
	_, err := clients[1].workspaces(t.Context())
	require.NoError(t, err)
	require.Equal(t, []time.Duration{59 * time.Second}, waits)
}

func TestKaneoEntityBudgetFollowsMaxItems(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "["+strings.Repeat("null,", 99)+"null]") })
	var out []any
	require.NoError(t, testClient(t, srv).get(t.Context(), "/", &out))
	old := config.MigrationMaxItems.GetInt64()
	t.Cleanup(func() { config.MigrationMaxItems.Set(old) })
	config.MigrationMaxItems.Set(1)
	var budgetErr *migration.ErrImportBudgetExceeded
	require.ErrorAs(t, testClient(t, srv).get(t.Context(), "/", &out), &budgetErr)
}

func TestKaneoCredentialWaitEndsWithRequest(t *testing.T) {
	hit := make(chan struct{})
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(429)
		close(hit)
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	result := make(chan error, 1)
	m := Migrator{URL: srv.URL, Token: "key"}
	go func() { result <- m.CheckCredentials(ctx) }()
	<-hit
	cancel()
	select {
	case err := <-result:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("credential check kept waiting after cancellation")
	}
}

func TestKaneoConnectionErrors(t *testing.T) {
	prev := utils.RetryBaseDelay
	utils.RetryBaseDelay = time.Millisecond
	t.Cleanup(func() { utils.RetryBaseDelay = prev })
	srv := serve(t, func(http.ResponseWriter, *http.Request) { t.Error("unexpected request") })
	m := Migrator{URL: srv.URL, Token: "key"}
	old := config.OutgoingRequestsAllowNonRoutableIPs.GetBool()
	t.Cleanup(func() { config.OutgoingRequestsAllowNonRoutableIPs.Set(old) })
	config.OutgoingRequestsAllowNonRoutableIPs.Set(false)
	require.ErrorIs(t, m.CheckCredentials(t.Context()), ErrHostNotAllowed)

	srv.Close()
	config.OutgoingRequestsAllowNonRoutableIPs.Set(true)
	require.ErrorIs(t, m.CheckCredentials(t.Context()), ErrUnreachable)
}

func TestKaneoIncompletePageSharesAttemptLimit(t *testing.T) {
	calls := 0
	srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		calls++
		switch calls {
		case 1:
			w.WriteHeader(http.StatusServiceUnavailable)
		case 2:
			fmt.Fprint(w, "[")
		default:
			fmt.Fprint(w, "[]")
		}
	})
	c := testClient(t, srv)
	_, err := c.workspaces(t.Context())
	require.NoError(t, err)
	require.Equal(t, 3, calls)
}
