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
	"strings"
	"testing"
	"time"

	ics "github.com/arran4/golang-ical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func putAndGet(t *testing.T, uid, vtodoBody string) *ics.VTodo {
	t.Helper()
	e := setupTestEnv(t)
	path := "/dav/projects/36/" + uid + ".ics"

	rec := caldavPUT(t, e, path, vtodoBody)
	require.True(t, rec.Code >= 200 && rec.Code < 300,
		"PUT failed with status %d. Body:\n%s", rec.Code, rec.Body.String())

	rec2 := caldavGET(t, e, path)
	require.Equal(t, 200, rec2.Code, "GET failed. Body:\n%s", rec2.Body.String())

	return getVTodo(t, parseICalFromResponse(t, rec2))
}

func TestVTodoRoundTrip(t *testing.T) {
	t.Run("SUMMARY round-trips", func(t *testing.T) {
		// RFC 5545 §3.8.1.12 (rfc5545.txt line 5179)
		vtodo := NewVTodo("rt-summary", "My Task Summary").Build()
		result := putAndGet(t, "rt-summary", vtodo)
		assert.Equal(t, "My Task Summary", getVTodoProperty(result, ics.ComponentPropertySummary))
	})

	t.Run("DESCRIPTION round-trips", func(t *testing.T) {
		// RFC 5545 §3.8.1.5 (rfc5545.txt line 4688)
		vtodo := NewVTodo("rt-desc", "Desc Test").
			Description("This is a detailed description").
			Build()
		result := putAndGet(t, "rt-desc", vtodo)
		desc := getVTodoProperty(result, ics.ComponentPropertyDescription)
		assert.Contains(t, desc, "This is a detailed description")
	})

	t.Run("DESCRIPTION with newlines round-trips", func(t *testing.T) {
		vtodo := NewVTodo("rt-desc-nl", "Desc Newline Test").
			Description("Line 1\\nLine 2\\nLine 3").
			Build()
		result := putAndGet(t, "rt-desc-nl", vtodo)
		desc := getVTodoProperty(result, ics.ComponentPropertyDescription)
		// Should preserve the newline structure
		assert.True(t, strings.Contains(desc, "Line 1") && strings.Contains(desc, "Line 2"),
			"Description should preserve multi-line content. Got: %s", desc)
	})

	t.Run("DUE round-trips", func(t *testing.T) {
		// RFC 5545 §3.8.2.3 (rfc5545.txt line 5353)
		due := time.Date(2024, 6, 15, 14, 30, 0, 0, time.UTC)
		vtodo := NewVTodo("rt-due", "Due Test").Due(due).Build()
		result := putAndGet(t, "rt-due", vtodo)

		dueStr := getVTodoProperty(result, ics.ComponentPropertyDue)
		assert.Contains(t, dueStr, "20240615",
			"DUE date should be preserved. Got: %s", dueStr)
	})

	t.Run("DTSTART round-trips", func(t *testing.T) {
		// RFC 5545 §3.8.2.4 (rfc5545.txt line 5415)
		start := time.Date(2024, 5, 1, 9, 0, 0, 0, time.UTC)
		vtodo := NewVTodo("rt-dtstart", "Start Test").DtStart(start).Build()
		result := putAndGet(t, "rt-dtstart", vtodo)

		startStr := getVTodoProperty(result, ics.ComponentPropertyDtStart)
		assert.Contains(t, startStr, "20240501",
			"DTSTART should be preserved. Got: %s", startStr)
	})

	t.Run("PRIORITY round-trips", func(t *testing.T) {
		// RFC 5545 §3.8.1.9 (rfc5545.txt line 4956)
		// CalDAV priority 1 = Vikunja priority 5 (highest)
		// The round-trip may map through Vikunja's priority system
		// Vikunja maps: CalDAV 1→Vikunja 5→CalDAV 1
		vtodo := NewVTodo("rt-priority-1", "Priority 1 Test").Priority(1).Build()
		result := putAndGet(t, "rt-priority-1", vtodo)
		assert.Equal(t, "1", getVTodoProperty(result, ics.ComponentPropertyPriority),
			"Priority 1 (highest) should round-trip")
	})

	t.Run("PRIORITY 0 (unset) round-trips", func(t *testing.T) {
		// Priority 0 means unset — should not appear in output
		vtodo := NewVTodo("rt-priority-0", "No Priority Test").Build()
		result := putAndGet(t, "rt-priority-0", vtodo)
		priorityStr := getVTodoProperty(result, ics.ComponentPropertyPriority)
		assert.True(t, priorityStr == "" || priorityStr == "0",
			"Priority 0 (unset) should round-trip as empty or 0. Got: %s", priorityStr)
	})

	t.Run("COMPLETED and STATUS:COMPLETED round-trip", func(t *testing.T) {
		// RFC 5545 §3.8.2.1 (rfc5545.txt line 5240)
		completed := time.Date(2024, 3, 15, 10, 0, 0, 0, time.UTC)
		vtodo := NewVTodo("rt-completed", "Completed Test").
			Completed(completed).
			Status("COMPLETED").
			Build()
		result := putAndGet(t, "rt-completed", vtodo)

		compStr := getVTodoProperty(result, ics.ComponentPropertyCompleted)
		assert.Contains(t, compStr, "20240315",
			"COMPLETED date should be preserved. Got: %s", compStr)

		statusStr := getVTodoProperty(result, ics.ComponentPropertyStatus)
		assert.Equal(t, "COMPLETED", statusStr,
			"STATUS should be COMPLETED when task is done")
	})

	t.Run("CATEGORIES round-trip", func(t *testing.T) {
		// RFC 5545 §3.8.1.2 (rfc5545.txt line 4520)
		vtodo := NewVTodo("rt-categories", "Categories Test").
			Categories("work", "urgent", "bug").
			Build()
		result := putAndGet(t, "rt-categories", vtodo)

		catProp := result.GetProperty(ics.ComponentPropertyCategories)
		require.NotNil(t, catProp, "CATEGORIES property should be present")

		catStr := catProp.Value
		assert.Contains(t, catStr, "work", "Should contain 'work' category")
		assert.Contains(t, catStr, "urgent", "Should contain 'urgent' category")
		assert.Contains(t, catStr, "bug", "Should contain 'bug' category")
	})

	t.Run("Single CATEGORY round-trips", func(t *testing.T) {
		vtodo := NewVTodo("rt-cat-single", "Single Category").
			Categories("solo-label").
			Build()
		result := putAndGet(t, "rt-cat-single", vtodo)

		catProp := result.GetProperty(ics.ComponentPropertyCategories)
		require.NotNil(t, catProp, "CATEGORIES property should be present")
		assert.Contains(t, catProp.Value, "solo-label")
	})

	t.Run("VALARM with absolute trigger round-trips", func(t *testing.T) {
		// RFC 5545 §3.8.6 (rfc5545.txt line 7352)
		alarmTime := time.Date(2024, 6, 15, 8, 0, 0, 0, time.UTC)
		vtodo := NewVTodo("rt-alarm-abs", "Alarm Absolute Test").
			Due(time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)).
			AlarmAbsolute(alarmTime).
			Build()
		result := putAndGet(t, "rt-alarm-abs", vtodo)

		// Check that the VTODO contains a VALARM
		body := result.Serialize(&ics.SerializationConfiguration{MaxLength: 75, PropertyMaxLength: 75, NewLine: "\r\n"})
		assert.Contains(t, body, "BEGIN:VALARM", "Should contain a VALARM component")
		assert.Contains(t, body, "TRIGGER;VALUE=DATE-TIME:20240615T080000Z")
	})

	t.Run("VALARM with relative-to-start trigger round-trips", func(t *testing.T) {
		vtodo := NewVTodo("rt-alarm-rel-start", "Alarm Relative Start").
			DtStart(time.Date(2024, 6, 1, 9, 0, 0, 0, time.UTC)).
			AlarmRelativeStart("-PT15M").
			Build()
		result := putAndGet(t, "rt-alarm-rel-start", vtodo)

		body := result.Serialize(&ics.SerializationConfiguration{MaxLength: 75, PropertyMaxLength: 75, NewLine: "\r\n"})
		assert.Contains(t, body, "BEGIN:VALARM", "Should contain a VALARM component")
		assert.Contains(t, body, "TRIGGER;RELATED=START:-PT15M")
	})

	t.Run("VALARM with relative-to-end trigger round-trips", func(t *testing.T) {
		vtodo := NewVTodo("rt-alarm-rel-end", "Alarm Relative End").
			Due(time.Date(2024, 6, 15, 12, 0, 0, 0, time.UTC)).
			AlarmRelativeEnd("-PT30M").
			Build()
		result := putAndGet(t, "rt-alarm-rel-end", vtodo)

		body := result.Serialize(&ics.SerializationConfiguration{MaxLength: 75, PropertyMaxLength: 75, NewLine: "\r\n"})
		assert.Contains(t, body, "BEGIN:VALARM", "Should contain a VALARM component")
		assert.Contains(t, body, "TRIGGER;RELATED=END:-PT30M")
	})

	t.Run("COLOR via X-APPLE-CALENDAR-COLOR round-trips", func(t *testing.T) {
		vtodo := NewVTodo("rt-color", "Color Test").
			Color("#ff0000FF").
			Build()
		result := putAndGet(t, "rt-color", vtodo)

		body := result.Serialize(&ics.SerializationConfiguration{MaxLength: 75, PropertyMaxLength: 75, NewLine: "\r\n"})
		assert.Contains(t, body, "\r\nCOLOR:#ff0000FF\r\n")
		assert.Contains(t, body, "\r\nX-APPLE-CALENDAR-COLOR:#ff0000FF\r\n")
	})
}

func TestVTodoDurationRoundTrip(t *testing.T) {
	// RFC 5545 §3.8.2.5 (rfc5545.txt line 5495):
	// "In a VTODO calendar component the property may be used to
	//  specify a positive duration of time that the to-do is expected
	//  to take for its completion."

	t.Run("DTSTART + DURATION computes end date", func(t *testing.T) {
		// When DTSTART and DURATION are specified, Vikunja should compute
		// EndDate = DTSTART + DURATION (pkg/caldav/parsing.go:412-414)
		vtodo := NewVTodo("rt-duration", "Duration Test").
			DtStart(time.Date(2024, 6, 1, 9, 0, 0, 0, time.UTC)).
			Duration("PT2H").
			Build()
		result := putAndGet(t, "rt-duration", vtodo)

		// Vikunja stores DTSTART and EndDate (DTSTART+DURATION)
		body := result.Serialize(&ics.SerializationConfiguration{MaxLength: 75, PropertyMaxLength: 75, NewLine: "\r\n"})
		assert.Contains(t, body, "DURATION:PT2H0M0S")
		assert.NotContains(t, body, "DTEND", "RFC 5545 has no DTEND in a VTODO")
	})

}
