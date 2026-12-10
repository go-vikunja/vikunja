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
	"context"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
	"xorm.io/xorm"
)

func TestBulkTask_Update(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("label edits notify only changed tasks", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()
		bt := &BulkTaskUpdate{
			BulkTask:     BulkTask{TaskIDs: []int64{1, 3}},
			LabelChanges: &BulkTaskLabelChanges{Add: []int64{4}},
		}
		can, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)
		before, err := GetTaskByIDSimple(s, 1)
		require.NoError(t, err)
		require.NoError(t, bt.Update(s, u))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)
		assert.Equal(t, 1, events.CountDispatchedEvents("task.updated"))
		assert.Equal(t, before.Updated, bt.Tasks[0].Updated)
	})
	t.Run("label edits require write on every task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bt := &BulkTaskUpdate{
			BulkTask:     BulkTask{TaskIDs: []int64{1, 32}},
			LabelChanges: &BulkTaskLabelChanges{Remove: []int64{4}},
		}
		can, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.False(t, can)
	})

	t.Run("successful update across projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 6}

		bt := &BulkTask{
			TaskIDs: []int64{15, 16},
			Fields:  []string{"title"},
			Values:  &Task{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{"id": 15, "title": "bulkupdated", "done": false}, false)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 16, "title": "bulkupdated", "done": false}, false)
	})

	t.Run("unauthorized task prevents update", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{10, 14},
			Fields:  []string{"title"},
			Values:  &Task{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		assert.False(t, allowed)
	})

	t.Run("task moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{1, 3},
			Fields:  []string{"title"},
			Values:  &Task{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Task{ProjectID: 2, Index: 9999})
		require.NoError(t, err)

		err = bt.Update(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "title": "task #1", "project_id": 2}, false)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 3, "title": "task #3 high prio", "project_id": 1}, false)
	})

	t.Run("duplicate ids update the task once", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		bt := &BulkTask{
			TaskIDs: []int64{1, 1, 1},
			Fields:  []string{"title"},
			Values:  &Task{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		require.Len(t, bt.Tasks, 1)
		assert.Equal(t, 1, events.CountDispatchedEvents("task.updated"))
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "title": "bulkupdated"}, false)
	})

	t.Run("invalid field", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{10},
			Fields:  []string{"invalid"},
			Values:  &Task{Title: "bulkupdated"},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.Error(t, err)
		var expectedErr ErrInvalidTaskColumn
		assert.ErrorAs(t, err, &expectedErr)
	})

	t.Run("update done_at when bulk marking tasks done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{1, 3},
			Fields:  []string{"done"},
			Values:  &Task{Done: true},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "tasks", map[string]interface{}{"id": 1, "done": false, "done_at": nil})
		db.AssertMissing(t, "tasks", map[string]interface{}{"id": 3, "done": false, "done_at": nil})

		require.Len(t, bt.Tasks, 2)
		assert.NotZero(t, bt.Tasks[0].DoneAt)
		assert.NotZero(t, bt.Tasks[1].DoneAt)
	})

	t.Run("bulk update without assignees field keeps assignees", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Task 30 has users 1 and 2 assigned in the fixtures. A bulk update
		// that only names "priority" in fields must not touch them (#4109).
		bt := &BulkTask{
			TaskIDs: []int64{30},
			Fields:  []string{"priority"},
			Values:  &Task{Priority: 3},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{"id": 30, "priority": 3}, false)
		db.AssertExists(t, "task_assignees", map[string]interface{}{"task_id": 30, "user_id": 1}, false)
		db.AssertExists(t, "task_assignees", map[string]interface{}{"task_id": 30, "user_id": 2}, false)
	})

	t.Run("bulk update with assignees field replaces assignees", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{30},
			Fields:  []string{"assignees"},
			Values:  &Task{Assignees: []*user.User{{ID: 1}}},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_assignees", map[string]interface{}{"task_id": 30, "user_id": 1}, false)
		db.AssertMissing(t, "task_assignees", map[string]interface{}{"task_id": 30, "user_id": 2})
	})

	t.Run("bulk update without reminders field keeps reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{27},
			Fields:  []string{"priority"},
			Values:  &Task{Priority: 3},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_reminders", builder.Eq{"task_id": 27}, 2)
		db.AssertExists(t, "task_reminders", map[string]interface{}{"task_id": 27, "relative_to": "start_date", "relative_period": -3600}, false)
	})

	t.Run("bulk update with reminders field replaces reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		reminder := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
		bt := &BulkTask{
			TaskIDs: []int64{27},
			Fields:  []string{"reminders"},
			Values:  &Task{Reminders: []*TaskReminder{{Reminder: reminder}}},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_reminders", builder.Eq{"task_id": 27}, 1)
		db.AssertMissing(t, "task_reminders", map[string]interface{}{"task_id": 27, "relative_to": "start_date"})
	})

	t.Run("bulk update without is_favorite field keeps favorites", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{1, 2},
			Fields:  []string{"priority"},
			Values:  &Task{Priority: 3, IsFavorite: true},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "favorites", map[string]interface{}{"entity_id": 1, "user_id": 1, "kind": FavoriteKindTask}, false)
		db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 2, "user_id": 1, "kind": FavoriteKindTask})
	})

	t.Run("bulk update with is_favorite field sets favorites", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTask{
			TaskIDs: []int64{1, 2},
			Fields:  []string{"is_favorite"},
			Values:  &Task{IsFavorite: false},
		}

		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)

		err = bt.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 1, "user_id": 1, "kind": FavoriteKindTask})
		db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 2, "user_id": 1, "kind": FavoriteKindTask})
	})

	t.Run("empty fields is rejected", func(t *testing.T) {
		for name, fields := range map[string][]string{"nil": nil, "empty": {}} {
			t.Run(name, func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()

				bt := &BulkTask{
					TaskIDs: []int64{1},
					Fields:  fields,
					Values:  &Task{Title: "bulkupdated"},
				}

				_, err := bt.CanUpdate(s, u)
				require.Error(t, err)
				assert.ErrorAs(t, err, &ErrBulkTaskFieldsRequired{})
			})
		}
	})

	t.Run("don't update done_at when bulk marking tasks done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		userProvidedTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
		bt := &BulkTask{
			TaskIDs: []int64{1, 3},
			Fields:  []string{"done", "done_at"},
			Values:  &Task{Done: true, DoneAt: userProvidedTime},
		}

		err := bt.Update(s, u)
		require.Error(t, err)
		var expectedErr ErrInvalidTaskColumn
		assert.ErrorAs(t, err, &expectedErr)
	})
}

func TestBulkTask_Selector(t *testing.T) {
	u := &user.User{ID: 1}

	listIDs := func(t *testing.T, s *xorm.Session, tc *TaskCollection, search string) []int64 {
		t.Helper()
		tc.SetForceFlatTasks()
		result, _, _, err := tc.ReadAll(s, u, search, 0, -1)
		require.NoError(t, err)
		ids := []int64{}
		for _, task := range result.([]*Task) {
			ids = append(ids, task.ID)
		}
		return ids
	}

	t.Run("resolves what the list returns for the same filter and search", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		want := listIDs(t, s, &TaskCollection{ProjectID: 1, ProjectViewID: 1, Filter: "done = false"}, "task")
		require.Greater(t, len(want), 1)

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"title"},
				Values: &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1, Filter: "done = false", Search: "task"},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)
		assert.ElementsMatch(t, want, bt.TaskIDs)

		require.NoError(t, bt.Update(s, u))
		require.NoError(t, s.Commit())
		for _, id := range want {
			db.AssertExists(t, "tasks", map[string]interface{}{"id": id, "title": "bulkupdated"}, false)
		}
		db.AssertMissing(t, "tasks", map[string]interface{}{"id": 2, "title": "bulkupdated"})
	})

	t.Run("selector narrows to fewer tasks than the whole view", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		all := listIDs(t, s, &TaskCollection{ProjectID: 1, ProjectViewID: 1}, "")
		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"priority"},
				Values: &Task{Priority: 4},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1, Filter: "done = true"},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)
		assert.NotEmpty(t, bt.TaskIDs)
		assert.Less(t, len(bt.TaskIDs), len(all))
	})

	t.Run("honours the view's own filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// The fixture filter matches every task through include-nulls; narrow it.
		_, err := s.ID(161).Cols("filter").Update(&ProjectView{Filter: &TaskCollection{Filter: "done = true"}})
		require.NoError(t, err)

		all := listIDs(t, s, &TaskCollection{ProjectID: 1, ProjectViewID: 1}, "")
		want := listIDs(t, s, &TaskCollection{ProjectID: 1, ProjectViewID: 161}, "")
		require.NotEmpty(t, want)
		require.Less(t, len(want), len(all))

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"priority"},
				Values: &Task{Priority: 4},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 161},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)
		assert.ElementsMatch(t, want, bt.TaskIDs)
	})

	t.Run("task ids together with a selector conflict", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				TaskIDs: []int64{1},
				Fields:  []string{"title"},
				Values:  &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.ErrorIs(t, err, ErrBulkTaskSelectionConflict{})
		assert.False(t, allowed)

		err = bt.Update(s, u)
		require.ErrorIs(t, err, ErrBulkTaskSelectionConflict{})
		db.AssertMissing(t, "tasks", map[string]interface{}{"title": "bulkupdated"})
	})

	t.Run("update resolves a selector on its own", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"title"},
				Values: &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1, Filter: "id = 1"},
		}
		require.NoError(t, bt.Update(s, u))
		require.NoError(t, s.Commit())
		require.Len(t, bt.Tasks, 1)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "title": "bulkupdated"}, false)
	})

	t.Run("selector matching nothing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"title"},
				Values: &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1, Filter: "id = 99999"},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.ErrorIs(t, err, ErrBulkTasksNeedAtLeastOne{})
		assert.False(t, allowed)
	})

	t.Run("project and view are required", func(t *testing.T) {
		for name, sel := range map[string]*BulkTaskSelector{
			"no project": {ProjectViewID: 1},
			"no view":    {ProjectID: 1},
			"neither":    {},
		} {
			t.Run(name, func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()

				bt := &BulkTaskUpdate{BulkTask: BulkTask{Fields: []string{"title"}, Values: &Task{Title: "bulkupdated"}}, Selector: sel}
				allowed, err := bt.CanUpdate(s, u)
				require.Error(t, err)
				assert.True(t, IsErrInvalidData(err), "got %v", err)
				assert.False(t, allowed)
				db.AssertMissing(t, "tasks", map[string]interface{}{"title": "bulkupdated"})
			})
		}
	})

	t.Run("saved filter project is rejected", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"title"},
				Values: &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: -2, ProjectViewID: 1},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrInvalidData(err), "got %v", err)
		assert.False(t, allowed)
	})

	t.Run("no read access on the selector's project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 2 is not shared with user 1.
		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"title"},
				Values: &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: 2, ProjectViewID: 5},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrUserDoesNotHaveAccessToProject(err), "got %v", err)
		assert.False(t, allowed)
		db.AssertMissing(t, "tasks", map[string]interface{}{"title": "bulkupdated"})
	})

	t.Run("read-only selector project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// User 1 can read project 3 but not write it.
		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"title"},
				Values: &Task{Title: "bulkupdated"},
			},
			Selector: &BulkTaskSelector{ProjectID: 3, ProjectViewID: 9},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		assert.False(t, allowed)
		assert.Contains(t, bt.TaskIDs, int64(32))
		db.AssertMissing(t, "tasks", map[string]interface{}{"title": "bulkupdated"})
	})

	t.Run("move needs write on the target project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 3 is read-only for user 1, project 10 is writable.
		denied := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"project_id"},
				Values: &Task{ProjectID: 3},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1, Filter: "id = 1"},
		}
		allowed, err := denied.CanUpdate(s, u)
		require.NoError(t, err)
		assert.False(t, allowed)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "project_id": 1}, false)

		granted := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"project_id"},
				Values: &Task{ProjectID: 10},
			},
			Selector: &BulkTaskSelector{ProjectID: 1, ProjectViewID: 1, Filter: "id = 1"},
		}
		allowed, err = granted.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)
		require.NoError(t, granted.Update(s, u))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "project_id": 10}, false)
	})
}
