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
	"time"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/require"
	"xorm.io/xorm/schemas"
)

type teamsBefore20261211102651 struct {
	ID          int64     `xorm:"bigint autoincr not null unique pk"`
	Name        string    `xorm:"varchar(250) not null"`
	Description string    `xorm:"longtext null"`
	CreatedByID int64     `xorm:"bigint not null INDEX"`
	ExternalID  string    `xorm:"varchar(250) null"`
	Issuer      string    `xorm:"text null"`
	Created     time.Time `xorm:"created"`
	Updated     time.Time `xorm:"updated"`
	IsPublic    bool      `xorm:"not null default false"`
}

func (teamsBefore20261211102651) TableName() string {
	return "teams"
}

func TestAddTeamsExternalIDIndex20261211102651(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)

	table := teamsBefore20261211102651{}
	t.Cleanup(func() {
		require.NoError(t, x.DropTables(table))
	})
	require.NoError(t, x.DropTables(table))
	require.NoError(t, x.Sync2(table))

	tableMeta := func() *schemas.Table {
		tables, err := x.DBMetas()
		require.NoError(t, err)
		for _, table := range tables {
			if table.Name == "teams" {
				return table
			}
		}
		t.Fatal("teams table not found")
		return nil
	}

	before := tableMeta()
	require.NotEmpty(t, before.Indexes)
	require.NoError(t, addTeamsExternalIDIndex20261211102651(x))

	after := tableMeta()
	for _, column := range before.ColumnsSeq() {
		require.NotNilf(t, after.GetColumn(column), "migration dropped column %s", column)
	}
	for name, index := range before.Indexes {
		preserved, found := after.Indexes[name]
		require.Truef(t, found, "migration dropped index %s", name)
		require.Equal(t, index.Type, preserved.Type)
		require.Equal(t, index.Cols, preserved.Cols)
	}

	indexed := false
	for _, index := range after.Indexes {
		indexed = indexed || (index.Type == schemas.IndexType && len(index.Cols) == 1 && index.Cols[0] == "external_id")
	}
	require.True(t, indexed, "external_id is not indexed")
}
