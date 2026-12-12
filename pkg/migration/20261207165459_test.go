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
	"code.vikunja.io/api/pkg/models"
	"github.com/stretchr/testify/require"
)

func TestWorklogRevisionMigration(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	require.NoError(t, x.DropTables(&models.Worklog{}, &models.WorklogRevision{}))
	t.Cleanup(func() {
		require.NoError(t, x.DropTables(&models.Worklog{}, &models.WorklogRevision{}))
	})
	require.NoError(t, x.Sync(&models.Worklog{}))
	day := time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	entry := &models.Worklog{UserID: 1, ProjectID: 2, TaskID: 3, WorkDate: day, Minutes: 30}
	_, err = x.Insert(entry)
	require.NoError(t, err)

	require.NoError(t, migrateWorklogRevisions(x))
	var unchanged models.Worklog
	found, err := x.ID(entry.ID).Get(&unchanged)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, 30, unchanged.Minutes)

	rev := &models.WorklogRevision{
		WorklogID: entry.ID, EditorID: 4,
		PreviousWorkDate: day, WorkDate: day.AddDate(0, 0, 1),
		PreviousMinutes: 30, Minutes: 60,
		PreviousComment: "old note", Comment: "new note",
	}
	_, err = x.Insert(rev)
	require.NoError(t, err)
	var stored models.WorklogRevision
	found, err = x.Where("worklog_id = ?", entry.ID).Get(&stored)
	require.NoError(t, err)
	require.True(t, found)
	require.True(t, day.Equal(stored.PreviousWorkDate))
	require.Equal(t, "old note", stored.PreviousComment)
	require.Equal(t, "new note", stored.Comment)
	require.EqualValues(t, 4, stored.EditorID)
	require.False(t, stored.Created.IsZero())
}
