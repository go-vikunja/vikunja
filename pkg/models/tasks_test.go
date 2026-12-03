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
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestTask_Create(t *testing.T) {
	usr := &user.User{
		ID:       1,
		Username: "user1",
		Email:    "user1@example.com",
	}

	// We only test creating a task here, the permissions are all well tested in the web tests.

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			Title:       "Lorem",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := task.Create(s, usr)
		require.NoError(t, err)
		// Assert getting a uid
		assert.NotEmpty(t, task.UID)
		// The soft-deleted task 51 holds index 34, which must not be reused
		assert.NotEmpty(t, task.Index)
		assert.Equal(t, int64(35), task.Index)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":            task.ID,
			"title":         "Lorem",
			"description":   "Lorem Ipsum Dolor",
			"project_id":    1,
			"created_by_id": 1,
		}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":   task.ID,
			"bucket_id": 1,
		}, false)
		db.AssertExists(t, "subscriptions", map[string]interface{}{
			"entity_type": SubscriptionEntityTask,
			"entity_id":   task.ID,
			"user_id":     usr.ID,
		}, false)

		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &TaskCreatedEvent{})
	})
	t.Run("already subscribed to the project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user6 is subscribed to project 12 (fixture)
		usr6 := &user.User{ID: 6, Username: "user6"}
		task := &Task{
			Title:     "Lorem",
			ProjectID: 12,
		}
		err := task.Create(s, usr6)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "subscriptions", map[string]interface{}{
			"entity_type": SubscriptionEntityTask,
			"entity_id":   task.ID,
			"user_id":     usr6.ID,
			"muted":       false,
		}, false)
		db.AssertCount(t, "subscriptions", builder.Eq{
			"entity_type": SubscriptionEntityTask,
			"entity_id":   task.ID,
		}, 1)
	})
	t.Run("created by link share is not subscribed", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		linkShare := &LinkSharing{ID: 2, ProjectID: 2, Permission: PermissionWrite}
		task := &Task{
			Title:     "Lorem",
			ProjectID: 2,
		}
		err := task.Create(s, linkShare)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "subscriptions", map[string]interface{}{
			"entity_type": SubscriptionEntityTask,
			"entity_id":   task.ID,
		})
	})
	t.Run("with reminders", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			Title:       "Lorem",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
			DueDate:     time.Date(2023, time.March, 7, 22, 5, 0, 0, time.UTC),
			StartDate:   time.Date(2023, time.March, 7, 22, 5, 10, 0, time.UTC),
			EndDate:     time.Date(2023, time.March, 7, 22, 5, 20, 0, time.UTC),
			Reminders: []*TaskReminder{
				{
					RelativeTo:     "due_date",
					RelativePeriod: 1,
				},
				{
					RelativeTo:     "start_date",
					RelativePeriod: -2,
				},
				{
					RelativeTo:     "end_date",
					RelativePeriod: -1,
				},
				{
					Reminder: time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC),
				},
			}}
		err := task.Create(s, usr)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 1, 0, time.UTC), task.Reminders[0].Reminder)
		assert.Equal(t, int64(1), task.Reminders[0].RelativePeriod)
		assert.Equal(t, ReminderRelationDueDate, task.Reminders[0].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 8, 0, time.UTC), task.Reminders[1].Reminder)
		assert.Equal(t, ReminderRelationStartDate, task.Reminders[1].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 19, 0, time.UTC), task.Reminders[2].Reminder)
		assert.Equal(t, ReminderRelationEndDate, task.Reminders[2].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC), task.Reminders[3].Reminder)
		err = s.Commit()
		require.NoError(t, err)
	})
	t.Run("empty title", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			Title:       "",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := task.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrTaskCannotBeEmpty(err))
	})
	t.Run("nonexistant project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			Title:       "Test",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   9999999,
		}
		err := task.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrProjectDoesNotExist(err))
	})
	t.Run("nonexistant user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		nUser := &user.User{ID: 99999999}
		task := &Task{
			Title:       "Test",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := task.Create(s, nUser)
		require.Error(t, err)
		assert.True(t, user.IsErrUserDoesNotExist(err))
	})
	t.Run("default bucket different", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			Title:       "Lorem",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   6,
		}
		err := task.Create(s, usr)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":   task.ID,
			"bucket_id": 22, // default bucket of project 6 but with a position of 2
		}, false)
	})
}

func TestTask_Update(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:          1,
			Title:       "test10000",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":          1,
			"title":       "test10000",
			"description": "Lorem Ipsum Dolor",
			"project_id":  1,
		}, false)
	})
	t.Run("task moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 1, Title: "test10000"}
		can, err := task.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Task{ProjectID: 2, Index: 9999})
		require.NoError(t, err)

		err = task.Update(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":         1,
			"title":      "task #1",
			"project_id": 2,
		}, false)
	})
	t.Run("task moved to a writable project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 1, Title: "test10000"}
		can, err := task.CanUpdate(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// User 1 has write access to project 10 through a share.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Task{ProjectID: 10, Index: 9999})
		require.NoError(t, err)

		err = task.Update(s, u)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":         1,
			"title":      "test10000",
			"project_id": 10,
		}, false)
	})
	t.Run("hex color with leading #", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:        1,
			Title:     "test",
			ProjectID: 1,
			HexColor:  "#f0f0f0",
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		assert.Equal(t, "f0f0f0", task.HexColor)
		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":        1,
			"hex_color": "f0f0f0",
		}, false)
	})
	t.Run("nonexistant task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:          9999999,
			Title:       "test10000",
			Description: "Lorem Ipsum Dolor",
			ProjectID:   1,
		}
		err := task.Update(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})
	t.Run("default bucket when moving a task between projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:        1,
			ProjectID: 2,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id": task.ID,
			// bucket 40 is the default bucket on project 2
			"bucket_id": 40,
		}, false)
	})
	t.Run("marking a task as done should move it to the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:   1,
			Done: true,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.True(t, task.Done)

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":   1,
			"done": true,
		}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":   1,
			"bucket_id": 3,
		}, false)
	})
	t.Run("marking a task as done should fire exactly ONE task.updated event", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Clear any events from previous operations
		events.ClearDispatchedEvents()

		task := &Task{
			ID:   1,
			Done: true,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		events.DispatchPending(context.Background(), s)
		// Verify exactly ONE task.updated event was dispatched
		count := events.CountDispatchedEvents("task.updated")
		assert.Equal(t, 1, count, "Expected exactly 1 task.updated event, got %d", count)
	})
	t.Run("move task to another project should use the default bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:        1,
			ProjectID: 2,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":         1,
			"project_id": 2,
		}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":   1,
			"bucket_id": 40,
		}, false)
	})
	t.Run("move done task to another project with a done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:        2,
			Done:      true,
			ProjectID: 2,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":         task.ID,
			"project_id": 2,
			"done":       true,
		}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":   task.ID,
			"bucket_id": 4, // 4 is the done bucket
		}, false)
	})
	t.Run("repeating tasks should not be moved to the done bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.False(t, task.Done)

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":   28,
			"done": false,
		}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":   28,
			"bucket_id": 1,
		}, false)
	})
	t.Run("repeating tasks should set done_at when marked done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Get the task before updating to check done_at was empty
		taskBefore := &Task{ID: 28}
		err := taskBefore.ReadOne(s, u)
		require.NoError(t, err)
		assert.True(t, taskBefore.DoneAt.IsZero())
		assert.False(t, taskBefore.Done)

		// Mark the repeating task as done
		task := &Task{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err = task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// Task should be reset to not done (because it repeats) but done_at should be set
		assert.False(t, task.Done)
		assert.False(t, task.DoneAt.IsZero(), "done_at should be set for repeating tasks when marked as done")

		// Verify in database
		updatedTask := &Task{ID: 28}
		err = updatedTask.ReadOne(s, u)
		require.NoError(t, err)
		assert.False(t, updatedTask.Done)
		assert.False(t, updatedTask.DoneAt.IsZero(), "done_at should be persisted in database for repeating tasks")
	})
	t.Run("repeating tasks marked done from a non-default bucket are moved to the default bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Pre-position task 28 in bucket 2 (non-default, non-done) via a
		// raw update to bypass the bucket-limit check.
		_, err := s.Where("task_id = ? AND project_view_id = ?", 28, 4).
			Cols("bucket_id").
			Update(&TaskBucket{BucketID: 2})
		require.NoError(t, err)

		// Mark the repeating task as done via Task.Update (same code path
		// the frontend hits when the user clicks "Done" in the task
		// detail pane).
		task := &Task{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err = task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// updateDone should have re-opened the task for the next iteration.
		assert.False(t, task.Done)

		// And the task should now be sitting in the default bucket (1),
		// not left in bucket 2 or moved to the done bucket (3).
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":         28,
			"project_view_id": 4,
			"bucket_id":       1,
		}, false)
		db.AssertMissing(t, "task_buckets", map[string]interface{}{
			"task_id":         28,
			"project_view_id": 4,
			"bucket_id":       2,
		})
		db.AssertMissing(t, "task_buckets", map[string]interface{}{
			"task_id":         28,
			"project_view_id": 4,
			"bucket_id":       3,
		})
	})
	t.Run("repeating tasks marked done when no default bucket is configured stay in their bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// View 4 has default_bucket_id: 1. Remove it to hit the
		// no-default branch of moveTaskToDefaultBuckets.
		_, err := s.ID(4).Cols("default_bucket_id").Update(&ProjectView{DefaultBucketID: 0})
		require.NoError(t, err)

		// Pre-position task 28 in bucket 2 (non-default, non-done) via a
		// raw update to bypass the bucket-limit check.
		_, err = s.Where("task_id = ? AND project_view_id = ?", 28, 4).
			Cols("bucket_id").
			Update(&TaskBucket{BucketID: 2})
		require.NoError(t, err)

		task := &Task{
			ID:          28,
			Done:        true,
			RepeatAfter: 3600,
		}
		err = task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// updateDone should have re-opened the task for the next iteration.
		assert.False(t, task.Done)

		// The task stays in bucket 2 — not moved to the first bucket (1)
		// and not into the done bucket (3).
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":         28,
			"project_view_id": 4,
			"bucket_id":       2,
		}, false)
		db.AssertMissing(t, "task_buckets", map[string]interface{}{
			"task_id":         28,
			"project_view_id": 4,
			"bucket_id":       1,
		})
		db.AssertMissing(t, "task_buckets", map[string]interface{}{
			"task_id":         28,
			"project_view_id": 4,
			"bucket_id":       3,
		})
	})
	t.Run("moving a task between projects should give it a correct index", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:        12,
			ProjectID: 2, // From project 1
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.Equal(t, int64(3), task.Index)
	})

	t.Run("reminders will be updated", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:        1,
			ProjectID: 1,
			Title:     "test",
			DueDate:   time.Date(2023, time.March, 7, 22, 5, 0, 0, time.UTC),
			StartDate: time.Date(2023, time.March, 7, 22, 5, 10, 0, time.UTC),
			EndDate:   time.Date(2023, time.March, 7, 22, 5, 20, 0, time.UTC),
			Reminders: []*TaskReminder{
				{
					RelativeTo:     "due_date",
					RelativePeriod: 1,
				},
				{
					RelativeTo:     "start_date",
					RelativePeriod: -2,
				},
				{
					RelativeTo:     "end_date",
					RelativePeriod: -1,
				},
				{
					Reminder: time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC),
				},
			}}
		err := task.Update(s, u)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 1, 0, time.UTC), task.Reminders[0].Reminder)
		assert.Equal(t, int64(1), task.Reminders[0].RelativePeriod)
		assert.Equal(t, ReminderRelationDueDate, task.Reminders[0].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 8, 0, time.UTC), task.Reminders[1].Reminder)
		assert.Equal(t, ReminderRelationStartDate, task.Reminders[1].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 22, 5, 19, 0, time.UTC), task.Reminders[2].Reminder)
		assert.Equal(t, ReminderRelationEndDate, task.Reminders[2].RelativeTo)
		assert.Equal(t, time.Date(2023, time.March, 7, 23, 0, 0, 0, time.UTC), task.Reminders[3].Reminder)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertCount(t, "task_reminders", builder.Eq{"task_id": 1}, 4)
	})
	t.Run("the same reminder multiple times should be saved once", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:    1,
			Title: "test",
			Reminders: []*TaskReminder{
				{
					Reminder: time.Unix(1674745156, 0),
				},
				{
					Reminder: time.Unix(1674745156, 223),
				},
			},
			ProjectID: 1,
		}
		err := task.Update(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		db.AssertCount(t, "task_reminders", builder.Eq{"task_id": 1}, 1)
	})
	t.Run("update relative reminder when start_date changes", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// given task with start_date and relative reminder for start_date
		taskBefore := &Task{
			Title:     "test",
			ProjectID: 1,
			StartDate: time.Date(2022, time.March, 8, 8, 5, 20, 0, time.UTC),
			Reminders: []*TaskReminder{
				{
					RelativeTo:     "start_date",
					RelativePeriod: -60,
				},
			}}
		err := taskBefore.Create(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)
		assert.Equal(t, time.Date(2022, time.March, 8, 8, 4, 20, 0, time.UTC), taskBefore.Reminders[0].Reminder)

		// when start_date is modified
		task := taskBefore
		task.StartDate = time.Date(2023, time.March, 8, 8, 5, 0, 0, time.UTC)
		err = task.Update(s, u)
		require.NoError(t, err)

		// then reminder time is updated
		assert.Equal(t, time.Date(2023, time.March, 8, 8, 4, 0, 0, time.UTC), task.Reminders[0].Reminder)
		err = s.Commit()
		require.NoError(t, err)
	})
	t.Run("don't allow done_at change when passing fields", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:     1,
			DoneAt: time.Now(),
		}

		err := task.updateSingleTask(s, u, []string{"done_at"})

		require.Error(t, err)
		assert.Contains(t, err.Error(), `Task column done_at is invalid`)
		require.NoError(t, s.Commit())
	})
	t.Run("ignore done_at when updating unrelated values", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID:     1,
			Title:  "updated",
			DoneAt: time.Now(),
		}

		err := task.Update(s, u)

		require.NoError(t, err)
		require.NoError(t, s.Commit())

		updatedTask := &Task{ID: 1}
		err = updatedTask.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "updated", updatedTask.Title)
		assert.True(t, updatedTask.DoneAt.IsZero())
	})
	t.Run("passing fields restricts the write to the given columns", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Priority stays zero to simulate a caller not parsing that column (fixture has 100).
		task := &Task{
			ID:       3,
			Title:    "updated with a field list",
			Priority: 0,
		}

		err := task.updateSingleTask(s, u, []string{"title"})

		require.NoError(t, err)
		require.NoError(t, s.Commit())

		updatedTask := &Task{ID: 3}
		err = updatedTask.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "updated with a field list", updatedTask.Title)
		assert.Equal(t, int64(100), updatedTask.Priority, "priority must survive since it wasn't in the fields list")
	})
}

func TestTask_Delete(t *testing.T) {
	t.Run("task moved to a forbidden project after the permission check", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 1}
		task := &Task{ID: 1}
		can, err := task.CanDelete(s, u)
		require.NoError(t, err)
		require.True(t, can)

		// Project 2 belongs to user 3 and is not shared with user 1.
		_, err = s.ID(1).Cols("project_id", "index").Update(&Task{
			ProjectID: 2,
			Index:     9999,
		})
		require.NoError(t, err)

		err = task.Delete(s, u)
		require.ErrorIs(t, err, ErrGenericForbidden{})
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		stillThere, err := s2.Where("id = ? AND project_id = ?", 1, 2).Exist(&Task{})
		require.NoError(t, err)
		assert.True(t, stillThere)
	})
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{
			ID: 1,
		}
		err := task.Delete(s, &user.User{ID: 1})
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &TaskDeletedEvent{})

		s2 := db.NewSession()
		defer s2.Close()

		// The row is still there, only marked as deleted
		deletedTask := &Task{}
		has, err := s2.Unscoped().Where("id = ?", 1).Get(deletedTask)
		require.NoError(t, err)
		require.True(t, has)
		assert.False(t, deletedTask.DeletedAt.IsZero())

		readTask := &Task{ID: 1}
		err = readTask.ReadOne(s2, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))

		// Position and bucket rows are removed right away because bucket counts
		// don't join the tasks table
		db.AssertMissing(t, "task_positions", map[string]interface{}{"task_id": 1})
		db.AssertMissing(t, "task_buckets", map[string]interface{}{"task_id": 1})

		// Everything else is kept for a possible restore
		db.AssertExists(t, "task_comments", map[string]interface{}{"task_id": 1}, false)
		db.AssertExists(t, "task_attachments", map[string]interface{}{"task_id": 1}, false)
		db.AssertExists(t, "label_tasks", map[string]interface{}{"task_id": 1}, false)
		db.AssertExists(t, "task_relations", map[string]interface{}{"task_id": 1}, false)
		db.AssertExists(t, "favorites", map[string]interface{}{"entity_id": 1, "kind": FavoriteKindTask}, false)
		db.AssertExists(t, "reactions", map[string]interface{}{"entity_id": 1, "entity_kind": ReactionKindTask}, false)

		// The project's updated timestamp is bumped — regression for the delete
		// receiver only carrying the task id, not the project id
		project := &Project{}
		has, err = s2.Where("id = ?", 1).Get(project)
		require.NoError(t, err)
		require.True(t, has)
		assert.True(t, project.Updated.After(deletedTask.Created))
		assert.Equal(t, int64(1), deletedTask.DeletedByID)
	})
	t.Run("link share is recorded as deleter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&Task{ID: 13}).Delete(s, &LinkSharing{
			ID:         2,
			ProjectID:  2,
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":            13,
			"deleted_by_id": -2,
		}, false)
	})
	t.Run("stops running timers on the task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&Task{ID: 1}).Delete(s, &user.User{ID: 1})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		// Fixture 4 is user 1's running timer on task 1
		s2 := db.NewSession()
		defer s2.Close()
		entry := &TimeEntry{}
		has, err := s2.Where("id = ?", 4).Get(entry)
		require.NoError(t, err)
		require.True(t, has)
		assert.NotNil(t, entry.EndTime)
	})
	t.Run("event payload carries no doer-scoped data", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		events.ClearDispatchedEvents()

		doer := &user.User{ID: 1}
		_, err := s.Insert(&Subscription{EntityType: SubscriptionEntityTask, EntityID: 1, UserID: doer.ID})
		require.NoError(t, err)

		before := &Task{ID: 1}
		require.NoError(t, before.ReadOne(s, doer))
		require.NotEmpty(t, before.RelatedTasks)
		require.True(t, before.IsFavorite)
		require.NotNil(t, before.Subscription)

		require.NoError(t, (&Task{ID: 1}).Delete(s, doer))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		dispatched := events.GetDispatchedEvents((&TaskDeletedEvent{}).Name())
		require.Len(t, dispatched, 1)
		deleted := dispatched[0].(*TaskDeletedEvent).Task
		assert.Equal(t, int64(1), deleted.ID)
		assert.Empty(t, deleted.RelatedTasks)
		assert.False(t, deleted.IsFavorite)
		assert.Nil(t, deleted.Subscription)
	})
}

func TestHardDeleteTask(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	files.InitTestFileFixtures(t)
	s := db.NewSession()
	defer s.Close()

	unique := &TaskAttachment{TaskID: 1}
	require.NoError(t, unique.NewAttachment(s, strings.NewReader("unique"), "unique.txt", 6, &user.User{ID: 1}))

	// Add the child rows task 1 doesn't have in the fixtures so the sweep covers
	// every related table
	_, err := s.Insert(&TaskAssginee{TaskID: 1, UserID: 2})
	require.NoError(t, err)
	_, err = s.Insert(&TaskReminder{TaskID: 1, Reminder: time.Now()})
	require.NoError(t, err)
	_, err = s.Insert(&TaskUnreadStatus{TaskID: 1, UserID: 2})
	require.NoError(t, err)
	_, err = s.Insert(
		&TaskIndexAlias{ProjectID: 2, Index: 99, TaskID: 1},
		&TaskIndexAlias{ProjectID: 3, Index: 99, TaskID: 1},
	)
	require.NoError(t, err)
	_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTask, EntityID: 1, UserID: 2})
	require.NoError(t, err)
	// Comment 1 belongs to task 1
	_, err = s.Insert(&Reaction{EntityID: 1, EntityKind: ReactionKindComment, UserID: 1, Value: "👍"})
	require.NoError(t, err)

	err = hardDeleteTask(s, &Task{
		ID:        1,
		ProjectID: 1,
	})
	require.NoError(t, err)
	_, err = files.FileStat(unique.File)
	require.NoError(t, err, "blob must survive until commit")
	require.NoError(t, s.Commit())
	events.DispatchPending(t.Context(), s)
	_, err = files.FileStat(&files.File{ID: 1})
	require.NoError(t, err, "task 34 still uses this file")
	_, err = files.FileStat(unique.File)
	require.Error(t, err)

	db.AssertMissing(t, "tasks", map[string]interface{}{"id": 1})
	for _, table := range []string{
		"task_assignees",
		"task_comments",
		"task_attachments",
		"label_tasks",
		"task_relations",
		"task_reminders",
		"task_positions",
		"task_buckets",
		"task_unread_statuses",
	} {
		db.AssertMissing(t, table, map[string]interface{}{"task_id": 1})
	}
	db.AssertMissing(t, "task_relations", map[string]interface{}{"other_task_id": 1})
	db.AssertMissing(t, "favorites", map[string]interface{}{"entity_id": 1, "kind": FavoriteKindTask})
	db.AssertMissing(t, "subscriptions", map[string]interface{}{"entity_id": 1, "entity_type": SubscriptionEntityTask})
	db.AssertMissing(t, "task_index_aliases", map[string]interface{}{"task_id": 1})
	db.AssertMissing(t, "reactions", map[string]interface{}{"entity_id": 1, "entity_kind": ReactionKindTask})
	db.AssertMissing(t, "reactions", map[string]interface{}{"entity_id": 1, "entity_kind": ReactionKindComment})
	db.AssertMissing(t, "files", map[string]interface{}{"id": unique.FileID})
	db.AssertExists(t, "files", map[string]interface{}{"id": 1}, false)
	db.AssertMissing(t, "time_entries", map[string]interface{}{"task_id": 1})
	db.AssertExists(t, "time_entries", map[string]interface{}{
		"id":         1,
		"task_id":    0,
		"project_id": 1,
	}, false)
	db.AssertExists(t, "time_entries", map[string]interface{}{
		"id":         4,
		"task_id":    0,
		"project_id": 1,
	}, false)
}

func TestHardDeleteTask_RollbackKeepsAttachmentBlobs(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	files.InitTestFileFixtures(t)
	s := db.NewSession()
	defer s.Close()

	_, err := s.Where("task_id = ?", 34).Delete(&TaskAttachment{})
	require.NoError(t, err)
	require.NoError(t, hardDeleteTask(s, &Task{
		ID:        1,
		ProjectID: 1,
	}))
	require.NoError(t, s.Rollback())
	events.CleanupPending(s)

	db.AssertExists(t, "files", map[string]interface{}{"id": 1}, false)
	_, err = files.FileStat(&files.File{ID: 1})
	require.NoError(t, err)
}

func TestUpdateTasksHelper(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	u := &user.User{ID: 1}
	updates := &Task{Title: "helper"}
	updated, err := updateTasks(s, u, updates, []int64{10}, []string{"title"}, nil, false)
	require.NoError(t, err)
	require.Len(t, updated, 1)
	assert.Equal(t, "helper", updated[0].Title)
	assert.False(t, updated[0].Done)
}

func TestUpdateDone(t *testing.T) {
	t.Run("marking a task as done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		oldTask := &Task{Done: false}
		newTask := &Task{Done: true}
		updateDone(oldTask, newTask)
		assert.NotEqual(t, time.Time{}, newTask.DoneAt)
	})
	t.Run("unmarking a task as done", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		oldTask := &Task{Done: true}
		newTask := &Task{Done: false}
		updateDone(oldTask, newTask)
		assert.Equal(t, time.Time{}, newTask.DoneAt)
	})
	t.Run("no interval set, default repeat mode", func(t *testing.T) {
		dueDate := time.Unix(1550000000, 0)
		oldTask := &Task{
			Done:        false,
			RepeatAfter: 0,
			RepeatMode:  TaskRepeatModeDefault,
			DueDate:     dueDate,
		}
		newTask := &Task{
			Done:    true,
			DueDate: dueDate,
		}
		updateDone(oldTask, newTask)

		assert.Equal(t, dueDate.Unix(), newTask.DueDate.Unix())
		assert.True(t, newTask.Done)
	})
	t.Run("repeating interval", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Unix(1550000000, 0),
			}
			newTask := &Task{
				Done: true,
			}
			updateDone(oldTask, newTask)

			var expected = time.Unix(1550008600, 0)
			for time.Since(expected) > 0 {
				expected = expected.Add(time.Second * time.Duration(oldTask.RepeatAfter))
			}

			assert.Equal(t, expected, newTask.DueDate)
			assert.False(t, newTask.Done)
		})
		t.Run("don't update if due date is zero", func(t *testing.T) {
			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Time{},
			}
			newTask := &Task{
				Done:    true,
				DueDate: time.Unix(1543626724, 0),
			}
			updateDone(oldTask, newTask)
			assert.Equal(t, time.Unix(1543626724, 0), newTask.DueDate)
			assert.False(t, newTask.Done)
		})
		t.Run("update reminders", func(t *testing.T) {
			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				Reminders: []*TaskReminder{
					{
						Reminder: time.Unix(1550000000, 0),
					},
					{
						Reminder: time.Unix(1555000000, 0),
					},
				},
			}
			newTask := &Task{
				Done: true,
			}
			updateDone(oldTask, newTask)

			var expected1 = time.Unix(1550008600, 0)
			var expected2 = time.Unix(1555008600, 0)
			for time.Since(expected1) > 0 {
				expected1 = expected1.Add(time.Duration(oldTask.RepeatAfter) * time.Second)
			}
			for time.Since(expected2) > 0 {
				expected2 = expected2.Add(time.Duration(oldTask.RepeatAfter) * time.Second)
			}

			assert.Len(t, newTask.Reminders, 2)
			assert.Equal(t, expected1, newTask.Reminders[0].Reminder)
			assert.Equal(t, expected2, newTask.Reminders[1].Reminder)
			assert.False(t, newTask.Done)
		})
		t.Run("update start date", func(t *testing.T) {
			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				StartDate:   time.Unix(1550000000, 0),
			}
			newTask := &Task{
				Done: true,
			}
			updateDone(oldTask, newTask)

			var expected = time.Unix(1550008600, 0)
			for time.Since(expected) > 0 {
				expected = expected.Add(time.Second * time.Duration(oldTask.RepeatAfter))
			}

			assert.Equal(t, expected, newTask.StartDate)
			assert.False(t, newTask.Done)
		})
		t.Run("update end date", func(t *testing.T) {
			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				EndDate:     time.Unix(1550000000, 0),
			}
			newTask := &Task{
				Done: true,
			}
			updateDone(oldTask, newTask)

			var expected = time.Unix(1550008600, 0)
			for time.Since(expected) > 0 {
				expected = expected.Add(time.Second * time.Duration(oldTask.RepeatAfter))
			}

			assert.Equal(t, expected, newTask.EndDate)
			assert.False(t, newTask.Done)
		})
		t.Run("ensure due date is repeated even if the original one is in the future", func(t *testing.T) {
			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Now().Add(time.Hour),
			}
			newTask := &Task{
				Done: true,
			}
			updateDone(oldTask, newTask)
			expected := oldTask.DueDate.Add(time.Duration(oldTask.RepeatAfter) * time.Second)
			assert.Equal(t, expected, newTask.DueDate)
			assert.False(t, newTask.Done)
		})
		t.Run("repeat from current date", func(t *testing.T) {
			t.Run("due date", func(t *testing.T) {
				oldTask := &Task{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TaskRepeatModeFromCurrentDate,
					DueDate:     time.Unix(1550000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				updateDone(oldTask, newTask)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.DueDate.Unix())
				assert.False(t, newTask.Done)
			})
			t.Run("reminders", func(t *testing.T) {
				oldTask := &Task{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TaskRepeatModeFromCurrentDate,
					Reminders: []*TaskReminder{
						{
							Reminder: time.Unix(1550000000, 0),
						},
						{
							Reminder: time.Unix(1555000000, 0),
						},
					}}
				newTask := &Task{
					Done: true,
				}
				updateDone(oldTask, newTask)

				diff := oldTask.Reminders[1].Reminder.Sub(oldTask.Reminders[0].Reminder)

				assert.Len(t, newTask.Reminders, 2)
				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.Reminders[0].Reminder.Unix())
				assert.Equal(t, time.Now().Add(diff+time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.Reminders[1].Reminder.Unix())
				assert.False(t, newTask.Done)
			})
			t.Run("reminders spanning more than 292 years", func(t *testing.T) {
				// time.Duration saturates at ~292 years; the offset between reminders
				// must not be computed as a single Duration.
				oldTask := &Task{
					Done:        false,
					RepeatAfter: 315360000,
					RepeatMode:  TaskRepeatModeFromCurrentDate,
					Reminders: []*TaskReminder{
						{Reminder: time.Date(1734, 1, 1, 0, 0, 0, 0, time.UTC)},
						{Reminder: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
					}}
				newTask := &Task{
					Done: true,
				}
				updateDone(oldTask, newTask)

				assert.Len(t, newTask.Reminders, 2)
				expectedFirst := time.Now().Add(time.Duration(oldTask.RepeatAfter) * time.Second)
				assert.Equal(t, expectedFirst.Unix(), newTask.Reminders[0].Reminder.Unix())
				assert.Equal(t, expectedFirst.Year()+292, newTask.Reminders[1].Reminder.Year())
				assert.True(t, newTask.Reminders[1].Reminder.After(newTask.Reminders[0].Reminder))
				assert.False(t, newTask.Done)
			})
			t.Run("start date", func(t *testing.T) {
				oldTask := &Task{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TaskRepeatModeFromCurrentDate,
					StartDate:   time.Unix(1550000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				updateDone(oldTask, newTask)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.StartDate.Unix())
				assert.False(t, newTask.Done)
			})
			t.Run("end date", func(t *testing.T) {
				oldTask := &Task{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TaskRepeatModeFromCurrentDate,
					EndDate:     time.Unix(1560000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				updateDone(oldTask, newTask)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.EndDate.Unix())
				assert.False(t, newTask.Done)
			})
			t.Run("start and end date", func(t *testing.T) {
				oldTask := &Task{
					Done:        false,
					RepeatAfter: 8600,
					RepeatMode:  TaskRepeatModeFromCurrentDate,
					StartDate:   time.Unix(1550000000, 0),
					EndDate:     time.Unix(1560000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				updateDone(oldTask, newTask)

				diff := oldTask.EndDate.Sub(oldTask.StartDate)

				// Only comparing unix timestamps because time.Time use nanoseconds which can't ever possibly have the same value
				assert.Equal(t, time.Now().Add(time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.StartDate.Unix())
				assert.Equal(t, time.Now().Add(diff+time.Duration(oldTask.RepeatAfter)*time.Second).Unix(), newTask.EndDate.Unix())
				assert.False(t, newTask.Done)
			})
		})
		t.Run("repeat each month", func(t *testing.T) {
			t.Run("due date", func(t *testing.T) {
				oldTask := &Task{
					Done:       false,
					RepeatMode: TaskRepeatModeMonth,
					DueDate:    time.Unix(1550000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				oldDueDate := oldTask.DueDate

				updateDone(oldTask, newTask)

				assert.True(t, newTask.DueDate.After(oldDueDate))
				assert.NotEqual(t, oldDueDate.Month(), newTask.DueDate.Month())
				assert.False(t, newTask.Done)
			})
			t.Run("reminders", func(t *testing.T) {
				oldTask := &Task{
					Done:       false,
					RepeatMode: TaskRepeatModeMonth,
					Reminders: []*TaskReminder{
						{
							Reminder: time.Unix(1550000000, 0),
						},
						{
							Reminder: time.Unix(1555000000, 0),
						},
					}}
				newTask := &Task{
					Done: true,
				}
				oldReminders := make([]time.Time, len(oldTask.Reminders))
				for i, r := range newTask.Reminders {
					oldReminders[i] = r.Reminder
				}

				updateDone(oldTask, newTask)

				assert.Len(t, newTask.Reminders, len(oldReminders))
				for i, r := range newTask.Reminders {
					assert.True(t, r.Reminder.After(oldReminders[i]))
					assert.NotEqual(t, oldReminders[i].Month(), r.Reminder.Month())
				}
				assert.False(t, newTask.Done)
			})
			t.Run("start date", func(t *testing.T) {
				oldTask := &Task{
					Done:       false,
					RepeatMode: TaskRepeatModeMonth,
					StartDate:  time.Unix(1550000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				oldStartDate := oldTask.StartDate

				updateDone(oldTask, newTask)

				assert.True(t, newTask.StartDate.After(oldStartDate))
				assert.NotEqual(t, oldStartDate.Month(), newTask.StartDate.Month())
				assert.False(t, newTask.Done)
			})
			t.Run("end date", func(t *testing.T) {
				oldTask := &Task{
					Done:       false,
					RepeatMode: TaskRepeatModeMonth,
					EndDate:    time.Unix(1560000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				oldEndDate := oldTask.EndDate

				updateDone(oldTask, newTask)

				assert.True(t, newTask.EndDate.After(oldEndDate))
				assert.NotEqual(t, oldEndDate.Month(), newTask.EndDate.Month())
				assert.False(t, newTask.Done)
			})
			t.Run("start and end date", func(t *testing.T) {
				oldTask := &Task{
					Done:       false,
					RepeatMode: TaskRepeatModeMonth,
					StartDate:  time.Unix(1550000000, 0),
					EndDate:    time.Unix(1560000000, 0),
				}
				newTask := &Task{
					Done: true,
				}
				oldStartDate := oldTask.StartDate
				oldEndDate := oldTask.EndDate
				oldDiff := oldTask.EndDate.Sub(oldTask.StartDate)

				updateDone(oldTask, newTask)

				assert.True(t, newTask.StartDate.After(oldStartDate))
				assert.NotEqual(t, oldStartDate.Month(), newTask.StartDate.Month())
				assert.True(t, newTask.EndDate.After(oldEndDate))
				assert.NotEqual(t, oldEndDate.Month(), newTask.EndDate.Month())
				assert.Equal(t, oldDiff, newTask.EndDate.Sub(newTask.StartDate))
				assert.False(t, newTask.Done)
			})
		})
		t.Run("reset checklist on recurrence", func(t *testing.T) {
			const checked = `before<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>Item</p></li></ul>after`
			const unchecked = `before<ul data-type="taskList"><li data-checked="false" data-type="taskItem"><label><input type="checkbox"><span></span></label><div><p>Item</p></li></ul>after`

			oldTask := &Task{
				Done:        false,
				RepeatAfter: 8600,
				DueDate:     time.Unix(1550000000, 0),
			}
			newTask := &Task{
				Done:        true,
				Description: checked,
			}

			updateDone(oldTask, newTask)

			assert.False(t, newTask.Done)
			assert.True(t, newTask.DueDate.After(oldTask.DueDate))
			assert.Equal(t, unchecked, newTask.Description)
		})
		t.Run("non-recurring description untouched", func(t *testing.T) {
			const checked = `before<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>Item</p></li></ul>after`

			oldTask := &Task{
				Done:        false,
				RepeatAfter: 0,
				RepeatMode:  TaskRepeatModeDefault,
				DueDate:     time.Unix(1550000000, 0),
			}
			newTask := &Task{
				Done:        true,
				Description: checked,
			}

			updateDone(oldTask, newTask)

			assert.True(t, newTask.Done)
			assert.Equal(t, checked, newTask.Description)
		})
	})
}

func TestTask_RepeatAfterCap(t *testing.T) {
	const maxRepeat int64 = 10 * 365 * 24 * 3600

	t.Run("create rejects repeat_after above cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usr := &user.User{ID: 1, Username: "user1"}
		task := &Task{
			Title:       "nope",
			ProjectID:   1,
			RepeatAfter: maxRepeat + 1,
		}
		err := task.Create(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrInvalidTaskRepeatInterval(err))
	})

	t.Run("create accepts repeat_after at cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usr := &user.User{ID: 1, Username: "user1"}
		task := &Task{
			Title:       "ok",
			ProjectID:   1,
			RepeatAfter: maxRepeat,
		}
		require.NoError(t, task.Create(s, usr))
		require.NoError(t, s.Commit())
	})

	t.Run("update rejects repeat_after above cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usr := &user.User{ID: 1, Username: "user1"}
		task := &Task{
			ID:          1,
			RepeatAfter: maxRepeat + 1,
		}
		err := task.Update(s, usr)
		require.Error(t, err)
		assert.True(t, IsErrInvalidTaskRepeatInterval(err))
	})
}

func TestErrInvalidTaskRepeatInterval(t *testing.T) {
	err := ErrInvalidTaskRepeatInterval{RepeatAfter: 999999999999}
	assert.True(t, IsErrInvalidTaskRepeatInterval(err))
	assert.False(t, IsErrInvalidTaskRepeatInterval(ErrTaskCannotBeEmpty{}))
	httpErr := err.HTTPError()
	assert.Equal(t, 400, httpErr.HTTPCode)
	assert.Equal(t, ErrCodeInvalidTaskRepeatInterval, httpErr.Code)
}

func TestUpdateDone_DoSRegression_AncientDueDate(t *testing.T) {
	// GHSA-r4fg-73rc-hhh7: ancient due_date + 1s interval used to spin
	// for billions of iterations. The <1s assertion catches a regression
	// to the O(n) loop.
	oldTask := &Task{
		Done:        false,
		RepeatAfter: 1,
		RepeatMode:  TaskRepeatModeDefault,
		DueDate:     time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
		StartDate:   time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:     time.Date(1900, 1, 2, 0, 0, 0, 0, time.UTC),
		Reminders: []*TaskReminder{
			{Reminder: time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)},
		},
	}
	newTask := &Task{Done: true}

	start := time.Now()
	updateDone(oldTask, newTask)
	elapsed := time.Since(start)

	require.Less(t, elapsed, time.Second, "updateDone must not take seconds for ancient due dates")
	assert.True(t, newTask.DueDate.After(start), "new due date must be strictly after now")
	assert.True(t, newTask.StartDate.After(start), "new start date must be strictly after now")
	assert.True(t, newTask.EndDate.After(start), "new end date must be strictly after now")
	assert.False(t, newTask.Done, "repeating task should be unmarked as done")
}

func TestAddRepeatIntervalToTime(t *testing.T) {
	now := time.Date(2026, 4, 9, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour

	tests := []struct {
		name     string
		now      time.Time
		t        time.Time
		duration time.Duration
		want     time.Time
	}{
		{
			name:     "one day interval, t one day before now",
			now:      now,
			t:        now.Add(-day),
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "one day interval, t exactly one week before now",
			now:      now,
			t:        now.Add(-7 * day),
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "t in the far past (PoC case) completes with sane result",
			now:      now,
			t:        time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC),
			duration: time.Second,
			want:     now.Add(time.Second),
		},
		{
			name:     "zero t saturates and falls back",
			now:      now,
			t:        time.Time{},
			duration: time.Hour,
			want:     now.Add(time.Hour),
		},
		{
			name:     "t after now still advances by one interval",
			now:      now,
			t:        now.Add(time.Hour),
			duration: day,
			want:     now.Add(time.Hour + day),
		},
		{
			name:     "t equals now still advances",
			now:      now,
			t:        now,
			duration: day,
			want:     now.Add(day),
		},
		{
			name:     "zero duration returns t unchanged",
			now:      now,
			t:        now.Add(-day),
			duration: 0,
			want:     now.Add(-day),
		},
		{
			name:     "negative duration returns t unchanged",
			now:      now,
			t:        now.Add(-day),
			duration: -time.Hour,
			want:     now.Add(-day),
		},
		{
			name:     "tiny duration on ancient date does not overflow",
			now:      now,
			t:        time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC),
			duration: 1,
			want:     now.Add(1),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := addRepeatIntervalToTime(tc.now, tc.t, tc.duration)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestTask_ReadOne(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("default", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 1}
		err := task.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "task #1", task.Title)
	})
	t.Run("nonexisting", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 99999}
		err := task.ReadOne(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})
	t.Run("with subscription", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 22}
		err := task.ReadOne(s, &user.User{ID: 6})
		require.NoError(t, err)
		assert.NotNil(t, task.Subscription)
	})
	t.Run("created by link share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 37}
		err := task.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "task #37", task.Title)
		assert.Equal(t, int64(-2), task.CreatedByID)
		assert.NotNil(t, task.CreatedBy)
		assert.Equal(t, int64(-2), task.CreatedBy.ID)
	})
	t.Run("favorite", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 1}
		err := task.ReadOne(s, u)
		require.NoError(t, err)
		assert.True(t, task.IsFavorite)
	})
	t.Run("favorite for a different user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task := &Task{ID: 1}
		err := task.ReadOne(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, task.IsFavorite)
	})
}

func Test_parseTaskSearchTarget(t *testing.T) {
	tests := []struct {
		name   string
		search string
		want   taskSearchTarget
	}{
		{
			name:   "task index in text",
			search: "Task #12",
			want:   taskSearchTarget{index: 12},
		},
		{
			name:   "no target",
			search: "Task",
			want:   taskSearchTarget{},
		},
		{
			name:   "not numeric but with prefix",
			search: "Task #aaaaa",
			want:   taskSearchTarget{},
		},
		{
			name:   "plain number is index and id",
			search: "12",
			want:   taskSearchTarget{index: 12, id: 12},
		},
		{
			name:   "padded plain number",
			search: " 12 ",
			want:   taskSearchTarget{index: 12, id: 12},
		},
		{
			name:   "number in text",
			search: "Task 12",
			want:   taskSearchTarget{},
		},
		{
			name:   "index notation is not an id",
			search: "#2620",
			want:   taskSearchTarget{index: 2620},
		},
		{
			name:   "identifier",
			search: "PROJ-12",
			want:   taskSearchTarget{index: 12, identifier: "PROJ"},
		},
		{
			name:   "lowercase identifier is uppercased",
			search: " proj-12 ",
			want:   taskSearchTarget{index: 12, identifier: "PROJ"},
		},
		{
			name:   "identifier with a dash",
			search: "my-proj-3",
			want:   taskSearchTarget{index: 3, identifier: "MY-PROJ"},
		},
		{
			name:   "identifier longer than 10 runes",
			search: "ABCDEFGHIJK-1",
			want:   taskSearchTarget{},
		},
		{
			name:   "identifier in text",
			search: "see PROJ-12",
			want:   taskSearchTarget{},
		},
		{
			name:   "identifier without number",
			search: "PROJ-",
			want:   taskSearchTarget{},
		},
		{
			name:   "task url",
			search: "https://app.vikunja.cloud/tasks/12345",
			want:   taskSearchTarget{id: 12345},
		},
		{
			name:   "task url with trailing slash",
			search: "https://app.vikunja.cloud/tasks/12345/",
			want:   taskSearchTarget{id: 12345},
		},
		{
			name:   "task url with query",
			search: "https://app.vikunja.cloud/tasks/12345?foo=1",
			want:   taskSearchTarget{id: 12345},
		},
		{
			name:   "task url with hash",
			search: "https://app.vikunja.cloud/tasks/12345#comment-3",
			want:   taskSearchTarget{id: 12345},
		},
		{
			name:   "task url path only",
			search: "/tasks/7",
			want:   taskSearchTarget{id: 7},
		},
		{
			name:   "tasks by route is no task url",
			search: "https://app.vikunja.cloud/tasks/by/upcoming",
			want:   taskSearchTarget{},
		},
		{
			name:   "task url with trailing text is no task url",
			search: "https://app.vikunja.cloud/tasks/12abc",
			want:   taskSearchTarget{},
		},
		{
			name:   "number too large",
			search: "99999999999999999999",
			want:   taskSearchTarget{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, parseTaskSearchTarget(tt.search))
		})
	}
}

func TestGetTasksByUIDs(t *testing.T) {
	t.Run("returns task for authorized user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		owner := &user.User{ID: 15}
		tasks, err := GetTasksByUIDs(s, []string{"uid-caldav-test"}, owner)
		require.NoError(t, err)
		require.Len(t, tasks, 1)
		assert.Equal(t, int64(40), tasks[0].ID)
		assert.Equal(t, "Title Caldav Test", tasks[0].Title)
	})

	t.Run("does not return task for unauthorized user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user 6 has no access to project 36 where uid-caldav-test lives
		outsider := &user.User{ID: 6}
		tasks, err := GetTasksByUIDs(s, []string{"uid-caldav-test"}, outsider)
		require.NoError(t, err)
		assert.Empty(t, tasks, "unauthorized user must not receive tasks by UID")
	})

	t.Run("mixed authorized and unauthorized UIDs returns only authorized", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Give task 1 (project 1, owned by user 1) a UID so we can look it up.
		_, err := s.ID(1).Cols("uid").Update(&Task{UID: "uid-user1-test"})
		require.NoError(t, err)

		user1 := &user.User{ID: 1}
		tasks, err := GetTasksByUIDs(s, []string{"uid-user1-test", "uid-caldav-test"}, user1)
		require.NoError(t, err)
		require.Len(t, tasks, 1)
		assert.Equal(t, int64(1), tasks[0].ID, "only user 1's task should be returned")
	})
}

func TestGetTaskByProjectAndIndex(t *testing.T) {
	t.Run("existing task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		task, err := GetTaskByProjectAndIndex(s, 1, 1)
		require.NoError(t, err)
		assert.Equal(t, int64(1), task.ID)
		assert.Equal(t, "task #1", task.Title)
	})

	t.Run("nonexistent index", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetTaskByProjectAndIndex(s, 1, 99999)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})

	t.Run("wrong project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 4 has no tasks at all.
		_, err := GetTaskByProjectAndIndex(s, 4, 1)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})

	t.Run("index exists only in another project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 2 has indexes 1 and 2; index 5 lives under project 1 (task 5).
		// A non-scoped WHERE clause would leak task 5 here.
		_, err := GetTaskByProjectAndIndex(s, 2, 5)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})

	t.Run("invalid input", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := GetTaskByProjectAndIndex(s, 0, 1)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))

		_, err = GetTaskByProjectAndIndex(s, 1, 0)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})
}

func TestTaskIndexUniqueConstraint(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	// (project_id=1, index=1) is already taken by task 1 in fixtures.
	_, err := s.Insert(&Task{
		Title:       "duplicate index",
		ProjectID:   1,
		Index:       1,
		CreatedByID: 1,
	})
	require.Error(t, err, "unique constraint on (project_id, index) must reject duplicates")
}

func TestGetTaskByIDSimpleMemo(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	t.Cleanup(func() { db.LoadAndAssertFixtures(t) })
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, s.Commit())

	first, err := GetTaskByIDSimple(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "task #1", first.Title)
	first.Title = "mutated"

	updateTitleBehindTheBack(t, 1, &Task{Title: behindTheBackTitle})

	second, err := GetTaskByIDSimple(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "task #1", second.Title, "a re-read that reaches the db would see the other session's write")

	_, err = s.ID(2).Cols("title").Update(&Task{Title: "any write invalidates the memo"})
	require.NoError(t, err)

	afterWrite, err := GetTaskByIDSimple(s, 1)
	require.NoError(t, err)
	assert.Equal(t, behindTheBackTitle, afterWrite.Title)
}

func TestAddOneMonthToDate(t *testing.T) {
	// addOneMonthToDate returns times in the configured time zone
	loc := config.GetTimeZone()
	tests := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "regular day",
			in:   time.Date(2027, time.January, 15, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.February, 15, 9, 0, 0, 0, loc),
		},
		{
			name: "january 31 clamps to february 28 in a non-leap year",
			in:   time.Date(2027, time.January, 31, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.February, 28, 9, 0, 0, 0, loc),
		},
		{
			name: "january 31 clamps to february 29 in a leap year",
			in:   time.Date(2028, time.January, 31, 9, 0, 0, 0, loc),
			want: time.Date(2028, time.February, 29, 9, 0, 0, 0, loc),
		},
		{
			name: "march 31 clamps to april 30",
			in:   time.Date(2027, time.March, 31, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.April, 30, 9, 0, 0, 0, loc),
		},
		{
			name: "october 31 clamps to november 30",
			in:   time.Date(2027, time.October, 31, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.November, 30, 9, 0, 0, 0, loc),
		},
		{
			name: "december rolls into january of the next year",
			in:   time.Date(2027, time.December, 31, 9, 0, 0, 0, loc),
			want: time.Date(2028, time.January, 31, 9, 0, 0, 0, loc),
		},
		{
			name: "february 28 advances to march 28",
			in:   time.Date(2027, time.February, 28, 9, 0, 0, 0, loc),
			want: time.Date(2027, time.March, 28, 9, 0, 0, 0, loc),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, addOneMonthToDate(tt.in))
		})
	}
}
