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

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListUsersFromProject(t *testing.T) {
	type args struct {
		l      *Project
		search string
	}
	tests := []struct {
		name        string
		args        args
		wantUserIDs []int64
	}{
		{
			name:        "Check owner only",
			args:        args{l: &Project{ID: 18, OwnerID: 7}},
			wantUserIDs: []int64{7},
		},
		{
			// This project has another different user shared for each possible method
			name: "Check with owner and other users",
			args: args{l: &Project{ID: 19, OwnerID: 7}},
			wantUserIDs: []int64{
				1, // Shared Via Team readonly
				2, // Shared Via Team write
				3, // Shared Via Team admin

				4, // Shared Via User readonly
				5, // Shared Via User write
				6, // Shared Via User admin

				7, // Owner

				8,  // Shared Via Parent Project Team readonly
				9,  // Shared Via Parent Project Team write
				10, // Shared Via Parent Project Team admin

				11, // Shared Via Parent Project User readonly
				12, // Shared Via Parent Project User write
				13, // Shared Via Parent Project User admin
			},
		},
		{
			name: "search for user1",
			args: args{l: &Project{ID: 19, OwnerID: 7}, search: "user1"},
			wantUserIDs: []int64{
				1, // Shared Via Team readonly

				10, // Matches Partially, Shared Via NamespaceTeam admin
				11, // Matches Partially, Shared Via NamespaceUser readonly
				12, // Matches Partially, Shared Via NamespaceUser write
				13, // Matches Partially, Shared Via NamespaceUser admin
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			gotUsers, err := ListUsersFromProject(s, tt.args.l, &user.User{ID: 1}, tt.args.search)
			require.NoError(t, err)

			gotUserIDs := make([]int64, 0, len(gotUsers))
			for _, u := range gotUsers {
				gotUserIDs = append(gotUserIDs, u.ID)
			}
			assert.Equal(t, tt.wantUserIDs, gotUserIDs)
		})
	}
}

func TestVisibleProjectUserIDs(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	t.Run("project users only", func(t *testing.T) {
		ids, err := VisibleProjectUserIDs(s, 3, &user.User{ID: 1})
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{1, 2, 3}, ids)
	})

	t.Run("link share does not see private team members", func(t *testing.T) {
		config.ServiceEnablePublicTeams.Set(false)
		t.Cleanup(func() { config.ServiceEnablePublicTeams.Set(false) })
		ids, err := VisibleProjectUserIDs(s, 29, &LinkSharing{ID: 99, ProjectID: 29, Permission: PermissionRead})
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{1, 6, 11, 12, 13}, ids)
	})
}
