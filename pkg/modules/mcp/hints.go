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
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

func noActionMatchedHint(catalog []*tool) string {
	return "No action matched. Call find_action with no arguments to list all action names. Areas: " + strings.Join(catalogAreas(catalog), ", ") + "."
}

const (
	doActionShape       = `{"action": "<name>", "arguments": {...}}`
	rootPropertiesHint  = `put the action's parameters under "arguments": ` + doActionShape
	stringArgumentsHint = `"arguments" must be a JSON object, not a string containing JSON`
	listActionsHint     = "call find_action with no arguments to list actions"
)

func doActionHint(raw json.RawMessage) string {
	var root map[string]json.RawMessage
	if err := json.Unmarshal(raw, &root); err != nil {
		return ""
	}
	for key := range root {
		if key != "action" && key != "arguments" {
			return rootPropertiesHint
		}
	}
	if args := strings.TrimSpace(string(root["arguments"])); strings.HasPrefix(args, `"`) {
		return stringArgumentsHint
	}
	return ""
}

// Candidates are pre-filtered by scope so unauthorized names don't leak.
func didYouMean(name string, candidates []string) string {
	want := normalizeName(name)
	for _, c := range candidates {
		if normalizeName(c) == want {
			return "did you mean " + c + "?"
		}
	}
	return listActionsHint
}

func (t *tool) acceptedArgumentsHint() string {
	var required, optional []string
	for _, name := range slices.Sorted(maps.Keys(t.spec.schema.Properties)) {
		if slices.Contains(t.spec.schema.Required, name) {
			required = append(required, name+" (required)")
		} else {
			optional = append(optional, name)
		}
	}
	hint := "accepted arguments: " + strings.Join(append(required, optional...), ", ")
	if !t.typed {
		hint += `; full schema: find_action {"action": "` + t.name + `"}`
	}
	return hint
}
