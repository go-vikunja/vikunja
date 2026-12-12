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

type userBeforeEmployeeNumber struct {
	ID       int64  `xorm:"pk"`
	Username string `xorm:"varchar(64) not null unique"`
}

func (userBeforeEmployeeNumber) TableName() string { return "users" }

func TestAddUserEmployeeNumber(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	old := userBeforeEmployeeNumber{}
	require.NoError(t, x.DropTables(old))
	t.Cleanup(func() { require.NoError(t, x.DropTables(old)) })
	require.NoError(t, x.Sync2(old))
	_, err = x.Insert(&userBeforeEmployeeNumber{ID: 1, Username: "original"})
	require.NoError(t, err)

	require.NoError(t, addUserEmployeeNumber(x))
	require.NoError(t, addUserEmployeeNumber(x), "migration must be retryable")
	found, err := x.ID(1).Get(&old)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "original", old.Username)

	_, err = x.Insert(&userBeforeEmployeeNumber{ID: 2, Username: "original"})
	require.Error(t, err, "preserve the existing username index")
	_, err = x.Insert(&userBeforeEmployeeNumber{ID: 2, Username: "another"})
	require.NoError(t, err, "multiple accounts may be missing employee numbers")
	_, err = x.Exec("UPDATE users SET employee_number = ? WHERE id = ?", "STAFF-001", 1)
	require.NoError(t, err)
	_, err = x.Exec("UPDATE users SET employee_number = ? WHERE id = ?", "STAFF-001", 2)
	require.Error(t, err, "employee numbers must be unique")
}
