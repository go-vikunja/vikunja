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

func TestReportCalendarQuery(t *testing.T) {
	// RFC 4791 §7.8 (rfc4791.txt line 1967):
	// "The CALDAV:calendar-query REPORT performs a search for all calendar
	//  object resources that match a specified filter."

	t.Run("calendar-query responses include valid calendar-data", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavREPORT(t, e, "/dav/projects/36", ReportCalendarQuery)

		require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
		ms := parseMultistatus(t, rec)
		require.Len(t, ms.Responses, len(project36TaskTitles))
		for i, r := range ms.Responses {
			prop := getSuccessfulProp(t, r)
			assert.NotEmpty(t, prop.CalendarData,
				"Response %d should include calendar-data. Href: %s", i, r.Href)

			// Each calendar-data should be parseable iCalendar
			cal := parseICalFromString(t, prop.CalendarData)
			vtodo := getVTodo(t, cal)

			uid := getVTodoProperty(vtodo, ics.ComponentPropertyUniqueId)
			assert.NotEmpty(t, uid, "VTODO %d should have a UID", i)

			summary := getVTodoProperty(vtodo, ics.ComponentPropertySummary)
			assert.NotEmpty(t, summary, "VTODO %d should have a SUMMARY", i)
		}
	})

	t.Run("calendar-query on nonexistent project returns error", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavREPORT(t, e, "/dav/projects/99999", ReportCalendarQuery)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("calendar-query on project 38 returns correct task count", func(t *testing.T) {
		e := setupTestEnv(t)

		rec := caldavREPORT(t, e, "/dav/projects/38", ReportCalendarQuery)

		assertResponseStatus(t, rec, 207)
		ms := parseMultistatus(t, rec)
		// Project 38 has 2 tasks (44, 46)
		assert.Len(t, ms.Responses, 2,
			"Project 38 should have 2 tasks")
	})

	// Percent signs used to be corrupted with Go fmt verb artifacts like
	// %!s(MISSING), but only in REPORT responses (#3230).
	t.Run("calendar-query preserves percent signs in task data", func(t *testing.T) {
		e := setupTestEnv(t)

		vtodo := NewVTodo("percent-uid", "Test %s and %d verbs, 100% done").Build()
		rec := caldavPUT(t, e, "/dav/projects/36/percent-uid.ics", vtodo)
		assertResponseStatus(t, rec, 201)

		rec = caldavREPORT(t, e, "/dav/projects/36", ReportCalendarQuery)
		assertResponseStatus(t, rec, 207)

		body := rec.Body.String()
		assert.Contains(t, body, `Test %s and %d verbs\, 100% done`)
		assert.NotContains(t, body, "(MISSING)")
		assert.NotContains(t, body, "(NOVERB)")
	})
}

func TestReportCalendarMultiget(t *testing.T) {
	// RFC 4791 §7.9 (rfc4791.txt line 3479):
	// "The CALDAV:calendar-multiget REPORT is used to retrieve specific
	//  calendar object resources from within a collection."

	t.Run("calendar-multiget with empty href list returns empty", func(t *testing.T) {
		e := setupTestEnv(t)

		body := ReportCalendarMultiget() // No hrefs

		rec := caldavREPORT(t, e, "/dav/projects/36", body)

		require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
		assertDAVResponses(t, rec, nil)
	})

	t.Run("calendar-multiget ETags match PROPFIND ETags", func(t *testing.T) {
		t.Skip("Known bug: ETag format inconsistency between PROPFIND and REPORT responses in caldav-go")
		e := setupTestEnv(t)

		// Get ETag via PROPFIND
		propfindRec := caldavPROPFIND(t, e, "/dav/projects/36/uid-caldav-test.ics", "0", PropfindResourceProperties)
		assertResponseStatus(t, propfindRec, 207)
		propfindMs := parseMultistatus(t, propfindRec)
		propfindEtag := getSuccessfulProp(t, propfindMs.Responses[0]).GetETag

		// Get ETag via multiget REPORT
		body := ReportCalendarMultiget("/dav/projects/36/uid-caldav-test.ics")
		reportRec := caldavREPORT(t, e, "/dav/projects/36", body)
		assertResponseStatus(t, reportRec, 207)
		reportMs := parseMultistatus(t, reportRec)
		reportEtag := getSuccessfulProp(t, reportMs.Responses[0]).GetETag

		// ETags should match between PROPFIND and REPORT
		assert.Equal(t, propfindEtag, reportEtag,
			"ETag from PROPFIND and calendar-multiget should match")
	})
}

func calendarQueryWithTodoFilter(todoFilter string) string {
	return `<?xml version="1.0" encoding="utf-8" ?>
<C:calendar-query xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:D="DAV:">
  <D:prop>
    <D:getetag/>
  </D:prop>
  <C:filter>
    <C:comp-filter name="VCALENDAR">
      <C:comp-filter name="VTODO">` + todoFilter + `</C:comp-filter>
    </C:comp-filter>
  </C:filter>
</C:calendar-query>`
}

func etagOnly(hrefs ...string) []expectedDAVResponse {
	out := make([]expectedDAVResponse, 0, len(hrefs))
	for _, href := range hrefs {
		out = append(out, expectedDAVResponse{
			href: href,
			ok:   map[xml.Name]string{davName("getetag"): anyValue},
		})
	}
	return out
}

func project36TaskHrefs() []string {
	hrefs := make([]string, 0, len(project36TaskTitles))
	for href := range project36TaskTitles {
		hrefs = append(hrefs, href)
	}
	return hrefs
}

func TestReportCalendarMultigetMissingAndForeignHrefs(t *testing.T) {
	e := setupTestEnv(t)
	const missing = "/dav/projects/36/nonexistent-uid.ics"

	rec := caldavREPORT(t, e, "/dav/projects/36", ReportCalendarMultiget(
		taskHref,
		missing,
		// Exists and is readable, but lives outside the requested collection: silently skipped.
		"/dav/projects/38/uid-caldav-test-child-task-2.ics",
	))

	require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
	for _, r := range parseDAVResponses(t, rec) {
		if r.Href == taskHref {
			assert.Contains(t, r.Propstats[200][calName("calendar-data")].Text, "UID:uid-caldav-test\n")
		}
	}
	assertDAVResponses(t, rec, []expectedDAVResponse{
		{
			href: taskHref,
			ok: map[xml.Name]string{
				davName("getetag"):       anyValue,
				calName("calendar-data"): anyValue,
			},
		},
		{
			href:   missing,
			status: http.StatusNotFound,
		},
	})
}

func TestReportUnknownType(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavREPORT(t, e, "/dav/projects/36", `<?xml version="1.0" encoding="utf-8" ?>
<C:free-busy-query xmlns:C="urn:ietf:params:xml:ns:caldav">
  <C:time-range start="20060104T140000Z" end="20060105T220000Z"/>
</C:free-busy-query>`)

	// caldav-go refuses a report it does not know with 412 and no body.
	assert.Equal(t, http.StatusPreconditionFailed, rec.Code)
	assert.Empty(t, rec.Body.String())
}

func TestReportCalendarQueryFilters(t *testing.T) {
	tests := []struct {
		name   string
		filter string
		hrefs  []string
	}{
		{
			name:  "VTODO comp-filter only",
			hrefs: project36TaskHrefs(),
		},
		{
			// No fixture task falls into this range; time-range is not evaluated for VTODOs.
			name:   "time-range",
			filter: `<C:time-range start="20300101T000000Z" end="20300102T000000Z"/>`,
			hrefs:  project36TaskHrefs(),
		},
		{
			name:   "prop-filter text-match",
			filter: `<C:prop-filter name="SUMMARY"><C:text-match collation="i;ascii-casemap">Child</C:text-match></C:prop-filter>`,
			hrefs:  []string{"/dav/projects/36/uid-caldav-test-child-task.ics"},
		},
		{
			name:   "prop-filter text-match folds case by default",
			filter: `<C:prop-filter name="SUMMARY"><C:text-match>child TASK</C:text-match></C:prop-filter>`,
			hrefs:  []string{"/dav/projects/36/uid-caldav-test-child-task.ics"},
		},
		{
			name:   "prop-filter text-match without hits",
			filter: `<C:prop-filter name="SUMMARY"><C:text-match collation="i;ascii-casemap">no such summary</C:text-match></C:prop-filter>`,
		},
	}

	e := setupTestEnv(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := caldavREPORT(t, e, "/dav/projects/36", calendarQueryWithTodoFilter(tc.filter))

			require.Equal(t, 207, rec.Code, "Body:\n%s", rec.Body.String())
			assertDAVResponses(t, rec, etagOnly(tc.hrefs...))
		})
	}
}
