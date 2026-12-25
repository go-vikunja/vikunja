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
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProject_CanRead_LinkShare(t *testing.T) {
	for _, tc := range []struct {
		name      string
		share     *LinkSharing
		projectID int64
		want      bool
	}{
		{name: "read share on its project", share: &LinkSharing{ID: 1, ProjectID: 1, Permission: PermissionRead}, projectID: 1, want: true},
		{name: "admin share on its project", share: &LinkSharing{ID: 3, ProjectID: 3, Permission: PermissionAdmin}, projectID: 3, want: true},
		{name: "read share on another project", share: &LinkSharing{ID: 1, ProjectID: 1, Permission: PermissionRead}, projectID: 2, want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			can, _, err := (&Project{ID: tc.projectID}).CanRead(s, tc.share)
			require.NoError(t, err)
			assert.Equal(t, tc.want, can)
		})
	}
}

func TestProject_CanUpdate_DetachToRoot(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// Project 12 is a child of 27, both owned by user 6.
	can, err := (&Project{ID: 12, ParentProjectID: Ptr(int64(0))}).CanUpdate(s, &user.User{ID: 6})
	require.NoError(t, err)
	assert.True(t, can)
}

func TestProject_CanUpdate_StaysArchived(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("editing while archived", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := (&Project{ID: 22, IsArchived: true}).CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("un-archiving", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := (&Project{ID: 22, IsArchived: false}).CanUpdate(s, u)
		require.NoError(t, err)
		assert.True(t, can)
	})
}
