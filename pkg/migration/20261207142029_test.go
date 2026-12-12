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
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"github.com/stretchr/testify/require"
)

type projectBeforeIdentifierExpansion struct {
	ID         int64  `xorm:"pk"`
	Identifier string `xorm:"varchar(10) null"`
	Title      string `xorm:"varchar(64) not null unique"`
}

func (projectBeforeIdentifierExpansion) TableName() string { return "projects" }

func TestExpandProjectIdentifier(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	before := projectBeforeIdentifierExpansion{}
	require.NoError(t, x.DropTables(before))
	t.Cleanup(func() { require.NoError(t, x.DropTables(before)) })
	require.NoError(t, x.Sync2(before))
	_, err = x.Insert(&projectBeforeIdentifierExpansion{ID: 1, Identifier: "OLD-001", Title: "Original project"})
	require.NoError(t, err)

	require.NoError(t, expandProjectIdentifier(x))
	found, err := x.ID(1).Get(&before)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "OLD-001", before.Identifier)
	_, err = x.Insert(&projectBeforeIdentifierExpansion{ID: 2, Title: before.Title})
	require.Error(t, err, "preserve the existing project index")

	long := strings.Repeat("X", 64)
	_, err = x.Exec("UPDATE projects SET identifier = ? WHERE id = ?", long, before.ID)
	require.NoError(t, err)
	var after projectBeforeIdentifierExpansion
	found, err = x.ID(before.ID).Get(&after)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, long, after.Identifier)
}
