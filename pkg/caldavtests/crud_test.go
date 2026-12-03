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

package caldavtests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCRUDCreate(t *testing.T) {
	// RFC 4791 §5.3.2 (rfc4791.txt line 1358):
	// "A PUT request on a calendar collection creates a new calendar
	//  object resource when the Request-URI does not identify an
	//  existing resource."

	t.Run("PUT with invalid VCALENDAR returns error", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavPUT(t, e, "/dav/projects/36/bad-task.ics", "not a valid vcalendar")

		// Should fail with a 4xx error
		assert.GreaterOrEqual(t, rec.Code, 400,
			"PUT with invalid VCALENDAR should return 4xx error")
		assert.Less(t, rec.Code, 500,
			"PUT with invalid VCALENDAR should not be a server error")
	})

	t.Run("PUT with a VEVENT instead of a VTODO returns 403", func(t *testing.T) {
		e := setupTestEnv(t)

		vevent := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Test//EN\r\nBEGIN:VEVENT\r\nUID:test-event-1\r\nDTSTART:19700101T000000Z\r\nSUMMARY:Non-task event\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
		rec := caldavPUT(t, e, "/dav/projects/36/test-event-1.ics", vevent)

		assert.Equal(t, http.StatusForbidden, rec.Code)
	})

	t.Run("PUT to nonexistent project returns 404", func(t *testing.T) {
		e := setupTestEnv(t)

		vtodo := NewVTodo("test-noproject-uid", "No Project Task").Build()
		rec := caldavPUT(t, e, "/dav/projects/99999/test-noproject-uid.ics", vtodo)

		assert.Equal(t, http.StatusNotFound, rec.Code,
			"PUT to nonexistent project should return 404")
	})
}

func TestCRUDRead(t *testing.T) {
	t.Run("GET nonexistent task returns 404", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavGET(t, e, "/dav/projects/36/nonexistent-uid.ics")

		assert.Equal(t, http.StatusNotFound, rec.Code,
			"GET nonexistent task should return 404")
	})

	t.Run("GET on a non-numeric project returns 404", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavGET(t, e, "/dav/projects/E6948AA3-86CC-40A1-874D-3B0A02FAA781")

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("GET task without .ics suffix", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavGET(t, e, "/dav/projects/36/uid-caldav-test")

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), "UID:uid-caldav-test\n")
	})
}

func assertLastModified(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	lastMod := rec.Header().Get("Last-Modified")
	parsed, err := http.ParseTime(lastMod)
	require.NoError(t, err, "Last-Modified %q", lastMod)
	assert.Greater(t, parsed.Year(), 2000, "Last-Modified %q", lastMod)
}

func TestGETAndHEADTask(t *testing.T) {
	e := setupTestEnv(t)

	get := caldavGET(t, e, taskHref)
	head := caldavRequest(t, e, http.MethodHead, taskHref, "", nil)

	require.Equal(t, http.StatusOK, get.Code)
	require.Equal(t, http.StatusOK, head.Code)

	assert.Equal(t, "text/calendar; component=vcalendar", get.Header().Get("Content-Type"))
	etag := get.Header().Get("ETag")
	assert.Regexp(t, `^"40-\d+"$`, etag)
	assertLastModified(t, get)
	assert.Equal(t, `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:
PRODID:-//Vikunja Todo App//EN
BEGIN:VTODO
UID:uid-caldav-test
DTSTAMP:20181201T011204Z
SUMMARY:Title Caldav Test
DESCRIPTION:Description Caldav Test
STATUS:NEEDS-ACTION
DUE:20230301T150000Z
CREATED:20181201T011204Z
PRIORITY:3
CATEGORIES:Label #4 - visible via other task
LAST-MODIFIED:20181201T011204Z
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20230304T150000Z
ACTION:DISPLAY
DESCRIPTION:Title Caldav Test
END:VALARM
END:VTODO
END:VCALENDAR`, get.Body.String())

	for _, h := range []string{
		"Content-Type",
		"ETag",
		"Last-Modified",
	} {
		assert.Equal(t, get.Header().Get(h), head.Header().Get(h), h)
	}
	assert.Empty(t, head.Body.String())
}

func TestHEADMissingTask(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavRequest(t, e, http.MethodHead, "/dav/projects/36/nonexistent-uid.ics", "", nil)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestGETCollection(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavGET(t, e, "/dav/projects/36")

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "text/calendar", rec.Header().Get("Content-Type"))
	assertLastModified(t, rec)
	assert.Equal(t, len(project36TaskTitles), strings.Count(rec.Body.String(), "BEGIN:VTODO"))
	assert.Contains(t, rec.Body.String(), "PRODID:-//Vikunja Todo App//EN\n")
	assert.Contains(t, rec.Body.String(), "X-WR-CALNAME:Project 36 for Caldav tests\n")
	assert.Regexp(t, `^"36-\d+"$`, rec.Header().Get("ETag"))

	propfind := caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindDiscoveryProps)
	require.Equal(t, 207, propfind.Code)
	responses := parseDAVResponses(t, propfind)
	require.Len(t, responses, 1)
	assert.Equal(t, responses[0].Propstats[200][davName("getetag")].canonical(), rec.Header().Get("ETag"))
}

func TestGETNonCalendarResources(t *testing.T) {
	t.Run("home set", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavGET(t, e, "/dav/projects")

		// caldav-go answers GET on the home set with an internal error.
		assert.Equal(t, http.StatusInternalServerError, rec.Code, "Body:\n%s", rec.Body.String())
	})

	// An empty calendar body with an empty ETag and a zero Last-Modified.
	for _, path := range []string{
		"/dav/",
		"/dav/principals/user15/",
	} {
		t.Run(path, func(t *testing.T) {
			e := setupTestEnv(t)

			rec := caldavGET(t, e, path)

			require.Equal(t, http.StatusOK, rec.Code, "Body:\n%s", rec.Body.String())
			assert.Equal(t, "text/calendar; component=vcalendar", rec.Header().Get("Content-Type"))
			assert.Equal(t, []string{""}, rec.Header()["Etag"])
			assert.Equal(t, zeroLastMod, rec.Header().Get("Last-Modified"))
			assert.Empty(t, rec.Body.String())
		})
	}
}

func assertETagHeader(t *testing.T, rec *httptest.ResponseRecorder, want bool) {
	t.Helper()
	etag, has := rec.Header()["Etag"]
	if want {
		require.True(t, has, "expected an ETag header")
		assert.NotEmpty(t, etag[0])
		return
	}
	assert.False(t, has, "expected no ETag header, got %v", etag)
}

func assertSummary(t *testing.T, e *echo.Echo, path, summary string) {
	t.Helper()
	rec := caldavGET(t, e, path)
	require.Equal(t, http.StatusOK, rec.Code, "GET %s. Body:\n%s", path, rec.Body.String())
	assert.Contains(t, rec.Body.String(), "SUMMARY:"+summary)
}

func TestPUTCreatePreconditions(t *testing.T) {
	const uid = "put-create"
	const path = "/dav/projects/36/" + uid + ".ics"

	tests := []struct {
		name    string
		headers map[string]string
		status  int
	}{
		{
			name:   "no headers",
			status: http.StatusCreated,
		},
		{
			name:    "If-Match etag",
			headers: map[string]string{"If-Match": `"x"`},
			status:  http.StatusPreconditionFailed,
		},
		{
			name:    "If-Match star",
			headers: map[string]string{"If-Match": "*"},
			status:  http.StatusPreconditionFailed,
		},
		{
			name:    "If-None-Match star",
			headers: map[string]string{"If-None-Match": "*"},
			status:  http.StatusCreated,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := setupTestEnv(t)

			rec := caldavPUTWith(t, e, path, NewVTodo(uid, "Created").Build(), tc.headers)

			require.Equal(t, tc.status, rec.Code, "Body:\n%s", rec.Body.String())
			created := tc.status == http.StatusCreated
			assertETagHeader(t, rec, created)
			if created {
				assertSummary(t, e, path, "Created")
			} else {
				assert.Equal(t, http.StatusNotFound, caldavGET(t, e, path).Code)
			}
		})
	}
}

func TestPUTUpdatePreconditions(t *testing.T) {
	const uid = "put-update"
	const path = "/dav/projects/36/" + uid + ".ics"

	tests := []struct {
		name    string
		headers func(etag string) map[string]string
		status  int
	}{
		{
			name:    "no headers",
			headers: func(string) map[string]string { return nil },
			// caldav-go answers an update with 201 rather than 200/204.
			status: http.StatusCreated,
		},
		{
			name:    "matching If-Match",
			headers: func(etag string) map[string]string { return map[string]string{"If-Match": etag} },
			status:  http.StatusCreated,
		},
		{
			name:    "If-Match star",
			headers: func(string) map[string]string { return map[string]string{"If-Match": "*"} },
			status:  http.StatusCreated,
		},
		{
			name:    "stale If-Match",
			headers: func(string) map[string]string { return map[string]string{"If-Match": `"stale"`} },
			status:  http.StatusPreconditionFailed,
		},
		{
			name:    "If-None-Match star",
			headers: func(string) map[string]string { return map[string]string{"If-None-Match": "*"} },
			status:  http.StatusPreconditionFailed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := setupTestEnv(t)
			require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo(uid, "Original").Build()).Code)
			etag := caldavGET(t, e, path).Header().Get("ETag")
			require.NotEmpty(t, etag)

			rec := caldavPUTWith(t, e, path, NewVTodo(uid, "Updated").Build(), tc.headers(etag))

			require.Equal(t, tc.status, rec.Code, "Body:\n%s", rec.Body.String())
			updated := tc.status == http.StatusCreated
			assertETagHeader(t, rec, updated)
			if updated {
				assertSummary(t, e, path, "Updated")
			} else {
				assertSummary(t, e, path, "Original")
			}
		})
	}
}

// ProjectHandler parses the body of a PUT on a collection URL as a task and hands it on.
func TestPUTOnCollection(t *testing.T) {
	t.Run("new UID creates the task", func(t *testing.T) {
		for _, path := range []string{
			"/dav/projects/36",
			"/dav/projects/36/",
		} {
			t.Run(path, func(t *testing.T) {
				e := setupTestEnv(t)
				const uid = "put-on-collection"

				rec := caldavPUT(t, e, path, NewVTodo(uid, "Via collection").Build())

				require.Equal(t, http.StatusCreated, rec.Code, "Body:\n%s", rec.Body.String())
				assertETagHeader(t, rec, true)
				assertSummary(t, e, "/dav/projects/36/"+uid+".ics", "Via collection")
			})
		}
	})

	t.Run("existing UID updates the task", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavPUT(t, e, "/dav/projects/36", NewVTodo("uid-caldav-test", "Overwritten via collection").Build())

		require.Equal(t, http.StatusCreated, rec.Code, "Body:\n%s", rec.Body.String())
		assertETagHeader(t, rec, true)
		assertSummary(t, e, taskHref, "Overwritten via collection")
	})
}

func TestCRUDDelete(t *testing.T) {
	t.Run("DELETE nonexistent task returns 404", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavDELETE(t, e, "/dav/projects/36/nonexistent-uid.ics")

		assert.Equal(t, http.StatusNotFound, rec.Code,
			"DELETE nonexistent task should return 404")
	})

	t.Run("DELETE task removes it from project listing", func(t *testing.T) {
		t.Skip("Known bug: DeleteResource relies on GetResource being called first to populate task ID — delete silently fails")
		e := setupTestEnv(t)

		// First verify task exists in project listing
		rec := caldavGET(t, e, "/dav/projects/36")
		assert.Contains(t, rec.Body.String(), "uid-caldav-test")

		// Delete it
		caldavDELETE(t, e, "/dav/projects/36/uid-caldav-test.ics")

		// Verify it's gone from the listing
		rec2 := caldavGET(t, e, "/dav/projects/36")
		assert.NotContains(t, rec2.Body.String(), "uid-caldav-test")
	})
}

func TestDELETE(t *testing.T) {
	t.Run("collection", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavDELETE(t, e, "/dav/projects/36")

		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, "Body:\n%s", rec.Body.String())
		assert.Empty(t, rec.Body.String())
		assert.Equal(t, http.StatusOK, caldavGET(t, e, taskHref).Code)
	})

	t.Run("stale If-Match", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavRequest(t, e, http.MethodDelete, taskHref, "", map[string]string{"If-Match": `"stale"`})

		assert.Equal(t, http.StatusPreconditionFailed, rec.Code, "Body:\n%s", rec.Body.String())
		assert.Equal(t, http.StatusOK, caldavGET(t, e, taskHref).Code)
	})

	for name, ifMatch := range map[string]func(etag string) string{
		"matching If-Match": func(etag string) string { return etag },
		"If-Match star":     func(string) string { return "*" },
	} {
		t.Run(name, func(t *testing.T) {
			e := setupTestEnv(t)
			etag := caldavGET(t, e, taskHref).Header().Get("ETag")
			require.NotEmpty(t, etag)

			rec := caldavRequest(t, e, http.MethodDelete, taskHref, "", map[string]string{"If-Match": ifMatch(etag)})

			assert.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
			assert.Equal(t, http.StatusNotFound, caldavGET(t, e, taskHref).Code)
		})
	}
}

func storedTask(t *testing.T, uid string) *models.Task {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	tasks, err := models.GetTasksByUIDs(s, []string{uid}, &testuser15)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	return tasks[0]
}

func TestPUTUpdatesTheRenderedFields(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Updated title").
		Description("Updated description").
		Priority(9).
		Due(time.Date(2023, 3, 5, 15, 0, 0, 0, time.UTC)).
		Status("COMPLETED").
		Build())

	require.Equal(t, http.StatusCreated, rec.Code, "Body:\n%s", rec.Body.String())
	task := storedTask(t, "uid-caldav-test")
	assert.Equal(t, "Updated title", task.Title)
	assert.Contains(t, task.Description, "Updated description")
	assert.Equal(t, int64(1), task.Priority)
	assert.True(t, task.Done)
	assert.True(t, task.DueDate.Equal(time.Date(2023, 3, 5, 15, 0, 0, 0, time.UTC)), "due date %s", task.DueDate)
}

// Clients echo the resource back on every update.
func TestPUTKeepsDTENDWhenTheBodyIsSentAgain(t *testing.T) {
	e := setupTestEnv(t)
	const path = "/dav/projects/36/put-dtend.ics"
	body := NewVTodo("put-dtend", "With an end").
		Due(time.Date(2023, 3, 4, 15, 0, 0, 0, time.UTC)).
		DtStart(time.Date(2023, 3, 1, 9, 0, 0, 0, time.UTC)).
		ExtraProp("DTEND:20230301T170000Z").
		Build()
	end := time.Date(2023, 3, 1, 17, 0, 0, 0, time.UTC)

	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, body).Code)
	assert.True(t, storedTask(t, "put-dtend").EndDate.Equal(end), "end date %s", storedTask(t, "put-dtend").EndDate)

	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, body).Code)
	assert.True(t, storedTask(t, "put-dtend").EndDate.Equal(end), "end date %s", storedTask(t, "put-dtend").EndDate)
}

func TestPUTCompletesARepeatingTask(t *testing.T) {
	for name, body := range map[string]string{
		"with DUE": NewVTodo("uid-caldav-test", "Title Caldav Test").Due(time.Date(2023, 3, 1, 15, 0, 0, 0, time.UTC)).Status("COMPLETED").Build(),
		// Most clients send only STATUS:COMPLETED back.
		"without DUE": NewVTodo("uid-caldav-test", "Title Caldav Test").Status("COMPLETED").Build(),
	} {
		t.Run(name, func(t *testing.T) {
			e := setupTestEnv(t)
			s := db.NewSession()
			_, err := s.ID(int64(40)).Cols("repeat_after").Update(&models.Task{RepeatAfter: 86400})
			require.NoError(t, err)
			require.NoError(t, s.Commit())
			s.Close()
			before := storedTask(t, "uid-caldav-test").DueDate
			require.False(t, before.IsZero())

			rec := caldavPUT(t, e, taskHref, body)

			require.Equal(t, http.StatusCreated, rec.Code, "Body:\n%s", rec.Body.String())
			after := storedTask(t, "uid-caldav-test")
			assert.False(t, after.Done)
			assert.Equal(t, int64(86400), after.RepeatAfter)
			assert.True(t, after.DueDate.After(before), "due date %s, was %s", after.DueDate, before)
		})
	}
}
