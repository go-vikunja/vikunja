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

package kaneo

import (
	"testing"

	"code.vikunja.io/api/pkg/models"
	"github.com/stretchr/testify/require"
)

func TestKaneoConvert(t *testing.T) {
	c := testClient(t, fixtureServer(t))
	ws, err := fetchAll(t.Context(), c)
	require.NoError(t, err)
	archive := ws[0].Projects[1].Tasks[0]
	ws[0].Projects[0].Relations = append(ws[0].Projects[0].Relations, relation{SourceTaskID: "akxxe136l5wlzsd9cdyow77h", TargetTaskID: archive.ID, RelationType: "related"})
	ps, err := convert(ws, c, testSpool(t), unlimitedStorage)
	require.NoError(t, err)
	require.Len(t, ps, 4)
	require.Equal(t, "Studio", ps[3].Title)
	parent, board, archived := ps[0], ps[1], ps[2]
	require.Equal(t, "Acme", parent.Title)
	require.Equal(t, parent.ID, *board.ParentProjectID)
	require.Len(t, board.Buckets, 4)
	require.Equal(t, "To Do", board.Buckets[0].Title)
	tasks := map[string]*models.TaskWithComments{}
	for _, task := range board.Tasks {
		tasks[task.Title] = task
	}
	pt := tasks["Parent task"]
	require.EqualValues(t, 3, pt.Priority)
	require.EqualValues(t, 4, tasks["Child task"].Priority)
	require.EqualValues(t, 2, tasks["weekly 2"].Priority)
	require.EqualValues(t, 1, tasks["daily 3"].Priority)
	require.Zero(t, tasks["Done task"].Priority)
	require.Equal(t, "2026-12-24", pt.DueDate.Format("2006-01-02"))
	require.Equal(t, "2026-12-01", pt.StartDate.Format("2006-01-02"))
	require.True(t, tasks["Done task"].Done)
	require.False(t, tasks["weekly 2"].Done)
	require.Equal(t, board.Buckets[3].ID, tasks["Done task"].BucketID)
	require.Contains(t, pt.Description, "https://example.com/spec")
	require.Contains(t, pt.Description, "Release")
	require.Contains(t, pt.Description, "Winter")
	require.Equal(t, archived.Tasks[0].Labels[0].Title, pt.Labels[0].Title)
	require.Equal(t, pt.ID, tasks["Done task"].RelatedTasks[models.RelationKindBlocking][0].ID)
	require.Len(t, pt.RelatedTasks[models.RelationKindRelated], 2)
	require.Equal(t, archived.Tasks[0].ID, pt.RelatedTasks[models.RelationKindRelated][1].ID)
	require.EqualValues(t, 3*86400, tasks["daily 3"].RepeatAfter)
	require.EqualValues(t, 14*86400, tasks["weekly 2"].RepeatAfter)
	require.Equal(t, models.TaskRepeatModeMonth, tasks["monthly 1"].RepeatMode)
	for _, name := range []string{"weekly 1", "monthly 2", "yearly 1"} {
		require.Zero(t, tasks[name].RepeatAfter)
		require.Zero(t, tasks[name].RepeatMode)
	}
}

func TestKaneoConvertWithoutFinalColumn(t *testing.T) {
	ws := []workspace{{Projects: []project{{
		Name:    "Board",
		Columns: []column{{Slug: "a", Name: "A", Position: 1}, {Slug: "b", Name: "B", Position: 2}},
		Tasks:   []*task{{ID: "t1", Title: "Archived", Status: "archived"}},
	}}}}
	ps, err := convert(ws, nil, nil, unlimitedStorage)
	require.NoError(t, err)
	require.Equal(t, ps[1].Buckets[1].ID, ps[1].Tasks[0].BucketID)
}
