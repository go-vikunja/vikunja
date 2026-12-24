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
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExchangeOAuthCode_RetriesOn500(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		assert.Equal(t, "code", r.FormValue("code"))
		_, _ = w.Write([]byte(`{"access_token":"token"}`))
	}))
	defer server.Close()

	token, err := ExchangeOAuthCode("service", "a token", server.URL, url.Values{"code": {"code"}})
	require.NoError(t, err)
	assert.Equal(t, "token", token)
	assert.EqualValues(t, 3, attempts.Load())
}

func TestExchangeOAuthCode_GivesUpAfter3Retries(t *testing.T) {
	var attempts atomic.Int32
	expectedBody := "Internal Server Error: database connection failed"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(expectedBody))
	}))
	defer server.Close()

	_, err := ExchangeOAuthCode("service", "a token", server.URL, url.Values{"code": {"code"}})
	var upstreamErr *ErrUpstreamRequestFailed
	require.ErrorAs(t, err, &upstreamErr)
	assert.Equal(t, http.StatusInternalServerError, upstreamErr.StatusCode)
	assert.Equal(t, expectedBody, upstreamErr.Body)
	assert.EqualValues(t, 3, attempts.Load())
}

func TestExchangeOAuthCode_DoesNotRetryOn4xx(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("expired"))
	}))
	defer server.Close()

	_, err := ExchangeOAuthCode("service", "a token", server.URL, url.Values{"code": {"code"}})
	require.EqualError(t, err, "could not get a token: service api error: status code: 400, response was: expired")
	assert.EqualValues(t, 1, attempts.Load())
}

func TestExchangeOAuthCode_RejectsEmptyToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"error":"bad_authorization_code"}`))
	}))
	defer server.Close()

	_, err := ExchangeOAuthCode("service", "a token", server.URL, url.Values{"code": {"code"}})
	require.EqualError(t, err, "could not get a token: the service response has no token")
}

func TestDecodeJSONLimited(t *testing.T) {
	type payload struct {
		A string `json:"a"`
	}

	t.Run("fits", func(t *testing.T) {
		out := &payload{}
		require.NoError(t, decodeJSONLimited(strings.NewReader(`{"a":"x"}`), out, 64))
		assert.Equal(t, "x", out.A)
	})
	t.Run("exactly at the limit", func(t *testing.T) {
		body := `{"a":"x"}`
		require.NoError(t, decodeJSONLimited(strings.NewReader(body), &payload{}, int64(len(body))))
	})
	t.Run("one byte over the limit", func(t *testing.T) {
		body := `{"a":"x"}`
		require.ErrorIs(t, decodeJSONLimited(strings.NewReader(body), &payload{}, int64(len(body)-1)), ErrResponseTooLarge)
	})
	t.Run("truncated", func(t *testing.T) {
		require.ErrorIs(t, decodeJSONLimited(strings.NewReader(`{"a":"xxxxxxxxxx"}`), &payload{}, 4), ErrResponseTooLarge)
	})
}
