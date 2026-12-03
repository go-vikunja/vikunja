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
	"encoding/xml"
	"net/http"
	"testing"

	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPropfindCollection(t *testing.T) {
	// RFC 4918 §9.1 (rfc4918.txt line 1939):
	// "The PROPFIND method retrieves properties defined on the resource
	//  identified by the Request-URI."

	t.Run("PROPFIND on nonexistent project returns 404", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavPROPFIND(t, e, "/dav/projects/99999", "0", PropfindCalendarCollectionProperties)

		assert.Equal(t, http.StatusNotFound, rec.Code,
			"PROPFIND on nonexistent project should return 404")
	})

	t.Run("Depth 1 includes calendar-data for each task", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavPROPFIND(t, e, "/dav/projects/36", "1", PropfindResourceProperties)

		assertResponseStatus(t, rec, 207)
		ms := parseMultistatus(t, rec)

		taskCount := 0
		for _, r := range ms.Responses {
			prop := getSuccessfulProp(t, r)
			if prop.CalendarData != "" {
				taskCount++
				// Each calendar-data should be valid iCalendar
				cal := parseICalFromString(t, prop.CalendarData)
				vtodo := getVTodo(t, cal)
				uid := getVTodoProperty(vtodo, ics.ComponentPropertyUniqueId)
				assert.NotEmpty(t, uid, "Each VTODO should have a UID")
			}
		}
		assert.Positive(t, taskCount, "Should have at least one task with calendar-data")
	})
}

func TestPropfindResource(t *testing.T) {
	t.Run("Depth 0 on task returns task properties", func(t *testing.T) {
		e := setupTestEnv(t)

		// Task 40 has UID "uid-caldav-test" in project 36
		rec := caldavPROPFIND(t, e, "/dav/projects/36/uid-caldav-test.ics", "0", PropfindResourceProperties)

		assertResponseStatus(t, rec, 207)
		ms := parseMultistatus(t, rec)

		assert.Len(t, ms.Responses, 1,
			"Depth 0 on a task should return exactly 1 response")

		r := ms.Responses[0]
		prop := getSuccessfulProp(t, r)

		assert.NotEmpty(t, prop.GetETag, "Task should have an ETag")
		assert.NotEmpty(t, prop.CalendarData, "Task should have calendar-data")

		// Parse and validate the calendar data
		cal := parseICalFromString(t, prop.CalendarData)
		vtodo := getVTodo(t, cal)
		assert.Equal(t, "uid-caldav-test", getVTodoProperty(vtodo, ics.ComponentPropertyUniqueId))
		assert.Equal(t, "Title Caldav Test", getVTodoProperty(vtodo, ics.ComponentPropertySummary))
	})
}

func TestPropfindCalendarHome(t *testing.T) {
	t.Run("User only sees projects they have access to", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavRequest(t, e, "PROPFIND", "/dav/projects", PropfindCalendarCollectionProperties, map[string]string{
			"Depth":         "1",
			"Authorization": basicAuthHeader(testuser1.Username, fixturePassword),
		})

		assertResponseStatus(t, rec, 207)

		body := rec.Body.String()
		assert.NotContains(t, body, "Project 36 for Caldav tests",
			"user1 should not see user15's project 36")
		assert.NotContains(t, body, "Project 38 for Caldav tests",
			"user1 should not see user15's project 38")
	})
}

const (
	taskHref        = "/dav/projects/36/uid-caldav-test.ics"
	user15Principal = "/dav/principals/user15/"
	zeroLastMod     = "Mon, 01 Jan 0001 00:00:00 GMT"

	resourceTypeHome     = "{DAV:}collection"
	resourceTypeEntry    = "{DAV:}collection {DAV:}principal"
	resourceTypeCalendar = "{DAV:}collection {urn:ietf:params:xml:ns:caldav}calendar"
	supportedComps       = "{urn:ietf:params:xml:ns:caldav}comp[name=VCALENDAR] {urn:ietf:params:xml:ns:caldav}comp[name=VTODO]"
)

var project36TaskTitles = map[string]string{
	"/dav/projects/36/uid-caldav-test.ics":                          "Title Caldav Test",
	"/dav/projects/36/uid-caldav-test-parent-task.ics":              "Parent task for Caldav Test",
	"/dav/projects/36/uid-caldav-test-parent-task-2.ics":            "Parent task for Caldav Test 2",
	"/dav/projects/36/uid-caldav-test-child-task.ics":               "Child task for Caldav Test",
	"/dav/projects/36/uid-caldav-test-parent-task-another-list.ics": "Parent task for Caldav Test",
}

// user15's home set: own projects 36 and 38 plus read shares on 26 and 35.
var user15Projects = map[string]string{
	"/dav/projects/36": "Project 36 for Caldav tests",
	"/dav/projects/38": "Project 38 for Caldav tests",
	"/dav/projects/35": "Test35 with background",
	"/dav/projects/26": "Test26",
}

func expectEntry() expectedDAVResponse {
	return expectedDAVResponse{
		href: "/dav",
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypeEntry,
			davName("displayname"):                      "dav",
			davName("current-user-principal"):           user15Principal,
			calName("calendar-home-set"):                "/dav",
			davName("principal-URL"):                    "/dav",
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
			davName("getlastmodified"):                  zeroLastMod,
		},
		notFound: []xml.Name{
			davName("owner"),
			davName("getetag"),
			csGetCTag,
			davName("getcontentlength"),
			davName("sync-token"),
			calName("calendar-description"),
		},
	}
}

// ProjectHandler passes the home set as the user, so the principal URL answers with the home-set resource.
func expectHomeSet(currentUserPrincipal string) expectedDAVResponse {
	return expectedDAVResponse{
		href: "/dav/projects",
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypeHome,
			davName("displayname"):                      "projects",
			davName("current-user-principal"):           currentUserPrincipal,
			calName("calendar-home-set"):                "/dav/projects",
			davName("principal-URL"):                    "/dav/projects",
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
			davName("owner"):                            "/dav/",
			davName("getlastmodified"):                  zeroLastMod,
		},
		notFound: []xml.Name{
			davName("getetag"),
			csGetCTag,
			davName("getcontentlength"),
			davName("sync-token"),
			calName("calendar-description"),
		},
	}
}

func expectCalendar(href, title, currentUserPrincipal string) expectedDAVResponse {
	return expectedDAVResponse{
		href: href,
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypeCalendar,
			davName("displayname"):                      title,
			davName("current-user-principal"):           currentUserPrincipal,
			calName("calendar-home-set"):                href,
			davName("principal-URL"):                    href,
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
			davName("owner"):                            "/dav/",
			davName("getetag"):                          anyValue,
			csGetCTag:                                   anyValue,
			davName("getlastmodified"):                  anyValue,
			davName("sync-token"):                       anyValue,
		},
		notFound: []xml.Name{
			davName("getcontentlength"),
			calName("calendar-description"),
		},
	}
}

func expectTask(href, title, currentUserPrincipal string) expectedDAVResponse {
	return expectedDAVResponse{
		href: href,
		ok: map[xml.Name]string{
			davName("resourcetype"):           "",
			davName("displayname"):            title,
			davName("current-user-principal"): currentUserPrincipal,
			calName("calendar-home-set"):      href,
			davName("principal-URL"):          href,
			davName("getcontenttype"):         "text/calendar; component=vcalendar",
			davName("owner"):                  "/dav/",
			davName("getetag"):                anyValue,
			csGetCTag:                         anyValue,
			davName("getlastmodified"):        anyValue,
			davName("getcontentlength"):       anyValue,
		},
		notFound: []xml.Name{
			calName("supported-calendar-component-set"),
			davName("sync-token"),
			calName("calendar-description"),
		},
	}
}

func project36Tasks(currentUserPrincipal string) []expectedDAVResponse {
	out := make([]expectedDAVResponse, 0, len(project36TaskTitles))
	for href, title := range project36TaskTitles {
		out = append(out, expectTask(href, title, currentUserPrincipal))
	}
	return out
}

func minimal(responses []expectedDAVResponse) []expectedDAVResponse {
	out := make([]expectedDAVResponse, len(responses))
	for i, r := range responses {
		r.notFound = nil
		out[i] = r
	}
	return out
}

func TestPropfindMatrix(t *testing.T) {
	type resourceKind struct {
		name    string
		path    string
		shallow []expectedDAVResponse
		deep    []expectedDAVResponse
	}

	homeChildren := make([]expectedDAVResponse, 0, len(user15Projects))
	for href, title := range user15Projects {
		homeChildren = append(homeChildren, expectCalendar(href, title, "/dav/projects/"))
	}

	// A task URL answers as its whole project; Depth 1 lists every task, repeating the requested href.
	taskURLAsCollection := expectCalendar(taskHref, "Project 36 for Caldav tests", user15Principal)

	kinds := []resourceKind{
		{
			name:    "entry",
			path:    "/dav/",
			shallow: []expectedDAVResponse{expectEntry()},
			deep:    []expectedDAVResponse{expectEntry()},
		},
		{
			name:    "principal",
			path:    "/dav/principals/user15/",
			shallow: []expectedDAVResponse{expectHomeSet(user15Principal)},
			deep:    []expectedDAVResponse{expectHomeSet(user15Principal)},
		},
		{
			name:    "principal without trailing slash",
			path:    "/dav/principals/user15",
			shallow: []expectedDAVResponse{expectHomeSet(user15Principal)},
			deep:    []expectedDAVResponse{expectHomeSet(user15Principal)},
		},
		{
			name:    "well-known",
			path:    "/.well-known/caldav",
			shallow: []expectedDAVResponse{expectHomeSet(user15Principal)},
			deep:    []expectedDAVResponse{expectHomeSet(user15Principal)},
		},
		{
			name:    "well-known with trailing slash",
			path:    "/.well-known/caldav/",
			shallow: []expectedDAVResponse{expectHomeSet(user15Principal)},
			deep:    []expectedDAVResponse{expectHomeSet(user15Principal)},
		},
		{
			name:    "home set",
			path:    "/dav/projects",
			shallow: []expectedDAVResponse{expectHomeSet("/dav/projects/")},
			// No response for the home set itself.
			deep: homeChildren,
		},
		{
			name:    "home set with trailing slash",
			path:    "/dav/projects/",
			shallow: []expectedDAVResponse{expectHomeSet("/dav/projects/")},
			deep:    homeChildren,
		},
		{
			name:    "project collection",
			path:    "/dav/projects/36",
			shallow: []expectedDAVResponse{expectCalendar("/dav/projects/36", "Project 36 for Caldav tests", "/dav/projects/")},
			deep: append(
				[]expectedDAVResponse{expectCalendar("/dav/projects/36", "Project 36 for Caldav tests", "/dav/projects/")},
				project36Tasks("/dav/projects/")...,
			),
		},
		{
			name:    "task resource",
			path:    taskHref,
			shallow: []expectedDAVResponse{taskURLAsCollection},
			deep:    append([]expectedDAVResponse{taskURLAsCollection}, project36Tasks(user15Principal)...),
		},
	}

	e := setupTestEnv(t)
	for _, kind := range kinds {
		for _, depth := range []string{
			"0",
			"1",
			"infinity",
		} {
			expected := kind.shallow
			if depth == "1" {
				expected = kind.deep
			}
			for _, isMinimal := range []bool{
				false,
				true,
			} {
				name := kind.name + " Depth " + depth
				headers := map[string]string{"Depth": depth}
				want := expected
				if isMinimal {
					name += " minimal"
					headers["Prefer"] = "return=minimal"
					want = minimal(expected)
				}

				t.Run(name, func(t *testing.T) {
					rec := caldavRequest(t, e, "PROPFIND", kind.path, PropfindDiscoveryProps, headers)

					require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
					assertDAVResponses(t, rec, want)

					applied, has := rec.Header()["Preference-Applied"]
					if isMinimal {
						assert.Equal(t, []string{"return=minimal"}, applied)
					} else {
						assert.False(t, has, "Preference-Applied must be absent without Prefer, got %v", applied)
					}
				})
			}
		}
	}
}

func TestPropfindTaskURLReportsProjectETag(t *testing.T) {
	e := setupTestEnv(t)

	etagOf := func(path string) string {
		rec := caldavPROPFIND(t, e, path, "0", PropfindDiscoveryProps)
		require.Equal(t, 207, rec.Code)
		responses := parseDAVResponses(t, rec)
		require.Len(t, responses, 1)
		etag := responses[0].Propstats[200][davName("getetag")].canonical()
		require.NotEmpty(t, etag)
		return etag
	}

	projectETag := etagOf("/dav/projects/36")
	assert.Equal(t, projectETag, etagOf(taskHref))

	get := caldavGET(t, e, taskHref)
	require.Equal(t, 200, get.Code)
	assert.NotEqual(t, projectETag, get.Header().Get("ETag"), "GET answers with the task's own ETag")
}

// The task URL is not looked up at all: a UID that does not exist still answers with the project.
func TestPropfindMissingTaskURL(t *testing.T) {
	e := setupTestEnv(t)
	const href = "/dav/projects/36/does-not-exist.ics"

	rec := caldavPROPFIND(t, e, href, "0", PropfindDiscoveryProps)

	require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{
		expectCalendar(href, "Project 36 for Caldav tests", user15Principal),
	})
}

// RFC 4918 treats an empty PROPFIND body as allprop; caldav-go yields bare hrefs.
func TestPropfindEmptyBody(t *testing.T) {
	e := setupTestEnv(t)
	for path, href := range map[string]string{
		"/dav/":                   "/dav",
		"/dav/principals/user15/": "/dav/projects",
		"/dav/projects":           "/dav/projects",
		"/dav/projects/36":        "/dav/projects/36",
		taskHref:                  taskHref,
	} {
		t.Run(path, func(t *testing.T) {
			rec := caldavPROPFIND(t, e, path, "0", "")

			require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
			assertDAVResponses(t, rec, []expectedDAVResponse{{href: href}})
		})
	}
}

// The unknown property is echoed in the 404 propstat without its namespace.
func TestPropfindUnknownNamespace(t *testing.T) {
	e := setupTestEnv(t)
	body := `<?xml version="1.0" encoding="utf-8" ?>
<D:propfind xmlns:D="DAV:" xmlns:X="urn:x-vikunja-unknown">
  <D:prop>
    <D:displayname/>
    <X:bogus/>
  </D:prop>
</D:propfind>`

	rec := caldavPROPFIND(t, e, "/dav/projects/36", "0", body)

	require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{{
		href: "/dav/projects/36",
		ok:   map[xml.Name]string{davName("displayname"): "Project 36 for Caldav tests"},
		notFound: []xml.Name{{
			Space: "",
			Local: "bogus",
		}},
	}})
}
