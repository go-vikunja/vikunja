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
	"net/http"
	"strconv"
	"strings"
	"bytes"
	"strings"
	"testing"
	"time"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testCtx = propContext{principal: "/dav/principals/user15/"}

func TestOwnerThatNoLongerExists(t *testing.T) {
	collection := &collectionResource{
		href:    "/dav/projects/36",
		project: &models.Project{ID: 36},
	}
	_, found := resolveProp(testCtx, collection.dav().props, propOwner)
	assert.False(t, found)

	task := &taskResource{
		href: "/dav/projects/36/uid.ics",
		task: &models.Task{UID: "uid"},
	}
	_, found = resolveProp(testCtx, task.dav().props, propOwner)
	assert.False(t, found)
}

func TestTaskContentIsRenderedOnce(t *testing.T) {
	task := &models.Task{
		UID:   "uid-rendered-once",
		Title: "first",
	}
	r := &taskResource{task: task}

	content, found := resolveProp(testCtx, r.dav().props, propCalendarData)
	require.True(t, found)
	require.Contains(t, string(content.(textValue)), "SUMMARY:first")

	// A second render would pick up the new title.
	task.Title = "second"
	again, _ := resolveProp(testCtx, r.dav().props, propCalendarData)
	assert.Equal(t, content, again)
	length, _ := resolveProp(testCtx, r.dav().props, propGetContentLength)
	assert.Equal(t, strconv.Itoa(len(content.(textValue))), writtenValue(t, length))
}

func writtenValue(t *testing.T, v propValue) string {
	t.Helper()
	var sb strings.Builder
	w := newXMLWriter(&sb)
	v.writeValue(w)
	require.NoError(t, w.flush())
	return sb.String()
}

func TestPropnameDoesNotRenderTasks(t *testing.T) {
	r := &taskResource{
		href: "/t.ics",
		task: &models.Task{UID: "uid"},
	}

	answer := r.dav().answer(testCtx, propNameRequest{})

	assert.Contains(t, answer.(propstatResponse).propstats[0].props, prop{name: propGetContentLength})
	assert.Nil(t, r.rendered)
}

func TestAllpropIncludeAnswersEachPropertyOnce(t *testing.T) {
	unknown := xml.Name{
		Space: "urn:example",
		Local: "x",
	}
	r := (&taskResource{
		href: "/t.ics",
		task: &models.Task{
			ID:      40,
			UID:     "uid",
			Title:   "Task",
			Updated: time.Date(2024, 6, 15, 21, 30, 0, 0, time.UTC),
		},
	}).dav().answer(testCtx, allPropRequest{include: []xml.Name{
		propCalendarData,
		propGetETag,
		unknown,
	}})

	names := map[int][]xml.Name{}
	for _, ps := range r.(propstatResponse).propstats {
		for _, p := range ps.props {
			names[ps.status] = append(names[ps.status], p.name)
		}
	}
	assert.Equal(t, []xml.Name{
		propResourceType,
		propDisplayName,
		propCurrentUserPrincipal,
		propGetContentType,
		propGetETag,
		propGetCTag,
		propGetLastModified,
		propGetContentLength,
		propCalendarData,
	}, names[http.StatusOK])
	assert.Equal(t, []xml.Name{unknown}, names[http.StatusNotFound])
}

func TestCollectionPrivilegeAndSupportedReportProps(t *testing.T) {
	project := &models.Project{ID: 7, Title: "Work"}
	readOnly := (&collectionResource{
		href:    "/dav/projects/7/",
		project: project,
		access:  caldavpkg.Access{},
	}).dav()
	readWrite := (&collectionResource{
		href:    "/dav/projects/7/",
		project: project,
		access:  caldavpkg.Access{WriteObjects: true, SetColor: true},
	}).dav()

	ctx := propContext{principal: "/dav/principals/alice/"}

	// Read-only collection advertises read privilege only, plus all 3 supported reports.
	privRO, ok := resolveProp(ctx, readOnly.props, propCurrentUserPrivilegeSet)
	if !ok {
		t.Fatal("expected current-user-privilege-set on read-only collection")
	}
	var buf bytes.Buffer
	w := newXMLWriter(&buf)
	privRO.writeValue(w)
	_ = w.flush()
	if got := buf.String(); !strings.Contains(got, "<D:read/>") || strings.Contains(got, "<D:write/>") {
		t.Fatalf("unexpected read-only privileges XML: %s", got)
	}

	// Writable collection advertises read, write, and write-properties.
	privRW, ok := resolveProp(ctx, readWrite.props, propCurrentUserPrivilegeSet)
	if !ok {
		t.Fatal("expected current-user-privilege-set on writable collection")
	}
	buf.Reset()
	w = newXMLWriter(&buf)
	privRW.writeValue(w)
	_ = w.flush()
	gotRW := buf.String()
	for _, want := range []string{"<D:read/>", "<D:write/>", "<D:write-content/>", "<D:bind/>", "<D:unbind/>", "<D:write-properties/>"} {
		if !strings.Contains(gotRW, want) {
			t.Fatalf("writable privileges XML missing %s: %s", want, gotRW)
		}
	}

	// Supported reports include calendar-query, calendar-multiget, and sync-collection.
	repVal, ok := resolveProp(ctx, readWrite.props, propSupportedReportSet)
	if !ok {
		t.Fatal("expected supported-report-set on collection")
	}
	buf.Reset()
	w = newXMLWriter(&buf)
	repVal.writeValue(w)
	_ = w.flush()
	gotRep := buf.String()
	for _, want := range []string{"<C:calendar-query/>", "<C:calendar-multiget/>", "<D:sync-collection/>"} {
		if !strings.Contains(gotRep, want) {
			t.Fatalf("supported-report-set XML missing %s: %s", want, gotRep)
		}
	}
}
