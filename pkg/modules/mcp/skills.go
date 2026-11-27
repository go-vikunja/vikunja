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
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.yaml.in/yaml/v3"
)

//go:embed skills
var skillsFS embed.FS

// Served inside every skill so each one is self-contained, as the spec requires.
const (
	conventionsFile = "skills/conventions.md"
	conventionsPath = "references/conventions.md"
)

const skillsTTLMs = 5 * 60 * 1000

var skillPromptArguments = map[string]*mcp.PromptArgument{
	"plan-my-day": {
		Name:        "context",
		Description: "How much time you have today, meetings, or anything else the plan should know.",
	},
	"tidy-board": {
		Name:        "project",
		Description: "The project whose kanban board to tidy.",
	},
	"brain-dump": {
		Name:        "notes",
		Description: "Everything you need to do or have done, in any form.",
		Required:    true,
	},
	"weekly-review": {
		Name:        "context",
		Description: "Anything the review should focus on, such as a project.",
	},
}

type skillFile struct {
	uri  string
	text string
}

type skill struct {
	entry  *skills.Skill
	files  []skillFile
	prompt *mcp.Prompt
	// promptText is SKILL.md without frontmatter, followed by its references, for clients without Skills support.
	promptText string
	tools      []string
}

var backticked = regexp.MustCompile("`([a-z_]+)`")

func loadSkills() ([]*skill, error) {
	conventions, err := skillsFS.ReadFile(conventionsFile)
	if err != nil {
		return nil, err
	}
	dirs, err := fs.Glob(skillsFS, "skills/*/SKILL.md")
	if err != nil {
		return nil, err
	}
	exposed := ExposedToolNames()
	var out []*skill
	for _, file := range dirs {
		content, err := skillsFS.ReadFile(file)
		if err != nil {
			return nil, err
		}
		s, err := newSkill(path.Base(path.Dir(file)), content, conventions, exposed)
		if err != nil {
			return nil, fmt.Errorf("mcp: skill %s: %w", file, err)
		}
		out = append(out, s)
	}
	return out, nil
}

func newSkill(name string, content, conventions []byte, exposed []string) (*skill, error) {
	frontmatter, body, err := splitFrontmatter(content)
	if err != nil {
		return nil, err
	}
	if frontmatter.Name() != name {
		return nil, fmt.Errorf("frontmatter name %q does not match directory %q", frontmatter.Name(), name)
	}
	arg := skillPromptArguments[name]
	if arg == nil {
		return nil, fmt.Errorf("no prompt argument declared")
	}
	root := "skill://" + name + "/"
	files := []skillFile{
		{uri: root + "SKILL.md", text: string(content)},
		{uri: root + conventionsPath, text: string(conventions)},
	}
	manifest := make([]*skills.Resource, 0, len(files))
	for _, f := range files {
		manifest = append(manifest, &skills.Resource{
			URI:    f.uri,
			Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(f.text))),
			Size:   int64(len(f.text)),
		})
	}
	var tools []string
	for _, match := range backticked.FindAllSubmatch(body, -1) {
		if t := string(match[1]); slices.Contains(exposed, t) && !slices.Contains(tools, t) {
			tools = append(tools, t)
		}
	}
	return &skill{
		entry: &skills.Skill{
			URI:         files[0].uri,
			Frontmatter: frontmatter,
			Resources:   skills.StaticResources(manifest...),
		},
		files: files,
		prompt: &mcp.Prompt{
			Name:        name,
			Description: frontmatter.Description(),
			Arguments:   []*mcp.PromptArgument{arg},
		},
		promptText: strings.TrimSpace(string(body)) + "\n\n# " + conventionsPath + "\n\n" + string(conventions),
		tools:      tools,
	}, nil
}

func splitFrontmatter(content []byte) (skills.Frontmatter, []byte, error) {
	rest, ok := bytes.CutPrefix(content, []byte("---\n"))
	if !ok {
		return nil, nil, fmt.Errorf("SKILL.md must begin with YAML frontmatter")
	}
	raw, body, ok := bytes.Cut(rest, []byte("\n---\n"))
	if !ok {
		return nil, nil, fmt.Errorf("SKILL.md frontmatter has no closing delimiter")
	}
	var fm skills.Frontmatter
	if err := yaml.Unmarshal(raw, &fm); err != nil {
		return nil, nil, err
	}
	if fm.Description() == "" {
		return nil, nil, fmt.Errorf("frontmatter has no description")
	}
	return fm, body, nil
}

func (m *Module) skillsAuthorizedBy(token *models.APIToken) []*skill {
	var out []*skill
	for _, s := range m.tools().skills {
		if !slices.ContainsFunc(s.tools, func(name string) bool {
			t := m.tools().index[name]
			return t == nil || !m.authorized(t, token)
		}) {
			out = append(out, s)
		}
	}
	return out
}

func installSkills(srv *mcp.Server, visible []*skill) {
	byURI := make(map[string]*skills.Skill, len(visible))
	entries := make([]*skills.Skill, 0, len(visible))
	for _, s := range visible {
		byURI[s.entry.URI] = s.entry
		entries = append(entries, s.entry)
		for _, f := range s.files {
			srv.AddResource(&mcp.Resource{
				URI:      f.uri,
				Name:     s.prompt.Name + "/" + strings.TrimPrefix(f.uri, "skill://"+s.prompt.Name+"/"),
				MIMEType: "text/markdown",
			}, staticResource(f))
		}
		srv.AddPrompt(s.prompt, skillPrompt(s))
	}
	// The listing depends on the token's scopes.
	cache := mcp.Cacheable{TTLMs: skillsTTLMs, CacheScope: "private"}
	err := skills.AddHandlers(srv, &skills.Handlers{
		List: func(_ context.Context, req *skills.ListSkillsRequest) (*skills.ListSkillsResult, error) {
			if req.Params.Cursor != "" {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "invalid cursor"}
			}
			return &skills.ListSkillsResult{Cacheable: cache, Skills: entries}, nil
		},
		Get: func(_ context.Context, req *skills.GetSkillRequest) (*skills.GetSkillResult, error) {
			entry := byURI[req.Params.URI]
			if entry == nil {
				return nil, nil
			}
			return &skills.GetSkillResult{Cacheable: cache, Skill: entry}, nil
		},
	}, nil)
	if err != nil {
		log.Errorf("[mcp] could not register skills: %s", err)
	}
}

func staticResource(f skillFile) mcp.ResourceHandler {
	return func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{
			URI:      f.uri,
			MIMEType: "text/markdown",
			Text:     f.text,
		}}}, nil
	}
}

func skillPrompt(s *skill) mcp.PromptHandler {
	arg := s.prompt.Arguments[0]
	return func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		text := s.promptText
		value := strings.TrimSpace(req.Params.Arguments[arg.Name])
		if value == "" && arg.Required {
			return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "missing required argument " + arg.Name}
		}
		if value != "" {
			text += "\n# User input (" + arg.Name + ")\n\n" + value + "\n"
		}
		return &mcp.GetPromptResult{
			Description: s.prompt.Description,
			Messages: []*mcp.PromptMessage{{
				Role:    "user",
				Content: &mcp.TextContent{Text: text},
			}},
		}, nil
	}
}
