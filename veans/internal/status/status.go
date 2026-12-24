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

// Package status maps the veans statuses to Vikunja buckets and the done flag.
package status

import (
	"strings"

	"code.vikunja.io/veans/internal/config"
	"code.vikunja.io/veans/internal/output"
)

type Status string

const (
	Todo       Status = "todo"
	InProgress Status = "in-progress"
	InReview   Status = "in-review"
	Completed  Status = "completed"
	Scrapped   Status = "scrapped"
)

func All() []Status {
	return []Status{Todo, InProgress, InReview, Completed, Scrapped}
}

// The first entry is the canonical title; the others are Vikunja's default buckets.
var BucketTitleAliases = map[Status][]string{
	Todo:       {"Todo", "To-Do", "ToDo", "To Do", "To do", "Backlog"},
	InProgress: {"In Progress", "In-Progress", "Doing", "WIP", "In progress"},
	InReview:   {"In Review", "In-Review", "Review", "In review"},
	Completed:  {"Done", "Completed", "Complete"},
	Scrapped:   {"Scrapped", "Cancelled", "Canceled", "Won't Do", "Wontfix"},
}

func MatchBucketTitle(s Status, title string) bool {
	want := normalizeBucketTitle(title)
	for _, alias := range BucketTitleAliases[s] {
		if normalizeBucketTitle(alias) == want {
			return true
		}
	}
	return false
}

func normalizeBucketTitle(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func (s Status) BucketTitle() string {
	if aliases, ok := BucketTitleAliases[s]; ok && len(aliases) > 0 {
		return aliases[0]
	}
	return ""
}

// Scrapped is not done: Vikunja un-marks a task once it leaves the view's done bucket.
func (s Status) Done() bool {
	return s == Completed
}

func Parse(raw string) (Status, error) {
	n := strings.TrimSpace(strings.ToLower(raw))
	n = strings.ReplaceAll(n, "_", "-")
	n = strings.ReplaceAll(n, " ", "-")
	switch n {
	case "todo":
		return Todo, nil
	case "in-progress", "wip", "doing":
		return InProgress, nil
	case "in-review", "review":
		return InReview, nil
	case "completed", "done":
		return Completed, nil
	case "scrapped", "cancelled", "canceled":
		return Scrapped, nil
	}
	return "", output.New(output.CodeValidation,
		"unknown status %q (expected one of: %s)",
		raw, strings.Join(allStrings(), ", "))
}

func BucketID(s Status, b config.Buckets) int64 {
	switch s {
	case Todo:
		return b.Todo
	case InProgress:
		return b.InProgress
	case InReview:
		return b.InReview
	case Completed:
		return b.Done
	case Scrapped:
		return b.Scrapped
	}
	return 0
}

func allStrings() []string {
	out := make([]string, 0, 5)
	for _, s := range All() {
		out = append(out, string(s))
	}
	return out
}
