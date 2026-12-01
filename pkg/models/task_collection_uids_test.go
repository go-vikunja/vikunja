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

package models

import (
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskCollection_TasksByUIDs(t *testing.T) {
	u := &user.User{ID: 15}
	uids := []string{
		"uid-caldav-test",
		"uid-caldav-test-child-task-2",
		"uid-does-not-exist",
	}

	taskIDs := func(t *testing.T, projectID int64, uids []string) []int64 {
		t.Helper()
		s := db.NewSession()
		defer s.Close()

		tc := &TaskCollection{ProjectID: projectID}
		tasks, err := tc.TasksByUIDs(s, u, uids)
		require.NoError(t, err)
		ids := []int64{}
		for _, task := range tasks {
			ids = append(ids, task.ID)
		}
		return ids
	}

	savedFilter := func(t *testing.T, filter string) int64 {
		t.Helper()
		s := db.NewSession()
		defer s.Close()

		sf := &SavedFilter{
			Title:   "uid filter",
			Filters: &TaskCollection{Filter: filter},
		}
		require.NoError(t, sf.Create(s, u))
		require.NoError(t, s.Commit())
		return getProjectIDFromSavedFilterID(sf.ID)
	}

	t.Run("project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		assert.Equal(t, []int64{40}, taskIDs(t, 36, uids))
		assert.Equal(t, []int64{44}, taskIDs(t, 38, uids))
	})

	t.Run("saved filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		matching := savedFilter(t, "due_date > '2023-01-01T00:00:00+00:00'")
		matchingNothing := savedFilter(t, "done = true")

		assert.Equal(t, []int64{40, 44}, taskIDs(t, matching, uids))
		assert.Empty(t, taskIDs(t, matchingNothing, uids))
	})

	t.Run("favorites", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		assert.Empty(t, taskIDs(t, FavoritesPseudoProjectID, uids))

		s := db.NewSession()
		require.NoError(t, addToFavorites(s, 44, u, FavoriteKindTask))
		require.NoError(t, s.Commit())
		s.Close()

		assert.Equal(t, []int64{44}, taskIDs(t, FavoritesPseudoProjectID, uids))
	})

	t.Run("no uids match nothing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)

		assert.Empty(t, taskIDs(t, 36, nil))
	})

	t.Run("a saved filter of another user is forbidden", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		tc := &TaskCollection{ProjectID: getProjectIDFromSavedFilterID(1)}
		_, err := tc.TasksByUIDs(s, u, uids)
		assert.True(t, IsErrGenericForbidden(err), "got %v", err)
	})
}
