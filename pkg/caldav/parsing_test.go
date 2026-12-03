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
	"os"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	ics "github.com/arran4/golang-ical"
	"gopkg.in/d4l3k/messagediff.v1"
)

func TestMain(m *testing.M) {
	// Initialize logger for tests
	log.InitLogger()

	// Run tests
	code := m.Run()

	os.Exit(code)
}

func TestParseTaskFromVTODO(t *testing.T) {
	type args struct {
		content string
	}
	tests := []struct {
		name      string
		args      args
		wantVTask *models.Task
		wantProps ParsedVTODOProperties
		wantErr   bool
	}{
		{
			name: "normal",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
LAST-MODIFIED:00010101T000000
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "Todo #1",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true},
		},
		{
			name: "With priority",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
PRIORITY:9
LAST-MODIFIED:00010101T000000
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "Todo #1",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				Priority:    1,
				Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true, Priority: true},
		},
		{
			name: "With categories",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
CATEGORIES:cat1,cat2
LAST-MODIFIED:00010101T000000
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "Todo #1",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				Labels: []*models.Label{
					{
						Title: "cat1",
					},
					{
						Title: "cat2",
					},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true},
		},
		{
			name: "With multiple CATEGORIES properties",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
CATEGORIES:irl
CATEGORIES:this-week
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title: "Todo #1",
				UID:   "randomuid",
				Labels: []*models.Label{
					{Title: "irl"},
					{Title: "this-week"},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With multiple CATEGORIES properties including empty line",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
CATEGORIES:irl
CATEGORIES:
CATEGORIES:this-week
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title: "Todo #1",
				UID:   "randomuid",
				Labels: []*models.Label{
					{Title: "irl"},
					{Title: "this-week"},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With trimmed category values",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
CATEGORIES: cat1 , cat2
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title: "Todo #1",
				UID:   "randomuid",
				Labels: []*models.Label{
					{Title: "cat1"},
					{Title: "cat2"},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With empty categories (explicit clear, not omission)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
CATEGORIES:
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Todo #1",
				UID:     "randomuid",
				Labels:  []*models.Label{},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With alarm (time trigger)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20181201T011210Z
ACTION:DISPLAY
END:VALARM
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "Todo #1",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				Reminders: []*models.TaskReminder{
					{
						Reminder: time.Date(2018, 12, 1, 1, 12, 10, 0, config.GetTimeZone()),
					},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true},
		},
		{
			name: "With alarm (relative trigger)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
DTSTART:20230228T170000Z
DUE:20230304T150000Z
BEGIN:VALARM
TRIGGER:PT0S
ACTION:DISPLAY
END:VALARM
BEGIN:VALARM
TRIGGER;VALUE=DURATION:-PT60M
ACTION:DISPLAY
END:VALARM
BEGIN:VALARM
TRIGGER:-PT61M
ACTION:DISPLAY
END:VALARM
BEGIN:VALARM
TRIGGER;RELATED=START:-P1D
ACTION:DISPLAY
END:VALARM
BEGIN:VALARM
TRIGGER;RELATED=END:-PT30M
ACTION:DISPLAY
END:VALARM
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "Todo #1",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				StartDate:   time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				DueDate:     time.Date(2023, 3, 4, 15, 0, 0, 0, config.GetTimeZone()),
				Reminders: []*models.TaskReminder{
					{
						RelativeTo:     models.ReminderRelationStartDate,
						RelativePeriod: 0,
					},
					{
						RelativeTo:     models.ReminderRelationStartDate,
						RelativePeriod: -3600,
					},
					{
						RelativeTo:     models.ReminderRelationStartDate,
						RelativePeriod: -3660,
					},
					{
						RelativeTo:     models.ReminderRelationStartDate,
						RelativePeriod: -86400,
					},
					{
						RelativeTo:     models.ReminderRelationDueDate,
						RelativePeriod: -1800,
					},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true, DueDate: true, StartDate: true},
		},
		{
			name: "With DTEND",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DTSTART:20230228T170000Z
DTEND:20230301T170000Z
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:     "Todo #1",
				UID:       "randomuid",
				StartDate: time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				EndDate:   time.Date(2023, 3, 1, 17, 0, 0, 0, config.GetTimeZone()),
				Updated:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, StartDate: true, EndDate: true},
		},
		{
			name: "With alarm (RELATED=END, DUE and DTEND both present)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DTSTART:20230228T170000Z
DTEND:20230301T170000Z
DUE:20230304T150000Z
BEGIN:VALARM
TRIGGER;RELATED=END:-PT1H
ACTION:DISPLAY
END:VALARM
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:     "Todo #1",
				UID:       "randomuid",
				StartDate: time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				EndDate:   time.Date(2023, 3, 1, 17, 0, 0, 0, config.GetTimeZone()),
				DueDate:   time.Date(2023, 3, 4, 15, 0, 0, 0, config.GetTimeZone()),
				Reminders: []*models.TaskReminder{
					{
						RelativeTo:     models.ReminderRelationDueDate,
						RelativePeriod: -3600,
					},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, StartDate: true, EndDate: true, DueDate: true},
		},
		{
			name: "With alarm (RELATED=END, DTEND but no DUE)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DTSTART:20230228T170000Z
DTEND:20230301T170000Z
BEGIN:VALARM
TRIGGER;RELATED=END:-PT1H
ACTION:DISPLAY
END:VALARM
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:     "Todo #1",
				UID:       "randomuid",
				StartDate: time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				EndDate:   time.Date(2023, 3, 1, 17, 0, 0, 0, config.GetTimeZone()),
				Reminders: []*models.TaskReminder{
					{
						RelativeTo:     models.ReminderRelationEndDate,
						RelativePeriod: -3600,
					},
				},
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, StartDate: true, EndDate: true},
		},
		{
			name: "With DTSTART+DURATION (RFC 5545 duration, not Go's time.ParseDuration)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DTSTART:20230228T170000Z
DURATION:PT120H0M0S
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:     "Todo #1",
				UID:       "randomuid",
				StartDate: time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				EndDate:   time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()).Add(120 * time.Hour),
				Updated:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, StartDate: true, EndDate: true},
		},
		{
			name: "With DTSTART+DURATION:PT0S (zero duration must not overwrite end_date)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DTSTART:20230228T170000Z
DURATION:PT0S
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:     "Todo #1",
				UID:       "randomuid",
				StartDate: time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				Updated:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, StartDate: true},
		},
		{
			name: "With unparseable DTEND (must not wipe end_date)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DTSTART:20230228T170000Z
DTEND:garbage
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:     "Todo #1",
				UID:       "randomuid",
				StartDate: time.Date(2023, 2, 28, 17, 0, 0, 0, config.GetTimeZone()),
				Updated:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, StartDate: true},
		},
		{
			name: "With parent",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:SubTask #1
DESCRIPTION:Lorem Ipsum
LAST-MODIFIED:00010101T000000
RELATED-TO;RELTYPE=PARENT:randomuid_parent
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "SubTask #1",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
				RelatedTasks: map[models.RelationKind][]*models.Task{
					models.RelationKindParenttask: {
						{
							UID: "randomuid_parent",
						},
					},
				},
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true},
		},
		{
			name: "With subtask",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Parent
DESCRIPTION:Lorem Ipsum
LAST-MODIFIED:00010101T000000
RELATED-TO;RELTYPE=CHILD:randomuid_child
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:       "Parent",
				UID:         "randomuid",
				Description: "Lorem Ipsum",
				Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
				RelatedTasks: map[models.RelationKind][]*models.Task{
					models.RelationKindSubtask: {
						{
							UID: "randomuid_child",
						},
					},
				},
			},
			wantProps: ParsedVTODOProperties{Title: true, Description: true},
		},
		{
			name: "With COMPLETED but no STATUS (RFC 5545: COMPLETED alone marks done)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
COMPLETED:20230301T150000Z
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Todo #1",
				UID:     "randomuid",
				Done:    true,
				DoneAt:  time.Date(2023, 3, 1, 15, 0, 0, 0, config.GetTimeZone()),
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Done: true},
		},
		{
			name: "With STATUS:NEEDS-ACTION and COMPLETED (STATUS wins over COMPLETED)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
STATUS:NEEDS-ACTION
COMPLETED:20230301T150000Z
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Todo #1",
				UID:     "randomuid",
				Done:    false,
				DoneAt:  time.Date(2023, 3, 1, 15, 0, 0, 0, config.GetTimeZone()),
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true, Done: true},
		},
		{
			name: "example task from tasks.org app",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
PRODID:+//IDN tasks.org//android-130102//EN
BEGIN:VTODO
DTSTAMP:20230402T074158Z
UID:4290517349243274514
CREATED:20230402T060451Z
LAST-MODIFIED:20230402T074154Z
SUMMARY:Test with tasks.org
PRIORITY:9
CATEGORIES:Vikunja
X-APPLE-SORT-ORDER:697384109
DUE;TZID=Europe/Berlin:20230402T170001
DTSTART;TZID=Europe/Berlin:20230401T090000
BEGIN:VALARM
TRIGGER;RELATED=END:PT0S
ACTION:DISPLAY
DESCRIPTION:Default Tasks.org description
END:VALARM
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20230402T100000Z
ACTION:DISPLAY
DESCRIPTION:Default Tasks.org description
END:VALARM
END:VTODO
BEGIN:VTIMEZONE
TZID:Europe/Berlin
LAST-MODIFIED:20220816T024022Z
BEGIN:DAYLIGHT
TZNAME:CEST
TZOFFSETFROM:+0100
TZOFFSETTO:+0200
DTSTART:19810329T020000
RRULE:FREQ=YEARLY;BYMONTH=3;BYDAY=-1SU
END:DAYLIGHT
BEGIN:STANDARD
TZNAME:CET
TZOFFSETFROM:+0200
TZOFFSETTO:+0100
DTSTART:19961027T030000
RRULE:FREQ=YEARLY;BYMONTH=10;BYDAY=-1SU
END:STANDARD
END:VTIMEZONE
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Updated:  time.Date(2023, 4, 2, 7, 41, 58, 0, config.GetTimeZone()),
				UID:      "4290517349243274514",
				Title:    "Test with tasks.org",
				Priority: 1,
				Labels: []*models.Label{
					{
						Title: "Vikunja",
					},
				},
				DueDate:   time.Date(2023, 4, 2, 15, 0, 1, 0, config.GetTimeZone()),
				StartDate: time.Date(2023, 4, 1, 7, 0, 0, 0, config.GetTimeZone()),
				Reminders: []*models.TaskReminder{
					{
						RelativeTo:     models.ReminderRelationDueDate,
						RelativePeriod: 0,
					},
					{
						Reminder: time.Date(2023, 4, 2, 10, 0, 0, 0, config.GetTimeZone()),
					},
				},
			},
			wantProps: ParsedVTODOProperties{Title: true, Priority: true, DueDate: true, StartDate: true},
		},
		{
			name: "with apple hex color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
X-APPLE-CALENDAR-COLOR:#affffeFF
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "affffe",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with apple css color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
X-APPLE-CALENDAR-COLOR:mediumslateblue
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "7b68ee",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with outlook hex color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
X-OUTLOOK-COLOR:#affffeFF
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "affffe",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with outlook css color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
X-OUTLOOK-COLOR:mediumslateblue
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "7b68ee",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with funambol hex color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
X-FUNAMBOL-COLOR:#affffeFF
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "affffe",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with funambol css color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
X-FUNAMBOL-COLOR:mediumslateblue
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "7b68ee",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with hex color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
COLOR:#affffeFF
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "affffe",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with css color",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
COLOR:mediumslateblue
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "7b68ee",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with empty color clears it",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
COLOR:
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "",
			},
			wantProps: ParsedVTODOProperties{Color: true},
		},
		{
			name: "with unrecognized color name (must not wipe hex_color)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
COLOR:notacolorname
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				HexColor: "",
			},
			wantProps: ParsedVTODOProperties{},
		},
		{
			name: "With unparseable DUE (must not wipe due_date)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
DUE:garbage
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Todo #1",
				UID:     "randomuid",
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With RELATED-TO without RELTYPE (RFC 5545 default is PARENT)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:SubTask #1
LAST-MODIFIED:00010101T000000
RELATED-TO:randomuid_parent
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "SubTask #1",
				UID:     "randomuid",
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
				RelatedTasks: map[models.RelationKind][]*models.Task{
					models.RelationKindParenttask: {
						{
							UID: "randomuid_parent",
						},
					},
				},
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With lowercase RELTYPE=child (parameter values are case-insensitive)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Parent
LAST-MODIFIED:00010101T000000
RELATED-TO;RELTYPE=child:randomuid_child
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Parent",
				UID:     "randomuid",
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
				RelatedTasks: map[models.RelationKind][]*models.Task{
					models.RelationKindSubtask: {
						{
							UID: "randomuid_child",
						},
					},
				},
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With unsupported RELTYPE=SIBLING (must be ignored, not stored as parent)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
LAST-MODIFIED:00010101T000000
RELATED-TO;RELTYPE=SIBLING:randomuid_sibling
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Todo #1",
				UID:     "randomuid",
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
		{
			name: "With unsupported RELTYPE=DEPENDS-ON (must be ignored, not stored as parent)",
			args: args{content: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011204
SUMMARY:Todo #1
LAST-MODIFIED:00010101T000000
RELATED-TO;RELTYPE=DEPENDS-ON:randomuid_dep
END:VTODO
END:VCALENDAR`,
			},
			wantVTask: &models.Task{
				Title:   "Todo #1",
				UID:     "randomuid",
				Updated: time.Unix(1543626724, 0).In(config.GetTimeZone()),
			},
			wantProps: ParsedVTODOProperties{Title: true},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotProps, err := ParseTaskFromVTODO(tt.args.content)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseTaskFromVTODO() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if diff, equal := messagediff.PrettyDiff(got, tt.wantVTask); !equal {
				t.Errorf("ParseTaskFromVTODO()\n gotVTask = %v\n want %v\n diff = %s", got, tt.wantVTask, diff)
			}
			if diff, equal := messagediff.PrettyDiff(gotProps, tt.wantProps); !equal {
				t.Errorf("ParseTaskFromVTODO()\n gotProps = %v\n want %v\n diff = %s", gotProps, tt.wantProps, diff)
			}
		})
	}
}

func TestGetCaldavTodosForTasks(t *testing.T) {
	type args struct {
		list  *models.ProjectWithTasksAndBuckets
		tasks []*models.TaskWithComments
	}
	tests := []struct {
		name       string
		args       args
		wantCaldav string
	}{
		{
			name: "Format single Task as CalDAV",
			args: args{
				list: &models.ProjectWithTasksAndBuckets{
					Project: models.Project{
						Title: "List title",
					},
				},
				tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title:       "Task 1",
							UID:         "randomuid",
							Description: "Description",
							Priority:    3,
							Created:     time.Unix(1543626721, 0).In(config.GetTimeZone()),
							DueDate:     time.Unix(1543626722, 0).In(config.GetTimeZone()),
							StartDate:   time.Unix(1543626723, 0).In(config.GetTimeZone()),
							EndDate:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
							Updated:     time.Unix(1543626725, 0).In(config.GetTimeZone()),
							Done:        true,
							DoneAt:      time.Unix(1543626726, 0).In(config.GetTimeZone()),
							RepeatAfter: 86400,
							Labels: []*models.Label{
								{
									ID:    1,
									Title: "label1",
								},
								{
									ID:    2,
									Title: "label2",
								},
							},
							Reminders: []*models.TaskReminder{
								{
									Reminder: time.Unix(1543626730, 0).In(config.GetTimeZone()),
								},
								{
									Reminder:       time.Unix(1543626731, 0).In(config.GetTimeZone()),
									RelativePeriod: -3600,
									RelativeTo:     models.ReminderRelationDueDate,
								},
							},
						},
					},
				},
			},
			wantCaldav: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:List title
PRODID:-//Vikunja Todo App//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011205Z
SUMMARY:Task 1
DTSTART:20181201T011203Z
DTEND:20181201T011204Z
DESCRIPTION:Description
COMPLETED:20181201T011206Z
STATUS:COMPLETED
DUE:20181201T011202Z
CREATED:20181201T011201Z
PRIORITY:3
RRULE:FREQ=DAILY;INTERVAL=1
CATEGORIES:label1,label2
LAST-MODIFIED:20181201T011205Z
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20181201T011210Z
ACTION:DISPLAY
DESCRIPTION:Task 1
END:VALARM
BEGIN:VALARM
TRIGGER;RELATED=END:-PT1H0M0S
ACTION:DISPLAY
DESCRIPTION:Task 1
END:VALARM
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "Reopened repeating task with DoneAt set is not completed",
			args: args{
				list: &models.ProjectWithTasksAndBuckets{
					Project: models.Project{
						Title: "List title",
					},
				},
				tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title:       "Task 1",
							UID:         "randomuid",
							Done:        false,
							DoneAt:      time.Unix(1543626726, 0).In(config.GetTimeZone()),
							Created:     time.Unix(1543626721, 0).In(config.GetTimeZone()),
							Updated:     time.Unix(1543626725, 0).In(config.GetTimeZone()),
							DueDate:     time.Unix(1543626722, 0).In(config.GetTimeZone()),
							RepeatAfter: 86400,
						},
					},
				},
			},
			wantCaldav: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:List title
PRODID:-//Vikunja Todo App//EN
BEGIN:VTODO
UID:randomuid
DTSTAMP:20181201T011205Z
SUMMARY:Task 1
STATUS:NEEDS-ACTION
DUE:20181201T011202Z
CREATED:20181201T011201Z
RRULE:FREQ=DAILY;INTERVAL=1
LAST-MODIFIED:20181201T011205Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "Format Task with Related Tasks as CalDAV",
			args: args{
				list: &models.ProjectWithTasksAndBuckets{
					Project: models.Project{
						Title: "List title",
					},
				},
				tasks: []*models.TaskWithComments{
					{
						Task: models.Task{
							Title:       "Parent Task",
							UID:         "randomuid_parent",
							Description: "A parent task",
							Priority:    3,
							Created:     time.Unix(1543626721, 0).In(config.GetTimeZone()),
							Updated:     time.Unix(1543626725, 0).In(config.GetTimeZone()),
							RelatedTasks: map[models.RelationKind][]*models.Task{
								models.RelationKindSubtask: {
									{
										Title:       "Subtask 1",
										UID:         "randomuid_child_1",
										Description: "The first child task",
										Created:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
										Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
									},
									{
										Title:       "Subtask 2",
										UID:         "randomuid_child_2",
										Description: "The second child task",
										Created:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
										Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
									},
								},
							},
						},
					},
					{
						Task: models.Task{
							Title:       "Subtask 1",
							UID:         "randomuid_child_1",
							Description: "The first child task",
							Created:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
							Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
							RelatedTasks: map[models.RelationKind][]*models.Task{
								models.RelationKindParenttask: {
									{
										Title:       "Parent task",
										UID:         "randomuid_parent",
										Description: "A parent task",
										Priority:    3,
										Created:     time.Unix(1543626721, 0).In(config.GetTimeZone()),
										Updated:     time.Unix(1543626725, 0).In(config.GetTimeZone()),
									},
								},
							},
						},
					},
					{
						Task: models.Task{
							Title:       "Subtask 2",
							UID:         "randomuid_child_2",
							Description: "The second child task",
							Created:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
							Updated:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
							RelatedTasks: map[models.RelationKind][]*models.Task{
								models.RelationKindParenttask: {
									{
										Title:       "Parent task",
										UID:         "randomuid_parent",
										Description: "A parent task",
										Priority:    3,
										Created:     time.Unix(1543626721, 0).In(config.GetTimeZone()),
										Updated:     time.Unix(1543626725, 0).In(config.GetTimeZone()),
									},
								},
							},
						},
					},
				},
			},
			wantCaldav: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:List title
PRODID:-//Vikunja Todo App//EN
BEGIN:VTODO
UID:randomuid_parent
DTSTAMP:20181201T011205Z
SUMMARY:Parent Task
DESCRIPTION:A parent task
STATUS:NEEDS-ACTION
CREATED:20181201T011201Z
PRIORITY:3
LAST-MODIFIED:20181201T011205Z
RELATED-TO;RELTYPE=CHILD:randomuid_child_1
RELATED-TO;RELTYPE=CHILD:randomuid_child_2
END:VTODO
BEGIN:VTODO
UID:randomuid_child_1
DTSTAMP:20181201T011204Z
SUMMARY:Subtask 1
DESCRIPTION:The first child task
STATUS:NEEDS-ACTION
CREATED:20181201T011204Z
LAST-MODIFIED:20181201T011204Z
RELATED-TO;RELTYPE=PARENT:randomuid_parent
END:VTODO
BEGIN:VTODO
UID:randomuid_child_2
DTSTAMP:20181201T011204Z
SUMMARY:Subtask 2
DESCRIPTION:The second child task
STATUS:NEEDS-ACTION
CREATED:20181201T011204Z
LAST-MODIFIED:20181201T011204Z
RELATED-TO;RELTYPE=PARENT:randomuid_parent
END:VTODO
END:VCALENDAR`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := GetCaldavTodosForTasks(tt.args.list, tt.args.tasks)
			if diff, equal := messagediff.PrettyDiff(got, tt.wantCaldav); !equal {
				t.Errorf("GetCaldavTodosForTasks() gotVTask = %v, want %v, diff = %s", got, tt.wantCaldav, diff)
			}
		})
	}
}

func TestCaldavTimeToTimestamp_NoTZID(t *testing.T) {
	config.InitDefaultConfig()
	prop := ics.IANAProperty{BaseProperty: ics.BaseProperty{Value: "20181201T011204", ICalParameters: map[string][]string{}}}

	got := caldavTimeToTimestamp(prop)
	want := time.Date(2018, 12, 1, 1, 12, 4, 0, config.GetTimeZone())

	if !got.Equal(want) || got.Location().String() != config.GetTimeZone().String() {
		t.Fatalf("caldavTimeToTimestamp() = %v, want %v", got, want)
	}
}

func TestCaldavTimeToTimestamp_NonUTCServerTimezone(t *testing.T) {
	config.InitDefaultConfig()
	orig := config.ServiceTimeZone.GetString()
	config.ServiceTimeZone.Set("Europe/Berlin")
	defer config.ServiceTimeZone.Set(orig)

	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		value  string
		params map[string][]string
		want   time.Time
	}{
		{
			name:  "UTC",
			value: "20260914T050000Z",
			want:  time.Date(2026, 9, 14, 5, 0, 0, 0, time.UTC),
		},
		{
			name:  "floating",
			value: "20260914T050000",
			want:  time.Date(2026, 9, 14, 5, 0, 0, 0, berlin),
		},
		{
			name:   "TZID",
			value:  "20260914T050000",
			params: map[string][]string{"TZID": {"America/New_York"}},
			want:   time.Date(2026, 9, 14, 5, 0, 0, 0, newYork),
		},
		{
			name:   "UTC with TZID",
			value:  "20260914T050000Z",
			params: map[string][]string{"TZID": {"America/New_York"}},
			want:   time.Date(2026, 9, 14, 5, 0, 0, 0, time.UTC),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prop := ics.IANAProperty{BaseProperty: ics.BaseProperty{Value: tt.value, ICalParameters: tt.params}}
			got := caldavTimeToTimestamp(prop)
			if !got.Equal(tt.want) || got.Location().String() != "Europe/Berlin" {
				t.Fatalf("caldavTimeToTimestamp() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseTaskFromVTODO_UTCAlarmNonUTCServerTimezone(t *testing.T) {
	config.InitDefaultConfig()
	orig := config.ServiceTimeZone.GetString()
	config.ServiceTimeZone.Set("Europe/Berlin")
	defer config.ServiceTimeZone.Set(orig)

	task, _, err := ParseTaskFromVTODO(`BEGIN:VCALENDAR
VERSION:2.0
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randomuid
SUMMARY:Test
DUE;TZID=Europe/Berlin:20260914T070000
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20260914T050000Z
ACTION:DISPLAY
DESCRIPTION:Test
END:VALARM
END:VTODO
END:VCALENDAR`)
	if err != nil {
		t.Fatal(err)
	}

	want := time.Date(2026, 9, 14, 5, 0, 0, 0, time.UTC)
	if !task.DueDate.Equal(want) {
		t.Errorf("DueDate = %v, want %v", task.DueDate, want)
	}
	if len(task.Reminders) != 1 {
		t.Fatalf("got %d reminders, want 1", len(task.Reminders))
	}
	if !task.Reminders[0].Reminder.Equal(want) {
		t.Errorf("Reminder = %v, want %v", task.Reminders[0].Reminder, want)
	}
}
