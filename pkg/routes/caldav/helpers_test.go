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
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var caldavFilterUser = &user.User{
	ID:       15,
	Username: "user15",
}

func projectPath(projectID int64) string {
	return ProjectBasePath + "/" + strconv.FormatInt(projectID, 10) + "/"
}

func callCaldavHandler(t *testing.T, handler func(*echo.Context) error, u *user.User, method, path, body string, params echo.PathValues) (*httptest.ResponseRecorder, error) {
	t.Helper()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Depth", "1")
	c := echo.New().NewContext(req, rec)
	c.Set("userBasicAuth", u)
	if params != nil {
		c.SetPathValues(params)
	}

	return rec, handler(c)
}

func projectParams(projectID int64) echo.PathValues {
	return echo.PathValues{{
		Name:  "project",
		Value: strconv.FormatInt(projectID, 10),
	}}
}

func taskParams(projectID int64, uid string) echo.PathValues {
	return echo.PathValues{
		{
			Name:  "project",
			Value: strconv.FormatInt(projectID, 10),
		},
		{
			Name:  "task",
			Value: uid + ".ics",
		},
	}
}

func requireHTTPStatus(t *testing.T, want int, rec *httptest.ResponseRecorder, err error) {
	t.Helper()

	if err != nil {
		httpErr, ok := err.(*echo.HTTPError)
		require.True(t, ok, "unexpected error %v", err)
		assert.Equal(t, want, httpErr.Code)
		return
	}
	assert.Equal(t, want, rec.Code, rec.Body.String())
}
