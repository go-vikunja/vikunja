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
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

// Every field of Task belongs either here or in TaskRecord.
var taskFieldsNotInRecord = []string{
	"is_favorite",
	"is_unread",
	"subscription",
	"bucket_id",
	"buckets",
	"position",
	"positions",
	"related_tasks",
	"reactions",
	"comments",
	"comment_count",
	"time_entries_count",
	"deleted_at",
	"deleted_by",
}

func jsonFieldTypes(t *testing.T, v any) map[string]reflect.Type {
	t.Helper()
	fields := map[string]reflect.Type{}
	for f := range reflect.TypeOf(v).Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		require.NotEmpty(t, name, "%s needs a json name", f.Name)
		fields[name] = f.Type
	}
	return fields
}

func toJSONMap(t *testing.T, v any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	m := map[string]any{}
	require.NoError(t, json.Unmarshal(raw, &m))
	return m
}

func placementsByView(placements []*TaskPlacement) map[int64]TaskPlacement {
	byView := make(map[int64]TaskPlacement, len(placements))
	for _, p := range placements {
		byView[p.ProjectViewID] = *p
	}
	return byView
}

func TestTaskRecord_MatchesTaskJSON(t *testing.T) {
	expected := jsonFieldTypes(t, Task{})
	for _, name := range taskFieldsNotInRecord {
		require.Contains(t, expected, name)
		delete(expected, name)
	}

	assert.Equal(t, expected, jsonFieldTypes(t, TaskRecord{}))
}

func TestLoadTaskRecord(t *testing.T) {
	setup := func(t *testing.T) *xorm.Session {
		t.Helper()
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		t.Cleanup(func() { _ = s.Close() })
		return s
	}

	t.Run("equals what the api returns", func(t *testing.T) {
		// 1: labels and attachments, 2: reminders and done, 30: assignees
		for _, taskID := range []int64{1, 2, 30} {
			s := setup(t)
			task := &Task{ID: taskID}
			require.NoError(t, task.ReadOne(s, &user.User{ID: 1}))
			fromAPI := toJSONMap(t, task)

			record, _, err := LoadTaskRecord(s, taskID)
			require.NoError(t, err)
			require.NotNil(t, record)

			for name, value := range toJSONMap(t, record) {
				if fromAPI[name] == nil {
					assert.Equal(t, []any{}, value, "task %d %s", taskID, name)
					continue
				}
				assert.Equal(t, fromAPI[name], value, "task %d %s", taskID, name)
			}
		}
	})

	t.Run("loads the collections", func(t *testing.T) {
		s := setup(t)

		record, _, err := LoadTaskRecord(s, 1)
		require.NoError(t, err)
		require.NotNil(t, record)
		assert.Len(t, record.Labels, 1)
		assert.Len(t, record.Attachments, 3)
		assert.Equal(t, int64(1), record.CreatedBy.ID)
		assert.Equal(t, "TEST1-1", record.Identifier)

		record, _, err = LoadTaskRecord(s, 2)
		require.NoError(t, err)
		assert.Len(t, record.Reminders, 2)

		record, _, err = LoadTaskRecord(s, 30)
		require.NoError(t, err)
		assert.Len(t, record.Assignees, 2)
	})

	t.Run("exposes no email", func(t *testing.T) {
		s := setup(t)
		for _, taskID := range []int64{1, 30, 35} {
			record, _, err := LoadTaskRecord(s, taskID)
			require.NoError(t, err)
			require.NotNil(t, record)
			raw, err := json.Marshal(record)
			require.NoError(t, err)
			assert.NotContains(t, string(raw), `"email"`)
		}
	})

	t.Run("sends empty collections as arrays", func(t *testing.T) {
		s := setup(t)
		record, _, err := LoadTaskRecord(s, 3)
		require.NoError(t, err)

		fields := toJSONMap(t, record)
		for _, name := range []string{
			"labels",
			"assignees",
			"attachments",
			"reminders",
		} {
			assert.Equal(t, []any{}, fields[name], name)
		}
	})

	t.Run("missing and trashed tasks have no record", func(t *testing.T) {
		s := setup(t)
		for _, taskID := range []int64{0, 51, 99999} {
			record, placements, err := LoadTaskRecord(s, taskID)
			require.NoError(t, err)
			assert.Nil(t, record)
			assert.Nil(t, placements)
		}
	})
}

func TestLoadTaskRecord_Placements(t *testing.T) {
	setup := func(t *testing.T) *xorm.Session {
		t.Helper()
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		t.Cleanup(func() { _ = s.Close() })
		return s
	}
	load := func(t *testing.T, s *xorm.Session) []*TaskPlacement {
		t.Helper()
		_, placements, err := LoadTaskRecord(s, 1)
		require.NoError(t, err)
		return placements
	}

	t.Run("combines position and bucket per view", func(t *testing.T) {
		s := setup(t)
		_, err := s.Insert(&TaskPosition{
			TaskID:        1,
			ProjectViewID: 4,
			Position:      42,
		})
		require.NoError(t, err)

		placements := load(t, s)
		assert.Len(t, placements, 5)
		assert.Equal(t, map[int64]TaskPlacement{
			1: {
				ProjectViewID: 1,
				Position:      2,
			},
			2:   {ProjectViewID: 2},
			3:   {ProjectViewID: 3},
			161: {ProjectViewID: 161},
			4: {
				ProjectViewID: 4,
				BucketID:      1,
				Position:      42,
			},
		}, placementsByView(placements))
	})

	t.Run("leaves out views of other projects and saved filters", func(t *testing.T) {
		s := setup(t)
		filterView := &ProjectView{
			Title:                   "Filter board",
			ProjectID:               -2,
			ViewKind:                ProjectViewKindKanban,
			BucketConfigurationMode: BucketConfigurationModeManual,
		}
		_, err := s.Insert(filterView)
		require.NoError(t, err)
		for _, viewID := range []int64{5, filterView.ID} {
			_, err = s.Insert(&TaskPosition{
				TaskID:        1,
				ProjectViewID: viewID,
				Position:      7,
			})
			require.NoError(t, err)
			_, err = s.Insert(&TaskBucket{
				TaskID:        1,
				ProjectViewID: viewID,
				BucketID:      4,
			})
			require.NoError(t, err)
		}

		byView := placementsByView(load(t, s))
		assert.Len(t, byView, 5)
		assert.NotContains(t, byView, int64(5))
		assert.NotContains(t, byView, filterView.ID)
	})

	t.Run("leaves out views with filter buckets", func(t *testing.T) {
		s := setup(t)
		_, err := s.ID(4).
			Cols("bucket_configuration_mode").
			Update(&ProjectView{BucketConfigurationMode: BucketConfigurationModeFilter})
		require.NoError(t, err)

		byView := placementsByView(load(t, s))
		assert.Len(t, byView, 4)
		assert.NotContains(t, byView, int64(4))
	})

	t.Run("ignores a leftover bucket in a view without buckets", func(t *testing.T) {
		s := setup(t)
		_, err := s.Insert(&TaskBucket{
			TaskID:        1,
			ProjectViewID: 1,
			BucketID:      2,
		})
		require.NoError(t, err)

		byView := placementsByView(load(t, s))
		require.Contains(t, byView, int64(1))
		assert.Equal(t, int64(0), byView[1].BucketID)
	})

	t.Run("is an empty list in a project without views", func(t *testing.T) {
		s := setup(t)
		_, err := s.Where("project_id = ?", 1).Delete(&ProjectView{})
		require.NoError(t, err)

		placements := load(t, s)
		assert.NotNil(t, placements)
		assert.Empty(t, placements)
	})
}
