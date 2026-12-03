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
	"xorm.io/xorm"
	"xorm.io/xorm/schemas"
)

type usersBefore20261120100000 struct {
	ID       int64  `xorm:"bigint autoincr not null unique pk"`
	Username string `xorm:"varchar(250) not null unique"`
	Email    string `xorm:"varchar(250) null index"`
}

func (usersBefore20261120100000) TableName() string {
	return "users"
}

func userTable20261120100000(t *testing.T, x *xorm.Engine) *schemas.Table {
	t.Helper()
	tables, err := x.DBMetas()
	require.NoError(t, err)
	for _, table := range tables {
		if table.Name == "users" {
			return table
		}
	}
	t.Fatal("users table not found")
	return nil
}

func TestAddUserIsGuest20261120100000(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	table := usersBefore20261120100000{}
	require.NoError(t, x.DropTables(table))
	t.Cleanup(func() {
		require.NoError(t, x.DropTables(table))
	})
	require.NoError(t, x.Sync2(table))
	_, err = x.Insert(&usersBefore20261120100000{
		ID:       1,
		Username: "existing",
	})
	require.NoError(t, err)
	before := userTable20261120100000(t, x)
	require.NotEmpty(t, before.Indexes)

	for _, m := range migrations {
		if m.ID == "20261120100000" {
			require.NoError(t, m.Migrate(x))
			break
		}
	}

	after := userTable20261120100000(t, x)
	require.NotNil(t, after.GetColumn("is_guest"))
	for _, column := range before.ColumnsSeq() {
		require.NotNilf(t, after.GetColumn(column), "migration dropped column %s", column)
	}
	for name := range before.Indexes {
		require.Containsf(t, after.Indexes, name, "migration dropped index %s", name)
	}

	isGuest := false
	has, err := x.Table("users").Cols("is_guest").Where("id = ?", 1).Get(&isGuest)
	require.NoError(t, err)
	require.True(t, has)
	require.False(t, isGuest)
}
