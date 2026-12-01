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
	"net/http"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResourceContentIsRenderedOnce(t *testing.T) {
	task := &models.Task{UID: "uid-rendered-once", Title: "first"}
	rr := &VikunjaProjectResourceAdapter{task: task}

	content := rr.GetContent()
	require.Contains(t, content, "SUMMARY:first")

	// A second render would pick up the new title.
	task.Title = "second"
	assert.Equal(t, content, rr.GetContent())
	assert.Equal(t, int64(len(content)), rr.GetContentSize())
}

func multiget(props []string, hrefs ...string) string {
	return `<?xml version="1.0" encoding="utf-8" ?>
<C:calendar-multiget xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav">
  <D:prop>` + strings.Join(props, "") + `</D:prop>
  <D:href>` + strings.Join(hrefs, "</D:href><D:href>") + `</D:href>
</C:calendar-multiget>`
}

func TestMultigetAnswersAnHrefListedTwiceOnce(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	href := "/dav/projects/36/uid-caldav-test.ics"
	props := []string{
		`<D:getetag/>`,
		`<C:calendar-data/>`,
	}

	want, err := callCaldavHandler(t, collectionReport, caldavFilterUser, "REPORT", projectPath(36), multiget(props, href), projectParams(36))
	requireHTTPStatus(t, http.StatusMultiStatus, want, err)
	got, err := callCaldavHandler(t, collectionReport, caldavFilterUser, "REPORT", projectPath(36), multiget(props, href, href), projectParams(36))
	requireHTTPStatus(t, http.StatusMultiStatus, got, err)

	assert.Equal(t, want.Body.String(), got.Body.String())
}
