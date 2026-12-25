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
	"maps"
	"net/http"
	"slices"
	"strings"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
)

const (
	// A multiget names every task it wants, so it is the largest body a client sends.
	maxReportBodySize = 1 << 20
	maxMultigetHrefs  = 5000
	maxReportElements = 2 * maxMultigetHrefs
	maxReportDepth    = 16
)

var errUnsupportedReport = preconditionError{
	precondition: davName("supported-report"),
	reason:       "unsupported report",
}

type reportRequest interface{ isReportRequest() }

type multigetRequest struct {
	props propfindRequest
	// Without duplicates, in request order.
	hrefs []string
}

type calendarQueryRequest struct {
	props  propfindRequest
	filter calendarFilter
}

type syncCollectionRequest struct {
	props propfindRequest
	token string
}

func (multigetRequest) isReportRequest()       {}
func (calendarQueryRequest) isReportRequest()  {}
func (syncCollectionRequest) isReportRequest() {}

// reportBody holds what any REPORT may carry; the root decides which parts count.
type reportBody struct {
	XMLName xml.Name
	Hrefs   []string        `xml:"DAV: href"`
	Token   string          `xml:"DAV: sync-token"`
	Filters []filterElement `xml:"urn:ietf:params:xml:ns:caldav filter"`
	Parts   []propfindPart  `xml:",any"`
}

func parseReport(body string) (reportRequest, error) {
	var doc reportBody
	found, err := decodeXMLBody(body, &doc, xmlLimits{elements: maxReportElements, depth: maxReportDepth})
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: empty body", errMalformedBody)
	}
	props, err := requestedProps(doc.Parts)
	if err != nil {
		return nil, err
	}
	hrefs, err := uniqueHrefs(doc.Hrefs)
	if err != nil {
		return nil, err
	}
	filter, err := singleFilter(doc.Filters)
	if err != nil {
		return nil, err
	}

	switch doc.XMLName {
	case calDAVName("calendar-multiget"):
		return multigetRequest{
			props: props,
			hrefs: hrefs,
		}, nil
	case calDAVName("calendar-query"):
		if filter == nil {
			return nil, fmt.Errorf("%w: calendar-query without a filter", errMalformedBody)
		}
		parsed, err := parseFilter(filter)
		if err != nil {
			return nil, err
		}
		return calendarQueryRequest{
			props:  props,
			filter: parsed,
		}, nil
	case davName("sync-collection"):
		return syncCollectionRequest{
			props: props,
			token: strings.TrimSpace(doc.Token),
		}, nil
	}
	return nil, errUnsupportedReport
}

func uniqueHrefs(raw []string) ([]string, error) {
	var hrefs []string
	seen := map[string]bool{}
	for _, href := range raw {
		href = strings.TrimSpace(href)
		if seen[href] {
			continue
		}
		if len(hrefs) == maxMultigetHrefs {
			return nil, fmt.Errorf("%w: more than %d hrefs", errBodyTooLarge, maxMultigetHrefs)
		}
		seen[href] = true
		hrefs = append(hrefs, href)
	}
	return hrefs, nil
}

// The element limit counts a second filter's start, which is rejected anyway.
func singleFilter(filters []filterElement) (*filterElement, error) {
	if len(filters) == 0 {
		return nil, nil
	}
	n := filters[0].count()
	if len(filters) > 1 {
		n++
	}
	if n > maxFilterElements {
		return nil, fmt.Errorf("%w: more than %d filter elements", errBodyTooLarge, maxFilterElements)
	}
	if len(filters) > 1 {
		return nil, invalidFilter("more than one filter")
	}
	return &filters[0], nil
}

func reportCollection(c *echo.Context, u *user.User, t collectionTarget) error {
	body, err := readBody(c, u, t, maxReportBodySize)
	if err != nil {
		return err
	}
	ctx := newPropContext(c, u)
	ms, err := reportOnCalendar(ctx, u, t.calendar, string(body))
	if err != nil {
		return err
	}
	return writePropMultistatus(c, ctx, ms)
}

func reportTask(c *echo.Context, u *user.User, t taskTarget) error {
	object, body, err := readObjectBody(c, u, t, maxReportBodySize)
	if err != nil {
		return err
	}
	ctx := newPropContext(c, u)
	ms, err := reportOnObject(ctx, object, string(body))
	if err != nil {
		return err
	}
	return writePropMultistatus(c, ctx, ms)
}

func reportOnCalendar(ctx propContext, u *user.User, calendar caldavpkg.Calendar, body string) (multistatus, error) {
	req, err := parseReport(body)
	if err != nil {
		return multistatus{}, err
	}
	switch req := req.(type) {
	case multigetRequest:
		return answerMultiget(ctx, u, calendar, req)
	case calendarQueryRequest:
		return answerCalendarQuery(ctx, u, calendar, req)
	case syncCollectionRequest:
		return answerSyncCollection(ctx, u, calendar, req)
	}
	return multistatus{}, fmt.Errorf("unhandled caldav report %T", req)
}

func reportOnObject(ctx propContext, object *taskResource, body string) (multistatus, error) {
	req, err := parseReport(body)
	if err != nil {
		return multistatus{}, err
	}
	var props propfindRequest
	switch req := req.(type) {
	case multigetRequest:
		props = req.props
	case calendarQueryRequest:
		props = req.props
	default:
		return multistatus{}, errUnsupportedReport
	}
	return multistatus{responses: []msResponse{object.dav().answer(ctx, props)}}, nil
}

func answerMultiget(ctx propContext, u *user.User, calendar caldavpkg.Calendar, req multigetRequest) (multistatus, error) {
	owner, err := caldavpkg.GetOwner(calendar, u)
	if err != nil {
		return multistatus{}, err
	}

	projectID := calendar.Project().ID
	uids := make(map[string]string, len(req.hrefs))
	for _, href := range req.hrefs {
		if uid, isMember := memberUID(projectID, href); isMember {
			uids[href] = uid
		}
	}
	byUID := make(map[string]*taskResource, len(uids))
	if len(uids) > 0 {
		tasks, err := caldavpkg.GetObjects(calendar, u, slices.Collect(maps.Values(uids)))
		if err != nil {
			return multistatus{}, err
		}
		for _, r := range memberResources(projectID, owner, tasks) {
			byUID[r.task.UID] = r
		}
	}

	responses := make([]msResponse, 0, len(req.hrefs))
	answered := make(map[string]bool, len(byUID))
	for _, href := range req.hrefs {
		uid, isMember := uids[href]
		resource, isFound := byUID[uid]
		if !isMember || !isFound {
			responses = append(responses, statusResponse{
				href:   href,
				status: http.StatusNotFound,
			})
			continue
		}
		// Differently spelled hrefs can name the same task.
		if answered[uid] {
			continue
		}
		answered[uid] = true
		// Under the href the client asked for, which need not be our spelling of it.
		object := resource.dav()
		object.href = href
		responses = append(responses, object.answer(ctx, req.props))
	}
	return multistatus{responses: responses}, nil
}

func answerCalendarQuery(ctx propContext, u *user.User, calendar caldavpkg.Calendar, req calendarQueryRequest) (multistatus, error) {
	owner, err := caldavpkg.GetOwner(calendar, u)
	if err != nil {
		return multistatus{}, err
	}
	tasks, err := caldavpkg.ListObjects(calendar, u)
	if err != nil {
		return multistatus{}, err
	}

	var responses []msResponse
	for _, resource := range memberResources(calendar.Project().ID, owner, tasks) {
		if req.filter.matches(resource) {
			responses = append(responses, resource.dav().answer(ctx, req.props))
		}
	}
	return multistatus{responses: responses}, nil
}
