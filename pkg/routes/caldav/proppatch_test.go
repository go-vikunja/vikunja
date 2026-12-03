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
	"encoding/xml"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePropertyUpdate(t *testing.T) {
	wrap := func(inner string) string {
		return `<D:propertyupdate xmlns:D="DAV:">` + inner + `</D:propertyupdate>`
	}
	var many strings.Builder
	for i := 0; i <= maxPropPatchProperties; i++ {
		fmt.Fprintf(&many, "<p%d/>", i)
	}

	t.Run("last instruction wins at the first position", func(t *testing.T) {
		got, err := parsePropertyUpdate(wrap(
			`<D:set><D:prop><a>1</a><b/></D:prop></D:set><D:remove><D:prop><a/></D:prop></D:remove><D:set><D:prop><b>x<c/>y</b></D:prop></D:set>`))
		require.NoError(t, err)
		require.Len(t, got, 2)
		assert.Equal(t, propPatchInstruction{name: xml.Name{Local: "a"}, remove: true}, *got[0])
		assert.Equal(t, propPatchInstruction{name: xml.Name{Local: "b"}, value: "xy"}, *got[1])
	})
	t.Run("text before the root and unknown elements are ignored", func(t *testing.T) {
		got, err := parsePropertyUpdate("junk" + wrap(`<x><prop><a/></prop></x><D:set><y/><D:prop><b/></D:prop></D:set>`))
		require.NoError(t, err)
		require.Len(t, got, 1)
		assert.Equal(t, "b", got[0].name.Local)
	})
	t.Run("root name is checked without its namespace", func(t *testing.T) {
		_, err := parsePropertyUpdate(`<propertyupdate/>`)
		require.NoError(t, err)
		_, err = parsePropertyUpdate(`<propfind/>`)
		require.ErrorIs(t, err, errMalformedBody)
		_, err = parsePropertyUpdate(` `)
		require.ErrorIs(t, err, errMalformedBody)
	})
	t.Run("limits", func(t *testing.T) {
		_, err := parsePropertyUpdate(wrap(`<D:set><D:prop>` + many.String() + `</D:prop></D:set>`))
		require.ErrorIs(t, err, errBodyTooLarge)
		_, err = parsePropertyUpdate(wrap(`<D:set><D:prop><a xmlns="` + strings.Repeat("n", maxPropNamespaceBytes+1) + `"/></D:prop></D:set>`))
		require.ErrorIs(t, err, errMalformedBody)
	})
}
