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

// Package picker renders an interactive, hierarchical, fuzzy-searchable
// project picker for `veans init`. The pure tree/flatten logic is split from
// the bubbletea TUI so it stays unit-testable.
package picker

import (
	"sort"
	"strings"
	"unicode"

	"code.vikunja.io/veans/internal/client"
)

// node holds the control-stripped title and identifier next to the project:
// project stays untouched because Pick returns it, while everything shown or
// fuzzy-matched uses the clean copies so match indexes line up with the display.
type node struct {
	project    *client.Project
	title      string
	identifier string
	depth      int
	children   []*node
}

// buildForest turns a flat project slice into a depth-annotated forest. A
// project whose ParentProjectID is absent from the input becomes a root —
// this mirrors the frontend's effective-parent behavior so children of a
// hidden or archived parent don't vanish. Siblings are ordered by Position,
// tie-broken by Title.
func buildForest(projects []*client.Project) []*node {
	byID := make(map[int64]*node, len(projects))
	for _, p := range projects {
		if p == nil {
			continue
		}
		byID[p.ID] = &node{project: p, title: stripControl(p.Title), identifier: stripControl(p.Identifier)}
	}

	var roots []*node
	for _, p := range projects {
		if p == nil {
			continue
		}
		n := byID[p.ID]
		parent, ok := byID[p.ParentProjectID]
		if p.ParentProjectID == 0 || !ok {
			roots = append(roots, n)
			continue
		}
		parent.children = append(parent.children, n)
	}

	sortAndAssignDepth(roots, 0)
	return roots
}

func sortAndAssignDepth(nodes []*node, depth int) {
	sort.SliceStable(nodes, func(i, j int) bool {
		a, b := nodes[i], nodes[j]
		if a.project.Position != b.project.Position {
			return a.project.Position < b.project.Position
		}
		return a.title < b.title
	})
	for _, n := range nodes {
		n.depth = depth
		sortAndAssignDepth(n.children, depth+1)
	}
}

// stripControl replaces C0, DEL and C1 runes with spaces: the terminal acts on
// them (newline adds a fake row, ESC/C1 start escape sequences).
func stripControl(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}
