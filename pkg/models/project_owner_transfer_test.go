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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

// Project 3 is owned by user 3 and directly shared (read) with users 1 and 2.
const transferProjectID = 3

func transferDoer() *user.User { return &user.User{ID: 3, Username: "user3"} }

func shareRow(t *testing.T, userID int64) (*ProjectUser, bool) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	pu := &ProjectUser{}
	exists, err := s.Where("project_id = ? AND user_id = ?", transferProjectID, userID).Get(pu)
	require.NoError(t, err)
	return pu, exists
}

func TestTransferProjectOwnership(t *testing.T) {
	t.Run("hands the project over and keeps the old owner as admin", func(t *testing.T) {
		adminActionsSetup(t)
		s := db.NewSession()
		defer s.Close()

		p, err := TransferProjectOwnership(s, transferDoer(), transferProjectID, 2)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		assert.Equal(t, int64(2), p.OwnerID)
		require.NotNil(t, p.Owner)
		assert.Equal(t, int64(2), p.Owner.ID)

		stored, err := GetProjectSimpleByID(s, transferProjectID)
		require.NoError(t, err)
		assert.Equal(t, int64(2), stored.OwnerID)

		_, newOwnerShare := shareRow(t, 2)
		assert.False(t, newOwnerShare, "the new owner's share must be gone")
		oldOwnerShare, ok := shareRow(t, 3)
		require.True(t, ok, "the old owner must keep a share")
		assert.Equal(t, PermissionAdmin, oldOwnerShare.Permission)
		_, otherShare := shareRow(t, 1)
		assert.True(t, otherShare, "other shares stay untouched")

		s2 := db.NewSession()
		defer s2.Close()
		isAdmin, err := (&Project{ID: transferProjectID}).IsAdmin(s2, &user.User{ID: 3})
		require.NoError(t, err)
		assert.True(t, isAdmin)
		isOwnerAdmin, err := (&Project{ID: transferProjectID}).IsAdmin(s2, &user.User{ID: 2})
		require.NoError(t, err)
		assert.True(t, isOwnerAdmin)

		evt := singleDispatchedEvent[*ProjectOwnerTransferredEvent](t)
		assert.Equal(t, int64(3), evt.Doer.ID)
		assert.Equal(t, int64(transferProjectID), evt.Project.ID)
		assert.Equal(t, int64(3), evt.OldOwnerID)
		assert.Equal(t, int64(2), evt.NewOwnerID)
	})

	t.Run("subprojects keep their owner", func(t *testing.T) {
		adminActionsSetup(t)
		s := db.NewSession()
		defer s.Close()
		_, err := s.ID(1).Cols("parent_project_id").Update(&Project{ParentProjectID: new(int64(transferProjectID))})
		require.NoError(t, err)

		_, err = TransferProjectOwnership(s, transferDoer(), transferProjectID, 2)
		require.NoError(t, err)
		child, err := GetProjectSimpleByID(s, 1)
		require.NoError(t, err)
		assert.Equal(t, int64(1), child.OwnerID)
	})

	refused := func(name string, setup func(t *testing.T, s *xorm.Session), projectID, target int64, check func(t *testing.T, err error)) {
		t.Run(name, func(t *testing.T) {
			adminActionsSetup(t)
			s := db.NewSession()
			defer s.Close()
			if setup != nil {
				setup(t, s)
			}
			_, err := TransferProjectOwnership(s, transferDoer(), projectID, target)
			require.Error(t, err)
			check(t, err)
			events.DispatchPending(context.Background(), s)
			assert.Zero(t, events.CountDispatchedEvents((&ProjectOwnerTransferredEvent{}).Name()))
		})
	}
	invalidData := func(t *testing.T, err error) { assert.True(t, IsErrInvalidData(err), "got %T: %v", err, err) }

	refused("target without any share", nil, transferProjectID, 6, func(t *testing.T, err error) {
		assert.True(t, IsErrOwnerTransferTargetNotShared(err), "got %T", err)
	})
	refused("target only reachable through a team", func(t *testing.T, s *xorm.Session) {
		_, err := s.Where("project_id = ? AND user_id = ?", transferProjectID, 2).Delete(&ProjectUser{})
		require.NoError(t, err)
		// user 2 is still in team 1, which is shared on the project
		has, err := s.Where("team_id = 1 AND project_id = ?", transferProjectID).Exist(&TeamProject{})
		require.NoError(t, err)
		require.True(t, has)
	}, transferProjectID, 2, func(t *testing.T, err error) {
		assert.True(t, IsErrOwnerTransferTargetNotShared(err), "got %T", err)
	})
	refused("transfer to yourself", nil, transferProjectID, 3, invalidData)
	refused("bot target", nil, 44, 23, invalidData)
	refused("disabled target", nil, transferProjectID, 17, func(t *testing.T, err error) { assert.Error(t, err) })
	refused("locked target", nil, transferProjectID, 18, func(t *testing.T, err error) { assert.Error(t, err) })
	refused("target scheduled for deletion", func(t *testing.T, s *xorm.Session) {
		_, err := s.Insert(&ProjectUser{ProjectID: transferProjectID, UserID: 20})
		require.NoError(t, err)
	}, transferProjectID, 20, invalidData)
	refused("email confirmation pending", func(t *testing.T, s *xorm.Session) {
		_, err := s.ID(2).Cols("status").Update(&user.User{Status: user.StatusEmailConfirmationRequired})
		require.NoError(t, err)
	}, transferProjectID, 2, invalidData)
	refused("default project of the owner", func(t *testing.T, s *xorm.Session) {
		_, err := s.Insert(&ProjectUser{ProjectID: 4, UserID: 2})
		require.NoError(t, err)
	}, 4, 2, func(t *testing.T, err error) {
		assert.True(t, IsErrCannotTransferDefaultProject(err), "got %T", err)
	})
	refused("favorites pseudo project", nil, FavoritesPseudoProjectID, 2, invalidData)
	refused("saved filter pseudo project", nil, getProjectIDFromSavedFilterID(1), 2, invalidData)
	refused("archived project", func(t *testing.T, s *xorm.Session) {
		_, err := s.ID(transferProjectID).Cols("is_archived").Update(&Project{IsArchived: true})
		require.NoError(t, err)
	}, transferProjectID, 2, func(t *testing.T, err error) {
		assert.True(t, IsErrProjectIsArchived(err), "got %T", err)
	})
	refused("nonexistent target user", nil, transferProjectID, 99999, func(t *testing.T, err error) {
		assert.True(t, user.IsErrUserDoesNotExist(err), "got %T", err)
	})
	refused("nonexistent project", nil, 99999, 2, func(t *testing.T, err error) {
		assert.True(t, IsErrProjectDoesNotExist(err), "got %T", err)
	})

	t.Run("failed transfer leaves shares untouched", func(t *testing.T) {
		adminActionsSetup(t)
		s := db.NewSession()
		defer s.Close()
		_, err := TransferProjectOwnership(s, transferDoer(), transferProjectID, 6)
		require.Error(t, err)
		require.NoError(t, s.Rollback())
		_, ok := shareRow(t, 2)
		assert.True(t, ok)
		_, ok = shareRow(t, 3)
		assert.False(t, ok)
	})
}

func TestProject_CanTransferOwnership(t *testing.T) {
	check := func(name string, projectID int64, a web.Auth, want bool) {
		t.Run(name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			can, err := (&Project{ID: projectID}).CanTransferOwnership(s, a)
			require.NoError(t, err)
			assert.Equal(t, want, can)
		})
	}

	check("owner", transferProjectID, &user.User{ID: 3}, true)
	check("read member", transferProjectID, &user.User{ID: 1}, false)
	check("write member", 10, &user.User{ID: 1}, false)
	check("admin member", 11, &user.User{ID: 1}, false)
	check("admin share on a project owned by someone else", 29, &user.User{ID: 13}, false)
	check("unrelated user", transferProjectID, &user.User{ID: 4}, false)
	check("link share even with admin permission", 1,
		&LinkSharing{ID: 1, ProjectID: 1, Permission: PermissionAdmin, SharedByID: 1}, false)
	check("favorites pseudo project", FavoritesPseudoProjectID, &user.User{ID: 1}, false)

	t.Run("instance admin gets no bypass", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		_, err := s.ID(4).Cols("is_admin").Update(&user.User{IsAdmin: true})
		require.NoError(t, err)
		can, err := (&Project{ID: transferProjectID}).CanTransferOwnership(s, &user.User{ID: 4, IsAdmin: true})
		require.NoError(t, err)
		assert.False(t, can)
	})

	t.Run("nonexistent project errors", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		_, err := (&Project{ID: 99999}).CanTransferOwnership(s, &user.User{ID: 3})
		require.Error(t, err)
		assert.True(t, IsErrProjectDoesNotExist(err))
	})
}
