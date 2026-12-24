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

package commands

import (
	"testing"

	"code.vikunja.io/veans/internal/client"
)

func TestIsReady(t *testing.T) {
	const todoBucket int64 = 11
	const viewID int64 = 7

	cases := []struct {
		name string
		task *client.Task
		want bool
	}{
		{
			name: "in todo, no relations -> ready",
			task: &client.Task{
				ID:      1,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
			},
			want: true,
		},
		{
			name: "subtask with only parenttask + blocking -> ready",
			task: &client.Task{
				ID:      2,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTasks: map[string][]*client.Task{
					"parenttask": {{ID: 1, Done: false}},
					"blocking":   {{ID: 3, Done: false}},
				},
			},
			want: true,
		},
		{
			name: "blocked by incomplete task -> not ready",
			task: &client.Task{
				ID:      3,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTasks: map[string][]*client.Task{
					"blocked": {{ID: 2, Done: false}},
				},
			},
			want: false,
		},
		{
			name: "blocked by completed task -> ready",
			task: &client.Task{
				ID:      3,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTasks: map[string][]*client.Task{
					"blocked": {{ID: 2, Done: true}},
				},
			},
			want: true,
		},
		{
			name: "blocked by scrapped task -> ready",
			task: &client.Task{
				ID:      3,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTasks: map[string][]*client.Task{
					"blocked": {{ID: 99, Done: false}},
				},
			},
			want: true,
		},
		{
			name: "done task -> not ready",
			task: &client.Task{
				ID:      4,
				Done:    true,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
			},
			want: false,
		},
		{
			name: "in another bucket -> not ready",
			task: &client.Task{
				ID:      5,
				Buckets: []*client.Bucket{{ID: 99, ProjectViewID: viewID}},
			},
			want: false,
		},
		{
			name: "blocked by mix of done and incomplete -> not ready",
			task: &client.Task{
				ID:      6,
				Buckets: []*client.Bucket{{ID: todoBucket, ProjectViewID: viewID}},
				RelatedTasks: map[string][]*client.Task{
					"blocked": {{ID: 7, Done: true}, {ID: 8, Done: false}},
				},
			},
			want: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isReady(tc.task, todoBucket, viewID, map[int64]bool{99: true}); got != tc.want {
				t.Fatalf("isReady = %v, want %v", got, tc.want)
			}
		})
	}
}
