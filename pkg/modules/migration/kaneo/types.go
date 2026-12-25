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

package kaneo

import "time"

type workspace struct {
	Projects    []project `json:"-"`
	ID          string
	Name        string
	Description string
	Slug        string
}

type project struct {
	ID, Name, Description string
	ArchivedAt            time.Time
	Columns               []column   `json:"-"`
	Tasks                 []*task    `json:"-"`
	Relations             []relation `json:"-"`
}
type boardPage struct {
	Data struct {
		Columns                     []column
		PlannedTasks, ArchivedTasks []*task
	}
	Pagination struct{ TotalPages, RelatedTotalPages int }
}
type column struct {
	Slug, Name string
	Position   int
	IsFinal    bool
	Tasks      []*task
}
type task struct {
	ID, Title, Description, Priority, Status string
	DescriptionDeferred                      bool
	Position                                 int
	StartDate, DueDate, CreatedAt            time.Time
	Recurrence                               recurrence
	Labels                                   []label
	ExternalLinks                            []externalLink
	Comments                                 []comment    `json:"-"`
	Fields                                   []fieldValue `json:"-"`
}
type recurrence struct {
	Frequency string
	Interval  int
	Weekdays  []int
}
type label struct{ ID, Name, Color string }
type externalLink struct{ ID, Title, URL string }
type comment struct {
	Content              string
	CreatedAt, UpdatedAt time.Time
	User                 struct{ Name string }
}
type fieldValue struct{ TaskID, FieldName, Value string }
type relation struct{ SourceTaskID, TargetTaskID, RelationType string }
