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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Fixture guests: 26 accepted (write on project 41), 27 pending (read on 41), 28 disabled and unbound.
// Project 42 is a child of 41.

func TestGuest_ProjectUserCreate(t *testing.T) {
	t.Run("rejects a guest target", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&ProjectUser{Username: "guest_accepted", ProjectID: 2, Permission: PermissionRead}).Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrGuestSingleProject(err))
		db.AssertMissing(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 2})
	})
	t.Run("rejects admin permission for a guest", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&ProjectUser{Username: "guest_accepted", ProjectID: 2, Permission: PermissionAdmin}).Create(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrGuestCannotBeProjectAdmin(err))
	})
	t.Run("still shares with a regular user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&ProjectUser{Username: "user1", ProjectID: 2, Permission: PermissionAdmin}).Create(s, &user.User{ID: 1})
		require.NoError(t, err)
	})
}

func TestGuest_ProjectUserUpdate(t *testing.T) {
	t.Run("rejects admin permission", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&ProjectUser{Username: "guest_accepted", ProjectID: 41, Permission: PermissionAdmin}).Update(s, &user.User{ID: 6})
		require.Error(t, err)
		assert.True(t, IsErrGuestCannotBeProjectAdmin(err))
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41, "permission": PermissionWrite}, false)
	})
	t.Run("changes between read and write", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&ProjectUser{Username: "guest_accepted", ProjectID: 41, Permission: PermissionRead}).Update(s, &user.User{ID: 6})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertExists(t, "users_projects", map[string]interface{}{"user_id": 26, "project_id": 41, "permission": PermissionRead}, false)
	})
}

func TestGuest_TeamMemberCreate(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	err := (&TeamMember{TeamID: 1, Username: "guest_accepted"}).Create(s, &user.User{ID: 1})
	require.Error(t, err)
	assert.True(t, IsErrGuestCannotBeTeamMember(err))
	db.AssertMissing(t, "team_members", map[string]interface{}{"user_id": 26})
}

func TestGuest_ProjectCanCreate(t *testing.T) {
	guest := &user.User{ID: 26}

	t.Run("denied for a top-level project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := (&Project{Title: "top"}).CanCreate(s, guest)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("denied for a sub-project of a project it can write to", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		parent := &Project{ID: 41}
		canWrite, err := parent.CanWrite(s, guest)
		require.NoError(t, err)
		require.True(t, canWrite)

		parentID := int64(41)
		can, err := (&Project{Title: "sub", ParentProjectID: &parentID}).CanCreate(s, guest)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("denied for a sub-project even with a stale claim", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		parentID := int64(42)
		can, err := (&Project{Title: "sub", ParentProjectID: &parentID}).CanCreate(s, &user.User{ID: 26, IsGuest: false})
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("allowed for a regular user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := (&Project{Title: "top"}).CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})
}

func TestGuest_ReassignProjectOwner(t *testing.T) {
	t.Run("refuses a guest", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := ReassignProjectOwner(s, &user.User{ID: 1}, 41, 26)
		require.Error(t, err)
		assert.True(t, IsErrGuestCannotOwnProject(err))
		db.AssertExists(t, "projects", map[string]interface{}{"id": 41, "owner_id": 6}, false)
	})
}

func TestGuest_SetUserAdminFlag(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	_, err := SetUserAdminFlag(s, &user.User{ID: 1}, 26, true)
	require.Error(t, err)
	assert.True(t, user.IsErrGuestCannotBeAdmin(err))
	db.AssertExists(t, "users", map[string]interface{}{"id": 26, "is_admin": false}, false)
}

func TestGuest_GlobalUserSearch(t *testing.T) {
	searcher := &user.User{ID: 1}

	t.Run("global search never returns a guest", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		for _, search := range []string{"guest_accepted", "guest_pending", "guest_accepted@example.com", "guest_pending@example.com"} {
			found, err := user.SearchUsers(s, search, searcher)
			require.NoError(t, err)
			assert.Empty(t, found, search)
		}
	})
	t.Run("global search still finds regular users", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		found, err := user.SearchUsers(s, "user2", searcher)
		require.NoError(t, err)
		require.Len(t, found, 1)
		assert.Equal(t, int64(2), found[0].ID)
	})
	t.Run("project search returns guests", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		found, err := ListUsersFromProject(s, &Project{ID: 41}, &user.User{ID: 6}, "guest")
		require.NoError(t, err)
		ids := []int64{}
		for _, u := range found {
			ids = append(ids, u.ID)
			assert.True(t, u.IsGuest)
		}
		assert.ElementsMatch(t, []int64{26, 27}, ids)
	})
}

func TestGuest_ProjectDuplicateSkipsGuestShares(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	doer := &user.User{ID: 6}

	_, err := s.Insert(&ProjectUser{ProjectID: 41, UserID: 2, Permission: PermissionRead})
	require.NoError(t, err)

	duplicate := &ProjectDuplicate{ProjectID: 41, DuplicateShares: true}
	can, err := duplicate.CanCreate(s, doer)
	require.NoError(t, err)
	require.True(t, can)
	require.NoError(t, duplicate.Create(s, doer))
	require.NoError(t, s.Commit())

	db.AssertExists(t, "users_projects", map[string]interface{}{"project_id": duplicate.Project.ID, "user_id": 2}, false)
	db.AssertMissing(t, "users_projects", map[string]interface{}{"project_id": duplicate.Project.ID, "user_id": 26})
	db.AssertMissing(t, "users_projects", map[string]interface{}{"project_id": duplicate.Project.ID, "user_id": 27})
}

func TestGuest_DeleteOwnerHandover(t *testing.T) {
	t.Run("promotes a regular user and never the guest", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		project := &Project{Title: "owned by user22", OwnerID: 22}
		insertTestProject(t, s, project)
		_, err := s.Insert(
			&ProjectUser{ProjectID: project.ID, UserID: 26, Permission: PermissionWrite},
			&ProjectUser{ProjectID: project.ID, UserID: 2, Permission: PermissionRead},
		)
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 22}))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "projects", map[string]interface{}{"id": project.ID, "owner_id": 2}, false)
		db.AssertExists(t, "users_projects", map[string]interface{}{"project_id": project.ID, "user_id": 2, "permission": PermissionAdmin}, false)
		db.AssertExists(t, "users_projects", map[string]interface{}{"project_id": project.ID, "user_id": 26, "permission": PermissionWrite}, false)
	})
	t.Run("deletes a project with only guests left", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		project := &Project{Title: "owned by user22", OwnerID: 22}
		insertTestProject(t, s, project)
		_, err := s.Insert(&ProjectUser{ProjectID: project.ID, UserID: 26, Permission: PermissionWrite})
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 22}))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "projects", map[string]interface{}{"id": project.ID})
		db.AssertMissing(t, "users_projects", map[string]interface{}{"project_id": project.ID})
	})
}
