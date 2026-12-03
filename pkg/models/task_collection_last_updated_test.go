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
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskCollection_TasksLastUpdated(t *testing.T) {
	u := &user.User{ID: 15}
	fixtureUpdated := time.Date(2018, 12, 1, 1, 12, 4, 0, time.UTC)
	later := time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC)
	latest := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)

	lastUpdated := func(t *testing.T, projectID int64) time.Time {
		t.Helper()
		s := db.NewSession()
		defer s.Close()

		updated, err := (&TaskCollection{ProjectID: projectID}).TasksLastUpdated(s, u)
		require.NoError(t, err)
		return updated
	}

	setUpdated := func(t *testing.T, taskID int64, updated time.Time) {
		t.Helper()
		s := db.NewSession()
		defer s.Close()

		_, err := s.ID(taskID).Cols("updated").NoAutoTime().Update(&Task{Updated: updated})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
	}

	savedFilter := func(t *testing.T, filter string) int64 {
		t.Helper()
		s := db.NewSession()
		defer s.Close()

		sf := &SavedFilter{
			Title:   "last updated filter",
			Filters: &TaskCollection{Filter: filter},
		}
		require.NoError(t, sf.Create(s, u))
		require.NoError(t, s.Commit())
		return getProjectIDFromSavedFilterID(sf.ID)
	}

	t.Run("project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		setUpdated(t, 44, later)

		assert.Equal(t, fixtureUpdated.Unix(), lastUpdated(t, 36).Unix())
		assert.Equal(t, later.Unix(), lastUpdated(t, 38).Unix())
	})

	t.Run("a soft-deleted task does not count", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		setUpdated(t, 41, latest)
		s := db.NewSession()
		_, err := s.ID(int64(41)).Delete(&Task{})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()

		assert.Equal(t, fixtureUpdated.Unix(), lastUpdated(t, 36).Unix())
	})

	t.Run("saved filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		setUpdated(t, 44, later)
		// Task 1 is user 1's and outside every filter of user 15.
		setUpdated(t, 1, latest)

		assert.Equal(t, later.Unix(), lastUpdated(t, savedFilter(t, "due_date > '2023-01-01T00:00:00+00:00'")).Unix())
		assert.True(t, lastUpdated(t, savedFilter(t, "done = true && project_id = 38")).IsZero())
	})

	t.Run("favorites", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		setUpdated(t, 44, later)

		assert.True(t, lastUpdated(t, FavoritesPseudoProjectID).IsZero())

		s := db.NewSession()
		require.NoError(t, addToFavorites(s, 44, u, FavoriteKindTask))
		require.NoError(t, s.Commit())
		s.Close()

		assert.Equal(t, later.Unix(), lastUpdated(t, FavoritesPseudoProjectID).Unix())
	})

	t.Run("a saved filter of another user is forbidden", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := (&TaskCollection{ProjectID: getProjectIDFromSavedFilterID(1)}).TasksLastUpdated(s, u)
		assert.True(t, IsErrGenericForbidden(err), "got %v", err)
	})
}

func TestTasksLastUpdatedByProject(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	_, err := s.ID(int64(44)).Cols("updated").NoAutoTime().Update(&Task{Updated: time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC)})
	require.NoError(t, err)
	_, err = s.ID(int64(41)).Cols("updated").NoAutoTime().Update(&Task{Updated: time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)})
	require.NoError(t, err)
	_, err = s.ID(int64(41)).Delete(&Task{})
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	latest, err := TasksLastUpdatedByProject(s, []int64{36, 37, 38})
	require.NoError(t, err)

	require.Len(t, latest, 2)
	assert.Equal(t, time.Date(2018, 12, 1, 1, 12, 4, 0, time.UTC).Unix(), latest[36].Unix())
	assert.Equal(t, time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC).Unix(), latest[38].Unix())
}
