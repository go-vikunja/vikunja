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
	"encoding/json"
	"maps"
	"slices"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestWebhookListener_StripsTaskChangeMetadata(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	events.ClearDispatchedEvents()

	event := NewTaskUpdatedEvent(
		&Task{
			ID:        1,
			ProjectID: 1,
		},
		&user.User{ID: 1},
		[]string{"project_id"},
		2,
	)
	events.TestListener(t, event, &WebhookListener{EventName: event.Name()})

	delivery := webhookDeliveriesByID(t)[1]
	require.NotNil(t, delivery)
	payload, err := json.Marshal(delivery.Payload.Data)
	require.NoError(t, err)
	var data map[string]any
	require.NoError(t, json.Unmarshal(payload, &data))
	assert.ElementsMatch(t, []string{"task", "doer", "project"}, slices.Collect(maps.Keys(data)))
}

func dispatchedTaskUpdates(t *testing.T, s *xorm.Session) []*TaskUpdatedEvent {
	t.Helper()
	require.NoError(t, s.Commit())
	events.ClearDispatchedEvents()
	events.DispatchPending(context.Background(), s)

	updates := []*TaskUpdatedEvent{}
	for _, e := range events.GetDispatchedEvents((&TaskUpdatedEvent{}).Name()) {
		updates = append(updates, e.(*TaskUpdatedEvent))
	}
	return updates
}

func storedTask(t *testing.T, s *xorm.Session, taskID int64) *Task {
	t.Helper()
	task, err := GetTaskByIDSimple(s, taskID)
	require.NoError(t, err)
	task.Reminders, err = getRemindersForTasks(s, []int64{taskID})
	require.NoError(t, err)
	return &task
}

type taskChangeTest struct {
	name     string
	prepare  func(t *testing.T, s *xorm.Session)
	change   func(t *testing.T, s *xorm.Session, a web.Auth) error
	expected [][]string // the changed fields of every dispatched event
	previous int64
}

func runTaskChangeTests(t *testing.T, tests []taskChangeTest) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			if tt.prepare != nil {
				setup := db.NewSession()
				defer setup.Close()
				tt.prepare(t, setup)
				require.NoError(t, setup.Commit())
			}
			s := db.NewSession()
			defer s.Close()

			require.NoError(t, tt.change(t, s, &user.User{ID: 1}))

			updates := dispatchedTaskUpdates(t, s)
			require.Len(t, updates, len(tt.expected))
			for i, update := range updates {
				assert.ElementsMatch(t, tt.expected[i], update.ChangedFields)
				assert.Equal(t, tt.previous, update.PreviousProjectID)
			}
		})
	}
}

func TestTaskUpdate_ChangedFields(t *testing.T) {
	fullUpdate := func(taskID int64, change func(task *Task)) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(t *testing.T, s *xorm.Session, a web.Auth) error {
			task := storedTask(t, s, taskID)
			assignees, err := getRawTaskAssigneesForTasks(s, []int64{taskID})
			require.NoError(t, err)
			for _, assignee := range assignees {
				task.Assignees = append(task.Assignees, &assignee.User)
			}
			change(task)
			return task.Update(s, a)
		}
	}
	fieldUpdate := func(values *Task, fields ...string) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(_ *testing.T, s *xorm.Session, a web.Auth) error {
			return values.updateSingleTask(s, a, fields)
		}
	}

	runTaskChangeTests(t, []taskChangeTest{
		{
			name:     "only the renamed title of a full update",
			change:   fullUpdate(47, func(task *Task) { task.Title = "renamed" }),
			expected: [][]string{{"title"}},
		},
		{
			name:     "nothing",
			change:   fullUpdate(47, func(*Task) {}),
			expected: [][]string{nil},
		},
		{
			name:     "favorite is private to the actor",
			change:   fullUpdate(47, func(task *Task) { task.IsFavorite = true }),
			expected: [][]string{nil},
		},
		{
			name: "read-only values from the request",
			change: fullUpdate(47, func(task *Task) {
				task.Index = 4711
				task.DoneAt = time.Now()
				task.BucketID = 2
				task.Position = 42
			}),
			expected: [][]string{nil},
		},
		{
			name:     "named field with the stored value",
			change:   fieldUpdate(&Task{ID: 1, Title: "task #1", Priority: 3}, "title", "priority"),
			expected: [][]string{{"priority"}},
		},
		{
			name: "every writable column",
			change: fullUpdate(1, func(task *Task) {
				task.Title = "new"
				task.Description = "new"
				task.DueDate = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
				task.StartDate = time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)
				task.EndDate = time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC)
				task.RepeatAfter = 3600
				task.RepeatMode = TaskRepeatModeFromCurrentDate
				task.Priority = 5
				task.HexColor = "ff0000"
				task.PercentDone = 0.5
				task.CoverImageAttachmentID = 1
				task.Reminders = []*TaskReminder{{Reminder: time.Date(2026, 1, 4, 0, 0, 0, 0, time.UTC)}}
			}),
			expected: [][]string{{
				"title",
				"description",
				"due_date",
				"start_date",
				"end_date",
				"repeat_after",
				"repeat_mode",
				"priority",
				"hex_color",
				"percent_done",
				"cover_image_attachment_id",
				"reminders",
			}},
		},
		{
			name: "due date shifts a relative reminder",
			prepare: func(t *testing.T, s *xorm.Session) {
				task := storedTask(t, s, 5)
				task.Reminders = []*TaskReminder{{
					RelativeTo:     ReminderRelationDueDate,
					RelativePeriod: -3600,
				}}
				require.NoError(t, task.Update(s, &user.User{ID: 1}))
			},
			change:   fieldUpdate(&Task{ID: 5, DueDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}, "due_date"),
			expected: [][]string{{"due_date", "reminders"}},
		},
		{
			name:     "removed reminders",
			change:   fullUpdate(47, func(task *Task) { task.Reminders = nil }),
			expected: [][]string{{"reminders"}},
		},
		{
			name:     "done moves the card",
			change:   fieldUpdate(&Task{ID: 1, Done: true}, "done"),
			expected: [][]string{{"done", "done_at", "bucket_id", "position"}},
		},
		{
			name:     "undone moves the card",
			change:   fieldUpdate(&Task{ID: 2}, "done"),
			expected: [][]string{{"done", "bucket_id", "position"}},
		},
		{
			name: "done reschedules a repeating task",
			prepare: func(t *testing.T, s *xorm.Session) {
				_, err := s.Insert(&TaskReminder{TaskID: 28, Reminder: time.Date(2018, 12, 1, 0, 0, 0, 0, time.UTC)})
				require.NoError(t, err)
			},
			change:   fieldUpdate(&Task{ID: 28, Done: true}, "done"),
			expected: [][]string{{"done_at", "due_date", "start_date", "end_date", "reminders", "position"}},
		},
		{
			name:     "move to another project",
			change:   fieldUpdate(&Task{ID: 1, ProjectID: 10}, "project_id"),
			expected: [][]string{{"project_id", "index", "bucket_id", "position"}},
			previous: 1,
		},
		{
			name:     "removed the last assignee",
			change:   fullUpdate(30, func(task *Task) { task.Assignees = nil }),
			expected: [][]string{{"assignees"}},
		},
		{
			name: "added an assignee",
			change: fullUpdate(47, func(task *Task) {
				task.Title = "renamed"
				task.Assignees = []*user.User{{ID: 1}}
			}),
			expected: [][]string{
				{"assignees"},
				{"title", "assignees"},
			},
		},
	})
}

func TestBulkTaskUpdate_ChangedFields(t *testing.T) {
	bulkUpdate := func(update *BulkTaskUpdate) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(_ *testing.T, s *xorm.Session, a web.Auth) error {
			return update.Update(s, a)
		}
	}

	runTaskChangeTests(t, []taskChangeTest{
		{
			name: "labels only where missing",
			change: bulkUpdate(&BulkTaskUpdate{
				BulkTask:     BulkTask{TaskIDs: []int64{1, 3}},
				LabelChanges: &BulkTaskLabelChanges{Add: []int64{4}},
			}),
			expected: [][]string{{"labels"}},
		},
		{
			name: "labels and fields",
			change: bulkUpdate(&BulkTaskUpdate{
				BulkTask: BulkTask{
					TaskIDs: []int64{1, 3},
					Fields:  []string{"priority"},
					Values:  &Task{Priority: 100},
				},
				LabelChanges: &BulkTaskLabelChanges{Remove: []int64{4}},
			}),
			expected: [][]string{
				{"priority", "labels"},
				nil,
			},
		},
	})
}

func TestTaskLabels_ChangedFields(t *testing.T) {
	replace := func(taskID int64, labelIDs ...int64) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(_ *testing.T, s *xorm.Session, a web.Auth) error {
			bulk := &LabelTaskBulk{TaskID: taskID}
			for _, id := range labelIDs {
				bulk.Labels = append(bulk.Labels, &Label{ID: id})
			}
			return bulk.Create(s, a)
		}
	}

	runTaskChangeTests(t, []taskChangeTest{
		{
			name: "add",
			change: func(_ *testing.T, s *xorm.Session, a web.Auth) error {
				return (&LabelTask{TaskID: 1, LabelID: 1}).Create(s, a)
			},
			expected: [][]string{{"labels"}},
		},
		{
			name: "remove",
			change: func(_ *testing.T, s *xorm.Session, a web.Auth) error {
				return (&LabelTask{TaskID: 1, LabelID: 4}).Delete(s, a)
			},
			expected: [][]string{{"labels"}},
		},
		{
			name:     "replace",
			change:   replace(1, 1, 2),
			expected: [][]string{{"labels"}},
		},
		{
			name:     "replace with the same labels",
			change:   replace(1, 4),
			expected: [][]string{nil},
		},
		{
			name:     "replace with none",
			change:   replace(1),
			expected: [][]string{{"labels"}},
		},
		{
			name:     "replace none with none",
			change:   replace(3),
			expected: [][]string{},
		},
	})
}

func TestTaskAssignees_ChangedFields(t *testing.T) {
	replace := func(taskID int64, userIDs ...int64) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(_ *testing.T, s *xorm.Session, a web.Auth) error {
			bulk := &BulkAssignees{TaskID: taskID}
			for _, id := range userIDs {
				bulk.Assignees = append(bulk.Assignees, &user.User{ID: id})
			}
			return bulk.Create(s, a)
		}
	}

	runTaskChangeTests(t, []taskChangeTest{
		{
			name: "add",
			change: func(_ *testing.T, s *xorm.Session, a web.Auth) error {
				return (&TaskAssginee{TaskID: 1, UserID: 1}).Create(s, a)
			},
			expected: [][]string{{"assignees"}},
		},
		{
			name: "remove",
			change: func(_ *testing.T, s *xorm.Session, a web.Auth) error {
				return (&TaskAssginee{TaskID: 30, UserID: 2}).Delete(s, a)
			},
			expected: [][]string{{"assignees"}},
		},
		{
			name: "remove someone not assigned",
			change: func(_ *testing.T, s *xorm.Session, a web.Auth) error {
				return (&TaskAssginee{TaskID: 1, UserID: 2}).Delete(s, a)
			},
			expected: [][]string{nil},
		},
		{
			name:     "replace with fewer",
			change:   replace(30, 1),
			expected: [][]string{{"assignees"}},
		},
		{
			name:     "replace with none",
			change:   replace(30),
			expected: [][]string{{"assignees"}},
		},
		{
			name: "replace with someone else",
			prepare: func(t *testing.T, s *xorm.Session) {
				_, err := s.Insert(&ProjectUser{
					UserID:    3,
					ProjectID: 1,
				})
				require.NoError(t, err)
			},
			change:   replace(30, 3),
			expected: [][]string{{"assignees"}},
		},
		{
			name:     "replace with the same",
			change:   replace(30, 1, 2),
			expected: [][]string{},
		},
	})
}

func TestTaskPosition_ChangedFields(t *testing.T) {
	position := func(position float64) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(_ *testing.T, s *xorm.Session, a web.Auth) error {
			return (&TaskPosition{
				TaskID:        1,
				ProjectViewID: 1,
				Position:      position,
			}).Update(s, a)
		}
	}

	runTaskChangeTests(t, []taskChangeTest{
		{
			name:     "new position",
			change:   position(4242),
			expected: [][]string{{"position"}},
		},
		{
			name: "same position",
			prepare: func(t *testing.T, s *xorm.Session) {
				require.NoError(t, position(4242)(t, s, &user.User{ID: 1}))
			},
			change:   position(4242),
			expected: [][]string{nil},
		},
	})
}

func TestTaskBucket_ChangedFields(t *testing.T) {
	move := func(taskID, bucketID int64) func(*testing.T, *xorm.Session, web.Auth) error {
		return func(_ *testing.T, s *xorm.Session, a web.Auth) error {
			return (&TaskBucket{
				TaskID:        taskID,
				BucketID:      bucketID,
				ProjectViewID: 4,
				ProjectID:     1,
			}).Update(s, a)
		}
	}

	runTaskChangeTests(t, []taskChangeTest{
		{
			name:     "between buckets",
			change:   move(3, 1),
			expected: [][]string{{"bucket_id"}},
		},
		{
			name:     "into the done bucket",
			change:   move(1, 3),
			expected: [][]string{{"bucket_id", "done", "done_at"}},
		},
		{
			name:     "out of the done bucket",
			change:   move(2, 1),
			expected: [][]string{{"bucket_id", "done"}},
		},
		{
			name: "repeating task returns to its bucket",
			prepare: func(t *testing.T, s *xorm.Session) {
				_, err := s.Insert(&TaskReminder{TaskID: 28, Reminder: time.Date(2018, 12, 1, 0, 0, 0, 0, time.UTC)})
				require.NoError(t, err)
			},
			change:   move(28, 3),
			expected: [][]string{{"due_date", "start_date", "end_date", "reminders"}},
		},
		{
			name: "repeating task moves to the default bucket",
			prepare: func(t *testing.T, s *xorm.Session) {
				_, err := s.Where("task_id = ? AND project_view_id = ?", 28, 4).
					Cols("bucket_id").
					Update(&TaskBucket{BucketID: 2})
				require.NoError(t, err)
			},
			change:   move(28, 3),
			expected: [][]string{{"bucket_id", "due_date", "start_date", "end_date"}},
		},
	})
}
