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

package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/getsentry/sentry-go"
	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestSentryMiddlewareRepanicsWithoutEventID(t *testing.T) {
	// A hub without a client drops every event.
	hub := sentry.NewHub(nil, sentry.NewScope())
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(sentry.SetHubOnContext(req.Context(), hub))
	c := echo.New().NewContext(req, httptest.NewRecorder())

	handler := SentryMiddleware()(func(*echo.Context) error {
		panic("boom")
	})

	assert.PanicsWithValue(t, "boom", func() {
		_ = handler(c)
	})
}
