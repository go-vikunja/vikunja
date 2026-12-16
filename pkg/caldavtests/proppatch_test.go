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
	"strconv"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/models"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	calendarColor = xml.Name{
		Space: "http://apple.com/ns/ical/",
		Local: "calendar-color",
	}
	calendarOrder = xml.Name{
		Space: "http://apple.com/ns/ical/",
		Local: "calendar-order",
	}
)

const proppatchDisplayName = `<D:propertyupdate xmlns:D="DAV:"><D:set><D:prop><D:displayname>x</D:displayname></D:prop></D:set></D:propertyupdate>`

// What iOS Reminders sends for every list on launch.
const proppatchIOSColor = `<A:propertyupdate xmlns:A="DAV:"><A:set><A:prop>` +
	`<D:calendar-color xmlns:D="http://apple.com/ns/ical/" symbolic-color="custom">#007AFF</D:calendar-color>` +
	`</A:prop></A:set></A:propertyupdate>`

const proppatchRemoveColor = `<A:propertyupdate xmlns:A="DAV:"><A:remove><A:prop>` +
	`<D:calendar-color xmlns:D="http://apple.com/ns/ical/"/>` +
	`</A:prop></A:remove></A:propertyupdate>`

func proppatchColor(value string) string {
	return `<A:propertyupdate xmlns:A="DAV:"><A:set><A:prop>` +
		`<D:calendar-color xmlns:D="http://apple.com/ns/ical/">` + value + `</D:calendar-color>` +
		`</A:prop></A:set></A:propertyupdate>`
}

type propStatus struct {
	name   xml.Name
	status int
}

// proppatch answers the href of the one response and its properties in the order answered.
func proppatch(t *testing.T, e *echo.Echo, path, body string, headers map[string]string) (string, []propStatus) {
	t.Helper()
	rec := caldavRequest(t, e, "PROPPATCH", path, body, headers)
	require.Equal(t, http.StatusMultiStatus, rec.Code, "PROPPATCH %s:\n%s", path, rec.Body.String())

	var ms struct {
		Responses []struct {
			Href      string `xml:"DAV: href"`
			Propstats []struct {
				Prop struct {
					Props []xmlNode `xml:",any"`
				} `xml:"DAV: prop"`
				Status string `xml:"DAV: status"`
			} `xml:"DAV: propstat"`
		} `xml:"DAV: response"`
	}
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &ms), rec.Body.String())
	require.Len(t, ms.Responses, 1, rec.Body.String())

	var statuses []propStatus
	for _, ps := range ms.Responses[0].Propstats {
		for _, p := range ps.Prop.Props {
			statuses = append(statuses, propStatus{
				name:   p.XMLName,
				status: parseDAVStatus(t, ps.Status),
			})
		}
	}
	return ms.Responses[0].Href, statuses
}

func storedProject(t *testing.T, id int64) *models.Project {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	p, err := models.GetProjectSimpleByID(s, id)
	require.NoError(t, err)
	return p
}

func setProject36Color(t *testing.T, color string) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	_, err := s.ID(int64(36)).Cols("hex_color").NoAutoTime().Update(&models.Project{HexColor: color})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
}

func TestPropPatchCalendarColor(t *testing.T) {
	colorIs := func(status int) []propStatus {
		return []propStatus{{
			name:   calendarColor,
			status: status,
		}}
	}
	asUser1 := map[string]string{"Authorization": basicAuthHeader(testuser1.Username, fixturePassword)}

	t.Run("the owner sets a color", func(t *testing.T) {
		e := setupTestEnv(t)

		href, statuses := proppatch(t, e, "/dav/projects/36", proppatchIOSColor, nil)

		assert.Equal(t, "/dav/projects/36", href)
		assert.Equal(t, colorIs(http.StatusOK), statuses)
		assert.Equal(t, "007AFF", storedProject(t, 36).HexColor)
		events.AssertDispatched(t, &models.ProjectUpdatedEvent{})
	})

	t.Run("an alpha channel is dropped", func(t *testing.T) {
		e := setupTestEnv(t)

		_, statuses := proppatch(t, e, "/dav/projects/36", proppatchColor("  #007AFFCC\n "), nil)

		assert.Equal(t, colorIs(http.StatusOK), statuses)
		assert.Equal(t, "007AFF", storedProject(t, 36).HexColor)
	})

	t.Run("remove clears the color", func(t *testing.T) {
		e := setupTestEnv(t)
		setProject36Color(t, "007AFF")

		_, statuses := proppatch(t, e, "/dav/projects/36", proppatchRemoveColor, nil)

		assert.Equal(t, colorIs(http.StatusOK), statuses)
		assert.Empty(t, storedProject(t, 36).HexColor)
	})

	t.Run("an unchanged color is not written again", func(t *testing.T) {
		e := setupTestEnv(t)
		setProject36Color(t, "007AFF")
		before := storedProject(t, 36).Updated

		_, statuses := proppatch(t, e, "/dav/projects/36", proppatchIOSColor, nil)

		assert.Equal(t, colorIs(http.StatusOK), statuses)
		after := storedProject(t, 36).Updated
		assert.True(t, before.Equal(after), "updated changed from %v to %v", before, after)
	})

	t.Run("a color that differs only in case is written", func(t *testing.T) {
		e := setupTestEnv(t)
		setProject36Color(t, "007aff")

		_, statuses := proppatch(t, e, "/dav/projects/36", proppatchIOSColor, nil)

		assert.Equal(t, colorIs(http.StatusOK), statuses)
		assert.Equal(t, "007AFF", storedProject(t, 36).HexColor)
	})

	t.Run("the last instruction for a property wins", func(t *testing.T) {
		e := setupTestEnv(t)
		setProject36Color(t, "112233")
		body := `<A:propertyupdate xmlns:A="DAV:" xmlns:D="http://apple.com/ns/ical/">` +
			`<A:remove><A:prop><D:calendar-color/></A:prop></A:remove>` +
			`<A:set><A:prop><D:calendar-color>#007AFF</D:calendar-color></A:prop></A:set>` +
			`</A:propertyupdate>`

		_, statuses := proppatch(t, e, "/dav/projects/36", body, nil)

		assert.Equal(t, colorIs(http.StatusOK), statuses)
		assert.Equal(t, "007AFF", storedProject(t, 36).HexColor)
	})

	t.Run("an invalid color is refused", func(t *testing.T) {
		e := setupTestEnv(t)
		setProject36Color(t, "112233")

		for _, value := range []string{
			"#FFF",
			"#007AFFzz",
		} {
			_, statuses := proppatch(t, e, "/dav/projects/36", proppatchColor(value), nil)
			assert.Equal(t, colorIs(http.StatusForbidden), statuses, value)
		}
		assert.Equal(t, "112233", storedProject(t, 36).HexColor)
	})

	t.Run("nothing but the color changes", func(t *testing.T) {
		e := setupTestEnv(t)
		s := db.NewSession()
		_, err := s.Insert(&models.Favorite{
			EntityID: 36,
			UserID:   testuser15.ID,
			Kind:     models.FavoriteKindProject,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()
		before := storedProject(t, 36)

		proppatch(t, e, "/dav/projects/36", proppatchIOSColor, nil)

		after := storedProject(t, 36)
		assert.Equal(t, "007AFF", after.HexColor)
		assert.Equal(t, before.Title, after.Title)
		assert.Equal(t, before.Description, after.Description)
		assert.Equal(t, before.Identifier, after.Identifier)
		assert.Equal(t, before.ParentProjectID, after.ParentProjectID)
		assert.InDelta(t, before.Position, after.Position, 0)
		assert.False(t, after.IsArchived)
		s = db.NewSession()
		defer s.Close()
		read := &models.Project{ID: 36}
		require.NoError(t, read.ReadOne(s, &testuser15))
		assert.True(t, read.IsFavorite, "the project is no longer a favorite")
	})

	t.Run("a refused property keeps the color from being applied", func(t *testing.T) {
		e := setupTestEnv(t)
		body := `<A:propertyupdate xmlns:A="DAV:" xmlns:D="http://apple.com/ns/ical/"><A:set><A:prop>` +
			`<D:calendar-color>#007AFF</D:calendar-color>` +
			`<D:calendar-order>3</D:calendar-order>` +
			`<A:displayname>x</A:displayname>` +
			`</A:prop></A:set></A:propertyupdate>`

		_, statuses := proppatch(t, e, "/dav/projects/36", body, nil)

		assert.Equal(t, []propStatus{
			{
				name:   calendarColor,
				status: http.StatusFailedDependency,
			},
			{
				name:   calendarOrder,
				status: http.StatusForbidden,
			},
			{
				name:   davName("displayname"),
				status: http.StatusForbidden,
			},
		}, statuses)
		assert.Empty(t, storedProject(t, 36).HexColor)
	})

	t.Run("a color the user may not set is refused next to another refusal", func(t *testing.T) {
		e := setupTestEnv(t)
		body := `<A:propertyupdate xmlns:A="DAV:" xmlns:D="http://apple.com/ns/ical/"><A:set><A:prop>` +
			`<D:calendar-order>3</D:calendar-order>` +
			`<D:calendar-color>#007AFF</D:calendar-color>` +
			`</A:prop></A:set></A:propertyupdate>`

		_, statuses := proppatch(t, e, "/dav/projects/9", body, asUser1)

		assert.Equal(t, []propStatus{
			{
				name:   calendarOrder,
				status: http.StatusForbidden,
			},
			{
				name:   calendarColor,
				status: http.StatusForbidden,
			},
		}, statuses)
	})

	t.Run("a guest with write access may not set the color", func(t *testing.T) {
		e := setupTestEnv(t)
		asGuest := map[string]string{"Authorization": basicAuthHeader("guest_accepted", fixturePassword)}

		_, statuses := proppatch(t, e, "/dav/projects/41", proppatchIOSColor, asGuest)

		assert.Equal(t, colorIs(http.StatusForbidden), statuses)
		assert.Empty(t, storedProject(t, 41).HexColor)
	})

	t.Run("pseudo calendars have no color to set", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilter(t, &testuser15, "done = false")

		for _, path := range []string{
			filter,
			"/dav/projects/-1",
		} {
			_, statuses := proppatch(t, e, path, proppatchIOSColor, nil)
			assert.Equal(t, colorIs(http.StatusForbidden), statuses, path)
		}
	})

	t.Run("a task has no property to set", func(t *testing.T) {
		e := setupTestEnv(t)

		href, statuses := proppatch(t, e, taskHref, proppatchIOSColor, nil)

		assert.Equal(t, taskHref, href)
		assert.Equal(t, colorIs(http.StatusForbidden), statuses)
		assert.Empty(t, storedProject(t, 36).HexColor)
	})
}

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
		assert.Equal(t, http.StatusRequestEntityTooLarge, caldavRequest(t, e, "PROPPATCH", path, tooManyProperties, nil).Code, path)
		assert.Equal(t, http.StatusBadRequest, caldavRequest(t, e, "PROPPATCH", path, overlongNamespace, nil).Code, path)
	}
	assert.Equal(t, http.StatusBadRequest, caldavRequest(t, e, "PROPPATCH", taskHref, "not xml", nil).Code)
	assert.Equal(t, http.StatusRequestEntityTooLarge, caldavRequest(t, e, "PROPPATCH", taskHref, strings.Repeat(" ", 65*1024), nil).Code)
}

func TestPropPatchTarget(t *testing.T) {
	e := setupTestEnv(t)

	t.Run("answers under the canonical href", func(t *testing.T) {
		const href = "/dav/projects/36/pp%20a%26b.ics"
		require.Equal(t, http.StatusCreated, caldavPUT(t, e, href, NewVTodo("pp a&b", "Reserved").Build()).Code)

		for path, want := range map[string]string{
			"/dav/projects/36/%70p%20a%26b.ics": href,
			"/dav/projects/36/pp%20a&b.ics":     href,
			"/dav/projects/36/":                 "/dav/projects/36",
		} {
			got, statuses := proppatch(t, e, path, proppatchDisplayName, nil)
			assert.Equal(t, want, got, "PROPPATCH %s", path)
			assert.Equal(t, []propStatus{{
				name:   davName("displayname"),
				status: http.StatusForbidden,
			}}, statuses, "PROPPATCH %s", path)
		}
	})

	t.Run("a task that is not in the collection is missing", func(t *testing.T) {
		rec := caldavRequest(t, e, "PROPPATCH", "/dav/projects/38/uid-caldav-test.ics", proppatchDisplayName, nil)
		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestPropfindCalendarColor(t *testing.T) {
	const body = `<D:propfind xmlns:D="DAV:"><D:prop><I:calendar-color xmlns:I="http://apple.com/ns/ical/"/></D:prop></D:propfind>`

	t.Run("iOS reads back the color it set, in the calendar and in the home set", func(t *testing.T) {
		e := setupTestEnv(t)
		proppatch(t, e, "/dav/projects/36", proppatchIOSColor, nil)

		rec := caldavPROPFIND(t, e, "/dav/projects/36", "0", body)
		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		assertDAVResponses(t, rec, []expectedDAVResponse{{
			href: "/dav/projects/36",
			ok:   map[xml.Name]string{calendarColor: "#007AFFFF"},
		}})

		rec = caldavPROPFIND(t, e, "/dav/projects/", "1", body)
		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		found := false
		for _, r := range parseDAVResponses(t, rec) {
			if r.Href == "/dav/projects/36" {
				found = true
				assert.Equal(t, "#007AFFFF", r.Propstats[http.StatusOK][calendarColor].Text)
			}
		}
		assert.True(t, found, "Body:\n%s", rec.Body.String())
	})
}
