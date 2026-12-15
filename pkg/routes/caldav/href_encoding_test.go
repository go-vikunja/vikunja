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

// Client-chosen task UIDs end up in CalDAV hrefs, so they must not be able to
// forge a path or inject XML markup - and the server must still resolve every
// href it hands out, whichever way the router decoded the request.

import (
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Project 36 in the fixtures belongs to caldavFilterUser and holds the caldav tasks.
const caldavHrefProjectID = 36

// A UID that tries both path forgery and XML injection at once.
const hostileUID = `evil/../../../projects/5/pwned<x>&y`

const propfindGetetag = `<?xml version="1.0"?><D:propfind xmlns:D="DAV:"><D:prop><D:getetag/></D:prop></D:propfind>`

func insertTaskWithUID(t *testing.T, uid string, index int64) {
	t.Helper()

	s := db.NewSession()
	defer s.Close()

	task := &models.Task{
		Title:       "Task with uid " + uid,
		UID:         uid,
		ProjectID:   caldavHrefProjectID,
		Index:       index,
		CreatedByID: caldavFilterUser.ID,
	}
	_, err := s.Insert(task)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
}

// Production builds its echo with UnescapePathParamValues (pkg/routes/routes.go).
func newTaskRouter() *echo.Echo {
	e := echo.NewWithConfig(echo.Config{
		Router: echo.NewRouter(echo.RouterConfig{UnescapePathParamValues: true}),
	})
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set("userBasicAuth", caldavFilterUser)
			return next(c)
		}
	})
	e.GET("/dav/projects/:project/:task", taskGet)
	e.Add("PROPFIND", "/dav/projects/:project/:task", taskPropfind)
	return e
}

func serve(e *echo.Echo, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

var uidRoundTripCases = []struct {
	name string
	uid  string
	href string
	// A second task whose uid a double-decode of uid resolves to.
	decoyUID string
}{
	{
		name: "uuid",
		uid:  "550e8400-e29b-41d4-a716-446655440000",
		href: "/dav/projects/36/550e8400-e29b-41d4-a716-446655440000.ics",
	},
	// RFC 5545 recommends the addr-spec form, so encoding it would resync every client.
	{
		name: "addr-spec",
		uid:  "task-1@host.example",
		href: "/dav/projects/36/task-1@host.example.ics",
	},
	{
		name: "literal percent",
		uid:  "50%off-sale",
		href: "/dav/projects/36/50%25off-sale.ics",
	},
	{
		name:     "percent escape lookalike",
		uid:      "a%41b",
		href:     "/dav/projects/36/a%2541b.ics",
		decoyUID: "aAb",
	},
	{
		name: "space",
		uid:  "sale 2026 spring",
		href: "/dav/projects/36/sale%202026%20spring.ics",
	},
	{
		name: "utf-8",
		uid:  "täsk-Ω",
		href: "/dav/projects/36/t%C3%A4sk-%CE%A9.ics",
	},
	{
		name: "path forgery and xml injection",
		uid:  hostileUID,
		href: `/dav/projects/36/evil%2F..%2F..%2F..%2Fprojects%2F5%2Fpwned%3Cx%3E%26y.ics`,
	},
}

func TestTaskUIDHrefRoundTrip(t *testing.T) {
	for _, tc := range uidRoundTripCases {
		t.Run(tc.name, func(t *testing.T) {
			href := taskURL(caldavHrefProjectID, &models.Task{UID: tc.uid})
			require.Equal(t, tc.href, href)

			setup := func(t *testing.T) {
				db.LoadAndAssertFixtures(t)
				insertTaskWithUID(t, tc.uid, 98)
				if tc.decoyUID != "" {
					insertTaskWithUID(t, tc.decoyUID, 99)
				}
			}

			t.Run("multiget resolves the href", func(t *testing.T) {
				setup(t)

				responses := multigetResponses(t, href)
				require.Len(t, responses, 1)
				assert.Equal(t, href, responses[0].Href)
				assert.Contains(t, responses[0].CalendarData, "UID:"+tc.uid, "the server must resolve the href it emitted")
			})

			t.Run("GET and PROPFIND resolve the href", func(t *testing.T) {
				setup(t)
				e := newTaskRouter()

				rec := serve(e, httptest.NewRequest(http.MethodGet, href, nil))
				require.Equal(t, http.StatusOK, rec.Code)
				assert.Contains(t, rec.Body.String(), "UID:"+tc.uid)
				if tc.decoyUID != "" {
					assert.NotContains(t, rec.Body.String(), "UID:"+tc.decoyUID, "the uid must not be decoded twice")
				}

				req := httptest.NewRequest("PROPFIND", href, strings.NewReader(propfindGetetag))
				req.Header.Set("Depth", "0")
				rec = serve(e, req)
				require.Equal(t, http.StatusMultiStatus, rec.Code)

				// An href echoed from the decoded request path would be forged or unescaped.
				var multistatus struct {
					Responses []struct {
						Href string `xml:"href"`
					} `xml:"response"`
				}
				require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &multistatus))
				require.Len(t, multistatus.Responses, 1)
				assert.Equal(t, href, multistatus.Responses[0].Href)
			})
		})
	}
}

type multigetResponse struct {
	Href         string `xml:"href"`
	Status       string `xml:"status"`
	CalendarData string `xml:"propstat>prop>calendar-data"`
}

func multigetResponses(t *testing.T, hrefs ...string) []multigetResponse {
	t.Helper()
	rec, err := callCaldavHandler(t, collectionReport, caldavFilterUser, "REPORT", projectPath(caldavHrefProjectID),
		multiget([]string{`<C:calendar-data/>`}, hrefs...), projectParams(caldavHrefProjectID))
	requireHTTPStatus(t, http.StatusMultiStatus, rec, err)
	var ms struct {
		Responses []multigetResponse `xml:"response"`
	}
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &ms))
	return ms.Responses
}

func TestMultigetAnswersAliasedHrefsOnce(t *testing.T) {
	db.LoadAndAssertFixtures(t)

	responses := multigetResponses(t,
		"/dav/projects/36/uid-caldav-test.ics",
		"/dav/projects/36/uid%2Dcaldav-test.ics",
		"/dav/projects/36/uid-caldav%2Dtest.ics")
	require.Len(t, responses, 1)
	assert.Equal(t, "/dav/projects/36/uid-caldav-test.ics", responses[0].Href)
	assert.Contains(t, responses[0].CalendarData, "UID:uid-caldav-test")
}

func TestMultigetMalformedEscape(t *testing.T) {
	db.LoadAndAssertFixtures(t)

	insertTaskWithUID(t, "uid-caldav-%zz", 98)

	responses := multigetResponses(t, "/dav/projects/36/uid-caldav-%zz.ics")
	require.Len(t, responses, 1)
	assert.Equal(t, "HTTP/1.1 404 Not Found", responses[0].Status, "an href that is not valid percent-encoding is not an href we emitted")
}

func TestMemberUIDRefusesUIDsNoDatabaseCanMatch(t *testing.T) {
	for _, href := range []string{
		"/dav/projects/36/a%00b.ics",
		"/dav/projects/36/a%FFb.ics",
	} {
		_, isMember := memberUID(36, href)
		assert.False(t, isMember, href)
	}
}
