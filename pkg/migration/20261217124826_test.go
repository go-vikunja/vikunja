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

func TestDisableInaccessibleWebhooks(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	tables := []any{
		"webhooks",
		"projects",
		"project_ancestors",
		"users_projects",
		"users",
		"team_projects",
		"team_members",
	}
	require.NoError(t, x.DropTables(tables...))
	t.Cleanup(func() { require.NoError(t, x.DropTables(tables...)) })
	for _, query := range []string{
		"CREATE TABLE webhooks (owner_id INT, project_id INT, is_enabled BOOLEAN)",
		"CREATE TABLE projects (id INT, owner_id INT)",
		"CREATE TABLE project_ancestors (project_id INT, ancestor_id INT)",
		"CREATE TABLE users_projects (project_id INT, user_id INT)",
		"CREATE TABLE users (id INT, is_admin BOOLEAN)",
		"CREATE TABLE team_projects (project_id INT, team_id INT)",
		"CREATE TABLE team_members (team_id INT, user_id INT)",
		"INSERT INTO projects VALUES (1,1),(2,2)",
		"INSERT INTO project_ancestors VALUES (2,1),(2,2)",
		"INSERT INTO users_projects VALUES (1,3),(2,4)",
		"INSERT INTO users VALUES (5,true),(7,false)",
		"INSERT INTO team_projects VALUES (1,10),(2,11)",
		"INSERT INTO team_members VALUES (10,6),(11,10)",
		"INSERT INTO webhooks VALUES (1,2,true),(2,2,true),(3,2,true),(4,2,true),(5,2,true),(6,2,true),(7,2,true),(8,NULL,true),(9,0,true),(10,2,true)",
	} {
		_, err = x.Exec(query)
		require.NoError(t, err)
	}
	require.NoError(t, disableInaccessibleWebhooks(x))
	var disabled []int64
	require.NoError(t, x.Table("webhooks").Cols("owner_id").Where("is_enabled = false").Find(&disabled))
	require.Equal(t, []int64{7}, disabled)
}
