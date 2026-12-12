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
	"archive/zip"
	"bytes"
	"encoding/json"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func filterUser(filterID int64, username string) *SavedFilterUser {
	return &SavedFilterUser{
		FilterID: filterID,
		Username: username,
	}
}

// Fixture: filter #1 is owned by user1 (saved_filters.yml); user2 has no access to it.
func shareFilter1WithUser2(t *testing.T, s *xorm.Session) {
	t.Helper()
	share := filterUser(1, "user2")
	require.NoError(t, share.Create(s, &user.User{ID: 1}))
}

func TestSavedFilterUser_Create(t *testing.T) {
	owner := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		share := filterUser(1, "user2")
		require.NoError(t, share.Create(s, owner))
		require.NoError(t, s.Commit())

		assert.NotZero(t, share.ID)
		db.AssertExists(t, "saved_filter_users", map[string]interface{}{
			"filter_id": 1,
			"user_id":   2,
		}, false)
	})
	t.Run("twice", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		err := filterUser(1, "user2").Create(s, owner)
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterAlreadySharedWithUser(err))
	})
	t.Run("with the owner", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := filterUser(1, "user1").Create(s, owner)
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterAlreadySharedWithUser(err))
	})
	t.Run("nonexisting user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := filterUser(1, "nouser").Create(s, owner)
		require.Error(t, err)
		assert.True(t, user.IsErrUserDoesNotExist(err))
	})
	t.Run("nonexisting filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := filterUser(9999, "user2").Create(s, owner)
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterDoesNotExist(err))
	})
}

func TestSavedFilterUser_Delete(t *testing.T) {
	owner := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		require.NoError(t, filterUser(1, "user2").Delete(s, owner))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "saved_filter_users", map[string]interface{}{
			"filter_id": 1,
			"user_id":   2,
		})
	})
	t.Run("not shared", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := filterUser(1, "user2").Delete(s, owner)
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterNotSharedWithUser(err))
	})
	t.Run("deleting the filter removes its shares", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		require.NoError(t, (&SavedFilter{ID: 1}).Delete(s, owner))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "saved_filter_users", map[string]interface{}{"filter_id": 1})
	})
}

func TestSavedFilterUser_ReadAll(t *testing.T) {
	t.Run("owner", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		result, count, total, err := (&SavedFilterUser{FilterID: 1}).ReadAll(s, &user.User{ID: 1}, "", 1, 50)
		require.NoError(t, err)

		users, is := result.([]*user.User)
		require.True(t, is)
		assert.Equal(t, 1, count)
		assert.Equal(t, int64(1), total)
		assert.Equal(t, int64(2), users[0].ID)
		assert.Empty(t, users[0].Email)
	})
	t.Run("user the filter is shared with", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		_, _, _, err := (&SavedFilterUser{FilterID: 1}).ReadAll(s, &user.User{ID: 2}, "", 1, 50)
		require.Error(t, err)
		assert.True(t, IsErrGenericForbidden(err))
	})
}

func TestSavedFilterUser_Permissions(t *testing.T) {
	owner := &user.User{ID: 1}
	user2 := &user.User{ID: 2}
	user3 := &user.User{ID: 3}

	t.Run("owner may share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := filterUser(1, "user2").CanCreate(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("user the filter is shared with may not share it further", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		can, err := filterUser(1, "user3").CanCreate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("user the filter is shared with may not remove shares", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		can, err := filterUser(1, "user2").CanDelete(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("unrelated user may not share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := filterUser(1, "user2").CanCreate(s, user3)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("link share may not share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := filterUser(1, "user2").CanCreate(s, &LinkSharing{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterNotAvailableForLinkShare(err))
		assert.False(t, can)
	})
}

func TestSavedFilter_SharedReadOnly(t *testing.T) {
	user2 := &user.User{ID: 2}
	user3 := &user.User{ID: 3}

	t.Run("user the filter is shared with reads it", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		sf := &SavedFilter{ID: 1}
		can, maxPermission, err := sf.CanRead(s, user2)
		require.NoError(t, err)
		assert.True(t, can)
		assert.Equal(t, int(PermissionRead), maxPermission)
		assert.Equal(t, "testfilter1", sf.Title)
	})
	t.Run("unrelated user still does not read it", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		can, _, err := (&SavedFilter{ID: 1}).CanRead(s, user3)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("user the filter is shared with may not change or delete it", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		can, err := (&SavedFilter{ID: 1}).CanUpdate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
		can, err = (&SavedFilter{ID: 1}).CanDelete(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
		can, err = (&Project{ID: getProjectIDFromSavedFilterID(1)}).CanUpdate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("removing the share takes the filter away", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		require.NoError(t, filterUser(1, "user2").Delete(s, &user.User{ID: 1}))
		can, _, err := (&SavedFilter{ID: 1}).CanRead(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("shows in the project list of the user it is shared with", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("is_favorite").Update(&SavedFilter{IsFavorite: true})
		require.NoError(t, err)
		shareFilter1WithUser2(t, s)

		result, _, _, err := (&Project{Expand: ProjectExpandableRights}).ReadAll(s, user2, "", 1, 50)
		require.NoError(t, err)
		projects, is := result.([]*Project)
		require.True(t, is)

		var filterProject *Project
		for _, p := range projects {
			if p.ID == getProjectIDFromSavedFilterID(1) {
				filterProject = p
			}
		}
		require.NotNil(t, filterProject)
		assert.Equal(t, "testfilter1", filterProject.Title)
		require.NotNil(t, filterProject.Owner)
		assert.Equal(t, int64(1), filterProject.Owner.ID)
		assert.False(t, filterProject.IsFavorite)
		require.NotNil(t, filterProject.MaxPermission)
		assert.Equal(t, PermissionRead, *filterProject.MaxPermission)
	})
	t.Run("does not show in the project list of an unrelated user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		result, _, _, err := (&Project{}).ReadAll(s, user3, "", 1, 50)
		require.NoError(t, err)
		projects, is := result.([]*Project)
		require.True(t, is)
		for _, p := range projects {
			assert.NotEqual(t, getProjectIDFromSavedFilterID(1), p.ID)
		}
	})
	t.Run("deleting the user removes their shares", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		u2, err := user.GetUserByID(s, 2)
		require.NoError(t, err)
		require.NoError(t, DeleteUser(s, u2))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "saved_filter_users", map[string]interface{}{"user_id": 2})
	})
	t.Run("deleting the owner removes the shares of their filters", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		u1, err := user.GetUserByID(s, 1)
		require.NoError(t, err)
		require.NoError(t, DeleteUser(s, u1))
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "saved_filter_users", map[string]interface{}{"filter_id": 1})
	})
}

func TestSavedFilter_SharedKanban(t *testing.T) {
	owner := &user.User{ID: 1}
	user2 := &user.User{ID: 2}

	setup := func(t *testing.T, s *xorm.Session) (*SavedFilter, *ProjectView) {
		t.Helper()
		sf := &SavedFilter{
			Title:   "shared board",
			Filters: &TaskCollection{Filter: "done = false"},
		}
		require.NoError(t, sf.Create(s, owner))
		require.NoError(t, sf.Update(s, owner))
		require.NoError(t, filterUser(sf.ID, "user2").Create(s, owner))

		view := &ProjectView{}
		exists, err := s.
			Where("project_id = ? AND view_kind = ?", getProjectIDFromSavedFilterID(sf.ID), ProjectViewKindKanban).
			Get(view)
		require.NoError(t, err)
		require.True(t, exists)
		return sf, view
	}

	readBuckets := func(t *testing.T, s *xorm.Session, sf *SavedFilter, view *ProjectView, a *user.User) []*Bucket {
		t.Helper()
		tc := &TaskCollection{
			ProjectID:     getProjectIDFromSavedFilterID(sf.ID),
			ProjectViewID: view.ID,
		}
		result, _, _, err := tc.ReadAll(s, a, "", 0, 0)
		require.NoError(t, err)
		buckets, is := result.([]*Bucket)
		require.True(t, is)
		return buckets
	}

	t.Run("user the filter is shared with sees the owner's buckets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := setup(t, s)
		ownerBuckets := readBuckets(t, s, sf, view, owner)
		sharedBuckets := readBuckets(t, s, sf, view, user2)

		require.Len(t, sharedBuckets, len(ownerBuckets))
		for i := range ownerBuckets {
			assert.Equal(t, ownerBuckets[i].ID, sharedBuckets[i].ID)
			assert.Equal(t, ownerBuckets[i].Title, sharedBuckets[i].Title)
		}
	})
	t.Run("user the filter is shared with sees only tasks they can read themselves", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := setup(t, s)
		hiddenFromUser2 := 0
		for _, b := range readBuckets(t, s, sf, view, owner) {
			for _, task := range b.Tasks {
				can, _, err := (&Task{ID: task.ID}).CanRead(s, user2)
				require.NoError(t, err)
				if !can {
					hiddenFromUser2++
				}
			}
		}
		// Without such a task the assertion below could not fail.
		require.Positive(t, hiddenFromUser2)

		for _, b := range readBuckets(t, s, sf, view, user2) {
			for _, task := range b.Tasks {
				can, _, err := (&Task{ID: task.ID}).CanRead(s, user2)
				require.NoError(t, err)
				assert.True(t, can, "task %d leaked to user2", task.ID)
			}
		}
	})
	t.Run("user the filter is shared with may not change the board", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := setup(t, s)
		projectID := getProjectIDFromSavedFilterID(sf.ID)

		newBucket := &Bucket{
			ProjectID:     projectID,
			ProjectViewID: view.ID,
		}
		can, err := newBucket.CanCreate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)

		can, err = view.CanUpdate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)

		bucket := &Bucket{}
		exists, err := s.Where("project_view_id = ?", view.ID).Get(bucket)
		require.NoError(t, err)
		require.True(t, exists)
		move := &TaskBucket{
			BucketID:      bucket.ID,
			ProjectID:     projectID,
			ProjectViewID: view.ID,
			TaskID:        1,
		}
		// The owner may move the task, so the move itself is valid.
		can, err = move.CanUpdate(s, owner)
		require.NoError(t, err)
		require.True(t, can)
		can, err = move.CanUpdate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
}

// sharedFilterView creates a filter of user1 matching all undone tasks, fills its manual kanban
// buckets, shares it with user2 and returns its view of the given kind.
func sharedFilterView(t *testing.T, s *xorm.Session, kind ProjectViewKind) (*SavedFilter, *ProjectView) {
	t.Helper()
	owner := &user.User{ID: 1}
	sf := &SavedFilter{
		Title:   "shared filter",
		Filters: &TaskCollection{Filter: "done = false"},
	}
	require.NoError(t, sf.Create(s, owner))
	require.NoError(t, sf.Update(s, owner))
	require.NoError(t, filterUser(sf.ID, "user2").Create(s, owner))

	view := &ProjectView{}
	exists, err := s.
		Where("project_id = ? AND view_kind = ?", getProjectIDFromSavedFilterID(sf.ID), kind).
		Get(view)
	require.NoError(t, err)
	require.True(t, exists)
	return sf, view
}

func TestSavedFilter_SharedTaskPosition(t *testing.T) {
	owner := &user.User{ID: 1}
	user2 := &user.User{ID: 2}

	for name, kind := range map[string]ProjectViewKind{"list": ProjectViewKindList, "kanban": ProjectViewKindKanban} {
		t.Run(name, func(t *testing.T) {
			t.Run("owner may move a task in the filter's view", func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()

				_, view := sharedFilterView(t, s, kind)
				can, err := (&TaskPosition{TaskID: 1, ProjectViewID: view.ID, Position: 10}).CanUpdate(s, owner)
				require.NoError(t, err)
				assert.True(t, can)
			})
			t.Run("user the filter is shared with may not, even with write access to the task", func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				s := db.NewSession()
				defer s.Close()

				_, view := sharedFilterView(t, s, kind)
				projectShare := &ProjectUser{ProjectID: 1, Username: "user2", Permission: PermissionWrite}
				require.NoError(t, projectShare.Create(s, owner))
				// Without write access to task #1 user2 would be denied anyway.
				can, err := (&Task{ID: 1}).CanUpdate(s, user2)
				require.NoError(t, err)
				require.True(t, can)
				canRead, _, err := view.CanRead(s, user2)
				require.NoError(t, err)
				require.True(t, canRead)

				can, err = (&TaskPosition{TaskID: 1, ProjectViewID: view.ID, Position: 10}).CanUpdate(s, user2)
				require.NoError(t, err)
				assert.False(t, can)
			})
		})
	}
}

func TestSavedFilter_SharedViewsAndBuckets(t *testing.T) {
	owner := &user.User{ID: 1}
	user2 := &user.User{ID: 2}
	user3 := &user.User{ID: 3}

	t.Run("project permission", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, _ := sharedFilterView(t, s, ProjectViewKindKanban)
		projectID := getProjectIDFromSavedFilterID(sf.ID)

		can, maxPermission, err := (&Project{ID: projectID}).CanRead(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
		assert.Equal(t, int(PermissionAdmin), maxPermission)

		can, maxPermission, err = (&Project{ID: projectID}).CanRead(s, user2)
		require.NoError(t, err)
		assert.True(t, can)
		assert.Equal(t, int(PermissionRead), maxPermission)

		can, _, err = (&Project{ID: projectID}).CanRead(s, user3)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("user the filter is shared with reads the views", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := sharedFilterView(t, s, ProjectViewKindKanban)
		can, maxPermission, err := view.CanRead(s, user2)
		require.NoError(t, err)
		assert.True(t, can)
		assert.Equal(t, int(PermissionRead), maxPermission)

		views, _, _, err := (&ProjectView{ProjectID: getProjectIDFromSavedFilterID(sf.ID)}).ReadAll(s, user2, "", 1, 50)
		require.NoError(t, err)
		assert.NotEmpty(t, views)

		_, _, _, err = (&ProjectView{ProjectID: getProjectIDFromSavedFilterID(sf.ID)}).ReadAll(s, user3, "", 1, 50)
		require.Error(t, err)
	})
	t.Run("only the owner changes the views", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := sharedFilterView(t, s, ProjectViewKindKanban)
		newView := &ProjectView{ProjectID: getProjectIDFromSavedFilterID(sf.ID), Title: "new"}

		can, err := newView.CanCreate(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
		can, err = newView.CanCreate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)

		can, err = view.CanDelete(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
		can, err = view.CanDelete(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("only the owner changes the buckets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := sharedFilterView(t, s, ProjectViewKindKanban)
		projectID := getProjectIDFromSavedFilterID(sf.ID)

		result, _, _, err := (&Bucket{ProjectID: projectID, ProjectViewID: view.ID}).ReadAll(s, user2, "", 1, 50)
		require.NoError(t, err)
		buckets, is := result.([]*Bucket)
		require.True(t, is)
		require.NotEmpty(t, buckets)

		bucket := &Bucket{ID: buckets[0].ID, ProjectID: projectID, ProjectViewID: view.ID}
		can, err := bucket.CanUpdate(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
		can, err = bucket.CanUpdate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
		can, err = bucket.CanDelete(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
		can, err = bucket.CanDelete(s, user2)
		require.NoError(t, err)
		assert.False(t, can)

		_, _, _, err = (&Bucket{ProjectID: projectID, ProjectViewID: view.ID}).ReadAll(s, user3, "", 1, 50)
		require.Error(t, err)
	})
	t.Run("bucket counts only hold tasks the reader can read", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		sf, view := sharedFilterView(t, s, ProjectViewKindKanban)
		countTasks := func(a *user.User) int64 {
			result, _, _, err := (&Bucket{
				ProjectID:     getProjectIDFromSavedFilterID(sf.ID),
				ProjectViewID: view.ID,
				Expand:        BucketExpandableCount,
			}).ReadAll(s, a, "", 1, 50)
			require.NoError(t, err)
			var total int64
			for _, b := range result.([]*Bucket) {
				total += b.Count
			}
			return total
		}

		ownerCount := countTasks(owner)
		user2Count := countTasks(user2)
		require.Positive(t, user2Count)
		assert.Less(t, user2Count, ownerCount)
	})
}

func TestSavedFilter_SharedFavorite(t *testing.T) {
	owner := &user.User{ID: 1}
	user2 := &user.User{ID: 2}

	readFilterProject := func(t *testing.T, s *xorm.Session, a *user.User) *Project {
		t.Helper()
		p := &Project{ID: getProjectIDFromSavedFilterID(1)}
		can, _, err := p.CanRead(s, a)
		require.NoError(t, err)
		require.True(t, can)
		require.NoError(t, p.ReadOne(s, a))
		return p
	}

	t.Run("the favorite flag stays with the owner", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("is_favorite").Update(&SavedFilter{IsFavorite: true})
		require.NoError(t, err)
		shareFilter1WithUser2(t, s)

		assert.True(t, readFilterProject(t, s, owner).IsFavorite)
		assert.False(t, readFilterProject(t, s, user2).IsFavorite)

		result, _, _, err := (&Project{Expand: ProjectExpandableRights}).ReadAll(s, owner, "", 1, 50)
		require.NoError(t, err)
		var filterProject *Project
		for _, p := range result.([]*Project) {
			if p.ID == getProjectIDFromSavedFilterID(1) {
				filterProject = p
			}
		}
		require.NotNil(t, filterProject)
		assert.True(t, filterProject.IsFavorite)
		require.NotNil(t, filterProject.MaxPermission)
		assert.Equal(t, PermissionAdmin, *filterProject.MaxPermission)
	})
	t.Run("reading the filter shows the favorite flag only to the owner", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Where("id = ?", 1).Cols("is_favorite").Update(&SavedFilter{IsFavorite: true})
		require.NoError(t, err)
		shareFilter1WithUser2(t, s)

		for _, tc := range []struct {
			a        *user.User
			favorite bool
		}{{owner, true}, {user2, false}} {
			sf := &SavedFilter{ID: 1}
			can, _, err := sf.CanRead(s, tc.a)
			require.NoError(t, err)
			require.True(t, can)
			require.NoError(t, sf.ReadOne(s, tc.a))
			assert.Equal(t, tc.favorite, sf.IsFavorite, "user %d", tc.a.ID)
		}
	})
	t.Run("user the filter is shared with may not mark it favorite", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		p := &Project{ID: getProjectIDFromSavedFilterID(1), IsFavorite: true}
		can, err := p.CanUpdate(s, owner)
		require.NoError(t, err)
		assert.True(t, can)
		can, err = p.CanUpdate(s, user2)
		require.NoError(t, err)
		assert.False(t, can)
	})
}

func TestSavedFilter_SharedLinkShare(t *testing.T) {
	// A link share with the id of the user the filter is shared with must not pass as that user.
	linkShare := &LinkSharing{ID: 2, ProjectID: 1, Permission: PermissionRead}

	t.Run("reads no shared filter", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		can, _, err := (&SavedFilter{ID: 1}).CanRead(s, linkShare)
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterNotAvailableForLinkShare(err))
		assert.False(t, can)
	})
	t.Run("lists no shares", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		shareFilter1WithUser2(t, s)
		_, _, _, err := (&SavedFilterUser{FilterID: 1}).ReadAll(s, linkShare, "", 1, 50)
		require.Error(t, err)
		assert.True(t, IsErrSavedFilterNotAvailableForLinkShare(err))
	})
}

func TestSavedFilter_SharedExport(t *testing.T) {
	exportedFilterIDs := func(t *testing.T, s *xorm.Session, u *user.User) []int64 {
		t.Helper()
		buf := &bytes.Buffer{}
		zw := zip.NewWriter(buf)
		require.NoError(t, exportSavedFilters(s, u, zw))
		require.NoError(t, zw.Close())
		zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
		require.NoError(t, err)
		f, err := zr.Open("filters.json")
		require.NoError(t, err)
		defer f.Close()
		filters := []*SavedFilter{}
		require.NoError(t, json.NewDecoder(f).Decode(&filters))
		ids := []int64{}
		for _, sf := range filters {
			ids = append(ids, sf.ID)
		}
		return ids
	}

	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	shareFilter1WithUser2(t, s)

	// An import makes every exported filter the importer's own; a shared one is not theirs.
	assert.Contains(t, exportedFilterIDs(t, s, &user.User{ID: 1}), int64(1))
	assert.NotContains(t, exportedFilterIDs(t, s, &user.User{ID: 2}), int64(1))
}

func TestSavedFilter_SharedTimezone(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	owner := &user.User{ID: 1}
	user2 := &user.User{ID: 2}
	// Midnight in New York is 05:00 UTC, so task 5 (due 2018-12-01 03:58 UTC) matches there
	// and not in Berlin. The filter has no timezone of its own.
	for id, tz := range map[int64]string{1: "America/New_York", 2: "Europe/Berlin"} {
		_, err := s.Table("users").Where("id = ?", id).Update(map[string]interface{}{"timezone": tz})
		require.NoError(t, err)
	}
	_, err := s.Insert(&ProjectUser{ProjectID: 1, UserID: 2, Permission: PermissionRead})
	require.NoError(t, err)

	sf := &SavedFilter{
		Title:   "due before december",
		Filters: &TaskCollection{Filter: "due_date < '2018-12-01 00:00'"},
	}
	require.NoError(t, sf.Create(s, owner))
	require.NoError(t, filterUser(sf.ID, "user2").Create(s, owner))
	view := &ProjectView{}
	exists, err := s.
		Where("project_id = ? AND view_kind = ?", getProjectIDFromSavedFilterID(sf.ID), ProjectViewKindList).
		Get(view)
	require.NoError(t, err)
	require.True(t, exists)

	// The filter's kanban buckets are assigned in its owner's timezone; the list must agree.
	for _, a := range []*user.User{owner, user2} {
		tc := &TaskCollection{ProjectID: getProjectIDFromSavedFilterID(sf.ID), ProjectViewID: view.ID}
		result, _, _, err := tc.ReadAll(s, a, "", 0, 0)
		require.NoError(t, err)
		tasks, is := result.([]*Task)
		require.True(t, is, "%T", result)
		ids := []int64{}
		for _, task := range tasks {
			ids = append(ids, task.ID)
		}
		assert.Contains(t, ids, int64(5), "user %d", a.ID)
	}
}
