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

func TestPseudoProjectPermissions(t *testing.T) {
	filterProjectID := getProjectIDFromSavedFilterID(1)

	type permissions struct {
		canRead   bool
		canWrite  bool
		canUpdate bool
		canDelete bool
		isAdmin   bool
	}
	all := permissions{
		canRead:   true,
		canWrite:  true,
		canUpdate: true,
		canDelete: true,
		isAdmin:   true,
	}

	tests := []struct {
		name          string
		projectID     int64
		userID        int64
		instanceAdmin bool
		want          permissions
		maxPermission Permission
	}{
		{
			name:          "favorites",
			projectID:     FavoritesPseudoProjectID,
			userID:        1,
			want:          permissions{canRead: true},
			maxPermission: PermissionRead,
		},
		{
			name:      "saved filter owned by the user",
			projectID: filterProjectID,
			userID:    1,
			// Even owning the filter must not bypass the write-denied rule for its pseudo project.
			want: permissions{
				canRead:   true,
				canUpdate: true,
			},
			maxPermission: PermissionAdmin,
		},
		{
			name:      "saved filter owned by someone else",
			projectID: filterProjectID,
			userID:    2,
		},
		{
			name:          "owned project",
			projectID:     1,
			userID:        1,
			want:          all,
			maxPermission: PermissionAdmin,
		},
		{
			name:      "project without access",
			projectID: 20,
			userID:    1,
		},
		{
			name:          "favorites as instance admin",
			projectID:     FavoritesPseudoProjectID,
			userID:        2,
			instanceAdmin: true,
			want:          permissions{canRead: true},
			maxPermission: PermissionRead,
		},
		{
			// The admin bypass must not skip the filter owner check.
			name:          "saved filter as instance admin",
			projectID:     filterProjectID,
			userID:        2,
			instanceAdmin: true,
		},
		{
			name:          "project as instance admin",
			projectID:     1,
			userID:        2,
			instanceAdmin: true,
			want:          all,
			maxPermission: PermissionAdmin,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			if tt.instanceAdmin {
				license.SetForTests([]license.Feature{license.FeatureAdminPanel})
				defer license.ResetForTests()
				_, err := s.ID(tt.userID).Cols("is_admin").Update(&user.User{IsAdmin: true})
				require.NoError(t, err)
			}

			u := &user.User{ID: tt.userID}
			project := func() *Project {
				return &Project{ID: tt.projectID}
			}
			var got permissions

			canRead, maxPermission, err := project().CanRead(s, u)
			require.NoError(t, err)
			got.canRead = canRead
			got.canWrite, err = project().CanWrite(s, u)
			require.NoError(t, err)
			got.canUpdate, err = project().CanUpdate(s, u)
			require.NoError(t, err)
			got.canDelete, err = project().CanDelete(s, u)
			require.NoError(t, err)
			got.isAdmin, err = project().IsAdmin(s, u)
			require.NoError(t, err)

			assert.Equal(t, tt.want, got)
			if canRead {
				assert.Equal(t, int(tt.maxPermission), maxPermission)
			}
		})
	}
}

// 0 is not a pseudo id, it means "no project" and keeps erroring out.
func TestProjectPermissionsWithoutProject(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}
	doesNotExist := ErrProjectDoesNotExist{ID: 0}

	can, _, err := (&Project{}).CanRead(s, u)
	require.ErrorIs(t, err, doesNotExist)
	assert.False(t, can)
	can, err = (&Project{}).CanUpdate(s, u)
	require.ErrorIs(t, err, doesNotExist)
	assert.False(t, can)
	can, err = (&Project{}).CanDelete(s, u)
	require.ErrorIs(t, err, doesNotExist)
	assert.False(t, can)
	can, err = (&Project{}).IsAdmin(s, u)
	require.ErrorIs(t, err, doesNotExist)
	assert.False(t, can)

	can, err = (&Project{}).CanWrite(s, u)
	require.NoError(t, err)
	assert.False(t, can)
}

func TestIsPseudoProjectID(t *testing.T) {
	assert.True(t, IsPseudoProjectID(FavoritesPseudoProjectID))
	assert.True(t, IsPseudoProjectID(getProjectIDFromSavedFilterID(1)))
	assert.False(t, IsPseudoProjectID(0))
	assert.False(t, IsPseudoProjectID(1))
}

func TestProjectReadAllReportsFavoritesPermission(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1, Username: "user1"}

	all, _, _, err := (&Project{Expand: ProjectExpandableRights}).ReadAll(s, u, "", 1, 500)
	require.NoError(t, err)

	seen := false
	for _, project := range all.([]*Project) {
		if project.ID != FavoritesPseudoProjectID {
			continue
		}

		seen = true
		require.NotNil(t, project.MaxPermission, "favorites pseudo project must report a permission")
		assert.Equal(t, PermissionRead, *project.MaxPermission)
	}
	assert.True(t, seen, "favorites pseudo project should show up in the project list")
}
