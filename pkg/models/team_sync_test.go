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

	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestMigrateExternalTeamIDs(t *testing.T) {
	t.Run("moves team to new id", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := MigrateExternalTeamIDs(s, "https://some.issuer", map[string]string{"14": "guid-14"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]any{
			"id":          14,
			"external_id": "guid-14",
		}, false)
		db.AssertExists(t, "teams", map[string]any{
			"id":          15,
			"external_id": "15",
		}, false)
	})
	t.Run("only touches teams of the issuer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := MigrateExternalTeamIDs(s, "ldap", map[string]string{"14": "guid-14"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]any{
			"id":          14,
			"external_id": "14",
		}, false)
	})
	t.Run("ignores the new id being taken by another issuer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		other := &Team{
			Name:        "other issuer",
			CreatedByID: 7,
			ExternalID:  "guid-14",
			Issuer:      "ldap",
		}
		_, err := s.Insert(other)
		require.NoError(t, err)

		err = MigrateExternalTeamIDs(s, "https://some.issuer", map[string]string{"14": "guid-14"})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]any{
			"id":          14,
			"external_id": "guid-14",
		}, false)
		db.AssertExists(t, "teams", map[string]any{
			"id":          other.ID,
			"external_id": "guid-14",
			"issuer":      "ldap",
		}, false)
	})
	t.Run("moves only one team when two old ids map to the same new id", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := MigrateExternalTeamIDs(s, "https://some.issuer", map[string]string{
			"14": "guid",
			"15": "guid",
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "teams", builder.Eq{
			"issuer":      "https://some.issuer",
			"external_id": "guid",
		}, 1)
		db.AssertCount(t, "teams", builder.Or(
			builder.Eq{
				"id":          14,
				"external_id": "14",
			},
			builder.Eq{
				"id":          15,
				"external_id": "15",
			},
		), 1)
	})
	t.Run("moves the free id when another one is taken", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		free := &Team{
			Name:        "free",
			CreatedByID: 7,
			ExternalID:  "old",
			Issuer:      "https://some.issuer",
		}
		_, err := s.Insert(free)
		require.NoError(t, err)

		err = MigrateExternalTeamIDs(s, "https://some.issuer", map[string]string{
			"14":  "15",
			"old": "new",
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]any{
			"id":          14,
			"external_id": "14",
		}, false)
		db.AssertExists(t, "teams", map[string]any{
			"id":          15,
			"external_id": "15",
		}, false)
		db.AssertExists(t, "teams", map[string]any{
			"id":          free.ID,
			"external_id": "new",
		}, false)
	})
}

func TestSyncExternalTeamsForUser(t *testing.T) {
	t.Run("keeps memberships of other issuers", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u, err := user.GetUserByID(s, 10)
		require.NoError(t, err)

		err = SyncExternalTeamsForUser(s, u, []*Team{{ExternalID: "ldap-team", Name: "LDAP team"}}, user.IssuerLDAP, "LDAP")
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "team_members", map[string]any{"team_id": 14, "user_id": 10}, false)
		db.AssertExists(t, "team_members", map[string]any{"team_id": 15, "user_id": 10}, false)
	})
	t.Run("updates an existing team and adds the user once", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u, err := user.GetUserByID(s, 1)
		require.NoError(t, err)

		teams := []*Team{
			{ExternalID: "14", Name: "renamed", Description: "new description"},
			{ExternalID: "14", Name: "renamed", Description: "new description"},
		}
		require.NoError(t, SyncExternalTeamsForUser(s, u, teams, "https://some.issuer", "OIDC"))
		require.NoError(t, SyncExternalTeamsForUser(s, u, teams, "https://some.issuer", "OIDC"))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]any{
			"id":          14,
			"name":        "renamed (OIDC)",
			"description": "new description",
		}, false)
		db.AssertCount(t, "team_members", builder.Eq{"team_id": 14, "user_id": 1}, 1)
	})
	t.Run("does not write unchanged teams", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u, err := user.GetUserByID(s, 10)
		require.NoError(t, err)

		_, err = s.Exec("UPDATE teams SET name = ?, description = ?, updated = ? WHERE id = ?", "testteam14 (OIDC)", "", "2020-01-01 00:00:00", 14)
		require.NoError(t, err)

		err = SyncExternalTeamsForUser(s, u, []*Team{{ExternalID: "14", Name: "testteam14"}}, "https://some.issuer", "OIDC")
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]any{
			"id":      14,
			"updated": "2020-01-01 00:00:00",
		}, false)
	})
}
