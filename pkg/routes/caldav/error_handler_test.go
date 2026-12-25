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

package caldav_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/routes"
	"code.vikunja.io/api/pkg/routes/caldav"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func answerFor(method string, err error) *httptest.ResponseRecorder {
	e := echo.New()
	e.HTTPErrorHandler = routes.CreateHTTPErrorHandler(e, false)
	e.Add(method, "/dav/projects/1", caldav.AnswerPreconditions(func(*echo.Context) error {
		return fmt.Errorf("listing: %w", err)
	}))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(method, "/dav/projects/1", nil))
	return rec
}

func TestErrorsAnswerThroughTheAppErrorHandler(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"not found", caldavpkg.ErrNotFound, http.StatusNotFound},
		{"models not found", models.ErrProjectDoesNotExist{ID: 1}, http.StatusNotFound},
		{"failed If-Match", caldavpkg.ErrPreconditionFailed, http.StatusPreconditionFailed},
		{"calendar data too large", caldavpkg.ErrVCalendarTooLarge, http.StatusRequestEntityTooLarge},
		{"body too large", caldav.ErrBodyTooLarge, http.StatusRequestEntityTooLarge},
		{"too many property parameters", caldavpkg.ErrTooManyPropertyParameters, http.StatusBadRequest},
		{"malformed body", caldav.ErrMalformedBody, http.StatusBadRequest},
		{"invalid data", models.ErrInvalidData{Message: "no"}, http.StatusBadRequest},
		{"forbidden", caldav.ErrForbidden, http.StatusForbidden},
		{"unknown", errors.New("database is gone"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := answerFor(http.MethodGet, tc.err)
			assert.Equal(t, tc.status, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Type"), "application/json")
		})
	}

	t.Run("HEAD has no body", func(t *testing.T) {
		rec := answerFor(http.MethodHead, caldavpkg.ErrNotFound)
		assert.Equal(t, http.StatusNotFound, rec.Code)
		assert.Empty(t, rec.Body.String())
	})
}

func TestPreconditionsAnswer403WithTheDAVError(t *testing.T) {
	cases := []struct {
		name         string
		err          error
		precondition string
	}{
		{"uid conflict", caldavpkg.ErrUIDConflict, "no-uid-conflict"},
		{"missing uid", caldavpkg.ErrMissingUID, "valid-calendar-object-resource"},
		{"validation", models.InvalidFieldError([]string{"title"}), "valid-calendar-object-resource"},
		{"empty task", models.ErrTaskCannotBeEmpty{}, "valid-calendar-object-resource"},
		{"table budget", richtext.ErrTooManyTableCells, "valid-calendar-object-resource"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := answerFor(http.MethodPut, tc.err)
			require.Equal(t, http.StatusForbidden, rec.Code)
			assert.Contains(t, rec.Header().Get("Content-Type"), "application/xml")
			assert.Contains(t, rec.Body.String(), "<D:error")
			assert.Contains(t, rec.Body.String(), tc.precondition)
		})
	}
}
