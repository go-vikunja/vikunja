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

package mcp

import (
	"context"
	"regexp"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func loadTestSkills(t *testing.T) []*skill {
	t.Helper()
	loaded, err := loadSkills()
	require.NoError(t, err)
	return loaded
}

func connectSkills(t *testing.T, visible []*skill) *sdk.ClientSession {
	t.Helper()
	ctx := context.Background()
	caps := &sdk.ServerCapabilities{}
	caps.AddExtension(skills.ExtensionID, nil)
	srv := sdk.NewServer(&sdk.Implementation{Name: "test", Version: "1"}, &sdk.ServerOptions{Capabilities: caps})
	installSkills(srv, visible)
	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "1"}, nil)
	require.NoError(t, skills.AddMethods(client))
	clientTransport, serverTransport := sdk.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := client.Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func TestLoadSkills_ToolsComeFromTheInstructions(t *testing.T) {
	byName := map[string][]string{}
	for _, s := range loadTestSkills(t) {
		byName[s.prompt.Name] = s.tools
	}
	require.Len(t, byName, 4)
	for name, want := range map[string][]string{
		"plan-my-day":   {"user_show", "tasks_list", "tasks_bulk_update", "tasks_update"},
		"tidy-board":    {"projects_list", "project_views_list", "project_view_buckets_tasks_list", "task_bucket_update", "tasks_bulk_update", "task_comments_create"},
		"brain-dump":    {"user_show", "projects_list", "labels_list", "tasks_list", "tasks_update", "task_comments_create", "tasks_create"},
		"weekly-review": {"user_show", "tasks_list", "tasks_bulk_update", "tasks_update"},
	} {
		assert.ElementsMatch(t, want, byName[name], name)
	}
}

// A misspelt tool name would silently drop out of the derived requirements.
func TestLoadSkills_EveryToolLikeNameIsExposed(t *testing.T) {
	toolLike := regexp.MustCompile(`_(list|read|show|create|update|delete|bulk_update|bulk_create)$`)
	exposed := ExposedToolNames()
	for _, s := range loadTestSkills(t) {
		for _, f := range s.files {
			for _, match := range backticked.FindAllStringSubmatch(f.text, -1) {
				if name := match[1]; toolLike.MatchString(name) {
					assert.True(t, slices.Contains(exposed, name), "%s mentions unknown tool %s", f.uri, name)
				}
			}
		}
	}
}

func TestSkills_ServedEntriesVerify(t *testing.T) {
	loaded := loadTestSkills(t)
	cs := connectSkills(t, loaded)
	ctx := context.Background()
	var listed []string
	for entry, err := range skills.List(ctx, cs, nil, nil) {
		require.NoError(t, err)
		listed = append(listed, entry.URI)
		got, err := skills.Get(ctx, cs, &skills.GetSkillParams{URI: entry.URI})
		require.NoError(t, err)
		files, static := got.Skill.Resources.List()
		require.True(t, static)
		require.Len(t, files, 2)
		for _, f := range files {
			res, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: f.URI})
			require.NoError(t, err)
			require.Len(t, res.Contents, 1)
			require.NoError(t, skills.VerifyResource(got.Skill, f.URI, []byte(res.Contents[0].Text)), f.URI)
		}
		md, err := cs.ReadResource(ctx, &sdk.ReadResourceParams{URI: entry.URI})
		require.NoError(t, err)
		require.NoError(t, skills.VerifySkillMD(got.Skill, []byte(md.Contents[0].Text)))
	}
	assert.ElementsMatch(t, []string{
		"skill://brain-dump/SKILL.md",
		"skill://plan-my-day/SKILL.md",
		"skill://tidy-board/SKILL.md",
		"skill://weekly-review/SKILL.md",
	}, listed)
}

func TestSkills_UnknownURIIsInvalidParams(t *testing.T) {
	loaded := loadTestSkills(t)
	cs := connectSkills(t, loaded[:1])
	other := loaded[1].entry.URI
	_, err := skills.Get(context.Background(), cs, &skills.GetSkillParams{URI: other})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown skill")
}

func TestSkills_PromptFallback(t *testing.T) {
	loaded := loadTestSkills(t)
	cs := connectSkills(t, loaded)
	ctx := context.Background()
	prompts, err := cs.ListPrompts(ctx, nil)
	require.NoError(t, err)
	require.Len(t, prompts.Prompts, len(loaded))

	_, err = cs.GetPrompt(ctx, &sdk.GetPromptParams{Name: "brain-dump"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "notes")

	res, err := cs.GetPrompt(ctx, &sdk.GetPromptParams{
		Name:      "brain-dump",
		Arguments: map[string]string{"notes": "call the plumber"},
	})
	require.NoError(t, err)
	require.Len(t, res.Messages, 1)
	text := res.Messages[0].Content.(*sdk.TextContent).Text
	assert.NotContains(t, text, "name: brain-dump", "frontmatter belongs to the skill entry, not the prompt")
	assert.Contains(t, text, "# Brain dump")
	assert.Contains(t, text, "# Working with Vikunja", "references are inlined")
	assert.Contains(t, text, "call the plumber")
}
