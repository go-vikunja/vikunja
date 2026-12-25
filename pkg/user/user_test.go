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

package user

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/mail"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserTimezoneDefaultFallback(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &User{
		ID:       1,
		Timezone: "",
	}
	updated, err := UpdateUser(s, u, false)
	require.NoError(t, err)
	assert.NotEmpty(t, updated.Timezone)
	_, err = time.LoadLocation(updated.Timezone)
	require.NoError(t, err)

	created, err := CreateUser(s, &User{
		Username: "tzfallbackuser",
		Email:    "tzfallbackuser@example.com",
		Password: "testpassword",
		Timezone: "",
	})
	require.NoError(t, err)
	assert.NotEmpty(t, created.Timezone)
	_, err = time.LoadLocation(created.Timezone)
	require.NoError(t, err)
}

func TestCreateBotUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)

		bot, err := CreateBotUser(s, &User{Username: "bot-reviewer"}, owner)
		require.NoError(t, err)
		assert.True(t, bot.IsBot())
		assert.Equal(t, owner.ID, bot.BotOwnerID)
		assert.Equal(t, StatusActive, bot.Status)
		assert.Empty(t, bot.Email)
		assert.Empty(t, bot.Password)
	})
	t.Run("only username and name are taken from the input", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)

		bot, err := CreateBotUser(s, &User{
			Username:     "bot-privileged",
			Name:         "Privileged",
			IsAdmin:      true,
			ExportFileID: 1,
			PendingEmail: "bot@example.com",
			Subject:      "sub",
		}, owner)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.Equal(t, "Privileged", bot.Name)
		db.AssertExists(t, "users", map[string]interface{}{
			"id":             bot.ID,
			"is_admin":       false,
			"export_file_id": 0,
			"pending_email":  "",
			"subject":        "",
		}, false)
	})
	t.Run("keeps the requested language", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)

		bot, err := CreateBotUser(s, &User{
			Username: "bot-polyglot",
			Language: "de-DE",
		}, owner)
		require.NoError(t, err)
		assert.Equal(t, "de-DE", bot.Language)
	})
	t.Run("empty username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)
		_, err = CreateBotUser(s, &User{Username: ""}, owner)
		require.Error(t, err)
	})
	t.Run("username with spaces", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)
		_, err = CreateBotUser(s, &User{Username: "bot- name"}, owner)
		require.Error(t, err)
		assert.True(t, IsErrUsernameMustNotContainSpaces(err))
	})
	t.Run("missing bot- prefix", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)
		_, err = CreateBotUser(s, &User{Username: "reviewer"}, owner)
		require.Error(t, err)
		assert.True(t, IsErrBotUsernameMustHavePrefix(err))
	})
	t.Run("duplicate username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		owner, err := GetUserByID(s, 1)
		require.NoError(t, err)
		_, err = CreateBotUser(s, &User{Username: "bot-dup"}, owner)
		require.NoError(t, err)
		_, err = CreateBotUser(s, &User{Username: "bot-dup"}, owner)
		require.Error(t, err)
		assert.True(t, IsErrUsernameExists(err))
	})
	t.Run("bot cannot create bot", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		botOwner := &User{ID: 999, BotOwnerID: 1}
		_, err := CreateBotUser(s, &User{Username: "bot-child"}, botOwner)
		require.Error(t, err)
		assert.True(t, IsErrBotNotOwned(err))
	})
}

func TestCreateUser_RejectsBotPrefix(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	_, err := CreateUser(s, &User{
		Username: "bot-evil",
		Password: "12345678",
		Email:    "x@example.com",
	})
	require.Error(t, err)
	assert.True(t, IsErrUsernameReserved(err))
}

func TestUser_IsBot(t *testing.T) {
	t.Run("regular user", func(t *testing.T) {
		u := &User{ID: 1}
		assert.False(t, u.IsBot())
	})
	t.Run("bot user", func(t *testing.T) {
		u := &User{ID: 2, BotOwnerID: 1}
		assert.True(t, u.IsBot())
	})
}

func TestCreateUser(t *testing.T) {
	// Our dummy user for testing
	dummyuser := &User{
		Username: "testuser",
		Password: "12345678",
		Email:    "noone@example.com",
	}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		createdUser, err := CreateUser(s, dummyuser)
		require.NoError(t, err)
		assert.NotZero(t, createdUser.Created)
	})
	t.Run("already existing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "user1",
			Password: "12345",
			Email:    "email@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrUsernameExists(err))
	})
	t.Run("same email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "testuser",
			Password: "12345",
			Email:    "user1@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrUserEmailExists(err))
	})
	t.Run("no username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "",
			Password: "12345",
			Email:    "user1@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrNoUsernamePassword(err))
	})
	t.Run("no password", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "testuser",
			Password: "",
			Email:    "user1@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrNoUsernamePassword(err))
	})
	t.Run("no email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "testuser",
			Password: "12345",
			Email:    "",
		})
		require.Error(t, err)
		assert.True(t, IsErrNoUsernamePassword(err))
	})
	t.Run("same email but different issuer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "somenewuser",
			Email:    "user1@example.com",
			Issuer:   "https://some.site",
			Subject:  "12345",
		})
		require.NoError(t, err)
	})
	t.Run("same subject but different issuer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "somenewuser",
			Email:    "somenewuser@example.com",
			Issuer:   "https://some.site",
			Subject:  "12345",
		})
		require.NoError(t, err)
	})
	t.Run("space in username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "user name",
			Password: "12345",
			Email:    "user1@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrUsernameMustNotContainSpaces(err))
	})
	t.Run("reserved link-share username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "link-share-123",
			Password: "12345678",
			Email:    "user2@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrUsernameReserved(err))
	})
	t.Run("reserved link-share username with single digit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CreateUser(s, &User{
			Username: "link-share-1",
			Password: "12345678",
			Email:    "user3@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrUsernameReserved(err))
	})
}

func TestGetUser(t *testing.T) {
	t.Run("by name", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		theuser, err := getUser(
			s,
			&User{
				Username: "user1",
			},
			false,
		)
		require.NoError(t, err)
		assert.Equal(t, int64(1), theuser.ID)
		assert.Empty(t, theuser.Email)
	})
	t.Run("by email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		theuser, err := getUser(
			s,
			&User{
				Email: "user1@example.com",
			},
			false)
		require.NoError(t, err)
		assert.Equal(t, int64(1), theuser.ID)
		assert.Empty(t, theuser.Email)
	})
	t.Run("by id", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		theuser, err := GetUserByID(s, 1)
		require.NoError(t, err)
		assert.Equal(t, int64(1), theuser.ID)
		assert.Equal(t, "user1", theuser.Username)
		assert.Empty(t, theuser.Email)
	})
	t.Run("invalid id", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetUserByID(s, 99999)
		require.Error(t, err)
		assert.True(t, IsErrUserDoesNotExist(err))
	})
	t.Run("nonexistant", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetUserByID(s, 0)
		require.Error(t, err)
		assert.True(t, IsErrUserDoesNotExist(err))
	})
	t.Run("empty name", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetUserByUsername(s, "")
		require.Error(t, err)
		assert.True(t, IsErrUserDoesNotExist(err))
	})
	t.Run("with email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		theuser, err := GetUserWithEmail(s, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, int64(1), theuser.ID)
		assert.Equal(t, "user1", theuser.Username)
		assert.NotEmpty(t, theuser.Email)
	})
}

func TestCheckUserCredentials(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1", Password: "12345678"})
		require.NoError(t, err)
	})
	t.Run("unverified email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user5", Password: "12345678"})
		require.Error(t, err)
		assert.True(t, IsErrEmailNotConfirmed(err))
	})
	t.Run("wrong password", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1", Password: "12345"})
		require.Error(t, err)
		assert.True(t, IsErrWrongUsernameOrPassword(err))
	})
	t.Run("locks account after 10 wrong passwords", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		u := &User{ID: 1}
		key := u.GetFailedPasswordAttemptsKey()
		// keyvalue store is process-global; reset counter between runs.
		_ = keyvalue.Del(key)
		gen := sessionAuthGeneration(t, u.ID)
		events.ClearDispatchedEvents()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		for i := range 10 {
			s := db.NewSession()
			_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1", Password: "wrong"})
			require.True(t, IsErrWrongUsernameOrPassword(err), "attempt %d: got %v", i+1, err)
			// Login handlers roll back on failure; the lockout must survive that.
			require.NoError(t, s.Rollback())
			require.NoError(t, s.Close())
		}

		s := db.NewSession()
		defer s.Close()
		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1", Password: "12345678"})
		require.Error(t, err)
		assert.True(t, IsErrAccountLocked(err), "expected ErrAccountLocked, got: %v", err)
		assert.Equal(t, gen+2, sessionAuthGeneration(t, u.ID))

		locked := events.GetDispatchedEvents((&AccountLockedEvent{}).Name())
		require.Len(t, locked, 1)
		assert.Equal(t, &AccountLockedEvent{UserID: u.ID}, locked[0])
		notifications.AssertSent(t, &AccountLockedAfterInvalidPasswordNotification{})

		tokens, err := getTokensForKind(s, u, TokenPasswordReset)
		require.NoError(t, err)
		assert.NotEmpty(t, tokens)

		_, exists, err := keyvalue.Get(key)
		require.NoError(t, err)
		assert.False(t, exists, "counter must be cleared so a reset account isn't relocked by the next typo")
	})
	t.Run("does not count wrong passwords on a locked account", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		u := &User{ID: 1}
		key := u.GetFailedPasswordAttemptsKey()
		_ = keyvalue.Del(key)

		s := db.NewSession()
		defer s.Close()
		require.NoError(t, u.SetStatus(s, StatusAccountLocked))
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		_, err := CheckUserCredentials(context.Background(), s2, &Login{Username: "user1", Password: "wrong"})
		require.True(t, IsErrAccountLocked(err))

		_, exists, err := keyvalue.Get(key)
		require.NoError(t, err)
		assert.False(t, exists)
	})
	t.Run("nonexistant user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "dfstestuu", Password: "12345678"})
		require.Error(t, err)
		assert.True(t, IsErrWrongUsernameOrPassword(err))
	})
	t.Run("empty password", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1"})
		require.Error(t, err)
		assert.True(t, IsErrNoUsernamePassword(err))
	})
	t.Run("empty username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Password: "12345678"})
		require.Error(t, err)
		assert.True(t, IsErrNoUsernamePassword(err))
	})
	t.Run("email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1@example.com", Password: "12345678"})
		require.NoError(t, err)
	})
	t.Run("disabled user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user17 is disabled (status=2), password is "12345678"
		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user17", Password: "12345678"})
		require.Error(t, err)
		assert.True(t, IsErrAccountDisabled(err))
		_, err = CheckUserCredentials(context.Background(), s, &Login{Username: "user17", Password: "wrong"})
		require.True(t, IsErrAccountDisabled(err))
	})
	t.Run("locked user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user18 is locked (status=3), password is "12345678"
		_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user18", Password: "12345678"})
		require.Error(t, err)
		assert.True(t, IsErrAccountLocked(err))
	})
}

func TestUpdateUser(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		uuser, err := UpdateUser(s, &User{
			ID:       1,
			Password: "LoremIpsum",
			Email:    "testing@example.com",
		}, false)
		require.NoError(t, err)
		assert.Equal(t, "$2a$04$X4aRMEt0ytgPwMIgv36cI..7X9.nhY/.tYwxpqSi0ykRHx2CwQ0S6", uuser.Password) // Password should not change
		assert.Equal(t, "user1", uuser.Username)                                                        // Username should not change either
	})
	t.Run("change username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		uuser, err := UpdateUser(s, &User{
			ID:       1,
			Username: "changedname",
		}, false)
		require.NoError(t, err)
		assert.Equal(t, "$2a$04$X4aRMEt0ytgPwMIgv36cI..7X9.nhY/.tYwxpqSi0ykRHx2CwQ0S6", uuser.Password) // Password should not change
		assert.Equal(t, "changedname", uuser.Username)
	})
	t.Run("nonexistant", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := UpdateUser(s, &User{
			ID: 99999,
		}, false)
		require.Error(t, err)
		assert.True(t, IsErrUserDoesNotExist(err))
	})
	t.Run("pending email survives an update without email change", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("pending_email").Update(&User{PendingEmail: "p@example.com"})
		require.NoError(t, err)

		_, err = UpdateUser(s, &User{
			ID:   1,
			Name: "Lorem Ipsum",
		}, false)
		require.NoError(t, err)

		updated, err := GetUserWithEmail(s, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, "p@example.com", updated.PendingEmail)
	})
	t.Run("direct email change discards the pending one", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("pending_email").Update(&User{PendingEmail: "p@example.com"})
		require.NoError(t, err)
		_, err = generateToken(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)

		_, err = UpdateUser(s, &User{
			ID:    1,
			Email: "testing@example.com",
		}, false)
		require.NoError(t, err)

		updated, err := GetUserWithEmail(s, &User{ID: 1})
		require.NoError(t, err)
		assert.Equal(t, "testing@example.com", updated.Email)
		assert.Empty(t, updated.PendingEmail)

		tokens, err := getTokensForKind(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)
		assert.Empty(t, tokens)
	})
	t.Run("frontend settings survive profile-only update", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		originalSettings := map[string]any{
			"color_schema": "dark",
		}
		settingsJSON, err := json.Marshal(originalSettings)
		require.NoError(t, err)
		_, err = s.Table("users").
			Where("id = ?", 1).
			Cols("frontend_settings").
			Update(&struct {
				FrontendSettings string `xorm:"frontend_settings"`
			}{
				FrontendSettings: string(settingsJSON),
			})
		require.NoError(t, err)

		updated, err := UpdateUser(s, &User{
			ID:    1,
			Email: "testing@example.com",
		}, false)
		require.NoError(t, err)
		require.Equal(t, map[string]interface{}(originalSettings), updated.FrontendSettings)

		var stored sql.NullString
		has, err := s.Table("users").
			Where("id = ?", 1).
			Cols("frontend_settings").
			Get(&stored)
		require.NoError(t, err)
		require.True(t, has)
		require.True(t, stored.Valid)
		assert.JSONEq(t, string(settingsJSON), stored.String)
	})
	t.Run("frontend settings can be saved from request map", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		frontendSettings := map[string]any{
			"color_schema": "dark",
			"nested": map[string]any{
				"a": float64(1),
			},
		}

		updated, err := UpdateUser(s, &User{
			ID:               1,
			FrontendSettings: frontendSettings,
		}, true)
		require.NoError(t, err)
		require.Equal(t, frontendSettings, updated.FrontendSettings)

		var stored sql.NullString
		has, err := s.Table("users").
			Where("id = ?", 1).
			Cols("frontend_settings").
			Get(&stored)
		require.NoError(t, err)
		require.True(t, has)
		require.True(t, stored.Valid)
		assert.JSONEq(t, `{"color_schema":"dark","nested":{"a":1}}`, stored.String)
	})
	t.Run("frontend settings can be cleared", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Table("users").
			Where("id = ?", 1).
			Cols("frontend_settings").
			Update(&struct {
				FrontendSettings string `xorm:"frontend_settings"`
			}{
				FrontendSettings: `{"color_schema":"dark"}`,
			})
		require.NoError(t, err)

		updated, err := UpdateUser(s, &User{
			ID:               1,
			FrontendSettings: nil,
		}, true)
		require.NoError(t, err)
		require.Nil(t, updated.FrontendSettings)

		var stored sql.NullString
		has, err := s.Table("users").
			Where("id = ?", 1).
			Cols("frontend_settings").
			Get(&stored)
		require.NoError(t, err)
		require.True(t, has)
		assert.False(t, stored.Valid)
	})
}

func TestUpdateUserPassword(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := UpdateUserPassword(s, &User{
			ID: 1,
		}, "12345")
		require.NoError(t, err)
	})
	t.Run("nonexistant user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := UpdateUserPassword(s, &User{
			ID: 9999,
		}, "12345")
		require.Error(t, err)
		assert.True(t, IsErrUserDoesNotExist(err))
	})
	t.Run("empty password", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := UpdateUserPassword(s, &User{
			ID: 1,
		}, "")
		require.Error(t, err)
		assert.True(t, IsErrEmptyNewPassword(err))
	})
}

func TestPasswordResetOnlyNewestTokenWorks(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	defer config.MailerEnabled.Set(config.MailerEnabled.GetBool())
	config.MailerEnabled.Set(true)
	defer mail.ResetSent()

	user, err := GetUserWithEmail(s, &User{ID: 1})
	require.NoError(t, err)
	request := func() string {
		mail.ResetSent()
		require.NoError(t, RequestUserPasswordResetToken(s, user))
		return tokenFromSentMail(t, "userPasswordReset")
	}
	first := request()
	second := request()
	// The password change notification reads users from another SQLite connection.
	config.MailerEnabled.Set(false)

	reset := &PasswordReset{Token: first, NewPassword: "new-password"}
	_, err = ResetPassword(s, reset)
	require.ErrorAs(t, err, &ErrInvalidPasswordResetToken{})

	reset.Token = second
	_, err = ResetPassword(s, reset)
	require.NoError(t, err)
}

func TestUserPasswordReset(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reset := &PasswordReset{
			Token:       "passwordresettesttoken",
			NewPassword: "12345",
		}
		_, err := ResetPassword(s, reset)
		require.NoError(t, err)
	})
	t.Run("removes password reset token after use", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		token := "passwordresettesttoken"

		reset := &PasswordReset{
			Token:       token,
			NewPassword: "12345",
		}
		_, err := ResetPassword(s, reset)
		require.NoError(t, err)

		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "user_tokens", map[string]interface{}{
			"token": utils.Sha256Hex(token),
			"kind":  TokenPasswordReset,
		})
	})
	t.Run("without password", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reset := &PasswordReset{
			Token: "passwordresettesttoken",
		}
		_, err := ResetPassword(s, reset)
		require.Error(t, err)
		assert.True(t, IsErrNoUsernamePassword(err))
	})
	t.Run("empty token", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reset := &PasswordReset{
			Token:       "",
			NewPassword: "12345",
		}
		_, err := ResetPassword(s, reset)
		require.Error(t, err)
		assert.True(t, IsErrNoPasswordResetToken(err))
	})
	t.Run("wrong token", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reset := &PasswordReset{
			Token:       "somethingsomething",
			NewPassword: "12345",
		}
		_, err := ResetPassword(s, reset)
		require.Error(t, err)
		assert.True(t, IsErrInvalidPasswordResetToken(err))
	})
	t.Run("disabled user cannot reset password", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reset := &PasswordReset{
			Token:       "disableduserpasswordresettoken",
			NewPassword: "12345678",
		}
		_, err := ResetPassword(s, reset)
		require.Error(t, err)
		assert.True(t, IsErrAccountDisabled(err))
	})
}

func TestRequestPasswordResetTokenDisabledUser(t *testing.T) {
	t.Run("disabled user cannot request password reset token", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := RequestUserPasswordResetTokenByEmail(s, &PasswordTokenRequest{
			Email: "user17@example.com",
		})
		require.Error(t, err)
		assert.True(t, IsErrAccountDisabled(err))
	})
}

func TestCleanupOldTokens(t *testing.T) {
	t.Run("deletes old tokens and keeps recent ones", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Insert a recent password reset token that should NOT be deleted
		recentToken := &Token{
			UserID: 1,
			Token:  "recenttoken",
			Kind:   TokenPasswordReset,
		}
		_, err := s.Insert(recentToken)
		require.NoError(t, err)

		deleted, err := CleanupOldTokens(s)
		require.NoError(t, err)

		// Fixtures have three old tokens that should be cleaned up:
		// id=1 (kind=1, TokenPasswordReset, created 2021), id=4 (kind=3, TokenAccountDeletion, created 2021),
		// and id=5 (kind=1, TokenPasswordReset for disabled user, created 2024)
		assert.Equal(t, int64(3), deleted)

		err = s.Commit()
		require.NoError(t, err)

		// The old password reset token from fixtures should be gone
		db.AssertMissing(t, "user_tokens", map[string]interface{}{
			"id": 1,
		})
		// The old account deletion token from fixtures should be gone
		db.AssertMissing(t, "user_tokens", map[string]interface{}{
			"id": 4,
		})
		// The recent token should still exist
		db.AssertExists(t, "user_tokens", map[string]interface{}{
			"token": "recenttoken",
			"kind":  TokenPasswordReset,
		}, false)
	})
	t.Run("deletes old email confirm tokens only with a pending email change", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("pending_email").Update(&User{PendingEmail: "p@example.com"})
		require.NoError(t, err)

		withPending, err := generateToken(s, &User{ID: 1}, TokenEmailConfirm)
		require.NoError(t, err)
		withoutPending, err := generateToken(s, &User{ID: 2}, TokenEmailConfirm)
		require.NoError(t, err)

		_, err = s.In("id", withPending.ID, withoutPending.ID).
			Cols("created").
			Update(&Token{Created: time.Now().Add(-25 * time.Hour)})
		require.NoError(t, err)

		_, err = CleanupOldTokens(s)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "user_tokens", map[string]interface{}{"id": withPending.ID})
		db.AssertExists(t, "user_tokens", map[string]interface{}{"id": withoutPending.ID}, false)
	})
	t.Run("deletes tokens just over a day old when the server is behind UTC", func(t *testing.T) {
		loc, err := time.LoadLocation("America/New_York")
		require.NoError(t, err)
		originalLocal := time.Local                      //nolint:gosmopolitan // simulates a server behind UTC
		time.Local = loc                                 //nolint:gosmopolitan // simulates a server behind UTC
		t.Cleanup(func() { time.Local = originalLocal }) //nolint:gosmopolitan // restores the real zone

		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		token, err := generateToken(s, &User{ID: 1}, TokenPasswordReset)
		require.NoError(t, err)
		_, err = s.ID(token.ID).Cols("created").Update(&Token{Created: time.Now().Add(-25 * time.Hour)})
		require.NoError(t, err)

		_, err = CleanupOldTokens(s)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "user_tokens", map[string]interface{}{"id": token.ID})
	})
	t.Run("does not delete email confirm tokens", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := CleanupOldTokens(s)
		require.NoError(t, err)

		err = s.Commit()
		require.NoError(t, err)

		// The old email confirm tokens (kind=2) from fixtures should still exist
		db.AssertExists(t, "user_tokens", map[string]interface{}{
			"id":   2,
			"kind": TokenEmailConfirm,
		}, false)
		db.AssertExists(t, "user_tokens", map[string]interface{}{
			"id":   3,
			"kind": TokenEmailConfirm,
		}, false)
	})
}

func TestAccountDeletionOnlyNewestTokenWorks(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	defer config.MailerEnabled.Set(config.MailerEnabled.GetBool())
	config.MailerEnabled.Set(true)
	defer mail.ResetSent()

	user, err := GetUserWithEmail(s, &User{ID: 1})
	require.NoError(t, err)
	request := func() string {
		mail.ResetSent()
		require.NoError(t, RequestDeletion(s, user))
		return tokenFromSentMail(t, "accountDeletionConfirm")
	}
	first := request()
	second := request()

	err = ConfirmDeletion(s, user, first)
	require.ErrorAs(t, err, &ErrInvalidDeletionToken{})
	require.NoError(t, ConfirmDeletion(s, user, second))
}

func TestConfirmDeletion(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		user := &User{ID: 1}
		err := ConfirmDeletion(s, user, "deletiontesttoken")
		require.NoError(t, err)

		updatedUser, err := GetUserByID(s, 1)
		require.NoError(t, err)
		assert.False(t, updatedUser.DeletionScheduledAt.IsZero())
	})
	t.Run("invalid token", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		user := &User{ID: 1}
		err := ConfirmDeletion(s, user, "invalidtoken")
		require.Error(t, err)
		assert.True(t, IsErrInvalidDeletionToken(err))

		invalidErr := err.(ErrInvalidDeletionToken)
		assert.Equal(t, "invalidtoken", invalidErr.Token)
	})
	t.Run("token user mismatch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		user := &User{ID: 3}
		err := ConfirmDeletion(s, user, "deletiontesttoken")
		require.Error(t, err)
		assert.True(t, IsErrTokenUserMismatch(err))

		mismatchErr := err.(ErrTokenUserMismatch)
		assert.Equal(t, int64(1), mismatchErr.TokenUserID)
		assert.Equal(t, int64(3), mismatchErr.UserID)
	})
	t.Run("removes token after successful confirmation", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		token := "deletiontesttoken"

		user := &User{ID: 1}
		err := ConfirmDeletion(s, user, token)
		require.NoError(t, err)

		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "user_tokens", map[string]interface{}{
			"token": utils.Sha256Hex(token),
			"kind":  TokenAccountDeletion,
		})
	})
}

func TestGetUserByID_DisabledUser(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// user17 is disabled (status=2)
	u, err := GetUserByID(s, 17)
	require.Error(t, err)
	assert.True(t, IsErrAccountDisabled(err), "GetUserByID should return ErrAccountDisabled, got: %v", err)
	// User should still be returned alongside the error
	assert.NotNil(t, u)
	assert.Equal(t, int64(17), u.ID)
}

func TestGetUserByID_ActiveUser(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// user1 is active
	u, err := GetUserByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, int64(1), u.ID)
}

func TestGetUserByID_AfterBatchLoadKeepsStatusCheck(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	t.Cleanup(func() { db.LoadAndAssertFixtures(t) })
	s := db.NewSession()
	defer s.Close()
	// Commit so the second session's write below is visible; a commit does not dirty the memo.
	require.NoError(t, s.Commit())

	batch, err := GetUsersByIDs(s, []int64{17, 18, 1})
	require.NoError(t, err)
	require.Len(t, batch, 3)
	assert.Empty(t, batch[17].Email)
	assert.Empty(t, batch[18].Email)

	disabled, err := GetUserByID(s, 17)
	require.True(t, IsErrAccountDisabled(err))
	require.NotNil(t, disabled)
	assert.Equal(t, int64(17), disabled.ID)
	assert.Empty(t, disabled.Email)

	locked, err := GetUserByID(s, 18)
	require.True(t, IsErrAccountLocked(err))
	require.NotNil(t, locked)
	assert.Equal(t, int64(18), locked.ID)

	s2 := db.NewSession()
	defer s2.Close()
	_, err = s2.ID(1).Cols("username").Update(&User{Username: "behind the back"})
	require.NoError(t, err)
	require.NoError(t, s2.Commit())

	first, err := GetUserByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "user1", first.Username, "a re-read that reaches the db would see the other session's write")
	first.Username = "mutated"

	second, err := GetUserByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "user1", second.Username)

	_, err = s.ID(2).Cols("name").Update(&User{Name: "any write invalidates the memo"})
	require.NoError(t, err)

	afterWrite, err := GetUserByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "behind the back", afterWrite.Username)
}

func TestGetUserForAuth(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	for _, tc := range []struct {
		name     string
		id       int64
		username string
		wantErr  func(error) bool
	}{
		{"active", 1, "user1", nil},
		{"email confirmation required", 4, "user4", IsErrEmailNotConfirmed},
		{"disabled", 17, "user17", IsErrAccountDisabled},
		{"locked", 18, "user18", IsErrAccountLocked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			byID, err := GetUserByIDForAuth(s, tc.id)
			byName, nameErr := GetUserByUsernameForAuth(s, tc.username)
			if tc.wantErr == nil {
				require.NoError(t, err)
				require.NoError(t, nameErr)
				assert.Equal(t, tc.id, byID.ID)
				assert.Equal(t, tc.id, byName.ID)
				return
			}
			assert.True(t, tc.wantErr(err), "by id: got %v", err)
			assert.True(t, tc.wantErr(nameErr), "by username: got %v", nameErr)
			assert.True(t, IsErrUserCannotAuthenticate(err))
		})
	}
}

// TOK-BOT-01
func TestGetUserForAuthChecksBotOwner(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	_, err := GetUserByIDForAuth(s, 23)
	require.NoError(t, err)

	require.NoError(t, SetUserStatus(s, &User{ID: 21}, StatusDisabled))

	_, err = GetUserByIDForAuth(s, 23)
	assert.True(t, IsErrAccountDisabled(err), "by id: got %v", err)
	_, err = GetUserByUsernameForAuth(s, "bot-owner-a-assistant")
	assert.True(t, IsErrAccountDisabled(err), "by username: got %v", err)
}

func TestGetUserBotOwner(t *testing.T) {
	t.Run("by id", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bot, err := GetUserByID(s, 23)
		require.NoError(t, err)
		require.NotNil(t, bot.BotOwner)
		assert.Equal(t, int64(21), bot.BotOwner.ID)
		assert.Equal(t, "user_bot_owner_a", bot.BotOwner.Username)
		assert.Empty(t, bot.BotOwner.Email)
	})
	t.Run("batch", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		users, err := GetUsersByIDs(s, []int64{1, 23, 24, 25})
		require.NoError(t, err)
		require.Len(t, users, 4)
		assert.Nil(t, users[1].BotOwner)
		for botID, ownerID := range map[int64]int64{23: 21, 24: 22, 25: 21} {
			require.NotNil(t, users[botID].BotOwner, "bot %d", botID)
			assert.Equal(t, ownerID, users[botID].BotOwner.ID, "bot %d", botID)
			assert.Empty(t, users[botID].BotOwner.Email, "bot %d", botID)
		}
	})
	t.Run("human has none", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u, err := GetUserByID(s, 1)
		require.NoError(t, err)
		assert.Nil(t, u.BotOwner)

		j, err := json.Marshal(u)
		require.NoError(t, err)
		assert.NotContains(t, string(j), "bot_owner")
	})
	t.Run("disabled owner is still attached", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, SetUserStatus(s, &User{ID: 21}, StatusDisabled))

		bot, err := GetUserByID(s, 23)
		require.NoError(t, err)
		require.NotNil(t, bot.BotOwner)
		assert.Equal(t, int64(21), bot.BotOwner.ID)

		users, err := GetUsersByIDs(s, []int64{25})
		require.NoError(t, err)
		require.NotNil(t, users[25].BotOwner)
		assert.Equal(t, int64(21), users[25].BotOwner.ID)
	})
	t.Run("locked owner is still attached", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, SetUserStatus(s, &User{ID: 22}, StatusAccountLocked))

		bot, err := GetUserByID(s, 24)
		require.NoError(t, err)
		require.NotNil(t, bot.BotOwner)
		assert.Equal(t, int64(22), bot.BotOwner.ID)
	})
	t.Run("missing owner", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.ID(24).Cols("bot_owner_id").Update(&User{BotOwnerID: 999999})
		require.NoError(t, err)

		bot, err := GetUserByID(s, 24)
		require.NoError(t, err)
		assert.Nil(t, bot.BotOwner)
	})
	t.Run("does not leak into the memo", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		first, err := GetUserByID(s, 23)
		require.NoError(t, err)
		first.BotOwner.Name = "mutated"

		second, err := GetUserByID(s, 23)
		require.NoError(t, err)
		assert.NotEqual(t, "mutated", second.BotOwner.Name)

		owner, err := GetUserByID(s, 21)
		require.NoError(t, err)
		assert.NotEqual(t, "mutated", owner.Name)
	})
}

func TestStatusWritesKeepConcurrentDisable(t *testing.T) {
	statusOf := func(t *testing.T, id int64) Status {
		s := db.NewSession()
		defer s.Close()
		u := &User{}
		has, err := s.ID(id).Get(u)
		require.NoError(t, err)
		require.True(t, has)
		return u.Status
	}
	disable := func(t *testing.T, id int64) {
		s := db.NewSession()
		defer s.Close()
		require.NoError(t, SetUserStatus(s, &User{ID: id}, StatusDisabled))
		require.NoError(t, s.Commit())
	}

	t.Run("lockAccount does not overwrite a disabled account", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		stale := &User{ID: 1, Username: "user1", Email: "user1@example.com", Status: StatusActive}
		key := stale.GetFailedPasswordAttemptsKey()
		disable(t, 1)

		lockAccount(stale, key, &AccountLockedAfterInvalidPasswordNotification{User: stale})

		assert.Equal(t, StatusDisabled, statusOf(t, 1))
		db.AssertMissing(t, "user_tokens", map[string]interface{}{"user_id": 1, "kind": TokenPasswordReset})
	})
	t.Run("lockAccount locks an active account", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		u := &User{ID: 1, Username: "user1", Email: "user1@example.com", Status: StatusActive}

		lockAccount(u, u.GetFailedPasswordAttemptsKey(), &AccountLockedAfterInvalidPasswordNotification{User: u})

		assert.Equal(t, StatusAccountLocked, statusOf(t, 1))
	})
	t.Run("password reset unlocks a locked account", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		require.NoError(t, (&User{ID: 3}).SetStatus(s, StatusAccountLocked))
		_, err := ResetPassword(s, &PasswordReset{Token: "passwordresettesttoken", NewPassword: "12345678"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		assert.Equal(t, StatusActive, statusOf(t, 3))
	})
	t.Run("UpdateUser does not write a stale status", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		disable(t, 1)

		s := db.NewSession()
		defer s.Close()
		_, err := UpdateUser(s, &User{ID: 1, Name: "renamed", Status: StatusActive}, false)
		require.True(t, err == nil || IsErrUserStatusError(err))
		require.NoError(t, s.Commit())

		assert.Equal(t, StatusDisabled, statusOf(t, 1))
	})
}

func TestCredentialChangesRevokeTokens(t *testing.T) {
	for _, mode := range []string{"password", "reset", "email", "confirm", "update", "registration"} {
		t.Run(mode, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			u := &User{ID: 1, PendingEmail: "pending@example.com"}
			if mode == "registration" {
				u.ID = 5
				u.PendingEmail = ""
			}
			_, err := s.ID(u.ID).Cols("pending_email").Update(u)
			require.NoError(t, err)
			confirm, err := generateToken(s, u, TokenEmailConfirm)
			require.NoError(t, err)
			reset, err := generateToken(s, u, TokenPasswordReset)
			require.NoError(t, err)
			switch mode {
			case "password", "registration":
				err = UpdateUserPassword(s, u, "new-password")
			case "reset":
				_, err = ResetPassword(s, &PasswordReset{Token: reset.ClearTextToken, NewPassword: "new-password"})
			case "email":
				defer config.MailerEnabled.Set(config.MailerEnabled.GetBool())
				config.MailerEnabled.Set(false)
				err = UpdateEmail(s, &EmailUpdate{User: u, NewEmail: "direct@example.com"})
			case "confirm":
				err = ConfirmEmail(s, &EmailConfirm{Token: confirm.ClearTextToken})
			case "update":
				_, err = UpdateUser(s, &User{ID: u.ID, Email: "updated@example.com"}, false)
			}
			require.NoError(t, err)
			remaining, err := getToken(s, reset.ClearTextToken, TokenPasswordReset)
			require.NoError(t, err)
			require.Nil(t, remaining)
			if mode == "email" {
				return
			}
			remaining, err = getToken(s, confirm.ClearTextToken, TokenEmailConfirm)
			require.NoError(t, err)
			if mode == "registration" {
				require.NotNil(t, remaining)
				return
			}
			require.Nil(t, remaining)
			updated, err := GetUserByID(s, u.ID)
			require.NoError(t, err)
			require.Empty(t, updated.PendingEmail)
		})
	}
}

func TestLocalPasswordDisabled(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	defer config.AuthLocalEnabled.Set(config.AuthLocalEnabled.GetBool())
	config.AuthLocalEnabled.Set(false)
	_, err := CheckUserCredentials(context.Background(), s, &Login{Username: "user1", Password: "12345678"})
	require.True(t, IsErrWrongUsernameOrPassword(err))
}

func TestFuzzyEmailDiscovery(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	for query, want := range map[string]int{"@example.com": 0, "user1@example.com": 0, "user7@example.com": 1, "user2,user2@example.com": 1} {
		users, err := ListUsers(s, query, &User{ID: 1}, &ProjectUserOpts{MatchFuzzily: true})
		require.NoError(t, err)
		if query == "user2,user2@example.com" {
			require.NotEmpty(t, users)
			require.Equal(t, int64(2), users[0].ID)
			require.Empty(t, users[0].Email)
			continue
		}
		require.Len(t, users, want, query)
	}
}
