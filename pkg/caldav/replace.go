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

package caldav

import (
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

// A PUT replaces what the renderer writes, absent fields included; RRULE is never parsed, so recurrence stays server-owned.
// A task needs a title, so an absent SUMMARY keeps the stored one, as on main.
// An end the renderer couldn't express as DURATION is kept unless the client sends one.
func replaceOwnedFields(stored *models.Task, parsed *ParsedTodo) {
	endRendered := TaskDates(stored).Duration() > 0
	if parsed.Title != "" {
		stored.Title = parsed.Title
	}
	stored.Description = parsed.Description
	stored.Done = parsed.Done
	stored.Priority = parsed.Priority
	if !parsed.unreadable.due {
		stored.DueDate = parsed.DueDate
	}
	if !parsed.unreadable.start {
		stored.StartDate = parsed.StartDate
	}
	if !parsed.unreadable.end && (endRendered || !parsed.EndDate.IsZero()) {
		stored.EndDate = parsed.EndDate
	}
	if !parsed.unreadable.color {
		stored.HexColor = parsed.HexColor
	}
	stored.Reminders = parsed.Reminders
}

// CHILD lines only mirror the children's PARENT lines, which clients often send alone, so subtasks are replaced only when named.
func ownedRelations(parsed *models.Task) map[models.RelationKind][]string {
	owned := map[models.RelationKind][]string{
		models.RelationKindParenttask: {},
	}
	for kind, tasks := range parsed.RelatedTasks {
		uids := make([]string, 0, len(tasks))
		for _, task := range tasks {
			uids = append(uids, task.UID)
		}
		owned[kind] = uids
	}
	return owned
}

// An unchanged markdown keeps the stored HTML, so a no-op write does not move Updated.
func descriptionToHTML(s *xorm.Session, a web.Auth, projectID int64, storedHTML, markdown string) (string, error) {
	if !richtext.Changed(storedHTML, markdown) {
		return storedHTML, nil
	}
	scope := func(s *xorm.Session) ([]int64, error) {
		return models.VisibleProjectUserIDs(s, projectID, a)
	}
	return richtext.MarkdownToHTMLWithMentions(s, a, scope, markdown)
}

func labelTitles(labels []*models.Label) []string {
	titles := make([]string, 0, len(labels))
	for _, label := range labels {
		titles = append(titles, label.Title)
	}
	return titles
}
