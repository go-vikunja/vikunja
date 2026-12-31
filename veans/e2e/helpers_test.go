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

// Package e2e tests the veans binary against a running Vikunja; see veans/AGENTS.md.
package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/veans/internal/client"
)

// The bcrypt hash of "1234", as in frontend/tests/support/constants.ts.
const (
	seedAdminUsername = "e2eadmin"
	seedAdminPassword = "1234"
	seedAdminBcrypt   = "$2a$14$dcadBoMBL9jQoOcZK8Fju.cy0Ptx2oZECkKLnaa8ekRoTFe1w7To." //nolint:gosec // G101: deterministic test fixture, not a credential
)

type Harness struct {
	APIURL      string
	AdminToken  string
	AdminClient *client.Client
}

func New(t *testing.T) *Harness {
	t.Helper()

	apiURL := strings.TrimRight(os.Getenv("VEANS_E2E_API_URL"), "/")
	if apiURL == "" {
		t.Fatal("VEANS_E2E_API_URL is not set — point it at a Vikunja instance, or pass -short to skip the e2e suite")
	}

	tok := os.Getenv("VEANS_E2E_ADMIN_TOKEN")
	if tok == "" {
		testingToken := os.Getenv("VEANS_E2E_TESTING_TOKEN")
		if testingToken == "" {
			t.Fatal("set VEANS_E2E_ADMIN_TOKEN, or VEANS_E2E_TESTING_TOKEN (matching the API's VIKUNJA_SERVICE_TESTINGTOKEN) so the suite can seed its own admin")
		}
		seedAdmin(t, apiURL, testingToken)
		c := client.New(apiURL, "")
		resp, err := c.Login(t.Context(), &client.LoginRequest{
			Username:  seedAdminUsername,
			Password:  seedAdminPassword,
			LongToken: true,
		})
		if err != nil {
			t.Fatalf("admin login: %v", err)
		}
		tok = resp.Token
	}

	return &Harness{
		APIURL:      apiURL,
		AdminToken:  tok,
		AdminClient: client.New(apiURL, tok),
	}
}

// truncate=true wipes the users of earlier tests.
func seedAdmin(t *testing.T, apiURL, testingToken string) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	body, err := json.Marshal([]map[string]any{{
		"id":       1,
		"username": seedAdminUsername,
		"password": seedAdminBcrypt,
		"email":    "e2e@example.com",
		"status":   0,
		"issuer":   "local",
		"language": "en",
		"created":  now,
		"updated":  now,
	}})
	if err != nil {
		t.Fatalf("marshal seed payload: %v", err)
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodPut,
		apiURL+"/api/v2/test/users?truncate=true", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("build seed request: %v", err)
	}
	req.Header.Set("Authorization", testingToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		buf, _ := io.ReadAll(resp.Body)
		t.Fatalf("seed admin: HTTP %d: %s", resp.StatusCode, string(buf))
	}
}

// Workspace is a per-test git repo with its own HOME and no keychain, so
// credentials land in the file store. A keychain lookup under a fake HOME makes
// macOS prompt to reset the login keychain.
type Workspace struct {
	Dir          string
	Home         string
	ConfigPath   string
	BotUsername  string
	envOverrides map[string]string
}

// The commit gives `git rev-parse --abbrev-ref HEAD` a real branch name.
func (h *Harness) NewWorkspace(t *testing.T) *Workspace {
	t.Helper()
	dir := t.TempDir()
	home := t.TempDir()

	for _, c := range [][]string{
		{"git", "init", "-q", "-b", "main"},
		{"git", "config", "user.email", "veans-e2e@example.com"},
		{"git", "config", "user.name", "veans-e2e"},
		// Signing brokers can fail in dev containers.
		{"git", "config", "commit.gpgsign", "false"},
		{"git", "config", "tag.gpgsign", "false"},
	} {
		cmd := exec.CommandContext(t.Context(), c[0], c[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(c, " "), err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "README"), []byte("test"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][]string{
		{"git", "add", "."},
		{"git", "commit", "-q", "-m", "initial"},
	} {
		cmd := exec.CommandContext(t.Context(), c[0], c[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v\n%s", strings.Join(c, " "), err, out)
		}
	}

	return &Workspace{
		Dir:        dir,
		Home:       home,
		ConfigPath: filepath.Join(dir, ".veans.yml"),
		envOverrides: map[string]string{
			"HOME":             home,
			"VEANS_NO_KEYRING": "1",
		},
	}
}

func (h *Harness) Run(t *testing.T, ws *Workspace, args ...string) (stdout, stderr string, exitCode int) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), veansBinary, args...)
	cmd.Dir = ws.Dir
	// A developer's VEANS_TOKEN would mask the per-test bot token.
	cmd.Env = append(filterEnv(os.Environ(), "VEANS_"), envSlice(ws.envOverrides)...)
	var so, se bytes.Buffer
	cmd.Stdout = &so
	cmd.Stderr = &se
	err := cmd.Run()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return so.String(), se.String(), ee.ExitCode()
		}
		t.Fatalf("run veans %v: %v", args, err)
	}
	return so.String(), se.String(), 0
}

// mustRun is Run for a command that has to succeed; it returns stdout.
func (h *Harness) mustRun(t *testing.T, ws *Workspace, args ...string) string {
	t.Helper()
	stdout, stderr, code := h.Run(t, ws, args...)
	if code != 0 {
		t.Fatalf("veans %v: exit %d\nstdout:\n%s\nstderr:\n%s", args, code, stdout, stderr)
	}
	return stdout
}

func (h *Harness) createTask(t *testing.T, ws *Workspace, title string) *client.Task {
	t.Helper()
	return decodeTask(t, h.mustRun(t, ws, "create", title))
}

func decodeTask(t *testing.T, out string) *client.Task {
	t.Helper()
	var task client.Task
	if err := json.Unmarshal([]byte(out), &task); err != nil {
		t.Fatalf("decode task: %v\n%s", err, out)
	}
	return &task
}

func (h *Harness) CreateProject(t *testing.T, title, identifier string) *client.Project {
	t.Helper()
	out, err := h.AdminClient.CreateProject(t.Context(),
		&client.Project{Title: title, Identifier: identifier})
	if err != nil {
		t.Fatalf("create project %q: %v", title, err)
	}
	return out
}

func (h *Harness) FindKanbanView(t *testing.T, projectID int64) *client.ProjectView {
	t.Helper()
	views, err := h.AdminClient.ListProjectViews(t.Context(), projectID)
	if err != nil {
		t.Fatalf("list views: %v", err)
	}
	for _, v := range views {
		if v.ViewKind == client.ViewKindKanban {
			return v
		}
	}
	t.Fatalf("no Kanban view on project %d", projectID)
	return nil
}

func (h *Harness) GetTask(t *testing.T, id int64) *client.Task {
	t.Helper()
	task, err := h.AdminClient.GetTask(t.Context(), id)
	if err != nil {
		t.Fatalf("get task %d: %v", id, err)
	}
	return task
}

// buildOrLocate returns VEANS_BINARY if it exists, else builds into dir.
func buildOrLocate(dir string) (string, error) {
	if env := os.Getenv("VEANS_BINARY"); env != "" {
		if abs, err := filepath.Abs(env); err == nil {
			if _, err := os.Stat(abs); err == nil {
				return abs, nil
			}
		}
	}
	bin := filepath.Join(dir, "veans")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.CommandContext(context.Background(), "go", "build", "-o", bin, "./cmd/veans")
	cmd.Dir = ".."
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("build veans: %w (output: %s)", err, out)
	}
	return bin, nil
}

func envSlice(overrides map[string]string) []string {
	out := make([]string, 0, len(overrides))
	for k, v := range overrides {
		out = append(out, k+"="+v)
	}
	return out
}

func filterEnv(env []string, prefix string) []string {
	out := make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, prefix) {
			out = append(out, kv)
		}
	}
	return out
}
