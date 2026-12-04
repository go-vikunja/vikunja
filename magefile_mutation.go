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
	"sort"
	"strings"

	"github.com/magefile/mage/mg"
)

var errMutationBelowThreshold = errors.New("mutation efficacy below threshold")

const (
	gremlinsPackage = "github.com/go-gremlins/gremlins/cmd/gremlins@v0.7.0"

	// Efficacy (killed / (killed + lived), in percent) below which the run fails.
	// Ratchet: raise it whenever the measured score rises, never lower it to
	// make a run pass.
	mutationThreshold = 83.0

	mutationReportDir  = "dist/mutation"
	mutationReportName = "mutation-report-go.json"
)

// Pure packages with fast tests: every mutant reruns the package's tests, so
// slow or DB-heavy packages (pkg/models, pkg/webtests) are out of reach.
var mutationPackages = []string{
	"pkg/utils",
	"pkg/richtext",
	"pkg/caldav",
	"pkg/modules/migration/csv",
	"pkg/modules/migration/kaneo",
	"pkg/modules/migration/microsoft-todo",
	"pkg/modules/migration/planka",
	"pkg/modules/migration/ticktick",
	"pkg/modules/migration/todoist",
	"pkg/modules/migration/trello",
	"pkg/modules/migration/wekan",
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
	Suite      string     `json:"suite"`
	Score      float64    `json:"score"`
	Threshold  float64    `json:"threshold"`
	Killed     int        `json:"killed"`
	Survived   int        `json:"survived"`
	TimedOut   int        `json:"timed_out"`
	NotCovered int        `json:"not_covered"`
	Survivors  []survivor `json:"survivors"`
}

// Mutation runs mutation testing on the packages in mutationPackages and fails
// when the efficacy drops below mutationThreshold.
//
// Reports go to dist/mutation.
func (Test) Mutation(ctx context.Context) error {
	mg.Deps(initVars, ensureFrontendDistExists)

	dir := mutationReportDir
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	rep := mutationReport{Suite: "go", Threshold: mutationThreshold, Survivors: []survivor{}}
	for _, pkg := range mutationPackages {
		raw := filepath.Join(dir, "gremlins-"+strings.ReplaceAll(pkg, "/", "_")+".json")
		if err := runAndStreamOutput(ctx, "go", "run", gremlinsPackage,
			"unleash", "-t", strings.TrimSpace(Tags), "-o", raw, "./"+pkg); err != nil {
			return fmt.Errorf("gremlins failed on %s: %w", pkg, err)
		}
		if err := addGremlinsReport(&rep, pkg, raw); err != nil {
			return err
		}
	}

	if total := rep.Killed + rep.Survived; total > 0 {
		rep.Score = float64(rep.Killed) / float64(total) * 100
	}
	rep.Score = float64(int(rep.Score*100)) / 100
	sort.Slice(rep.Survivors, func(i, j int) bool {
		if rep.Survivors[i].File != rep.Survivors[j].File {
			return rep.Survivors[i].File < rep.Survivors[j].File
		}
		return rep.Survivors[i].Line < rep.Survivors[j].Line
	})

	out, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, mutationReportName), out, 0o600); err != nil {
		return err
	}
	if err := writeMutationSummary(rep); err != nil {
		return err
	}

	fmt.Printf("\nMutation efficacy %.2f%% (threshold %.2f%%): %d killed, %d survived, %d timed out, %d not covered\n",
		rep.Score, rep.Threshold, rep.Killed, rep.Survived, rep.TimedOut, rep.NotCovered)
	if rep.Score < rep.Threshold {
		return fmt.Errorf("%w: %.2f%% < %.2f%%", errMutationBelowThreshold, rep.Score, rep.Threshold)
	}
	return nil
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
	fmt.Fprintf(&b, "### Mutation testing (Go)\n\nEfficacy **%.2f%%**, threshold %.2f%%. %d killed, %d survived, %d timed out, %d not covered.\n\n",
		rep.Score, rep.Threshold, rep.Killed, rep.Survived, rep.TimedOut, rep.NotCovered)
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
