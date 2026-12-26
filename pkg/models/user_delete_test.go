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
	"bytes"
	"context"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestDeleteUser(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		u := &user.User{ID: 6}
		err := DeleteUser(s, u)

		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "users", map[string]interface{}{"id": u.ID})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 24}) // only user6 had access to this project
		db.AssertExists(t, "projects", map[string]interface{}{"id": 6}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 7}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 8}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 9}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 10}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 11}, false)
	})
	t.Run("purges the user's trashed projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		_, err := s.Table("projects").In("id", []int64{
			45,
			46,
		}).Update(map[string]any{"owner_id": 6})
		require.NoError(t, err)

		events.ClearDispatchedEvents()
		require.NoError(t, DeleteUser(s, &user.User{ID: 6}))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 45})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 46})
		doers := purgedProjectDoers(t)
		assert.Contains(t, doers, int64(45))
		assert.Contains(t, doers, int64(46))
		assert.Nil(t, doers[45], "the system purges")
	})
	t.Run("hands a shared trashed project over", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		_, err := s.Table("projects").In("id", []int64{
			45,
			46,
		}).Update(map[string]any{"owner_id": 6})
		require.NoError(t, err)
		_, err = s.Insert(&ProjectUser{
			ProjectID:  45,
			UserID:     4,
			Permission: PermissionRead,
		})
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 6}))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "projects", map[string]interface{}{
			"id":       45,
			"owner_id": 4,
		}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 46}, false)
		db.AssertExists(t, "users_projects", map[string]interface{}{
			"project_id": 45,
			"user_id":    4,
			"permission": PermissionAdmin,
		}, false)
	})
	t.Run("keeps a trashed sub-project under someone else's trashed parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		_, err := s.Table("projects").Where("id = ?", 46).Update(map[string]any{"owner_id": 6})
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 6}))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "projects", map[string]interface{}{"id": 45}, false)
		db.AssertExists(t, "projects", map[string]interface{}{"id": 46}, false)
	})
	t.Run("removes linked identities", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		db.AssertExists(t, "user_identities", map[string]interface{}{"user_id": 6}, false)

		err := DeleteUser(s, &user.User{ID: 6})

		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "user_identities", map[string]interface{}{"user_id": 6})
		db.AssertExists(t, "user_identities", map[string]interface{}{"user_id": 1}, false)
	})
	t.Run("user with no projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		u := &user.User{ID: 4}
		err := DeleteUser(s, u)

		require.NoError(t, err)
		// No assertions for deleted projects since that user doesn't have any
	})
	t.Run("user with a default project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		u := &user.User{ID: 16}
		err := DeleteUser(s, u)

		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "users", map[string]interface{}{"id": u.ID})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 37}) // only user16 had access to this project, and it was their default
	})
	t.Run("disabled user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		u := &user.User{ID: 17}
		err := DeleteUser(s, u)

		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "users", map[string]interface{}{"id": u.ID})
	})
	t.Run("disabled user with task attachment they created", func(t *testing.T) {
		// Regression test: the cascade calls TaskAttachment.Delete -> ReadOne,
		// which loads the attachment's creator via user.GetUserByID. If the
		// creator is the disabled user being deleted, that lookup must not
		// surface ErrAccountDisabled out of the cascade.
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		project := &Project{
			Title:   "disabled user project",
			OwnerID: 17,
		}
		insertTestProject(t, s, project)

		task := &Task{
			Title:       "disabled user task",
			ProjectID:   project.ID,
			CreatedByID: 17,
			Index:       1,
		}
		_, err := s.Insert(task)
		require.NoError(t, err)

		_, err = s.Insert(&TaskAttachment{
			TaskID:      task.ID,
			FileID:      1,
			CreatedByID: 17,
		})
		require.NoError(t, err)

		err = DeleteUser(s, &user.User{ID: 17})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "users", map[string]interface{}{"id": 17})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": project.ID})
		db.AssertMissing(t, "tasks", map[string]interface{}{"id": task.ID})
	})
	t.Run("cleans up task assignments and subscriptions", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		task := &Task{
			Title:       "user cleanup",
			ProjectID:   19,
			CreatedByID: 7,
			Index:       4,
		}
		_, err := s.Insert(task)
		require.NoError(t, err)

		_, err = s.Insert(&TaskAssginee{TaskID: task.ID, UserID: 4})
		require.NoError(t, err)

		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityTask, EntityID: task.ID, UserID: 4})
		require.NoError(t, err)

		_, err = s.Insert(&Subscription{EntityType: SubscriptionEntityProject, EntityID: 19, UserID: 4})
		require.NoError(t, err)

		_, err = s.Insert(&TeamMember{TeamID: 9, UserID: 4})
		require.NoError(t, err)

		err = DeleteUser(s, &user.User{ID: 4})
		require.NoError(t, err)

		require.NoError(t, s.Commit())
		db.AssertMissing(t, "task_assignees", map[string]interface{}{"user_id": 4})
		db.AssertMissing(t, "subscriptions", map[string]interface{}{"user_id": 4})
		db.AssertMissing(t, "team_members", map[string]interface{}{"user_id": 4})
	})
}

// GHSA-4hv6-xc92-j86g
func TestDeleteUser_RemovesOwnedWebhooks(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	notifications.Fake()
	t.Cleanup(notifications.Unfake)
	_, err := s.ID(1).Cols("owner_id").Update(&Webhook{OwnerID: 3})
	require.NoError(t, err)

	require.NoError(t, DeleteUser(s, &user.User{ID: 3}))
	require.NoError(t, s.Commit())

	db.AssertMissing(t, "webhooks", map[string]interface{}{"id": 1})
}

func TestDeleteUser_KeepsWebhooksCreatedForOthers(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	notifications.Fake()
	t.Cleanup(notifications.Unfake)
	_, err := s.ID(1).Cols("created_by_id").Update(&Webhook{CreatedByID: 3})
	require.NoError(t, err)

	require.NoError(t, DeleteUser(s, &user.User{ID: 3}))
	require.NoError(t, s.Commit())

	db.AssertExists(t, "webhooks", map[string]interface{}{"id": 1, "created_by_id": 3, "owner_id": 1}, false)
}

func TestDeleteUser_ListsWebhookWithDeletedCreator(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	notifications.Fake()
	t.Cleanup(notifications.Unfake)
	_, err := s.ID(1).Cols("created_by_id").Update(&Webhook{CreatedByID: 3})
	require.NoError(t, err)
	require.NoError(t, DeleteUser(s, &user.User{ID: 3}))
	require.NoError(t, s.Commit())

	owner, err := user.GetUserByID(s, 1)
	require.NoError(t, err)
	result, _, _, err := (&Webhook{ProjectID: 1}).ReadAll(s, owner, "", 1, 50)
	require.NoError(t, err)
	ws := result.([]*Webhook)
	require.Len(t, ws, 1)
	assert.Equal(t, int64(1), ws[0].ID)
	assert.Nil(t, ws[0].CreatedBy)
	assert.Equal(t, int64(1), ws[0].Owner.ID)
}

func TestDeleteUser_RevokesSessions(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	events.ClearDispatchedEvents()

	u, err := user.GetUserByID(s, 1)
	require.NoError(t, err)
	require.NoError(t, DeleteUser(s, u))
	assert.Zero(t, events.CountDispatchedEvents((&SessionsRevokedEvent{}).Name()))
	require.NoError(t, s.Commit())
	events.DispatchPending(context.Background(), s)

	db.AssertMissing(t, "sessions", map[string]interface{}{"user_id": 1})
	revoked := events.GetDispatchedEvents((&SessionsRevokedEvent{}).Name())
	require.Len(t, revoked, 1)
	require.Equal(t, &SessionsRevokedEvent{UserID: 1}, revoked[0])
}

func TestDeleteUser_RemovesReactions(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	notifications.Fake()
	t.Cleanup(notifications.Unfake)

	db.AssertExists(t, "reactions", map[string]interface{}{"user_id": 1}, false)

	u, err := user.GetUserByID(s, 1)
	require.NoError(t, err)
	require.NoError(t, DeleteUser(s, u))
	require.NoError(t, s.Commit())

	db.AssertMissing(t, "reactions", map[string]interface{}{"user_id": 1})
}

func TestDeleteUser_RemovesTimeEntriesWithoutContainer(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	notifications.Fake()
	t.Cleanup(notifications.Unfake)

	start := time.Date(2018, 12, 1, 10, 0, 0, 0, time.UTC)
	own := &TimeEntry{
		UserID:    1,
		StartTime: start,
	}
	ownInProject := &TimeEntry{
		UserID:    1,
		ProjectID: 3,
		StartTime: start,
	}
	ownOnForeignTask := &TimeEntry{
		UserID:    1,
		TaskID:    32,
		StartTime: start,
	}
	other := &TimeEntry{
		UserID:    3,
		StartTime: start,
	}
	_, err := s.Insert(own, ownInProject, ownOnForeignTask, other)
	require.NoError(t, err)

	u, err := user.GetUserByID(s, 1)
	require.NoError(t, err)
	require.NoError(t, DeleteUser(s, u))
	require.NoError(t, s.Commit())

	db.AssertMissing(t, "time_entries", map[string]interface{}{"id": own.ID})
	db.AssertExists(t, "time_entries", map[string]interface{}{"id": ownInProject.ID}, false)
	db.AssertExists(t, "time_entries", map[string]interface{}{"id": ownOnForeignTask.ID}, false)
	db.AssertExists(t, "time_entries", map[string]interface{}{"id": other.ID}, false)
}

func TestDeleteUser_PromotesTheStrongestShare(t *testing.T) {
	tests := []struct {
		name      string
		users     []Permission
		teams     []Permission
		wantUsers []Permission
		wantTeams []Permission
		wantOwner int64
	}{
		{
			name:      "an admin is enough",
			users:     []Permission{PermissionRead, PermissionAdmin},
			wantUsers: []Permission{PermissionRead, PermissionAdmin},
			wantOwner: 6,
		},
		{
			name:      "first writer becomes admin",
			users:     []Permission{PermissionRead, PermissionWrite, PermissionWrite},
			wantUsers: []Permission{PermissionRead, PermissionAdmin, PermissionWrite},
			wantOwner: 6,
		},
		{
			name:      "first reader becomes admin and owner",
			users:     []Permission{PermissionRead, PermissionRead},
			wantUsers: []Permission{PermissionAdmin, PermissionRead},
			wantOwner: 1,
		},
		{
			name:      "an admin team is enough",
			teams:     []Permission{PermissionRead, PermissionAdmin},
			wantTeams: []Permission{PermissionRead, PermissionAdmin},
			wantOwner: 6,
		},
		{
			name:      "first writing team becomes admin",
			teams:     []Permission{PermissionRead, PermissionWrite, PermissionWrite},
			wantTeams: []Permission{PermissionRead, PermissionAdmin, PermissionWrite},
			wantOwner: 6,
		},
		{
			name:      "first reading team becomes admin",
			teams:     []Permission{PermissionRead, PermissionRead},
			wantTeams: []Permission{PermissionAdmin, PermissionRead},
			wantOwner: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			notifications.Fake()
			t.Cleanup(notifications.Unfake)

			project := &Project{Title: "owned by user6", OwnerID: 6}
			insertTestProject(t, s, project)
			for i, permission := range tt.users {
				_, err := s.Insert(&ProjectUser{ProjectID: project.ID, UserID: int64(i + 1), Permission: permission})
				require.NoError(t, err)
			}
			for i, permission := range tt.teams {
				_, err := s.Insert(&TeamProject{ProjectID: project.ID, TeamID: int64(i + 1), Permission: permission})
				require.NoError(t, err)
			}

			require.NoError(t, DeleteUser(s, &user.User{ID: 6}))

			remaining, err := GetProjectSimpleByID(s, project.ID)
			require.NoError(t, err)
			assert.Equal(t, tt.wantOwner, remaining.OwnerID)
			var users, teams []Permission
			require.NoError(t, s.Table("users_projects").Where("project_id = ?", project.ID).OrderBy("user_id").Cols("permission").Find(&users))
			require.NoError(t, s.Table("team_projects").Where("project_id = ?", project.ID).OrderBy("team_id").Cols("permission").Find(&teams))
			assert.Equal(t, tt.wantUsers, users)
			assert.Equal(t, tt.wantTeams, teams)
		})
	}
}

// GHSA-hq66-9qg8-jwqg
func TestDeleteUser_DoesNotPromoteSharesOnProjectsNotOwned(t *testing.T) {
	t.Run("user share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		project := &Project{Title: "owned by user1", OwnerID: 1}
		insertTestProject(t, s, project)
		_, err := s.Insert(&ProjectUser{ProjectID: project.ID, UserID: 4, Permission: PermissionRead})
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 4}))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "projects", map[string]interface{}{"id": project.ID, "owner_id": 1}, false)
		db.AssertMissing(t, "users_projects", map[string]interface{}{"user_id": 4})
	})
	t.Run("team share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		project := &Project{Title: "owned by user1", OwnerID: 1}
		insertTestProject(t, s, project)
		_, err := s.Insert(&TeamProject{ProjectID: project.ID, TeamID: 9, Permission: PermissionRead})
		require.NoError(t, err)
		_, err = s.Insert(&TeamMember{TeamID: 9, UserID: 4})
		require.NoError(t, err)

		require.NoError(t, DeleteUser(s, &user.User{ID: 4}))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "projects", map[string]interface{}{"id": project.ID, "owner_id": 1}, false)
		db.AssertExists(t, "team_projects", map[string]interface{}{"project_id": project.ID, "team_id": 9, "permission": PermissionRead}, false)
	})
}

// GHSA-7gmh-4fw6-8xc5
func TestDeleteUser_RemovesExportAndAvatarFiles(t *testing.T) {
	setup := func(t *testing.T) (s *xorm.Session, avatar *files.File) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		notifications.Fake()
		t.Cleanup(notifications.Unfake)

		s = db.NewSession()
		t.Cleanup(func() {
			events.CleanupPending(s)
			_ = s.Close()
		})
		avatar, err := files.CreateWithSession(s, bytes.NewReader([]byte("avatar")), "avatar.png", 6, &user.User{ID: 4})
		require.NoError(t, err)
		_, err = s.ID(4).Cols("export_file_id", "avatar_file_id").Update(&user.User{ExportFileID: 1, AvatarFileID: avatar.ID})
		require.NoError(t, err)
		return s, avatar
	}

	t.Run("removes both", func(t *testing.T) {
		s, avatar := setup(t)

		require.NoError(t, DeleteUser(s, &user.User{ID: 4}))
		assertBlobExists(t, 1)
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		db.AssertMissing(t, "files", map[string]interface{}{"id": 1})
		db.AssertMissing(t, "files", map[string]interface{}{"id": avatar.ID})
		assertBlobMissing(t, 1)
		assertBlobMissing(t, avatar.ID)
	})
	t.Run("keeps the shared default avatar", func(t *testing.T) {
		s, avatar := setup(t)
		config.DefaultSettingsAvatarFileID.Set(avatar.ID)
		t.Cleanup(func() { config.DefaultSettingsAvatarFileID.Set(0) })

		require.NoError(t, DeleteUser(s, &user.User{ID: 4}))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		db.AssertExists(t, "files", map[string]interface{}{"id": avatar.ID}, false)
		_, err := files.FileStat(avatar)
		require.NoError(t, err)
	})
	t.Run("keeps files when the deletion rolls back", func(t *testing.T) {
		s, _ := setup(t)

		require.NoError(t, DeleteUser(s, &user.User{ID: 4}))
		require.NoError(t, s.Rollback())
		events.CleanupPending(s)

		db.AssertExists(t, "files", map[string]interface{}{"id": 1}, false)
		assertBlobExists(t, 1)
	})
}

func assertBlobExists(t *testing.T, fileID int64) {
	t.Helper()
	_, err := files.FileStat(&files.File{ID: fileID})
	require.NoError(t, err)
}
