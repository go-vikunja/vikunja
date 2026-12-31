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

package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"code.vikunja.io/veans/internal/auth"
	"code.vikunja.io/veans/internal/output"
)

// veansPrimeCommand is the literal command line every hook ends up invoking.
// Centralising it here keeps the install logic and the duplicate-detection
// reading the same string.
const veansPrimeCommand = "veans prime"

// claudeCodeHookEvent also fires after a compaction, so one hook is enough.
const claudeCodeHookEvent = "SessionStart"

// ClaudeCodeSettingsRelPath is the per-repo Claude Code settings file that
// installClaudeCodeHook merges into. Exported so the `init` command can name
// it in the manual-install blurb without re-typing the literal.
const ClaudeCodeSettingsRelPath = ".claude/settings.json"

// ClaudeCodeHookSnippet renders the JSON fragment a user would paste into
// .claude/settings.json to get the same wiring the auto-installer performs.
func ClaudeCodeHookSnippet() string {
	settings := map[string]any{}
	ensureClaudeHook(settings)
	buf, _ := json.MarshalIndent(settings, "", "  ") //nolint:errchkjson // only maps and strings
	return string(buf)
}

// offerClaudeCodeHook asks whether to install the hook, unless --no-hooks or
// --install-claude already decided.
func offerClaudeCodeHook(p auth.Prompter, opts *Options) (bool, error) {
	switch {
	case opts.NoHooks:
		return false, nil
	case opts.ClaudeCodeFlagSet:
		return opts.InstallClaudeCode, nil
	}
	return promptYesNo(p, "Wire `veans prime` into Claude Code (.claude/settings.json)?", true)
}

// installClaudeCodeHook merges (or creates) `<repoRoot>/.claude/settings.json`
// so SessionStart invokes `veans prime`. It writes inside root so repo symlinks
// can't redirect the hook to e.g. ~/.claude. Returns the path, a human verb
// describing what happened ("Wrote", "Updated", "Already configured"), and any
// error.
func installClaudeCodeHook(root *os.Root) (string, string, error) {
	rel := filepath.FromSlash(ClaudeCodeSettingsRelPath)
	path := filepath.Join(root.Name(), rel)
	settings, existed, err := readJSONOrEmpty(root, rel)
	if err != nil {
		return path, "", err
	}
	if !ensureClaudeHook(settings) {
		return path, "Already configured", nil
	}
	if err := writeJSON(root, rel, settings); err != nil {
		return path, "", err
	}
	if existed {
		return path, "Updated", nil
	}
	return path, "Wrote", nil
}

// ensureClaudeHook walks the settings object and appends a `veans prime`
// command entry under hooks.SessionStart if one isn't already present. Returns
// true iff the structure was modified.
//
// Claude Code's settings shape:
//
//	{
//	  "hooks": {
//	    "SessionStart": [
//	      { "hooks": [ { "type": "command", "command": "veans prime" } ] }
//	    ]
//	  }
//	}
func ensureClaudeHook(settings map[string]any) bool {
	hooks := mapAt(settings, "hooks")
	entries, _ := hooks[claudeCodeHookEvent].([]any)

	for _, entry := range entries {
		entryMap, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		inner, _ := entryMap["hooks"].([]any)
		for _, h := range inner {
			hmap, ok := h.(map[string]any)
			if !ok {
				continue
			}
			if str(hmap, "type") == "command" && str(hmap, "command") == veansPrimeCommand {
				return false
			}
		}
	}

	entries = append(entries, map[string]any{
		"hooks": []any{
			map[string]any{"type": "command", "command": veansPrimeCommand},
		},
	})
	hooks[claudeCodeHookEvent] = entries
	return true
}

// readJSONOrEmpty reads `rel` as JSON or returns an empty object if the
// file doesn't exist. The `existed` flag tells the caller whether the
// resulting object was loaded from disk (so it can decide between
// "Wrote" and "Updated").
func readJSONOrEmpty(root *os.Root, rel string) (out map[string]any, existed bool, err error) {
	buf, err := root.ReadFile(rel)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return map[string]any{}, false, nil
		}
		return nil, false, err
	}
	out = map[string]any{}
	if len(buf) == 0 {
		return out, true, nil
	}
	if err := json.Unmarshal(buf, &out); err != nil {
		return nil, true, fmt.Errorf("parse %s: %w", rel, err)
	}
	return out, true, nil
}

// writeJSON encodes `data` with two-space indent (Claude Code's house
// style) and a trailing newline, creating parent directories as needed.
// Settings files written here may end up holding provider API keys, so we
// default new files to 0o600 and preserve the existing mode on update so a
// user who has tightened the file (e.g. to 0o600 explicitly, or chmod'd it
// further) doesn't see their permissions widened on the next write.
func writeJSON(root *os.Root, rel string, data map[string]any) error {
	if err := root.MkdirAll(filepath.Dir(rel), 0o755); err != nil {
		return err
	}
	buf, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	buf = append(buf, '\n')
	mode := os.FileMode(0o600)
	if info, err := root.Stat(rel); err == nil {
		mode = info.Mode().Perm()
	}
	return root.WriteFile(rel, buf, mode)
}

// mapAt returns the map at key `k` on `m`, creating it if missing or if
// the existing value is the wrong type. Lets ensureClaudeHook treat the
// JSON object tree as if it were always well-shaped.
func mapAt(m map[string]any, k string) map[string]any {
	if v, ok := m[k].(map[string]any); ok {
		return v
	}
	v := map[string]any{}
	m[k] = v
	return v
}

func str(m map[string]any, k string) string {
	s, _ := m[k].(string)
	return s
}

// promptYesNo counts an answer it does not know as no.
func promptYesNo(p auth.Prompter, question string, defaultYes bool) (bool, error) {
	choices := "[y/N]"
	if defaultYes {
		choices = "[Y/n]"
	}
	ans, err := p.ReadLine(question + " " + choices + ": ")
	if err != nil {
		return false, output.Wrap(output.CodeUnknown, err, "read answer: %v", err)
	}
	switch strings.ToLower(strings.TrimSpace(ans)) {
	case "":
		return defaultYes, nil
	case "y", "yes":
		return true, nil
	}
	return false, nil
}
