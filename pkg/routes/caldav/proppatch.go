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
	"io"
	"net/http"

	caldavpkg "code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
)

const maxPropPatchProperties = 100

type propPatchInstruction struct {
	name   xml.Name
	remove bool
	value  string
}

// propPatchGroup is a <set> or <remove>; only its <prop> children count.
type propPatchGroup struct {
	XMLName xml.Name
	Props   []struct {
		Props []struct {
			XMLName xml.Name
			Value   string `xml:",chardata"`
		} `xml:",any"`
	} `xml:"prop"`
}

// The root's namespace is not checked.
type propPatchBody struct {
	XMLName xml.Name         `xml:"propertyupdate"`
	Groups  []propPatchGroup `xml:",any"`
}

// The last instruction per property wins; names are capped because they are echoed back.
func parsePropertyUpdate(body string) ([]*propPatchInstruction, error) {
	var doc propPatchBody
	found, err := decodeXMLBody(body, &doc, xmlLimits{textBeforeRoot: true})
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("%w: %w", errMalformedBody, io.EOF)
	}
	seen := map[xml.Name]*propPatchInstruction{}
	var instructions []*propPatchInstruction
	for _, g := range doc.Groups {
		if g.XMLName.Local != "set" && g.XMLName.Local != "remove" {
			continue
		}
		for _, prop := range g.Props {
			for _, p := range prop.Props {
				if len(p.XMLName.Space) > maxPropNamespaceBytes {
					return nil, fmt.Errorf("%w: namespace of <%s> too long", errMalformedBody, p.XMLName.Local)
				}
				in := seen[p.XMLName]
				if in == nil {
					if len(instructions) == maxPropPatchProperties {
						return nil, fmt.Errorf("%w: more than %d properties", errBodyTooLarge, maxPropPatchProperties)
					}
					in = &propPatchInstruction{name: p.XMLName}
					seen[p.XMLName] = in
					instructions = append(instructions, in)
				}
				in.remove = g.XMLName.Local == "remove"
				in.value = p.Value
			}
		}
	}
	return instructions, nil
}

type propPatchResult struct {
	name   xml.Name
	status int
}

// Only a project's calendar-color is settable; anything else gets sabre/dav's 403 "polite refusal", as clients abort on a 501.
func propPatchCollection(c *echo.Context, u *user.User, t collectionTarget) error {
	body, err := readBody(c, u, t, maxPropRequestBodySize)
	if err != nil {
		return err
	}
	instructions, err := parsePropertyUpdate(string(body))
	if err != nil {
		return err
	}

	results := refuseAll(instructions)
	var color *string
	for i, in := range instructions {
		if in.name != propCalendarColor {
			continue
		}
		hex, ok := "", true
		if !in.remove {
			hex, ok = caldavpkg.ParseAppleColor(in.value)
		}
		if ok {
			color = &hex
			results[i].status = http.StatusOK
		}
	}

	if color != nil {
		can, err := caldavpkg.CanSetColor(t.calendar, u)
		if err != nil {
			return err
		}
		if !can {
			setStatus(results, http.StatusOK, http.StatusForbidden)
		}
	}

	refused := false
	for _, r := range results {
		refused = refused || r.status != http.StatusOK
	}
	switch {
	case refused:
		// RFC 4918 §9.2: all or nothing.
		setStatus(results, http.StatusOK, http.StatusFailedDependency)
	case color != nil:
		if err := caldavpkg.SetCalendarColor(c.Request().Context(), t.calendar, u, *color); err != nil {
			return err
		}
	}
	return writePropPatchResponse(c, collectionHref(t.calendar.Project().ID), results)
}

func propPatchTask(c *echo.Context, u *user.User, t taskTarget) error {
	object, body, err := readObjectBody(c, u, t, maxPropRequestBodySize)
	if err != nil {
		return err
	}
	instructions, err := parsePropertyUpdate(string(body))
	if err != nil {
		return err
	}
	return writePropPatchResponse(c, object.href, refuseAll(instructions))
}

func refuseAll(instructions []*propPatchInstruction) []propPatchResult {
	results := make([]propPatchResult, len(instructions))
	for i, in := range instructions {
		results[i] = propPatchResult{
			name:   in.name,
			status: http.StatusForbidden,
		}
	}
	return results
}

func setStatus(results []propPatchResult, from, to int) {
	for i := range results {
		if results[i].status == from {
			results[i].status = to
		}
	}
}

func writePropPatchResponse(c *echo.Context, href string, results []propPatchResult) error {
	r := propstatResponse{
		href:      href,
		propstats: make([]propstat, len(results)),
	}
	for i, res := range results {
		r.propstats[i] = propstat{
			status: res.status,
			props:  []prop{{name: res.name}},
		}
	}
	return writeMultistatus(c, multistatus{responses: []msResponse{r}})
}
