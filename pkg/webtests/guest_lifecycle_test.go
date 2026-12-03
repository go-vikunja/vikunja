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
	"strconv"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGuestLoginCarriesTheClaim(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	rec := humaRequest(t, e, http.MethodPost, "/api/v2/login", `{"username":"guest_accepted","password":"12345678"}`, "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out struct {
		Token string `json:"token"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &out))

	claims := jwt.MapClaims{}
	_, _, err = jwt.NewParser().ParseUnverified(out.Token, claims)
	require.NoError(t, err)
	assert.Equal(t, true, claims["is_guest"])
}

func TestGuestUnboundCannotAuthenticate(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetGuestsForTests(license.MaxGuests{})
	t.Cleanup(license.ResetForTests)

	guest := guestFixtureUser(t, guestWriteUserID)
	session := humaTokenFor(t, guest)
	apiToken := guestAPIToken(t, guest)
	assert.Equal(t, http.StatusOK, humaRequest(t, e, http.MethodGet, "/api/v2/projects/41", "", session, "").Code)
	assert.Equal(t, http.StatusOK, humaRequest(t, e, http.MethodGet, "/api/v2/projects/41", "", apiToken, "").Code)

	s := db.NewSession()
	require.NoError(t, (&models.ProjectUser{Username: guest.Username, ProjectID: 41}).Delete(s, &testuser6))
	require.NoError(t, s.Commit())
	s.Close()

	assert.Equal(t, http.StatusUnauthorized, humaRequest(t, e, http.MethodGet, "/api/v2/projects/41", "", session, "").Code)
	assert.Equal(t, http.StatusUnauthorized, humaRequest(t, e, http.MethodGet, "/api/v2/projects/41", "", apiToken, "").Code)
	db.AssertExists(t, "api_tokens", map[string]interface{}{"owner_id": guest.ID}, false)
}

func TestGuestAdminActions(t *testing.T) {
	e, adminToken := guestInviteSetup(t)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel, license.FeatureGuests})

	t.Run("admins cannot create guests", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/admin/users", `{"username":"sneaky","email":"sneaky@example.com","password":"12345678","is_guest":true,"skip_email_confirm":true}`, adminToken, "")
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
		db.AssertMissing(t, "users", map[string]interface{}{"username": "sneaky"})
	})

	t.Run("list exposes guest fields and filters", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/admin/users?guests=true", "", adminToken, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var page struct {
			Items []struct {
				ID           int64 `json:"id"`
				IsGuest      bool  `json:"is_guest"`
				GuestPending bool  `json:"guest_pending"`
				GuestProject *struct {
					ID    int64  `json:"id"`
					Title string `json:"title"`
				} `json:"guest_project"`
			} `json:"items"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &page))
		list := page.Items
		require.Len(t, list, 3)
		byID := map[int64]int{}
		for i, u := range list {
			assert.True(t, u.IsGuest)
			byID[u.ID] = i
		}
		assert.False(t, list[byID[26]].GuestPending)
		assert.True(t, list[byID[27]].GuestPending)
		require.NotNil(t, list[byID[26]].GuestProject)
		assert.EqualValues(t, 41, list[byID[26]].GuestProject.ID)
		assert.Equal(t, "HierarchyParent", list[byID[26]].GuestProject.Title)
		assert.Nil(t, list[byID[28]].GuestProject)
	})

	t.Run("overview reports guests and the cap", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/admin/overview", "", adminToken, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var o struct {
			Guests struct {
				Count     int64  `json:"count"`
				MaxGuests *int64 `json:"max_guests"`
			} `json:"guests"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &o))
		assert.EqualValues(t, 2, o.Guests.Count)
		assert.Nil(t, o.Guests.MaxGuests, "unlimited is null")
	})

	t.Run("re-enabling an unbound guest is refused", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPatch, "/api/v2/admin/users/28/status", `{"status":0}`, adminToken, "")
		assert.Equal(t, http.StatusConflict, rec.Code)
		assert.Equal(t, models.ErrCodeGuestReenableUnbound, errorCode(t, rec.Body.Bytes()))
	})

	t.Run("pending and unbound guests cannot be promoted", func(t *testing.T) {
		for _, id := range []int64{27, 28} {
			rec := humaRequest(t, e, http.MethodPost, "/api/v2/admin/users/"+strconv.FormatInt(id, 10)+"/promote", "", adminToken, "")
			assert.Equal(t, http.StatusConflict, rec.Code)
			assert.Equal(t, models.ErrCodeGuestCannotBePromoted, errorCode(t, rec.Body.Bytes()))
		}
	})

	t.Run("promotion keeps the share and lifts the restriction at the next refresh", func(t *testing.T) {
		guest := guestFixtureUser(t, guestWriteUserID)
		stale := humaTokenFor(t, guest)

		rec := humaRequest(t, e, http.MethodPost, "/api/v2/admin/users/26/promote", "", adminToken, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var promoted struct {
			IsGuest bool `json:"is_guest"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &promoted))
		assert.False(t, promoted.IsGuest)
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41}, false)

		assert.True(t, isGuestForbidden(humaRequest(t, e, http.MethodGet, "/api/v2/teams", "", stale, "")), "a stale token stays restricted")

		s := db.NewSession()
		session, err := models.CreateSession(s, 26, "test", "127.0.0.1", false, nil)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()
		refreshed, err := auth.RefreshSession(session.RefreshToken)
		require.NoError(t, err)
		rec = humaRequest(t, e, http.MethodGet, "/api/v2/teams", "", refreshed.AccessToken, "")
		assert.False(t, isGuestForbidden(rec))
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
