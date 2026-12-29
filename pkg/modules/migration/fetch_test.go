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

package migration

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/utils"
	"github.com/stretchr/testify/require"
)

func TestJSONReader(t *testing.T) {
	for _, tc := range []struct {
		name     string
		status   int
		body     string
		err      error
		attempts int
	}{
		{name: "empty", status: 200, attempts: 3},
		{name: "truncated", status: 200, body: `{"a":`, attempts: 3},
		{name: "malformed", status: 200, body: `{"a":!}`, attempts: 1},
		{name: "wrong shape", status: 200, body: `[]`, attempts: 1},
		{name: "auth", status: 401, body: "secret", attempts: 1},
		{name: "not found", status: 404, attempts: 1},
		{name: "rate limited", status: 429, attempts: 3},
		{name: "unavailable", status: 503, body: "secret", attempts: 3},
		{name: "connection reset", err: syscall.ECONNRESET, attempts: 3},
		{name: "redirect", err: ErrRedirectRefused, attempts: 1},
		{name: "cancelled", err: context.Canceled, attempts: 1},
		{name: "permanent", err: errors.Join(utils.ErrDoNotRetry, io.ErrUnexpectedEOF), attempts: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls int
			var waits []time.Duration
			reader := JSONReader{
				Do: func(req *http.Request) (*http.Response, error) {
					calls++
					if tc.err != nil {
						return nil, &url.Error{
							URL: req.URL.String(),
							Err: tc.err,
						}
					}
					return &http.Response{
						StatusCode: tc.status,
						Body:       io.NopCloser(strings.NewReader(tc.body)),
					}, nil
				},
				Sleep: func(_ context.Context, d time.Duration) error {
					waits = append(waits, d)
					return nil
				},
			}
			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.com/?key=secret", nil)
			require.NoError(t, err)
			err = reader.FetchReadOnly(req, "test lists", DecodeResponse(&struct{}{}))
			require.Error(t, err)
			require.NotContains(t, err.Error(), "secret")
			require.ErrorContains(t, err, "test lists")
			require.Equal(t, tc.attempts, calls)
			if tc.attempts == 3 {
				require.Equal(t, []time.Duration{time.Millisecond, 2 * time.Millisecond}, waits)
			} else {
				require.Empty(t, waits)
			}
			if tc.status == 200 {
				require.ErrorContains(t, err, "HTTP 200")
				require.ErrorContains(t, err, "bytes read")
			}
		})
	}
}

func TestJSONReaderMixedFailures(t *testing.T) {
	var waits []time.Duration
	var calls int
	reader := JSONReader{
		Do: func(_ *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				return nil, io.ErrUnexpectedEOF
			}
			if calls == 2 {
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Header:     http.Header{"Retry-After": {"7"}},
					Body:       http.NoBody,
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"a":`)),
			}, nil
		},
		Sleep: func(_ context.Context, d time.Duration) error {
			waits = append(waits, d)
			return nil
		},
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.com/", nil)
	require.NoError(t, err)
	err = reader.FetchReadOnly(req, "test lists", DecodeResponse(&struct{}{}))
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.ErrorContains(t, err, "5 bytes read")
	require.Equal(t, 3, calls)
	require.Equal(t, []time.Duration{time.Millisecond, 7 * time.Second}, waits)
}
