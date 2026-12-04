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

package models

import (
	"context"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/audit"
	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

// User 6 owns projects 41 and 42 and is made instance admin; user 1 stays a regular user.
func guestInviteEnv(t *testing.T) (*xorm.Session, *user.User) {
	t.Helper()
	db.LoadAndAssertFixtures(t)
	oldMailer := config.MailerEnabled.GetBool()
	config.MailerEnabled.Set(true)
	t.Cleanup(func() { config.MailerEnabled.Set(oldMailer) })
	license.SetGuestsForTests(nil)
	t.Cleanup(license.ResetForTests)
	notifications.Fake()
	t.Cleanup(notifications.Unfake)

	s := db.NewSession()
	t.Cleanup(func() { s.Close() })
	_, err := s.ID(6).Cols("is_admin").Update(&user.User{IsAdmin: true})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	return s, &user.User{ID: 6}
}

func dispatchPending(s *xorm.Session) { events.DispatchPending(context.Background(), s) }

func countInviteTokens(t *testing.T, s *xorm.Session) int64 {
	t.Helper()
	n, err := s.Where("kind = ?", user.TokenGuestInvite).Count(&user.Token{})
	require.NoError(t, err)
	return n
}

func loadUserRow(t *testing.T, s *xorm.Session, username string) *user.User {
	t.Helper()
	u := &user.User{}
	has, err := s.Where("username = ?", username).Get(u)
	require.NoError(t, err)
	require.True(t, has, "user %s", username)
	return u
}

func countUsers(t *testing.T, s *xorm.Session) int64 {
	t.Helper()
	n, err := s.Count(&user.User{})
	require.NoError(t, err)
	return n
}

func TestInviteGuest_Who(t *testing.T) {
	t.Run("instance admin and project admin succeeds", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:      "new@example.com",
			Permission: PermissionRead,
		})
		require.NoError(t, err)
		assert.True(t, out.IsGuest)
		assert.True(t, out.Pending)
	})
	t.Run("project admin without instance admin is refused", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		_, err := s.ID(6).Cols("is_admin").Update(&user.User{IsAdmin: false})
		require.NoError(t, err)
		// The claim-derived flag must not matter, the database does.
		_, err = InviteGuest(s, &user.User{
			ID:      6,
			IsAdmin: true,
		}, 41, &GuestInvite{Email: "new@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrNotInstanceAdmin(err))
		db.AssertMissing(t, "users", map[string]interface{}{"email": "new@example.com"})
	})
	t.Run("instance admin who is no project admin is refused", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		_, err := s.ID(1).Cols("is_admin").Update(&user.User{IsAdmin: true})
		require.NoError(t, err)
		// Project 41 is owned by user 6 and not shared with user 1; no admin panel license, so no bypass.
		_, err = InviteGuest(s, &user.User{ID: 1}, 41, &GuestInvite{Email: "new@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrGenericForbidden(err))
	})
	t.Run("admin permission is refused", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:      "new@example.com",
			Permission: PermissionAdmin,
		})
		require.Error(t, err)
		assert.True(t, IsErrGuestCannotBeProjectAdmin(err))
	})
	t.Run("local auth off", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		config.AuthLocalEnabled.Set(false)
		t.Cleanup(func() { config.AuthLocalEnabled.Set(true) })
		_, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "new@example.com"})
		assert.True(t, IsErrGuestsRequireLocalAuth(err))
	})
	t.Run("mailer off", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		config.MailerEnabled.Set(false)
		_, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "new@example.com"})
		assert.True(t, IsErrGuestsRequireMailer(err))
		_, err = ResendGuestInvite(s, admin, 41, "guest_pending")
		assert.True(t, IsErrGuestsRequireMailer(err))
	})
}

func TestInviteGuest_Outcomes(t *testing.T) {
	t.Run("1 unknown email creates a pending guest", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:      "new@example.com",
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		g := loadUserRow(t, s, out.Username)
		assert.True(t, g.IsGuest)
		assert.Equal(t, user.StatusEmailConfirmationRequired, g.Status)
		assert.Equal(t, user.IssuerLocal, g.Issuer)
		assert.Empty(t, g.Password)
		assert.Equal(t, int64(41), g.DefaultProjectID)
		assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), g.DeletionScheduledAt, time.Minute)
		db.AssertExists(t, "users_projects", map[string]interface{}{
			"user_id":    g.ID,
			"project_id": 41,
			"permission": PermissionWrite,
		}, false)
		db.AssertExists(t, "user_tokens", map[string]interface{}{
			"user_id": g.ID,
			"kind":    user.TokenGuestInvite,
		}, false)
		db.AssertMissing(t, "projects", map[string]interface{}{"owner_id": g.ID})
		dispatchPending(s)
		events.AssertDispatched(t, &GuestInvitedEvent{})
	})
	t.Run("2 regular account", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		before := countUsers(t, s)
		_, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "user1@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrGuestEmailBelongsToUser(err))
		assert.Equal(t, before, countUsers(t, s))
	})
	t.Run("2 regular account wins over a guest with the same email", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := s.Insert(&user.User{
			Username: "twin",
			Email:    "user1@example.com",
			IsGuest:  true,
			Issuer:   "ldap",
			Status:   user.StatusDisabled,
		})
		require.NoError(t, err)
		_, err = InviteGuest(s, admin, 41, &GuestInvite{Email: "user1@example.com"})
		assert.True(t, IsErrGuestEmailBelongsToUser(err))
	})
	t.Run("3 guest with access, accepted and pending", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		for _, email := range []string{
			"guest_accepted@example.com",
			"guest_pending@example.com",
		} {
			_, err := InviteGuest(s, admin, 41, &GuestInvite{Email: email})
			require.Error(t, err)
			assert.True(t, IsErrUserAlreadyHasAccess(err), email)
		}
	})
	t.Run("3 guest bound to an ancestor", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := InviteGuest(s, admin, 42, &GuestInvite{Email: "guest_accepted@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrUserAlreadyHasAccess(err))
	})
	t.Run("4 guest bound to another project", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := s.ID(1).Cols("is_admin").Update(&user.User{IsAdmin: true})
		require.NoError(t, err)
		// Project 1 is owned by user 1.
		_, err = InviteGuest(s, &user.User{ID: 1}, 1, &GuestInvite{Email: "guest_accepted@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrGuestBoundElsewhere(err))
		_ = admin
	})
	t.Run("4 guest bound to a sub-project", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := s.Where("user_id = ?", 26).Cols("project_id").Update(&ProjectUser{ProjectID: 42})
		require.NoError(t, err)
		_, err = InviteGuest(s, admin, 41, &GuestInvite{Email: "guest_accepted@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrGuestBoundElsewhere(err))
		db.AssertMissing(t, "users_projects", map[string]interface{}{
			"user_id":    26,
			"project_id": 41,
		})
	})
	t.Run("5 disabled guest in the window with a password is reactivated", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:      "guest_disabled@example.com",
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.False(t, out.Pending)

		g := loadUserRow(t, s, "guest_disabled")
		assert.Equal(t, user.StatusActive, g.Status)
		assert.True(t, g.DeletionScheduledAt.IsZero())
		assert.Equal(t, int64(41), g.DefaultProjectID)
		assert.NotEmpty(t, g.Password)
		db.AssertExists(t, "users_projects", map[string]interface{}{
			"user_id":    28,
			"project_id": 41,
			"permission": PermissionWrite,
		}, false)
		db.AssertMissing(t, "user_tokens", map[string]interface{}{
			"user_id": 28,
			"kind":    user.TokenGuestInvite,
		})
		dispatchPending(s)
		events.AssertDispatched(t, &GuestReactivatedEvent{})
	})
	t.Run("5 disabled guest without a password gets a new invite", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := s.ID(28).Cols("password").Update(&user.User{Password: ""})
		require.NoError(t, err)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "guest_disabled@example.com"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.True(t, out.Pending)

		g := loadUserRow(t, s, "guest_disabled")
		assert.Equal(t, user.StatusEmailConfirmationRequired, g.Status)
		assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), g.DeletionScheduledAt, time.Minute)
		db.AssertExists(t, "user_tokens", map[string]interface{}{
			"user_id": 28,
			"kind":    user.TokenGuestInvite,
		}, false)
	})
	t.Run("5 needs a slot", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		// Fixtures hold two guests which count: 26 and 27.
		license.SetGuestsForTests(Ptr(int64(2)))
		_, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "guest_disabled@example.com"})
		require.Error(t, err)
		assert.True(t, IsErrGuestCapReached(err))
		db.AssertMissing(t, "users_projects", map[string]interface{}{"user_id": 28})
	})
}

func TestInviteGuest_Username(t *testing.T) {
	t.Run("chosen username is kept", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:    "new@example.com",
			Username: "client-jane",
		})
		require.NoError(t, err)
		assert.Equal(t, "client-jane", out.Username)
		db.AssertExists(t, "users", map[string]interface{}{
			"username": "client-jane",
			"email":    "new@example.com",
		}, false)
	})
	t.Run("taken username is refused before anything is created", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		before := countUsers(t, s)
		_, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:    "new@example.com",
			Username: "user1",
		})
		require.Error(t, err)
		assert.True(t, user.IsErrUsernameExists(err))
		assert.Equal(t, before, countUsers(t, s))
		db.AssertMissing(t, "users", map[string]interface{}{"email": "new@example.com"})
	})
	t.Run("invalid username is refused", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		for _, name := range []string{
			"with space",
			"bot-evil",
			"link-share-5",
		} {
			_, err := InviteGuest(s, admin, 41, &GuestInvite{
				Email:    "new@example.com",
				Username: name,
			})
			require.Error(t, err, name)
		}
		db.AssertMissing(t, "users", map[string]interface{}{"email": "new@example.com"})
	})
	t.Run("omitted username is generated", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "new@example.com"})
		require.NoError(t, err)
		assert.NotEmpty(t, out.Username)
		db.AssertExists(t, "users", map[string]interface{}{"username": out.Username}, false)
	})
}

func TestResendGuestInvite(t *testing.T) {
	t.Run("replaces the token and restarts the clock", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		pending := loadUserRow(t, s, "guest_pending")
		old, err := user.IssueGuestInvite(s, pending)
		require.NoError(t, err)
		_, err = s.ID(27).Cols("deletion_scheduled_at").Update(&user.User{DeletionScheduledAt: time.Now().Add(24 * time.Hour)})
		require.NoError(t, err)

		out, err := ResendGuestInvite(s, admin, 41, "guest_pending")
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.True(t, out.Pending)
		dispatchPending(s)
		events.AssertDispatched(t, &GuestInviteResentEvent{})

		g := loadUserRow(t, s, "guest_pending")
		assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), g.DeletionScheduledAt, time.Minute)
		_, err = user.AcceptGuestInvite(s, old.ClearTextToken, "Old", "12345678")
		assert.True(t, user.IsErrInvalidGuestInviteToken(err), "the old token must stop working")
		n, err := s.Where("user_id = ? AND kind = ?", 27, user.TokenGuestInvite).Count(&user.Token{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), n)
	})
	t.Run("an accepted guest has nothing to resend", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := ResendGuestInvite(s, admin, 41, "guest_accepted")
		assert.True(t, IsErrUserAlreadyHasAccess(err))
	})
	t.Run("a guest of another project is not found", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := ResendGuestInvite(s, admin, 42, "guest_pending")
		assert.True(t, IsErrUserDoesNotHaveAccessToProject(err))
	})
	t.Run("a regular user is not found", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := ResendGuestInvite(s, admin, 41, "user1")
		assert.True(t, IsErrUserDoesNotHaveAccessToProject(err))
	})
	t.Run("needs the instance admin", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		_, err := s.ID(6).Cols("is_admin").Update(&user.User{IsAdmin: false})
		require.NoError(t, err)
		_, err = ResendGuestInvite(s, &user.User{ID: 6}, 41, "guest_pending")
		assert.True(t, IsErrNotInstanceAdmin(err))
	})
}

func TestAcceptGuestInvite(t *testing.T) {
	invite := func(t *testing.T) (*xorm.Session, string) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{
			Email:      "new@example.com",
			Username:   "client-jane",
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		token, err := user.IssueGuestInvite(s, loadUserRow(t, s, out.Username))
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		return s, token.ClearTextToken
	}

	t.Run("activates the account", func(t *testing.T) {
		s, token := invite(t)
		g, err := AcceptGuestInvite(s, token, "Jane Client", "supersecret")
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.True(t, g.IsGuest)

		row := loadUserRow(t, s, "client-jane")
		assert.Equal(t, user.StatusActive, row.Status)
		assert.Equal(t, "Jane Client", row.Name)
		assert.True(t, row.DeletionScheduledAt.IsZero())
		require.NoError(t, user.CheckUserPassword(row, "supersecret"))
		db.AssertMissing(t, "user_tokens", map[string]interface{}{
			"user_id": row.ID,
			"kind":    user.TokenGuestInvite,
		})
		dispatchPending(s)
		events.AssertDispatched(t, &GuestInviteAcceptedEvent{})

		_, err = AcceptGuestInvite(s, token, "Again", "supersecret")
		assert.True(t, user.IsErrInvalidGuestInviteToken(err), "a token works once")
	})
	t.Run("unknown token", func(t *testing.T) {
		s, _ := invite(t)
		_, err := AcceptGuestInvite(s, "nope", "Jane", "supersecret")
		assert.True(t, user.IsErrInvalidGuestInviteToken(err))
	})
	t.Run("expires after 7 days", func(t *testing.T) {
		s, token := invite(t)
		_, err := s.Where("kind = ?", user.TokenGuestInvite).Cols("created").Update(&user.Token{Created: time.Now().Add(-8 * 24 * time.Hour)})
		require.NoError(t, err)
		_, err = AcceptGuestInvite(s, token, "Jane", "supersecret")
		assert.True(t, user.IsErrInvalidGuestInviteToken(err))
	})
	t.Run("the cleanup cron sweeps expired invite tokens only", func(t *testing.T) {
		s, _ := invite(t)
		_, err := s.Where("kind = ?", user.TokenGuestInvite).Cols("created").Update(&user.Token{Created: time.Now().Add(-3 * 24 * time.Hour)})
		require.NoError(t, err)
		_, err = user.CleanupOldTokens(s)
		require.NoError(t, err)
		assert.Equal(t, int64(1), countInviteTokens(t, s), "3 days is inside the 7 day lifetime")

		_, err = s.Where("kind = ?", user.TokenGuestInvite).Cols("created").Update(&user.Token{Created: time.Now().Add(-8 * 24 * time.Hour)})
		require.NoError(t, err)
		_, err = user.CleanupOldTokens(s)
		require.NoError(t, err)
		assert.Zero(t, countInviteTokens(t, s))
	})
	t.Run("an accepted guest cannot be activated again", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		token, err := user.IssueGuestInvite(s, loadUserRow(t, s, "guest_accepted"))
		require.NoError(t, err)
		// Issuing resets the account to pending, so accept works once and only for pending guests.
		_, err = AcceptGuestInvite(s, token.ClearTextToken, "Name", "supersecret")
		require.NoError(t, err)
		_, err = AcceptGuestInvite(s, token.ClearTextToken, "Name", "supersecret")
		assert.True(t, user.IsErrInvalidGuestInviteToken(err))
	})
}

func TestPendingGuest(t *testing.T) {
	t.Run("can be assigned", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		err := (&TaskAssginee{
			TaskID: 49,
			UserID: 27,
		}).Create(s, admin)
		require.NoError(t, err)
		db.AssertExists(t, "task_assignees", map[string]interface{}{
			"task_id": 49,
			"user_id": 27,
		}, false)
	})
	t.Run("receives no notification except the invite", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		notifications.Unfake()
		pending := &user.User{ID: 27}

		other, err := pending.ShouldNotify(&TaskCreatedNotification{}, s)
		require.NoError(t, err)
		assert.False(t, other)
		deletion, err := pending.ShouldNotify(&user.AccountDeletionNotification{}, s)
		require.NoError(t, err)
		assert.False(t, deletion, "no deletion reminder for a pending guest")
		invite, err := pending.ShouldNotify(&GuestInviteNotification{}, s)
		require.NoError(t, err)
		assert.True(t, invite)

		accepted, err := (&user.User{ID: 26}).ShouldNotify(&TaskCreatedNotification{}, s)
		require.NoError(t, err)
		assert.True(t, accepted)
	})
	t.Run("is deleted once 30 days after the last invite mail passed", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		out, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "new@example.com"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		deleteUsers()
		db.AssertExists(t, "users", map[string]interface{}{"username": out.Username}, false)

		_, err = s.Where("username = ?", out.Username).Cols("deletion_scheduled_at").
			Update(&user.User{DeletionScheduledAt: time.Now().Add(-time.Minute)})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		deleteUsers()
		db.AssertMissing(t, "users", map[string]interface{}{"username": out.Username})
		db.AssertMissing(t, "users_projects", map[string]interface{}{"user_id": out.ID})
	})
}

func TestInviteGuest_License(t *testing.T) {
	tests := []struct {
		name  string
		setup func()
	}{
		{"feature missing", func() { license.SetForTests([]license.Feature{license.FeatureAdminPanel}) }},
		{"cap reached", func() { license.SetGuestsForTests(Ptr(int64(2))) }},
		{"cap below the current count", func() { license.SetGuestsForTests(Ptr(int64(1))) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, admin := guestInviteEnv(t)
			tt.setup()
			before := countUsers(t, s)

			_, err := InviteGuest(s, admin, 41, &GuestInvite{Email: "new@example.com"})
			require.Error(t, err)
			assert.True(t, IsErrGuestCapReached(err))
			assert.Equal(t, before, countUsers(t, s))

			_, err = ResendGuestInvite(s, admin, 41, "guest_pending")
			if tt.name == "cap reached" {
				require.NoError(t, err, "a cap equal to the count still covers the existing guests")
				return
			}
			require.Error(t, err)
			assert.True(t, IsErrGuestCapReached(err))
		})
	}
}

func TestProjectUserReadAll_Guests(t *testing.T) {
	s, admin := guestInviteEnv(t)
	_, err := s.Insert(&ProjectUser{
		UserID:     1,
		ProjectID:  41,
		Permission: PermissionRead,
	})
	require.NoError(t, err)

	read := func(a *user.User) map[string]*UserWithPermission {
		res, _, _, err := (&ProjectUser{ProjectID: 41}).ReadAll(s, a, "", 1, 50)
		require.NoError(t, err)
		out := map[string]*UserWithPermission{}
		for _, u := range res.([]*UserWithPermission) {
			out[u.Username] = u
		}
		return out
	}

	t.Run("project admin sees guest emails only", func(t *testing.T) {
		got := read(admin)
		require.Contains(t, got, "guest_accepted")
		assert.True(t, got["guest_accepted"].IsGuest)
		assert.False(t, got["guest_accepted"].Pending)
		assert.Equal(t, "guest_accepted@example.com", got["guest_accepted"].Email)
		assert.True(t, got["guest_pending"].Pending)
		assert.Equal(t, "guest_pending@example.com", got["guest_pending"].Email)
		assert.Empty(t, got["user1"].Email, "regular users never show an email")
		assert.False(t, got["user1"].IsGuest)
	})
	t.Run("other members see no email", func(t *testing.T) {
		got := read(&user.User{ID: 1})
		require.Contains(t, got, "guest_pending")
		assert.True(t, got["guest_pending"].Pending)
		for name, u := range got {
			assert.Empty(t, u.Email, name)
		}
	})
}

// The audit entries come through the real event router, which is what proves the registration.
func TestAuditGuestInvites(t *testing.T) {
	logfile := startAuditLogForTest(t)
	guest := &user.User{ID: 27}
	doer := &user.User{ID: 6}

	require.NoError(t, events.Dispatch(&GuestInvitedEvent{
		Doer:      doer,
		Guest:     guest,
		ProjectID: 41,
	}))
	require.NoError(t, events.Dispatch(&GuestInviteResentEvent{
		Doer:      doer,
		Guest:     guest,
		ProjectID: 41,
	}))
	require.NoError(t, events.Dispatch(&GuestInviteAcceptedEvent{
		Guest:     guest,
		ProjectID: 41,
	}))
	require.NoError(t, events.Dispatch(&GuestReactivatedEvent{
		Doer:      doer,
		Guest:     guest,
		ProjectID: 41,
	}))

	entries := waitForAuditEntries(t, logfile, 4)
	byAction := map[string]audit.Entry{}
	for _, e := range entries {
		byAction[e.Action] = e
	}
	for _, action := range []string{
		audit.ActionGuestInvited,
		audit.ActionGuestInviteResent,
		audit.ActionGuestInviteAccepted,
		audit.ActionGuestReactivated,
	} {
		require.Contains(t, byAction, action)
		assert.Equal(t, audit.UserTarget(27), byAction[action].Target)
		assert.EqualValues(t, 41, byAction[action].Metadata["project_id"])
	}
	assert.Equal(t, audit.UserActor(6), byAction[audit.ActionGuestInvited].Actor)
	assert.Equal(t, audit.UserActor(27), byAction[audit.ActionGuestInviteAccepted].Actor)
}
