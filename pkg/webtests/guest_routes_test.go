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

package webtests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// guestWriteUserID is the accepted guest with write on project 41.
const guestWriteUserID = 26

func guestFixtureUser(t *testing.T, id int64) *user.User {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	u, err := user.GetUserByID(s, id)
	require.NoError(t, err)
	require.True(t, u.IsGuest)
	return u
}

// guestAPIToken issues an API token carrying every advertised permission.
func guestAPIToken(t *testing.T, u *user.User) string {
	t.Helper()
	perms := models.APIPermissions{}
	for group, routes := range models.GetAPITokenRoutes() {
		for perm := range routes {
			perms[group] = append(perms[group], perm)
		}
	}
	s := db.NewSession()
	defer s.Close()
	token := &models.APIToken{Title: "guest sweep", APIPermissions: perms, ExpiresAt: u.Created.AddDate(100, 0, 0)}
	require.NoError(t, token.Create(s, u))
	require.NoError(t, s.Commit())
	return token.Token
}

func isGuestForbidden(rec *httptest.ResponseRecorder) bool {
	if rec.Code != http.StatusForbidden {
		return false
	}
	var body struct {
		Code int `json:"code"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	return body.Code == models.ErrCodeGuestRouteForbidden
}

func concreteRoutePath(path string) string {
	parts := strings.Split(path, "/")
	for i, p := range parts {
		if strings.HasPrefix(p, ":") {
			parts[i] = "1"
		}
	}
	return strings.Join(parts, "/")
}

type registeredRoute struct{ Method, Path string }

func registeredRoutes(e *echo.Echo, prefix string) (routes []registeredRoute) {
	for _, r := range e.Router().Routes() {
		if r.Method == "echo_route_not_found" || !strings.HasPrefix(r.Path, prefix) {
			continue
		}
		routes = append(routes, registeredRoute{r.Method, r.Path})
	}
	return routes
}

func TestGuestRouteSweep(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel, license.FeatureTimeTracking})
	defer license.ResetForTests()

	v2 := registeredRoutes(e, "/api/v2")
	require.NotEmpty(t, v2)
	// Routes that revoke the session go last; a revoked session 401s before the gate.
	revokesSession := func(p string) bool {
		return p == "/api/v2/logout" || p == "/api/v2/user/password" ||
			strings.HasPrefix(p, "/api/v2/user/sessions") || strings.HasPrefix(p, "/api/v2/user/deletion")
	}
	sort.SliceStable(v2, func(i, j int) bool { return !revokesSession(v2[i].Path) && revokesSession(v2[j].Path) })

	guest := guestFixtureUser(t, guestWriteUserID)
	sessionToken := humaTokenFor(t, guest)
	apiToken := guestAPIToken(t, guest)

	t.Run("v1 is denied wholesale", func(t *testing.T) {
		v1 := registeredRoutes(e, "/api/v1")
		require.NotEmpty(t, v1)
		for _, r := range v1 {
			path := concreteRoutePath(r.Path)
			anon := humaRequest(t, e, r.Method, path, "", "", "")
			if anon.Code != http.StatusUnauthorized || r.Path == auth.RefreshTokenPathV1 {
				continue // public
			}
			rec := humaRequest(t, e, r.Method, path, "", sessionToken, "")
			assert.Truef(t, isGuestForbidden(rec), "%s %s must be denied for a guest, got %d", r.Method, r.Path, rec.Code)
		}
	})

	t.Run("allowlist entries are registered routes", func(t *testing.T) {
		registered := map[registeredRoute]bool{}
		for _, r := range v2 {
			registered[r] = true
		}
		for path, methods := range models.GuestAllowedRoutes {
			for _, m := range methods {
				assert.Truef(t, registered[registeredRoute{m, path}], "allowlist entry %s %s matches no registered route", m, path)
			}
		}
	})

	for name, token := range map[string]string{"session": sessionToken, "api token": apiToken} {
		t.Run("v2 "+name, func(t *testing.T) {
			denied := 0
			defer func() { assert.NotZero(t, denied, "no route reached the gate") }()
			for _, r := range v2 {
				if r.Path == "/api/v2/notifications.atom" {
					continue // Basic-auth feed; guests are refused in feeds.AuthenticateFeedToken
				}
				path := concreteRoutePath(r.Path)
				allowed := models.IsGuestRouteAllowed(r.Method, r.Path)

				// Public routes never see the guest gate.
				anon := humaRequest(t, e, r.Method, path, "", "", "")
				public := anon.Code != http.StatusUnauthorized

				rec := humaRequest(t, e, r.Method, path, "", token, "")
				if allowed || public {
					assert.Falsef(t, isGuestForbidden(rec), "%s %s must not hit the guest gate", r.Method, r.Path)
					continue
				}
				// A token that lacks the route scope never reaches the gate.
				if name == "api token" && rec.Code == http.StatusUnauthorized {
					continue
				}
				denied++
				assert.Truef(t, isGuestForbidden(rec), "%s %s must be denied for a guest, got %d %s", r.Method, r.Path, rec.Code, rec.Body.String())
			}
		})
	}

	t.Run("regular user is untouched", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/teams", "", humaTokenFor(t, &testuser1), "")
		assert.False(t, isGuestForbidden(rec))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}

func TestGuestPermissions(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	writer := humaTokenFor(t, guestFixtureUser(t, guestWriteUserID))
	// Same user as writer; the read subtests downgrade its share first.
	reader := writer

	edits := 0
	patch := func(token, taskID string) *httptest.ResponseRecorder {
		// A distinct title per call; an unchanged PATCH short-circuits to 304.
		title := "edited by guest " + taskID + strconv.Itoa(edits)
		edits++
		return humaRequest(t, e, http.MethodPatch, "/api/v2/tasks/"+taskID, `{"title":"`+title+`"}`, token, "application/merge-patch+json")
	}

	t.Run("write guest edits a task in its project", func(t *testing.T) {
		assert.Equal(t, http.StatusOK, patch(writer, "49").Code)
	})
	t.Run("write guest edits a task in a sub-project", func(t *testing.T) {
		assert.Equal(t, http.StatusOK, patch(writer, "50").Code)
	})
	t.Run("write guest comments", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/tasks/49/comments", `{"comment":"hello"}`, writer, "")
		assert.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	})
	t.Run("write guest cannot touch a foreign project", func(t *testing.T) {
		rec := patch(writer, "1")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.False(t, isGuestForbidden(rec))
		rec = humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1", "", writer, "")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		rec = humaRequest(t, e, http.MethodGet, "/api/v2/projects/1", "", writer, "")
		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
	t.Run("read guest reads but cannot write or comment", func(t *testing.T) {
		// The pending guest fixture cannot log in, so downgrade the accepted one.
		s := db.NewSession()
		_, err := s.Where("user_id = ? AND project_id = ?", guestWriteUserID, 41).Cols("permission").Update(&models.ProjectUser{Permission: models.PermissionRead})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()

		assert.Equal(t, http.StatusOK, humaRequest(t, e, http.MethodGet, "/api/v2/tasks/49", "", reader, "").Code)

		rec := patch(reader, "49")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.False(t, isGuestForbidden(rec))

		rec = humaRequest(t, e, http.MethodPost, "/api/v2/tasks/49/comments", `{"comment":"hello"}`, reader, "")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.False(t, isGuestForbidden(rec))
	})
	t.Run("read guest cannot touch a foreign project", func(t *testing.T) {
		assert.Equal(t, http.StatusForbidden, humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1", "", reader, "").Code)
	})
	t.Run("project edits are denied by the gate, also through PATCH", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPatch, "/api/v2/projects/41", `{"title":"x"}`, writer, "application/merge-patch+json")
		assert.True(t, isGuestForbidden(rec), rec.Body.String())
	})
}

func TestGuestRoutesListing(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	rec := humaRequest(t, e, http.MethodGet, "/api/v2/routes", "", humaTokenFor(t, guestFixtureUser(t, guestWriteUserID)), "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var listed map[string]models.APITokenRoute
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &listed))
	require.NotEmpty(t, listed)
	for group, perms := range listed {
		for perm, rd := range perms {
			assert.Truef(t, models.IsGuestRouteAllowed(rd.Method, rd.Path), "%s.%s (%s %s) is not allowlisted", group, perm, rd.Method, rd.Path)
		}
	}
	assert.Contains(t, listed, "tasks")
	assert.NotContains(t, listed, "teams")
	assert.NotContains(t, listed, "webhooks")
}

func TestGuestStaleClaim(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	guest := guestFixtureUser(t, guestWriteUserID)
	token := humaTokenFor(t, guest) // claim is minted while the user is a guest

	s := db.NewSession()
	_, err = s.ID(guest.ID).Cols("is_guest").Update(&user.User{IsGuest: false})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	rec := humaRequest(t, e, http.MethodGet, "/api/v2/teams", "", token, "")
	assert.True(t, isGuestForbidden(rec), "stale is_guest claim must stay restricted, got %d", rec.Code)
}
