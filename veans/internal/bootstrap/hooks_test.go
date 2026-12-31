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
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureClaudeHook_FreshFile(t *testing.T) {
	s := map[string]any{}
	if !ensureClaudeHook(s) {
		t.Fatal("expected change on empty settings")
	}
	hooks, ok := s["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("hooks key missing or wrong type: %v", s)
	}
	ss, ok := hooks["SessionStart"].([]any)
	if !ok || len(ss) != 1 {
		t.Fatalf("SessionStart shape: %v", hooks["SessionStart"])
	}
	entry := ss[0].(map[string]any)
	inner := entry["hooks"].([]any)
	if len(inner) != 1 {
		t.Fatalf("inner hooks: %v", inner)
	}
	h := inner[0].(map[string]any)
	if h["command"] != "veans prime" || h["type"] != "command" {
		t.Fatalf("hook shape: %v", h)
	}
}

func TestEnsureClaudeHook_Idempotent(t *testing.T) {
	s := map[string]any{}
	if !ensureClaudeHook(s) {
		t.Fatal("first call should change")
	}
	if ensureClaudeHook(s) {
		t.Fatal("second call should NOT change")
	}
	ss := s["hooks"].(map[string]any)["SessionStart"].([]any)
	if len(ss) != 1 {
		t.Fatalf("expected exactly one entry, got %d: %v", len(ss), ss)
	}
}

func TestEnsureClaudeHook_PreservesOtherHooks(t *testing.T) {
	// Existing settings have an unrelated PreToolUse hook and a SessionStart
	// entry running a different command. The veans entry should be appended,
	// not replace the existing structure.
	raw := []byte(`{
	  "hooks": {
	    "PreToolUse": [
	      { "matcher": "Bash", "hooks": [ { "type": "command", "command": "echo hi" } ] }
	    ],
	    "SessionStart": [
	      { "hooks": [ { "type": "command", "command": "other-tool init" } ] }
	    ]
	  },
	  "permissions": { "allow": ["Bash"] }
	}`)
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	if !ensureClaudeHook(s) {
		t.Fatal("expected change")
	}
	// PreToolUse + permissions untouched.
	if _, ok := s["permissions"]; !ok {
		t.Error("permissions key dropped")
	}
	if pt := s["hooks"].(map[string]any)["PreToolUse"].([]any); len(pt) != 1 {
		t.Errorf("PreToolUse perturbed: %v", pt)
	}
	// SessionStart now has BOTH the original and the veans entry.
	ss := s["hooks"].(map[string]any)["SessionStart"].([]any)
	if len(ss) != 2 {
		t.Fatalf("SessionStart should have 2 entries, got %d", len(ss))
	}
	gotVeans := false
	for _, e := range ss {
		inner := e.(map[string]any)["hooks"].([]any)
		for _, h := range inner {
			if h.(map[string]any)["command"] == "veans prime" {
				gotVeans = true
			}
		}
	}
	if !gotVeans {
		t.Errorf("veans prime not found in merged SessionStart: %v", ss)
	}
}

func TestInstallClaudeCodeHook_CreatesFile(t *testing.T) {
	dir := t.TempDir()
	path, action, err := installClaudeCodeHook(openRoot(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	if action != "Wrote" {
		t.Errorf("first install should say Wrote, got %q", action)
	}
	if !strings.HasSuffix(path, ".claude/settings.json") {
		t.Errorf("unexpected path: %s", path)
	}
	buf, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(buf), `"veans prime"`) {
		t.Errorf("written file missing veans prime command:\n%s", buf)
	}
	// Two-space indent + trailing newline.
	if !strings.HasSuffix(string(buf), "\n") {
		t.Error("written file missing trailing newline")
	}
	if !strings.Contains(string(buf), "  \"hooks\"") {
		t.Error("expected 2-space indent")
	}
}

func TestInstallClaudeCodeHook_IdempotentRerun(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := installClaudeCodeHook(openRoot(t, dir)); err != nil {
		t.Fatal(err)
	}
	path, action, err := installClaudeCodeHook(openRoot(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	if action != "Already configured" {
		t.Errorf("second install should report Already configured, got %q", action)
	}
	// File hasn't grown duplicate entries.
	buf, _ := os.ReadFile(path)
	if c := strings.Count(string(buf), `"veans prime"`); c != 1 {
		t.Errorf("expected exactly 1 reference to veans prime, got %d:\n%s", c, buf)
	}
}

func TestInstallClaudeCodeHook_MergesWithUserSettings(t *testing.T) {
	dir := t.TempDir()
	settingsPath := filepath.Join(dir, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{
	  "model": "claude-opus-4-7",
	  "hooks": {
	    "SessionStart": [
	      { "hooks": [ { "type": "command", "command": "other-tool" } ] }
	    ]
	  }
	}`
	if err := os.WriteFile(settingsPath, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}
	_, action, err := installClaudeCodeHook(openRoot(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	if action != "Updated" {
		t.Errorf("merging into existing file should say Updated, got %q", action)
	}
	buf, _ := os.ReadFile(settingsPath)
	out := string(buf)
	for _, want := range []string{`"model": "claude-opus-4-7"`, `"other-tool"`, `"veans prime"`} {
		if !strings.Contains(out, want) {
			t.Errorf("merged file missing %q:\n%s", want, out)
		}
	}
}

func TestOfferClaudeCodeHook_NoHooks(t *testing.T) {
	p := &queuePrompter{}
	install, err := offerClaudeCodeHook(p, &Options{NoHooks: true})
	if err != nil {
		t.Fatal(err)
	}
	if install || p.calls != 0 {
		t.Errorf("--no-hooks: got %v after %d prompts", install, p.calls)
	}
}

func TestOfferClaudeCodeHook_FlagBypassesPrompt(t *testing.T) {
	for _, want := range []bool{true, false} {
		p := &queuePrompter{}
		install, err := offerClaudeCodeHook(p, &Options{InstallClaudeCode: want, ClaudeCodeFlagSet: true})
		if err != nil {
			t.Fatal(err)
		}
		if install != want || p.calls != 0 {
			t.Errorf("--install-claude=%v: got %v after %d prompts", want, install, p.calls)
		}
	}
}

func TestOfferClaudeCodeHook_PromptsWhenFlagUnset(t *testing.T) {
	for answer, want := range map[string]bool{"": true, "y": true, "n": false} {
		p := &queuePrompter{answers: []string{answer}}
		install, err := offerClaudeCodeHook(p, &Options{Out: io.Discard})
		if err != nil {
			t.Fatal(err)
		}
		if install != want {
			t.Errorf("answer %q: got %v, want %v", answer, install, want)
		}
	}
}

func TestPromptYesNo(t *testing.T) {
	yes := []string{"y", "Y", "yes", "Yes", "YES", "  yes  "}
	no := []string{"n", "no", "N", "nope", "anything else"}

	ask := func(answer string, defaultYes bool) bool {
		ok, err := promptYesNo(&queuePrompter{answers: []string{answer}}, "Really?", defaultYes)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for _, defaultYes := range []bool{true, false} {
		if got := ask("", defaultYes); got != defaultYes {
			t.Errorf("no answer: got %v, want the default %v", got, defaultYes)
		}
		for _, answer := range yes {
			if !ask(answer, defaultYes) {
				t.Errorf("answer %q should be treated as yes", answer)
			}
		}
		for _, answer := range no {
			if ask(answer, defaultYes) {
				t.Errorf("answer %q should be treated as no", answer)
			}
		}
	}
}
