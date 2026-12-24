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

package picker

import (
	"code.vikunja.io/veans/internal/client"
	"github.com/sahilm/fuzzy"
)

// row is one visible line in the picker. matches holds byte offsets into the
// title for highlighting; dimmed rows are kept only as context for a matching
// descendant and are skipped by the cursor.
type row struct {
	project    *client.Project
	title      string
	identifier string
	depth      int
	dimmed     bool
	matches    []int
}

func flatten(forest []*node, query string) []row {
	var rows []row
	var walk func(n *node) bool
	walk = func(n *node) bool {
		matches, matched := matchTitle(query, n.title)

		start := len(rows)
		rows = append(rows, row{})

		descendantKept := false
		for _, c := range n.children {
			if walk(c) {
				descendantKept = true
			}
		}

		if !matched && !descendantKept {
			rows = rows[:start]
			return false
		}
		rows[start] = row{
			project:    n.project,
			title:      n.title,
			identifier: n.identifier,
			depth:      n.depth,
			dimmed:     !matched,
			matches:    matches,
		}
		return true
	}

	for _, n := range forest {
		walk(n)
	}
	return rows
}

func matchTitle(query, title string) (matches []int, matched bool) {
	if query == "" {
		return nil, true
	}
	results := fuzzy.Find(query, []string{title})
	if len(results) == 0 {
		return nil, false
	}
	return results[0].MatchedIndexes, true
}
