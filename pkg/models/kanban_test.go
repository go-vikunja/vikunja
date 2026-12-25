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
	"strings"
	"testing"

	"xorm.io/xorm"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBucket_ReadAll(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		b := &TaskCollection{
			ProjectViewID: 4,
			ProjectID:     1,
		}
		bucketsInterface, _, _, err := b.ReadAll(s, testuser, "", 0, 0)
		require.NoError(t, err)

		buckets, is := bucketsInterface.([]*Bucket)
		assert.True(t, is)

		// Assert that we have a user for each bucket
		assert.Equal(t, testuser.ID, buckets[0].CreatedBy.ID)
		assert.Equal(t, testuser.ID, buckets[1].CreatedBy.ID)
		assert.Equal(t, testuser.ID, buckets[2].CreatedBy.ID)

		// Assert our three test buckets
		assert.Len(t, buckets, 3)

		// Assert all tasks are in the right bucket
		assert.Len(t, buckets[0].Tasks, 11)
		assert.Len(t, buckets[1].Tasks, 3)
		assert.Len(t, buckets[2].Tasks, 4)

		// Assert we have bucket 1, 2, 3 but not 4 (that belongs to a different project) and their position
		assert.Equal(t, int64(1), buckets[0].ID)
		assert.Equal(t, int64(2), buckets[1].ID)
		assert.Equal(t, int64(3), buckets[2].ID)

		// Kinda assert all tasks are in the right buckets
		assert.Equal(t, int64(1), buckets[0].Tasks[0].BucketID)
		assert.Equal(t, int64(1), buckets[0].Tasks[1].BucketID)

		assert.Equal(t, int64(2), buckets[1].Tasks[0].BucketID)
		assert.Equal(t, int64(2), buckets[1].Tasks[1].BucketID)
		assert.Equal(t, int64(2), buckets[1].Tasks[2].BucketID)

		assert.Equal(t, int64(3), buckets[2].Tasks[0].BucketID)
		assert.Equal(t, int64(3), buckets[2].Tasks[1].BucketID)
		assert.Equal(t, int64(3), buckets[2].Tasks[2].BucketID)
	})
	t.Run("filtered", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		b := &TaskCollection{
			ProjectViewID: 4,
			ProjectID:     1,
			Filter:        "title ~ 'done'",
		}
		bucketsInterface, _, _, err := b.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)

		buckets := bucketsInterface.([]*Bucket)
		assert.Len(t, buckets, 3)
		assert.Equal(t, int64(33), buckets[0].Tasks[0].ID)
		assert.Equal(t, int64(2), buckets[2].Tasks[0].ID)
	})
	t.Run("filtered by bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		b := &TaskCollection{
			ProjectViewID: 4,
			ProjectID:     1,
			Filter:        "title ~ 'task' && bucket_id = 2",
		}
		taskIn, _, _, err := b.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)

		tasks := taskIn.([]*Task)
		assert.Len(t, tasks, 3)
		assert.Equal(t, int64(3), tasks[0].ID)
		assert.Equal(t, int64(4), tasks[1].ID)
		assert.Equal(t, int64(5), tasks[2].ID)
	})
	t.Run("accessed by link share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		linkShare := &LinkSharing{
			ID:         1,
			ProjectID:  1,
			Permission: PermissionRead,
		}
		b := &TaskCollection{
			ProjectID:     1,
			ProjectViewID: 4,
		}
		result, _, _, err := b.ReadAll(s, linkShare, "", 0, 0)
		require.NoError(t, err)
		buckets, _ := result.([]*Bucket)
		assert.Len(t, buckets, 3)
		assert.NotNil(t, buckets[0].CreatedBy)
		assert.Equal(t, int64(1), buckets[0].CreatedByID)
	})
	t.Run("created by link share", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 12}
		b := &TaskCollection{
			ProjectID:     23,
			ProjectViewID: 92,
		}
		result, _, _, err := b.ReadAll(s, testuser, "", 0, 0)
		require.NoError(t, err)
		buckets, _ := result.([]*Bucket)
		assert.Len(t, buckets, 1)
		assert.NotNil(t, buckets[0].CreatedBy)
		assert.Equal(t, int64(-2), buckets[0].CreatedByID)
	})
	t.Run("filter mode bucket search does not leak into other buckets", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		view := &ProjectView{
			ID:                      4,
			ProjectID:               1,
			Title:                   "Kanban",
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeFilter,
			BucketConfiguration: []*ProjectViewBucketConfiguration{
				{Title: "Basic", Filter: &TaskCollection{Search: "basic"}},
				{Title: "Prioritized", Filter: &TaskCollection{Filter: "priority > 0"}},
			},
		}
		require.NoError(t, view.Update(s, testuser))

		// Buckets are iterated in map order, so repeat to hit the leaking order reliably.
		for range 10 {
			b := &TaskCollection{
				ProjectViewID: 4,
				ProjectID:     1,
			}
			result, _, _, err := b.ReadAll(s, testuser, "", -1, 0)
			require.NoError(t, err)

			buckets := result.([]*Bucket)
			require.Len(t, buckets, 2)
			taskIDs := func(b *Bucket) []int64 {
				ids := make([]int64, 0, len(b.Tasks))
				for _, task := range b.Tasks {
					ids = append(ids, task.ID)
				}
				return ids
			}
			require.ElementsMatch(t, []int64{10, 11, 12}, taskIDs(buckets[0]))
			require.ElementsMatch(t, []int64{3, 4}, taskIDs(buckets[1]))
		}
	})
	t.Run("filter mode single bucket load applies the bucket search", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		view := &ProjectView{
			ID:                      4,
			ProjectID:               1,
			Title:                   "Kanban",
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeFilter,
			BucketConfiguration: []*ProjectViewBucketConfiguration{
				{Title: "Basic", Filter: &TaskCollection{Search: "basic"}},
				{Title: "Done", Filter: &TaskCollection{Search: "done"}},
			},
		}
		require.NoError(t, view.Update(s, testuser))

		taskIDs := func(tasks []*Task) []int64 {
			ids := make([]int64, 0, len(tasks))
			for _, task := range tasks {
				ids = append(ids, task.ID)
			}
			return ids
		}

		board := &TaskCollection{ProjectViewID: 4, ProjectID: 1}
		result, _, _, err := board.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{10, 11, 12}, taskIDs(result.([]*Bucket)[0].Tasks))

		single := &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: "bucket_id = 0"}
		result, _, _, err = single.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{10, 11, 12}, taskIDs(result.([]*Task)))

		both := &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: "bucket_id = 0 && bucket_id = 1"}
		_, _, _, err = both.ReadAll(s, testuser, "", -1, 0)
		assert.True(t, IsErrInvalidFilterExpression(err), "%v", err)
	})
	t.Run("filter mode task in several buckets has details in each", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		view := &ProjectView{
			ID:                      4,
			ProjectID:               1,
			Title:                   "Kanban",
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeFilter,
			BucketConfiguration: []*ProjectViewBucketConfiguration{
				{Title: "Label 4", Filter: &TaskCollection{Filter: "labels in 4"}},
				{Title: "Label 4 again", Filter: &TaskCollection{Filter: "labels in 4"}},
			},
		}
		require.NoError(t, view.Update(s, testuser))

		// Buckets are iterated in map order, so repeat to hit every order.
		for range 10 {
			b := &TaskCollection{
				ProjectViewID: 4,
				ProjectID:     1,
			}
			result, _, _, err := b.ReadAll(s, testuser, "", -1, 0)
			require.NoError(t, err)

			buckets := result.([]*Bucket)
			require.Len(t, buckets, 2)
			for _, bucket := range buckets {
				var found bool
				for _, task := range bucket.Tasks {
					if task.ID != 1 {
						continue
					}
					found = true
					assert.Equal(t, bucket.ID, task.BucketID)
					require.Len(t, task.Labels, 1, "bucket %s", bucket.Title)
					assert.Equal(t, int64(4), task.Labels[0].ID)
				}
				assert.True(t, found, "task 1 missing in bucket %s", bucket.Title)
			}
		}
	})
	t.Run("filter mode buckets use their own include nulls setting", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		view := &ProjectView{
			ID:                      4,
			ProjectID:               1,
			Title:                   "Kanban",
			ViewKind:                ProjectViewKindKanban,
			Filter:                  &TaskCollection{Filter: "done = false", FilterIncludeNulls: true},
			BucketConfigurationMode: BucketConfigurationModeFilter,
			BucketConfiguration: []*ProjectViewBucketConfiguration{
				{Title: "Labelled", Filter: &TaskCollection{Filter: "labels in 4"}},
				{Title: "Labelled or none", Filter: &TaskCollection{Filter: "labels in 4", FilterIncludeNulls: true}},
			},
		}
		require.NoError(t, view.Update(s, testuser))

		taskIDs := func(tasks []*Task) []int64 {
			ids := make([]int64, 0, len(tasks))
			for _, task := range tasks {
				ids = append(ids, task.ID)
			}
			return ids
		}

		b := &TaskCollection{ProjectViewID: 4, ProjectID: 1}
		result, _, _, err := b.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		buckets := result.([]*Bucket)
		require.Len(t, buckets, 2)
		assert.Equal(t, []int64{1}, taskIDs(buckets[0].Tasks))
		assert.ElementsMatch(t, []int64{1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 27, 28, 29, 30, 31, 33, 47, 48}, taskIDs(buckets[1].Tasks))

		single := &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: "bucket_id = 0"}
		result, _, _, err = single.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		assert.Equal(t, []int64{1}, taskIDs(result.([]*Task)))

		single = &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: "bucket_id = 1"}
		result, _, _, err = single.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		assert.ElementsMatch(t, []int64{1, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 27, 28, 29, 30, 31, 33, 47, 48}, taskIDs(result.([]*Task)))
	})
	t.Run("filter mode empty bucket filter is rejected under or", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		view := &ProjectView{
			ID:                      4,
			ProjectID:               1,
			Title:                   "Kanban",
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeFilter,
			BucketConfiguration: []*ProjectViewBucketConfiguration{
				{Title: "Labelled", Filter: &TaskCollection{Filter: "labels in 4"}},
				{Title: "Everything", Filter: &TaskCollection{}},
			},
		}
		require.NoError(t, view.Update(s, testuser))

		for _, filter := range []string{"bucket_id = 0 || bucket_id = 1", "bucket_id = 1 || bucket_id = 0", "(bucket_id = 1) || bucket_id = 0"} {
			tc := &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: filter}
			_, _, _, err := tc.ReadAll(s, testuser, "", -1, 0)
			assert.True(t, IsErrInvalidFilterExpression(err), "%s: %v", filter, err)
		}

		tc := &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: "bucket_id = 1"}
		result, _, _, err := tc.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		ids := []int64{}
		for _, task := range result.([]*Task) {
			ids = append(ids, task.ID)
		}
		assert.ElementsMatch(t, []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 27, 28, 29, 30, 31, 33, 47, 48}, ids)
	})
	t.Run("repeated bucket_id refs count toward the filter size cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		bucketFilter := strings.Repeat("priority > 0 || ", 64) + "priority > 0"
		view := &ProjectView{
			ID:                      4,
			ProjectID:               1,
			Title:                   "Kanban",
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeFilter,
			BucketConfiguration: []*ProjectViewBucketConfiguration{
				{Title: "Long", Filter: &TaskCollection{Filter: bucketFilter}},
			},
		}
		require.NoError(t, view.Update(s, testuser))

		filter := strings.Repeat("bucket_id = 0 || ", maxFilterBytes/len(bucketFilter)) + "bucket_id = 0"
		require.Less(t, len(filter), maxFilterBytes)

		tc := &TaskCollection{ProjectViewID: 4, ProjectID: 1, Filter: filter}
		_, _, _, err := tc.ReadAll(s, testuser, "", -1, 0)
		assert.True(t, IsErrFilterTooComplex(err))
	})
	t.Run("bucket list leaves count empty without expand", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ProjectViewID: 4, ProjectID: 1}
		result, _, _, err := b.ReadAll(s, &user.User{ID: 1}, "", 0, 0)
		require.NoError(t, err)

		for _, bucket := range result.([]*Bucket) {
			assert.Equal(t, int64(0), bucket.Count, "bucket %d", bucket.ID)
		}
	})
	t.Run("bucket list fills count with expand", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		testuser := &user.User{ID: 1}
		tc := &TaskCollection{ProjectViewID: 4, ProjectID: 1}
		withTasks, _, _, err := tc.ReadAll(s, testuser, "", -1, 0)
		require.NoError(t, err)
		expected := map[int64]int64{}
		for _, b := range withTasks.([]*Bucket) {
			expected[b.ID] = b.Count
		}

		b := &Bucket{ProjectViewID: 4, ProjectID: 1, Expand: BucketExpandableCount}
		result, _, _, err := b.ReadAll(s, testuser, "", 0, 0)
		require.NoError(t, err)

		buckets := result.([]*Bucket)
		require.Len(t, buckets, 3)
		assert.Equal(t, int64(11), buckets[0].Count)
		for _, bucket := range buckets {
			assert.Equal(t, expected[bucket.ID], bucket.Count, "bucket %d", bucket.ID)
		}
	})
}

func TestBucket_Delete(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{
			ID:            2, // The second bucket only has 3 tasks
			ProjectID:     1,
			ProjectViewID: 4,
		}
		err := b.Delete(s, u)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		// Assert all tasks have been moved to bucket 1 as that one is the first
		tasks := []*TaskBucket{}
		err = s.Where("bucket_id = ?", 1).Find(&tasks)
		require.NoError(t, err)
		assert.Len(t, tasks, 14)
		db.AssertMissing(t, "buckets", map[string]interface{}{
			"id":              2,
			"project_view_id": 4,
		})
	})
	t.Run("last bucket in project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{
			ID:            34,
			ProjectID:     18,
			ProjectViewID: 72,
		}
		err := b.Delete(s, u)
		require.Error(t, err)
		assert.True(t, IsErrCannotRemoveLastBucket(err))
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "buckets", map[string]interface{}{
			"id":              34,
			"project_view_id": 72,
		}, false)
	})
	t.Run("done bucket should be reset", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{
			ID:            3,
			ProjectID:     1,
			ProjectViewID: 4,
		}
		err := b.Delete(s, u)
		require.NoError(t, err)

		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "project_views", map[string]interface{}{
			"id":             b.ProjectViewID,
			"done_bucket_id": 0,
		}, false)
	})
}

// GHSA-p697-wq4x-grpj
func TestBucket_Create(t *testing.T) {
	u := &user.User{ID: 1}

	fillView := func(t *testing.T, s *xorm.Session, viewID int64, upTo int) {
		t.Helper()
		existing, err := s.Where("project_view_id = ?", viewID).Count(&Bucket{})
		require.NoError(t, err)
		for i := int(existing); i < upTo; i++ {
			_, err = s.Insert(&Bucket{Title: "filler", ProjectViewID: viewID, CreatedByID: u.ID})
			require.NoError(t, err)
		}
	}

	t.Run("below the cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		fillView(t, s, 4, maxBucketsPerView-1)
		b := &Bucket{
			Title:         "last one",
			ProjectID:     1,
			ProjectViewID: 4,
		}
		can, err := b.CanCreate(s, u)
		require.NoError(t, err)
		require.True(t, can)
		require.NoError(t, b.Create(s, u))
	})
	t.Run("at the cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		fillView(t, s, 4, maxBucketsPerView)
		b := &Bucket{
			Title:         "one too many",
			ProjectID:     1,
			ProjectViewID: 4,
		}
		can, err := b.CanCreate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrTooManyBuckets(err))
		assert.False(t, can)
	})
	t.Run("at the cap without permission", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		fillView(t, s, 4, maxBucketsPerView)
		b := &Bucket{
			ProjectID:     1,
			ProjectViewID: 4,
		}
		can, err := b.CanCreate(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, can)
	})
	t.Run("create itself is uncapped for import and duplication", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		fillView(t, s, 4, maxBucketsPerView)
		b := &Bucket{
			Title:         "imported",
			ProjectViewID: 4,
		}
		require.NoError(t, b.Create(s, u))
		count, err := s.Where("project_view_id = ?", 4).Count(&Bucket{})
		require.NoError(t, err)
		assert.Equal(t, int64(maxBucketsPerView+1), count)
	})
}

func TestBucket_Update(t *testing.T) {

	testAndAssertBucketUpdate := func(t *testing.T, b *Bucket, s *xorm.Session) {
		err := b.Update(s, &user.User{ID: 1})
		require.NoError(t, err)

		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "buckets", map[string]interface{}{
			"id":    1,
			"title": b.Title,
			"limit": b.Limit,
		}, false)
	}

	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{
			ID:            1,
			Title:         "New Name",
			Limit:         2,
			ProjectViewID: 4,
		}

		testAndAssertBucketUpdate(t, b, s)
	})
	t.Run("reset limit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{
			ID:            1,
			Title:         "testbucket1",
			Limit:         0,
			ProjectViewID: 4,
		}

		testAndAssertBucketUpdate(t, b, s)
	})
}

func TestBucket_CanCreate(t *testing.T) {
	t.Run("archived through parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ProjectID: 21, ProjectViewID: 84}
		_, err := b.CanCreate(s, &user.User{ID: 1})
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("archived individually", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ProjectID: 22, ProjectViewID: 88}
		_, err := b.CanCreate(s, &user.User{ID: 1})
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("not archived", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ProjectID: 1, ProjectViewID: 4}
		can, err := b.CanCreate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("no permission", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ProjectID: 1, ProjectViewID: 4}
		can, err := b.CanCreate(s, &user.User{ID: 2})
		require.NoError(t, err)
		assert.False(t, can)
	})
}

func TestBucket_CanUpdate(t *testing.T) {
	t.Run("archived through parent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ID: 19, ProjectID: 21, ProjectViewID: 84}
		_, err := b.CanUpdate(s, &user.User{ID: 1})
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("archived individually", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ID: 20, ProjectID: 22, ProjectViewID: 88}
		_, err := b.CanUpdate(s, &user.User{ID: 1})
		assert.True(t, IsErrProjectIsArchived(err))
	})
	t.Run("not archived", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ID: 1, ProjectID: 1, ProjectViewID: 4}
		can, err := b.CanUpdate(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("bucket of another view in the same project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Bucket 1 lives on view 4; view 1 is another view of project 1.
		b := &Bucket{ID: 1, ProjectID: 1, ProjectViewID: 1}
		can, err := b.CanUpdate(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrBucketDoesNotBelongToProject(err))
		assert.False(t, can)
	})
}

func TestBucket_CanDelete(t *testing.T) {
	t.Run("bucket of the url view", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ID: 1, ProjectID: 1, ProjectViewID: 4}
		can, err := b.CanDelete(s, &user.User{ID: 1})
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("bucket of another view in the same project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ID: 1, ProjectID: 1, ProjectViewID: 1}
		can, err := b.CanDelete(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrBucketDoesNotBelongToProject(err))
		assert.False(t, can)
	})
	t.Run("no write access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		b := &Bucket{ID: 1, ProjectID: 1, ProjectViewID: 4}
		can, err := b.CanDelete(s, &user.User{ID: 15})
		require.NoError(t, err)
		assert.False(t, can)
	})
}
