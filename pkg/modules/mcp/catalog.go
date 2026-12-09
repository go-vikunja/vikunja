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
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	toolFindAction = "find_action"
	toolDoAction   = "do_action"
)

type actionInfo struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	InputSchema *jsonschema.Schema `json:"input_schema,omitempty"`
}
type findActionArgs struct {
	Action   string `json:"action"`
	Resource string `json:"resource"`
}
type doActionArgs struct {
	Action    string          `json:"action"`
	Arguments json.RawMessage `json:"arguments"`
}

var findActionSpec = mustResolveSpec(toolFindAction, &jsonschema.Schema{
	Type: "object",
	Properties: map[string]*jsonschema.Schema{
		"action": {
			Type:        "string",
			Description: "Return the full input schema for this action (e.g. task_labels_create).",
		},
		"resource": {
			Type:        "string",
			Description: "Return full schemas for actions in this area or under this action-name prefix (e.g. labels, sharing, task_labels, project_views). Areas are listed in the find_action description.",
		},
	},
	AdditionalProperties: falseSchema(),
})
var doActionSpec = mustResolveSpec(toolDoAction, &jsonschema.Schema{
	Type: "object",
	Properties: map[string]*jsonschema.Schema{
		"action": {
			Type:        "string",
			Description: "The action returned by find_action (e.g. task_labels_create).",
		},
		"arguments": {
			Type:        "object",
			Description: "Arguments matching the action's input_schema from find_action.",
		},
	},
	Required:             []string{"action"},
	AdditionalProperties: falseSchema(),
})

func (m *Module) installCatalogTools(srv *mcp.Server, catalog []*tool, direct map[string]bool) {
	areas := catalogAreas(catalog)
	if len(areas) == 0 {
		return
	}
	srv.AddTool(&mcp.Tool{
		Name:        toolFindAction,
		Description: "Discover additional Vikunja actions for: " + strings.Join(areas, ", ") + ". Returns only actions your token authorizes; pass action or resource (an area or action-name prefix) for full input schemas. Call with no arguments to list all action names. Invoke them with do_action.",
		InputSchema: findActionSpec.schema,
	}, findActionHandler(catalog, direct))
	srv.AddTool(&mcp.Tool{
		Name:        toolDoAction,
		Description: "Invoke an action discovered via find_action. Arguments must match its input_schema.",
		InputSchema: doActionSpec.schema,
	}, m.doActionHandler)
}

func areasOf(t *tool) []string {
	if len(t.op.Tags) > 0 {
		return t.op.Tags
	}
	area, _, _ := strings.Cut(t.name, "_")
	return []string{area}
}

func catalogAreas(catalog []*tool) []string {
	areas := map[string]bool{}
	for _, t := range catalog {
		for _, a := range areasOf(t) {
			areas[a] = true
		}
	}
	return slices.Sorted(maps.Keys(areas))
}

func normalizeName(s string) string {
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(s)), "-", "_")
}

func inResource(t *tool, resource string) bool {
	resource = normalizeName(resource)
	if strings.HasPrefix(t.name, resource+"_") {
		return true
	}
	return slices.ContainsFunc(areasOf(t), func(a string) bool { return normalizeName(a) == resource })
}

func catalogActions(catalog []*tool, action, resource string) []actionInfo {
	out := []actionInfo{}
	for _, t := range catalog {
		if action != "" && t.name != normalizeName(action) {
			continue
		}
		if resource != "" && !inResource(t, resource) {
			continue
		}
		info := actionInfo{
			Name:        t.name,
			Description: t.description,
		}
		if action != "" || resource != "" {
			info.InputSchema = t.spec.schema
		}
		out = append(out, info)
	}
	return out
}
func invalidArgsResult(name string, err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("mcp: invalid arguments for %s: %v", name, err)}},
	}
}
func findActionHandler(catalog []*tool, direct map[string]bool) mcp.ToolHandler {
	return func(_ context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args findActionArgs
		if err := decodeToolArgs(findActionSpec, req.Params.Arguments, &args); err != nil {
			//nolint:nilerr // Domain errors use MCP tool results.
			return invalidArgsResult(toolFindAction, err), nil
		}
		actions := catalogActions(catalog, args.Action, args.Resource)
		result := map[string]any{"actions": actions}
		// Lets the model tell "wrong name" apart from "not authorized".
		if len(actions) == 0 {
			result["hint"] = noActionMatchedHint(catalog)
			if name := normalizeName(args.Action); direct[name] {
				result["hint"] = name + " is a direct tool; call it directly (its input schema is in tools/list)."
			}
		}
		body, err := json.Marshal(result)
		if err != nil {
			return nil, fmt.Errorf("mcp: marshal find_action result: %w", err)
		}
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: string(body)}},
			StructuredContent: result,
		}, nil
	}
}
func (m *Module) doActionHandler(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args doActionArgs
	if err := decodeToolArgs(doActionSpec, req.Params.Arguments, &args); err != nil {
		if hint := doActionHint(req.Params.Arguments); hint != "" {
			err = fmt.Errorf("%w; %s", err, hint)
		}
		//nolint:nilerr // Domain errors use MCP tool results.
		return invalidArgsResult(toolDoAction, err), nil
	}
	return m.rawToolHandler(args.Action)(ctx, &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      args.Action,
			Arguments: args.Arguments,
		},
	})
}
