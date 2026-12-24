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
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The shared gate and the endpoints v1 also has are tested in admin_test.go.
func TestHumaAdminOverview(t *testing.T) {
	t.Run("admin without the feature gets 404", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		license.SetForTests([]license.Feature{})
		defer license.ResetForTests()

		admin := promoteToAdmin(t, 1)

		res := adminReq(t, e, http.MethodGet, "/api/v2/admin/overview", admin, "")
		assert.Equal(t, http.StatusNotFound, res.Code)
	})

	t.Run("admin with the feature sees the overview", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		license.SetForTests([]license.Feature{license.FeatureAdminPanel})
		defer license.ResetForTests()

		admin := promoteToAdmin(t, 1)
		res := adminReq(t, e, http.MethodGet, "/api/v2/admin/overview", admin, "")
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		body := res.Body.String()
		assert.Contains(t, body, `"users"`)
		assert.Contains(t, body, `"projects"`)
		assert.Contains(t, body, `"tasks"`)
		assert.Contains(t, body, `"shares"`)
		assert.Contains(t, body, `"license"`)
		assert.Contains(t, body, `"licensed":true`)
		assert.Contains(t, body, `"instance_id"`)
	})
}

func TestHumaAdminUsersList(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	defer license.ResetForTests()

	admin := promoteToAdmin(t, 1)

	t.Run("returns users including hidden is_admin and status fields", func(t *testing.T) {
		events.ClearDispatchedEvents()
		res := adminReq(t, e, http.MethodGet, "/api/v2/admin/users", admin, "")
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())

		var envelope struct {
			Items []struct {
				Username string      `json:"username"`
				Email    string      `json:"email"`
				IsAdmin  bool        `json:"is_admin"`
				Status   user.Status `json:"status"`
			} `json:"items"`
			Total int64 `json:"total"`
		}
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &envelope))
		require.NotEmpty(t, envelope.Items)
		assert.Equal(t, int64(len(envelope.Items)), envelope.Total)
		assert.Equal(t, "user1", envelope.Items[0].Username)
		assert.Equal(t, "user1@example.com", envelope.Items[0].Email)
		assert.True(t, envelope.Items[0].IsAdmin)
		assert.Equal(t, user.StatusActive, envelope.Items[0].Status)

		// The list exposes every user's email — the PII read is audited.
		listed := events.GetDispatchedEvents((&models.AdminUsersListedEvent{}).Name())
		require.Len(t, listed, 1)
		assert.Equal(t, int64(1), listed[0].(*models.AdminUsersListedEvent).Doer.ID)
	})

	t.Run("q filters by username", func(t *testing.T) {
		res := adminReq(t, e, http.MethodGet, "/api/v2/admin/users?q=user2&page=1&per_page=1", admin, "")
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())

		var envelope struct {
			Items []struct {
				Username string `json:"username"`
			} `json:"items"`
			Total      int64 `json:"total"`
			Page       int   `json:"page"`
			PerPage    int   `json:"per_page"`
			TotalPages int64 `json:"total_pages"`
		}
		require.NoError(t, json.Unmarshal(res.Body.Bytes(), &envelope))
		usernames := make([]string, 0, len(envelope.Items))
		for _, item := range envelope.Items {
			usernames = append(usernames, item.Username)
		}
		assert.Equal(t, []string{"user2"}, usernames)
		assert.Equal(t, int64(2), envelope.Total)
		assert.Equal(t, 1, envelope.Page)
		assert.Equal(t, 1, envelope.PerPage)
		assert.Equal(t, int64(2), envelope.TotalPages)
	})
}

func TestHumaAdminCreateUser(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	defer license.ResetForTests()

	admin := promoteToAdmin(t, 1)

	t.Run("rejects an invalid body with 422", func(t *testing.T) {
		// Password below the 8-char minimum fails govalidator before the create.
		body := `{"username":"v2adm-invalid","password":"short","email":"v2adm-invalid@example.com"}`
		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users", admin, body)
		assert.Equal(t, http.StatusUnprocessableEntity, res.Code, res.Body.String())
	})
}

func passwordHashOf(t *testing.T, userID int64) string {
	s := db.NewSession()
	defer s.Close()
	var row struct {
		Password string `xorm:"password"`
	}
	has, err := s.Table("users").Where("id = ?", userID).Get(&row)
	require.NoError(t, err)
	require.True(t, has)
	return row.Password
}

func TestHumaAdminSetPassword(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	defer license.ResetForTests()

	admin := promoteToAdmin(t, 1)

	t.Run("sets a new password and invalidates sessions", func(t *testing.T) {
		oldHash := passwordHashOf(t, 2)

		s := db.NewSession()
		_, err := s.Insert(&models.Session{ID: "adm-pw-session", UserID: 2, TokenHash: "adm-pw-hash", LastActive: time.Now()})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()

		res := adminReq(t, e, http.MethodPatch, "/api/v2/admin/users/2/password", admin, `{"new_password":"averyl0ngpassword"}`)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())

		newHash := passwordHashOf(t, 2)
		assert.NotEqual(t, oldHash, newHash)
		require.NoError(t, user.CheckUserPassword(&user.User{Password: newHash}, "averyl0ngpassword"))

		s2 := db.NewSession()
		defer s2.Close()
		count, err := s2.Where("user_id = ?", 2).Count(&models.Session{})
		require.NoError(t, err)
		assert.Zero(t, count, "all sessions must be invalidated after an admin password reset")
	})

	t.Run("non-local account gets 412", func(t *testing.T) {
		// Fixture user 14 is an OIDC account.
		oldHash := passwordHashOf(t, 14)

		res := adminReq(t, e, http.MethodPatch, "/api/v2/admin/users/14/password", admin, `{"new_password":"averyl0ngpassword"}`)
		assert.Equal(t, http.StatusPreconditionFailed, res.Code, res.Body.String())
		assert.Equal(t, oldHash, passwordHashOf(t, 14), "refused reset must not change the hash")
	})

	t.Run("rejects a too-short password with 422", func(t *testing.T) {
		res := adminReq(t, e, http.MethodPatch, "/api/v2/admin/users/4/password", admin, `{"new_password":"short"}`)
		assert.Equal(t, http.StatusUnprocessableEntity, res.Code, res.Body.String())
	})

	t.Run("unknown user returns 404", func(t *testing.T) {
		res := adminReq(t, e, http.MethodPatch, "/api/v2/admin/users/9999999/password", admin, `{"new_password":"averyl0ngpassword"}`)
		assert.Equal(t, http.StatusNotFound, res.Code)
	})

	t.Run("notifies the user when the mailer is enabled", func(t *testing.T) {
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)
		notifications.Fake()
		defer notifications.Unfake()

		res := adminReq(t, e, http.MethodPatch, "/api/v2/admin/users/4/password", admin, `{"new_password":"averyl0ngpassword"}`)
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		notifications.AssertSent(t, &user.PasswordChangedNotification{})
	})
}

func TestHumaAdminPasswordResetEmail(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	defer license.ResetForTests()

	admin := promoteToAdmin(t, 1)

	countResetTokens := func(t *testing.T, userID int64) int64 {
		s := db.NewSession()
		defer s.Close()
		count, err := s.Table("user_tokens").Where("user_id = ? AND kind = ?", userID, user.TokenPasswordReset).Count()
		require.NoError(t, err)
		return count
	}

	t.Run("mailer disabled gets 412 and writes no token", func(t *testing.T) {
		config.MailerEnabled.Set(false)

		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users/2/password-reset-email", admin, "")
		assert.Equal(t, http.StatusPreconditionFailed, res.Code, res.Body.String())
		assert.Zero(t, countResetTokens(t, 2))
	})

	t.Run("sends the reset email", func(t *testing.T) {
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)
		notifications.Fake()
		defer notifications.Unfake()

		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users/2/password-reset-email", admin, "")
		require.Equal(t, http.StatusOK, res.Code, res.Body.String())
		assert.Equal(t, int64(1), countResetTokens(t, 2))
		notifications.AssertSent(t, &user.ResetPasswordNotification{})
	})

	t.Run("non-local account gets 412 and writes no token", func(t *testing.T) {
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		// Fixture user 14 is an OIDC account.
		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users/14/password-reset-email", admin, "")
		assert.Equal(t, http.StatusPreconditionFailed, res.Code, res.Body.String())
		assert.Zero(t, countResetTokens(t, 14))
	})

	t.Run("disabled account gets 412 and writes no token", func(t *testing.T) {
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		// Fixture user 17 is disabled; ShouldNotify would silently drop the email.
		// It already carries a fixture reset token, so assert no NEW one appears.
		before := countResetTokens(t, 17)
		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users/17/password-reset-email", admin, "")
		assert.Equal(t, http.StatusPreconditionFailed, res.Code, res.Body.String())
		assert.Equal(t, before, countResetTokens(t, 17))
	})

	t.Run("bot account gets 400 and writes no token", func(t *testing.T) {
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users/23/password-reset-email", admin, "")
		assert.Equal(t, http.StatusBadRequest, res.Code, res.Body.String())
		assert.Zero(t, countResetTokens(t, 23))
	})

	t.Run("unknown user returns 404", func(t *testing.T) {
		config.MailerEnabled.Set(true)
		defer config.MailerEnabled.Set(false)

		res := adminReq(t, e, http.MethodPost, "/api/v2/admin/users/9999999/password-reset-email", admin, "")
		assert.Equal(t, http.StatusNotFound, res.Code)
	})
}
