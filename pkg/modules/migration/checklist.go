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
	"fmt"
	"html"
	"strings"
)

// ChecklistHTML renders a checklist the way richtext.MarkdownToHTML does, or nothing without items.
func ChecklistHTML[T any](name string, items []T, item func(T) (name string, done bool)) string {
	if len(items) == 0 {
		return ""
	}

	var list strings.Builder
	list.WriteString("\n<h2>" + html.EscapeString(name) + "</h2>\n" + `<ul data-type="taskList">`)
	for _, i := range items {
		itemName, done := item(i)
		fmt.Fprintf(&list, "\n"+`<li data-type="taskItem" data-checked="%t"><p>%s</p></li>`, done, html.EscapeString(itemName))
	}
	list.WriteString("\n</ul>")
	return list.String()
}
