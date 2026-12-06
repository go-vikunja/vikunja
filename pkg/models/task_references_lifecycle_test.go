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
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func upsertTaskReferenceAndDispatch(t *testing.T, ref *TaskReference, a web.Auth) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	require.NoError(t, ref.Update(s, a))
	require.NoError(t, s.Commit())
	events.DispatchPending(context.Background(), s)
}

func TestTaskReference_Events(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("new url dispatches created", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		events.ClearDispatchedEvents()

		upsertTaskReferenceAndDispatch(t, &TaskReference{TaskID: 1, URL: "https://example.com/new", Title: "New"}, u)

		dispatched := events.GetDispatchedEvents((&TaskReferenceCreatedEvent{}).Name())
		require.Len(t, dispatched, 1)
		ev := dispatched[0].(*TaskReferenceCreatedEvent)
		assert.Equal(t, int64(1), ev.Task.ID)
		assert.Equal(t, "https://example.com/new", ev.Reference.URL)
		assert.Equal(t, int64(1), ev.Doer.ID)
		assert.Empty(t, events.GetDispatchedEvents((&TaskReferenceUpdatedEvent{}).Name()))
	})

	t.Run("changed reference dispatches updated", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		events.ClearDispatchedEvents()

		upsertTaskReferenceAndDispatch(t, &TaskReference{
			TaskID:   1,
			URL:      "https://github.com/go-vikunja/vikunja/pull/1",
			Title:    "Add task references",
			Provider: "github",
			Kind:     "pull_request",
			Status:   &TaskReferenceStatus{Label: "merged", Tone: TaskReferenceStatusToneSuccess},
		}, u)

		dispatched := events.GetDispatchedEvents((&TaskReferenceUpdatedEvent{}).Name())
		require.Len(t, dispatched, 1)
		ev := dispatched[0].(*TaskReferenceUpdatedEvent)
		assert.Equal(t, int64(1), ev.Reference.ID)
		require.NotNil(t, ev.Reference.Status)
		assert.Equal(t, "merged", ev.Reference.Status.Label)
		assert.WithinDuration(t, time.Now(), ev.Reference.Updated, time.Minute)
		assert.Empty(t, events.GetDispatchedEvents((&TaskReferenceCreatedEvent{}).Name()))
	})

	t.Run("unchanged reference dispatches nothing and keeps updated", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		events.ClearDispatchedEvents()

		ref := &TaskReference{
			TaskID:   1,
			URL:      "https://GITHUB.com/go-vikunja/vikunja/pull/1",
			Title:    "Add task references",
			Provider: "GitHub",
			Kind:     "pull_request",
			Status:   &TaskReferenceStatus{Label: "open", Tone: TaskReferenceStatusToneInfo},
		}
		upsertTaskReferenceAndDispatch(t, ref, u)

		assert.Equal(t, int64(1), ref.ID)
		assert.Equal(t, 2024, ref.Updated.Year())
		require.NotNil(t, ref.CreatedBy)
		assert.Empty(t, events.GetDispatchedEvents((&TaskReferenceCreatedEvent{}).Name()))
		assert.Empty(t, events.GetDispatchedEvents((&TaskReferenceUpdatedEvent{}).Name()))
	})

	t.Run("delete dispatches deleted", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		events.ClearDispatchedEvents()
		s := db.NewSession()
		defer s.Close()

		share := &LinkSharing{ID: 2, ProjectID: 1, Permission: PermissionWrite}
		require.NoError(t, (&TaskReference{ID: 1, TaskID: 1}).Delete(s, share))
		require.NoError(t, s.Commit())
		events.DispatchPending(context.Background(), s)

		dispatched := events.GetDispatchedEvents((&TaskReferenceDeletedEvent{}).Name())
		require.Len(t, dispatched, 1)
		ev := dispatched[0].(*TaskReferenceDeletedEvent)
		assert.Equal(t, int64(1), ev.Reference.ID)
		assert.Equal(t, "https://github.com/go-vikunja/vikunja/pull/1", ev.Reference.URL)
		require.NotNil(t, ev.Doer)
		assert.Equal(t, share.GetID(), ev.Doer.ID)
	})
}

func TestTaskReference_Lifecycle(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("hard deleting a task deletes its references", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, hardDeleteTask(s, &Task{ID: 1, ProjectID: 1}))
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 0)
		db.AssertExists(t, "task_references", map[string]interface{}{"id": 3}, false)
	})

	t.Run("trashing a task keeps its references for restore", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, (&Task{ID: 1}).Delete(s, u))
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 2)
	})

	t.Run("duplicating a task copies its references", func(t *testing.T) {
		files.InitTestFileFixtures(t)
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		td := &TaskDuplicate{TaskID: 1}
		require.NoError(t, td.Create(s, u))
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_references", builder.Eq{"task_id": td.Task.ID}, 2)
		db.AssertExists(t, "task_references", map[string]interface{}{
			"task_id":       td.Task.ID,
			"url":           "https://github.com/go-vikunja/vikunja/pull/1",
			"status_label":  "open",
			"status_tone":   "info",
			"created_by_id": 1,
		}, false)
		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 2)
	})

	t.Run("duplicating a project copies the references of its tasks", func(t *testing.T) {
		files.InitTestFileFixtures(t)
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		pd := &ProjectDuplicate{ProjectID: 1}
		can, err := pd.CanCreate(s, u)
		require.NoError(t, err)
		require.True(t, can)
		require.NoError(t, pd.Create(s, u))
		require.NoError(t, s.Commit())

		task := &Task{}
		has, err := s.Where("project_id = ? AND title = ?", pd.Project.ID, "task #1").Get(task)
		require.NoError(t, err)
		require.True(t, has)
		db.AssertCount(t, "task_references", builder.Eq{"task_id": task.ID}, 2)
	})

	t.Run("the user data export includes references", func(t *testing.T) {
		files.InitTestFileFixtures(t)
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		exporter := &user.User{Username: "reference-exporter", Email: "reference-exporter@example.com"}
		_, err := s.Insert(exporter)
		require.NoError(t, err)
		project := &Project{Title: "references export"}
		require.NoError(t, CreateProject(s, project, exporter, true, true))
		task := &Task{Title: "with references", ProjectID: project.ID}
		require.NoError(t, task.Create(s, exporter))
		for _, ref := range []*TaskReference{
			{TaskID: task.ID, URL: "https://github.com/a/b/pull/1", Title: "PR", Status: &TaskReferenceStatus{Label: "open", Tone: TaskReferenceStatusToneInfo}},
			{TaskID: task.ID, URL: "https://drive.google.com/file/d/abc", Title: "Doc"},
		} {
			require.NoError(t, ref.Update(s, exporter))
		}

		_, err = ExportUserData(s, exporter)
		require.NoError(t, err)
		exportFile, err := GetUserDataExportFile(s, exporter)
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		require.NoError(t, OpenUserDataExportFile(exportFile))
		archive, err := io.ReadAll(exportFile.File)
		require.NoError(t, err)
		_ = exportFile.File.Close()

		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		require.NoError(t, err)
		f, err := zr.Open("data.json")
		require.NoError(t, err)
		data, err := io.ReadAll(f)
		require.NoError(t, err)

		var projects []struct {
			Tasks []struct {
				ID         int64 `json:"id"`
				References []struct {
					URL    string `json:"url"`
					Status *struct {
						Label string `json:"label"`
						Tone  string `json:"tone"`
					} `json:"status"`
				} `json:"references"`
			} `json:"tasks"`
		}
		require.NoError(t, json.Unmarshal(data, &projects))

		found := false
		for _, p := range projects {
			for _, exported := range p.Tasks {
				if exported.ID != task.ID {
					continue
				}
				found = true
				require.Len(t, exported.References, 2)
				assert.Equal(t, "https://github.com/a/b/pull/1", exported.References[0].URL)
				require.NotNil(t, exported.References[0].Status)
				assert.Equal(t, "info", exported.References[0].Status.Tone)
				assert.Equal(t, "https://drive.google.com/file/d/abc", exported.References[1].URL)
			}
		}
		assert.True(t, found, "the task must be in the export")
	})
}
