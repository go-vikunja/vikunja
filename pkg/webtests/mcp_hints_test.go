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
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func doActionText(t *testing.T, c *mcpClient, args map[string]any) string {
	t.Helper()
	res := c.callTool("do_action", args)
	require.Equal(t, true, res["isError"], "%v", res)
	return toolResultText(t, res)
}

func TestMCP_Hints_DirectCallOfCatalogActionShowsDoAction(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("task_labels_create", map[string]any{
		"task":     1,
		"label_id": 7,
	})
	assert.Equal(t, true, res["isError"])
	assert.Contains(t, toolResultText(t, res), `"task_labels_create" is not a direct tool; call do_action with {"action": "task_labels_create", "arguments": {...}}`)
}

func TestMCP_Hints_DirectCallOfUnknownOrUnauthorizedStaysUnknownTool(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	for _, name := range []string{
		"nope",
		"teams_members_add",
	} {
		resp := c.rpc("tools/call", map[string]any{
			"name":      name,
			"arguments": map[string]any{},
		})
		require.Contains(t, resp, "error", name)
		msg := resp["error"].(map[string]any)["message"].(string)
		assert.Contains(t, msg, "unknown tool", name)
		assert.NotContains(t, msg, "do_action", name)
	}
}

func TestMCP_Hints_FlattenedAndWrongKeyPointToArguments(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	for _, args := range []map[string]any{
		{
			"action":   "task_labels_create",
			"task":     1,
			"label_id": 7,
		},
		{
			"action": "task_labels_create",
			"params": map[string]any{"task": 1},
		},
	} {
		text := doActionText(t, c, args)
		assert.Contains(t, text, `put the action's parameters under "arguments"`)
		assert.Contains(t, text, `{"action": "<name>", "arguments": {...}}`)
	}
}

func TestMCP_Hints_StringifiedArguments(t *testing.T) {
	text := doActionText(t, newMCPClient(t, mcpFullToken), map[string]any{
		"action":    "task_labels_list",
		"arguments": `{"task":1}`,
	})
	assert.Contains(t, text, `"arguments" must be a JSON object, not a string containing JSON`)
}

func TestMCP_Hints_UnknownActionSuggestsNormalisedName(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	text := doActionText(t, c, map[string]any{
		"action":    "Task-Labels-List",
		"arguments": map[string]any{"task": 1},
	})
	assert.Contains(t, text, "tool not found")
	assert.Contains(t, text, "did you mean task_labels_list?")
	text = doActionText(t, c, map[string]any{
		"action":    "frobnicate",
		"arguments": map[string]any{},
	})
	assert.Contains(t, text, "tool not found")
	assert.Contains(t, text, `call find_action with no arguments to list actions`)
	assert.NotContains(t, text, "did you mean")
}

func TestMCP_Hints_DidYouMeanDoesNotLeakUnauthorizedActions(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	text := doActionText(t, c, map[string]any{
		"action":    "teams-members-add",
		"arguments": map[string]any{},
	})
	assert.NotContains(t, text, "teams_members_add")
	assert.NotContains(t, text, "did you mean")
	assert.Contains(t, text, "find_action")
}

func TestMCP_Hints_FindActionOfDirectToolSaysCallDirectly(t *testing.T) {
	var out struct {
		Hint string `json:"hint"`
	}
	args := map[string]any{"action": "Tasks-Bulk-Create"}
	toolResultJSON(t, newAllScopesMCPClient(t).callTool("find_action", args), &out)
	assert.Equal(t, "tasks_bulk_create is a direct tool; call it directly (its input schema is in tools/list).", out.Hint)

	toolResultJSON(t, newMCPClient(t, mcpFullToken).callTool("find_action", args), &out)
	assert.NotContains(t, out.Hint, "tasks_bulk_create")
	assert.Contains(t, out.Hint, "No action matched. Call find_action with no arguments")
}

func TestMCP_Hints_InvalidActionArgumentsListAcceptedNames(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	text := doActionText(t, c, map[string]any{
		"action":    "project_tasks_list",
		"arguments": map[string]any{"project_id": 1},
	})
	assert.Regexp(t, `accepted arguments: project \(required\)`, text)
	assert.Contains(t, text, `find_action {"action": "project_tasks_list"}`)
}

func TestMCP_Hints_InvalidDirectToolArgumentsListAcceptedNames(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("tasks_read", map[string]any{
		"task":  1,
		"bogus": true,
	})
	text := toolResultText(t, res)
	assert.Contains(t, text, "accepted arguments: task (required)")
	assert.NotContains(t, text, "find_action")
}

func TestMCP_Hints_EveryAdvertisedAreaWorksAsResource(t *testing.T) {
	c := newAllScopesMCPClient(t)
	desc := c.toolDescription("find_action")
	m := regexp.MustCompile(`for: (.*?)\. Returns`).FindStringSubmatch(desc)
	require.Len(t, m, 2, desc)
	areas := strings.Split(m[1], ", ")
	require.NotEmpty(t, areas)
	for _, area := range areas {
		assert.NotEmpty(t, findActions(t, c, map[string]any{"resource": area}), "resource %q", area)
	}
	assert.NotEmpty(t, findActions(t, c, map[string]any{"resource": "Sharing"}))
}

func TestMCP_Hints_UnmatchedResourceListsAreas(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	var out struct {
		Hint string `json:"hint"`
	}
	toolResultJSON(t, c.callTool("find_action", map[string]any{"resource": "nope"}), &out)
	assert.Contains(t, out.Hint, "Areas: labels, sharing, tasks")
}
