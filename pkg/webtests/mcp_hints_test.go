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
