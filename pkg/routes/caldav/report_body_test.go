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
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Limits are checked on the decoded body, except the element count and depth,
// which stop the decoder as soon as the body crosses them.
func TestBodyLimits(t *testing.T) {
	const ns = ` xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:X="urn:example"`
	broken := `<bad>`
	deep := strings.Repeat(`<X:d>`, maxReportDepth)
	repeat := func(n int, f func(i int) string) string {
		var sb strings.Builder
		for i := range n {
			sb.WriteString(f(i))
		}
		return sb.String()
	}
	props := repeat(maxPropfindProperties+1, func(i int) string { return `<X:p` + strconv.Itoa(i) + `/>` })
	filterEls := repeat(maxFilterElements, func(int) string { return `<C:prop-filter name="S"/>` })

	tests := []struct {
		name  string
		parse func(string) error
		body  string
		want  error
	}{
		{
			name:  "propfind properties",
			parse: func(b string) error { _, err := parsePropfind(b); return err },
			body:  `<D:propfind` + ns + `><D:prop>` + props + `</D:prop>` + `</D:propfind>`,
			want:  errBodyTooLarge,
		},
		{
			name:  "report properties",
			parse: func(b string) error { _, err := parseReport(b); return err },
			body:  `<C:calendar-multiget` + ns + `><D:prop>` + props + `</D:prop>` + `</C:calendar-multiget>`,
			want:  errBodyTooLarge,
		},
		{
			name:  "hrefs",
			parse: func(b string) error { _, err := parseReport(b); return err },
			body: `<C:calendar-multiget` + ns + `>` +
				repeat(maxMultigetHrefs+1, func(i int) string { return `<D:href>/` + strconv.Itoa(i) + `</D:href>` }) + `</C:calendar-multiget>`,
			want: errBodyTooLarge,
		},
		{
			name:  "elements",
			parse: func(b string) error { _, err := parseReport(b); return err },
			body: `<C:calendar-multiget` + ns + `>` +
				repeat(maxReportElements+1, func(int) string { return `<X:e/>` }) + broken + `</C:calendar-multiget>`,
			want: errBodyTooLarge,
		},
		{
			name:  "depth",
			parse: func(b string) error { _, err := parseReport(b); return err },
			body:  `<C:calendar-multiget` + ns + `>` + deep + broken + `</C:calendar-multiget>`,
			want:  errBodyTooLarge,
		},
		{
			name:  "filter elements",
			parse: func(b string) error { _, err := parseReport(b); return err },
			body:  `<C:calendar-query` + ns + `><C:filter>` + filterEls + `</C:filter>` + `</C:calendar-query>`,
			want:  errBodyTooLarge,
		},
		{
			name:  "second filter",
			parse: func(b string) error { _, err := parseReport(b); return err },
			body:  `<C:calendar-query` + ns + `><C:filter/><C:filter/>` + `</C:calendar-query>`,
			want:  preconditionError{precondition: calDAVName("valid-filter")},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.parse(tc.body)
			require.Error(t, err)
			var want preconditionError
			if errors.As(tc.want, &want) {
				var got preconditionError
				require.ErrorAs(t, err, &got)
				assert.Equal(t, want.precondition, got.precondition)
				return
			}
			require.ErrorIs(t, err, tc.want)
		})
	}
}

func TestParseFilterAttributesNeedNoNamespace(t *testing.T) {
	filter, err := parseFilterBody(t, inTodo(`<C:prop-filter xmlns:Y="urn:y" Y:name="OTHER" name="summary"><C:text-match xmlns:Y="urn:y" Y:negate-condition="yes">x</C:text-match></C:prop-filter>`))
	require.NoError(t, err)
	require.Len(t, filter.todos, 1)
	require.Len(t, filter.todos[0].props, 1)
	prop := filter.todos[0].props[0]
	assert.Equal(t, "SUMMARY", prop.name)
	assert.False(t, prop.text.negate)
}
