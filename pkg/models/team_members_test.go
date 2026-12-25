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
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTeamMember_Create(t *testing.T) {

	doer := &user.User{
		ID: 1,
	}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   1,
			Username: "user3",
		}
		err := tm.Create(s, doer)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "team_members", map[string]interface{}{
			"id":      tm.ID,
			"team_id": 1,
			"user_id": 3,
		}, false)
	})
	t.Run("already existing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   1,
			Username: "user1",
		}
		err := tm.Create(s, doer)
		require.Error(t, err)
		assert.True(t, IsErrUserIsMemberOfTeam(err))
	})
	t.Run("nonexisting user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   1,
			Username: "nonexistinguser",
		}
		err := tm.Create(s, doer)
		require.Error(t, err)
		assert.True(t, user.IsErrUserDoesNotExist(err))
	})
	t.Run("nonexisting team", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   9999999,
			Username: "user1",
		}
		err := tm.Create(s, doer)
		require.Error(t, err)
		assert.True(t, IsErrTeamDoesNotExist(err))
	})
}

func TestTeamMember_Delete(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   1,
			Username: "user1",
		}
		err := tm.Delete(s, &user.User{ID: 1})
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "team_members", map[string]interface{}{
			"team_id": 1,
			"user_id": 1,
		})
	})
	t.Run("does not clean up after a user who is not a member", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := &Team{Name: "access loss team"}
		require.NoError(t, team.Create(f.s, f.owner))
		require.NoError(t, (&TeamMember{TeamID: team.ID, Username: "user3"}).Create(f.s, f.owner))
		require.NoError(t, (&TeamProject{
			TeamID:     team.ID,
			ProjectID:  f.parent.ID,
			Permission: PermissionWrite,
		}).Create(f.s, f.owner))

		require.NoError(t, (&TeamMember{TeamID: team.ID, Username: f.member.Username}).Delete(f.s, f.owner))
		f.assertWebhooksKept(t)
	})
}

func TestTeamMember_Update(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   1,
			Username: "user1",
			Admin:    true,
		}
		err := tm.Update(s, u)
		require.NoError(t, err)
		assert.False(t, tm.Admin) // Since this endpoint toggles the permission, we should get a false for admin back.
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "team_members", map[string]interface{}{
			"team_id": 1,
			"user_id": 1,
			"admin":   false,
		}, false)
	})
	// This should have the same result as the normal run as the update function
	// should ignore what was passed.
	t.Run("explicitly false in payload", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tm := &TeamMember{
			TeamID:   1,
			Username: "user1",
			Admin:    true,
		}
		err := tm.Update(s, u)
		require.NoError(t, err)
		assert.False(t, tm.Admin)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "team_members", map[string]interface{}{
			"team_id": 1,
			"user_id": 1,
			"admin":   false,
		}, false)
	})
}

func TestTeamMember_CanDelete(t *testing.T) {
	tests := []struct {
		name   string
		teamID int64
		target string
		doer   *user.User
		want   bool
	}{
		{name: "member removes themselves", teamID: 1, target: "user2", doer: &user.User{ID: 2}, want: true},
		{name: "team admin removes another member", teamID: 1, target: "user2", doer: &user.User{ID: 1}, want: true},
		{name: "non-admin removes another member", teamID: 1, target: "user1", doer: &user.User{ID: 2}, want: false},
		{name: "non-member removes themselves", teamID: 1, target: "user3", doer: &user.User{ID: 3}, want: false},
		{name: "non-member removes themselves from external team", teamID: 14, target: "user3", doer: &user.User{ID: 3}, want: false},
		{name: "self-removal from nonexistent team", teamID: 9999, target: "user3", doer: &user.User{ID: 3}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			tm := &TeamMember{TeamID: tt.teamID, Username: tt.target}
			can, err := tm.CanDelete(s, tt.doer)
			require.NoError(t, err)
			assert.Equal(t, tt.want, can)
		})
	}
}

func TestTeamMember_CanDelete_InstanceAdminSelfRemoval(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	defer license.ResetForTests()
	s := db.NewSession()
	defer s.Close()

	_, err := s.ID(int64(3)).Cols("is_admin").Update(&user.User{IsAdmin: true})
	require.NoError(t, err)

	// User 3 is not in team 1; the self-removal shortcut must not override the admin bypass.
	can, err := (&TeamMember{TeamID: 1, Username: "user3"}).CanDelete(s, &user.User{ID: 3})
	require.NoError(t, err)
	assert.True(t, can)
}
