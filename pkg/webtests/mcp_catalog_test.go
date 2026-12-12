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
	"slices"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/mcp"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func findActions(t *testing.T, c *mcpClient, args map[string]any) []map[string]any {
	t.Helper()
	var out struct {
		Actions []map[string]any `json:"actions"`
	}
	toolResultJSON(t, c.callTool("find_action", args), &out)
	return out.Actions
}
func TestMCP_Catalog_FindActionFollowsScopes(t *testing.T) {
	var names []string
	for _, a := range findActions(t, newMCPClient(t, mcpFullToken), map[string]any{}) {
		names = append(names, a["name"].(string))
		assert.Nil(t, a["input_schema"])
	}
	assert.Contains(t, names, "task_labels_create")
	assert.Contains(t, names, "project_tasks_list")
	for _, name := range []string{
		"teams_members_add",
		"tasks_create",
		"tokens_create",
	} {
		assert.NotContains(t, names, name)
	}
	assert.NotContains(t, newMCPClient(t, mcpOnlyToken).toolNames(), "find_action")
}

var promotedTools = []string{
	"tasks_bulk_create",
	"tasks_bulk_update",
	"task_bucket_update",
	"project_views_list",
	"buckets_list",
}

func TestMCP_Catalog_BulkAndKanbanToolsAreListedDirectly(t *testing.T) {
	c := newAllScopesMCPClient(t)
	direct := c.toolNames()
	var cataloged []string
	for _, a := range findActions(t, c, map[string]any{}) {
		cataloged = append(cataloged, a["name"].(string))
	}
	for _, name := range promotedTools {
		assert.True(t, direct[name], "%s should be a direct tool", name)
		assert.NotContains(t, cataloged, name)
	}
}
func TestMCP_Catalog_FindActionDescriptionListsAuthorizedAreas(t *testing.T) {
	desc := newMCPClient(t, mcpFullToken).toolDescription("find_action")
	assert.Equal(t, "Discover additional Vikunja actions for: labels, sharing, tasks. Returns only actions your token authorizes; pass action or resource (an area or action-name prefix) for full input schemas. Call with no arguments to list all action names. Invoke them with do_action.", desc)
}
func TestMCP_Catalog_FindActionReturnsSchemas(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	actions := findActions(t, c, map[string]any{"resource": "task_labels"})
	require.Len(t, actions, 3)
	for _, a := range actions {
		assert.NotNil(t, a["input_schema"])
	}
	one := findActions(t, c, map[string]any{"action": "project_tasks_list"})
	require.Len(t, one, 1)
	assert.Contains(t, one[0]["input_schema"].(map[string]any)["properties"], "project")
	assert.Len(t, findActions(t, c, map[string]any{"action": "Project-Tasks-List"}), 1)
}
func TestMCP_Catalog_DoActionRoundTrip(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	res := c.callTool("do_action", map[string]any{
		"action": "task_labels_create",
		"arguments": map[string]any{
			"task":     1,
			"label_id": 7,
		},
	})
	require.NotContains(t, res, "isError", toolResultText(t, res))
	var env map[string]any
	toolResultJSON(t, c.callTool("do_action", map[string]any{
		"action":    "task_labels_list",
		"arguments": map[string]any{"task": 1},
	}), &env)
	assert.NotEmpty(t, env["items"])
	res = c.callTool("do_action", map[string]any{
		"action": "task_labels_delete",
		"arguments": map[string]any{
			"task":  1,
			"label": 7,
		},
	})
	require.NotContains(t, res, "isError", toolResultText(t, res))
}
func TestMCP_Catalog_DoActionCannotEscalate(t *testing.T) {
	c := newMCPClient(t, mcpFullToken)
	for _, action := range []string{
		"teams_members_add",
		"tokens_create",
		"nope",
	} {
		res := c.callTool("do_action", map[string]any{
			"action":    action,
			"arguments": map[string]any{},
		})
		assert.Equal(t, true, res["isError"], action)
	}
	res := c.callTool("do_action", map[string]any{
		"action": "task_labels_create",
		"arguments": map[string]any{
			"task":  1,
			"bogus": 1,
		},
	})
	assert.Equal(t, true, res["isError"])
	assert.Contains(t, toolResultText(t, res), "bogus")
}

// Grants every scope the /routes endpoint offers, so the tool lists it sees are the complete ones.
func newAllScopesMCPClient(t *testing.T) *mcpClient {
	t.Helper()
	return newMCPClientWithout(t, nil)
}

// newMCPClientWithout grants every scope except the excluded group:permission pairs.
func newMCPClientWithout(t *testing.T, excluded []string) *mcpClient {
	t.Helper()
	e, err := setupTestEnv()
	require.NoError(t, err)
	license.SetForTests([]license.Feature{
		license.FeatureAdminPanel,
		license.FeatureTimeTracking,
	})
	t.Cleanup(license.ResetForTests)
	permissions := models.APIPermissions{}
	for group, perms := range models.GetAPITokenRoutes() {
		for perm := range perms {
			if !slices.Contains(excluded, group+":"+perm) {
				permissions[group] = append(permissions[group], perm)
			}
		}
	}
	s := db.NewSession()
	defer s.Close()
	owner, err := user.GetUserByID(s, 1)
	require.NoError(t, err)
	token := &models.APIToken{
		Title:          "all scopes",
		APIPermissions: permissions,
		ExpiresAt:      time.Now().Add(time.Hour),
	}
	require.NoError(t, token.Create(s, owner))
	require.NoError(t, s.Commit())
	return newMCPClientOn(t, e, token.Token)
}

// A tool goes missing when its v2 route is renamed or removed, or when no token scope covers it.
func TestMCP_Catalog_EveryExposedOperationIsReachable(t *testing.T) {
	c := newAllScopesMCPClient(t)
	var reachable []string
	for name := range c.toolNames() {
		if name == "find_action" || name == "do_action" || name == "filter_syntax" {
			continue
		}
		reachable = append(reachable, name)
	}
	for _, a := range findActions(t, c, map[string]any{}) {
		reachable = append(reachable, a["name"].(string))
	}
	assert.ElementsMatch(t, mcp.ExposedToolNames(), reachable)
}

func TestMCP_Catalog_FilterUsersRoundTrip(t *testing.T) {
	c := newAllScopesMCPClient(t)
	res := c.callTool("do_action", map[string]any{
		"action": "filter_users_create",
		"arguments": map[string]any{
			"filter":   1,
			"username": "user2",
		},
	})
	require.NotContains(t, res, "isError", toolResultText(t, res))

	var env map[string]any
	toolResultJSON(t, c.callTool("do_action", map[string]any{
		"action":    "filter_users_list",
		"arguments": map[string]any{"filter": 1},
	}), &env)
	require.Len(t, env["items"], 1)
	assert.Equal(t, "user2", env["items"].([]any)[0].(map[string]any)["username"])

	res = c.callTool("do_action", map[string]any{
		"action": "filter_users_delete",
		"arguments": map[string]any{
			"filter": 1,
			"user":   "user2",
		},
	})
	require.NotContains(t, res, "isError", toolResultText(t, res))
}
