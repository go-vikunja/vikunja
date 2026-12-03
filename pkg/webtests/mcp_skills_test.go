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
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const skillsExtension = "io.modelcontextprotocol/skills"

func (c *mcpClient) skillURIs() []string {
	c.t.Helper()
	res := c.rpc("skills/list", map[string]any{})
	require.NotContains(c.t, res, "error", res)
	var uris []string
	for _, s := range res["result"].(map[string]any)["skills"].([]any) {
		uris = append(uris, s.(map[string]any)["uri"].(string))
	}
	return uris
}

func (c *mcpClient) promptNames() []string {
	c.t.Helper()
	res := c.rpc("prompts/list", map[string]any{})
	require.NotContains(c.t, res, "error", res)
	var names []string
	for _, p := range res["result"].(map[string]any)["prompts"].([]any) {
		names = append(names, p.(map[string]any)["name"].(string))
	}
	return names
}

func (c *mcpClient) serverCapabilities() map[string]any {
	c.t.Helper()
	rec := c.post(initializeBody)
	require.Equal(c.t, http.StatusOK, rec.Code, rec.Body.String())
	return readMCPJSON(c.t, rec.Body.String())["result"].(map[string]any)["capabilities"].(map[string]any)
}

func TestMCP_Skills_AllScopesSeeEverySkill(t *testing.T) {
	c := newAllScopesMCPClient(t)
	caps := c.serverCapabilities()
	assert.Contains(t, caps["extensions"], skillsExtension)
	assert.Contains(t, caps, "resources")
	assert.ElementsMatch(t, []string{
		"skill://brain-dump/SKILL.md",
		"skill://plan-my-day/SKILL.md",
		"skill://tidy-board/SKILL.md",
		"skill://weekly-review/SKILL.md",
	}, c.skillURIs())
	assert.ElementsMatch(t, []string{"brain-dump", "plan-my-day", "tidy-board", "weekly-review"}, c.promptNames())

	read := c.rpc("resources/read", map[string]any{"uri": "skill://plan-my-day/references/conventions.md"})
	require.NotContains(t, read, "error", read)
	contents := read["result"].(map[string]any)["contents"].([]any)
	assert.Contains(t, contents[0].(map[string]any)["text"], "# Working with Vikunja")

	prompt := c.rpc("prompts/get", map[string]any{
		"name":      "tidy-board",
		"arguments": map[string]string{"project": "Inbox"},
	})
	require.NotContains(t, prompt, "error", prompt)
	assert.Contains(t, prompt["result"].(map[string]any)["messages"].([]any)[0].(map[string]any)["content"].(map[string]any)["text"], "Inbox")
}

func TestMCP_Skills_HiddenWithoutTheirTools(t *testing.T) {
	c := newMCPClientWithout(t, []string{"other:user"})
	assert.ElementsMatch(t, []string{"skill://tidy-board/SKILL.md"}, c.skillURIs())
	assert.ElementsMatch(t, []string{"tidy-board"}, c.promptNames())

	got := c.rpc("skills/get", map[string]any{"uri": "skill://plan-my-day/SKILL.md"})
	require.Contains(t, got, "error", got)
	assert.InDelta(t, -32602, got["error"].(map[string]any)["code"], 0)
	read := c.rpc("resources/read", map[string]any{"uri": "skill://plan-my-day/SKILL.md"})
	assert.Contains(t, read, "error", read)
}

func TestMCP_Skills_NotAdvertisedWithoutAnySkill(t *testing.T) {
	c := newMCPClient(t, mcpOnlyToken)
	caps := c.serverCapabilities()
	assert.NotContains(t, caps, "extensions")
	rec := c.post(`{"jsonrpc":"2.0","id":2,"method":"skills/list","params":{}}`)
	assert.Contains(t, rec.Body.String(), `"skills/list" unsupported`)
}
