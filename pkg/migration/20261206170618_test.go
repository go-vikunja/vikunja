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

func TestMigrationTaskReferences20261206170618(t *testing.T) {
	engine, err := db.CreateTestEngine()
	require.NoError(t, err)
	table := taskReferences20261206170618{}
	require.NoError(t, engine.DropTables(table))
	require.NoError(t, createTaskReferences20261206170618(engine))
	t.Cleanup(func() {
		require.NoError(t, engine.DropTables(table))
	})

	insert := func(taskID int64, url string) error {
		_, err := engine.Insert(&taskReferences20261206170618{
			TaskID:      taskID,
			URL:         url,
			Title:       "ref",
			CreatedByID: 1,
		})
		return err
	}

	// A max-length url must fit the composite unique index on MySQL.
	require.NoError(t, insert(1, "https://example.com/"+strings.Repeat("a", 730)))
	require.NoError(t, insert(1, "https://example.com/a"))
	require.NoError(t, insert(2, "https://example.com/a"), "the same url may be referenced from another task")
	require.NoError(t, insert(1, "https://example.com/A"), "url paths are case-sensitive")
	require.Error(t, insert(1, "https://example.com/a"), "a url must be unique per task")
}
