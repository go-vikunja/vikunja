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

func TestUniqueTOTPUsers(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	require.NoError(t, x.DropTables("totp"))
	t.Cleanup(func() { require.NoError(t, x.DropTables("totp")) })
	_, err = x.Exec("CREATE TABLE totp (id BIGINT PRIMARY KEY, user_id BIGINT, enabled BOOLEAN)")
	require.NoError(t, err)
	_, err = x.Exec("INSERT INTO totp VALUES (1,1,false),(2,1,true),(3,1,NULL),(4,2,false)")
	require.NoError(t, err)
	require.NoError(t, uniqueTOTPUsers(x))
	var ids []int64
	require.NoError(t, x.Table("totp").Cols("id").Asc("id").Find(&ids))
	require.Equal(t, []int64{2, 4}, ids)
	_, err = x.Exec("INSERT INTO totp VALUES (5,1,false)")
	require.Error(t, err)
}
