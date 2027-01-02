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
	"reflect"
	"strconv"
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

func TestBulkTask_TaskLimitTag(t *testing.T) {
	field, has := reflect.TypeOf(BulkTask{}).FieldByName("TaskIDs")
	require.True(t, has)

	maxItems, err := strconv.Atoi(field.Tag.Get("maxItems"))
	require.NoError(t, err)
	assert.Equal(t, MaxTasksPerBulkUpdate, maxItems)
}

func TestBulkTask_TaskLimit(t *testing.T) {
	u := &user.User{ID: 1}
	ids := func(n int) []int64 {
		out := make([]int64, n)
		for i := range out {
			out[i] = 1
		}
		return out
	}

	t.Run("field update at the limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bt := &BulkTask{TaskIDs: ids(MaxTasksPerBulkUpdate), Fields: []string{"title"}}
		can, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("field update over the limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bt := &BulkTask{TaskIDs: ids(MaxTasksPerBulkUpdate + 1), Fields: []string{"title"}}
		can, err := bt.CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrBulkTaskUpdateTooManyTasks(err))
		assert.False(t, can)
	})
	t.Run("label change at the limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bt := &BulkTaskUpdate{
			BulkTask:     BulkTask{TaskIDs: ids(MaxTasksPerBulkUpdate)},
			LabelChanges: &BulkTaskLabelChanges{Add: []int64{4}},
		}
		can, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("label change over the limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bt := &BulkTaskUpdate{
			BulkTask:     BulkTask{TaskIDs: ids(MaxTasksPerBulkUpdate + 1)},
			LabelChanges: &BulkTaskLabelChanges{Add: []int64{4}},
		}
		can, err := bt.CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrBulkTaskUpdateTooManyTasks(err))
		assert.False(t, can)
	})
}

func TestBulkTask_Selector(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("honours the view's own filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// The fixture filter matches every task through include-nulls; narrow it.
		_, err := s.ID(161).Cols("filter").Update(&ProjectView{Filter: &TaskCollection{Filter: "done = true"}})
		require.NoError(t, err)

		bt := &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"priority"},
				Values: &Task{Priority: 4},
			},
			Selector: &BulkTaskSelector{
				ProjectID:     1,
				ProjectViewID: 161,
			},
		}
		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, allowed)
		assert.ElementsMatch(t, []int64{2}, bt.TaskIDs)
	})
}

// A bulk selector filter the task list silently ignores (assignees/created_by with like) must be
// refused, not resolved to every task in the view. On a list the same condition just matches all.
func TestBulkTask_SelectorRejectsDroppedFilter(t *testing.T) {
	u := &user.User{ID: 1}

	selectorUpdate := func(filter string) *BulkTaskUpdate {
		return &BulkTaskUpdate{
			BulkTask: BulkTask{
				Fields: []string{"priority"},
				Values: &Task{Priority: 4},
			},
			Selector: &BulkTaskSelector{
				ProjectID:     1,
				ProjectViewID: 161,
				Filter:        filter,
			},
		}
	}

	for _, filter := range []string{
		"assignees like 'user'",
		"created_by like 'user'",
		"done = false || assignees like 'user'",
	} {
		t.Run(filter, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			bt := selectorUpdate(filter)
			allowed, err := bt.CanUpdate(s, u)

			require.Error(t, err)
			assert.False(t, allowed)
			assert.Empty(t, bt.TaskIDs, "a refused filter must not select any task")

			var dropped ErrBulkTaskSelectorDroppedFilter
			require.ErrorAs(t, err, &dropped)
			assert.Contains(t, []string{"assignees", "created_by"}, dropped.Field)
			assert.Equal(t, taskFilterComparatorLike, dropped.Comparator)
		})
	}

	t.Run("a filter without a dropped condition still selects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := selectorUpdate("done = false")
		allowed, err := bt.CanUpdate(s, u)
		require.NoError(t, err)
		assert.True(t, allowed)
	})
}

func TestBulkTask_MoveIntoBucket(t *testing.T) {
	u := &user.User{ID: 1}

	// Tasks 19 and 20 live in the writable projects 10 and 11.
	const (
		targetProject = int64(1)
		targetView    = int64(4)
		defaultBucket = int64(1)
		doneBucket    = int64(3)
		fullBucket    = int64(2)
	)

	addBucket := func(t *testing.T, s *xorm.Session, viewID, limit int64) *Bucket {
		t.Helper()
		b := &Bucket{
			Title:         "landing",
			ProjectViewID: viewID,
			Limit:         limit,
			CreatedByID:   1,
			Position:      100,
		}
		_, err := s.Insert(b)
		require.NoError(t, err)
		return b
	}
	seat := func(t *testing.T, s *xorm.Session, taskID, viewID, bucketID int64, position float64) {
		t.Helper()
		require.NoError(t, (&TaskBucket{
			TaskID:        taskID,
			ProjectViewID: viewID,
			BucketID:      bucketID,
		}).upsert(s))
		require.NoError(t, upsertTaskPosition(s, &TaskPosition{
			TaskID:        taskID,
			ProjectViewID: viewID,
			Position:      position,
		}))
	}
	move := func(s *xorm.Session, ids []int64, bucketID int64) (*BulkTaskUpdate, error) {
		bt := &BulkTaskUpdate{BulkTask: BulkTask{
			TaskIDs: ids,
			Fields:  []string{"project_id", "bucket_id"},
			Values: &Task{
				ProjectID: targetProject,
				BucketID:  bucketID,
			},
		}}
		allowed, err := bt.CanUpdate(s, u)
		if err != nil || !allowed {
			return bt, err
		}
		return bt, bt.Update(s, u)
	}
	bucketOf := func(t *testing.T, s *xorm.Session, taskID, viewID int64) int64 {
		t.Helper()
		tb := &TaskBucket{}
		has, err := s.Where("task_id = ? AND project_view_id = ?", taskID, viewID).Get(tb)
		require.NoError(t, err)
		require.True(t, has, "task %d has no bucket in view %d", taskID, viewID)
		return tb.BucketID
	}
	markTask := func(t *testing.T, s *xorm.Session, taskID int64, task *Task, cols ...string) {
		t.Helper()
		_, err := s.ID(taskID).Cols(cols...).Update(task)
		require.NoError(t, err)
	}
	// Nothing was written for a rejected request, checked before the caller rolls back.
	assertUntouched := func(t *testing.T, s *xorm.Session, taskID, projectID int64) {
		t.Helper()
		has, err := s.Where("id = ? AND project_id = ?", taskID, projectID).Exist(&Task{})
		require.NoError(t, err)
		assert.True(t, has)
		n, err := s.Where("task_id = ? AND project_view_id = ?", taskID, targetView).Count(&TaskBucket{})
		require.NoError(t, err)
		assert.Zero(t, n)
	}

	t.Run("lands in the chosen bucket on top, last moved task first", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bucket := addBucket(t, s, targetView, 0)
		seat(t, s, 27, targetView, bucket.ID, 500000)
		seat(t, s, 28, targetView, bucket.ID, 100)

		bt, err := move(s, []int64{19, 20}, bucket.ID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		for _, id := range []int64{19, 20} {
			db.AssertExists(t, "tasks", map[string]interface{}{"id": id, "project_id": targetProject}, false)
			db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": id, "project_view_id": targetView, "bucket_id": bucket.ID}, false)
		}
		for _, task := range bt.Tasks {
			assert.Equal(t, bucket.ID, task.BucketID)
		}

		s = db.NewSession()
		defer s.Close()
		positions := positionsForTasks(t, s, targetView, []int64{19, 20, 27, 28})
		// Each moved task halves the lowest position in the view.
		assert.Equal(t, map[int64]float64{
			19: 50,
			20: 25,
			27: 500000,
			28: 100,
		}, positions)
	})

	t.Run("other kanban views of the target use their default bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		second := &ProjectView{
			ProjectID:               targetProject,
			Title:                   "Second board",
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeManual,
		}
		require.NoError(t, second.Create(s, u))
		secondDefault, err := getDefaultBucketID(s, second)
		require.NoError(t, err)
		require.NotZero(t, secondDefault)
		bucket := addBucket(t, s, targetView, 0)

		_, err = move(s, []int64{19}, bucket.ID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		assert.Equal(t, bucket.ID, bucketOf(t, s, 19, targetView))
		assert.Equal(t, secondDefault, bucketOf(t, s, 19, second.ID))
	})

	t.Run("a done task goes to the done bucket despite the chosen bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		markTask(t, s, 19, &Task{Done: true}, "done")
		bucket := addBucket(t, s, targetView, 0)

		bt, err := move(s, []int64{19}, bucket.ID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": targetView, "bucket_id": doneBucket}, false)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "done": true}, false)
		assert.True(t, bt.Tasks[0].Done)
	})

	t.Run("an open task moved into the done bucket becomes done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt, err := move(s, []int64{19}, doneBucket)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": targetView, "bucket_id": doneBucket}, false)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "project_id": targetProject, "done": true}, false)
		assert.True(t, bt.Tasks[0].Done)
		assert.False(t, bt.Tasks[0].DoneAt.IsZero())

		stored := &Task{}
		_, err = s.ID(19).Get(stored)
		require.NoError(t, err)
		assert.False(t, stored.DoneAt.IsZero())
	})

	t.Run("done in the same request does not undo the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTaskUpdate{BulkTask: BulkTask{
			TaskIDs: []int64{19},
			Fields:  []string{"project_id", "bucket_id", "done"},
			Values: &Task{
				ProjectID: targetProject,
				BucketID:  doneBucket,
				Done:      false,
			},
		}}
		require.NoError(t, bt.Update(s, u))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "done": true}, false)
		assert.True(t, bt.Tasks[0].Done)
	})

	t.Run("a repeating task chosen into the done bucket returns to the default bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		markTask(t, s, 19, &Task{RepeatAfter: 3600}, "repeat_after")

		bt, err := move(s, []int64{19}, doneBucket)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": targetView, "bucket_id": defaultBucket}, false)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "done": false}, false)
		assert.False(t, bt.Tasks[0].Done)
	})

	t.Run("a repeating task chosen into the done bucket of a view without default bucket lands in the first bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		markTask(t, s, 19, &Task{RepeatAfter: 3600}, "repeat_after")
		_, err := s.ID(targetView).Cols("default_bucket_id").Update(&ProjectView{})
		require.NoError(t, err)

		_, err = move(s, []int64{19}, doneBucket)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		assert.Equal(t, int64(1), bucketOf(t, s, 19, targetView))
	})

	t.Run("limit overrun fails up front and changes nothing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bucket := addBucket(t, s, targetView, 2)
		seat(t, s, 27, targetView, bucket.ID, 1000)

		_, err := move(s, []int64{19, 20}, bucket.ID)
		require.Error(t, err)
		// Unwrapped, not ErrInvalidTaskInBulkCreation.
		require.True(t, IsErrBucketLimitExceeded(err), "got %T", err)
		assert.Equal(t, bucket.ID, err.(ErrBucketLimitExceeded).BucketID)
		assert.Equal(t, int64(20), err.(ErrBucketLimitExceeded).TaskID)

		assertUntouched(t, s, 19, 10)
		assertUntouched(t, s, 20, 11)
		n, err := s.Where("bucket_id = ?", bucket.ID).Count(&TaskBucket{})
		require.NoError(t, err)
		assert.Equal(t, int64(1), n)
	})

	t.Run("done tasks diverted to the done bucket do not count against the limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		markTask(t, s, 19, &Task{Done: true}, "done")

		_, err := move(s, []int64{19}, fullBucket)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": targetView, "bucket_id": doneBucket}, false)
	})

	t.Run("the v1 bulk model ignores bucket_id on a move", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bucket := addBucket(t, s, targetView, 0)
		bt := &BulkTask{
			TaskIDs: []int64{19},
			Fields:  []string{"project_id", "bucket_id"},
			Values: &Task{
				ProjectID: targetProject,
				BucketID:  bucket.ID,
			},
		}
		require.NoError(t, bt.Update(s, u))
		require.NoError(t, s.Commit())
		assert.Equal(t, defaultBucket, bucketOf(t, s, 19, targetView))
	})

	t.Run("without project_id in fields nothing moves and the bucket is not validated", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bt := &BulkTaskUpdate{BulkTask: BulkTask{
			TaskIDs: []int64{19},
			Fields:  []string{"title", "bucket_id"},
			Values: &Task{
				Title:     "retitled",
				ProjectID: targetProject,
				BucketID:  99999,
			},
		}}
		require.NoError(t, bt.Update(s, u))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "title": "retitled", "project_id": 10}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": 40, "bucket_id": 10}, false)
	})

	t.Run("tasks already in the target project keep their bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		bucket := addBucket(t, s, targetView, 1)

		// Task 27 is already in project 1.
		_, err := move(s, []int64{19, 27}, bucket.ID)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		assert.Equal(t, bucket.ID, bucketOf(t, s, 19, targetView))
		assert.Equal(t, defaultBucket, bucketOf(t, s, 27, targetView))
	})
}
