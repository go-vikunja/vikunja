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
	"context"
	"encoding/json"
	"errors"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

var registerListenersOnce sync.Once

func setupRecordTest(t *testing.T) {
	t.Helper()
	setupDBTest(t)
	registerListenersOnce.Do(RegisterListeners)
	InitHub()
}

// commit runs change in its own transaction and hands the events it dispatched to their listeners.
func commit(t *testing.T, change func(s *xorm.Session) error) {
	t.Helper()
	commitWithoutDelivery(t, change)
	for _, name := range []string{
		"task.created",
		"task.updated",
		"task.deleted",
		"task.restored",
		"project.access.changed",
		"task.comment.created",
		"task.comment.edited",
		"task.comment.deleted",
	} {
		for _, event := range events.GetDispatchedEvents(name) {
			for _, listener := range events.ListenersFor(name) {
				events.TestListener(t, event, listener)
			}
		}
	}
}

func commitWithoutDelivery(t *testing.T, change func(s *xorm.Session) error) {
	t.Helper()
	events.ClearDispatchedEvents()
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, change(s))
	require.NoError(t, s.Commit())
	events.DispatchPending(t.Context(), s)
}

func follower(userID int64, scopes ...string) *Connection {
	conn := &Connection{
		userID:        userID,
		authenticated: true,
		subscriptions: make(map[string]bool),
		send:          make(chan OutgoingMessage, sendBufSize),
	}
	for _, scope := range scopes {
		conn.subscriptions[scope] = true
	}
	GetHub().Register(conn)
	return conn
}

type receivedRecord struct {
	event string
	RecordMessage
}

func (r receivedRecord) task(t *testing.T) *models.TaskRecord {
	t.Helper()
	record, is := r.Record.(*models.TaskRecord)
	require.True(t, is, "%s carries no task", r.event)
	return record
}

func received(t *testing.T, conn *Connection) []receivedRecord {
	t.Helper()
	records := []receivedRecord{}
	for {
		select {
		case msg := <-conn.send:
			data, is := msg.Data.(RecordMessage)
			require.True(t, is)
			records = append(records, receivedRecord{msg.Event, data})
		default:
			return records
		}
	}
}

func receivedOne(t *testing.T, conn *Connection) receivedRecord {
	t.Helper()
	records := received(t, conn)
	require.Len(t, records, 1)
	return records[0]
}

func assertTaskDeleted(t *testing.T, conn *Connection, taskID, projectID int64) {
	t.Helper()
	assert.Equal(t, receivedRecord{
		event: "record.deleted",
		RecordMessage: RecordMessage{
			Resource:  "task",
			ID:        taskID,
			ProjectID: projectID,
		},
	}, receivedOne(t, conn))
}

func rename(taskID, projectID, doerID int64, title string) func(s *xorm.Session) error {
	return func(s *xorm.Session) error {
		return (&models.Task{
			ID:        taskID,
			ProjectID: projectID,
			Title:     title,
		}).Update(s, &user.User{ID: doerID})
	}
}

func trash(taskID, doerID int64) func(s *xorm.Session) error {
	return func(s *xorm.Session) error {
		return (&models.Task{ID: taskID}).Delete(s, &user.User{ID: doerID})
	}
}

// Fixtures: task 32 is in project 3 of user 3, shared with users 1 and 2. Task 15 is in project 6 of
// user 6, which user 1 only reaches through a team. Project 40 of user 1 is a child of project 3.
func TestTaskChanges(t *testing.T) {
	t.Run("a committed rename reaches everyone with access", func(t *testing.T) {
		setupRecordTest(t)
		owner := follower(3, "project:3")
		shared := follower(1, "tasks")
		doer := follower(3, "task:32", "tasks", "project:3")
		unrelated := follower(13, "tasks", "project:3", "task:32")
		elsewhere := follower(3, "project:2", "notification.created", "projects")

		commit(t, rename(32, 3, 3, "renamed"))

		for _, conn := range []*Connection{
			owner,
			shared,
			doer,
		} {
			record := receivedOne(t, conn)
			assert.Equal(t, "record.updated", record.event)
			assert.Equal(t, recordResource("task"), record.Resource)
			assert.Equal(t, int64(32), record.ID)
			assert.Equal(t, int64(3), record.ProjectID)
			assert.Equal(t, "renamed", record.task(t).Title)
			assert.Contains(t, record.ChangedFields, "title")
			assert.NotEmpty(t, record.Placements)
		}
		assert.Empty(t, received(t, unrelated))
		assert.Empty(t, received(t, elsewhere))
	})

	t.Run("access through a team or a parent project counts", func(t *testing.T) {
		setupRecordTest(t)
		team := follower(1, "project:6")
		inherited := follower(2, "project:40")
		unrelated := follower(13, "project:6", "project:40")

		commit(t, rename(15, 6, 6, "renamed"))
		assert.Equal(t, "renamed", receivedOne(t, team).task(t).Title)

		commit(t, func(s *xorm.Session) error {
			return (&models.Task{
				Title:     "in a child project",
				ProjectID: 40,
			}).Create(s, &user.User{ID: 1})
		})
		record := receivedOne(t, inherited)
		assert.Equal(t, "record.created", record.event)
		assert.Equal(t, "in a child project", record.task(t).Title)
		assert.Empty(t, record.ChangedFields)

		assert.Empty(t, received(t, unrelated))
	})

	t.Run("a rollback sends nothing", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3")
		events.ClearDispatchedEvents()

		s := db.NewSession()
		require.NoError(t, rename(32, 3, 3, "rolled back")(s))
		require.NoError(t, s.Rollback())
		events.CleanupPending(s)
		events.DispatchPending(t.Context(), s)
		require.NoError(t, s.Close())
		assert.Empty(t, events.GetDispatchedEvents("task.updated"))

		commit(t, rename(32, 3, 3, "committed"))
		assert.Equal(t, "committed", receivedOne(t, conn).task(t).Title)
	})

	t.Run("trash and restore", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(1, "project:3")
		unrelated := follower(13, "project:3", "task:32")

		commit(t, trash(32, 3))
		assertTaskDeleted(t, conn, 32, 3)

		commit(t, func(s *xorm.Session) error {
			return (&models.Task{
				ID:        32,
				ProjectID: 3,
			}).Restore(s, &user.User{ID: 3})
		})
		record := receivedOne(t, conn)
		assert.Equal(t, "record.created", record.event)
		assert.Equal(t, int64(32), record.task(t).ID)

		assert.Empty(t, received(t, unrelated))
	})

	t.Run("removing the last label or assignee sends an empty list", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(1, "project:1")

		commit(t, func(s *xorm.Session) error {
			return (&models.LabelTaskBulk{TaskID: 1}).Create(s, &user.User{ID: 1})
		})
		record := receivedOne(t, conn)
		assert.Equal(t, []*models.Label{}, record.task(t).Labels)
		assert.Equal(t, []string{"labels"}, record.ChangedFields)

		for _, userID := range []int64{
			1,
			2,
		} {
			commit(t, func(s *xorm.Session) error {
				return (&models.TaskAssginee{
					TaskID: 30,
					UserID: userID,
				}).Delete(s, &user.User{ID: 1})
			})
		}
		records := received(t, conn)
		require.Len(t, records, 2)
		assert.Len(t, records[0].task(t).Assignees, 1)
		record = records[1]
		assert.Equal(t, []*user.User{}, record.task(t).Assignees)
		assert.Equal(t, []string{"assignees"}, record.ChangedFields)
	})

	t.Run("a kanban move sends the new placement and the completed task", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(1, "project:1")

		commit(t, func(s *xorm.Session) error {
			return (&models.TaskBucket{
				TaskID:        1,
				BucketID:      3, // the done bucket
				ProjectViewID: 4,
				ProjectID:     1,
			}).Update(s, &user.User{ID: 1})
		})

		record := receivedOne(t, conn)
		assert.True(t, record.task(t).Done)
		assert.Subset(t, record.ChangedFields, []string{
			"bucket_id",
			"done",
		})
		buckets := map[int64]int64{}
		for _, placement := range record.Placements {
			buckets[placement.ProjectViewID] = placement.BucketID
		}
		assert.Equal(t, int64(3), buckets[4])
	})

	t.Run("a task in a trashed project reaches nobody", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3", "task:32", "tasks")
		commitWithoutDelivery(t, func(s *xorm.Session) error {
			return (&models.Project{ID: 3}).Delete(s, &user.User{ID: 3})
		})

		events.TestListener(t, updateOf(32, 3), newRecordListener(changeOfUpdatedTask, loadTask))

		assert.Empty(t, received(t, conn))
	})
}

func updateOf(taskID, projectID int64) *models.TaskUpdatedEvent {
	return models.NewTaskUpdatedEvent(&models.Task{
		ID:        taskID,
		ProjectID: projectID,
	}, nil, nil, 0)
}

// User 1 can write to project 1 (owner) and 10 (share, owned by user 6). User 6 cannot read project 1.
func TestTaskMoves(t *testing.T) {
	move := func(taskID, projectID, doerID int64) func(s *xorm.Session) error {
		return rename(taskID, projectID, doerID, "moved")
	}

	t.Run("each connection hears its side", func(t *testing.T) {
		setupRecordTest(t)
		both := follower(1, "project:1", "project:10")
		task := follower(1, "task:1")
		source := follower(1, "project:1")
		destination := follower(1, "project:10")
		gainsAccess := follower(6, "tasks", "project:1", "project:10")
		unrelated := follower(13, "tasks", "task:1", "project:1", "project:10")

		commit(t, move(1, 10, 1))

		for _, conn := range []*Connection{
			both,
			task,
		} {
			record := receivedOne(t, conn)
			assert.Equal(t, "record.updated", record.event)
			assert.Equal(t, int64(10), record.ProjectID)
			assert.Contains(t, record.ChangedFields, "project_id")
		}
		assertTaskDeleted(t, source, 1, 1)
		for _, conn := range []*Connection{
			destination,
			gainsAccess,
		} {
			record := receivedOne(t, conn)
			assert.Equal(t, "record.created", record.event)
			assert.Equal(t, int64(10), record.task(t).ProjectID)
			assert.Empty(t, record.ChangedFields)
		}
		assert.Empty(t, received(t, unrelated))
	})

	t.Run("losing access removes the task everywhere", func(t *testing.T) {
		setupRecordTest(t)
		commitWithoutDelivery(t, move(1, 10, 1))
		conn := follower(6, "tasks", "task:1", "project:1", "project:10")

		commit(t, move(1, 1, 1))

		assertTaskDeleted(t, conn, 1, 10)
	})

	t.Run("a stale event uses the current project", func(t *testing.T) {
		setupRecordTest(t)
		commitWithoutDelivery(t, move(1, 10, 1))
		source := follower(1, "project:1")
		destination := follower(1, "project:10")

		events.TestListener(t, updateOf(1, 1), newRecordListener(changeOfUpdatedTask, loadTask))

		assert.Empty(t, received(t, source), "the move has its own event")
		assert.Equal(t, int64(10), receivedOne(t, destination).ProjectID)
	})
}

func TestTaskChangeOrder(t *testing.T) {
	// Handles a first event up to the point where its state is loaded, then a second one with a
	// newer state, and only then lets the first continue.
	overtake := func(t *testing.T, first events.Event, listener *recordListener, change func(s *xorm.Session) error) {
		t.Helper()
		loaded := make(chan struct{})
		proceed := make(chan struct{})
		slow := *listener
		slow.load = func(s *xorm.Session, change recordChange) (*currentRecord, error) {
			current, err := listener.load(s, change)
			// SQLite could not commit the second change next to an open read.
			err = errors.Join(err, s.Commit())
			close(loaded)
			<-proceed
			return current, err
		}

		firstDone := handleAsync(t, first, &slow)
		<-loaded
		commitWithoutDelivery(t, change)
		dispatched := append(events.GetDispatchedEvents("task.updated"), events.GetDispatchedEvents("task.deleted")...)
		require.Len(t, dispatched, 1)
		secondDone := handleAsync(t, dispatched[0], events.ListenersFor(dispatched[0].Name())[0])

		waitUntilDoneOrLocked(t, secondDone)
		close(proceed)
		require.NoError(t, <-firstDone)
		require.NoError(t, <-secondDone)
	}

	t.Run("the last message has the latest state", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3")

		overtake(t, updateOf(32, 3), newRecordListener(changeOfUpdatedTask, loadTask), rename(32, 3, 3, "latest"))

		records := received(t, conn)
		require.Len(t, records, 2)
		assert.NotEqual(t, "latest", records[0].task(t).Title)
		assert.Equal(t, "latest", records[1].task(t).Title)
	})

	t.Run("a deletion is not overtaken by an update in progress", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3")

		overtake(t, updateOf(32, 3), newRecordListener(changeOfUpdatedTask, loadTask), trash(32, 3))

		records := received(t, conn)
		require.Len(t, records, 2)
		assert.Equal(t, "record.updated", records[0].event)
		assert.Equal(t, "record.deleted", records[1].event)
	})

	t.Run("a delayed event cannot resurrect a deleted task", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3")
		commit(t, trash(32, 3))
		assertTaskDeleted(t, conn, 32, 3)

		events.TestListener(t, updateOf(32, 3), newRecordListener(changeOfUpdatedTask, loadTask))
		assertTaskDeleted(t, conn, 32, 3)

		created := &models.TaskCreatedEvent{Task: &models.Task{
			ID:        32,
			ProjectID: 3,
		}}
		events.TestListener(t, created, events.ListenersFor("task.created")[0])
		assertTaskDeleted(t, conn, 32, 3)
	})

	t.Run("a delayed deletion does not remove a restored task", func(t *testing.T) {
		setupRecordTest(t)
		conn := follower(3, "project:3")

		deleted := &models.TaskDeletedEvent{Task: &models.Task{
			ID:        32,
			ProjectID: 3,
		}}
		events.TestListener(t, deleted, events.ListenersFor("task.deleted")[0])

		record := receivedOne(t, conn)
		assert.Equal(t, "record.updated", record.event)
		assert.Equal(t, int64(32), record.task(t).ID)
	})
}

func handleAsync(t *testing.T, event events.Event, listener events.Listener) <-chan error {
	t.Helper()
	payload, err := json.Marshal(event)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() {
		done <- listener.Handle(message.NewMessage("", payload))
	}()
	return done
}

// Without the lock, the handler finishes ahead of the one it has to wait for.
func waitUntilDoneOrLocked(t *testing.T, done <-chan error) {
	t.Helper()
	stacks := make([]byte, 1<<20)
	require.Eventually(t, func() bool {
		if len(done) > 0 {
			return true
		}
		for stack := range strings.SplitSeq(string(stacks[:runtime.Stack(stacks, true)]), "\n\n") {
			if !strings.Contains(stack, "sync.(*Mutex).Lock") {
				continue
			}
			if strings.Contains(stack, "websocket.lockTask") || strings.Contains(stack, "websocket.(*projectAccessListener).Handle") {
				return true
			}
		}
		return false
	}, 10*time.Second, time.Millisecond)
}

func dialFollowing(t *testing.T, url string, userID int64, sessionID string, scopes ...string) *websocket.Conn {
	t.Helper()
	c, reply := dialAndAuth(t, url, userToken(t, userID, sessionID))
	require.Equal(t, ActionAuthSuccess, reply.Action)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for _, scope := range scopes {
		require.NoError(t, wsjson.Write(ctx, c, IncomingMessage{
			Action: ActionSubscribe,
			Event:  scope,
		}))
		var ack OutgoingMessage
		require.NoError(t, wsjson.Read(ctx, c, &ack))
		require.Equal(t, subscribedTo(scope), ack)
	}
	return c
}

type taskMessage struct {
	Event string `json:"event"`
	Data  struct {
		ID     int64          `json:"id"`
		Record map[string]any `json:"record"`
	} `json:"data"`
}

func readTask(t *testing.T, c *websocket.Conn) taskMessage {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var msg taskMessage
	require.NoError(t, wsjson.Read(ctx, c, &msg))
	return msg
}

func TestTaskChanges_FailuresCloseFollowers(t *testing.T) {
	handleFailing := func(t *testing.T, payload []byte, load recordLoader) {
		t.Helper()
		setupDBTest(t)
		url := startSocketServer(t)
		following := dialFollowing(t, url, 1, sessionUser1A, "project:3")
		elsewhere := dialFollowing(t, url, 1, sessionUser1B, "project:1")

		err := newRecordListener(changeOfUpdatedTask, load).Handle(message.NewMessage("", payload))
		require.NoError(t, err, "watermill would retry and then give up")

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_, _, err = following.Read(ctx)
		assert.Equal(t, websocket.StatusTryAgainLater, websocket.CloseStatus(err), "unexpected close: %v", err)
		assertOpen(t, elsewhere, 1)
	}
	payload, err := json.Marshal(updateOf(32, 3))
	require.NoError(t, err)

	t.Run("loading fails", func(t *testing.T) {
		handleFailing(t, payload, func(*xorm.Session, recordChange) (*currentRecord, error) {
			return nil, errors.New("connection lost")
		})
	})

	t.Run("the access check fails", func(t *testing.T) {
		handleFailing(t, payload, func(s *xorm.Session, change recordChange) (*currentRecord, error) {
			current, err := loadTask(s, change)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			db.SetSessionContext(ctx, s)
			return current, err
		})
	})

	t.Run("the database is unreachable", func(t *testing.T) {
		stubOpenSession(t, func() *xorm.Session { panic("failed to begin database transaction") })
		handleFailing(t, payload, loadTask)
	})

	t.Run("the event is only partly readable", func(t *testing.T) {
		handleFailing(t, []byte(`{"task":{"id":32,"project_id":3,"title":7}}`), loadTask)
	})
}

func stubOpenSession(t *testing.T, open func() *xorm.Session) {
	t.Helper()
	orig := openSession
	openSession = open
	t.Cleanup(func() { openSession = orig })
}

func TestTaskChanges_NoDatabaseWorkWithoutFollowers(t *testing.T) {
	setupRecordTest(t)
	follower(3, "project:2", "task:1", "projects", "notification.created")
	opened := 0
	stubOpenSession(t, func() *xorm.Session {
		opened++
		return db.NewSession()
	})

	commit(t, rename(32, 3, 3, "unheard"))
	require.Len(t, events.GetDispatchedEvents("task.updated"), 1)
	assert.Zero(t, opened)

	follower(3, "project:3")
	commit(t, rename(32, 3, 3, "heard"))
	assert.Equal(t, 1, opened)
}

func TestTaskChanges_TabsOfOneAccount(t *testing.T) {
	setupRecordTest(t)
	url := startSocketServer(t)
	allTasks := dialFollowing(t, url, 1, sessionUser1A, "tasks")
	project1 := dialFollowing(t, url, 1, sessionUser1A, "project:1")
	project3 := dialFollowing(t, url, 1, sessionUser1B, "project:3")

	commit(t, rename(2, 1, 1, "in project 1"))
	commit(t, rename(13, 2, 3, "not readable"))
	commit(t, rename(32, 3, 3, "in project 3"))

	first := readTask(t, allTasks)
	assert.Equal(t, int64(2), first.Data.ID)
	assert.NotContains(t, first.Data.Record, "is_favorite")
	assert.Equal(t, int64(32), readTask(t, allTasks).Data.ID, "project 2 must not leak")
	assert.Equal(t, int64(2), readTask(t, project1).Data.ID)
	assert.Equal(t, int64(32), readTask(t, project3).Data.ID)

	require.NoError(t, allTasks.Close(websocket.StatusNormalClosure, ""))
	require.Eventually(t, func() bool {
		return len(GetHub().connectionsForScopes("tasks")) == 0
	}, 5*time.Second, 5*time.Millisecond)

	commit(t, rename(2, 1, 1, "again in project 1"))
	commit(t, rename(32, 3, 3, "again in project 3"))
	assert.Equal(t, "again in project 1", readTask(t, project1).Data.Record["title"])
	assert.Equal(t, "again in project 3", readTask(t, project3).Data.Record["title"])
}

func TestTaskChanges_Import(t *testing.T) {
	const taskCount = sendBufSize + 50 // more than a connection can buffer

	setupRecordTest(t)
	ctx, stopRouter := context.WithCancel(t.Context())
	ready, err := events.InitEventsForTesting(ctx)
	require.NoError(t, err)
	<-ready
	events.Unfake()
	t.Cleanup(func() {
		events.WaitForPendingHandlers()
		stopRouter()
		events.Fake()
	})

	url := startSocketServer(t)
	sockets := []*websocket.Conn{
		dialFollowing(t, url, 1, sessionUser1A, "tasks"),
		dialFollowing(t, url, 1, sessionUser1B, "project:3"),
		dialFollowing(t, url, 2, sessionUser2, "tasks", "project:3"),
	}

	var readers sync.WaitGroup
	for _, socket := range sockets {
		readers.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
			defer cancel()
			seen := make(map[int64]bool, taskCount)
			for range taskCount {
				var msg taskMessage
				if err := wsjson.Read(ctx, socket, &msg); !assert.NoError(t, err) {
					return
				}
				assert.Equal(t, "record.created", msg.Event)
				seen[msg.Data.ID] = true
			}
			assert.Len(t, seen, taskCount)
		})
	}

	tasks := make([]*models.Task, taskCount)
	for i := range tasks {
		tasks[i] = &models.Task{Title: "imported"}
	}
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, models.CreateTasksForImport(s, 3, tasks, &user.User{ID: 3}))
	require.NoError(t, s.Commit())
	events.DispatchPending(ctx, s)

	readers.Wait()
	assert.Len(t, GetHub().connectionsForScopes("tasks", "project:3"), len(sockets))
}
