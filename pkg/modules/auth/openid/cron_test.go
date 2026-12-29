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

package openid

import (
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/require"
)

func TestRemoveEmptySSOTeams(t *testing.T) {
	t.Run("removes shares and invite links of empty sso teams", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		team := &models.Team{Name: "empty sso team", ExternalID: "sso-empty"}
		_, err := s.Insert(team)
		require.NoError(t, err)
		_, err = s.Insert(&models.TeamProject{TeamID: team.ID, ProjectID: 1})
		require.NoError(t, err)
		_, err = s.Insert(&models.UserInviteLinkTeam{InviteLinkID: 1, TeamID: team.ID})
		require.NoError(t, err)

		require.NoError(t, RemoveEmptySSOTeams(s))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "teams", map[string]interface{}{"id": team.ID})
		db.AssertMissing(t, "team_projects", map[string]interface{}{"team_id": team.ID})
		db.AssertMissing(t, "user_invite_link_teams", map[string]interface{}{"team_id": team.ID})
	})

	t.Run("keeps empty local teams", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		local := &models.Team{Name: "empty local team"}
		_, err := s.Insert(local)
		require.NoError(t, err)
		_, err = s.Insert(&models.TeamProject{TeamID: local.ID, ProjectID: 1})
		require.NoError(t, err)

		require.NoError(t, RemoveEmptySSOTeams(s))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "teams", map[string]interface{}{"id": local.ID}, false)
		db.AssertExists(t, "team_projects", map[string]interface{}{"team_id": local.ID}, false)
	})
}
