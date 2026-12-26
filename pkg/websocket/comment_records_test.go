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

package websocket

import (
	"encoding/json"
	"testing"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func (r receivedRecord) comment(t *testing.T) *models.CommentRecord {
	t.Helper()
	record, is := r.Record.(*models.CommentRecord)
	require.True(t, is, "%s carries no comment", r.event)
	return record
}

func (r receivedRecord) count(t *testing.T) int64 {
	t.Helper()
	require.NotNil(t, r.CommentCount)
	return *r.CommentCount
}

func createComment(taskID, doerID int64, comment *models.TaskComment) func(s *xorm.Session) error {
	return func(s *xorm.Session) error {
		comment.TaskID = taskID
		return comment.Create(s, &user.User{ID: doerID})
	}
}

func deleteComment(taskID, doerID, commentID int64) func(s *xorm.Session) error {
	return func(s *xorm.Session) error {
		return (&models.TaskComment{
			ID:     commentID,
			TaskID: taskID,
		}).Delete(s, &user.User{ID: doerID})
	}
}

func deliver(t *testing.T, event events.Event) {
	t.Helper()
	for _, listener := range events.ListenersFor(event.Name()) {
		events.TestListener(t, event, listener)
	}
}

func assertCommentDeleted(t *testing.T, record receivedRecord, taskID, commentID, count int64) {
	t.Helper()
	assert.Equal(t, receivedRecord{
		event: "record.deleted",
		RecordMessage: RecordMessage{
			Resource:     "comment",
			ID:           commentID,
			TaskID:       taskID,
			CommentCount: &count,
		},
	}, record)
}

// Task 32 is in project 3 of user 3, shared with user 1, and has no comments.
func TestCommentChanges(t *testing.T) {
	t.Run("a comment without a mention reaches every reader", func(t *testing.T) {
		setupRecordTest(t)
		following := []*Connection{
			follower(1, "project:3"),
			follower(1, "tasks"),
			follower(3, "task:32", "tasks", "project:3"),
		}
		unrelated := follower(13, "project:3", "task:32", "tasks")
		elsewhere := follower(1, "project:1", "task:1", "projects")

		comment := &models.TaskComment{Comment: "no mention"}
		commit(t, createComment(32, 3, comment))

		for _, conn := range following {
			record := receivedOne(t, conn)
			assert.Equal(t, "record.created", record.event)
			assert.Equal(t, recordResource("comment"), record.Resource)
			assert.Equal(t, comment.ID, record.ID)
			assert.Equal(t, int64(32), record.TaskID)
			assert.Equal(t, int64(1), record.count(t))
			assert.Equal(t, "no mention", record.comment(t).Comment)
			assert.Equal(t, int64(3), record.comment(t).Author.ID)
		}
		assert.Empty(t, received(t, unrelated))
		assert.Empty(t, received(t, elsewhere))
	})

	t.Run("an edit sends the stored author", func(t *testing.T) {
		setupRecordTest(t)
		comment := &models.TaskComment{Comment: "before"}
		commitWithoutDelivery(t, createComment(32, 3, comment))
		conn := follower(1, "project:3")
		unrelated := follower(13, "project:3")

		commit(t, func(s *xorm.Session) error {
			return (&models.TaskComment{
				ID:      comment.ID,
				TaskID:  32,
				Comment: "after",
				Author: &user.User{
					ID:       2,
					Username: "spoofed",
					Email:    "spoofed@example.com",
				},
			}).Update(s, &user.User{ID: 3})
		})

		record := receivedOne(t, conn)
		assert.Equal(t, "record.updated", record.event)
		assert.Equal(t, int64(1), record.count(t))
		assert.Equal(t, "after", record.comment(t).Comment)
		assert.Equal(t, "user3", record.comment(t).Author.Username)
		assert.Empty(t, record.comment(t).Author.Email)
		assert.Empty(t, received(t, unrelated))
	})

	t.Run("deleting the last comment sends a count of zero", func(t *testing.T) {
		setupRecordTest(t)
		comment := &models.TaskComment{Comment: "short-lived"}
		commitWithoutDelivery(t, createComment(32, 3, comment))
		conn := follower(1, "project:3")
		unrelated := follower(13, "project:3", "task:32")

		commit(t, deleteComment(32, 3, comment.ID))

		record := receivedOne(t, conn)
		assertCommentDeleted(t, record, 32, comment.ID, 0)
		encoded, err := json.Marshal(record.RecordMessage)
		require.NoError(t, err)
		assert.Contains(t, string(encoded), `"comment_count":0`)
		assert.Empty(t, received(t, unrelated))
	})

	t.Run("events out of order end in the latest state", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(1, "project:3")
		kept := &models.TaskComment{Comment: "kept"}
		gone := &models.TaskComment{Comment: "gone"}
		commitWithoutDelivery(t, createComment(32, 3, kept))
		createdKept := events.GetDispatchedEvents("task.comment.created")[0]
		commitWithoutDelivery(t, createComment(32, 3, gone))
		createdGone := events.GetDispatchedEvents("task.comment.created")[0]
		commitWithoutDelivery(t, deleteComment(32, 3, gone.ID))
		deletedGone := events.GetDispatchedEvents("task.comment.deleted")[0]

		deliver(t, deletedGone)
		deliver(t, createdGone)
		deliver(t, createdKept)

		records := received(t, conn)
		require.Len(t, records, 3)
		assertCommentDeleted(t, records[0], 32, gone.ID, 1)
		assertCommentDeleted(t, records[1], 32, gone.ID, 1)
		assert.Equal(t, "record.created", records[2].event)
		assert.Equal(t, kept.ID, records[2].comment(t).ID)
		assert.Equal(t, int64(1), records[2].count(t))
	})

	t.Run("the count stays absolute over several changes", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(1, "project:3")
		first := &models.TaskComment{Comment: "first"}
		commit(t, createComment(32, 3, first))
		commit(t, createComment(32, 3, &models.TaskComment{Comment: "second"}))
		commit(t, createComment(32, 3, &models.TaskComment{Comment: "third"}))
		commit(t, deleteComment(32, 3, first.ID))

		counts := []int64{}
		for _, record := range received(t, conn) {
			counts = append(counts, record.count(t))
		}
		assert.Equal(t, []int64{1, 2, 3, 2}, counts)
	})

	t.Run("a comment of a trashed task sends nothing", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(1, "project:1", "task:2", "tasks")
		commitWithoutDelivery(t, createComment(2, 1, &models.TaskComment{Comment: "late"}))
		created := events.GetDispatchedEvents("task.comment.created")[0]
		commitWithoutDelivery(t, trash(2, 1))

		deliver(t, created)

		assert.Empty(t, received(t, conn))
	})

	t.Run("a comment of another task counts as deleted", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3")

		// Comment 1 belongs to task 1.
		deliver(t, &models.TaskCommentCreatedEvent{
			Task: &models.Task{
				ID:        32,
				ProjectID: 3,
			},
			Comment: &models.TaskComment{ID: 1},
		})

		assertCommentDeleted(t, receivedOne(t, conn), 32, 1, 0)
	})

	t.Run("a deletion goes to the project the task has moved to", func(t *testing.T) {
		setupRecordTest(t)
		commitWithoutDelivery(t, rename(1, 10, 1, "moved"))
		source := follower(1, "project:1")
		destination := follower(6, "project:10", "tasks")

		deliver(t, &models.TaskCommentDeletedEvent{
			Task: &models.Task{
				ID:        1,
				ProjectID: 1,
			},
			Comment: &models.TaskComment{ID: 99999},
		})

		assert.Empty(t, received(t, source))
		assertCommentDeleted(t, receivedOne(t, destination), 1, 99999, 1)
	})
}
