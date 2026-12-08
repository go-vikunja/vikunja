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

	hierachie, err := convertMicrosoftTodoData(microsoftTodoData)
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
	assert.Contains(t, upstreamErr.Body, "MailboxNotEnabledForRESTAPI")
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

func TestConvertDueDates(t *testing.T) {
	t.Run("mixed timezones use home offset for intended day", func(t *testing.T) {
		hkZone := time.FixedZone("", 8*60*60)
		reminderTime, err := time.Parse(time.RFC3339, "2026-03-31T13:00:00Z")
		require.NoError(t, err)

		data := []*project{
			{
				DisplayName: "Home",
				Tasks: []*task{
					{
						Title:  "HK 1",
						Status: "notStarted",
						DueDateTime: &dateTimeTimeZone{
							DateTime: "2026-03-30T16:00:00.0000000",
							TimeZone: "UTC",
						},
					},
					{
						Title:  "HK 2",
						Status: "notStarted",
						DueDateTime: &dateTimeTimeZone{
							DateTime: "2026-03-31T16:00:00.0000000",
							TimeZone: "UTC",
						},
					},
					{
						Title:  "Sydney",
						Status: "notStarted",
						DueDateTime: &dateTimeTimeZone{
							DateTime: "2026-03-31T13:00:00.0000000",
							TimeZone: "UTC",
						},
						ReminderDateTime: &dateTimeTimeZone{
							DateTime: "2026-03-31T13:00:00.0000000",
							TimeZone: "UTC",
						},
					},
				},
			},
		}

		got, err := convertMicrosoftTodoData(data)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Len(t, got[1].Tasks, 3)

		assert.True(t, got[1].Tasks[0].DueDate.Equal(time.Date(2026, 3, 31, 0, 0, 0, 0, hkZone)))
		assert.True(t, got[1].Tasks[1].DueDate.Equal(time.Date(2026, 4, 1, 0, 0, 0, 0, hkZone)))

		sydneyTask := got[1].Tasks[2]
		assert.True(t, sydneyTask.DueDate.Equal(time.Date(2026, 4, 1, 0, 0, 0, 0, hkZone)))
		require.Len(t, sydneyTask.Reminders, 1)
		assert.True(t, sydneyTask.Reminders[0].Reminder.Equal(reminderTime))
	})

	t.Run("single timezone import stays unchanged", func(t *testing.T) {
		raw1, err := time.Parse(time.RFC3339, "2026-04-01T07:00:00Z")
		require.NoError(t, err)
		raw2, err := time.Parse(time.RFC3339, "2026-04-02T07:00:00Z")
		require.NoError(t, err)

		data := []*project{
			{
				DisplayName: "US",
				Tasks: []*task{
					{
						Title:  "Task 1",
						Status: "notStarted",
						DueDateTime: &dateTimeTimeZone{
							DateTime: "2026-04-01T07:00:00.0000000",
							TimeZone: "UTC",
						},
					},
					{
						Title:  "Task 2",
						Status: "notStarted",
						DueDateTime: &dateTimeTimeZone{
							DateTime: "2026-04-02T07:00:00.0000000",
							TimeZone: "UTC",
						},
					},
				},
			},
		}

		got, err := convertMicrosoftTodoData(data)
		require.NoError(t, err)
		require.Len(t, got, 2)
		require.Len(t, got[1].Tasks, 2)

		assert.True(t, got[1].Tasks[0].DueDate.Equal(raw1))
		assert.True(t, got[1].Tasks[1].DueDate.Equal(raw2))
	})
}
