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

package caldav

import (
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func day(d int) time.Time { return time.Date(2026, time.March, d, 12, 0, 0, 0, time.UTC) }

func parseFilterBody(t *testing.T, filter string) (calendarFilter, error) {
	t.Helper()
	req, err := parseReport(`<C:calendar-query xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:X="urn:example">
  <D:prop><D:getetag/></D:prop>
  <C:filter>` + filter + `</C:filter>
</C:calendar-query>`)
	if err != nil {
		return calendarFilter{}, err
	}
	query, ok := req.(calendarQueryRequest)
	require.True(t, ok)
	return query.filter, nil
}

func inTodo(inner string) string {
	return `<C:comp-filter name="VCALENDAR"><C:comp-filter name="VTODO">` + inner + `</C:comp-filter></C:comp-filter>`
}

func TestParseFilterRejects(t *testing.T) {
	tests := []struct {
		name         string
		filter       string
		precondition string
	}{
		{
			name:         "outermost component is no calendar",
			filter:       `<C:comp-filter name="VTODO"/>`,
			precondition: "supported-filter",
		},
		{
			name:         "calendar property",
			filter:       `<C:comp-filter name="VCALENDAR"><C:prop-filter name="VERSION"/></C:comp-filter>`,
			precondition: "supported-filter",
		},
		{
			name:         "parameter",
			filter:       inTodo(`<C:prop-filter name="SUMMARY"><C:param-filter name="LANGUAGE"/></C:prop-filter>`),
			precondition: "supported-filter",
		},
		{
			name:         "unknown collation",
			filter:       inTodo(`<C:prop-filter name="SUMMARY"><C:text-match collation="i;unicode-casemap">x</C:text-match></C:prop-filter>`),
			precondition: "supported-collation",
		},
		{
			name:         "two time-ranges",
			filter:       inTodo(`<C:time-range start="20260311T000000Z"/><C:time-range end="20260311T000000Z"/>`),
			precondition: "valid-filter",
		},
		{
			name:         "two text-matches",
			filter:       inTodo(`<C:prop-filter name="SUMMARY"><C:text-match>buy</C:text-match><C:text-match>bread</C:text-match></C:prop-filter>`),
			precondition: "valid-filter",
		},
		{
			name:         "is-not-defined next to a text-match",
			filter:       inTodo(`<C:prop-filter name="SUMMARY"><C:is-not-defined/><C:text-match>bread</C:text-match></C:prop-filter>`),
			precondition: "valid-filter",
		},
		{
			name:         "time-range ending before it starts",
			filter:       inTodo(`<C:time-range start="20260102T000000Z" end="20260101T000000Z"/>`),
			precondition: "valid-filter",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseFilterBody(t, tc.filter)
			var failed preconditionError
			require.ErrorAs(t, err, &failed)
			assert.Equal(t, calDAVName(tc.precondition), failed.precondition)
		})
	}

	t.Run("a second filter element", func(t *testing.T) {
		_, err := parseReport(`<C:calendar-query xmlns:C="urn:ietf:params:xml:ns:caldav"><C:filter>` + inTodo("") + `</C:filter><C:filter/></C:calendar-query>`)
		var failed preconditionError
		require.ErrorAs(t, err, &failed)
		assert.Equal(t, calDAVName("valid-filter"), failed.precondition)
	})

	t.Run("too many elements", func(t *testing.T) {
		props := strings.Repeat(`<C:prop-filter name="SUMMARY"/>`, maxFilterElements)
		_, err := parseFilterBody(t, inTodo(props))
		require.ErrorIs(t, err, errBodyTooLarge)
	})
}

func TestFilterMatches(t *testing.T) {
	task := &models.Task{
		UID:      "uid-filter-test",
		Title:    "Buy Milk",
		DueDate:  day(12),
		Created:  day(1),
		Priority: 3,
		Labels:   []*models.Label{{Title: "groceries"}},
	}

	tests := []struct {
		name    string
		filter  string
		matches bool
	}{
		{
			name:    "no todo",
			filter:  inTodo(`<C:is-not-defined/>`),
			matches: false,
		},
		{
			name:    "component names are case-insensitive",
			filter:  `<C:comp-filter name="vcalendar"><C:comp-filter name="vtodo"/></C:comp-filter>`,
			matches: true,
		},
		{
			name:    "defined property",
			filter:  inTodo(`<C:prop-filter name="DUE"/>`),
			matches: true,
		},
		{
			name:    "undefined property",
			filter:  inTodo(`<C:prop-filter name="DTSTART"/>`),
			matches: false,
		},
		{
			name:    "is-not-defined of an undefined property",
			filter:  inTodo(`<C:prop-filter name="COMPLETED"><C:is-not-defined/></C:prop-filter>`),
			matches: true,
		},
		{
			name:    "is-not-defined of a defined property",
			filter:  inTodo(`<C:prop-filter name="SUMMARY"><C:is-not-defined/></C:prop-filter>`),
			matches: false,
		},
		{
			name:    "text-match octet keeps case",
			filter:  inTodo(`<C:prop-filter name="SUMMARY"><C:text-match collation="i;octet">buy milk</C:text-match></C:prop-filter>`),
			matches: false,
		},
		{
			name:    "text-match octet",
			filter:  inTodo(`<C:prop-filter name="SUMMARY"><C:text-match collation="i;octet">Milk</C:text-match></C:prop-filter>`),
			matches: true,
		},
		{
			name:    "negated text-match",
			filter:  inTodo(`<C:prop-filter name="STATUS"><C:text-match negate-condition="yes">COMPLETED</C:text-match></C:prop-filter>`),
			matches: true,
		},
		{
			name:    "negated text-match that matches",
			filter:  inTodo(`<C:prop-filter name="STATUS"><C:text-match negate-condition="yes">NEEDS-ACTION</C:text-match></C:prop-filter>`),
			matches: false,
		},
		{
			name:    "negated text-match of an undefined property",
			filter:  inTodo(`<C:prop-filter name="DESCRIPTION"><C:text-match negate-condition="yes">x</C:text-match></C:prop-filter>`),
			matches: false,
		},
		{
			name:    "time-range without bounds",
			filter:  inTodo(`<C:time-range/>`),
			matches: true,
		},
		{
			name:    "every test must match",
			filter:  inTodo(`<C:prop-filter name="DUE"/><C:prop-filter name="DTSTART"/>`),
			matches: false,
		},
		{
			name:    "every todo filter must match",
			filter:  inTodo(`<C:prop-filter name="DUE"/>`) + inTodo(`<C:prop-filter name="DTSTART"/>`),
			matches: false,
		},
		{
			name:    "extension elements are ignored",
			filter:  inTodo(`<X:anything><C:whatever/></X:anything>`),
			matches: true,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			filter, err := parseFilterBody(t, tc.filter)
			require.NoError(t, err)
			resource := &taskResource{task: task}
			assert.Equal(t, tc.matches, filter.matches(resource), resource.content())
		})
	}

	t.Run("the task is only rendered for a prop-filter", func(t *testing.T) {
		filter, err := parseFilterBody(t, inTodo(`<C:time-range start="20260311T000000Z"/>`))
		require.NoError(t, err)
		resource := &taskResource{task: task}
		assert.True(t, filter.matches(resource))
		assert.Nil(t, resource.rendered)
	})
}
