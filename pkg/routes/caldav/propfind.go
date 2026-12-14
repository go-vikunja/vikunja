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
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"golang.org/x/text/encoding/ianaindex"
)

const (
	maxPropfindProperties = 200
	// Requested properties are echoed back, so their names are capped.
	maxPropNamespaceBytes = 256
)

type propfindRequest interface{ isPropfindRequest() }

// Without duplicates.
type propRequest struct{ names []xml.Name }

// allPropRequest is <allprop/> or an empty body; include names properties allprop leaves out.
type allPropRequest struct{ include []xml.Name }

type propNameRequest struct{}

func (propRequest) isPropfindRequest()     {}
func (allPropRequest) isPropfindRequest()  {}
func (propNameRequest) isPropfindRequest() {}

// propfindPart is a top-level element with its children; <prop> and <include>
// share one limit and one dedupe, so their order is kept.
type propfindPart struct {
	XMLName xml.Name
	Props   []struct{ XMLName xml.Name } `xml:",any"`
}

type propfindBody struct {
	XMLName xml.Name       `xml:"DAV: propfind"`
	Parts   []propfindPart `xml:",any"`
}

func parsePropfind(body string) (propfindRequest, error) {
	var doc propfindBody
	found, err := decodeXMLBody(body, &doc, xmlLimits{})
	if err != nil {
		return nil, err
	}
	if !found {
		return allPropRequest{}, nil
	}
	return requestedProps(doc.Parts)
}

func requestedProps(parts []propfindPart) (propfindRequest, error) {
	var named, include []xml.Name
	var sawProp, sawPropName bool
	seen := map[xml.Name]bool{}
	for _, part := range parts {
		if part.XMLName.Space != nsDAV {
			continue
		}
		list := &include
		switch part.XMLName.Local {
		case "propname":
			sawPropName = true
			continue
		case "prop":
			sawProp = true
			list = &named
		case "include":
		default:
			continue
		}
		for _, p := range part.Props {
			name := p.XMLName
			if len(name.Space) > maxPropNamespaceBytes {
				return nil, fmt.Errorf("%w: namespace of <%s> too long", errMalformedBody, name.Local)
			}
			if seen[name] {
				continue
			}
			if len(seen) == maxPropfindProperties {
				return nil, fmt.Errorf("%w: more than %d properties", errBodyTooLarge, maxPropfindProperties)
			}
			seen[name] = true
			*list = append(*list, name)
		}
	}
	switch {
	case sawProp:
		return propRequest{names: named}, nil
	case sawPropName:
		return propNameRequest{}, nil
	}
	return allPropRequest{include: include}, nil
}

// xmlLimits bounds the elements after the root and their nesting; zero is unbounded.
// textBeforeRoot tolerates character data before the root element.
type xmlLimits struct {
	elements, depth int
	textBeforeRoot  bool
}

// decodeXMLBody unmarshals the root element of body into v. It reports false
// for a body without a root element.
func decodeXMLBody(body string, v any, limits xmlLimits) (bool, error) {
	raw := xml.NewDecoder(strings.NewReader(body))
	raw.CharsetReader = asciiCompatibleReader
	d := xml.NewTokenDecoder(&bodyTokens{raw: raw, limits: limits})
	err := d.Decode(v)
	if errors.Is(err, io.EOF) {
		return false, nil
	}
	if errors.Is(err, errBodyTooLarge) {
		return false, err
	}
	if err != nil {
		return false, fmt.Errorf("%w: %w", errMalformedBody, err)
	}
	return true, nil
}

var asciiBytes = func() []byte {
	b := make([]byte, 0x80)
	for i := range b {
		b[i] = byte(i)
	}
	return b
}()

// The declaration was read as ASCII, so only encodings that read ASCII bytes as themselves can be right.
func asciiCompatibleReader(label string, input io.Reader) (io.Reader, error) {
	enc, err := ianaindex.IANA.Encoding(label)
	if err != nil || enc == nil {
		return nil, fmt.Errorf("unsupported encoding %q", label)
	}
	decoded, err := enc.NewDecoder().Bytes(asciiBytes)
	if err != nil || !bytes.Equal(decoded, asciiBytes) {
		return nil, fmt.Errorf("encoding %q is not ASCII-compatible", label)
	}
	return enc.NewDecoder().Reader(input), nil
}

// bodyTokens feeds the decoder raw tokens (it matches and translates them itself).
type bodyTokens struct {
	raw      *xml.Decoder
	limits   xmlLimits
	depth    int
	elements int
}

func (b *bodyTokens) Token() (xml.Token, error) {
	tok, err := b.raw.RawToken()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case xml.StartElement:
		if b.depth > 0 {
			b.elements++
			if b.limits.elements > 0 && b.elements > b.limits.elements {
				return nil, fmt.Errorf("%w: more than %d elements", errBodyTooLarge, b.limits.elements)
			}
			if b.limits.depth > 0 && b.depth >= b.limits.depth {
				return nil, fmt.Errorf("%w: nested deeper than %d elements", errBodyTooLarge, b.limits.depth)
			}
		}
		b.depth++
	case xml.EndElement:
		b.depth--
	case xml.CharData:
		if b.depth == 0 && !b.limits.textBeforeRoot && len(bytes.TrimSpace(t)) > 0 {
			return nil, errors.New("text outside the root element")
		}
	}
	return tok, nil
}

func readPropfind(c *echo.Context, u *user.User, t target) (propfindRequest, error) {
	body, err := readBody(c, u, t, maxPropRequestBodySize)
	if err != nil {
		return nil, err
	}
	return parsePropfind(string(body))
}

// Depth: infinity is answered like 0 instead of walking every calendar.
func isDepthOne(c *echo.Context) bool {
	return c.Request().Header.Get("Depth") == "1"
}

func propfindEntry(c *echo.Context, u *user.User, t entryTarget) error {
	req, err := readPropfind(c, u, t)
	if err != nil {
		return err
	}
	return writePropfind(c, u, req, []davResource{entryResource(DavBasePath + "/")})
}

func propfindPrincipal(c *echo.Context, u *user.User, t principalTarget) error {
	req, err := readPropfind(c, u, t)
	if err != nil {
		return err
	}
	return writePropfind(c, u, req, []davResource{principalResource(t.href)})
}

func propfindHomeSet(c *echo.Context, u *user.User, t homeSetTarget) error {
	req, err := readPropfind(c, u, t)
	if err != nil {
		return err
	}
	resources := []davResource{homeSetResource(ProjectBasePath)}
	if isDepthOne(c) {
		calendars, err := caldavpkg.ListCalendars(u)
		if err != nil {
			return err
		}
		for _, info := range calendars {
			access, err := accessIfRequested(req, info.Calendar, u)
			if err != nil {
				return err
			}
			resources = append(resources, newCollectionResource(info, access).dav())
		}
	}
	return writePropfind(c, u, req, resources)
}

func propfindCollection(c *echo.Context, u *user.User, t collectionTarget) error {
	req, err := readPropfind(c, u, t)
	if err != nil {
		return err
	}
	info, err := caldavpkg.GetCalendar(t.calendar, u)
	if err != nil {
		return err
	}
	access, err := accessIfRequested(req, t.calendar, u)
	if err != nil {
		return err
	}
	resources := []davResource{newCollectionResource(info, access).dav()}
	if isDepthOne(c) {
		tasks, err := caldavpkg.ListObjects(t.calendar, u)
		if err != nil {
			return err
		}
		for _, r := range memberResources(t.calendar.Project().ID, info.Owner, tasks) {
			resources = append(resources, r.dav())
		}
	}
	return writePropfind(c, u, req, resources)
}

func accessIfRequested(req propfindRequest, calendar caldavpkg.Calendar, u *user.User) (*caldavpkg.Access, error) {
	var requested bool
	switch req := req.(type) {
	case propRequest:
		requested = slices.Contains(req.names, propPrivilegeSet)
	case allPropRequest:
		requested = slices.Contains(req.include, propPrivilegeSet)
	}
	if !requested {
		return nil, nil
	}
	access, err := caldavpkg.GetAccess(calendar, u)
	if err != nil {
		return nil, err
	}
	return &access, nil
}

func propfindTask(c *echo.Context, u *user.User, t taskTarget) error {
	object, body, err := readObjectBody(c, u, t, maxPropRequestBodySize)
	if err != nil {
		return err
	}
	req, err := parsePropfind(string(body))
	if err != nil {
		return err
	}
	return writePropfind(c, u, req, []davResource{object.dav()})
}

func writePropfind(c *echo.Context, u *user.User, req propfindRequest, resources []davResource) error {
	ctx := newPropContext(c, u)
	ms := multistatus{responses: make([]msResponse, len(resources))}
	for i, r := range resources {
		ms.responses[i] = r.answer(ctx, req)
	}
	return writePropMultistatus(c, ctx, ms)
}

func newPropContext(c *echo.Context, u *user.User) propContext {
	return propContext{
		principal: principalPathForUser(u.Username),
		minimal:   prefersMinimal(c.Request().Header),
	}
}

func writePropMultistatus(c *echo.Context, ctx propContext, ms multistatus) error {
	if ctx.minimal {
		c.Response().Header().Set("Preference-Applied", "return=minimal")
	}
	return writeMultistatus(c, ms)
}

// RFC 7240 §2: Prefer is a comma-separated list, possibly over several header lines.
func prefersMinimal(h http.Header) bool {
	for _, line := range h.Values("Prefer") {
		for _, pref := range strings.Split(line, ",") {
			pref, _, _ = strings.Cut(pref, ";")
			name, value, _ := strings.Cut(pref, "=")
			if strings.EqualFold(strings.TrimSpace(name), "return") &&
				strings.EqualFold(strings.Trim(strings.TrimSpace(value), `"`), "minimal") {
				return true
			}
		}
	}
	return false
}

func objectResource(u *user.User, t taskTarget) (*taskResource, error) {
	calendar := t.collection.calendar
	owner, err := caldavpkg.GetOwner(calendar, u)
	if err != nil {
		return nil, err
	}
	task, err := caldavpkg.GetObject(calendar, u, t.uid)
	if err != nil {
		return nil, err
	}
	return &taskResource{
		href:  taskURL(calendar.Project().ID, task),
		task:  task,
		owner: owner,
	}, nil
}
