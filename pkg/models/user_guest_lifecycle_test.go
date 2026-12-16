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
	"testing"
	"time"

	"code.vikunja.io/api/pkg/audit"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func assertGuestUnbound(t *testing.T, s *xorm.Session, id int64) {
	t.Helper()
	u := &user.User{}
	has, err := s.ID(id).Get(u)
	require.NoError(t, err)
	require.True(t, has)
	assert.Equal(t, user.StatusDisabled, u.Status)
	assert.True(t, u.IsGuest)
	assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), u.DeletionScheduledAt, time.Minute)
	db.AssertMissing(t, "users_projects", map[string]interface{}{"user_id": id})
	db.AssertMissing(t, "sessions", map[string]interface{}{"user_id": id})
}

func removeGuestFromProject(t *testing.T, s *xorm.Session, admin *user.User, username string) {
	t.Helper()
	require.NoError(t, (&ProjectUser{Username: username, ProjectID: 41}).Delete(s, admin))
	require.NoError(t, s.Commit())
	dispatchPending(s)
}

func TestGuestUnbind_Removal(t *testing.T) {
	t.Run("disables, schedules deletion, revokes sessions and mails once", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		db.AssertExists(t, "sessions", map[string]interface{}{"user_id": 26}, false)
		events.ClearDispatchedEvents()

		removeGuestFromProject(t, s, admin, "guest_accepted")

		assertGuestUnbound(t, s, 26)
		notifications.AssertSent(t, &GuestUnboundNotification{})
		assert.Len(t, events.GetDispatchedEvents((&GuestUnboundEvent{}).Name()), 1)
	})
	t.Run("pending guest gets no mail", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		removeGuestFromProject(t, s, admin, "guest_pending")
		assertGuestUnbound(t, s, 27)
		notifications.AssertNotSent(t, &GuestUnboundNotification{})
	})
	t.Run("a pending guest's earlier invite expiry is kept", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		soon := time.Now().Add(48 * time.Hour).Truncate(time.Second)
		_, err := s.ID(27).Cols("deletion_scheduled_at").Update(&user.User{DeletionScheduledAt: soon})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		removeGuestFromProject(t, s, admin, "guest_pending")

		u := loadUserRow(t, s, "guest_pending")
		assert.WithinDuration(t, soon, u.DeletionScheduledAt, time.Second)
		assert.Equal(t, user.StatusDisabled, u.Status)
	})
	t.Run("the disabled guest still receives the access removed mail but no deletion reminder", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		removeGuestFromProject(t, s, admin, "guest_accepted")
		notifications.Unfake()

		guest := &user.User{ID: 26}
		unbound, err := guest.ShouldNotify(&GuestUnboundNotification{}, s)
		require.NoError(t, err)
		assert.True(t, unbound)
		reminder, err := guest.ShouldNotify(&user.AccountDeletionNotification{}, s)
		require.NoError(t, err)
		assert.False(t, reminder)
		other, err := guest.ShouldNotify(&TaskCreatedNotification{}, s)
		require.NoError(t, err)
		assert.False(t, other)
	})
	t.Run("assignments and subscriptions are dropped", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		require.NoError(t, (&TaskAssginee{TaskID: 49, UserID: 26}).Create(s, admin))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "task_assignees", map[string]interface{}{"task_id": 49, "user_id": 26}, false)

		removeGuestFromProject(t, s, admin, "guest_accepted")

		db.AssertMissing(t, "task_assignees", map[string]interface{}{"user_id": 26})
	})
	t.Run("the deletion cron deletes the guest after 30 days", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		removeGuestFromProject(t, s, admin, "guest_accepted")

		deleteUsers()
		db.AssertExists(t, "users", map[string]interface{}{"id": 26}, false)

		_, err := s.ID(26).Cols("deletion_scheduled_at").Update(&user.User{DeletionScheduledAt: time.Now().Add(-time.Minute)})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		deleteUsers()
		db.AssertMissing(t, "users", map[string]interface{}{"id": 26})
	})
	t.Run("tokens survive and the guest is reactivated on a new project", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := s.Insert(&APIToken{Title: "t", OwnerID: 26, ExpiresAt: time.Now().Add(time.Hour)})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		removeGuestFromProject(t, s, admin, "guest_accepted")
		db.AssertExists(t, "api_tokens", map[string]interface{}{"owner_id": 26}, false)

		out, err := InviteGuest(s, admin, 43, &GuestInvite{Email: "guest_accepted@example.com", Permission: PermissionRead})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.EqualValues(t, 26, out.ID)

		u := loadUserRow(t, s, "guest_accepted")
		assert.Equal(t, user.StatusActive, u.Status)
		assert.True(t, u.DeletionScheduledAt.IsZero())
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 43}, false)
		db.AssertExists(t, "api_tokens", map[string]interface{}{"owner_id": 26}, false)
		// Not restored on reactivation.
		db.AssertMissing(t, "task_assignees", map[string]interface{}{"user_id": 26})
	})
}

func TestGuestUnbind_ProjectDeletion(t *testing.T) {
	t.Run("purging the bound project unbinds", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		require.NoError(t, (&Project{ID: 41}).DeletePermanently(s, admin))
		require.NoError(t, s.Commit())
		dispatchPending(s)
		assertGuestUnbound(t, s, 26)
		assertGuestUnbound(t, s, 27)
		notifications.AssertSent(t, &GuestUnboundNotification{})
	})
	t.Run("purging an ancestor unbinds guests of its sub-projects", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := s.Where("user_id = ?", 26).Cols("project_id").Update(&ProjectUser{ProjectID: 42})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		require.NoError(t, (&Project{ID: 41}).DeletePermanently(s, admin))
		require.NoError(t, s.Commit())
		assertGuestUnbound(t, s, 26)
	})
	t.Run("the trash does not unbind and restoring keeps access", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		project := &Project{ID: 41}
		require.NoError(t, project.Delete(s, admin))
		require.NoError(t, s.Commit())

		u := loadUserRow(t, s, "guest_accepted")
		assert.Equal(t, user.StatusActive, u.Status)
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41}, false)

		require.NoError(t, (&Project{ID: 41}).Restore(s, admin))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41}, false)
		assert.Equal(t, user.StatusActive, loadUserRow(t, s, "guest_accepted").Status)
	})
	t.Run("a project left with only guests is deleted with its owner and the guests are unbound", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		project := &Project{Title: "owned by user22", OwnerID: 22}
		insertTestProject(t, s, project)
		_, err := s.Where("user_id = ?", 26).Cols("project_id").Update(&ProjectUser{ProjectID: project.ID})
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 22}))
		require.NoError(t, s.Commit())
		dispatchPending(s)

		db.AssertMissing(t, "projects", map[string]interface{}{"id": project.ID})
		assertGuestUnbound(t, s, 26)
	})
}

func TestSetUserStatusAsAdmin_Guests(t *testing.T) {
	t.Run("disabling a bound guest is plain", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := SetUserStatusAsAdmin(s, admin, 26, user.StatusDisabled)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		u := loadUserRow(t, s, "guest_accepted")
		assert.Equal(t, user.StatusDisabled, u.Status)
		assert.True(t, u.DeletionScheduledAt.IsZero())
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41}, false)
	})
	t.Run("re-enabling needs a free slot", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := SetUserStatusAsAdmin(s, admin, 26, user.StatusDisabled)
		require.NoError(t, err)

		// 27 is the only other guest holding a slot.
		license.SetGuestsForTests(Ptr(int64(1)))
		_, err = SetUserStatusAsAdmin(s, admin, 26, user.StatusActive)
		require.Error(t, err)
		assert.True(t, IsErrGuestCapReached(err))

		license.SetGuestsForTests(Ptr(int64(2)))
		_, err = SetUserStatusAsAdmin(s, admin, 26, user.StatusActive)
		require.NoError(t, err)
		assert.Equal(t, user.StatusActive, loadUserRow(t, s, "guest_accepted").Status)
	})
	t.Run("activating a pending guest keeps it pending", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		events.ClearDispatchedEvents()
		_, err := SetUserStatusAsAdmin(s, admin, 27, user.StatusActive)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		dispatchPending(s)
		assert.Equal(t, user.StatusEmailConfirmationRequired, loadUserRow(t, s, "guest_pending").Status)
		assert.Zero(t, events.CountDispatchedEvents((&AdminUserStatusChangedEvent{}).Name()))
	})
	t.Run("re-enabling a guest without password returns it to pending", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := SetUserStatusAsAdmin(s, admin, 27, user.StatusDisabled)
		require.NoError(t, err)
		_, err = SetUserStatusAsAdmin(s, admin, 27, user.StatusActive)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		assert.Equal(t, user.StatusEmailConfirmationRequired, loadUserRow(t, s, "guest_pending").Status)
	})
	t.Run("re-enabling an unbound guest is refused", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := SetUserStatusAsAdmin(s, admin, 28, user.StatusActive)
		require.Error(t, err)
		assert.True(t, IsErrGuestReenableUnbound(err))
		assert.Equal(t, user.StatusDisabled, loadUserRow(t, s, "guest_disabled").Status)
	})
}

func TestChangeUserStatus_Guests(t *testing.T) {
	t.Run("re-enabling an unbound guest is refused", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		u, err := user.GetUserWithEmail(s, &user.User{ID: 28})
		require.True(t, user.IsErrAccountDisabled(err))

		err = ChangeUserStatus(s, nil, u, user.StatusActive)
		require.Error(t, err)
		assert.True(t, IsErrGuestReenableUnbound(err))
		assert.Equal(t, user.StatusDisabled, loadUserRow(t, s, "guest_disabled").Status)
	})
	t.Run("re-enabling a passwordless guest leaves the coerced status on the struct", func(t *testing.T) {
		s, _ := guestInviteEnv(t)
		pending, err := user.GetUserWithEmail(s, &user.User{ID: 27})
		require.NoError(t, err)
		require.NoError(t, ChangeUserStatus(s, nil, pending, user.StatusDisabled))
		u, err := user.GetUserWithEmail(s, &user.User{ID: 27})
		require.True(t, user.IsErrAccountDisabled(err))

		require.NoError(t, ChangeUserStatus(s, nil, u, user.StatusActive))
		assert.Equal(t, user.StatusEmailConfirmationRequired, u.Status)
	})
}

func TestPromoteGuestAsAdmin(t *testing.T) {
	t.Run("accepted bound guest", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		before, err := license.GuestCount(s)
		require.NoError(t, err)

		promoted, err := PromoteGuestAsAdmin(s, admin, 26)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		dispatchPending(s)

		assert.False(t, promoted.IsGuest)
		assert.False(t, loadUserRow(t, s, "guest_accepted").IsGuest)
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41}, false)
		db.AssertExists(t, "sessions", map[string]interface{}{"user_id": 26}, false)
		after, err := license.GuestCount(s)
		require.NoError(t, err)
		assert.Equal(t, before-1, after)
		assert.Len(t, events.GetDispatchedEvents((&GuestPromotedEvent{}).Name()), 1)
		db.AssertMissing(t, "projects", map[string]interface{}{"owner_id": 26})
	})
	t.Run("pending guest", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := PromoteGuestAsAdmin(s, admin, 27)
		require.Error(t, err)
		assert.True(t, IsErrGuestCannotBePromoted(err))
	})
	t.Run("regular user", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		_, err := PromoteGuestAsAdmin(s, admin, 1)
		assert.True(t, IsErrGuestCannotBePromoted(err))
	})
	t.Run("works without a license", func(t *testing.T) {
		s, admin := guestInviteEnv(t)
		license.ResetForTests()
		_, err := PromoteGuestAsAdmin(s, admin, 26)
		require.NoError(t, err)
	})
}

func TestAdminUserList_Guests(t *testing.T) {
	s, admin := guestInviteEnv(t)

	all, _, err := ListUsersAsAdmin(s, admin, "", false, 1, 100)
	require.NoError(t, err)
	assert.Greater(t, len(all), 3)

	guests, total, err := ListUsersAsAdmin(s, admin, "", true, 1, 100)
	require.NoError(t, err)
	assert.EqualValues(t, 3, total)
	for _, g := range guests {
		assert.True(t, g.IsGuest)
	}

	projects, err := GuestProjectsForUsers(s, guests)
	require.NoError(t, err)
	assert.Equal(t, &GuestProjectRef{ID: 41, Title: "HierarchyParent"}, projects[26])
	assert.Equal(t, int64(41), projects[27].ID)
	assert.NotContains(t, projects, int64(28))
}

func TestBuildOverview_Guests(t *testing.T) {
	s, _ := guestInviteEnv(t)
	total, err := s.Table("users").Count()
	require.NoError(t, err)

	t.Run("unlimited", func(t *testing.T) {
		o, err := BuildOverview(s)
		require.NoError(t, err)
		assert.EqualValues(t, 2, o.Guests.Count)
		assert.Nil(t, o.Guests.MaxGuests)
		assert.Equal(t, total-3, o.Users)
	})
	t.Run("capped", func(t *testing.T) {
		license.SetGuestsForTests(Ptr(int64(5)))
		o, err := BuildOverview(s)
		require.NoError(t, err)
		assert.Equal(t, Ptr(int64(5)), o.Guests.MaxGuests)
	})
}

func TestAuditGuestUnboundAndPromoted(t *testing.T) {
	logfile := startAuditLogForTest(t)
	guest := &user.User{ID: 26}

	require.NoError(t, events.Dispatch(&GuestUnboundEvent{Doer: &user.User{ID: 6}, Guest: guest, ProjectID: 41}))
	require.NoError(t, events.Dispatch(&GuestPromotedEvent{Doer: &user.User{ID: 6}, Guest: guest, ProjectID: 41}))

	byAction := map[string]audit.Entry{}
	for _, e := range waitForAuditEntries(t, logfile, 2) {
		byAction[e.Action] = e
	}
	for _, action := range []string{audit.ActionGuestUnbound, audit.ActionGuestPromoted} {
		require.Contains(t, byAction, action)
		assert.Equal(t, audit.UserTarget(26), byAction[action].Target)
		assert.Equal(t, audit.UserActor(6), byAction[action].Actor)
		assert.EqualValues(t, 41, byAction[action].Metadata["project_id"])
	}
}
