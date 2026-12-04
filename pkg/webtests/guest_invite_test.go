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
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setGuestInviteConfig must run before setupTestEnv: the invite routes are registered from it.
func setGuestInviteConfig(t *testing.T, mailer bool) {
	t.Helper()
	oldMailer := config.MailerEnabled.GetBool()
	config.MailerEnabled.Set(mailer)
	t.Cleanup(func() {
		config.MailerEnabled.Set(oldMailer)
	})
}

func infoProFeatures(t *testing.T, e *echo.Echo) []string {
	t.Helper()
	rec := humaRequest(t, e, http.MethodGet, "/api/v2/info", "", "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var info struct {
		EnabledProFeatures []string `json:"enabled_pro_features"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &info))
	return info.EnabledProFeatures
}

// guestInviteSetup returns an instance admin (user 6, owner of project 41) and its token.
func guestInviteSetup(t *testing.T) (*echo.Echo, string) {
	t.Helper()
	setGuestInviteConfig(t, true)
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetGuestsForTests(nil)
	t.Cleanup(license.ResetForTests)
	notifications.Fake()
	t.Cleanup(notifications.Unfake)

	admin := promoteToAdmin(t, 6)
	return e, humaTokenFor(t, admin)
}

func errorCode(t *testing.T, body []byte) int {
	t.Helper()
	var b struct {
		Code int `json:"code"`
	}
	require.NoError(t, json.Unmarshal(body, &b))
	return b.Code
}

func TestGuestInviteAndAccept(t *testing.T) {
	e, adminToken := guestInviteSetup(t)
	assert.Contains(t, infoProFeatures(t, e), "guest_users")

	rec := humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests", `{"email":"new@example.com","permission":1,"username":"client-jane"}`, adminToken, "")
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	var invited struct {
		Username   string `json:"username"`
		Email      string `json:"email"`
		IsGuest    bool   `json:"is_guest"`
		Pending    bool   `json:"pending"`
		Permission int    `json:"permission"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &invited))
	assert.Equal(t, "client-jane", invited.Username)
	assert.Equal(t, "new@example.com", invited.Email)
	assert.True(t, invited.IsGuest)
	assert.True(t, invited.Pending)
	assert.Equal(t, 1, invited.Permission)

	// The mail holds the clear token; reissue one to know it.
	s := db.NewSession()
	guest := &user.User{}
	has, err := s.Where("username = ?", "client-jane").Get(guest)
	require.NoError(t, err)
	require.True(t, has)
	token, err := user.IssueGuestInvite(s, guest)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	t.Run("a pending guest cannot log in", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/login", `{"username":"client-jane","password":"supersecret"}`, "", "")
		assert.Equal(t, http.StatusPreconditionFailed, rec.Code, rec.Body.String())
		assert.Equal(t, user.ErrCodeEmailNotConfirmed, errorCode(t, rec.Body.Bytes()))
	})
	t.Run("invalid token", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/guest-invites/accept", `{"token":"nope","name":"Jane","password":"supersecret"}`, "", "")
		assert.Equal(t, http.StatusPreconditionFailed, rec.Code)
		assert.Equal(t, user.ErrCodeInvalidGuestInviteToken, errorCode(t, rec.Body.Bytes()))
	})
	t.Run("a password over 72 bytes", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/guest-invites/accept", `{"token":"`+token.ClearTextToken+`","name":"Jane","password":"`+strings.Repeat("ä", 40)+`"}`, "", "")
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
		assert.Equal(t, models.ErrCodeInvalidData, errorCode(t, rec.Body.Bytes()))
	})
	t.Run("accept activates, logs in and stays restricted", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/guest-invites/accept", `{"token":"`+token.ClearTextToken+`","name":"Jane Client","password":"supersecret"}`, "", "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var session struct {
			Token string `json:"token"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &session))
		require.NotEmpty(t, session.Token)
		assert.NotEmpty(t, rec.Result().Cookies(), "the refresh cookie is set like on login")

		me := humaRequest(t, e, http.MethodGet, "/api/v2/user", "", session.Token, "")
		require.Equal(t, http.StatusOK, me.Code, me.Body.String())
		var u struct {
			Name    string `json:"name"`
			IsGuest bool   `json:"is_guest"`
		}
		require.NoError(t, json.Unmarshal(me.Body.Bytes(), &u))
		assert.Equal(t, "Jane Client", u.Name)
		assert.True(t, u.IsGuest)

		assert.Equal(t, http.StatusOK, humaRequest(t, e, http.MethodGet, "/api/v2/projects/41", "", session.Token, "").Code)
		assert.True(t, isGuestForbidden(humaRequest(t, e, http.MethodGet, "/api/v2/teams", "", session.Token, "")))
		assert.True(t, isGuestForbidden(humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests", `{"email":"x@example.com"}`, session.Token, "")))

		login := humaRequest(t, e, http.MethodPost, "/api/v2/login", `{"username":"client-jane","password":"supersecret"}`, "", "")
		assert.Equal(t, http.StatusOK, login.Code, "the guest can log in with the chosen password")
	})
	t.Run("a token works once", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/guest-invites/accept", `{"token":"`+token.ClearTextToken+`","name":"Jane","password":"supersecret"}`, "", "")
		assert.Equal(t, user.ErrCodeInvalidGuestInviteToken, errorCode(t, rec.Body.Bytes()))
	})
}

func TestGuestInviteErrors(t *testing.T) {
	e, adminToken := guestInviteSetup(t)

	cases := []struct {
		name   string
		path   string
		body   string
		status int
		code   int
	}{
		{"regular account", "/api/v2/projects/41/guests", `{"email":"user1@example.com"}`, http.StatusConflict, models.ErrCodeGuestEmailBelongsToUser},
		{"already has access", "/api/v2/projects/41/guests", `{"email":"guest_accepted@example.com"}`, http.StatusConflict, models.ErrCodeUserAlreadyHasAccess},
		{"taken username", "/api/v2/projects/41/guests", `{"email":"new@example.com","username":"user1"}`, http.StatusBadRequest, user.ErrorCodeUsernameExists},
		{"admin permission", "/api/v2/projects/41/guests", `{"email":"new@example.com","permission":2}`, http.StatusUnprocessableEntity, 0},
		{"resend to accepted guest", "/api/v2/projects/41/guests/guest_accepted/invite", ``, http.StatusConflict, models.ErrCodeUserAlreadyHasAccess},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPost, tc.path, tc.body, adminToken, "")
			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			if tc.code != 0 {
				assert.Equal(t, tc.code, errorCode(t, rec.Body.Bytes()))
			}
		})
	}

	t.Run("project admin who is no instance admin", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/projects/1/guests", `{"email":"new@example.com"}`, humaTokenFor(t, &testuser1), "")
		require.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
		assert.Equal(t, models.ErrCodeNotInstanceAdmin, errorCode(t, rec.Body.Bytes()))
	})
	t.Run("resend works for a pending guest", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests/guest_pending/invite", ``, adminToken, "")
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	})
	t.Run("cap reached", func(t *testing.T) {
		license.SetGuestsForTests(models.Ptr(int64(2)))
		rec := humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests", `{"email":"new@example.com"}`, adminToken, "")
		assert.Equal(t, http.StatusForbidden, rec.Code)
		assert.Equal(t, models.ErrCodeGuestCapReached, errorCode(t, rec.Body.Bytes()))
	})
	t.Run("unlicensed is a 404 and an existing guest keeps working", func(t *testing.T) {
		license.ResetForTests()
		for _, path := range []string{"/api/v2/projects/41/guests", "/api/v2/projects/41/guests/guest_pending/invite"} {
			rec := humaRequest(t, e, http.MethodPost, path, `{"email":"new@example.com"}`, adminToken, "")
			assert.Equal(t, http.StatusNotFound, rec.Code, path)
		}

		guest := humaTokenFor(t, guestFixtureUser(t, guestWriteUserID))
		assert.Equal(t, http.StatusOK, humaRequest(t, e, http.MethodGet, "/api/v2/projects/41", "", guest, "").Code)
		assert.True(t, isGuestForbidden(humaRequest(t, e, http.MethodGet, "/api/v2/teams", "", guest, "")))
	})
}

func TestGuestInvitesUnavailableAreNotRegistered(t *testing.T) {
	cases := []struct {
		name      string
		mailer    bool
		localAuth bool
	}{
		{
			name:      "mailer off",
			mailer:    false,
			localAuth: true,
		},
		{
			name:      "local auth off",
			mailer:    true,
			localAuth: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			setGuestInviteConfig(t, tc.mailer)
			if !tc.localAuth {
				config.AuthLocalEnabled.Set(false)
				t.Cleanup(func() { config.AuthLocalEnabled.Set(true) })
			}
			e, err := setupTestEnv()
			require.NoError(t, err)
			license.SetGuestsForTests(nil)
			t.Cleanup(license.ResetForTests)
			adminToken := humaTokenFor(t, promoteToAdmin(t, 6))

			rec := humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests", `{"email":"new@example.com"}`, adminToken, "")
			assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
			rec = humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests/guest_pending/invite", ``, adminToken, "")
			assert.Equal(t, http.StatusNotFound, rec.Code, rec.Body.String())
			assert.NotContains(t, infoProFeatures(t, e), "guest_users")
		})
	}
}

func TestGuestInviteRateLimit(t *testing.T) {
	e, adminToken := guestInviteSetup(t)
	const resend = "/api/v2/projects/41/guests/guest_pending/invite"

	for i := 0; i < 20; i++ {
		rec := humaRequest(t, e, http.MethodPost, resend, ``, adminToken, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	}
	rec := humaRequest(t, e, http.MethodPost, resend, ``, adminToken, "")
	require.Equal(t, http.StatusTooManyRequests, rec.Code, rec.Body.String())
	assert.NotEmpty(t, rec.Header().Get("Retry-After"))

	rec = humaRequest(t, e, http.MethodPost, "/api/v2/projects/41/guests", `{"email":"limit@example.com"}`, adminToken, "")
	require.Equal(t, http.StatusTooManyRequests, rec.Code, rec.Body.String())

	s := db.NewSession()
	defer s.Close()
	_, err := s.Insert(&models.ProjectUser{
		UserID:     1,
		ProjectID:  41,
		Permission: models.PermissionAdmin,
	})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	other := humaTokenFor(t, promoteToAdmin(t, 1))
	rec = humaRequest(t, e, http.MethodPost, resend, ``, other, "")
	assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestGuestRoutesNeedTheLicenseInTheTokenUI(t *testing.T) {
	setGuestInviteConfig(t, true)
	_, err := setupTestEnv()
	require.NoError(t, err)

	has := func() bool {
		for _, perms := range models.GetAPITokenRoutes() {
			for _, rd := range perms {
				if rd.Path == "/api/v2/projects/:project/guests" {
					return true
				}
			}
		}
		return false
	}
	license.ResetForTests()
	assert.False(t, has())
	license.SetGuestsForTests(nil)
	t.Cleanup(license.ResetForTests)
	assert.True(t, has())
}
