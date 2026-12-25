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

//go:build mage

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/magefile/mage/mg"
)

const (
	gremlinsPackage = "github.com/go-gremlins/gremlins/cmd/gremlins@v0.7.0"

	// A mutant's timeout is the baseline test run times this. Generous, since a
	// timed-out mutant is neither killed nor survived and noisy runners would
	// turn kills into timeouts.
	mutationTimeoutCoefficient = "8"
	mutationTimeoutMin         = "45s"

	mutationReportDir = "dist/mutation"
)

var (
	errMutationBelowThreshold = errors.New("mutation efficacy below threshold")
	errMutationGroup          = errors.New("unknown or missing mutation group")
	errMutationStaleFile      = errors.New("mutation group lists a file that does not exist")
)

// mutationTarget is one package. Files are base names without ".go" (path.Match
// patterns allowed); empty means the whole package. A mutant reruns all of the
// package's tests, so narrow groups of important files beat whole packages.
type mutationTarget struct {
	pkg   string
	files []string
	// Rerun the whole module's tests per mutant (gremlins -i): for code the
	// package's own tests miss but pkg/webtests reaches. Roughly 1 min per
	// mutant instead of 3 s.
	integration bool
}

// mutationGroup is one CI shard with its own ratchet. Raise the threshold when
// the score rises, never lower it to get green. Group names double as the
// report suite and artifact name, so they must match ^[a-z0-9-]{1,60}$.
type mutationGroup struct {
	threshold float64
	targets   []mutationTarget
}

var mutationGroups = map[string]mutationGroup{
	// Permission checks and token/link-share/sharing resolution.
	"go-permissions": {threshold: 97, targets: []mutationTarget{{
		pkg: "pkg/models",
		files: []string{
			"*_permissions", "permissions", "project_access", "project_users", "project_team",
			"api_routes", "api_tokens", "link_sharing",
		},
	}}},
	// Same area, judged by the whole suite: unit tests miss token expiry, user
	// webhooks and link share admin checks that only pkg/webtests exercise.
	"go-permissions-webtests": {threshold: 85, targets: []mutationTarget{{
		pkg:         "pkg/models",
		files:       []string{"api_tokens", "link_sharing", "webhooks_permissions", "sessions_permissions"},
		integration: true,
	}}},
	"go-task-rules": {threshold: 77, targets: []mutationTarget{{
		pkg: "pkg/models", files: []string{"tasks"},
	}}},
	"go-task-filters": {threshold: 75, targets: []mutationTarget{{
		pkg:   "pkg/models",
		files: []string{"task_collection_filter", "task_search", "task_collection", "task_collection_sort"},
	}}},
	"go-task-positions": {threshold: 79, targets: []mutationTarget{{
		pkg: "pkg/models", files: []string{"task_position", "kanban", "kanban_task_bucket"},
	}}},
	"go-user-auth": {threshold: 81, targets: []mutationTarget{{
		pkg: "pkg/user",
		files: []string{
			"user", "totp", "token", "lockout", "reauth", "user_password_reset", "user_create",
			"caldav_token", "session_auth_cache", "validator", "user_identity",
		},
	}}},
	"go-auth-modules": {threshold: 75, targets: []mutationTarget{
		{pkg: "pkg/modules/auth", files: []string{"auth"}},
		{pkg: "pkg/modules/auth/openid"},
		{pkg: "pkg/modules/auth/ldap"},
		{pkg: "pkg/modules/auth/oauth2server"},
	}},
	// Sync parsing; a bug here corrupts data in third-party clients.
	"go-caldav": {threshold: 84, targets: []mutationTarget{{pkg: "pkg/caldav"}}},
}

type gremlinsReport struct {
	Files []struct {
		FileName  string `json:"file_name"`
		Mutations []struct {
			Type   string `json:"type"`
			Status string `json:"status"`
			Line   int    `json:"line"`
		} `json:"mutations"`
	} `json:"files"`
}

type survivor struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Type string `json:"type"`
}

type mutationReport struct {
	Suite          string     `json:"suite"`
	Score          float64    `json:"score"`
	Threshold      float64    `json:"threshold"`
	Killed         int        `json:"killed"`
	Survived       int        `json:"survived"`
	TimedOut       int        `json:"timed_out"`
	NotCovered     int        `json:"not_covered"`
	ElapsedSeconds int        `json:"elapsed_seconds"`
	Survivors      []survivor `json:"survivors"`
	// Mutants no test of the package reaches; excluded from the score.
	Uncovered []survivor `json:"uncovered"`
}

// Mutation runs mutation testing for one group from mutationGroups and fails
// when its efficacy drops below the group's threshold.
//
// Reports go to dist/mutation/<group>/mutation-report-<group>.json.
func (Test) Mutation(ctx context.Context, group string) error {
	mg.Deps(initVars, ensureFrontendDistExists)

	g, ok := mutationGroups[group]
	if !ok {
		return fmt.Errorf("%w %q, have: %s", errMutationGroup, group, strings.Join(mutationGroupNames(), ", "))
	}

	dir := filepath.Join(mutationReportDir, group)
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	start := time.Now()
	rep := mutationReport{Suite: group, Threshold: g.threshold, Survivors: []survivor{}, Uncovered: []survivor{}}
	for _, t := range g.targets {
		if err := runMutationTarget(ctx, &rep, dir, t); err != nil {
			return err
		}
	}
	rep.ElapsedSeconds = int(time.Since(start).Seconds())
	finishMutationReport(&rep)

	out, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "mutation-report-"+group+".json"), out, 0o600); err != nil {
		return err
	}
	if err := writeMutationSummary(rep); err != nil {
		return err
	}

	fmt.Printf("\n%s: efficacy %.2f%% (threshold %.2f%%): %d killed, %d survived, %d timed out, %d not covered, %ds\n",
		group, rep.Score, rep.Threshold, rep.Killed, rep.Survived, rep.TimedOut, rep.NotCovered, rep.ElapsedSeconds)
	if rep.Score < rep.Threshold {
		return fmt.Errorf("%w: %.2f%% < %.2f%%", errMutationBelowThreshold, rep.Score, rep.Threshold)
	}
	return nil
}

func mutationGroupNames() []string {
	names := make([]string, 0, len(mutationGroups))
	for n := range mutationGroups {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func runMutationTarget(ctx context.Context, rep *mutationReport, dir string, t mutationTarget) error {
	raw := filepath.Join(dir, "gremlins-"+strings.ReplaceAll(t.pkg, "/", "_")+".json")
	args := []string{
		"run", gremlinsPackage, "unleash",
		"-t", strings.TrimSpace(Tags),
		// Off by default, but flipping && and || is the point for permission checks.
		"--invert-logical",
		"--timeout-coefficient", mutationTimeoutCoefficient,
		"--timeout-min", mutationTimeoutMin,
		"-o", raw,
	}
	if t.integration {
		// Coverage then comes from every package's tests, not just the mutated one.
		args = append(args, "--integration", "--coverpkg", "./"+t.pkg)
	}
	exclude, err := mutationExcludePattern(t)
	if err != nil {
		return err
	}
	if exclude != "" {
		args = append(args, "-E", exclude)
	}
	args = append(args, "./"+t.pkg)

	if err := runAndStreamOutput(ctx, "go", args...); err != nil {
		return fmt.Errorf("gremlins failed on %s: %w", t.pkg, err)
	}
	return addGremlinsReport(rep, t.pkg, raw)
}

// mutationExcludePattern turns the wanted files into an exclusion regex: gremlins
// only knows exclusions, and Go's regexp has no negative lookahead.
func mutationExcludePattern(t mutationTarget) (string, error) {
	if len(t.files) == 0 {
		return "", nil
	}
	entries, err := os.ReadDir(t.pkg)
	if err != nil {
		return "", err
	}

	matched := map[string]bool{}
	skip := []string{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		base := strings.TrimSuffix(name, ".go")
		if p := matchingMutationPattern(t.files, base); p != "" {
			matched[p] = true
			continue
		}
		skip = append(skip, regexp.QuoteMeta(base))
	}
	for _, p := range t.files {
		if !matched[p] {
			return "", fmt.Errorf("%w: %s/%s", errMutationStaleFile, t.pkg, p)
		}
	}
	// Subdirectories are separate packages with their own targets.
	pattern := `^[^/]+/`
	if len(skip) > 0 {
		pattern = `^(?:` + strings.Join(skip, "|") + `)\.go$|` + pattern
	}
	return pattern, nil
}

func matchingMutationPattern(patterns []string, base string) string {
	for _, p := range patterns {
		if ok, _ := filepath.Match(p, base); ok {
			return p
		}
	}
	return ""
}

func finishMutationReport(rep *mutationReport) {
	if total := rep.Killed + rep.Survived; total > 0 {
		rep.Score = float64(rep.Killed) / float64(total) * 100
	}
	rep.Score = float64(int(rep.Score*100)) / 100
	sortSurvivors(rep.Survivors)
	sortSurvivors(rep.Uncovered)
}

func sortSurvivors(list []survivor) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].File != list[j].File {
			return list[i].File < list[j].File
		}
		return list[i].Line < list[j].Line
	})
}

func addGremlinsReport(rep *mutationReport, pkg, path string) error {
	data, err := os.ReadFile(path) //nolint:gosec // Path built from constants.
	if err != nil {
		return fmt.Errorf("no gremlins report for %s: %w", pkg, err)
	}
	var g gremlinsReport
	if err := json.Unmarshal(data, &g); err != nil {
		return fmt.Errorf("parsing gremlins report for %s: %w", pkg, err)
	}
	for _, f := range g.Files {
		for _, m := range f.Mutations {
			switch m.Status {
			case "KILLED":
				rep.Killed++
			case "LIVED":
				rep.Survived++
				rep.Survivors = append(rep.Survivors, survivor{File: pkg + "/" + f.FileName, Line: m.Line, Type: m.Type})
			case "TIMED OUT":
				rep.TimedOut++
			case "NOT COVERED":
				rep.NotCovered++
				rep.Uncovered = append(rep.Uncovered, survivor{File: pkg + "/" + f.FileName, Line: m.Line, Type: m.Type})
			}
		}
	}
	return nil
}

func writeMutationSummary(rep mutationReport) error {
	path := os.Getenv("GITHUB_STEP_SUMMARY")
	if path == "" {
		return nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "### Mutation testing (%s)\n\nEfficacy **%.2f%%**, threshold %.2f%%. %d killed, %d survived, %d timed out, %d not covered.\n\n",
		rep.Suite, rep.Score, rep.Threshold, rep.Killed, rep.Survived, rep.TimedOut, rep.NotCovered)
	if len(rep.Survivors) > 0 {
		b.WriteString("Surviving mutants (first 30):\n\n")
		for i, s := range rep.Survivors {
			if i == 30 {
				break
			}
			fmt.Fprintf(&b, "- `%s:%d` %s\n", s.File, s.Line, s.Type)
		}
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600) //nolint:gosec // Runner-provided path.
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(b.String())
	return err
}
