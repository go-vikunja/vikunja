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

package migration

import (
	"testing"

	"code.vikunja.io/api/pkg/richtext"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestChecklistHTML(t *testing.T) {
	render := func(name string, items ...string) string {
		return ChecklistHTML(name, items, func(item string) (string, bool) {
			return item, item == "done"
		})
	}

	t.Run("no items", func(t *testing.T) {
		assert.Empty(t, render("list"))
	})
	t.Run("same shape as rendered markdown", func(t *testing.T) {
		want, err := richtext.MarkdownToHTML("## list\n\n- [x] done\n- [ ] open")
		require.NoError(t, err)
		assert.Equal(t, "\n"+want, render("list", "done", "open"))
	})
	t.Run("names stay literal", func(t *testing.T) {
		html := render("<1>", "&lt; <b> **x**", "https://vikunja.io/a", "two\n\nlines")
		assert.Contains(t, html, "<h2>&lt;1&gt;</h2>")
		assert.Contains(t, html, "<p>&amp;lt; &lt;b&gt; **x**</p>")
		assert.Contains(t, html, "<p>https://vikunja.io/a</p>")
		assert.Contains(t, html, "<p>two\n\nlines</p>")
	})
}
