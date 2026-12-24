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
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestProject_CreateOrUpdate(t *testing.T) {
	usr := &user.User{
		ID:       1,
		Username: "user1",
		Email:    "user1@example.com",
	}

	t.Run("create", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:       "test",
				Description: "Lorem Ipsum",
			}
			err := project.Create(s, usr)
			require.NoError(t, err)
			err = s.Commit()
			require.NoError(t, err)
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":                project.ID,
				"title":             project.Title,
				"description":       project.Description,
				"parent_project_id": nil,
			}, false)
			db.AssertExists(t, "project_views", map[string]interface{}{
				"project_id": project.ID,
				"view_kind":  ProjectViewKindList,
			}, false)
			db.AssertExists(t, "project_views", map[string]interface{}{
				"project_id": project.ID,
				"view_kind":  ProjectViewKindGantt,
			}, false)
			db.AssertExists(t, "project_views", map[string]interface{}{
				"project_id": project.ID,
				"view_kind":  ProjectViewKindTable,
			}, false)
			db.AssertExists(t, "project_views", map[string]interface{}{
				"project_id":                project.ID,
				"view_kind":                 ProjectViewKindKanban,
				"bucket_configuration_mode": BucketConfigurationModeManual,
			}, false)

			kanbanView := &ProjectView{}
			_, err = s.Where("project_id = ? AND view_kind = ?", project.ID, ProjectViewKindKanban).Get(kanbanView)
			require.NoError(t, err)
			db.AssertExists(t, "buckets", map[string]interface{}{
				"project_view_id": kanbanView.ID,
			}, false)
		})
		t.Run("background cannot be set", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:              "with background",
				BackgroundFileID:   1,
				BackgroundBlurHash: "LEHV6nWB2yk8pyo0adR*.7kCMdnj",
			}
			require.NoError(t, project.Create(s, usr))
			require.NoError(t, s.Commit())
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":                   project.ID,
				"background_file_id":   0,
				"background_blur_hash": "",
			}, false)
		})
		t.Run("pseudo parent project id is rejected", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:           "pseudo parent create",
				ParentProjectID: Ptr(int64(-1)),
			}
			err := project.Create(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectCannotBelongToAPseudoParentProject(err))
			db.AssertMissing(t, "projects", map[string]interface{}{"title": "pseudo parent create"})
		})
		t.Run("bot project owned by bot owner", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			bot := &user.User{ID: 23, Username: "bot-owner-a-assistant", BotOwnerID: 21}
			project := Project{Title: "bot-created"}
			err := project.Create(s, bot)
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			// The bot's owner should own the project.
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":       project.ID,
				"owner_id": 21,
			}, false)
			// The bot should retain access via a share.
			db.AssertExists(t, "users_projects", map[string]interface{}{
				"user_id":    23,
				"project_id": project.ID,
				"permission": PermissionAdmin,
			}, false)
		})
		t.Run("bot identifier collides with a project only its owner can access", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			// Drop the bot's share so project 44 is reachable by owner 21 alone.
			_, err := s.Table("users_projects").Where("user_id = ? AND project_id = ?", 23, 44).Delete()
			require.NoError(t, err)
			_, err = s.Table("projects").Where("id = ?", 44).Update(map[string]any{"identifier": "BOTOWN"})
			require.NoError(t, err)

			bot := &user.User{ID: 23, Username: "bot-owner-a-assistant", BotOwnerID: 21}
			project := Project{Title: "bot-collision", Identifier: "BOTOWN"}
			err = project.Create(s, bot)
			require.Error(t, err)
			assert.True(t, IsErrProjectIdentifierIsNotUnique(err))
		})
		t.Run("kanban view creates To-Do, doing, done buckets", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:       "test kanban buckets",
				Description: "Lorem Ipsum",
			}
			err := project.Create(s, usr)
			require.NoError(t, err)
			err = s.Commit()
			require.NoError(t, err)

			// Get the kanban view
			kanbanView := &ProjectView{}
			_, err = s.Where("project_id = ? AND view_kind = ?", project.ID, ProjectViewKindKanban).Get(kanbanView)
			require.NoError(t, err)

			// Check that three buckets were created
			var bucketCount int64
			bucketCount, err = s.Where("project_view_id = ?", kanbanView.ID).Count(&Bucket{})
			require.NoError(t, err)
			assert.Equal(t, int64(3), bucketCount, "Should have created three buckets")

			// Check that the buckets are named correctly
			var buckets []*Bucket
			err = s.Where("project_view_id = ?", kanbanView.ID).OrderBy("position ASC").Find(&buckets)
			require.NoError(t, err)
			require.Len(t, buckets, 3, "Should have three buckets")
			assert.Equal(t, "To-Do", buckets[0].Title)
			assert.Equal(t, "Doing", buckets[1].Title)
			assert.Equal(t, "Done", buckets[2].Title)

			// Check that Backlog is the default bucket
			assert.Equal(t, buckets[0].ID, kanbanView.DefaultBucketID, "To-Do should be the default bucket")

			// Check that Done is the done bucket
			assert.Equal(t, buckets[2].ID, kanbanView.DoneBucketID, "Done should be the done bucket")
		})
		t.Run("nonexistent parent", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:           "test",
				Description:     "Lorem Ipsum",
				ParentProjectID: Ptr(int64(999999)),
			}
			err := project.Create(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectDoesNotExist(err))
		})
		t.Run("leftover id of an archived project", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:    22,
				Title: "test",
			}
			require.NoError(t, project.Create(s, usr))
			assert.NotEqual(t, int64(22), project.ID)
		})
		t.Run("archived parent with a leftover id", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:              1,
				Title:           "test",
				ParentProjectID: Ptr(int64(22)),
			}
			err := project.Create(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectIsArchived(err))
		})
		t.Run("nonexistent owner", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			usr := &user.User{ID: 9482385}
			project := Project{
				Title:       "test",
				Description: "Lorem Ipsum",
			}
			err := project.Create(s, usr)
			require.Error(t, err)
			assert.True(t, user.IsErrUserDoesNotExist(err))
		})
		t.Run("identifier of an own project", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:       "test",
				Description: "Lorem Ipsum",
				Identifier:  "test1",
			}
			err := project.Create(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectIdentifierIsNotUnique(err))
		})
		t.Run("identifier of a shared project", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			// Project 3 belongs to user 3 and is shared read-only with user 1
			project := Project{
				Title:      "test",
				Identifier: "test3",
			}
			err := project.Create(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectIdentifierIsNotUnique(err))
		})
		t.Run("identifier of a project the user cannot access", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:      "test",
				Identifier: "test2",
			}
			require.NoError(t, project.Create(s, usr))
			require.NoError(t, s.Commit())
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":         project.ID,
				"identifier": "TEST2",
			}, false)
		})
		t.Run("non ascii characters", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				Title:       "приффки фсем",
				Description: "Lorem Ipsum",
			}
			err := project.Create(s, usr)
			require.NoError(t, err)
			err = s.Commit()
			require.NoError(t, err)
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":          project.ID,
				"title":       project.Title,
				"description": project.Description,
			}, false)
		})
	})

	t.Run("update", func(t *testing.T) {
		t.Run("normal", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:          1,
				Title:       "test",
				Description: "Lorem Ipsum",
			}
			project.Description = "Lorem Ipsum dolor sit amet."
			err := project.Update(s, usr)
			require.NoError(t, err)
			err = s.Commit()
			require.NoError(t, err)
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":          project.ID,
				"title":       project.Title,
				"description": project.Description,
			}, false)
		})
		t.Run("tiny position respreads the writable siblings including the project itself", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{
				ID:       1,
				Title:    "Test1",
				Position: 0.00001,
			}
			err := project.Update(s, usr)
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			assert.Greater(t, project.Position, 0.1)
			// 7: write via team, 10: write via user, 11: admin via user. Fixture positions equal their ids.
			for _, id := range []int64{7, 10, 11} {
				sibling, err := GetProjectSimpleByID(s, id)
				require.NoError(t, err)
				assert.NotEqual(t, float64(id), sibling.Position, "project %d was not respread", id)
				assert.Greater(t, sibling.Position, project.Position)
			}
		})
		t.Run("tiny position respreads a project an instance admin has no grant on", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			license.SetForTests([]license.Feature{license.FeatureAdminPanel})
			defer license.ResetForTests()
			s := db.NewSession()
			defer s.Close()

			_, err := s.ID(int64(2)).Cols("is_admin").Update(&user.User{IsAdmin: true})
			require.NoError(t, err)
			admin := &user.User{ID: 2, IsAdmin: true}

			project := Project{
				ID:       1,
				Title:    "Test1",
				Position: 0.00001,
			}
			require.NoError(t, project.Update(s, admin))
			require.NoError(t, s.Commit())

			assert.Greater(t, project.Position, 0.1)
		})
		t.Run("tiny position leaves projects the user cannot write untouched", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{
				ID:       1,
				Title:    "Test1",
				Position: 0.00001,
			}
			require.NoError(t, project.Update(s, usr))
			require.NoError(t, s.Commit())

			for id, position := range map[int64]float64{
				2: 2, // other user's, no access
				3: 1, // read-only via user and team share
				6: 6, // read-only via team share
				9: 9, // read-only via user share
			} {
				db.AssertExists(t, "projects", map[string]interface{}{"id": id, "position": position}, false)
			}
		})
		t.Run("nonexistent", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:    99999999,
				Title: "test",
			}
			err := project.Update(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectDoesNotExist(err))
		})
		t.Run("identifier of another accessible project", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:         1,
				Title:      "Test1",
				Identifier: "test3",
			}
			err := project.Update(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectIdentifierIsNotUnique(err))
		})
		t.Run("identifier of a project the user cannot access", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:         1,
				Title:      "Test1",
				Identifier: "test2",
			}
			require.NoError(t, project.Update(s, usr))
			require.NoError(t, s.Commit())
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":         1,
				"identifier": "TEST2",
			}, false)
		})
		t.Run("identifier only the owner can see elsewhere", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			// User 1 is admin on project 11; its owner (user 6) also owns project 41, which user 1 cannot see
			_, err := GetProjectSimpleByIdentifier(s, usr, "HIER1")
			require.True(t, IsErrProjectDoesNotExist(err))

			project := Project{
				ID:         11,
				Title:      "Test11",
				Identifier: "hier1",
			}
			err = project.Update(s, usr)
			require.Error(t, err)
			assert.True(t, IsErrProjectIdentifierIsNotUnique(err))
		})
		t.Run("unchanged identifier that already collides", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			// A later share can make two reachable projects collide; that must not lock the project
			_, err := s.Table("projects").Where("id = ?", 1).Update(map[string]any{"identifier": "TEST3"})
			require.NoError(t, err)

			project := Project{
				ID:         1,
				Title:      "renamed",
				Identifier: "TEST3",
			}
			require.NoError(t, project.Update(s, usr))
		})
		t.Run("change parent project", func(t *testing.T) {
			t.Run("own", func(t *testing.T) {
				usr := &user.User{
					ID:       6,
					Username: "user6",
					Email:    "user6@example.com",
				}

				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              6,
					Title:           "Test6",
					Description:     "Lorem Ipsum",
					ParentProjectID: Ptr(int64(7)), // from 6
				}
				can, err := project.CanUpdate(s, usr)
				require.NoError(t, err)
				assert.True(t, can)
				err = project.Update(s, usr)
				require.NoError(t, err)
				err = s.Commit()
				require.NoError(t, err)
				db.AssertExists(t, "projects", map[string]interface{}{
					"id":                project.ID,
					"title":             project.Title,
					"description":       project.Description,
					"parent_project_id": project.parentID(),
				}, false)
			})
			t.Run("others", func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              1,
					Title:           "Test1",
					Description:     "Lorem Ipsum",
					ParentProjectID: Ptr(int64(2)), // from 1
				}
				can, _ := project.CanUpdate(s, usr)
				assert.False(t, can) // project is not writeable by us
			})
			t.Run("pseudo project", func(t *testing.T) {
				usr := &user.User{
					ID:       6,
					Username: "user6",
					Email:    "user6@example.com",
				}

				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              6,
					Title:           "Test6",
					Description:     "Lorem Ipsum",
					ParentProjectID: Ptr(int64(-1)),
				}
				err := project.Update(s, usr)
				require.Error(t, err)
				assert.True(t, IsErrProjectCannotBelongToAPseudoParentProject(err))
			})
			t.Run("itself", func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              6,
					Title:           "Test6",
					ParentProjectID: Ptr(int64(6)),
				}
				err := project.Update(s, &user.User{ID: 6})
				require.Error(t, err)
				assert.True(t, IsErrProjectCannotBeChildOfItsOwn(err))
			})
			t.Run("own grandchild", func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				// 27 -> 12 -> 25
				project := Project{
					ID:              27,
					Title:           "Test27",
					ParentProjectID: Ptr(int64(25)),
				}
				err := project.Update(s, &user.User{ID: 6})
				require.Error(t, err)
				assert.True(t, IsErrProjectCannotHaveACyclicRelationship(err))
			})
			t.Run("attacker with direct Write on victim project cannot reparent it (GHSA-2vq4-854f-5c72)", func(t *testing.T) {
				// User 1 has direct Write on project 10 (owner=6) via
				// users_projects id=4 and owns root project 1. Pre-fix, a
				// reparent of 10 under 1 passed the CanWrite check and the
				// CTE then cascaded Admin on 10 via ownership of the new
				// parent.
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              10,
					Title:           "Test10",
					ParentProjectID: Ptr(int64(1)), // attacker-owned root
				}
				err := project.Update(s, usr)
				require.Error(t, err)
				assert.True(t, IsErrGenericForbidden(err))
			})
			t.Run("attacker with inherited Write cannot reparent child to attacker root (GHSA-2vq4-854f-5c72)", func(t *testing.T) {
				// User 1 has Write on project 10 and therefore inherits Write on its
				// child (project 43, added in the fixture above) via the CTE. User 1
				// owns project 1. Reparenting 43 under 1 must be rejected.
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              43,
					Title:           "Reparent Escalation Test Child",
					ParentProjectID: Ptr(int64(1)),
				}
				err := project.Update(s, usr)
				require.Error(t, err)
				assert.True(t, IsErrGenericForbidden(err))
			})
			t.Run("non-reparent update with Write still permitted (regression)", func(t *testing.T) {
				// User 1 has Write (not Admin) on project 43 via project 10;
				// a rename with parent unchanged must not trip the Admin gate.
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              43,
					Title:           "Reparent Escalation Test Child renamed",
					ParentProjectID: Ptr(int64(10)), // unchanged — no reparent intent
				}
				err := project.Update(s, usr)
				require.NoError(t, err)
			})
			t.Run("partial update with omitted parent keeps the parent (regression)", func(t *testing.T) {
				// A partial update (ParentProjectID nil) must not silently
				// detach project 43 from its parent 10.
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:    43,
					Title: "Reparent Escalation Test Child renamed again",
				}
				err := project.Update(s, usr)
				require.NoError(t, err)
				stored, err := GetProjectSimpleByID(s, 43)
				require.NoError(t, err)
				assert.Equal(t, int64(10), stored.parentID())
			})
			t.Run("attacker with Write cannot detach a child to root via parent_project_id=0 (GHSA-44v6-7fxq-vgf4)", func(t *testing.T) {
				// User 1 has Write (not Admin) on project 43 via project 10.
				// Sending an explicit parent_project_id=0 detaches the child to
				// the top level, which severs the inherited-permission chain and
				// must require Admin on the moved project.
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()
				project := Project{
					ID:              43,
					Title:           "Reparent Escalation Test Child",
					ParentProjectID: Ptr(int64(0)), // explicit detach-to-root
				}
				err := project.Update(s, usr)
				require.Error(t, err)
				assert.True(t, IsErrGenericForbidden(err))
			})
		})
		t.Run("archive default project of the same user", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:         4,
				IsArchived: true,
			}
			err := project.Update(s, &user.User{ID: 3})
			require.Error(t, err)
			assert.True(t, IsErrCannotArchiveDefaultProject(err))
		})
		t.Run("archive default project of another user", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()
			project := Project{
				ID:         4,
				IsArchived: true,
			}
			err := project.Update(s, &user.User{ID: 2})
			require.Error(t, err)
			assert.True(t, IsErrCannotArchiveDefaultProject(err))
		})
		t.Run("archive parent archives child", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			actingUser := &user.User{ID: 6}

			projectToArchive := Project{
				ID: 27,
			}

			// We need to load the project first to have its fields populated for the update
			can, err := projectToArchive.CanUpdate(s, actingUser)
			require.NoError(t, err, "Failed to read project 27 before archiving")
			assert.True(t, can)
			projectToArchive.IsArchived = true // Ensure IsArchived is set after reading

			err = projectToArchive.Update(s, actingUser)
			require.NoError(t, err, "Failed to archive project")
			err = s.Commit()
			require.NoError(t, err, "Failed to commit session after archiving project")

			db.AssertExists(t, "projects", map[string]interface{}{
				"id":          27,
				"is_archived": true,
			}, false)
			// Assert child project (ID 12) is also archived
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":          12,
				"is_archived": true,
			}, false)
		})
		t.Run("plain edit of parent keeps individually archived child archived", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			// 40 is archived individually under unarchived 3
			project := Project{ID: 3, Title: "Test3 renamed", IsArchived: false}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 40, "is_archived": true}, false)
		})
		t.Run("move under archived parent is rejected", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 1, ParentProjectID: Ptr(int64(22))}
			_, err := project.CanUpdate(s, &user.User{ID: 1})
			require.Error(t, err)
			assert.True(t, IsErrProjectIsArchived(err))

			err = UpdateProject(s, &Project{ID: 1, Title: "Test1", ParentProjectID: Ptr(int64(22))}, &user.User{ID: 1}, false)
			var e ErrParentProjectIsArchived
			require.ErrorAs(t, err, &e)
			assert.Equal(t, int64(22), e.ParentProjectID)
		})
		t.Run("move archived project to root keeps it archived", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 40, Title: "Test40", IsArchived: true, ParentProjectID: Ptr(int64(0))}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 40, "parent_project_id": nil, "is_archived": true}, false)
		})
		t.Run("unarchive child under archived parent is rejected", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 21, IsArchived: false}
			err := project.Update(s, &user.User{ID: 1})
			var e ErrParentProjectIsArchived
			require.ErrorAs(t, err, &e)
			assert.Equal(t, int64(22), e.ParentProjectID)
		})
		t.Run("unarchive orphaned project", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 39, Title: "Orphaned project with deleted parent", IsArchived: false}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 39, "is_archived": false}, false)
		})
		t.Run("unarchive orphaned project with echoed parent", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			// The frontend sends the whole project back, dangling parent included.
			project := Project{ID: 39, Title: "Orphaned project with deleted parent", IsArchived: false, ParentProjectID: Ptr(int64(999999))}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 39, "is_archived": false}, false)
		})
		t.Run("move under nonexistent parent", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 1, Title: "Test1", ParentProjectID: Ptr(int64(999999))}
			err := project.Update(s, &user.User{ID: 1})
			require.Error(t, err)
			assert.True(t, IsErrProjectDoesNotExist(err))
		})
		t.Run("unarchive child and detach to root in one request", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 21, Title: "Test21", IsArchived: false, ParentProjectID: Ptr(int64(0))}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 21, "is_archived": false, "parent_project_id": nil}, false)
		})
		t.Run("unarchive child and move under unarchived parent", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 21, Title: "Test21", IsArchived: false, ParentProjectID: Ptr(int64(1))}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 21, "is_archived": false, "parent_project_id": 1}, false)
		})
		t.Run("unarchive child under unarchived parent", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 40, IsArchived: false}
			can, err := project.CanUpdate(s, &user.User{ID: 1})
			require.NoError(t, err)
			assert.True(t, can)
		})
		t.Run("unarchive root unarchives subtree", func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			project := Project{ID: 22, Title: "Test22", IsArchived: false}
			err := project.Update(s, &user.User{ID: 1})
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			db.AssertExists(t, "projects", map[string]interface{}{"id": 22, "is_archived": false}, false)
			db.AssertExists(t, "projects", map[string]interface{}{"id": 21, "is_archived": false}, false)
		})
	})
}

func TestProject_Delete(t *testing.T) {
	t.Run("moves the project and its sub-projects to the trash", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project hierarchy: 27 -> 12 -> 25 -> 26 (all owned by user 6)
		require.NoError(t, (&Project{ID: 12}).Delete(s, &user.User{ID: 6}))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)
		events.AssertDispatched(t, &ProjectDeletedEvent{})

		for _, id := range []int64{
			12,
			25,
			26,
		} {
			db.AssertExists(t, "projects", map[string]interface{}{
				"id":            id,
				"deleted_by_id": 6,
			}, false)
			db.AssertMissing(t, "projects", map[string]interface{}{
				"id":         id,
				"deleted_at": nil,
			})
		}
		db.AssertExists(t, "projects", map[string]interface{}{
			"id":         27,
			"deleted_at": nil,
		}, false)
		// Kept for the restore
		db.AssertExists(t, "project_ancestors", map[string]interface{}{
			"project_id":  26,
			"ancestor_id": 12,
		}, false)

		s2 := db.NewSession()
		defer s2.Close()
		_, err := GetProjectSimpleByID(s2, 12)
		assert.True(t, IsErrProjectDoesNotExist(err))
	})
	t.Run("keeps tasks and the project's data", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, (&Project{ID: 1}).Delete(s, &user.User{ID: 1}))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":         1,
			"deleted_at": nil,
		}, false)
		db.AssertExists(t, "project_views", map[string]interface{}{"project_id": 1}, false)
		db.AssertExists(t, "project_task_counters", map[string]interface{}{"project_id": 1}, false)
	})
	t.Run("default project of the same user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		project := Project{
			ID: 4,
		}
		err := project.Delete(s, &user.User{ID: 3})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		db.AssertExists(t, "users", map[string]interface{}{
			"id":                 3,
			"default_project_id": 0,
		}, false)
	})
	t.Run("default project of a different user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		project := Project{
			ID: 4,
		}
		err := project.Delete(s, &user.User{ID: 2})
		require.Error(t, err)
		assert.True(t, IsErrCannotDeleteDefaultProject(err))
	})
}

func TestHardDeleteProject(t *testing.T) {
	hardDelete := func(t *testing.T, s *xorm.Session, id int64) {
		project := &Project{}
		has, err := s.Unscoped().ID(id).Get(project)
		require.NoError(t, err)
		require.True(t, has)
		require.NoError(t, hardDeleteProject(s, project, nil))
		require.NoError(t, s.Commit())
	}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		hardDelete(t, s, 1)
		db.AssertMissing(t, "projects", map[string]interface{}{
			"id": 1,
		})
		// AssertMissing queries raw, so this also covers the soft-deleted task 51
		db.AssertMissing(t, "tasks", map[string]interface{}{
			"project_id": 1,
		})
		db.AssertMissing(t, "project_task_counters", map[string]interface{}{
			"project_id": 1,
		})
		for _, id := range []int64{
			1,
			2,
			4,
		} {
			db.AssertExists(t, "time_entries", map[string]interface{}{
				"id":         id,
				"task_id":    0,
				"project_id": 0,
			}, false)
		}
	})
	t.Run("removes aliases owned by or targeting the project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(
			&TaskIndexAlias{ProjectID: 1, Index: 99, TaskID: 13},
			&TaskIndexAlias{ProjectID: 2, Index: 99, TaskID: 1},
			&TaskIndexAlias{ProjectID: 2, Index: 98, TaskID: 13},
		)
		require.NoError(t, err)

		hardDelete(t, s, 1)

		db.AssertMissing(t, "project_task_counters", map[string]interface{}{"project_id": 1})
		db.AssertMissing(t, "task_index_aliases", map[string]interface{}{"project_id": 1})
		db.AssertMissing(t, "task_index_aliases", map[string]interface{}{"task_id": 1})
		db.AssertExists(t, "task_index_aliases", map[string]interface{}{
			"project_id": 2,
			"index":      98,
			"task_id":    13,
		}, false)
	})
	t.Run("with background", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		s := db.NewSession()
		defer s.Close()
		hardDelete(t, s, 35)
		db.AssertMissing(t, "projects", map[string]interface{}{
			"id": 35,
		})
		db.AssertMissing(t, "files", map[string]interface{}{
			"id": 1,
		})
	})
	t.Run("deletes archived parent and its child atomically", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 22 is archived (is_archived=1), owned by user 1
		// Project 21 is a child of 22 (parent_project_id=22)
		hardDelete(t, s, 22)

		db.AssertMissing(t, "projects", map[string]interface{}{"id": 22})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 21})
	})
	t.Run("deletes deeply nested child projects recursively", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project hierarchy: 27 -> 12 -> 25 -> 26 (all owned by user 6)
		hardDelete(t, s, 27)

		db.AssertMissing(t, "projects", map[string]interface{}{"id": 27})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 12})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 25})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 26})
	})
	t.Run("trashed project with its trashed child and their time entries", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		hardDelete(t, s, 45)

		db.AssertMissing(t, "projects", map[string]interface{}{"id": 45})
		db.AssertMissing(t, "projects", map[string]interface{}{"id": 46})
		db.AssertMissing(t, "tasks", map[string]interface{}{"id": 53})
		db.AssertMissing(t, "tasks", map[string]interface{}{"id": 54})
		db.AssertExists(t, "time_entries", map[string]interface{}{
			"id":         5,
			"user_id":    3,
			"task_id":    0,
			"project_id": 0,
		}, false)
		db.AssertExists(t, "time_entries", map[string]interface{}{
			"id":         6,
			"user_id":    3,
			"task_id":    0,
			"project_id": 0,
		}, false)
	})
}

func TestProject_DeleteBackgroundFileIfExists(t *testing.T) {
	t.Run("project with background", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		s := db.NewSession()
		defer s.Close()
		file := &files.File{ID: 1}
		project := Project{
			ID:               1,
			BackgroundFileID: file.ID,
		}
		err := SetProjectBackground(s, project.ID, file, "")
		require.NoError(t, err)
		err = project.DeleteBackgroundFileIfExists(s)
		require.NoError(t, err)
	})
	t.Run("removes the unsplash attribution", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		s := db.NewSession()
		defer s.Close()
		photo := &UnsplashPhoto{
			FileID:     1,
			UnsplashID: "test",
		}
		require.NoError(t, photo.Save(s))
		project := Project{
			ID:               1,
			BackgroundFileID: 1,
		}
		require.NoError(t, project.DeleteBackgroundFileIfExists(s))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "unsplash_photos", map[string]any{
			"file_id": 1,
		})
	})
	t.Run("project with invalid background", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		s := db.NewSession()
		defer s.Close()
		file := &files.File{ID: 9999}
		project := Project{
			ID:               1,
			BackgroundFileID: file.ID,
		}
		err := SetProjectBackground(s, project.ID, file, "")
		require.NoError(t, err)
		err = project.DeleteBackgroundFileIfExists(s)
		require.NoError(t, err)
	})
	t.Run("project without background", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		s := db.NewSession()
		defer s.Close()
		project := Project{ID: 1}
		err := project.DeleteBackgroundFileIfExists(s)
		require.NoError(t, err)
	})
}

func TestProject_ReadAll(t *testing.T) {
	t.Run("all", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		projects, _, err := getAllProjectsForUser(s, 6, &projectOptions{})
		require.NoError(t, err)
		// +1 for the reparent-escalation fixture child (project 43, owner=6).
		assert.Len(t, projects, 28)
	})
	t.Run("all projects for user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		u := &user.User{ID: 1}
		project := Project{}
		projects3, _, _, err := project.ReadAll(s, u, "", 1, 50)

		require.NoError(t, err)
		assert.Equal(t, reflect.Slice, reflect.TypeOf(projects3).Kind())
		ls := projects3.([]*Project)
		// +1 for the reparent-escalation fixture child (project 43) that
		// user 1 inherits Write on via project 10.
		assert.Len(t, ls, 28)
		assert.Equal(t, int64(3), ls[0].ID) // Project 3 has a position of 1 and should be sorted first
		assert.Equal(t, int64(1), ls[1].ID)
		assert.Equal(t, int64(6), ls[2].ID)
		assert.Equal(t, int64(-1), ls[26].ID)
		assert.Equal(t, int64(-2), ls[27].ID)
	})
	t.Run("details", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		_, err := s.ID(24).Cols("background_file_id").Update(&Project{BackgroundFileID: 2})
		require.NoError(t, err)
		require.NoError(t, (&UnsplashPhoto{FileID: 2, UnsplashID: "photo"}).Save(s))

		result, _, _, err := (&Project{}).ReadAll(s, &user.User{ID: 6}, "", 1, 50)
		require.NoError(t, err)
		projects := map[int64]*Project{}
		for _, p := range result.([]*Project) {
			projects[p.ID] = p
		}

		require.NotNil(t, projects[25].Subscription)
		assert.Equal(t, int64(12), projects[25].Subscription.EntityID)
		assert.Nil(t, projects[24].Subscription)
		assert.Len(t, projects[24].Views, 4)
		assert.Equal(t, &ProjectBackgroundType{Type: ProjectBackgroundUpload}, projects[35].BackgroundInformation)
		require.IsType(t, &UnsplashPhoto{}, projects[24].BackgroundInformation)
		assert.Equal(t, "photo", projects[24].BackgroundInformation.(*UnsplashPhoto).UnsplashID)
		assert.Nil(t, projects[12].BackgroundInformation)
	})
	t.Run("favorite saved filter has its views", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		_, err := s.ID(1).Cols("is_favorite").Update(&SavedFilter{IsFavorite: true})
		require.NoError(t, err)
		_, err = s.Insert(&ProjectView{ProjectID: -2, Title: "Filter list"})
		require.NoError(t, err)
		_, err = s.Insert(&ProjectView{ProjectID: FavoritesPseudoProjectID, Title: "Stray"})
		require.NoError(t, err)

		result, _, _, err := (&Project{}).ReadAll(s, &user.User{ID: 1}, "", 1, 50)
		require.NoError(t, err)
		projects := result.([]*Project)
		favorites, filter := projects[len(projects)-2], projects[len(projects)-1]

		require.Equal(t, int64(-2), filter.ID)
		assert.True(t, filter.IsFavorite)
		require.Len(t, filter.Views, 1)
		assert.Equal(t, "Filter list", filter.Views[0].Title)
		require.Equal(t, int64(FavoritesPseudoProjectID), favorites.ID)
		assert.True(t, favorites.IsFavorite)
		assert.Equal(t, FavoritesPseudoProject.Views, favorites.Views)
	})
	t.Run("projects for nonexistent user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		usr := &user.User{ID: 999999}
		project := Project{}
		_, _, _, err := project.ReadAll(s, usr, "", 1, 50)
		require.Error(t, err)
		assert.True(t, user.IsErrUserDoesNotExist(err))
	})
	t.Run("search", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		u := &user.User{ID: 1}
		project := Project{}
		projects3, _, _, err := project.ReadAll(s, u, "TEST10", 1, 50)

		require.NoError(t, err)
		ls := projects3.([]*Project)

		projectIDs := make([]int64, len(ls))
		for i, p := range ls {
			projectIDs[i] = p.ID
		}
		if db.ParadeDBAvailable() {
			// ParadeDB fuzzy(1, prefix=true) matches far beyond the literal term, so
			// the result set varies by backend — the accessible set does not.
			accessible := []int64{-1, 1, 3, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 21, 22, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 39, 40, 43}
			assert.Subset(t, accessible, projectIDs, "search returned a project outside user 1's accessible set")
		} else {
			// Project 10 (the search target) and the favorites pseudo project -1.
			// Its child 43 does not match and is no longer pulled in as a descendant.
			require.Len(t, ls, 2)
		}
		assert.Contains(t, projectIDs, int64(10))
		assert.NotContains(t, projectIDs, int64(43))
		assert.Contains(t, projectIDs, int64(-1))
	})
	t.Run("search returns filters as well", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		u := &user.User{ID: 1}
		project := Project{}
		projects3, _, _, err := project.ReadAll(s, u, "testfilter", 1, 50)

		require.NoError(t, err)
		ls := projects3.([]*Project)
		require.Len(t, ls, 2)
		assert.Equal(t, int64(-1), ls[0].ID)
		assert.Equal(t, int64(-2), ls[1].ID)
	})
	t.Run("archived propagation aggregation", func(t *testing.T) {
		// Regression test for #2589. Child projects of archived parents carry
		// is_archived themselves; getAllProjectsForUser must return that flag and
		// hide them when getArchived=false.
		// The CTE must use dialect-agnostic SQL — no CAST(... AS int), which MySQL 8 rejects.

		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		findByID := func(ps []*Project, id int64) *Project {
			for _, p := range ps {
				if p.ID == id {
					return p
				}
			}
			return nil
		}

		// getArchived=true: project 21 (child of archived 22) must appear and carry is_archived=true.
		withArchived, _, err := getAllProjectsForUser(s, 1, &projectOptions{getArchived: true})
		require.NoError(t, err)

		parent := findByID(withArchived, 22)
		require.NotNil(t, parent, "archived parent project 22 must be returned when getArchived=true")
		assert.True(t, parent.IsArchived, "project 22 is archived in fixtures")

		child := findByID(withArchived, 21)
		require.NotNil(t, child, "child project 21 must be returned when getArchived=true")
		assert.True(t, child.IsArchived, "project 21 is archived in fixtures (through its parent 22)")

		// getArchived=false: both rows must be filtered out.
		withoutArchived, _, err := getAllProjectsForUser(s, 1, &projectOptions{getArchived: false})
		require.NoError(t, err)

		assert.Nil(t, findByID(withoutArchived, 22),
			"archived project 22 must be filtered when getArchived=false")
		assert.Nil(t, findByID(withoutArchived, 21),
			"child of archived project (21) must be filtered when getArchived=false")
		assert.Nil(t, findByID(withoutArchived, 40),
			"archived child (40) of unarchived parent must be filtered when getArchived=false")

		// Sanity: a non-archived project owned by user 1 is still present in the filtered list.
		assert.NotNil(t, findByID(withoutArchived, 1),
			"non-archived project 1 must still be present when getArchived=false")
	})
	t.Run("pages are stable when positions tie", func(t *testing.T) {
		// Sibling groups recalculated to the same size get identical positions.
		// Without a tie-breaker MySQL and Postgres order tied rows differently
		// per page, so some projects never show up.
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id > 0").Cols("position").Update(&Project{Position: 1})
		require.NoError(t, err)

		all, _, err := getAllProjectsForUser(s, 1, &projectOptions{getArchived: true})
		require.NoError(t, err)
		expected := make([]int64, 0, len(all))
		for _, p := range all {
			expected = append(expected, p.ID)
		}

		paged := []int64{}
		for page := 1; ; page++ {
			ps, _, err := getAllProjectsForUser(s, 1, &projectOptions{getArchived: true, page: page, perPage: 3})
			require.NoError(t, err)
			if len(ps) == 0 {
				break
			}
			for _, p := range ps {
				paged = append(paged, p.ID)
			}
		}

		assert.ElementsMatch(t, expected, paged)
	})
}

func TestProject_ReadOne(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 1}
		l := &Project{ID: 1}
		can, _, err := l.CanRead(s, u)
		require.NoError(t, err)
		assert.True(t, can)
		err = l.ReadOne(s, u)
		require.NoError(t, err)
		assert.Equal(t, "Test1", l.Title)
	})
	t.Run("with subscription", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 6}
		l := &Project{ID: 12}
		can, _, err := l.CanRead(s, u)
		require.NoError(t, err)
		assert.True(t, can)
		err = l.ReadOne(s, u)
		require.NoError(t, err)
		assert.NotNil(t, l.Subscription)
	})
	t.Run("child archived through parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 1}
		l := &Project{ID: 21}
		_, _, err := l.CanRead(s, u)
		require.NoError(t, err)
		require.NoError(t, l.ReadOne(s, u))
		assert.True(t, l.IsArchived)

		projects, _, err := getAllProjectsForUser(s, u.ID, &projectOptions{getArchived: true})
		require.NoError(t, err)
		var fromList *Project
		for _, p := range projects {
			if p.ID == 21 {
				fromList = p
				break
			}
		}
		require.NotNil(t, fromList)
		assert.True(t, fromList.IsArchived)
	})
}

func TestCheckIsArchived(t *testing.T) {
	t.Run("child project archived individually with non-archived parent", func(t *testing.T) {
		// Project 40 is archived individually (is_archived=true) but its parent
		// (project 1) is not archived. CheckIsArchived must still return an error.
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p := &Project{ID: 40, ParentProjectID: Ptr(int64(3))}
		err := p.CheckIsArchived(s)
		require.Error(t, err)
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("root project archived", func(t *testing.T) {
		// Project 22 is archived individually with no parent.
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p := &Project{ID: 22}
		err := p.CheckIsArchived(s)
		require.Error(t, err)
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("child project archived through parent", func(t *testing.T) {
		// Project 21 was archived through its parent (22), its own row is flagged.
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p := &Project{ID: 21}
		err := p.CheckIsArchived(s)
		require.Error(t, err)
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("new project under archived parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p := &Project{ParentProjectID: Ptr(int64(22))}
		err := p.CheckIsArchived(s)
		require.Error(t, err)
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("new project under unarchived parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p := &Project{ParentProjectID: Ptr(int64(1))}
		require.NoError(t, p.CheckIsArchived(s))
	})
	t.Run("non-archived project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p := &Project{ID: 1}
		err := p.CheckIsArchived(s)
		require.NoError(t, err)
	})
}

func TestGetProjectSimpleByIDMemo(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	t.Cleanup(func() { db.LoadAndAssertFixtures(t) })
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, s.Commit())

	first, err := GetProjectSimpleByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "Test1", first.Title)
	first.Title = "mutated"

	child, err := GetProjectSimpleByID(s, 12)
	require.NoError(t, err)
	require.NotNil(t, child.ParentProjectID)
	assert.Equal(t, int64(27), *child.ParentProjectID)
	*child.ParentProjectID = 999

	childAgain, err := GetProjectSimpleByID(s, 12)
	require.NoError(t, err)
	require.NotNil(t, childAgain.ParentProjectID)
	assert.Equal(t, int64(27), *childAgain.ParentProjectID)

	updateTitleBehindTheBack(t, 1, &Project{Title: behindTheBackTitle})

	second, err := GetProjectSimpleByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "Test1", second.Title, "a re-read that reaches the db would see the other session's write")

	_, err = s.ID(2).Cols("title").Update(&Project{Title: "any write invalidates the memo"})
	require.NoError(t, err)

	afterWrite, err := GetProjectSimpleByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, behindTheBackTitle, afterWrite.Title)
}

func TestGetProjectsMapByIDsMemo(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	t.Cleanup(func() { db.LoadAndAssertFixtures(t) })
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, s.Commit())

	single, err := GetProjectSimpleByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "Test1", single.Title)

	updateTitleBehindTheBack(t, 1, &Project{Title: behindTheBackTitle})

	projects, err := GetProjectsMapByIDs(s, []int64{1, 2})
	require.NoError(t, err)
	require.Len(t, projects, 2)
	assert.Equal(t, "Test1", projects[1].Title, "id 1 is memoized, only id 2 may reach the db")
	assert.Equal(t, "Test2", projects[2].Title)

	projects[1].Title = "mutated"

	again, err := GetProjectSimpleByID(s, 1)
	require.NoError(t, err)
	assert.Equal(t, "Test1", again.Title)

	_, err = s.ID(2).Cols("title").Update(&Project{Title: "any write invalidates the memo"})
	require.NoError(t, err)

	afterWrite, err := GetProjectsMapByIDs(s, []int64{1})
	require.NoError(t, err)
	assert.Equal(t, behindTheBackTitle, afterWrite[1].Title)
}

// GHSA-fprf-r6rv-xg99
func TestProject_ForeignDefaultDoesNotBlockOwner(t *testing.T) {
	pointUser2At := func(t *testing.T, s *xorm.Session, projectID int64) {
		_, err := s.ID(2).Cols("default_project_id").Update(&user.User{DefaultProjectID: projectID})
		require.NoError(t, err)
	}

	t.Run("archive", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		pointUser2At(t, s, 1)

		project := Project{ID: 1, Title: "Test1", IsArchived: true}
		require.NoError(t, project.Update(s, &user.User{ID: 1}))
	})
	t.Run("delete", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		pointUser2At(t, s, 1)

		project := Project{ID: 1}
		require.NoError(t, project.Delete(s, &user.User{ID: 1}))
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "projects", map[string]interface{}{
			"id":         1,
			"deleted_at": nil,
		})
		db.AssertExists(t, "users", map[string]interface{}{"id": 2, "default_project_id": 0}, false)
	})
}

func TestProject_IsShared(t *testing.T) {
	isShared := func(t *testing.T, projectID int64, doer *user.User) bool {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		p, err := GetProjectSimpleByID(s, projectID)
		require.NoError(t, err)
		require.NoError(t, addProjectDetails(s, []*Project{p}, doer))
		return p.IsShared
	}
	u1 := &user.User{ID: 1}
	u6 := &user.User{ID: 6}

	t.Run("direct user share", func(t *testing.T) {
		assert.True(t, isShared(t, 9, u6))
	})
	t.Run("direct team share", func(t *testing.T) {
		assert.True(t, isShared(t, 6, u6))
	})
	t.Run("inherited from parent", func(t *testing.T) {
		assert.True(t, isShared(t, 42, u6))
	})
	t.Run("link share only", func(t *testing.T) {
		assert.False(t, isShared(t, 1, u1))
	})
	t.Run("no shares", func(t *testing.T) {
		assert.False(t, isShared(t, 24, u6))
	})
	t.Run("owned by someone else", func(t *testing.T) {
		assert.True(t, isShared(t, 24, u1))
	})
	t.Run("batched over many projects", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		projects := []*Project{}
		require.NoError(t, s.In("id", []int64{6, 9, 24, 42}).OrderBy("id").Find(&projects))
		require.NoError(t, addProjectDetails(s, projects, u6))
		got := map[int64]bool{}
		for _, p := range projects {
			got[p.ID] = p.IsShared
		}
		assert.Equal(t, map[int64]bool{6: true, 9: true, 24: false, 42: true}, got)
	})
}

func TestGetProjectSimpleByIdentifier(t *testing.T) {
	usr := &user.User{ID: 1}

	t.Run("own project, case-insensitive", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		project, err := GetProjectSimpleByIdentifier(s, usr, "test1")
		require.NoError(t, err)
		assert.Equal(t, int64(1), project.ID)
	})
	t.Run("shared project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		project, err := GetProjectSimpleByIdentifier(s, usr, "TEST3")
		require.NoError(t, err)
		assert.Equal(t, int64(3), project.ID)
	})
	t.Run("skips an inaccessible project with the same identifier", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Table("projects").Where("id = ?", 21).Update(map[string]any{"identifier": "TEST2"})
		require.NoError(t, err)

		project, err := GetProjectSimpleByIdentifier(s, usr, "TEST2")
		require.NoError(t, err)
		assert.Equal(t, int64(21), project.ID)
	})
	t.Run("own project wins over a shared one", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 21 is user 1's own, project 3 is shared and has the lower id
		_, err := s.Table("projects").Where("id = ?", 21).Update(map[string]any{"identifier": "TEST3"})
		require.NoError(t, err)

		project, err := GetProjectSimpleByIdentifier(s, usr, "TEST3")
		require.NoError(t, err)
		assert.Equal(t, int64(21), project.ID)
	})
	t.Run("oldest wins among shared ones", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Projects 3 and 9 are both shared with user 1
		_, err := s.Table("projects").Where("id = ?", 9).Update(map[string]any{"identifier": "TEST3"})
		require.NoError(t, err)

		project, err := GetProjectSimpleByIdentifier(s, usr, "TEST3")
		require.NoError(t, err)
		assert.Equal(t, int64(3), project.ID)
	})
}
