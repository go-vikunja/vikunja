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
	"time"

	caldavpkg "code.vikunja.io/api/pkg/caldav"

	ics "github.com/arran4/golang-ical"
)

const (
	maxFilterElements = 200
	// RFC 4791 §9.9: time-range bounds are UTC date-times.
	timeRangeFormat = "20060102T150405Z"
)

func invalidFilter(format string, args ...any) error {
	return preconditionError{
		precondition: calDAVName("valid-filter"),
		reason:       fmt.Sprintf(format, args...),
	}
}

func unsupportedFilter(format string, args ...any) error {
	return preconditionError{
		precondition: calDAVName("supported-filter"),
		reason:       fmt.Sprintf(format, args...),
	}
}

// calendarFilter is the part of RFC 4791 §9.7 that VTODO clients send.
type calendarFilter struct {
	// All must match; without any every task does.
	todos []todoFilter
	// Set by a comp-filter asking for a component no object holds, e.g. VEVENT.
	matchesNothing bool
}

type todoFilter struct {
	timeRange *timeRange
	props     []propFilter
}

// propFilter matches if a value passes the text-match or, with is-not-defined, if there is none.
type propFilter struct {
	name       string
	notDefined bool
	text       *textMatch
}

type textMatch struct {
	// Folded once here when foldCase, rather than per candidate.
	value    string
	foldCase bool
	negate   bool
}

// [start, end); a missing bound is the earliest or latest time.
type timeRange struct {
	start time.Time
	end   time.Time
}

type filterElement struct {
	XMLName  xml.Name
	Attrs    []xml.Attr      `xml:",any,attr"`
	Text     string          `xml:",chardata"`
	Children []filterElement `xml:",any"`
}

func (e *filterElement) attr(local string) (string, bool) {
	for _, a := range e.Attrs {
		if a.Name.Space == "" && a.Name.Local == local {
			return a.Value, true
		}
	}
	return "", false
}

func (e *filterElement) count() int {
	n := 1
	for i := range e.Children {
		n += e.Children[i].count()
	}
	return n
}

func (e *filterElement) String() string {
	name, _ := e.attr("name")
	return fmt.Sprintf("<%s name=%q>", e.XMLName.Local, name)
}

// Elements in other namespaces are extensions and ignored (RFC 4918 §17).
func (e *filterElement) calDAVChildren() []*filterElement {
	var children []*filterElement
	for i, child := range e.Children {
		if child.XMLName.Space == nsCalDAV {
			children = append(children, &e.Children[i])
		}
	}
	return children
}

func (e *filterElement) hasChild(local string) bool {
	for _, child := range e.calDAVChildren() {
		if child.XMLName.Local == local {
			return true
		}
	}
	return false
}

func (e *filterElement) isCompFilter(component string) bool {
	name, _ := e.attr("name")
	return e.XMLName.Local == "comp-filter" && strings.EqualFold(name, component)
}

func parseFilter(el *filterElement) (calendarFilter, error) {
	var filter calendarFilter
	for _, calendar := range el.calDAVChildren() {
		if !calendar.isCompFilter("VCALENDAR") {
			return calendarFilter{}, unsupportedFilter("%s in the filter", calendar)
		}
		for _, comp := range calendar.calDAVChildren() {
			if comp.XMLName.Local != "comp-filter" {
				return calendarFilter{}, unsupportedFilter("%s in VCALENDAR", comp)
			}
			// RFC 4791 §9.7.1: every object lacks any component but its VTODO.
			if !comp.isCompFilter("VTODO") {
				if !comp.hasChild("is-not-defined") {
					filter.matchesNothing = true
				}
				continue
			}
			if comp.hasChild("is-not-defined") {
				filter.matchesNothing = true
				continue
			}
			todo, err := parseTodoFilter(comp)
			if err != nil {
				return calendarFilter{}, err
			}
			filter.todos = append(filter.todos, todo)
		}
	}
	return filter, nil
}

func parseTodoFilter(el *filterElement) (todoFilter, error) {
	var filter todoFilter
	for _, child := range el.calDAVChildren() {
		switch child.XMLName.Local {
		case "time-range":
			if filter.timeRange != nil {
				return todoFilter{}, invalidFilter("more than one time-range in VTODO")
			}
			tr, err := parseTimeRange(child)
			if err != nil {
				return todoFilter{}, err
			}
			filter.timeRange = &tr
		case "prop-filter":
			prop, err := parsePropFilter(child)
			if err != nil {
				return todoFilter{}, err
			}
			filter.props = append(filter.props, prop)
		default:
			return todoFilter{}, unsupportedFilter("%s in VTODO", child)
		}
	}
	return filter, nil
}

func parsePropFilter(el *filterElement) (propFilter, error) {
	name, _ := el.attr("name")
	filter := propFilter{name: strings.ToUpper(name)}
	for _, child := range el.calDAVChildren() {
		switch child.XMLName.Local {
		case "is-not-defined":
			filter.notDefined = true
		case "text-match":
			if filter.text != nil {
				return propFilter{}, invalidFilter("more than one text-match in prop-filter %s", filter.name)
			}
			text, err := parseTextMatch(child)
			if err != nil {
				return propFilter{}, err
			}
			filter.text = &text
		default:
			return propFilter{}, unsupportedFilter("%s in prop-filter %s", child, filter.name)
		}
	}
	if filter.notDefined && filter.text != nil {
		return propFilter{}, invalidFilter("is-not-defined next to a text-match in prop-filter %s", filter.name)
	}
	return filter, nil
}

func parseTextMatch(el *filterElement) (textMatch, error) {
	negate, _ := el.attr("negate-condition")
	match := textMatch{
		// Pretty-printed bodies indent the text.
		value:    strings.TrimSpace(el.Text),
		foldCase: true,
		negate:   negate == "yes",
	}

	// RFC 4791 §7.5.1: i;ascii-casemap is the default, and these two are required.
	switch collation, _ := el.attr("collation"); collation {
	case "", "i;ascii-casemap":
		match.value = asciiUpper(match.value)
	case "i;octet":
		match.foldCase = false
	default:
		return textMatch{}, preconditionError{
			precondition: calDAVName("supported-collation"),
			reason:       fmt.Sprintf("%q", collation),
		}
	}
	return match, nil
}

var latest = time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC)

func parseTimeRange(el *filterElement) (timeRange, error) {
	tr := timeRange{end: latest}
	var err error
	if start, has := el.attr("start"); has {
		if tr.start, err = time.Parse(timeRangeFormat, start); err != nil {
			return timeRange{}, invalidFilter("time-range start %q", start)
		}
	}
	if end, has := el.attr("end"); has {
		if tr.end, err = time.Parse(timeRangeFormat, end); err != nil {
			return timeRange{}, invalidFilter("time-range end %q", end)
		}
	}
	if !tr.end.After(tr.start) {
		return timeRange{}, invalidFilter("time-range ends before it starts")
	}
	return tr, nil
}

func (m textMatch) matches(q *queryCandidate, prop int) bool {
	v := q.props[prop].Value
	if m.foldCase {
		v = q.foldedValue(prop)
	}
	return strings.Contains(v, m.value) != m.negate
}

// i;ascii-casemap (RFC 4790 §9.2) folds ASCII letters only.
func asciiUpper(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' {
			return r - 'a' + 'A'
		}
		return r
	}, s)
}

func (f calendarFilter) matches(r *taskResource) bool {
	if f.matchesNothing {
		return false
	}
	candidate := &queryCandidate{resource: r}
	for _, todo := range f.todos {
		if !todo.matches(candidate) {
			return false
		}
	}
	return true
}

func (f todoFilter) matches(q *queryCandidate) bool {
	if f.timeRange != nil && !caldavpkg.TaskDates(q.resource.task).Overlaps(f.timeRange.start, f.timeRange.end) {
		return false
	}
	if len(f.props) == 0 {
		return true
	}

	if !q.parseProps() {
		return false
	}
	for _, prop := range f.props {
		if !prop.matches(q) {
			return false
		}
	}
	return true
}

func (f propFilter) matches(q *queryCandidate) bool {
	found := false
	for i, p := range q.props {
		if strings.EqualFold(p.IANAToken, f.name) && (f.text == nil || f.text.matches(q, i)) {
			found = true
			break
		}
	}
	return found != f.notDefined
}

// queryCandidate parses the rendered VTODO only once a prop-filter asks for it.
type queryCandidate struct {
	resource *taskResource
	parsed   bool
	// nil if the rendering does not parse.
	props []ics.BaseProperty
	// By index into props: each value is folded at most once, however many text-matches ask.
	folded map[int]string
}

func (q *queryCandidate) parseProps() bool {
	if !q.parsed {
		q.parsed = true
		q.props = parseTodoProps(q.resource.content())
	}
	return q.props != nil
}

func (q *queryCandidate) foldedValue(prop int) string {
	if v, done := q.folded[prop]; done {
		return v
	}
	if q.folded == nil {
		q.folded = map[int]string{}
	}
	v := asciiUpper(q.props[prop].Value)
	q.folded[prop] = v
	return v
}

func parseTodoProps(rendered string) []ics.BaseProperty {
	cal, err := ics.ParseCalendar(strings.NewReader(rendered))
	if err != nil || len(cal.Todos()) == 0 {
		return nil
	}
	props := []ics.BaseProperty{}
	for _, p := range cal.Todos()[0].Properties {
		props = append(props, p.BaseProperty)
	}
	return props
}
