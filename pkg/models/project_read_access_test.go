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
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetProjectReadAccess(t *testing.T) {
	const granted = ProjectReadAccessGranted

	tests := []struct {
		name      string
		projectID int64
		expected  map[int64]ProjectReadAccess
	}{
		{
			name:      "owner and direct or team shares",
			projectID: 3,
			expected: map[int64]ProjectReadAccess{
				1: granted,
				2: granted,
				3: granted,
			},
		},
		{
			name:      "team share only",
			projectID: 6,
			expected: map[int64]ProjectReadAccess{
				1: granted,
				6: granted,
			},
		},
		{
			name:      "inherited from the parent",
			projectID: 40,
			expected: map[int64]ProjectReadAccess{
				1: granted,
				2: granted,
				3: granted,
			},
		},
		{
			name:      "trashed project",
			projectID: 45,
			expected:  map[int64]ProjectReadAccess{},
		},
		{
			name:      "missing project",
			projectID: 99999,
			expected:  map[int64]ProjectReadAccess{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			access, err := GetProjectReadAccess(s, tt.projectID, []int64{1, 2, 3, 6, 13, 99999})
			require.NoError(t, err)
			assert.Equal(t, tt.expected, access)
		})
	}

	t.Run("agrees with CanRead", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		userIDs := []int64{}
		require.NoError(t, s.Table("users").Cols("id").Find(&userIDs))
		projectIDs := []int64{}
		require.NoError(t, s.Table("projects").Cols("id").Where("deleted_at IS NULL").Find(&projectIDs))
		require.NotEmpty(t, userIDs)
		require.NotEmpty(t, projectIDs)

		for _, projectID := range projectIDs {
			access, err := GetProjectReadAccess(s, projectID, userIDs)
			require.NoError(t, err)
			for _, userID := range userIDs {
				canRead, _, err := (&Project{ID: projectID}).CanRead(s, &user.User{ID: userID})
				require.NoError(t, err)
				assert.Equal(t, canRead, access[userID] != ProjectReadAccessNone, "user %d project %d", userID, projectID)
			}
		}
	})

	t.Run("tells the admin bypass from a grant", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		license.SetForTests([]license.Feature{license.FeatureAdminPanel})
		defer license.ResetForTests()
		s := db.NewSession()
		defer s.Close()
		_, err := s.ID(int64(2)).Cols("is_admin").Update(&user.User{IsAdmin: true})
		require.NoError(t, err)

		access, err := GetProjectReadAccess(s, 1, []int64{1, 2, 13})
		require.NoError(t, err)
		assert.Equal(t, map[int64]ProjectReadAccess{
			1: granted,
			2: ProjectReadAccessAdminBypass,
		}, access)

		access, err = GetProjectReadAccess(s, 3, []int64{2})
		require.NoError(t, err)
		assert.Equal(t, map[int64]ProjectReadAccess{2: granted}, access)
	})

	t.Run("returns database errors", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		db.SetSessionContext(ctx, s)

		_, err := GetProjectReadAccess(s, 1, []int64{1})
		require.ErrorIs(t, err, context.Canceled)
	})
}

func TestGetProjectsReadAccess(t *testing.T) {
	// 27 -> 12 -> 25 -> 26: user 1 reads 27, user 15 only 26. 45 is trashed.
	projectIDs := []int64{
		26,
		27,
		45,
		99999,
	}
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	defer license.ResetForTests()
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	for userID, expected := range map[int64]map[int64]ProjectReadAccess{
		1: {
			26: ProjectReadAccessGranted,
			27: ProjectReadAccessGranted,
		},
		13: {},
		15: {26: ProjectReadAccessGranted},
	} {
		access, err := GetProjectsReadAccess(s, userID, projectIDs)
		require.NoError(t, err)
		assert.Equal(t, expected, access, "user %d", userID)
	}

	_, err := s.ID(15).Cols("is_admin").Update(&user.User{IsAdmin: true})
	require.NoError(t, err)
	access, err := GetProjectsReadAccess(s, 15, projectIDs)
	require.NoError(t, err)
	assert.Equal(t, map[int64]ProjectReadAccess{
		26: ProjectReadAccessGranted,
		27: ProjectReadAccessAdminBypass,
	}, access)
}
