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
	"slices"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm/schemas"
)

func TestCreateSavedFilterUsers20261212224659(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, x.DropTables(savedFilterUsers20261212224659{}))
	})
	require.NoError(t, x.DropTables(savedFilterUsers20261212224659{}))

	idx := slices.IndexFunc(migrations, func(m *xormigrate.Migration) bool { return m.ID == "20261212224659" })
	require.NotEqual(t, -1, idx)
	require.NoError(t, migrations[idx].Migrate(x))

	_, err = x.Insert(
		&savedFilterUsers20261212224659{FilterID: 1, UserID: 2},
		&savedFilterUsers20261212224659{FilterID: 1, UserID: 3},
		&savedFilterUsers20261212224659{FilterID: 2, UserID: 2},
	)
	require.NoError(t, err)
	// A filter is shared with a user at most once.
	_, err = x.Insert(&savedFilterUsers20261212224659{FilterID: 1, UserID: 2})
	require.Error(t, err)

	tables, err := x.DBMetas()
	require.NoError(t, err)
	tableIdx := slices.IndexFunc(tables, func(table *schemas.Table) bool { return table.Name == "saved_filter_users" })
	require.NotEqual(t, -1, tableIdx)
	indexes := map[string]int{}
	for _, index := range tables[tableIdx].Indexes {
		indexes[strings.Join(index.Cols, ",")] = index.Type
	}
	assert.Equal(t, schemas.UniqueType, indexes["filter_id,user_id"], "indexes: %v", indexes)
	assert.Equal(t, schemas.IndexType, indexes["user_id"], "indexes: %v", indexes)

	require.NoError(t, migrations[idx].Rollback(x))
	exists, err := x.IsTableExist("saved_filter_users")
	require.NoError(t, err)
	assert.False(t, exists)
}
