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
	"golang.org/x/image/colornames"
)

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
	// Map order is random and would flip the ETag.
	for _, reltype := range []models.RelationKind{models.RelationKindParenttask, models.RelationKindSubtask} {
		for _, r := range t.RelatedTasks[reltype] {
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

	c, has := colornames.Map[caldavColor]
	if !has {
		return ""
	}

	return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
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

// splitTextList splits an escaped TEXT list (RFC 5545 §3.3.11) on unescaped commas.
func splitTextList(s string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case ',':
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	return append(parts, s[start:])
}

// ParseTaskFromVTODO reads the first VTODO of a VCALENDAR.
//
//nolint:gocyclo // over the gocyclo threshold; not split yet
func ParseTaskFromVTODO(content string) (todo *ParsedTodo, err error) {
	if err = CheckVCalendarLimits(content); err != nil {
		return nil, err
	}

	parsed, err := ics.ParseCalendar(strings.NewReader(content))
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
	if descProp, hasDescription := task["DESCRIPTION"]; hasDescription {
		// golang-ical already unescaped the TEXT value.
		description = descProp.Value
	}

	var labels []*models.Label
	if len(categoryProps) == 1 && strings.TrimSpace(categoryProps[0].Value) == "" {
		labels = []*models.Label{}
	} else if len(categoryProps) > 0 {
		labels = make([]*models.Label, 0, len(categoryProps))
		seen := make(map[string]struct{}, len(categoryProps))
		for _, prop := range categoryProps {
			value := strings.TrimSpace(prop.Value)
			if value == "" {
				continue
			}
			for _, category := range splitTextList(value) {
				category = strings.TrimSpace(ics.FromText(category))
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

// propertyParameterCount mirrors golang-ical's line walk; ok is false where the parser is more lenient.
func propertyParameterCount(line string) (count int, ok bool) {
	i := skipICalToken(line, 0)
	if i == 0 {
		return 0, false
	}

	for i < len(line) {
		switch line[i] {
		case ':':
			return count, true
		case ';':
			nameEnd := skipICalToken(line, i+1)
			if nameEnd == i+1 || nameEnd >= len(line) || line[nameEnd] != '=' {
				return count, false
			}
			i = nameEnd
			for {
				count++
				i, ok = skipParameterValue(line, i+1)
				if !ok {
					return count, false
				}
				if i >= len(line) || line[i] != ',' {
					break
				}
			}
		default:
			return count, false
		}
	}

	return count, false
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
