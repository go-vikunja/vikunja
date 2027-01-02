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

package webtests

import (
	"testing"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doAction(t *testing.T, c *mcpClient, action string, args map[string]any, dest any) {
	t.Helper()
	callTool(t, c, "do_action", map[string]any{
		"action":    action,
		"arguments": args,
	}, dest)
}

func callTool(t *testing.T, c *mcpClient, name string, args map[string]any, dest any) {
	t.Helper()
	res := c.callTool(name, args)
	require.NotContains(t, res, "isError", toolResultText(t, res))
	if dest != nil {
		toolResultJSON(t, res, dest)
	}
}

func assigneeIDsOf(t *testing.T, c *mcpClient, taskID int64) []float64 {
	t.Helper()
	var task struct {
		Assignees []struct {
			ID float64 `json:"id"`
		} `json:"assignees"`
	}
	toolResultJSON(t, c.callTool("tasks_read", map[string]any{"task": taskID}), &task)
	var ids []float64
	for _, a := range task.Assignees {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestMCP_Bulk_CreateStoresAssignees(t *testing.T) {
	c := newAllScopesMCPClient(t)
	var created struct {
		Tasks []struct {
			ID int64 `json:"id"`
		} `json:"tasks"`
	}
	callTool(t, c, "tasks_bulk_create", map[string]any{
		"project": 1,
		"tasks": []any{
			map[string]any{
				"title":     "bulk assigned",
				"assignees": []any{map[string]any{"id": 1}},
			},
		},
	}, &created)
	require.Len(t, created.Tasks, 1)
	assert.Equal(t, []float64{1}, assigneeIDsOf(t, c, created.Tasks[0].ID))
}

func TestMCP_Bulk_UpdateStoresAssignees(t *testing.T) {
	c := newAllScopesMCPClient(t)
	var created struct {
		Tasks []struct {
			ID int64 `json:"id"`
		} `json:"tasks"`
	}
	callTool(t, c, "tasks_bulk_create", map[string]any{
		"project": 1,
		"tasks":   []any{map[string]any{"title": "bulk to assign"}},
	}, &created)
	require.Len(t, created.Tasks, 1)
	id := created.Tasks[0].ID
	require.Empty(t, assigneeIDsOf(t, c, id))
	callTool(t, c, "tasks_bulk_update", map[string]any{
		"task_ids": []any{id},
		"fields":   []any{"assignees"},
		"values":   map[string]any{"assignees": []any{map[string]any{"id": 1}}},
	}, nil)
	assert.Equal(t, []float64{1}, assigneeIDsOf(t, c, id))
}

func TestMCP_Bulk_LabelReplaceAcceptsLabelID(t *testing.T) {
	c := newAllScopesMCPClient(t)
	doAction(t, c, "task_labels_bulk_replace", map[string]any{
		"task":   1,
		"labels": []any{map[string]any{"id": 7}},
	}, nil)
	var env struct {
		Items []struct {
			ID float64 `json:"id"`
		} `json:"items"`
	}
	doAction(t, c, "task_labels_list", map[string]any{"task": 1}, &env)
	require.Len(t, env.Items, 1)
	assert.InDelta(t, 7, env.Items[0].ID, 0)
}

func TestMCP_Bulk_AssigneesReplaceAcceptsUserID(t *testing.T) {
	c := newAllScopesMCPClient(t)
	doAction(t, c, "task_assignees_bulk", map[string]any{
		"task":      1,
		"assignees": []any{map[string]any{"id": 1}},
	}, nil)
	assert.Equal(t, []float64{1}, assigneeIDsOf(t, c, 1))
}

func TestMCP_Kanban_MoveTaskThroughDirectTools(t *testing.T) {
	c := newAllScopesMCPClient(t)
	var views struct {
		Items []struct {
			ID       int64  `json:"id"`
			ViewKind string `json:"view_kind"`
		} `json:"items"`
	}
	callTool(t, c, "project_views_list", map[string]any{"project": 1}, &views)
	var kanban int64
	for _, v := range views.Items {
		if v.ViewKind == "kanban" {
			kanban = v.ID
		}
	}
	require.NotZero(t, kanban)
	var buckets struct {
		Items []struct {
			ID    int64  `json:"id"`
			Title string `json:"title"`
		} `json:"items"`
	}
	callTool(t, c, "buckets_list", map[string]any{"project": 1, "view": kanban}, &buckets)
	var bucketIDs []int64
	for _, b := range buckets.Items {
		bucketIDs = append(bucketIDs, b.ID)
	}
	require.Contains(t, bucketIDs, int64(1))
	callTool(t, c, "task_bucket_update", map[string]any{
		"project": 1,
		"view":    kanban,
		"bucket":  1,
		"task_id": 3,
	}, nil)
	db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 3, "bucket_id": 1}, false)
}

func TestMCP_Kanban_MoveManyTasksWithOneBulkUpdate(t *testing.T) {
	c := newAllScopesMCPClient(t)
	callTool(t, c, "tasks_bulk_update", map[string]any{
		"task_ids":    []any{3, 4},
		"bucket_move": map[string]any{"bucket_id": 1},
	}, nil)
	for _, id := range []int64{3, 4} {
		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": id, "bucket_id": 1}, false)
	}
}
