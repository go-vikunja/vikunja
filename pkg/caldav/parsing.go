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
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/utils"

	ics "github.com/arran4/golang-ical"
)

var cssColorsToHex map[string]string

func init() {
	cssColorsToHex = map[string]string{
		"aliceblue":            "f0f8ff",
		"antiquewhite":         "faebd7",
		"aqua":                 "00ffff",
		"aquamarine":           "7fffd4",
		"azure":                "f0ffff",
		"beige":                "f5f5dc",
		"bisque":               "ffe4c4",
		"black":                "000000",
		"blanchedalmond":       "ffebcd",
		"blue":                 "0000ff",
		"blueviolet":           "8a2be2",
		"brown":                "a52a2a",
		"burlywood":            "deb887",
		"cadetblue":            "5f9ea0",
		"chartreuse":           "7fff00",
		"chocolate":            "d2691e",
		"coral":                "ff7f50",
		"cornflowerblue":       "6495ed",
		"cornsilk":             "fff8dc",
		"crimson":              "dc143c",
		"cyan":                 "00ffff",
		"darkblue":             "00008b",
		"darkcyan":             "008b8b",
		"darkgoldenrod":        "b8860b",
		"darkgray":             "a9a9a9",
		"darkgreen":            "006400",
		"darkgrey":             "a9a9a9",
		"darkkhaki":            "bdb76b",
		"darkmagenta":          "8b008b",
		"darkolivegreen":       "556b2f",
		"darkorange":           "ff8c00",
		"darkorchid":           "9932cc",
		"darkred":              "8b0000",
		"darksalmon":           "e9967a",
		"darkseagreen":         "8fbc8f",
		"darkslateblue":        "483d8b",
		"darkslategray":        "2f4f4f",
		"darkslategrey":        "2f4f4f",
		"darkturquoise":        "00ced1",
		"darkviolet":           "9400d3",
		"deeppink":             "ff1493",
		"deepskyblue":          "00bfff",
		"dimgray":              "696969",
		"dimgrey":              "696969",
		"dodgerblue":           "1e90ff",
		"firebrick":            "b22222",
		"floralwhite":          "fffaf0",
		"forestgreen":          "228b22",
		"fuchsia":              "ff00ff",
		"gainsboro":            "dcdcdc",
		"ghostwhite":           "f8f8ff",
		"gold":                 "ffd700",
		"goldenrod":            "daa520",
		"gray":                 "808080",
		"green":                "008000",
		"greenyellow":          "adff2f",
		"grey":                 "808080",
		"honeydew":             "f0fff0",
		"hotpink":              "ff69b4",
		"indianred":            "cd5c5c",
		"indigo":               "4b0082",
		"ivory":                "fffff0",
		"khaki":                "f0e68c",
		"lavender":             "e6e6fa",
		"lavenderblush":        "fff0f5",
		"lawngreen":            "7cfc00",
		"lemonchiffon":         "fffacd",
		"lightblue":            "add8e6",
		"lightcoral":           "f08080",
		"lightcyan":            "e0ffff",
		"lightgoldenrodyellow": "fafad2",
		"lightgray":            "d3d3d3",
		"lightgreen":           "90ee90",
		"lightgrey":            "d3d3d3",
		"lightpink":            "ffb6c1",
		"lightsalmon":          "ffa07a",
		"lightseagreen":        "20b2aa",
		"lightskyblue":         "87cefa",
		"lightslategray":       "778899",
		"lightslategrey":       "778899",
		"lightsteelblue":       "b0c4de",
		"lightyellow":          "ffffe0",
		"lime":                 "00ff00",
		"limegreen":            "32cd32",
		"linen":                "faf0e6",
		"magenta":              "ff00ff",
		"maroon":               "800000",
		"mediumaquamarine":     "66cdaa",
		"mediumblue":           "0000cd",
		"mediumorchid":         "ba55d3",
		"mediumpurple":         "9370db",
		"mediumseagreen":       "3cb371",
		"mediumslateblue":      "7b68ee",
		"mediumspringgreen":    "00fa9a",
		"mediumturquoise":      "48d1cc",
		"mediumvioletred":      "c71585",
		"midnightblue":         "191970",
		"mintcream":            "f5fffa",
		"mistyrose":            "ffe4e1",
		"moccasin":             "ffe4b5",
		"navajowhite":          "ffdead",
		"navy":                 "000080",
		"oldlace":              "fdf5e6",
		"olive":                "808000",
		"olivedrab":            "6b8e23",
		"orange":               "ffa500",
		"orangered":            "ff4500",
		"orchid":               "da70d6",
		"palegoldenrod":        "eee8aa",
		"palegreen":            "98fb98",
		"paleturquoise":        "afeeee",
		"palevioletred":        "db7093",
		"papayawhip":           "ffefd5",
		"peachpuff":            "ffdab9",
		"peru":                 "cd853f",
		"pink":                 "ffc0cb",
		"plum":                 "dda0dd",
		"powderblue":           "b0e0e6",
		"purple":               "800080",
		"red":                  "ff0000",
		"rosybrown":            "bc8f8f",
		"royalblue":            "4169e1",
		"saddlebrown":          "8b4513",
		"salmon":               "fa8072",
		"sandybrown":           "f4a460",
		"seagreen":             "2e8b57",
		"seashell":             "fff5ee",
		"sienna":               "a0522d",
		"silver":               "c0c0c0",
		"skyblue":              "87ceeb",
		"slateblue":            "6a5acd",
		"slategray":            "708090",
		"slategrey":            "708090",
		"snow":                 "fffafa",
		"springgreen":          "00ff7f",
		"steelblue":            "4682b4",
		"tan":                  "d2b48c",
		"teal":                 "008080",
		"thistle":              "d8bfd8",
		"tomato":               "ff6347",
		"turquoise":            "40e0d0",
		"violet":               "ee82ee",
		"wheat":                "f5deb3",
		"white":                "ffffff",
		"whitesmoke":           "f5f5f5",
		"yellow":               "ffff00",
		"yellowgreen":          "9acd32",
	}
}

func GetCaldavTodosForTasks(project *models.ProjectWithTasksAndBuckets, projectTasks []*models.TaskWithComments) string {

	// Make caldav todos from Vikunja todos
	var caldavtodos []*Todo
	for _, t := range projectTasks {
		caldavtodos = append(caldavtodos, taskTodo(&t.Task))
	}

	caldavConfig := &Config{
		Name:   project.Title,
		ProdID: "Vikunja Todo App",
	}

	return ParseTodos(caldavConfig, caldavtodos)
}

func taskTodo(t *models.Task) *Todo {
	var categories []string
	for _, label := range t.Labels {
		categories = append(categories, label.Title)
	}
	var alarms []Alarm
	for _, reminder := range t.Reminders {
		alarms = append(alarms, Alarm{
			Time:       reminder.Reminder,
			Duration:   time.Duration(reminder.RelativePeriod) * time.Second,
			RelativeTo: reminder.RelativeTo,
		})
	}

	var relations []Relation
	for reltype, tasks := range t.RelatedTasks {
		for _, r := range tasks {
			relations = append(relations, Relation{
				Type: reltype,
				UID:  r.UID,
			})
		}
	}

	return &Todo{
		Timestamp:   t.Updated,
		UID:         t.UID,
		Summary:     t.Title,
		Description: t.Description,
		Done:        t.Done,
		Completed:   t.DoneAt,
		Categories:  categories,
		Priority:    t.Priority,
		Color:       t.HexColor,
		Start:       t.StartDate,
		End:         t.EndDate,
		Created:     t.Created,
		Updated:     t.Updated,
		DueDate:     t.DueDate,
		RepeatAfter: t.RepeatAfter,
		RepeatMode:  t.RepeatMode,
		Alarms:      alarms,
		Relations:   relations,
	}
}

func getHexColorFromCaldavColor(caldavColor string) string {
	if caldavColor == "" {
		return ""
	}

	if caldavColor[:1] == "#" {
		caldavColor = strings.TrimPrefix(caldavColor, "#")
		if len(caldavColor) > 6 {
			caldavColor = caldavColor[:6]
		}
		return caldavColor
	}

	hexColor, has := cssColorsToHex[caldavColor]
	if !has {
		return ""
	}

	return hexColor
}

type ParsedTodo struct {
	*models.Task
	// Owned properties whose value the parser cannot read; a PUT keeps them.
	unreadable unreadableProperties
}

type unreadableProperties struct {
	due, start, end, color bool
}

// A present property whose non-empty value parsed to nothing.
func unreadableDate(prop ics.IANAProperty, present bool, parsed time.Time) bool {
	return present && prop.Value != "" && parsed.IsZero()
}

var errUnqueryableUID = errors.New("caldav: a UID holds NUL or invalid UTF-8")

// PostgreSQL rejects NUL and invalid UTF-8 in a query.
func queryableUID(uid string) bool {
	return utf8.ValidString(uid) && !strings.ContainsRune(uid, 0)
}

// ParseTaskFromVTODO reads the first VTODO of a VCALENDAR.
//
//nolint:gocyclo // over the gocyclo threshold; not split yet
func ParseTaskFromVTODO(content string) (todo *ParsedTodo, err error) {
	if err = CheckVCalendarLimits(content); err != nil {
		return nil, err
	}

	parsed, err := ics.ParseCalendarWithOptions(
		strings.NewReader(content),
		ics.WithPropertyParser(parsePropertyPreservingRawCategories),
	)
	if err != nil {
		return nil, err
	}
	if len(parsed.Components) == 0 {
		return nil, errors.New("VTODO element does seem not contain any components")
	}
	var vTodo *ics.VTodo
	for _, comp := range parsed.Components {
		if todo, ok := comp.(*ics.VTodo); ok {
			vTodo = todo
			break
		}
	}
	if vTodo == nil {
		return nil, errors.New("VTODO element not found")
	}
	// We put the vTodo details in a map to be able to handle them more easily
	task := make(map[string]ics.IANAProperty)

	var relations []ics.IANAProperty
	var categoryProps []ics.IANAProperty
	var color string
	for _, c := range vTodo.UnknownPropertiesIANAProperties() {
		task[c.IANAToken] = c
		if strings.HasPrefix(c.IANAToken, "RELATED-TO") {
			relations = append(relations, c)
		}
		if c.IANAToken == "CATEGORIES" {
			categoryProps = append(categoryProps, c)
		}
		if c.IANAToken == "X-APPLE-CALENDAR-COLOR" {
			color = c.Value
		}
		if c.IANAToken == "X-OUTLOOK-COLOR" {
			color = c.Value
		}
		if c.IANAToken == "X-FUNAMBOL-COLOR" {
			color = c.Value
		}
		if c.IANAToken == "COLOR" {
			color = c.Value
		}
	}

	// Get UID and SUMMARY (log warning if missing, but don't fail for backwards compatibility)
	uid, hasUID := task["UID"]
	if !hasUID {
		log.Warningf("[CALDAV] VTODO missing UID field")
	}

	summary, hasSummary := task["SUMMARY"]
	if !hasSummary {
		log.Warningf("[CALDAV] VTODO missing SUMMARY field")
	}

	// Parse the priority
	var priority int64
	_, hasPriority := task["PRIORITY"]
	if hasPriority {
		priorityParsed, err := strconv.ParseInt(task["PRIORITY"].Value, 10, 64)
		if err != nil {
			log.Errorf("[CALDAV] Failed to parse PRIORITY: %v", err)
			return nil, err
		}

		priority = parseVTODOPriority(priorityParsed)
	}

	description := ""
	descProp, hasDescription := task["DESCRIPTION"]
	if hasDescription {
		description = strings.ReplaceAll(descProp.Value, "\\,", ",")
		description = strings.ReplaceAll(description, "\\n", "\n")
	}

	var labels []*models.Label
	if len(categoryProps) == 1 && strings.TrimSpace(categoryProps[0].Value) == "" {
		labels = []*models.Label{}
	} else if len(categoryProps) > 0 {
		labels = make([]*models.Label, 0, len(categoryProps))
		seen := make(map[string]struct{}, len(categoryProps))
		for _, prop := range categoryProps {
			if strings.TrimSpace(prop.Value) == "" {
				continue
			}
			for _, category := range splitICalCategories(prop.Value) {
				category = strings.TrimSpace(category)
				if category == "" {
					continue
				}
				if _, ok := seen[category]; ok {
					continue
				}
				seen[category] = struct{}{}
				labels = append(labels, &models.Label{Title: category})
			}
		}
	}

	// Safely extract values
	var uidValue, titleValue string
	if hasUID {
		uidValue = uid.Value
		if !queryableUID(uidValue) {
			return nil, errUnqueryableUID
		}
	}
	if hasSummary {
		titleValue = summary.Value
	}

	dtStartProp, hasDTStart := task["DTSTART"]
	startDate := caldavTimeToTimestamp(dtStartProp)

	dueProp, hasDue := task["DUE"]
	dueDate := caldavTimeToTimestamp(dueProp)

	// time.ParseDuration can't read RFC 5545 durations like PT120H0M0S, hence ParseISO8601Duration.
	dtEndProp, hasDTEnd := task["DTEND"]
	_, hasDuration := task["DURATION"]
	var endDate time.Time
	switch {
	case hasDTEnd:
		endDate = caldavTimeToTimestamp(dtEndProp)
	case hasDuration && hasDTStart && !startDate.IsZero():
		if d := utils.ParseISO8601Duration(task["DURATION"].Value); d > 0 {
			endDate = startDate.Add(d)
		}
	}

	hexColor := getHexColorFromCaldavColor(color)

	vTask := &models.Task{
		UID:         uidValue,
		Title:       titleValue,
		Description: description,
		Priority:    priority,
		Labels:      labels,
		DueDate:     dueDate,
		Updated:     caldavTimeToTimestamp(task["DTSTAMP"]),
		StartDate:   startDate,
		EndDate:     endDate,
		DoneAt:      caldavTimeToTimestamp(task["COMPLETED"]),
		HexColor:    hexColor,
	}

	for _, c := range relations {
		if !queryableUID(c.Value) {
			return nil, errUnqueryableUID
		}
		var relTypeStr string
		if _, ok := c.ICalParameters["RELTYPE"]; ok {
			if len(c.ICalParameters["RELTYPE"]) != 1 {
				continue
			}

			relTypeStr = c.ICalParameters["RELTYPE"][0]
		}

		var relationKind models.RelationKind
		switch relTypeStr {
		case "PARENT":
			relationKind = models.RelationKindParenttask
		case "CHILD":
			relationKind = models.RelationKindSubtask
		default:
			relationKind = models.RelationKindParenttask
		}

		if vTask.RelatedTasks == nil {
			vTask.RelatedTasks = make(map[models.RelationKind][]*models.Task)
		}

		vTask.RelatedTasks[relationKind] = append(vTask.RelatedTasks[relationKind], &models.Task{
			UID: c.Value,
		})
	}

	_, hasCompleted := task["COMPLETED"]

	// RFC 5545: COMPLETED alone implies done; explicit STATUS always wins.
	if hasCompleted {
		vTask.Done = true
	}
	if status, ok := task["STATUS"]; ok {
		vTask.Done = status.Value == "COMPLETED"
	}

	for _, vAlarm := range vTodo.SubComponents() {
		if vAlarm, ok := vAlarm.(*ics.VAlarm); ok {
			vTask = parseVAlarm(vAlarm, vTask)
		}
	}

	return &ParsedTodo{
		Task: vTask,
		unreadable: unreadableProperties{
			due:   unreadableDate(dueProp, hasDue, dueDate),
			start: unreadableDate(dtStartProp, hasDTStart, startDate),
			end:   unreadableDate(dtEndProp, hasDTEnd, endDate) || (!hasDTEnd && hasDuration && endDate.IsZero()),
			color: color != "" && hexColor == "",
		},
	}, nil
}

func parseVAlarm(vAlarm *ics.VAlarm, vTask *models.Task) *models.Task {
	for _, property := range vAlarm.UnknownPropertiesIANAProperties() {
		if property.IANAToken != "TRIGGER" {
			continue
		}

		if contains(property.ICalParameters["VALUE"], "DATE-TIME") {
			// Example: TRIGGER;VALUE=DATE-TIME:20181201T011210Z
			vTask.Reminders = append(vTask.Reminders, &models.TaskReminder{
				Reminder: caldavTimeToTimestamp(property),
			})
			continue
		}

		duration := utils.ParseISO8601Duration(property.Value)

		if contains(property.ICalParameters["RELATED"], "END") {
			// Example: TRIGGER;RELATED=END:-P2D
			// We emit due- and end-relative reminders both as RELATED=END, so prefer due_date to keep ours round-tripping.
			relativeTo := models.ReminderRelationEndDate
			if !vTask.DueDate.IsZero() || vTask.EndDate.IsZero() {
				relativeTo = models.ReminderRelationDueDate
			}
			vTask.Reminders = append(vTask.Reminders, &models.TaskReminder{
				RelativePeriod: int64(duration.Seconds()),
				RelativeTo:     relativeTo})
			continue
		}

		// Example: TRIGGER;RELATED=START:-P2D
		// Example: TRIGGER:-PT60M
		vTask.Reminders = append(vTask.Reminders, &models.TaskReminder{
			RelativePeriod: int64(duration.Seconds()),
			RelativeTo:     models.ReminderRelationStartDate})
	}
	return vTask
}

func contains(array []string, str string) bool {
	for _, value := range array {
		if value == str {
			return true
		}
	}
	return false
}

// https://tools.ietf.org/html/rfc5545#section-3.3.5
func caldavTimeToTimestamp(ianaProperty ics.IANAProperty) time.Time {
	tstring := ianaProperty.Value
	if tstring == "" {
		return time.Time{}
	}

	format := DateFormat
	loc := config.GetTimeZone()

	// A trailing Z is UTC per RFC 5545 and cannot be combined with a TZID.
	isUTC := strings.HasSuffix(tstring, "Z")
	if isUTC {
		format = `20060102T150405Z`
		loc = time.UTC
	}

	if len(tstring) == 8 {
		format = `20060102`
	}

	var t time.Time
	var err error
	tzParameter := ianaProperty.ICalParameters["TZID"]
	if len(tzParameter) > 0 && !isUTC {
		tzLoc, locErr := time.LoadLocation(tzParameter[0])
		if locErr != nil {
			log.Warningf("Error while parsing caldav timezone %s: %s", tzParameter[0], locErr)
		} else {
			t, err = time.ParseInLocation(format, tstring, tzLoc)
		}
	} else {
		t, err = time.ParseInLocation(format, tstring, loc)
	}

	if err != nil {
		log.Warningf("Error while parsing caldav time %s to TimeStamp: %s", tstring, err)
		return time.Time{}
	}

	return t.In(config.GetTimeZone())
}

const (
	MaxVCalendarSize = 1 << 20
	// golang-ical rescans the whole line for every parameter value.
	MaxPropertyParameters = 100
)

var (
	ErrVCalendarTooLarge         = NewStatusError(http.StatusRequestEntityTooLarge, fmt.Sprintf("calendar data must not exceed %d bytes", MaxVCalendarSize))
	ErrTooManyPropertyParameters = NewStatusError(http.StatusBadRequest, fmt.Sprintf("a calendar property must not have more than %d parameters", MaxPropertyParameters))
)

var icalUnfolder = strings.NewReplacer("\r\n ", "", "\r\n\t", "", "\n ", "", "\n\t", "")

// CheckVCalendarLimits is linear itself, so it is safe to run before any permission check.
func CheckVCalendarLimits(content string) error {
	if len(content) > MaxVCalendarSize {
		return ErrVCalendarTooLarge
	}

	for line := range strings.SplitSeq(icalUnfolder.Replace(content), "\n") {
		if strings.Count(line, ";")+strings.Count(line, ",") <= MaxPropertyParameters {
			continue
		}
		count, ok := propertyParameterCount(line)
		if !ok || count > MaxPropertyParameters {
			return ErrTooManyPropertyParameters
		}
	}

	return nil
}

func isICalTokenChar(b byte) bool {
	return b == '-' || ('a' <= b && b <= 'z') || ('A' <= b && b <= 'Z') || ('0' <= b && b <= '9')
}

func skipICalToken(line string, i int) int {
	for i < len(line) && isICalTokenChar(line[i]) {
		i++
	}
	return i
}

// parsePropertyPreservingRawCategories keeps the raw value of CATEGORIES lines
// because golang-ical eagerly unescapes TEXT properties, making escaped commas
// indistinguishable from category list separators.
func parsePropertyPreservingRawCategories(rawLine ics.ContentLine) (*ics.BaseProperty, error) {
	prop, err := ics.ParseProperty(rawLine)
	if err != nil {
		return nil, err
	}
	if prop != nil && prop.IANAToken == "CATEGORIES" {
		if rawValue, ok := rawPropertyValue(string(rawLine)); ok {
			prop.Value = rawValue
		}
	}
	return prop, nil
}

// splitICalCategories splits a raw RFC 5545 §3.8.1.2 CATEGORIES value on
// unescaped commas and unescapes each item per RFC 5545 §3.3.11.
func splitICalCategories(raw string) []string {
	var categories []string
	var b strings.Builder

	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '\\':
			if i+1 >= len(raw) {
				b.WriteByte('\\')
				continue
			}
			switch raw[i+1] {
			case '\\':
				b.WriteByte('\\')
				i++
			case 'n', 'N':
				b.WriteByte('\n')
				i++
			case ';':
				b.WriteByte(';')
				i++
			case ',':
				b.WriteByte(',')
				i++
			default:
				b.WriteByte('\\')
			}
		case ',':
			categories = append(categories, b.String())
			b.Reset()
		default:
			b.WriteByte(raw[i])
		}
	}

	categories = append(categories, b.String())
	return categories
}

// scanPropertyParams mirrors golang-ical's line walk up to the ':' value separator;
// ok is false where the parser is more lenient.
func scanPropertyParams(line string) (colonIdx, count int, ok bool) {
	i := skipICalToken(line, 0)
	if i == 0 {
		return 0, 0, false
	}

	for i < len(line) {
		switch line[i] {
		case ':':
			return i, count, true
		case ';':
			nameEnd := skipICalToken(line, i+1)
			if nameEnd == i+1 || nameEnd >= len(line) || line[nameEnd] != '=' {
				return 0, count, false
			}
			i = nameEnd
			for {
				count++
				i, ok = skipParameterValue(line, i+1)
				if !ok {
					return 0, count, false
				}
				if i >= len(line) || line[i] != ',' {
					break
				}
			}
		default:
			return 0, count, false
		}
	}

	return 0, count, false
}

func propertyParameterCount(line string) (count int, ok bool) {
	_, count, ok = scanPropertyParams(line)
	return count, ok
}

func rawPropertyValue(line string) (string, bool) {
	colonIdx, _, ok := scanPropertyParams(line)
	if !ok {
		return "", false
	}
	return line[colonIdx+1:], true
}

func skipParameterValue(line string, i int) (int, bool) {
	quoted := i < len(line) && line[i] == '"'
	if quoted {
		i++
	}
	for ; i < len(line); i++ {
		switch line[i] {
		case '\\':
			i++
		case '"':
			if quoted {
				return i + 1, true
			}
			return i, false
		case ';', ':', ',':
			if !quoted {
				return i, true
			}
		}
	}
	return i, false
}
