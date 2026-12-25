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
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"

	"github.com/asaskevich/govalidator"
)

// DateFormat is the caldav date format
const DateFormat = `20060102T150405`

// escapeICalText escapes a string for use inside an RFC 5545 §3.3.11 TEXT
// property value. Backslash MUST be replaced first so the backslashes this
// function inserts are not themselves re-escaped.
func escapeICalText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, `;`, `\;`)
	s = strings.ReplaceAll(s, `,`, `\,`)
	return s
}

// Todo holds a single VTODO
type Todo struct {
	// Required
	Timestamp time.Time
	UID       string

	// Optional
	Summary     string
	Description string
	Done        bool
	Completed   time.Time
	Organizer   *user.User
	Priority    int64 // 0-9, 1 is highest
	Relations   []Relation
	Color       string
	Categories  []string
	Start       time.Time
	End         time.Time
	DueDate     time.Time
	RepeatAfter int64
	RepeatMode  models.TaskRepeatMode
	Alarms      []Alarm

	Created time.Time
	Updated time.Time // last-mod
}

// TodoDates are shared with the time-range filter, so a query matches what clients see.
type TodoDates struct {
	Start     time.Time
	End       time.Time
	Due       time.Time
	Completed time.Time
	Created   time.Time
	Repeats   bool
}

// Duration is how a VTODO carries the end: it has no DTEND, and DURATION excludes DUE.
func (d TodoDates) Duration() time.Duration {
	if d.Start.IsZero() || !d.Due.IsZero() || !d.End.After(d.Start) {
		return 0
	}
	return d.End.Sub(d.Start)
}

func TaskDates(t *models.Task) TodoDates {
	return todoDates(taskTodo(t))
}

func todoDates(t *Todo) TodoDates {
	rendered := func(at time.Time) time.Time {
		if at.Unix() > 0 {
			return at
		}
		return time.Time{}
	}
	dates := TodoDates{
		Start:   rendered(t.Start),
		End:     rendered(t.End),
		Due:     rendered(t.DueDate),
		Created: rendered(t.Created),
		Repeats: t.RepeatAfter > 0 || t.RepeatMode == models.TaskRepeatModeMonth,
	}
	// A reopened repeating task keeps done_at; a COMPLETED would have clients complete it again.
	if t.Done {
		dates.Completed = rendered(t.Completed)
	}
	return dates
}

// Overlaps is RFC 4791 §9.9's VTODO table; an end after the start stands in for DTSTART+DURATION.
func (d TodoDates) Overlaps(start, end time.Time) bool {
	if d.Repeats {
		// Not expanded: a series matches every range ending after its first instance, a superset the client narrows down.
		start = time.Time{}
	}
	atMost := func(a, b time.Time) bool { return !a.After(b) }
	hasStart, hasDue := !d.Start.IsZero(), !d.Due.IsZero()
	hasCompleted, hasCreated := !d.Completed.IsZero(), !d.Created.IsZero()

	switch {
	case d.Duration() > 0:
		return atMost(start, d.End) && (end.After(d.Start) || atMost(d.End, end))
	case hasStart && hasDue:
		return (start.Before(d.Due) || atMost(start, d.Start)) && (end.After(d.Start) || atMost(d.Due, end))
	case hasStart:
		return atMost(start, d.Start) && end.After(d.Start)
	case hasDue:
		return start.Before(d.Due) && atMost(d.Due, end)
	case hasCompleted && hasCreated:
		return (atMost(start, d.Created) || atMost(start, d.Completed)) && (atMost(d.Created, end) || atMost(d.Completed, end))
	case hasCompleted:
		return atMost(start, d.Completed) && atMost(d.Completed, end)
	case hasCreated:
		return end.After(d.Created)
	}
	return true
}

// Alarm holds infos about an alarm from a caldav event
type Alarm struct {
	Time        time.Time
	Duration    time.Duration
	RelativeTo  models.ReminderRelation
	Description string
}

type Relation struct {
	Type models.RelationKind
	UID  string
}

// Config is the caldav calendar config
type Config struct {
	Name   string
	ProdID string
	Color  string
}

// AppleColor returns #RRGGBBFF, or "". Non-hex chars are dropped so a crafted
// color cannot inject iCal properties via CR/LF.
func AppleColor(color string) string {
	color = strings.TrimPrefix(color, "#")

	var b strings.Builder
	b.Grow(len(color))
	for _, r := range color {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
			b.WriteRune(r)
		}
	}
	color = b.String()
	if color == "" {
		return ""
	}

	return "#" + color + "FF"
}

// ParseAppleColor reads #RRGGBB or #RRGGBBAA as six hex digits.
func ParseAppleColor(value string) (hex string, ok bool) {
	hex = strings.TrimPrefix(strings.TrimSpace(value), "#")
	if (len(hex) != 6 && len(hex) != 8) || !govalidator.IsHexadecimal(hex) {
		return "", false
	}
	return hex[:6], true
}

func getCaldavColor(color string) (caldavcolor string) {
	color = AppleColor(color)
	if color == "" {
		return ""
	}

	return `
X-APPLE-CALENDAR-COLOR:` + color + `
X-OUTLOOK-COLOR:` + color + `
X-FUNAMBOL-COLOR:` + color + `
COLOR:` + color
}

func formatDuration(duration time.Duration) string {
	seconds := int64(duration.Seconds())
	hours := seconds / 3600
	minutes := (seconds % 3600) / 60
	seconds %= 60

	return strconv.FormatInt(hours, 10) + `H` +
		strconv.FormatInt(minutes, 10) + `M` +
		strconv.FormatInt(seconds, 10) + `S`
}

func getRruleFromInterval(interval int64) (freq string, newInterval int64) {
	const (
		minute = 60
		hour   = minute * 60
		day    = hour * 24
		week   = day * 7
	)

	switch {
	case interval%week == 0:
		return "WEEKLY", interval / week
	case interval%day == 0:
		return "DAILY", interval / day
	case interval%hour == 0:
		return "HOURLY", interval / hour
	case interval%minute == 0:
		return "MINUTELY", interval / minute
	default:
		return "SECONDLY", interval
	}
}

// ParseTodos returns a caldav vcalendar string with todos.
func ParseTodos(config *Config, todos []*Todo) string {
	var b strings.Builder
	b.WriteString(`BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:` + escapeICalText(config.Name) + `
PRODID:-//` + config.ProdID + `//EN` + getCaldavColor(config.Color))

	for _, t := range todos {
		if t.UID == "" {
			t.UID = makeCalDavTimeFromTimeStamp(t.Timestamp) + utils.Sha256(t.Summary)
		}

		b.WriteString(`
BEGIN:VTODO
UID:` + escapeICalText(t.UID) + `
DTSTAMP:` + makeCalDavTimeFromTimeStamp(t.Timestamp) + `
SUMMARY:` + escapeICalText(t.Summary) + getCaldavColor(t.Color))

		dates := todoDates(t)
		if !dates.Start.IsZero() {
			b.WriteString(`
DTSTART:` + makeCalDavTimeFromTimeStamp(dates.Start))
		}
		if duration := dates.Duration(); duration > 0 {
			b.WriteString(`
DURATION:PT` + formatDuration(duration))
		}
		if t.Description != "" {
			// CalDAV clients show plain text, so emit markdown. On the near-impossible
			// conversion error, log it and keep the stored value (GetContent can't
			// return an error) rather than drop the description.
			description, err := richtext.HTMLToMarkdown(t.Description)
			if err != nil {
				log.Errorf("[CALDAV] Failed to convert description to markdown for task %q: %v", t.UID, err)
				description = t.Description
			}
			if description != "" {
				b.WriteString(`
DESCRIPTION:` + escapeICalText(description))
			}
		}
		if !dates.Completed.IsZero() {
			b.WriteString(`
COMPLETED:` + makeCalDavTimeFromTimeStamp(dates.Completed))
		}
		if t.Done {
			b.WriteString(`
STATUS:COMPLETED`)
		} else {
			b.WriteString(`
STATUS:NEEDS-ACTION`)
		}
		if t.Organizer != nil {
			b.WriteString(`
ORGANIZER;CN=:` + escapeICalText(t.Organizer.Username))
		}

		if !dates.Due.IsZero() {
			b.WriteString(`
DUE:` + makeCalDavTimeFromTimeStamp(dates.Due))
		}

		if !dates.Created.IsZero() {
			b.WriteString(`
CREATED:` + makeCalDavTimeFromTimeStamp(dates.Created))
		}

		if t.Priority != 0 {
			b.WriteString(`
PRIORITY:` + strconv.Itoa(mapPriorityToCaldav(t.Priority)))
		}

		if dates.Repeats {
			if t.RepeatMode == models.TaskRepeatModeMonth {
				b.WriteString(`
RRULE:FREQ=MONTHLY;BYMONTHDAY=` + t.DueDate.Format("02")) // Day of the month
			} else {
				freq, interval := getRruleFromInterval(t.RepeatAfter)
				b.WriteString(`
RRULE:FREQ=` + freq + `;INTERVAL=` + strconv.FormatInt(interval, 10))
			}
		}

		if len(t.Categories) > 0 {
			escapedCategories := make([]string, len(t.Categories))
			for i, c := range t.Categories {
				escapedCategories[i] = escapeICalText(c)
			}
			b.WriteString(`
CATEGORIES:` + strings.Join(escapedCategories, ","))
		}

		b.WriteString(`
LAST-MODIFIED:` + makeCalDavTimeFromTimeStamp(t.Updated))
		writeAlarms(&b, t.Alarms, t.Summary)
		writeRelations(&b, t.Relations)
		b.WriteString(`
END:VTODO`)
	}

	b.WriteString(`
END:VCALENDAR`) // Need a line break

	return b.String()
}

func writeAlarms(b *strings.Builder, alarms []Alarm, taskDescription string) {
	escapedTaskDescription := escapeICalText(taskDescription)
	for _, a := range alarms {
		description := escapedTaskDescription
		if a.Description != "" {
			description = escapeICalText(a.Description)
		}

		b.WriteString(`
BEGIN:VALARM`)
		switch a.RelativeTo {
		case models.ReminderRelationStartDate:
			b.WriteString(`
TRIGGER;RELATED=START:` + makeCalDavDuration(a.Duration))
		case models.ReminderRelationEndDate, models.ReminderRelationDueDate:
			b.WriteString(`
TRIGGER;RELATED=END:` + makeCalDavDuration(a.Duration))
		default:
			b.WriteString(`
TRIGGER;VALUE=DATE-TIME:` + makeCalDavTimeFromTimeStamp(a.Time))
		}
		b.WriteString(`
ACTION:DISPLAY
DESCRIPTION:`)
		b.WriteString(description)
		b.WriteString(`
END:VALARM`)
	}
}

func writeRelations(b *strings.Builder, relations []Relation) {
	for _, r := range relations {
		switch r.Type {
		case models.RelationKindParenttask:
			b.WriteString(`
RELATED-TO;RELTYPE=PARENT:`)
		case models.RelationKindSubtask:
			b.WriteString(`
RELATED-TO;RELTYPE=CHILD:`)
		case models.RelationKindUnknown,
			models.RelationKindRelated,
			models.RelationKindDuplicateOf,
			models.RelationKindDuplicates,
			models.RelationKindBlocking,
			models.RelationKindBlocked,
			models.RelationKindPreceeds,
			models.RelationKindFollows,
			models.RelationKindCopiedFrom,
			models.RelationKindCopiedTo:
			continue
		default:
			b.WriteString(`
RELATED-TO:`)
		}

		b.WriteString(escapeICalText(r.UID))
	}
}

func makeCalDavTimeFromTimeStamp(ts time.Time) (caldavtime string) {
	return ts.In(time.UTC).Format(DateFormat) + "Z"
}

func makeCalDavDuration(duration time.Duration) (caldavtime string) {
	if duration < 0 {
		duration = duration.Abs()
		caldavtime = "-"
	}
	caldavtime += "PT" + strings.ToUpper(duration.Truncate(time.Millisecond).String())
	return
}
