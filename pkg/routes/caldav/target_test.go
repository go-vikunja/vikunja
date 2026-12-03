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

package caldav

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func resolveFor[T target](t *testing.T, resolve func(*echo.Context, *user.User) (T, error), path string, params echo.PathValues) (T, error) {
	t.Helper()
	c := echo.New().NewContext(httptest.NewRequest(http.MethodGet, path, nil), httptest.NewRecorder())
	if params != nil {
		c.SetPathValues(params)
	}
	return resolve(c, caldavFilterUser)
}

// statusOf reads an error's status the way the app's error handler does.
func statusOf(err error) int {
	var processor web.HTTPErrorProcessor
	if errors.As(err, &processor) {
		return processor.HTTPError().HTTPCode
	}
	var coder echo.HTTPStatusCoder
	if errors.As(err, &coder) {
		return coder.StatusCode()
	}
	return http.StatusInternalServerError
}

func requireNotFound(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	assert.Equal(t, http.StatusNotFound, statusOf(err), "got %v", err)
}

func TestResolveTarget(t *testing.T) {
	t.Run("task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		// The task param is ignored: routers disagree on whether it arrives decoded.
		got, err := resolveFor(t, resolveTask, "/dav/projects/36/uid-caldav-test", taskParams(36, "decoy"))
		require.NoError(t, err)
		assert.Equal(t, "uid-caldav-test", got.uid)
		assert.Equal(t, int64(36), got.collection.calendar.Project().ID)
	})

	// PostgreSQL refuses such text in a query instead of matching nothing.
	t.Run("task UID with NUL or invalid UTF-8", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		for _, name := range []string{
			"a%00b.ics",
			"a%FFb.ics",
		} {
			_, err := resolveFor(t, resolveTask, "/dav/projects/36/"+name, taskParams(36, "decoy"))
			requireNotFound(t, err)
		}
	})
}
