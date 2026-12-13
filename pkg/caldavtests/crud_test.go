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
	"xorm.io/builder"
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
	assert.Regexp(t, `^"40-[0-9a-f]{16}"$`, etag)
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

		for _, method := range []string{
			http.MethodGet,
			http.MethodHead,
		} {
			rec := caldavRequest(t, e, method, "/dav/projects", "", nil)

			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, "%s. Body:\n%s", method, rec.Body.String())
			assert.Equal(t, allowHomeSet, rec.Header().Get("Allow"), method)
		}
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

func TestCRUDUpdate(t *testing.T) {
	t.Run("PUT replacing a task with a VEVENT returns 403", func(t *testing.T) {
		e := setupTestEnv(t)

		vevent := "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//Test//EN\r\nBEGIN:VEVENT\r\nUID:uid-caldav-test\r\nDTSTART:19700101T000000Z\r\nSUMMARY:Non-task event\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"
		rec := caldavPUT(t, e, taskHref, vevent)

		assert.Equal(t, http.StatusForbidden, rec.Code)
		assertSummary(t, e, taskHref, "Title Caldav Test")
	})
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
			status:  http.StatusNoContent,
		},
		{
			name:    "If-Match listing the etag",
			headers: func(etag string) map[string]string { return map[string]string{"If-Match": `"stale", ` + etag} },
			status:  http.StatusNoContent,
		},
		{
			name:    "If-Match star",
			headers: func(string) map[string]string { return map[string]string{"If-Match": "*"} },
			status:  http.StatusNoContent,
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
		{
			name:    "If-None-Match listing the weak etag",
			headers: func(etag string) map[string]string { return map[string]string{"If-None-Match": `"stale", W/` + etag} },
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
			updated := tc.status == http.StatusNoContent
			assertETagHeader(t, rec, updated)
			if updated {
				assertSummary(t, e, path, "Updated")
			} else {
				assertSummary(t, e, path, "Original")
			}
		})
	}
}

// Stores updated at a fixed instant, as a write landing in that second would.
func pinUpdated(t *testing.T, uid string, at time.Time) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	_, err := s.Where("uid = ?", uid).Cols("updated").NoAutoTime().Update(&models.Task{Updated: at})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
}

// #4536
func TestPUTStaleIfMatchWithinTheSameSecond(t *testing.T) {
	e := setupTestEnv(t)
	const uid = "etag-same-second"
	const path = "/dav/projects/36/" + uid + ".ics"
	sameSecond := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo(uid, "Original").Build()).Code)
	pinUpdated(t, uid, sameSecond)
	staleETag := caldavGET(t, e, path).Header().Get("ETag")
	require.NotEmpty(t, staleETag)

	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, path, NewVTodo(uid, "Edited by A").Build()).Code)
	pinUpdated(t, uid, sameSecond)
	assert.NotEqual(t, staleETag, caldavGET(t, e, path).Header().Get("ETag"))

	rec := caldavPUTWith(t, e, path, NewVTodo(uid, "Edited by B").Build(), map[string]string{"If-Match": staleETag})

	assert.Equal(t, http.StatusPreconditionFailed, rec.Code, "Body:\n%s", rec.Body.String())
	assertSummary(t, e, path, "Edited by A")
}

// A client keeps the ETag a PUT answers with for its next If-Match.
func TestPUTAnswersTheStoredETag(t *testing.T) {
	e := setupTestEnv(t)
	const uid = "put-etag"
	const path = "/dav/projects/36/" + uid + ".ics"

	for _, body := range []string{
		NewVTodo(uid, "Created").Build(),
		NewVTodo(uid, "Updated").Description("Some description").Categories("etag-label").Build(),
	} {
		rec := caldavPUT(t, e, path, body)
		require.Less(t, rec.Code, 300, "Body:\n%s", rec.Body.String())
		etag := rec.Header().Get("ETag")
		require.NotEmpty(t, etag)
		assert.Equal(t, etag, caldavGET(t, e, path).Header().Get("ETag"))
	}
}

// #4683
func TestPUTAlarmsETagMatchesStoredTask(t *testing.T) {
	earlier := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	later := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	due := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		seed string
		body func(uid string) string
	}{
		{
			name: "out-of-order absolute alarms on create",
			body: func(uid string) string {
				return NewVTodo(uid, "Out of order create").
					AlarmAbsolute(later).
					AlarmAbsolute(earlier).
					Build()
			},
		},
		{
			name: "out-of-order absolute alarms on update",
			seed: "Initial",
			body: func(uid string) string {
				return NewVTodo(uid, "Out of order update").
					AlarmAbsolute(later).
					AlarmAbsolute(earlier).
					Build()
			},
		},
		{
			name: "duplicate absolute alarms on create",
			body: func(uid string) string {
				return NewVTodo(uid, "Duplicate create").
					AlarmAbsolute(earlier).
					AlarmAbsolute(earlier).
					Build()
			},
		},
		{
			name: "duplicate absolute alarms on update",
			seed: "Initial",
			body: func(uid string) string {
				return NewVTodo(uid, "Duplicate update").
					AlarmAbsolute(earlier).
					AlarmAbsolute(earlier).
					Build()
			},
		},
		{
			name: "out-of-order relative alarms on update",
			seed: "Initial",
			body: func(uid string) string {
				return NewVTodo(uid, "Relative alarms update").
					Due(due).
					AlarmRelativeEnd("-PT10M").
					AlarmRelativeEnd("-PT1H").
					Build()
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := setupTestEnv(t)
			const uid = "put-alarm-etag"
			const path = "/dav/projects/36/" + uid + ".ics"

			if tc.seed != "" {
				require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo(uid, tc.seed).Build()).Code)
			}

			rec := caldavPUT(t, e, path, tc.body(uid))
			require.Less(t, rec.Code, 300, "Body:\n%s", rec.Body.String())
			putETag := rec.Header().Get("ETag")
			require.NotEmpty(t, putETag)

			getRec := caldavGET(t, e, path)
			require.Equal(t, http.StatusOK, getRec.Code)
			assert.Equal(t, putETag, getRec.Header().Get("ETag"))

			next := caldavPUTWith(t, e, path, NewVTodo(uid, "Follow-up").Build(), map[string]string{
				"If-Match": putETag,
			})
			assert.Equal(t, http.StatusNoContent, next.Code, "Body:\n%s", next.Body.String())
		})
	}
}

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

		require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
		assertETagHeader(t, rec, true)
		assertSummary(t, e, taskHref, "Overwritten via collection")
	})

	t.Run("existing UID with the stored ETag in If-Match", func(t *testing.T) {
		e := setupTestEnv(t)
		etag := caldavGET(t, e, taskHref).Header().Get("ETag")
		require.NotEmpty(t, etag)

		// The body's DTSTAMP has nothing to do with the stored task's ETag.
		body := NewVTodo("uid-caldav-test", "Matched via collection").DtStamp(time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)).Build()
		rec := caldavPUTWith(t, e, "/dav/projects/36", body, map[string]string{"If-Match": etag})

		require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
		assertSummary(t, e, taskHref, "Matched via collection")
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
		e := setupTestEnv(t)

		// Other UIDs in the project share this one as a prefix.
		uidLine := `(?m)^UID:uid-caldav-test\r?$`

		rec := caldavGET(t, e, "/dav/projects/36")
		assert.Regexp(t, uidLine, rec.Body.String())

		del := caldavDELETE(t, e, "/dav/projects/36/uid-caldav-test.ics")
		assert.Equal(t, http.StatusNoContent, del.Code)

		rec2 := caldavGET(t, e, "/dav/projects/36")
		assert.NotRegexp(t, uidLine, rec2.Body.String())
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

	t.Run("If-None-Match star", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavRequest(t, e, http.MethodDelete, taskHref, "", map[string]string{"If-None-Match": "*"})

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

func TestConditionalGET(t *testing.T) {
	e := setupTestEnv(t)

	for _, path := range []string{
		taskHref,
		"/dav/projects/36",
	} {
		etag := caldavGET(t, e, path).Header().Get("ETag")
		require.NotEmpty(t, etag, path)

		tests := []struct {
			name        string
			ifNoneMatch string
			status      int
		}{
			{
				name:        "matching",
				ifNoneMatch: etag,
				status:      http.StatusNotModified,
			},
			{
				name:        "stale",
				ifNoneMatch: `"stale"`,
				status:      http.StatusOK,
			},
		}
		for _, tc := range tests {
			for _, method := range []string{
				http.MethodGet,
				http.MethodHead,
			} {
				t.Run(path+" "+method+" "+tc.name, func(t *testing.T) {
					rec := caldavRequest(t, e, method, path, "", map[string]string{"If-None-Match": tc.ifNoneMatch})

					assert.Equal(t, tc.status, rec.Code)
					assert.Equal(t, etag, rec.Header().Get("ETag"))
					if tc.status == http.StatusNotModified {
						assert.Empty(t, rec.Body.String())
					}
				})
			}
		}
	}

	t.Run("missing task", func(t *testing.T) {
		rec := caldavRequest(t, e, http.MethodGet, "/dav/projects/36/nonexistent-uid.ics", "", map[string]string{"If-None-Match": "*"})
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("task the user cannot read", func(t *testing.T) {
		rec := caldavRequest(t, e, http.MethodGet, taskHref, "", map[string]string{
			"If-None-Match": "*",
			"Authorization": basicAuthHeader(testuser1.Username, fixturePassword),
		})
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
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

// What the VTODO renders and the body omits is cleared, what it never renders is kept.
func TestPUTReplacesTheRepresentation(t *testing.T) {
	e := setupTestEnv(t)

	s := db.NewSession()
	_, err := s.ID(int64(40)).
		Cols("done", "priority", "hex_color", "start_date", "end_date", "percent_done", "repeat_after").
		Update(&models.Task{
			Done:        true,
			Priority:    3,
			HexColor:    "ff0000",
			StartDate:   time.Date(2023, 2, 1, 9, 0, 0, 0, time.UTC),
			EndDate:     time.Date(2023, 2, 2, 9, 0, 0, 0, time.UTC),
			PercentDone: 0.5,
			RepeatAfter: 86400,
		})
	require.NoError(t, err)
	label := &models.Label{
		Title:       "replaced-label",
		CreatedByID: testuser15.ID,
	}
	_, err = s.Insert(label)
	require.NoError(t, err)
	for _, row := range []any{
		&models.LabelTask{
			TaskID:  40,
			LabelID: label.ID,
		},
		&models.TaskRelation{
			TaskID:       40,
			OtherTaskID:  41,
			RelationKind: models.RelationKindParenttask,
			CreatedByID:  testuser15.ID,
		},
		&models.TaskRelation{
			TaskID:       41,
			OtherTaskID:  40,
			RelationKind: models.RelationKindSubtask,
			CreatedByID:  testuser15.ID,
		},
		&models.TaskRelation{
			TaskID:       40,
			OtherTaskID:  42,
			RelationKind: models.RelationKindSubtask,
			CreatedByID:  testuser15.ID,
		},
		&models.TaskRelation{
			TaskID:       42,
			OtherTaskID:  40,
			RelationKind: models.RelationKindParenttask,
			CreatedByID:  testuser15.ID,
		},
		&models.TaskAssginee{
			TaskID: 40,
			UserID: testuser15.ID,
		},
		&models.Favorite{
			EntityID: 40,
			UserID:   testuser15.ID,
			Kind:     models.FavoriteKindTask,
		},
	} {
		_, err = s.Insert(row)
		require.NoError(t, err)
	}
	require.NoError(t, s.Commit())
	s.Close()

	before := storedTask(t, "uid-caldav-test")
	require.NotEmpty(t, before.Description)
	require.False(t, before.DueDate.IsZero())
	require.Len(t, before.Reminders, 1)

	rec := caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Only a title").Build())
	require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())

	after := storedTask(t, "uid-caldav-test")
	assert.Equal(t, "Only a title", after.Title)
	assert.Empty(t, after.Description)
	assert.False(t, after.Done)
	assert.Zero(t, after.Priority)
	assert.Empty(t, after.HexColor)
	assert.True(t, after.DueDate.IsZero(), "due date %s", after.DueDate)
	assert.True(t, after.StartDate.IsZero(), "start date %s", after.StartDate)
	assert.Empty(t, after.Reminders)
	assert.Empty(t, after.Labels)
	assert.Empty(t, after.RelatedTasks[models.RelationKindParenttask])

	// CHILD lines mirror the children's PARENT lines, which clients often send alone.
	require.Len(t, after.RelatedTasks[models.RelationKindSubtask], 1)
	assert.Equal(t, int64(42), after.RelatedTasks[models.RelationKindSubtask][0].ID)
	// Never rendered, so never the body's to clear. The end has a DUE beside it, which excludes DURATION.
	assert.True(t, after.EndDate.Equal(before.EndDate), "end date %s", after.EndDate)
	assert.InDelta(t, 0.5, after.PercentDone, 0.0001)
	assert.Equal(t, int64(86400), after.RepeatAfter)
	require.Len(t, after.Assignees, 1)
	assert.Equal(t, testuser15.ID, after.Assignees[0].ID)
	assert.True(t, after.IsFavorite)
}

func TestPUTReplacesLabels(t *testing.T) {
	e := setupTestEnv(t)
	const path = "/dav/projects/36/put-labels.ics"

	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo("put-labels", "Labels").Categories("tag1", "tag2").Build()).Code)
	require.Len(t, storedTask(t, "put-labels").Labels, 2)

	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, path, NewVTodo("put-labels", "Labels").Categories("tag3").Build()).Code)
	labels := storedTask(t, "put-labels").Labels
	require.Len(t, labels, 1)
	assert.Equal(t, "tag3", labels[0].Title)
}

// A numeric title once turned the label lookup into an ID search.
func TestPUTReusesLabelsByExactTitle(t *testing.T) {
	e := setupTestEnv(t)
	const path = "/dav/projects/36/put-numeric-label.ics"

	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo("put-numeric-label", "Labels").Categories("work", "2024").Build()).Code)
	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, path, NewVTodo("put-numeric-label", "Labels").Categories("work", "2024").Build()).Code)

	db.AssertCount(t, "labels", builder.Eq{"title": "work"}, 1)
	db.AssertCount(t, "labels", builder.Eq{"title": "2024"}, 1)
	assert.Len(t, storedTask(t, "put-numeric-label").Labels, 2)
}

// RFC 4791 §5.3.2.1: objects are addressed by UID, so the body's UID must name the object.
func TestPUTUIDs(t *testing.T) {
	const davErrorPrefix = `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<D:error xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:CS="http://calendarserver.org/ns/">`
	const noUID = "BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//EN\r\nBEGIN:VTODO\r\nSUMMARY:Other UID\r\nEND:VTODO\r\nEND:VCALENDAR\r\n"
	unchanged := func(t *testing.T, e *echo.Echo) {
		t.Helper()
		assertSummary(t, e, taskHref, "Title Caldav Test")
		db.AssertMissing(t, "tasks", map[string]interface{}{"uid": "put-other-uid"})
		db.AssertMissing(t, "tasks", map[string]interface{}{"title": "Other UID"})
	}

	tests := []struct {
		name   string
		path   string
		body   string
		status int
		error  string
		stored func(t *testing.T, e *echo.Echo)
	}{
		{
			name:   "a different UID than the existing object's",
			path:   taskHref,
			body:   NewVTodo("put-other-uid", "Other UID").Build(),
			status: http.StatusForbidden,
			error:  "<C:no-uid-conflict/>",
			stored: unchanged,
		},
		{
			name:   "a different UID than the new object's name",
			path:   "/dav/projects/36/put-new-name.ics",
			body:   NewVTodo("put-other-uid", "Other UID").Build(),
			status: http.StatusCreated,
			stored: func(t *testing.T, e *echo.Echo) {
				t.Helper()
				task := storedTask(t, "put-other-uid")
				assert.Equal(t, "Other UID", task.Title)
				assert.Equal(t, int64(36), task.ProjectID)
				assertSummary(t, e, "/dav/projects/36/put-other-uid.ics", "Other UID")
				assert.Equal(t, http.StatusNotFound, caldavGET(t, e, "/dav/projects/36/put-new-name.ics").Code)
				assertSummary(t, e, taskHref, "Title Caldav Test")
			},
		},
		{
			name:   "an existing UID under a new name",
			path:   "/dav/projects/36/put-new-name.ics",
			body:   NewVTodo("uid-caldav-test", "Other UID").Build(),
			status: http.StatusNotFound,
			stored: unchanged,
		},
		{
			name:   "a UID readable in another project under a new name",
			path:   "/dav/projects/36/put-new-name.ics",
			body:   NewVTodo("uid-caldav-test-child-task-2", "Other UID").Build(),
			status: http.StatusNotFound,
			stored: func(t *testing.T, e *echo.Echo) {
				t.Helper()
				task := storedTask(t, "uid-caldav-test-child-task-2")
				assert.Equal(t, "Child task for Caldav Test ", task.Title)
				assert.Equal(t, int64(38), task.ProjectID)
				unchanged(t, e)
			},
		},
		{
			name:   "no UID",
			path:   taskHref,
			body:   noUID,
			status: http.StatusForbidden,
			error:  "<C:valid-calendar-object-resource/>",
			stored: unchanged,
		},
		{
			name:   "no UID under a new name",
			path:   "/dav/projects/36/put-new-name.ics",
			body:   noUID,
			status: http.StatusForbidden,
			error:  "<C:valid-calendar-object-resource/>",
			stored: unchanged,
		},
		{
			name:   "no UID on the collection",
			path:   "/dav/projects/36",
			body:   noUID,
			status: http.StatusForbidden,
			error:  "<C:valid-calendar-object-resource/>",
			stored: unchanged,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := setupTestEnv(t)

			rec := caldavPUT(t, e, tc.path, tc.body)

			assert.Equal(t, tc.status, rec.Code, "Body:\n%s", rec.Body.String())
			if tc.error != "" {
				assert.Equal(t, davErrorPrefix+tc.error+"</D:error>", rec.Body.String())
			}
			tc.stored(t, e)
		})
	}
}

// CalDAV clients edit descriptions as markdown; Vikunja stores HTML.
func TestPUTDescription(t *testing.T) {
	e := setupTestEnv(t)
	description := func() string {
		t.Helper()
		return storedTask(t, "uid-caldav-test").Description
	}

	s := db.NewSession()
	_, err := s.ID(int64(40)).Cols("description").Update(&models.Task{Description: "<p>Hello <b>world</b></p>"})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	// Unchanged markdown keeps the stored HTML verbatim instead of re-rendering it.
	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Title").Description("Hello **world**").Build()).Code)
	assert.Equal(t, "<p>Hello <b>world</b></p>", description())

	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Title").Description("Hello **mars**").Build()).Code)
	assert.Equal(t, "<p>Hello <strong>mars</strong></p>", description())
	assert.Contains(t, caldavGET(t, e, taskHref).Body.String(), "\nDESCRIPTION:Hello **mars**\n")
}

// Only an absent property clears; one whose value the server cannot read keeps the stored value.
func TestPUTKeepsAnUnreadableValue(t *testing.T) {
	valid := []string{
		"DUE:20230305T150000Z",
		"DTSTART:20230301T090000Z",
		"DTEND:20230301T170000Z",
		"COLOR:red",
	}
	body := func(replaced, with string) string {
		todo := NewVTodo("uid-caldav-test", "Unreadable")
		for _, line := range valid {
			if strings.HasPrefix(line, replaced+":") {
				line = with
			}
			todo.ExtraProp(line)
		}
		return todo.Build()
	}
	utc := func(at time.Time) string { return at.UTC().Format(time.RFC3339) }
	tests := []struct {
		name     string
		replaced string
		with     string
		stored   func(*models.Task) string
		want     string
	}{
		{
			name:     "due",
			replaced: "DUE",
			with:     "DUE:garbage",
			stored:   func(task *models.Task) string { return utc(task.DueDate) },
			want:     "2023-03-05T15:00:00Z",
		},
		{
			name:     "start",
			replaced: "DTSTART",
			with:     "DTSTART:garbage",
			stored:   func(task *models.Task) string { return utc(task.StartDate) },
			want:     "2023-03-01T09:00:00Z",
		},
		{
			name:     "end",
			replaced: "DTEND",
			with:     "DTEND:garbage",
			stored:   func(task *models.Task) string { return utc(task.EndDate) },
			want:     "2023-03-01T17:00:00Z",
		},
		{
			name:     "end from a zero duration",
			replaced: "DTEND",
			with:     "DURATION:PT0S",
			stored:   func(task *models.Task) string { return utc(task.EndDate) },
			want:     "2023-03-01T17:00:00Z",
		},
		{
			name:     "colour",
			replaced: "COLOR",
			with:     "COLOR:notacolor",
			stored:   func(task *models.Task) string { return task.HexColor },
			want:     "ff0000",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := setupTestEnv(t)
			rec := caldavPUT(t, e, taskHref, body("", ""))
			require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())

			rec = caldavPUT(t, e, taskHref, body(tt.replaced, tt.with))

			require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
			assert.Equal(t, tt.want, tt.stored(storedTask(t, "uid-caldav-test")))
		})
	}
}

func TestPUTUpdatesTheRenderedFields(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Updated title").
		Description("Updated description").
		Priority(9).
		Due(time.Date(2023, 3, 5, 15, 0, 0, 0, time.UTC)).
		Status("COMPLETED").
		Build())

	require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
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

	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, path, body).Code)
	assert.True(t, storedTask(t, "put-dtend").EndDate.Equal(end), "end date %s", storedTask(t, "put-dtend").EndDate)
}

// DUE excludes DURATION and a VTODO has no DTEND, so the export cannot carry this end.
func TestPUTKeepsAnEndTheExportCannotCarry(t *testing.T) {
	e := setupTestEnv(t)
	const path = "/dav/projects/36/put-unrendered-end.ics"
	end := time.Date(2023, 3, 1, 17, 0, 0, 0, time.UTC)
	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo("put-unrendered-end", "With an end").
		Due(time.Date(2023, 3, 4, 15, 0, 0, 0, time.UTC)).
		DtStart(time.Date(2023, 3, 1, 9, 0, 0, 0, time.UTC)).
		ExtraProp("DTEND:20230301T170000Z").
		Build()).Code)

	exported := caldavGET(t, e, path).Body.String()
	assert.NotContains(t, exported, "DTEND")
	assert.NotContains(t, exported, "DURATION")

	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, path, exported).Code)
	assert.True(t, storedTask(t, "put-unrendered-end").EndDate.Equal(end), "end date %s", storedTask(t, "put-unrendered-end").EndDate)
}

func TestPUTClearsAnEndExportedAsDuration(t *testing.T) {
	e := setupTestEnv(t)
	const path = "/dav/projects/36/put-duration-end.ics"
	start := time.Date(2023, 3, 1, 9, 0, 0, 0, time.UTC)
	require.Equal(t, http.StatusCreated, caldavPUT(t, e, path, NewVTodo("put-duration-end", "With a duration").
		DtStart(start).
		Duration("PT8H").
		Build()).Code)
	assert.Contains(t, caldavGET(t, e, path).Body.String(), "DURATION:PT8H0M0S")

	require.Equal(t, http.StatusNoContent, caldavPUT(t, e, path, NewVTodo("put-duration-end", "With a duration").DtStart(start).Build()).Code)
	assert.True(t, storedTask(t, "put-duration-end").EndDate.IsZero(), "end date %s", storedTask(t, "put-duration-end").EndDate)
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

			require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
			after := storedTask(t, "uid-caldav-test")
			assert.False(t, after.Done)
			assert.Equal(t, int64(86400), after.RepeatAfter)
			assert.True(t, after.DueDate.After(before), "due date %s, was %s", after.DueDate, before)
		})
	}
}
