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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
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
		ms := parseDAVResponses(t, rec)

		taskCount := 0
		for _, r := range ms {
			prop := getSuccessfulProp(t, r)
			if prop[calName("calendar-data")].Text != "" {
				taskCount++
				// Each calendar-data should be valid iCalendar
				cal := parseICalFromString(t, prop[calName("calendar-data")].Text)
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
		ms := parseDAVResponses(t, rec)

		assert.Len(t, ms, 1,
			"Depth 0 on a task should return exactly 1 response")

		r := ms[0]
		prop := getSuccessfulProp(t, r)

		assert.NotEmpty(t, prop[davName("getetag")].Text, "Task should have an ETag")
		assert.NotEmpty(t, prop[calName("calendar-data")].Text, "Task should have calendar-data")

		// Parse and validate the calendar data
		cal := parseICalFromString(t, prop[calName("calendar-data")].Text)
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

func TestPropfindCalendarHomeSkipsABrokenCalendar(t *testing.T) {
	e := setupTestEnv(t)
	broken := savedFilter(t, &testuser15, "done = true")
	s := db.NewSession()
	_, err := s.Table("saved_filters").Where(builder.Eq{"title": "caldav filter"}).Update(map[string]interface{}{"filters": `{"filter":"no_such_field = 1"}`})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	rec := caldavPROPFIND(t, e, "/dav/projects", "1", PropfindCalendarCollectionProperties)

	assertResponseStatus(t, rec, 207)
	hrefs := map[string]bool{}
	for _, r := range parseDAVResponses(t, rec) {
		hrefs[r.Href] = true
	}
	assert.True(t, hrefs["/dav/projects/36"])
	assert.False(t, hrefs[broken])
}

func TestPropfindBodyDeclaringAnASCIICompatibleEncoding(t *testing.T) {
	e := setupTestEnv(t)
	body := func(encoding string) string {
		return `<?xml version="1.0" encoding="` + encoding + `"?><D:propfind xmlns:D="DAV:"><D:prop><D:displayname/></D:prop></D:propfind>`
	}
	for _, encoding := range []string{"us-ascii", "ISO-8859-1"} {
		t.Run(encoding, func(t *testing.T) {
			rec := caldavPROPFIND(t, e, "/dav/projects/36", "0", body(encoding))
			assertResponseStatus(t, rec, 207)
			props := parseDAVResponses(t, rec)[0].Propstats[200]
			assert.Equal(t, "Project 36 for Caldav tests", props[xml.Name{Space: "DAV:", Local: "displayname"}].Text)
		})
	}
	t.Run("UTF-16", func(t *testing.T) {
		assertResponseStatus(t, caldavPROPFIND(t, e, "/dav/projects/36", "0", body("UTF-16")), 400)
	})
}

// A stored sort that needs a view to evaluate must not fail the listing; the newest update ignores order.
func TestPropfindCalendarHomeSurvivesASavedFilterWithAnUnusableSort(t *testing.T) {
	for name, filters := range map[string]string{
		"sorted by position": `{"filter":"done = true","sort_by":["position"]}`,
		"unknown sort order": `{"filter":"done = true","sort_by":["id"],"order_by":["invalid"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			e := setupTestEnv(t)
			filter := savedFilter(t, &testuser15, "done = true")
			s := db.NewSession()
			_, err := s.Table("saved_filters").Where(builder.Eq{"title": "caldav filter"}).Update(map[string]interface{}{"filters": filters})
			require.NoError(t, err)
			require.NoError(t, s.Commit())
			s.Close()

			rec := caldavPROPFIND(t, e, "/dav/projects", "1", PropfindCalendarCollectionProperties)

			assertResponseStatus(t, rec, 207)
			hrefs := map[string]bool{}
			for _, r := range parseDAVResponses(t, rec) {
				hrefs[r.Href] = true
			}
			assert.True(t, hrefs["/dav/projects/36"])
			assert.True(t, hrefs[filter])
		})
	}
}

const (
	taskHref        = "/dav/projects/36/uid-caldav-test.ics"
	user15Principal = "/dav/principals/user15/"
	user6Principal  = "/dav/principals/user6/"
	homeSetHref     = "/dav/projects"
	zeroLastMod     = "Mon, 01 Jan 0001 00:00:00 GMT"

	resourceTypeHome      = "{DAV:}collection"
	resourceTypeEntry     = "{DAV:}collection"
	resourceTypePrincipal = "{DAV:}collection {DAV:}principal"
	resourceTypeCalendar  = "{DAV:}collection {urn:ietf:params:xml:ns:caldav}calendar"
	supportedComps        = "{urn:ietf:params:xml:ns:caldav}comp[name=VCALENDAR] {urn:ietf:params:xml:ns:caldav}comp[name=VTODO]"
)

var project36TaskTitles = map[string]string{
	"/dav/projects/36/uid-caldav-test.ics":                          "Title Caldav Test",
	"/dav/projects/36/uid-caldav-test-parent-task.ics":              "Parent task for Caldav Test",
	"/dav/projects/36/uid-caldav-test-parent-task-2.ics":            "Parent task for Caldav Test 2",
	"/dav/projects/36/uid-caldav-test-child-task.ics":               "Child task for Caldav Test",
	"/dav/projects/36/uid-caldav-test-parent-task-another-list.ics": "Parent task for Caldav Test",
}

// user15's home set: own projects 36 and 38 plus read shares on user6's 26 and 35.
var user15Projects = map[string]struct{ title, owner string }{
	"/dav/projects/36": {
		title: "Project 36 for Caldav tests",
		owner: user15Principal,
	},
	"/dav/projects/38": {
		title: "Project 38 for Caldav tests",
		owner: user15Principal,
	},
	"/dav/projects/35": {
		title: "Test35 with background",
		owner: user6Principal,
	},
	"/dav/projects/26": {
		title: "Test26",
		owner: user6Principal,
	},
}

func expectEntry() expectedDAVResponse {
	return expectedDAVResponse{
		href: "/dav/",
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypeEntry,
			davName("displayname"):                      "dav",
			davName("current-user-principal"):           user15Principal,
			calName("calendar-home-set"):                homeSetHref,
			davName("principal-URL"):                    user15Principal,
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
		},
		notFound: []xml.Name{
			davName("owner"),
			davName("getetag"),
			csGetCTag,
			davName("getlastmodified"),
			davName("getcontentlength"),
			davName("sync-token"),
			calName("calendar-description"),
		},
	}
}

func expectPrincipal(href, displayName string) expectedDAVResponse {
	return expectedDAVResponse{
		href: href,
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypePrincipal,
			davName("displayname"):                      displayName,
			davName("current-user-principal"):           user15Principal,
			calName("calendar-home-set"):                homeSetHref,
			davName("principal-URL"):                    user15Principal,
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
		},
		notFound: []xml.Name{
			davName("owner"),
			davName("getetag"),
			csGetCTag,
			davName("getlastmodified"),
			davName("getcontentlength"),
			davName("sync-token"),
			calName("calendar-description"),
		},
	}
}

func expectHomeSet() expectedDAVResponse {
	return expectedDAVResponse{
		href: "/dav/projects",
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypeHome,
			davName("displayname"):                      "projects",
			davName("current-user-principal"):           user15Principal,
			calName("calendar-home-set"):                homeSetHref,
			davName("principal-URL"):                    user15Principal,
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
		},
		notFound: []xml.Name{
			davName("owner"),
			davName("getetag"),
			csGetCTag,
			davName("getlastmodified"),
			davName("getcontentlength"),
			davName("sync-token"),
			calName("calendar-description"),
		},
	}
}

func expectCalendar(href, title, owner string) expectedDAVResponse {
	return expectedDAVResponse{
		href: href,
		ok: map[xml.Name]string{
			davName("resourcetype"):                     resourceTypeCalendar,
			davName("displayname"):                      title,
			davName("current-user-principal"):           user15Principal,
			calName("supported-calendar-component-set"): supportedComps,
			davName("getcontenttype"):                   "text/calendar",
			davName("owner"):                            owner,
			davName("getetag"):                          anyValue,
			csGetCTag:                                   anyValue,
			davName("getlastmodified"):                  anyValue,
			davName("sync-token"):                       anyValue,
		},
		notFound: []xml.Name{
			davName("getcontentlength"),
			calName("calendar-description"),
			calName("calendar-home-set"),
			davName("principal-URL"),
		},
	}
}

func expectTask(href, title string) expectedDAVResponse {
	return expectedDAVResponse{
		href: href,
		ok: map[xml.Name]string{
			davName("resourcetype"):           "",
			davName("displayname"):            title,
			davName("current-user-principal"): user15Principal,
			davName("getcontenttype"):         "text/calendar; component=vcalendar",
			davName("owner"):                  user15Principal,
			davName("getetag"):                anyValue,
			csGetCTag:                         anyValue,
			davName("getlastmodified"):        anyValue,
			davName("getcontentlength"):       anyValue,
		},
		notFound: []xml.Name{
			calName("supported-calendar-component-set"),
			davName("sync-token"),
			calName("calendar-description"),
			calName("calendar-home-set"),
			davName("principal-URL"),
		},
	}
}

func project36Tasks() []expectedDAVResponse {
	out := make([]expectedDAVResponse, 0, len(project36TaskTitles))
	for href, title := range project36TaskTitles {
		out = append(out, expectTask(href, title))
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

	homeDeep := []expectedDAVResponse{expectHomeSet()}
	for href, p := range user15Projects {
		homeDeep = append(homeDeep, expectCalendar(href, p.title, p.owner))
	}

	task := expectTask(taskHref, "Title Caldav Test")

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
			shallow: []expectedDAVResponse{expectPrincipal(user15Principal, "user15")},
			deep:    []expectedDAVResponse{expectPrincipal(user15Principal, "user15")},
		},
		{
			name:    "principal without trailing slash",
			path:    "/dav/principals/user15",
			shallow: []expectedDAVResponse{expectPrincipal(user15Principal, "user15")},
			deep:    []expectedDAVResponse{expectPrincipal(user15Principal, "user15")},
		},
		{
			name:    "well-known",
			path:    "/.well-known/caldav",
			shallow: []expectedDAVResponse{expectPrincipal("/.well-known/caldav", "caldav")},
			deep:    []expectedDAVResponse{expectPrincipal("/.well-known/caldav", "caldav")},
		},
		{
			name:    "well-known with trailing slash",
			path:    "/.well-known/caldav/",
			shallow: []expectedDAVResponse{expectPrincipal("/.well-known/caldav/", "caldav")},
			deep:    []expectedDAVResponse{expectPrincipal("/.well-known/caldav/", "caldav")},
		},
		{
			name:    "home set",
			path:    "/dav/projects",
			shallow: []expectedDAVResponse{expectHomeSet()},
			deep:    homeDeep,
		},
		{
			name:    "home set with trailing slash",
			path:    "/dav/projects/",
			shallow: []expectedDAVResponse{expectHomeSet()},
			deep:    homeDeep,
		},
		{
			name:    "project collection",
			path:    "/dav/projects/36",
			shallow: []expectedDAVResponse{expectCalendar("/dav/projects/36", "Project 36 for Caldav tests", user15Principal)},
			deep: append(
				[]expectedDAVResponse{expectCalendar("/dav/projects/36", "Project 36 for Caldav tests", user15Principal)},
				project36Tasks()...,
			),
		},
		{
			name:    "task resource",
			path:    taskHref,
			shallow: []expectedDAVResponse{task},
			deep:    []expectedDAVResponse{task},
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

func TestPropfindTaskURLReportsTaskETag(t *testing.T) {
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

	taskETag := etagOf(taskHref)
	assert.NotEqual(t, etagOf("/dav/projects/36"), taskETag)

	get := caldavGET(t, e, taskHref)
	require.Equal(t, 200, get.Code)
	assert.Equal(t, taskETag, get.Header().Get("ETag"))
}

// Usernames may contain reserved and non-ASCII characters; matching compares the decoded path.
func TestPropfindPrincipalWithReservedCharacters(t *testing.T) {
	e := setupTestEnv(t)
	const username = "jö#rg?&"
	const href = "/dav/principals/j%C3%B6%23rg%3F%26/"
	s := db.NewSession()
	_, err := s.ID(testuser15.ID).Cols("username").Update(&user.User{Username: username})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	rec := caldavRequest(t, e, "PROPFIND", href, PropfindDiscoveryProps, map[string]string{
		"Authorization": basicAuthHeader(username, fixturePassword),
		"Depth":         "0",
	})

	require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
	want := expectPrincipal(href, username)
	want.ok[davName("current-user-principal")] = href
	want.ok[davName("principal-URL")] = href
	assertDAVResponses(t, rec, []expectedDAVResponse{want})
}

// Pseudo calendars and their members belong to the user looking: user1 reaches user6's project 6 through both.
func TestPropfindOwnerOfPseudoCalendars(t *testing.T) {
	e := setupTestEnv(t)
	// The fixtures make task 15 one of user1's favorites.
	filter := savedFilter(t, &testuser1, "project_id = 6")
	owner := `<?xml version="1.0" encoding="utf-8" ?>
<D:propfind xmlns:D="DAV:"><D:prop><D:owner/></D:prop></D:propfind>`

	for _, path := range []string{
		"/dav/projects/-1",
		filter,
	} {
		t.Run(path, func(t *testing.T) {
			rec := caldavRequest(t, e, "PROPFIND", path, owner, map[string]string{
				"Authorization": basicAuthHeader(testuser1.Username, fixturePassword),
				"Depth":         "1",
			})
			require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
			responses := parseDAVResponses(t, rec)
			require.Greater(t, len(responses), 1, "the calendar and its members")
			for _, r := range responses {
				assert.Equal(t, "/dav/principals/user1/", r.Propstats[200][davName("owner")].canonical(), r.Href)
			}
		})
	}
}

func TestPropfindMissingTaskURL(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavPROPFIND(t, e, "/dav/projects/36/does-not-exist.ics", "0", PropfindDiscoveryProps)

	assert.Equal(t, http.StatusNotFound, rec.Code, "Body:\n%s", rec.Body.String())
}

// calendar-user-address-set is only on the entry and the principal; principal-collection-set is not advertised.
func withPrincipalSets(r expectedDAVResponse) expectedDAVResponse {
	if r.href == "/dav/" || r.href == user15Principal || r.href == "/.well-known/caldav" {
		r.ok[calName("calendar-user-address-set")] = user15Principal
	}
	r.notFound = nil
	return r
}

// RFC 4918 §9.1: an empty body is allprop. Everything the resource has, except calendar-data.
func TestPropfindAllprop(t *testing.T) {
	e := setupTestEnv(t)
	for path, want := range map[string]expectedDAVResponse{
		"/dav/":                   expectEntry(),
		"/dav/principals/user15/": expectPrincipal(user15Principal, "user15"),
		"/.well-known/caldav":     expectPrincipal("/.well-known/caldav", "caldav"),
		"/dav/projects":           expectHomeSet(),
		"/dav/projects/36":        expectCalendar("/dav/projects/36", "Project 36 for Caldav tests", user15Principal),
		taskHref:                  expectTask(taskHref, "Title Caldav Test"),
	} {
		for name, body := range map[string]string{
			"empty body": "",
			"allprop":    PropfindAllProps,
		} {
			t.Run(path+" "+name, func(t *testing.T) {
				rec := caldavPROPFIND(t, e, path, "0", body)

				require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
				assertDAVResponses(t, rec, []expectedDAVResponse{withPrincipalSets(want)})
			})
		}
	}

	t.Run("include adds calendar-data", func(t *testing.T) {
		rec := caldavPROPFIND(t, e, taskHref, "0", `<?xml version="1.0" encoding="utf-8" ?>
<D:propfind xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav">
  <D:allprop/>
  <D:include><C:calendar-data/></D:include>
</D:propfind>`)

		require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
		want := withPrincipalSets(expectTask(taskHref, "Title Caldav Test"))
		want.ok[calName("calendar-data")] = anyValue
		assertDAVResponses(t, rec, []expectedDAVResponse{want})
	})
}

// RFC 4918 §9.1: propname answers the names allprop would, without values.
func TestPropfindPropname(t *testing.T) {
	e := setupTestEnv(t)
	allprop := parseDAVResponses(t, caldavPROPFIND(t, e, "/dav/projects/36", "1", PropfindAllProps))

	rec := caldavPROPFIND(t, e, "/dav/projects/36", "1", `<?xml version="1.0" encoding="utf-8" ?>
<D:propfind xmlns:D="DAV:"><D:propname/></D:propfind>`)
	require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())

	names := parseDAVResponses(t, rec)
	require.Len(t, names, len(allprop))
	for i, r := range names {
		assert.Equal(t, allprop[i].Href, r.Href)
		require.Len(t, r.Propstats, 1, r.Href)
		assert.ElementsMatch(t, propNames(allprop[i].Propstats[200]), propNames(r.Propstats[200]), r.Href)
		for name, value := range r.Propstats[200] {
			assert.Empty(t, value.canonical(), "%s %v", r.Href, name)
			assert.Empty(t, value.Children, "%s %v", r.Href, name)
		}
	}
}

// The collection has no calendar-data of its own, so Depth: 0 never loads its tasks.
func TestPropfindCollectionHasNoCalendarData(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindResourceProperties)

	require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{{
		href:     "/dav/projects/36",
		ok:       map[xml.Name]string{davName("getetag"): anyValue},
		notFound: []xml.Name{calName("calendar-data")},
	}})
}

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
			Space: "urn:x-vikunja-unknown",
			Local: "bogus",
		}},
	}})
}

func TestPropfindCalendarColorOfAProjectWithoutOne(t *testing.T) {
	const body = `<D:propfind xmlns:D="DAV:"><D:prop><I:calendar-color xmlns:I="http://apple.com/ns/ical/"/></D:prop></D:propfind>`
	e := setupTestEnv(t)

	rec := caldavPROPFIND(t, e, "/dav/projects/36", "0", body)

	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{{
		href:     "/dav/projects/36",
		notFound: []xml.Name{calendarColor},
	}})
}

// leaves returns each leaf's path below n, e.g. "{DAV:}privilege/{DAV:}read".
func leaves(n xmlNode) []string {
	var out []string
	for _, c := range n.Children {
		name := "{" + c.XMLName.Space + "}" + c.XMLName.Local
		if len(c.Children) == 0 {
			out = append(out, name)
			continue
		}
		for _, p := range leaves(c) {
			out = append(out, name+"/"+p)
		}
	}
	return out
}

const propfindPrivilegesAndReports = `<?xml version="1.0" encoding="utf-8" ?>
<D:propfind xmlns:D="DAV:">
  <D:prop>
    <D:current-user-privilege-set/>
    <D:supported-report-set/>
  </D:prop>
</D:propfind>`

func TestPropfindCollectionPrivilegesAndReports(t *testing.T) {
	e := setupTestEnv(t)
	reports := []string{
		"{DAV:}supported-report/{DAV:}report/{urn:ietf:params:xml:ns:caldav}calendar-query",
		"{DAV:}supported-report/{DAV:}report/{urn:ietf:params:xml:ns:caldav}calendar-multiget",
		"{DAV:}supported-report/{DAV:}report/{DAV:}sync-collection",
	}
	readWrite := []string{"{DAV:}privilege/{DAV:}read", "{DAV:}privilege/{DAV:}write"}
	readOnly := []string{"{DAV:}privilege/{DAV:}read"}

	tests := []struct {
		name       string
		username   string
		path       string
		privileges []string
	}{
		{
			name:       "owner",
			username:   testuser15.Username,
			path:       "/dav/projects/36",
			privileges: readWrite,
		},
		{
			name:       "read share",
			username:   testuser1.Username,
			path:       "/dav/projects/9",
			privileges: readOnly,
		},
		{
			name:       "saved filter",
			username:   testuser1.Username,
			path:       savedFilter(t, &testuser1, "project_id = 6"),
			privileges: []string{"{DAV:}privilege/{DAV:}read", "{DAV:}privilege/{DAV:}write-content", "{DAV:}privilege/{DAV:}unbind"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := caldavRequest(t, e, "PROPFIND", tc.path, propfindPrivilegesAndReports, map[string]string{
				"Authorization": basicAuthHeader(tc.username, fixturePassword),
				"Depth":         "0",
			})
			require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
			responses := parseDAVResponses(t, rec)
			require.Len(t, responses, 1)
			props := responses[0].Propstats[200]
			assert.ElementsMatch(t, tc.privileges, leaves(props[davName("current-user-privilege-set")]))
			assert.ElementsMatch(t, reports, leaves(props[davName("supported-report-set")]))
			assert.Empty(t, responses[0].Propstats[404])
		})
	}

	t.Run("include adds current-user-privilege-set to allprop", func(t *testing.T) {
		rec := caldavRequest(t, e, "PROPFIND", "/dav/projects/36", `<?xml version="1.0" encoding="utf-8" ?>
<D:propfind xmlns:D="DAV:">
  <D:allprop/>
  <D:include><D:current-user-privilege-set/></D:include>
</D:propfind>`, map[string]string{
			"Authorization": basicAuthHeader(testuser15.Username, fixturePassword),
			"Depth":         "0",
		})
		require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
		responses := parseDAVResponses(t, rec)
		require.Len(t, responses, 1)
		assert.ElementsMatch(t, readWrite, leaves(responses[0].Propstats[200][davName("current-user-privilege-set")]))
	})

	t.Run("home set lists each calendar's own privileges", func(t *testing.T) {
		filter := savedFilter(t, &testuser15, "project_id = 36")
		favoriteTask40(t)
		rec := caldavPROPFIND(t, e, homeSetHref, "1", PropfindCurrentUserPrivilegeSet)
		require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
		got := map[string][]string{}
		for _, r := range parseDAVResponses(t, rec) {
			if r.Href == homeSetHref {
				continue
			}
			got[r.Href] = leaves(r.Propstats[200][davName("current-user-privilege-set")])
		}
		writeContent := []string{"{DAV:}privilege/{DAV:}read", "{DAV:}privilege/{DAV:}write-content", "{DAV:}privilege/{DAV:}unbind"}
		assert.Equal(t, map[string][]string{
			"/dav/projects/36": readWrite,
			"/dav/projects/38": readWrite,
			"/dav/projects/26": readOnly,
			"/dav/projects/35": readOnly,
			filter:             writeContent,
			"/dav/projects/-1": writeContent,
		}, got)
	})
}
