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
	"regexp"
	"strings"
	"testing"
	"unicode"

	"code.vikunja.io/veans/internal/client"
)

func TestView_StripsControlCharacters(t *testing.T) {
	const hostile = "evil\x1bP1$r\x1b\\\n\r\t\u009b2J\u0090x\x7f"
	p := &client.Project{ID: 1, Title: hostile, Identifier: hostile}
	m := newModel(buildForest([]*client.Project{p}))

	sgr := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	check := func(out string) {
		t.Helper()
		out = sgr.ReplaceAllString(out, "")
		for _, r := range strings.ReplaceAll(out, "\n", "") {
			if unicode.IsControl(r) {
				t.Fatalf("control rune %U in view:\n%q", r, out)
			}
		}
		// query line + 1 project row + create row + status line
		if n := strings.Count(out, "\n"); n != 4 {
			t.Fatalf("got %d lines, want 4:\n%q", n, out)
		}
	}
	check(m.View().Content)
}

func TestView_KeepsMatchIndexesAlignedAfterStripping(t *testing.T) {
	p := &client.Project{ID: 1, Title: "a\nbc"}
	m := newModel(buildForest([]*client.Project{p}))
	m.query = "bc"
	m.recompute()

	if got := m.rows[0].matches; len(got) != 2 || got[0] != 2 || got[1] != 3 {
		t.Fatalf("matches = %v, want [2 3]", got)
	}
	if m.rows[0].project != p {
		t.Fatal("picked project must stay the original")
	}
}

func TestView_HighlightsMultibyteTitles(t *testing.T) {
	m := newModel(buildForest([]*client.Project{{ID: 1, Title: "Äpfel für Öl"}}))
	m.query = "für"
	m.recompute()

	want := "Äpfel " + matchStyle.Render("f") + matchStyle.Render("ü") + matchStyle.Render("r") + " Öl"
	if got := m.View().Content; !strings.Contains(got, want) {
		t.Errorf("got %q, want it to contain %q", got, want)
	}
}
