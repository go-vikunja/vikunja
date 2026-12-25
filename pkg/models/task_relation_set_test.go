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
	"fmt"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/require"
	"xorm.io/builder"
	"xorm.io/xorm"
)

func TestTask_SetRelatedTasksByUID(t *testing.T) {
	owner := &user.User{ID: 1}

	setup := func(t *testing.T) (s *xorm.Session, project *Project, base *Task) {
		t.Helper()
		db.LoadAndAssertFixtures(t)
		s = db.NewSession()

		project = &Project{Title: "set-rel project"}
		require.NoError(t, project.Create(s, owner))
		base = &Task{
			Title:     "set-rel base",
			ProjectID: project.ID,
			UID:       "uid-set-rel-base",
		}
		require.NoError(t, base.Create(s, owner))
		require.NoError(t, s.Commit())
		return s, project, base
	}

	createTask := func(t *testing.T, s *xorm.Session, projectID int64, uid string) *Task {
		t.Helper()
		task := &Task{
			Title:     "set-rel " + uid,
			ProjectID: projectID,
			UID:       uid,
		}
		require.NoError(t, task.Create(s, owner))
		return task
	}

	relationCond := func(base, other *Task, kind RelationKind) map[string]interface{} {
		return map[string]interface{}{
			"task_id":       base.ID,
			"other_task_id": other.ID,
			"relation_kind": kind,
		}
	}

	t.Run("replaces the relations of the kinds given", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		kept := createTask(t, s, project.ID, "uid-set-rel-kept")
		stale := createTask(t, s, project.ID, "uid-set-rel-stale")
		related := createTask(t, s, project.ID, "uid-set-rel-related")
		for _, rel := range []*TaskRelation{
			{
				TaskID:       base.ID,
				OtherTaskID:  stale.ID,
				RelationKind: RelationKindParenttask,
			},
			{
				TaskID:       base.ID,
				OtherTaskID:  related.ID,
				RelationKind: RelationKindRelated,
			},
		} {
			require.NoError(t, rel.Create(s, owner))
		}
		require.NoError(t, s.Commit())

		_, err := base.SetRelatedTasksByUID(s, owner, map[RelationKind][]string{
			RelationKindParenttask: {"uid-set-rel-kept"},
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_relations", relationCond(base, kept, RelationKindParenttask), false)
		db.AssertMissing(t, "task_relations", relationCond(base, stale, RelationKindParenttask))
		db.AssertMissing(t, "task_relations", relationCond(stale, base, RelationKindSubtask))
		db.AssertExists(t, "task_relations", relationCond(base, related, RelationKindRelated), false)
	})

	t.Run("an empty uid list clears the kind", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		parent := createTask(t, s, project.ID, "uid-set-rel-parent")
		rel := &TaskRelation{
			TaskID:       base.ID,
			OtherTaskID:  parent.ID,
			RelationKind: RelationKindParenttask,
		}
		require.NoError(t, rel.Create(s, owner))
		require.NoError(t, s.Commit())

		_, err := base.SetRelatedTasksByUID(s, owner, map[RelationKind][]string{RelationKindParenttask: {}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "task_relations", relationCond(base, parent, RelationKindParenttask))
	})

	t.Run("a relation the auth may not delete is skipped", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		reader := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     reader.ID,
			ProjectID:  project.ID,
			Permission: PermissionRead,
		})
		require.NoError(t, err)
		parent := createTask(t, s, project.ID, "uid-set-rel-parent")
		rel := &TaskRelation{
			TaskID:       base.ID,
			OtherTaskID:  parent.ID,
			RelationKind: RelationKindParenttask,
		}
		require.NoError(t, rel.Create(s, owner))
		require.NoError(t, s.Commit())

		_, err = base.SetRelatedTasksByUID(s, reader, map[RelationKind][]string{RelationKindParenttask: {}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_relations", relationCond(base, parent, RelationKindParenttask), false)
	})

	t.Run("a relation to a task the auth cannot read is kept", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		writer := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     writer.ID,
			ProjectID:  project.ID,
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		private := &Project{Title: "set-rel private project"}
		require.NoError(t, private.Create(s, owner))
		hidden := createTask(t, s, private.ID, "uid-set-rel-hidden")
		rel := &TaskRelation{
			TaskID:       base.ID,
			OtherTaskID:  hidden.ID,
			RelationKind: RelationKindParenttask,
		}
		require.NoError(t, rel.Create(s, owner))
		require.NoError(t, s.Commit())

		_, err = base.SetRelatedTasksByUID(s, writer, map[RelationKind][]string{RelationKindParenttask: {}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertExists(t, "task_relations", relationCond(base, hidden, RelationKindParenttask), false)
	})

	// GHSA-g38j-7v97-x298
	t.Run("an inaccessible uid yields a placeholder, never a relation to the foreign task", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()
		writer := &user.User{ID: 2}
		_, err := s.Insert(&ProjectUser{
			UserID:     writer.ID,
			ProjectID:  project.ID,
			Permission: PermissionWrite,
		})
		require.NoError(t, err)
		private := &Project{Title: "set-rel private project"}
		require.NoError(t, private.Create(s, owner))
		foreign := createTask(t, s, private.ID, "uid-set-rel-foreign")
		require.NoError(t, s.Commit())

		_, err = base.SetRelatedTasksByUID(s, writer, map[RelationKind][]string{RelationKindParenttask: {"uid-set-rel-foreign"}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertMissing(t, "task_relations", map[string]interface{}{
			"task_id":       base.ID,
			"other_task_id": foreign.ID,
		})
		db.AssertCount(t, "tasks", builder.Eq{"project_id": private.ID}, 1)
		placeholder := &Task{}
		found, err := s.Where(builder.Eq{
			"project_id": project.ID,
			"title":      "DUMMY-UID-uid-set-rel-foreign",
		}).Get(placeholder)
		require.NoError(t, err)
		require.True(t, found)
		db.AssertExists(t, "task_relations", relationCond(base, placeholder, RelationKindParenttask), false)
	})

	t.Run("an unknown uid yields a placeholder", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()

		_, err := base.SetRelatedTasksByUID(s, owner, map[RelationKind][]string{RelationKindParenttask: {"uid-set-rel-unknown"}})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		placeholder := &Task{}
		found, err := s.Where(builder.Eq{
			"project_id": project.ID,
			"title":      "DUMMY-UID-uid-set-rel-unknown",
		}).Get(placeholder)
		require.NoError(t, err)
		require.True(t, found)
		db.AssertExists(t, "task_relations", relationCond(base, placeholder, RelationKindParenttask), false)
	})

	// GHSA-c934-xjq2-mrg3
	t.Run("duplicate uids create one placeholder", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()

		_, err := base.SetRelatedTasksByUID(s, owner, map[RelationKind][]string{
			RelationKindParenttask: {
				"uid-dup",
				"uid-dup",
				"uid-dup",
			},
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "tasks", builder.Eq{"project_id": project.ID, "title": "DUMMY-UID-uid-dup"}, 1)
	})

	t.Run("placeholders are capped per call", func(t *testing.T) {
		s, _, base := setup(t)
		defer s.Close()

		uids := make([]string, 0, maxRelationPlaceholders+10)
		for i := range maxRelationPlaceholders + 10 {
			uids = append(uids, fmt.Sprintf("uid-fanout-%d", i))
		}
		_, err := base.SetRelatedTasksByUID(s, owner, map[RelationKind][]string{RelationKindParenttask: uids})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "tasks", builder.Like{"title", "DUMMY-UID-uid-fanout-%"}, 50)
	})

	t.Run("existing tasks are linked beyond the placeholder cap", func(t *testing.T) {
		s, project, base := setup(t)
		defer s.Close()

		uids := make([]string, 0, maxRelationPlaceholders+10)
		existingIDs := make([]int64, 0, maxRelationPlaceholders+10)
		for i := range maxRelationPlaceholders + 10 {
			existing := createTask(t, s, project.ID, fmt.Sprintf("uid-existing-%d", i))
			uids = append(uids, existing.UID)
			existingIDs = append(existingIDs, existing.ID)
		}
		require.NoError(t, s.Commit())

		_, err := base.SetRelatedTasksByUID(s, owner, map[RelationKind][]string{RelationKindSubtask: uids})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_relations", builder.And(
			builder.Eq{
				"task_id":       base.ID,
				"relation_kind": RelationKindSubtask,
			},
			builder.In("other_task_id", existingIDs),
		), 60)
	})
}
