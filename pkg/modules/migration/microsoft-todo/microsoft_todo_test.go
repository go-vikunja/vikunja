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

package microsofttodo

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"

	"github.com/d4l3k/messagediff"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConverting(t *testing.T) {

	testtime := &dateTimeTimeZone{
		DateTime: "2020-12-18T03:00:00.4770000",
		TimeZone: "UTC",
	}

	testtimeTime, err := time.Parse(time.RFC3339Nano, "2020-12-18T03:00:00.4770000Z")
	require.NoError(t, err)

	microsoftTodoData := []*project{
		{
			DisplayName: "Project 1",
			Tasks: []*task{
				{
					Title:  "Task 1",
					Status: "notStarted",
					Body: &body{
						Content:     "This is a description",
						ContentType: "text",
					},
				},
				{
					Title:             "Task 2",
					Status:            "completed",
					CompletedDateTime: testtime,
				},
				{
					Title:      "Task 3",
					Status:     "notStarted",
					Importance: "low",
				},
				{
					Title:      "Task 4",
					Status:     "notStarted",
					Importance: "high",
				},
				{
					Title:            "Task 5",
					Status:           "notStarted",
					IsReminderOn:     true,
					ReminderDateTime: testtime,
				},
				{
					Title:       "Task 6",
					Status:      "notStarted",
					DueDateTime: testtime,
				},
				{
					Title:       "Task 7",
					Status:      "notStarted",
					DueDateTime: testtime,
					Recurrence: &recurrence{
						Pattern: &pattern{
							// Every week
							Type:     "weekly",
							Interval: 1,
						},
					},
				},
			},
		},
		{
			DisplayName: "Project 2",
			Tasks: []*task{
				{
					Title:  "Task 1",
					Status: "notStarted",
				},
				{
					Title:  "Task 2",
					Status: "notStarted",
				},
			},
		},
	}

	expectedHierachie := []*models.ProjectWithTasksAndBuckets{
		{
			Project: models.Project{
				Title: "Migrated from Microsoft Todo",
				ID:    1,
			},
		},
		{
			Project: models.Project{
				ID:              2,
				ParentProjectID: models.Ptr(int64(1)),
				Title:           "Project 1",
			},
			Tasks: []*models.TaskWithComments{
				{
					Task: models.Task{
						Title:       "Task 1",
						Description: "This is a description",
					},
				},
				{
					Task: models.Task{
						Title:  "Task 2",
						Done:   true,
						DoneAt: testtimeTime,
					},
				},
				{
					Task: models.Task{
						Title:    "Task 3",
						Priority: 1,
					},
				},
				{
					Task: models.Task{
						Title:    "Task 4",
						Priority: 3,
					},
				},
				{
					Task: models.Task{
						Title: "Task 5",
						Reminders: []*models.TaskReminder{
							{
								Reminder: testtimeTime,
							},
						},
					},
				},
				{
					Task: models.Task{
						Title:   "Task 6",
						DueDate: testtimeTime,
					},
				},
				{
					Task: models.Task{
						Title:       "Task 7",
						DueDate:     testtimeTime,
						RepeatAfter: 60 * 60 * 24 * 7, // The amount of seconds in a week
					},
				},
			},
		},
		{
			Project: models.Project{
				Title:           "Project 2",
				ID:              3,
				ParentProjectID: models.Ptr(int64(1)),
			},
			Tasks: []*models.TaskWithComments{
				{
					Task: models.Task{
						Title: "Task 1",
					},
				},
				{
					Task: models.Task{
						Title: "Task 2",
					},
				},
			},
		},
	}

	hierachie, err := convertMicrosoftTodoData(microsoftTodoData, time.UTC)
	require.NoError(t, err)
	assert.NotNil(t, hierachie)
	if diff, equal := messagediff.PrettyDiff(hierachie, expectedHierachie); !equal {
		t.Errorf("converted microsoft todo data = %v, want %v, diff: %v", hierachie, expectedHierachie, diff)
	}
}

func TestMakeAuthenticatedGetRequestUpstreamError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":"itemNotFound","innerError":{"code":"MailboxNotEnabledForRESTAPI"}}}`))
	}))
	t.Cleanup(srv.Close)

	prevPrefix := apiPrefix
	apiPrefix = srv.URL + "/"
	t.Cleanup(func() { apiPrefix = prevPrefix })

	err := makeAuthenticatedGetRequest("token", "lists/delta", &projectsResponse{})

	var upstreamErr *migration.ErrUpstreamRequestFailed
	require.ErrorAs(t, err, &upstreamErr)
	assert.Equal(t, http.StatusNotFound, upstreamErr.StatusCode)
	assert.Empty(t, upstreamErr.Body)
	assert.NotContains(t, err.Error(), "MailboxNotEnabledForRESTAPI")
}

func TestMakeAuthenticatedGetRequestTooLarge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"value":[],"padding":"` + strings.Repeat("x", 2048) + `"}`))
	}))
	t.Cleanup(srv.Close)

	prevPrefix, prevMax := apiPrefix, migration.MaxResponseBytes
	apiPrefix = srv.URL + "/"
	migration.MaxResponseBytes = 1024
	t.Cleanup(func() { apiPrefix, migration.MaxResponseBytes = prevPrefix, prevMax })

	err := makeAuthenticatedGetRequest("token", "lists/delta", &projectsResponse{})
	require.ErrorIs(t, err, migration.ErrResponseTooLarge)
}

func TestGetMicrosoftTodoDataItemLimit(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/lists/delta" {
			_, _ = w.Write([]byte(`{"value":[{"id":"l1","displayName":"list"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"value":[{"id":"t","title":"task"}],"@odata.nextLink":"` + srv.URL + `/lists/l1/tasks"}`))
	}))
	t.Cleanup(srv.Close)

	prevPrefix := apiPrefix
	apiPrefix = srv.URL + "/"
	config.MigrationMaxItems.Set(5)
	t.Cleanup(func() {
		apiPrefix = prevPrefix
		config.MigrationMaxItems.Set(100000)
	})

	_, err := getMicrosoftTodoData("token")
	var limitErr *migration.ErrImportItemLimitExceeded
	require.ErrorAs(t, err, &limitErr)
}

func TestDueDateInZone(t *testing.T) {
	zone := func(name string) *time.Location {
		loc, err := time.LoadLocation(name)
		require.NoError(t, err)
		return loc
	}

	tests := []struct {
		name  string
		user  string
		setIn string
		y     int
		m     time.Month
		d     int
	}{
		{"set at home", "Asia/Hong_Kong", "Asia/Hong_Kong", 2026, 4, 1},
		{"set while travelling east", "Asia/Hong_Kong", "Australia/Sydney", 2026, 4, 1},
		{"set while travelling west", "America/Los_Angeles", "Europe/London", 2026, 4, 1},
		{"home winter date", "America/Los_Angeles", "America/Los_Angeles", 2026, 1, 15},
		{"home summer date", "America/Los_Angeles", "America/Los_Angeles", 2026, 7, 15},
		{"UTC-10 not read as UTC+14", "Pacific/Honolulu", "Pacific/Honolulu", 2026, 4, 1},
		{"UTC+14 not read as UTC-10", "Pacific/Kiritimati", "Pacific/Kiritimati", 2026, 4, 1},
		{"set in UTC+13 by a UTC+8 user", "Asia/Hong_Kong", "Pacific/Auckland", 2026, 1, 15},
		{"half-hour offset", "Asia/Kolkata", "Asia/Kolkata", 2026, 4, 1},
		{"quarter-hour offset", "Asia/Hong_Kong", "Asia/Kathmandu", 2026, 4, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			due := time.Date(tt.y, tt.m, tt.d, 0, 0, 0, 0, zone(tt.setIn)).UTC()
			want := time.Date(tt.y, tt.m, tt.d, 0, 0, 0, 0, zone(tt.user))
			got := dueDateInZone(due, zone(tt.user))
			assert.True(t, got.Equal(want), "got %s, want %s", got, want)
		})
	}

	t.Run("non-midnight time stays unchanged", func(t *testing.T) {
		due := time.Date(2026, 4, 1, 9, 7, 0, 0, time.UTC)
		assert.True(t, dueDateInZone(due, zone("Asia/Hong_Kong")).Equal(due))
	})
}

func TestMicrosoftTodoRetriesOnlyIncompletePage(t *testing.T) {
	var lists, tasks int
	mux := http.NewServeMux()
	mux.HandleFunc("GET /lists/delta", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer token", r.Header.Get("Authorization"))
		lists++
		_, _ = w.Write([]byte(`{"value":[{"id":"one"}]}`))
	})
	mux.HandleFunc("GET /lists/one/tasks", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer token", r.Header.Get("Authorization"))
		tasks++
		switch tasks {
		case 1:
			w.WriteHeader(http.StatusNoContent)
		case 2:
			_, _ = w.Write([]byte(`{"value":[`))
		default:
			_, _ = w.Write([]byte(`{"value":[{"id":"ok"}]}`))
		}
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	prev := apiPrefix
	apiPrefix = srv.URL + "/"
	t.Cleanup(func() { apiPrefix = prev })

	projects, err := getMicrosoftTodoData("token")
	require.NoError(t, err)
	require.Len(t, projects, 1)
	require.Len(t, projects[0].Tasks, 1)
	assert.Equal(t, "ok", projects[0].Tasks[0].ID)
	assert.Equal(t, 1, lists)
	assert.Equal(t, 3, tasks)
}

func TestMicrosoftTodoEmptyCollectionIsValid(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte("[]"))
	}))
	t.Cleanup(srv.Close)
	prev := apiPrefix
	apiPrefix = srv.URL + "/"
	t.Cleanup(func() { apiPrefix = prev })
	projects, err := getMicrosoftTodoData("token")
	require.NoError(t, err)
	require.Empty(t, projects)
	require.Equal(t, 1, calls)
}
