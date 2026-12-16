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

package caldavtests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuth(t *testing.T) {
	t.Run("No auth returns 401", func(t *testing.T) {
		e := setupTestEnv(t)

		req := httptest.NewRequest(http.MethodGet, "/dav/projects/36", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code,
			"Request without auth should return 401")
	})

	t.Run("Wrong password returns 401", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavRequest(t, e, http.MethodGet, "/dav/projects/36", "", map[string]string{
			"Authorization": basicAuthHeader(testuser15.Username, "wrongpassword"),
		})

		assert.Equal(t, http.StatusUnauthorized, rec.Code,
			"Wrong password should return 401")
	})

	t.Run("Password of a user with TOTP enabled returns 401", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavRequest(t, e, http.MethodGet, "/dav/projects/36", "", map[string]string{
			"Authorization": basicAuthHeader("user10", fixturePassword),
		})

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})

	t.Run("Nonexistent user returns 401", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavRequest(t, e, http.MethodGet, "/dav/projects/36", "", map[string]string{
			"Authorization": basicAuthHeader("nonexistent_user", fixturePassword),
		})

		assert.Equal(t, http.StatusUnauthorized, rec.Code,
			"Nonexistent user should return 401")
	})

	t.Run("Empty Authorization header returns 401", func(t *testing.T) {
		e := setupTestEnv(t)

		req := httptest.NewRequest(http.MethodGet, "/dav/projects/36", nil)
		req.Header.Set("Authorization", "")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code,
			"Empty auth header should return 401")
	})

	t.Run("Auth on /.well-known/caldav", func(t *testing.T) {
		e := setupTestEnv(t)

		// Without auth
		req := httptest.NewRequest("PROPFIND", "/.well-known/caldav", strings.NewReader(PropfindCurrentUserPrincipal))
		req.Header.Set("Depth", "0")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusUnauthorized, rec.Code,
			"/.well-known/caldav without auth should return 401")
	})

	t.Run("Tokens", func(t *testing.T) {
		principal := func(t *testing.T, e *echo.Echo, username, password string) int {
			rec := caldavRequest(t, e, "PROPFIND", "/dav/principals/"+username+"/", PropfindCurrentUserPrincipal, map[string]string{
				"Authorization": basicAuthHeader(username, password),
				"Depth":         "0",
			})
			return rec.Code
		}

		t.Run("CalDAV token of a user with TOTP enabled", func(t *testing.T) {
			assert.Equal(t, http.StatusMultiStatus, principal(t, setupTestEnv(t), "user10", "caldavtesttoken"))
		})

		t.Run("CalDAV token of a user without TOTP", func(t *testing.T) {
			e := setupTestEnv(t)
			hash, err := user.HashPassword("legacycaldavtoken")
			require.NoError(t, err)
			s := db.NewSession()
			defer s.Close()
			_, err = s.Insert(&user.Token{UserID: testuser1.ID, Kind: user.TokenCaldavAuth, Token: hash})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			assert.Equal(t, http.StatusMultiStatus, principal(t, e, testuser1.Username, "legacycaldavtoken"))
		})

		t.Run("API token with caldav permission", func(t *testing.T) {
			assert.Equal(t, http.StatusMultiStatus, principal(t, setupTestEnv(t), "user15", "tk_caldav_api_token_test_00000000aabbccdd"))
		})

		t.Run("API token without caldav permission returns 401", func(t *testing.T) {
			assert.Equal(t, http.StatusUnauthorized, principal(t, setupTestEnv(t), "user15", "tk_nocaldav_token_test_000000005678efab"))
		})
	})
}
