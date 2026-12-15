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
package migration

import (
	"testing"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/require"
)

type teams20261215120000 struct {
	ID   int64  `xorm:"bigint autoincr not null unique pk"`
	Name string `xorm:"varchar(250) not null"`
}

func (teams20261215120000) TableName() string { return "teams" }

type teamProjects20261215120000 struct {
	ID     int64 `xorm:"bigint autoincr not null unique pk"`
	TeamID int64 `xorm:"bigint not null"`
}

func (teamProjects20261215120000) TableName() string { return "team_projects" }

type inviteTeams20261215120000 struct {
	ID     int64 `xorm:"bigint autoincr not null unique pk"`
	TeamID int64 `xorm:"bigint not null"`
}

func (inviteTeams20261215120000) TableName() string { return "user_invite_link_teams" }

func TestDeleteOrphanedTeamShares20261215120000(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)

	tables := []interface{}{teams20261215120000{}, teamProjects20261215120000{}, inviteTeams20261215120000{}}
	t.Cleanup(func() {
		require.NoError(t, x.DropTables(tables...))
	})
	require.NoError(t, x.DropTables(tables...))
	require.NoError(t, x.Sync2(tables...))

	_, err = x.Insert(&teams20261215120000{ID: 1, Name: "live"})
	require.NoError(t, err)
	_, err = x.Insert(
		&teamProjects20261215120000{TeamID: 1}, &teamProjects20261215120000{TeamID: 2},
		&inviteTeams20261215120000{TeamID: 1}, &inviteTeams20261215120000{TeamID: 2},
	)
	require.NoError(t, err)

	require.NoError(t, deleteOrphanedTeamShares20261215120000(x))

	shares := []*teamProjects20261215120000{}
	require.NoError(t, x.Find(&shares))
	require.Len(t, shares, 1)
	require.Equal(t, int64(1), shares[0].TeamID)

	invites := []*inviteTeams20261215120000{}
	require.NoError(t, x.Find(&invites))
	require.Len(t, invites, 1)
	require.Equal(t, int64(1), invites[0].TeamID)
}
