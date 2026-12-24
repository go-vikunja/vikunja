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

package e2e

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"code.vikunja.io/veans/internal/client"
	"code.vikunja.io/veans/internal/config"
)

// provisionWorkspace runs `veans init` against a fresh project.
func provisionWorkspace(t *testing.T) (*Workspace, *Harness) {
	t.Helper()
	suffix := uniqueSuffix()
	ws, h, _, _ := provision(t, suffix, identifier(suffix))
	return ws, h
}

func provision(t *testing.T, suffix, ident string) (*Workspace, *Harness, *client.Project, *client.ProjectView) {
	t.Helper()
	h := New(t)
	project := h.CreateProject(t, "veans-e2e-"+suffix, ident)
	view := h.FindKanbanView(t, project.ID)

	ws := h.NewWorkspace(t)
	ws.BotUsername = "bot-veans-e2e-" + suffix

	h.mustRun(t, ws,
		"init",
		"--server", h.APIURL,
		"--token", h.AdminToken,
		"--project", strconv.FormatInt(project.ID, 10),
		"--view", strconv.FormatInt(view.ID, 10),
		"--bot-username", ws.BotUsername,
		"--yes-buckets",
	)
	return ws, h, project, view
}

func loadConfig(t *testing.T, ws *Workspace) *config.Config {
	t.Helper()
	c, err := config.Load(ws.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func gitInWorkspace(t *testing.T, ws *Workspace, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = ws.Dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}
