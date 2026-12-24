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
	"maps"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func projectsReceived(t *testing.T, conn *Connection) map[int64]string {
	t.Helper()
	projects := map[int64]string{}
	for _, record := range received(t, conn) {
		assert.Equal(t, RecordMessage{
			Resource: "project",
			ID:       record.ID,
		}, record.RecordMessage)
		assert.NotContains(t, projects, record.ID, "sent twice")
		projects[record.ID] = record.event
	}
	return projects
}

func allProjects(event string, ids ...int64) map[int64]string {
	projects := map[int64]string{}
	for _, id := range ids {
		projects[id] = event
	}
	return projects
}

func unshareFromUser1(projectID int64) func(s *xorm.Session) error {
	return func(s *xorm.Session) error {
		return (&models.ProjectUser{
			ProjectID: projectID,
			Username:  "user1",
		}).Delete(s, &user.User{ID: 6})
	}
}

func trashProject12(s *xorm.Session) error {
	return (&models.Project{ID: 12}).Delete(s, &user.User{ID: 6})
}

func restoreProject12(s *xorm.Session) error {
	project := &models.Project{ID: 12}
	if _, err := project.CanRestore(s, &user.User{ID: 6}); err != nil {
		return err
	}
	return project.Restore(s, &user.User{ID: 6})
}

func moveProject(projectID, parentID int64) func(s *xorm.Session) error {
	return func(s *xorm.Session) error {
		return (&models.Project{
			ID:              projectID,
			Title:           "moved",
			ParentProjectID: &parentID,
		}).Update(s, &user.User{ID: 6})
	}
}

// Fixtures: 27 -> 12 -> 25 -> 26 belong to user 6, user 1 reads 27 and user 15 only 26. Project 3 is
// shared with users 1 and 2 both directly and through team 1, and is the parent of 40.
func TestProjectAccessChanges(t *testing.T) {
	const (
		deleted     = "record.deleted"
		invalidated = "record.invalidated"
	)
	owner := &user.User{ID: 6}

	tests := []struct {
		name     string
		prepare  func(s *xorm.Session) error
		change   func(s *xorm.Session) error
		expected map[int64]map[int64]string
	}{
		{
			name:   "user share removed",
			change: unshareFromUser1(27),
			expected: map[int64]map[int64]string{
				1: allProjects(deleted, 12, 25, 26, 27),
			},
		},
		{
			name:   "user share removed from someone a team still gives access",
			change: unshareFromUser1(3),
			expected: map[int64]map[int64]string{
				1: allProjects(invalidated, 3, 40),
			},
		},
		{
			name: "user share removed from someone who keeps a sub-project",
			prepare: func(s *xorm.Session) error {
				return (&models.ProjectUser{
					ProjectID: 25,
					Username:  "user1",
				}).Create(s, owner)
			},
			change: unshareFromUser1(27),
			expected: map[int64]map[int64]string{
				1: {
					12: deleted,
					25: invalidated,
					26: invalidated,
					27: deleted,
				},
			},
		},
		{
			name: "team share removed",
			change: func(s *xorm.Session) error {
				return (&models.TeamProject{
					TeamID:    2,
					ProjectID: 6,
				}).Delete(s, owner)
			},
			expected: map[int64]map[int64]string{
				1: allProjects(deleted, 6),
			},
		},
		{
			name: "team member removed",
			change: func(s *xorm.Session) error {
				return (&models.TeamMember{
					TeamID:   1,
					Username: "user2",
				}).Delete(s, owner)
			},
			expected: map[int64]map[int64]string{
				2: {
					3:  invalidated,
					13: deleted,
					15: deleted,
					16: deleted,
					17: deleted,
					21: deleted,
					28: deleted,
					32: deleted,
					33: deleted,
					34: deleted,
					40: invalidated,
				},
			},
		},
		{
			name: "team deleted",
			change: func(s *xorm.Session) error {
				return (&models.Team{ID: 2}).Delete(s, owner)
			},
			expected: map[int64]map[int64]string{
				1: allProjects(deleted, 6),
			},
		},
		{
			name: "owner changed",
			change: func(s *xorm.Session) error {
				_, err := models.ReassignProjectOwner(s, owner, 24, 13)
				return err
			},
			expected: map[int64]map[int64]string{
				6:  allProjects(deleted, 24),
				13: allProjects(invalidated, 24),
			},
		},
		{
			name:   "project moved out of a shared parent",
			change: moveProject(12, 0),
			expected: map[int64]map[int64]string{
				1:  allProjects(deleted, 12, 25, 26),
				6:  allProjects(invalidated, 12, 25, 26),
				15: allProjects(invalidated, 26),
			},
		},
		{
			name:   "project moved below a shared parent",
			change: moveProject(24, 27),
			expected: map[int64]map[int64]string{
				1: allProjects(invalidated, 24),
				6: allProjects(invalidated, 24),
			},
		},
		{
			name: "user share added",
			change: func(s *xorm.Session) error {
				return (&models.ProjectUser{
					ProjectID: 27,
					Username:  "user2",
				}).Create(s, owner)
			},
			expected: map[int64]map[int64]string{
				2: allProjects(invalidated, 12, 25, 26, 27),
			},
		},
		{
			name: "user share permission changed",
			change: func(s *xorm.Session) error {
				return (&models.ProjectUser{
					ProjectID:  27,
					Username:   "user1",
					Permission: models.PermissionWrite,
				}).Update(s, owner)
			},
			expected: map[int64]map[int64]string{
				1: allProjects(invalidated, 12, 25, 26, 27),
			},
		},
		{
			name: "team share added",
			change: func(s *xorm.Session) error {
				return (&models.TeamProject{
					TeamID:    1,
					ProjectID: 24,
				}).Create(s, owner)
			},
			expected: map[int64]map[int64]string{
				1: allProjects(invalidated, 24),
				2: allProjects(invalidated, 24),
			},
		},
		{
			name: "team share permission changed",
			change: func(s *xorm.Session) error {
				return (&models.TeamProject{
					TeamID:     2,
					ProjectID:  6,
					Permission: models.PermissionWrite,
				}).Update(s, owner)
			},
			expected: map[int64]map[int64]string{
				1: allProjects(invalidated, 6),
			},
		},
		{
			name: "team member added",
			change: func(s *xorm.Session) error {
				return (&models.TeamMember{
					TeamID:   2,
					Username: "user13",
				}).Create(s, owner)
			},
			expected: map[int64]map[int64]string{
				13: allProjects(invalidated, 6),
			},
		},
		{
			name:   "project trashed with its sub-projects",
			change: trashProject12,
			expected: map[int64]map[int64]string{
				1:  allProjects(deleted, 12, 25, 26),
				6:  allProjects(deleted, 12, 25, 26),
				15: allProjects(deleted, 26),
			},
		},
		{
			name:    "project restored with its sub-projects",
			prepare: trashProject12,
			change:  restoreProject12,
			expected: map[int64]map[int64]string{
				1:  allProjects(invalidated, 12, 25, 26),
				6:  allProjects(invalidated, 12, 25, 26),
				15: allProjects(invalidated, 26),
			},
		},
		{
			name: "user with a shared project deleted",
			prepare: func(s *xorm.Session) error {
				// Leaves the user only the tree below 41, of which 42 is shared.
				_, err := s.Where("owner_id = ?", 6).NotIn("id", 41, 42).Cols("owner_id").Update(&models.Project{OwnerID: 7})
				if err != nil {
					return err
				}
				// A share on 41 itself would keep the tree.
				if _, err = s.Where("project_id = ?", 41).Delete(&models.TeamProject{}); err != nil {
					return err
				}
				return (&models.ProjectUser{
					ProjectID: 42,
					Username:  "user2",
				}).Create(s, owner)
			},
			change: func(s *xorm.Session) error {
				return models.DeleteUser(s, &user.User{ID: 6})
			},
			expected: map[int64]map[int64]string{
				2: allProjects(deleted, 42),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			notifications.Fake()
			t.Cleanup(notifications.Unfake)
			setupRecordTest(t)
			if tt.prepare != nil {
				commitWithoutDelivery(t, tt.prepare)
			}
			onlyTask := map[int64]*Connection{}
			onlyIndex := map[int64]*Connection{}
			withoutScope := map[int64]*Connection{}
			for _, userID := range []int64{1, 2, 6, 7, 13, 15} {
				onlyTask[userID] = follower(userID, "task:42")
				onlyIndex[userID] = follower(userID, "projects", "notification.created")
				withoutScope[userID] = follower(userID, "notification.created")
			}

			commit(t, tt.change)

			require.NotEmpty(t, tt.expected)
			for _, userID := range []int64{1, 2, 6, 7, 13, 15} {
				expected := maps.Clone(tt.expected[userID])
				if expected == nil {
					expected = map[int64]string{}
				}
				assert.Equal(t, expected, projectsReceived(t, onlyTask[userID]), "user %d", userID)
				assert.Equal(t, expected, projectsReceived(t, onlyIndex[userID]), "user %d", userID)
				assert.Empty(t, received(t, withoutScope[userID]), "user %d", userID)
			}
		})
	}
}

func TestProjectAccessChanges_InstanceAdmin(t *testing.T) {
	admin := &user.User{ID: 1}
	setup := func(t *testing.T) *Connection {
		t.Helper()
		setupRecordTest(t)
		// The first database setup of the package clears the license.
		license.SetForTests([]license.Feature{license.FeatureAdminPanel})
		t.Cleanup(license.ResetForTests)
		commitWithoutDelivery(t, func(s *xorm.Session) error {
			_, err := s.ID(admin.ID).Cols("is_admin").Update(&user.User{IsAdmin: true})
			return err
		})
		return follower(admin.ID, "tasks", "project:27")
	}

	t.Run("a lost share leaves the project readable, only lists drop it", func(t *testing.T) {
		conn := setup(t)
		commit(t, unshareFromUser1(27))

		s := db.NewSession()
		defer s.Close()
		index, _, _, err := (&models.Project{}).ReadAll(s, admin, "", 1, -1)
		require.NoError(t, err)
		for _, project := range index.([]*models.Project) {
			assert.NotContains(t, []int64{12, 25, 26, 27}, project.ID)
		}
		tasks, _, _, err := (&models.TaskCollection{}).ReadAll(s, admin, "", 1, -1)
		require.NoError(t, err)
		for _, task := range tasks.([]*models.Task) {
			assert.NotContains(t, []int64{12, 25, 26, 27}, task.ProjectID)
		}
		_, _, _, err = (&models.TaskCollection{ProjectID: 27}).ReadAll(s, admin, "", 1, -1)
		require.NoError(t, err)

		// Invalidating makes the client refetch the lists without closing a project the admin may still view.
		assert.Equal(t, allProjects("record.invalidated", 12, 25, 26, 27), projectsReceived(t, conn))
	})

	t.Run("a trashed project is gone for admins too", func(t *testing.T) {
		conn := setup(t)
		commitWithoutDelivery(t, unshareFromUser1(27))

		commit(t, trashProject12)
		assert.Equal(t, allProjects("record.deleted", 12, 25, 26), projectsReceived(t, conn))
		commit(t, restoreProject12)
		assert.Equal(t, allProjects("record.invalidated", 12, 25, 26), projectsReceived(t, conn))
	})
}

func accessChangeOfUser1(projectIDs ...int64) *models.ProjectAccessChangedEvent {
	return &models.ProjectAccessChangedEvent{
		Changes: []*models.ProjectAccessChange{
			{
				UserIDs:    []int64{1},
				ProjectIDs: projectIDs,
			},
		},
	}
}

func TestProjectAccessChanges_NoDatabaseWorkWithoutFollowers(t *testing.T) {
	setupRecordTest(t)
	follower(1, "notification.created", "timer.created")
	follower(13, "tasks", "project:27")
	opened := 0
	stubOpenSession(t, func() *xorm.Session {
		opened++
		return db.NewSession()
	})

	commit(t, unshareFromUser1(27))
	require.Len(t, events.GetDispatchedEvents("project.access.changed"), 1)
	assert.Zero(t, opened)

	follower(1, "task:42")
	events.TestListener(t, accessChangeOfUser1(27), &projectAccessListener{})
	assert.Equal(t, 1, opened)
}

func TestProjectAccessChanges_LastMessageHasTheLatestState(t *testing.T) {
	setupRecordTest(t)
	conn := follower(6, "projects")
	commitWithoutDelivery(t, trashProject12)
	trashed := events.GetDispatchedEvents("project.access.changed")
	require.Len(t, trashed, 1)

	opened := make(chan struct{})
	proceed := make(chan struct{})
	stubOpenSession(t, func() *xorm.Session {
		s := db.NewSession()
		_, err := models.GetProjectsReadAccess(s, 6, []int64{12})
		assert.NoError(t, err)
		// The access stays memoized, while SQLite could not commit the restore next to an open read.
		assert.NoError(t, s.Commit())
		close(opened)
		<-proceed
		return s
	})
	firstDone := handleAsync(t, trashed[0], &projectAccessListener{})
	select {
	case <-opened:
	case <-time.After(10 * time.Second):
		t.Fatal("the first change was never loaded")
	}
	openSession = db.NewSession

	commitWithoutDelivery(t, restoreProject12)
	restored := events.GetDispatchedEvents("project.access.changed")
	require.Len(t, restored, 1)
	secondDone := handleAsync(t, restored[0], &projectAccessListener{})
	waitUntilDoneOrLocked(t, secondDone)
	close(proceed)
	require.NoError(t, <-firstDone)
	require.NoError(t, <-secondDone)

	records := received(t, conn)
	require.Len(t, records, 6)
	for i, record := range records {
		expected := "record.deleted"
		if i >= 3 {
			expected = "record.invalidated"
		}
		assert.Equal(t, expected, record.event, "message %d", i)
	}
}

func TestProjectAccessChanges_FailuresCloseAffectedUsers(t *testing.T) {
	handleFailing := func(t *testing.T, payload []byte) {
		t.Helper()
		setupDBTest(t)
		url := startSocketServer(t)
		affected := dialFollowing(t, url, 1, sessionUser1A, "task:42")
		withoutScope := dialSubscribed(t, url, sessionUser1B)
		otherUser := dialFollowing(t, url, 2, sessionUser2, "projects", "project:27")

		err := (&projectAccessListener{}).Handle(message.NewMessage("", payload))
		require.NoError(t, err, "watermill would retry and then give up")

		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_, _, err = affected.Read(ctx)
		assert.Equal(t, websocket.StatusTryAgainLater, websocket.CloseStatus(err), "unexpected close: %v", err)
		assertOpen(t, withoutScope, 1)
		assertOpen(t, otherUser, 2)
	}
	payload, err := json.Marshal(accessChangeOfUser1(27))
	require.NoError(t, err)

	t.Run("the access check fails", func(t *testing.T) {
		stubOpenSession(t, func() *xorm.Session {
			s := db.NewSession()
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			db.SetSessionContext(ctx, s)
			return s
		})
		handleFailing(t, payload)
	})

	t.Run("the database is unreachable", func(t *testing.T) {
		stubOpenSession(t, func() *xorm.Session { panic("failed to begin database transaction") })
		handleFailing(t, payload)
	})

	t.Run("the event is only partly readable", func(t *testing.T) {
		handleFailing(t, []byte(`{"changes":[{"user_ids":[1],"project_ids":"27"}]}`))
	})
}

func TestProjectAccessChanges_OverflowResyncsOnce(t *testing.T) {
	setupDBTest(t)
	url := startSocketServer(t)
	overflowing := dialFollowing(t, url, 1, sessionUser1A, "projects")
	otherUser := dialFollowing(t, url, 2, sessionUser2, "projects")

	projectIDs := make([]int64, 100*sendBufSize)
	for i := range projectIDs {
		projectIDs[i] = int64(100_000 + i)
	}
	events.TestListener(t, accessChangeOfUser1(projectIDs...), &projectAccessListener{})

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var err error
	for err == nil {
		_, _, err = overflowing.Read(ctx)
	}
	assert.Equal(t, websocket.StatusTryAgainLater, websocket.CloseStatus(err), "unexpected close: %v", err)
	assertUnregistered(t, 1)
	assertOpen(t, otherUser, 2)

	// Nothing is replayed, so the overflow cannot repeat.
	reconnected := dialFollowing(t, url, 1, sessionUser1A, "projects")
	assertOpen(t, reconnected, 1)
	events.TestListener(t, accessChangeOfUser1(27), &projectAccessListener{})
	var msg taskMessage
	require.NoError(t, wsjson.Read(ctx, reconnected, &msg))
	assert.Equal(t, "record.invalidated", msg.Event)
	assert.Equal(t, int64(27), msg.Data.ID)
}
