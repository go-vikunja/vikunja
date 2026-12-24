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
	"maps"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func projectAccessChanges(t *testing.T, s *xorm.Session, change func() error) []*ProjectAccessChangedEvent {
	t.Helper()
	events.CleanupPending(s)
	events.ClearDispatchedEvents()

	require.NoError(t, change())
	require.Empty(t, events.GetDispatchedEvents((&ProjectAccessChangedEvent{}).Name()), "dispatched before the commit")
	require.NoError(t, s.Commit())
	events.DispatchPending(context.Background(), s)

	changes := []*ProjectAccessChangedEvent{}
	for _, e := range events.GetDispatchedEvents((&ProjectAccessChangedEvent{}).Name()) {
		changes = append(changes, e.(*ProjectAccessChangedEvent))
	}
	return changes
}

func assertProjectAccessChanged(t *testing.T, s *xorm.Session, userIDs, projectIDs []int64, change func() error) {
	t.Helper()
	assert.Equal(t, accessChangedFor(userIDs, projectIDs), projectAccessChanges(t, s, change))
}

func accessChangedFor(userIDs, projectIDs []int64) []*ProjectAccessChangedEvent {
	return accessChanged(&ProjectAccessChange{
		UserIDs:    userIDs,
		ProjectIDs: projectIDs,
	})
}

func accessChanged(changes ...*ProjectAccessChange) []*ProjectAccessChangedEvent {
	return []*ProjectAccessChangedEvent{
		{
			Changes: changes,
		},
	}
}

func (f *accessLossFixture) subtree() []int64 {
	return []int64{
		f.parent.ID,
		f.child.ID,
	}
}

func newFixtureSession(t *testing.T) *xorm.Session {
	t.Helper()
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	t.Cleanup(func() { s.Close() })
	return s
}

func TestProjectAccessChanged_Lost(t *testing.T) {
	t.Run("user share removed", func(t *testing.T) {
		f := setupAccessLoss(t)
		f.shareDirectly(t, PermissionRead)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, f.subtree(), func() error {
			return (&ProjectUser{
				ProjectID: f.parent.ID,
				Username:  f.member.Username,
			}).Delete(f.s, f.owner)
		})
	})
	t.Run("user share removed while a team still grants access", func(t *testing.T) {
		f := setupAccessLoss(t)
		f.shareDirectly(t, PermissionAdmin)
		f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, f.subtree(), func() error {
			return (&ProjectUser{
				ProjectID: f.parent.ID,
				Username:  f.member.Username,
			}).Delete(f.s, f.owner)
		})
	})
	t.Run("team share removed", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{f.owner.ID, f.member.ID}, f.subtree(), func() error {
			return (&TeamProject{
				TeamID:    team.ID,
				ProjectID: f.parent.ID,
			}).Delete(f.s, f.owner)
		})
	})
	t.Run("team member removed", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, f.subtree(), func() error {
			return (&TeamMember{
				TeamID:   team.ID,
				Username: f.member.Username,
			}).Delete(f.s, f.owner)
		})
	})
	t.Run("team member removed by the external team sync", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, f.subtree(), func() error {
			return removeUserFromTeamsByIDs(f.s, f.member, []int64{team.ID})
		})
	})
	t.Run("team deleted", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{f.owner.ID, f.member.ID}, f.subtree(), func() error {
			return team.Delete(f.s, f.owner)
		})
	})
	t.Run("skips trashed descendants", func(t *testing.T) {
		f := setupAccessLoss(t)
		f.shareDirectly(t, PermissionRead)
		require.NoError(t, f.child.Delete(f.s, f.owner))

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, []int64{f.parent.ID}, func() error {
			return (&ProjectUser{
				ProjectID: f.parent.ID,
				Username:  f.member.Username,
			}).Delete(f.s, f.owner)
		})
	})
	t.Run("owner changed", func(t *testing.T) {
		f := setupAccessLoss(t)

		assertProjectAccessChanged(t, f.s, []int64{f.owner.ID, f.member.ID}, f.subtree(), func() error {
			_, err := ReassignProjectOwner(f.s, f.owner, f.parent.ID, f.member.ID)
			return err
		})
	})
	t.Run("owner kept", func(t *testing.T) {
		f := setupAccessLoss(t)

		assert.Empty(t, projectAccessChanges(t, f.s, func() error {
			_, err := ReassignProjectOwner(f.s, f.owner, f.parent.ID, f.owner.ID)
			return err
		}))
	})
	t.Run("rollback", func(t *testing.T) {
		f := setupAccessLoss(t)
		f.shareDirectly(t, PermissionRead)
		events.ClearDispatchedEvents()

		require.NoError(t, (&ProjectUser{
			ProjectID: f.parent.ID,
			Username:  f.member.Username,
		}).Delete(f.s, f.owner))
		require.NoError(t, f.s.Rollback())
		events.CleanupPending(f.s)
		events.DispatchPending(context.Background(), f.s)

		assert.Zero(t, events.CountDispatchedEvents((&ProjectAccessChangedEvent{}).Name()))
	})
}

func TestProjectAccessChanged_Moved(t *testing.T) {
	u6 := &user.User{ID: 6}
	move := func(s *xorm.Session, projectID, parentID int64) func() error {
		return func() error {
			return (&Project{
				ID:              projectID,
				Title:           "moved",
				ParentProjectID: &parentID,
			}).Update(s, u6)
		}
	}
	// 27 -> 12 -> 25 -> 26: user 1 reads 27, user 15 only 26.
	subtree := []int64{
		12,
		25,
		26,
	}
	subProjectReader := &ProjectAccessChange{
		UserIDs:    []int64{15},
		ProjectIDs: []int64{26},
	}

	t.Run("readers who lose inherited access", func(t *testing.T) {
		s := newFixtureSession(t)
		assert.Equal(t, accessChanged(
			&ProjectAccessChange{
				UserIDs:    []int64{1, 6},
				ProjectIDs: subtree,
			},
			subProjectReader,
		), projectAccessChanges(t, s, move(s, 12, 0)))
	})
	t.Run("readers of the old and the new parent", func(t *testing.T) {
		s := newFixtureSession(t)
		// Through 29: users 1, 11, 12 and 13 directly, 8, 9 and 10 by team.
		assert.Equal(t, accessChanged(
			&ProjectAccessChange{
				UserIDs:    []int64{1, 6, 8, 9, 10, 11, 12, 13},
				ProjectIDs: subtree,
			},
			subProjectReader,
		), projectAccessChanges(t, s, move(s, 12, 29)))
	})
	t.Run("sub-project reader who gains the parent", func(t *testing.T) {
		s := newFixtureSession(t)
		_, err := s.Insert(&ProjectUser{
			ProjectID: 29,
			UserID:    15,
		})
		require.NoError(t, err)
		assertProjectAccessChanged(t, s, []int64{1, 6, 8, 9, 10, 11, 12, 13, 15}, subtree, move(s, 12, 29))
	})
	t.Run("plain edit", func(t *testing.T) {
		s := newFixtureSession(t)
		assert.Empty(t, projectAccessChanges(t, s, move(s, 12, 27)))
	})
}

func TestProjectAccessChanged_Shared(t *testing.T) {
	t.Run("user share added", func(t *testing.T) {
		f := setupAccessLoss(t)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, f.subtree(), func() error {
			return (&ProjectUser{
				ProjectID: f.parent.ID,
				Username:  f.member.Username,
			}).Create(f.s, f.owner)
		})
	})
	t.Run("user share permission changed", func(t *testing.T) {
		f := setupAccessLoss(t)
		f.shareDirectly(t, PermissionRead)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, f.subtree(), func() error {
			return (&ProjectUser{
				ProjectID:  f.parent.ID,
				Username:   f.member.Username,
				Permission: PermissionWrite,
			}).Update(f.s, f.owner)
		})
	})
	t.Run("permission of a missing user share changed", func(t *testing.T) {
		f := setupAccessLoss(t)

		assert.Empty(t, projectAccessChanges(t, f.s, func() error {
			return (&ProjectUser{
				ProjectID:  f.parent.ID,
				Username:   f.member.Username,
				Permission: PermissionWrite,
			}).Update(f.s, f.owner)
		}))
	})
	t.Run("team share added", func(t *testing.T) {
		s := newFixtureSession(t)
		// Team 14 has users 10 and 11.
		assertProjectAccessChanged(t, s, []int64{10, 11}, []int64{12, 25, 26, 27}, func() error {
			return (&TeamProject{
				TeamID:    14,
				ProjectID: 27,
			}).Create(s, &user.User{ID: 6})
		})
	})
	t.Run("team share permission changed", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{f.owner.ID, f.member.ID}, f.subtree(), func() error {
			return (&TeamProject{
				TeamID:     team.ID,
				ProjectID:  f.parent.ID,
				Permission: PermissionRead,
			}).Update(f.s, f.owner)
		})
	})
}

func TestProjectAccessChanged_TeamJoined(t *testing.T) {
	t.Run("member added", func(t *testing.T) {
		f := setupAccessLoss(t)
		team := f.shareViaTeam(t)

		assertProjectAccessChanged(t, f.s, []int64{3}, f.subtree(), func() error {
			return (&TeamMember{
				TeamID:   team.ID,
				Username: "user3",
			}).Create(f.s, f.owner)
		})
	})
	t.Run("member added by the external team sync", func(t *testing.T) {
		f := setupAccessLoss(t)
		teams := []*Team{}
		for _, share := range []struct {
			externalID string
			projectID  int64
		}{
			{
				externalID: "access-changed-parent",
				projectID:  f.parent.ID,
			},
			{
				externalID: "access-changed-other",
				projectID:  1,
			},
		} {
			team := &Team{
				Name:       share.externalID,
				ExternalID: share.externalID,
				Issuer:     "https://access-changed.issuer",
			}
			_, err := f.s.Insert(team)
			require.NoError(t, err)
			_, err = f.s.Insert(&TeamProject{
				TeamID:    team.ID,
				ProjectID: share.projectID,
			})
			require.NoError(t, err)
			teams = append(teams, team)
		}

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, append([]int64{1}, f.subtree()...), func() error {
			return SyncExternalTeamsForUser(f.s, f.member, teams, "https://access-changed.issuer", "OIDC")
		})
	})
	t.Run("team created", func(t *testing.T) {
		s := newFixtureSession(t)
		assert.Empty(t, projectAccessChanges(t, s, func() error {
			return (&Team{Name: "no projects yet"}).Create(s, &user.User{
				ID:       1,
				Username: "user1",
			})
		}))
	})
}

func TestProjectAccessChanged_Trash(t *testing.T) {
	u6 := &user.User{ID: 6}
	// 27 -> 12 -> 25 -> 26: user 1 reads 27, user 15 only 26.
	subtree := []int64{
		12,
		25,
		26,
	}
	subProjectReader := &ProjectAccessChange{
		UserIDs:    []int64{15},
		ProjectIDs: []int64{26},
	}
	trash := func(s *xorm.Session, projectID int64) func() error {
		return func() error {
			return (&Project{ID: projectID}).Delete(s, u6)
		}
	}
	restore := func(s *xorm.Session, projectID int64) func() error {
		return func() error {
			project := &Project{ID: projectID}
			if _, err := project.CanRestore(s, u6); err != nil {
				return err
			}
			return project.Restore(s, u6)
		}
	}

	t.Run("trashed with sub-projects", func(t *testing.T) {
		s := newFixtureSession(t)
		assert.Equal(t, accessChanged(
			&ProjectAccessChange{
				UserIDs:    []int64{1, 6},
				ProjectIDs: subtree,
			},
			subProjectReader,
		), projectAccessChanges(t, s, trash(s, 12)))
	})
	t.Run("trashed after a sub-project", func(t *testing.T) {
		s := newFixtureSession(t)
		require.NoError(t, trash(s, 26)())
		assertProjectAccessChanged(t, s, []int64{1, 6}, []int64{12, 25}, trash(s, 12))
	})
	t.Run("restored with sub-projects", func(t *testing.T) {
		s := newFixtureSession(t)
		require.NoError(t, trash(s, 12)())
		assert.Equal(t, accessChanged(
			&ProjectAccessChange{
				UserIDs:    []int64{1, 6},
				ProjectIDs: subtree,
			},
			subProjectReader,
		), projectAccessChanges(t, s, restore(s, 12)))
	})
	t.Run("ignores grants outside the permission enum", func(t *testing.T) {
		s := newFixtureSession(t)
		_, err := s.Where("project_id = ? AND user_id = ?", 27, 1).
			Cols("permission").
			Update(&ProjectUser{Permission: 9})
		require.NoError(t, err)
		_, err = s.Insert(&TeamProject{
			TeamID:     14,
			ProjectID:  27,
			Permission: 9,
		})
		require.NoError(t, err)

		assert.Equal(t, accessChanged(
			&ProjectAccessChange{
				UserIDs:    []int64{6},
				ProjectIDs: subtree,
			},
			subProjectReader,
		), projectAccessChanges(t, s, trash(s, 12)))
	})
	t.Run("includes instance admins", func(t *testing.T) {
		license.SetForTests([]license.Feature{license.FeatureAdminPanel})
		t.Cleanup(license.ResetForTests)
		s := newFixtureSession(t)
		_, err := s.ID(7).Cols("is_admin").Update(&user.User{IsAdmin: true})
		require.NoError(t, err)

		assert.Equal(t, accessChanged(
			&ProjectAccessChange{
				UserIDs:    []int64{1, 6, 7},
				ProjectIDs: subtree,
			},
			subProjectReader,
		), projectAccessChanges(t, s, trash(s, 12)))
	})
	t.Run("purged from the trash", func(t *testing.T) {
		s := newFixtureSession(t)
		require.NoError(t, trash(s, 12)())
		assert.Empty(t, projectAccessChanges(t, s, func() error {
			project, err := getTrashedProject(s, 12)
			if err != nil {
				return err
			}
			return project.DeletePermanently(s, u6)
		}))
	})
	t.Run("rollback", func(t *testing.T) {
		s := newFixtureSession(t)
		events.ClearDispatchedEvents()
		require.NoError(t, trash(s, 12)())
		require.NoError(t, s.Rollback())
		events.CleanupPending(s)
		events.DispatchPending(context.Background(), s)

		assert.Zero(t, events.CountDispatchedEvents((&ProjectAccessChangedEvent{}).Name()))
	})
}

func TestProjectAccessChanged_Created(t *testing.T) {
	t.Run("below a shared parent", func(t *testing.T) {
		s := newFixtureSession(t)
		parentID := int64(27)
		project := &Project{
			Title:           "below a shared parent",
			ParentProjectID: &parentID,
		}
		changes := projectAccessChanges(t, s, func() error {
			return project.Create(s, &user.User{ID: 6})
		})
		assert.Equal(t, accessChangedFor([]int64{1, 6}, []int64{project.ID}), changes)
	})
	t.Run("private", func(t *testing.T) {
		s := newFixtureSession(t)
		assert.Empty(t, projectAccessChanges(t, s, func() error {
			return (&Project{Title: "private"}).Create(s, &user.User{ID: 6})
		}))
	})
	t.Run("by a bot for its owner", func(t *testing.T) {
		s := newFixtureSession(t)
		project := &Project{Title: "by a bot"}
		changes := projectAccessChanges(t, s, func() error {
			return project.Create(s, &user.User{
				ID:         23,
				Username:   "bot-owner-a-assistant",
				BotOwnerID: 21,
			})
		})
		assert.Equal(t, accessChangedFor([]int64{21, 23}, []int64{project.ID}), changes)
	})
	t.Run("duplicated with its shares", func(t *testing.T) {
		f := setupAccessLoss(t)
		f.shareDirectly(t, PermissionRead)
		duplicate := &ProjectDuplicate{
			ProjectID:       f.parent.ID,
			DuplicateShares: true,
		}
		changes := projectAccessChanges(t, f.s, func() error {
			if _, err := duplicate.CanCreate(f.s, f.owner); err != nil {
				return err
			}
			return duplicate.Create(f.s, f.owner)
		})
		assert.Equal(t, accessChangedFor([]int64{f.owner.ID, f.member.ID}, []int64{duplicate.Project.ID}), changes)
	})
}

func TestProjectAccessChanged_UserDeleted(t *testing.T) {
	notifications.Fake()
	t.Cleanup(notifications.Unfake)

	t.Run("shared sub-project is purged with its parent", func(t *testing.T) {
		f := setupAccessLoss(t)
		// User 7 owns nothing but this tree and project 18.
		_, err := f.s.In("id", f.subtree()).Cols("owner_id").Update(&Project{OwnerID: 7})
		require.NoError(t, err)
		_, err = f.s.Insert(&ProjectUser{
			ProjectID: f.child.ID,
			UserID:    f.member.ID,
		})
		require.NoError(t, err)
		_, err = f.s.ID(19).Cols("owner_id").Update(&Project{OwnerID: 6})
		require.NoError(t, err)

		assertProjectAccessChanged(t, f.s, []int64{f.member.ID}, []int64{f.child.ID}, func() error {
			return DeleteUser(f.s, &user.User{ID: 7})
		})
		_, err = GetProjectSimpleByID(f.s, f.child.ID)
		require.Error(t, err)
	})
	t.Run("nobody else could read their projects", func(t *testing.T) {
		s := newFixtureSession(t)
		_, err := s.ID(19).Cols("owner_id").Update(&Project{OwnerID: 6})
		require.NoError(t, err)

		assert.Empty(t, projectAccessChanges(t, s, func() error {
			return DeleteUser(s, &user.User{ID: 7})
		}))
	})
}

func TestProjectAccessChanged_Internal(t *testing.T) {
	webhookEvents := maps.Clone(availableWebhookEvents)
	userDirectedEvents := maps.Clone(userDirectedWebhookEvents)
	config.AuditEnabled.Set(true)
	t.Cleanup(func() {
		availableWebhookEvents = webhookEvents
		userDirectedWebhookEvents = userDirectedEvents
		config.AuditEnabled.Set(false)
	})
	RegisterListeners()
	name := (&ProjectAccessChangedEvent{}).Name()

	require.Contains(t, GetAvailableWebhookEvents(), (&ProjectSharedWithUserEvent{}).Name())
	assert.NotContains(t, GetAvailableWebhookEvents(), name)
	assert.Empty(t, events.ListenersFor(name))

	s := newFixtureSession(t)
	err := (&Webhook{
		TargetURL: "https://example.com/access-changed",
		Events:    []string{name},
		ProjectID: 1,
	}).Create(s, &user.User{ID: 1})
	var invalid ValidationHTTPError
	require.ErrorAs(t, err, &invalid)
	assert.Equal(t, []string{"events"}, invalid.InvalidFields)
}
