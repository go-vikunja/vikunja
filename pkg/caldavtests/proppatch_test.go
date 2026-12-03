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
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPropPatchBodyLimits(t *testing.T) {
	e := setupTestEnv(t)
	var props strings.Builder
	for i := range 101 {
		props.WriteString("<x:p" + strconv.Itoa(i) + "/>")
	}
	tooManyProperties := `<D:propertyupdate xmlns:D="DAV:" xmlns:x="urn:x"><D:set><D:prop>` + props.String() + `</D:prop></D:set></D:propertyupdate>`
	overlongNamespace := `<D:propertyupdate xmlns:D="DAV:" xmlns:x="` + strings.Repeat("x", 257) + `"><D:set><D:prop><x:a/></D:prop></D:set></D:propertyupdate>`

	for _, path := range []string{
		"/dav/projects/36",
		taskHref,
	} {
		assert.Equal(t, http.StatusBadRequest, caldavRequest(t, e, "PROPPATCH", path, "not xml", nil).Code, path)
		assert.Equal(t, http.StatusRequestEntityTooLarge, caldavRequest(t, e, "PROPPATCH", path, strings.Repeat(" ", 65*1024), nil).Code, path)
		assert.Equal(t, http.StatusRequestEntityTooLarge, caldavRequest(t, e, "PROPPATCH", path, tooManyProperties, nil).Code, path)
		assert.Equal(t, http.StatusBadRequest, caldavRequest(t, e, "PROPPATCH", path, overlongNamespace, nil).Code, path)
	}
}
