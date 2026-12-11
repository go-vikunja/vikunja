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
	"testing"
	"time"

	"code.vikunja.io/api/pkg/models"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/assert"
)

func TestParseTodos(t *testing.T) {
	type args struct {
		config *Config
		todos  []*Todo
	}
	tests := []struct {
		name            string
		args            args
		wantCaldavtasks string
	}{
		{
			name: "Test caldavparsing with multiline description",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
					Color:  "ffffff",
				},
				todos: []*Todo{
					{
						Summary:     "Todo #1",
						Description: `<p>Lorem Ipsum</p><p>Dolor sit amet</p>`,
						UID:         "randommduid",
						Timestamp:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Color:       "affffe",
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
X-APPLE-CALENDAR-COLOR:#ffffffFF
X-OUTLOOK-COLOR:#ffffffFF
X-FUNAMBOL-COLOR:#ffffffFF
COLOR:#ffffffFF
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
X-APPLE-CALENDAR-COLOR:#affffeFF
X-OUTLOOK-COLOR:#affffeFF
X-FUNAMBOL-COLOR:#affffeFF
COLOR:#affffeFF
DESCRIPTION:Lorem Ipsum\n\nDolor sit amet
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "Test caldavparsing with completed task",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:     "Todo #1",
						Description: "Lorem Ipsum",
						UID:         "randommduid",
						Timestamp:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Done:        true,
						Completed:   time.Unix(1543627824, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
COMPLETED:20181201T013024Z
STATUS:COMPLETED
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "with priority",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:     "Todo #1",
						Description: "Lorem Ipsum",
						UID:         "randommduid",
						Priority:    1,
						Timestamp:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
STATUS:NEEDS-ACTION
PRIORITY:9
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "with repeating monthly",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:     "Todo #1",
						Description: "Lorem Ipsum",
						UID:         "randommduid",
						Timestamp:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
						RepeatMode:  models.TaskRepeatModeMonth,
						DueDate:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
STATUS:NEEDS-ACTION
DUE:20181201T011204Z
RRULE:FREQ=MONTHLY;BYMONTHDAY=01
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "with repeat mode default",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:     "Todo #1",
						Description: "Lorem Ipsum",
						UID:         "randommduid",
						Timestamp:   time.Unix(1543626724, 0).In(config.GetTimeZone()),
						RepeatMode:  models.TaskRepeatModeDefault,
						DueDate:     time.Unix(1543626724, 0).In(config.GetTimeZone()),
						RepeatAfter: 435,
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
STATUS:NEEDS-ACTION
DUE:20181201T011204Z
RRULE:FREQ=SECONDLY;INTERVAL=435
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "with categories",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
					Color:  "ffffff",
				},
				todos: []*Todo{
					{
						Summary:    "Todo #1",
						UID:        "randommduid",
						Timestamp:  time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Color:      "affffe",
						Categories: []string{"label1", "label2"},
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
X-APPLE-CALENDAR-COLOR:#ffffffFF
X-OUTLOOK-COLOR:#ffffffFF
X-FUNAMBOL-COLOR:#ffffffFF
COLOR:#ffffffFF
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
X-APPLE-CALENDAR-COLOR:#affffeFF
X-OUTLOOK-COLOR:#affffeFF
X-FUNAMBOL-COLOR:#affffeFF
COLOR:#affffeFF
STATUS:NEEDS-ACTION
CATEGORIES:label1,label2
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "with alarm",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:   "Todo #1",
						UID:       "randommduid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Alarms: []Alarm{
							{
								Time: time.Unix(1543626724, 0).In(config.GetTimeZone()),
							},
							{
								Time:        time.Unix(1543626724, 0).In(config.GetTimeZone()),
								Description: "alarm description",
							},
							{
								Duration:   -2 * time.Hour,
								RelativeTo: "due_date",
							},
							{
								Duration:   1 * time.Hour,
								RelativeTo: "start_date",
							},
							{
								Duration:   time.Duration(0),
								RelativeTo: "end_date",
							},
						},
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20181201T011204Z
ACTION:DISPLAY
DESCRIPTION:Todo #1
END:VALARM
BEGIN:VALARM
TRIGGER;VALUE=DATE-TIME:20181201T011204Z
ACTION:DISPLAY
DESCRIPTION:alarm description
END:VALARM
BEGIN:VALARM
TRIGGER;RELATED=END:-PT2H0M0S
ACTION:DISPLAY
DESCRIPTION:Todo #1
END:VALARM
BEGIN:VALARM
TRIGGER;RELATED=START:PT1H0M0S
ACTION:DISPLAY
DESCRIPTION:Todo #1
END:VALARM
BEGIN:VALARM
TRIGGER;RELATED=END:PT0S
ACTION:DISPLAY
DESCRIPTION:Todo #1
END:VALARM
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "with related-to",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:     "Todo #1",
						Description: "Lorem Ipsum",
						UID:         "randommduid",
						Relations: []Relation{
							{
								Type: models.RelationKindParenttask,
								UID:  "parentuid",
							},
							{
								Type: models.RelationKindSubtask,
								UID:  "subtaskuid",
							},
						},
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Todo #1
DESCRIPTION:Lorem Ipsum
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
RELATED-TO;RELTYPE=PARENT:parentuid
RELATED-TO;RELTYPE=CHILD:subtaskuid
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "GHSA-2g7h-7rqr-9p4r: CRLF injection in Summary is escaped",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:   "Meeting\r\nATTACH:https://evil.com/malware.exe\r\nX-INJECTED:pwned",
						UID:       "randommduid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:Meeting\nATTACH:https://evil.com/malware.exe\nX-INJECTED:pwned
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "GHSA-2g7h-7rqr-9p4r: semicolons and commas in Summary are escaped",
			args: args{
				config: &Config{
					Name:   "te;st,ed",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:    "a;b,c\\d",
						UID:        "randommduid",
						Timestamp:  time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Categories: []string{"lab;el1", "lab,el2"},
						Organizer:  &user.User{Username: "al;ic,e"},
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:te\;st\,ed
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:randommduid
DTSTAMP:20181201T011204Z
SUMMARY:a\;b\,c\\d
STATUS:NEEDS-ACTION
ORGANIZER;CN=:al\;ic\,e
CATEGORIES:lab\;el1,lab\,el2
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "incomplete task has STATUS:NEEDS-ACTION",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:   "Pending task",
						UID:       "pending-uid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:pending-uid
DTSTAMP:20181201T011204Z
SUMMARY:Pending task
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "not done but with a completion timestamp has STATUS:NEEDS-ACTION",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:   "Reopened repeating task",
						UID:       "reopened-uid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Done:      false,
						Completed: time.Unix(1543627824, 0).In(config.GetTimeZone()),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:reopened-uid
DTSTAMP:20181201T011204Z
SUMMARY:Reopened repeating task
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "done without a completion timestamp omits COMPLETED",
			args: args{
				config: &Config{
					Name:   "test",
					ProdID: "RandomProdID which is not random",
				},
				todos: []*Todo{
					{
						Summary:   "Done task",
						UID:       "done-uid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Done:      true,
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:done-uid
DTSTAMP:20181201T011204Z
SUMMARY:Done task
STATUS:COMPLETED
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "end without due is written as DURATION, never DTEND",
			args: args{
				config: &Config{Name: "test", ProdID: "RandomProdID which is not random"},
				todos: []*Todo{
					{
						Summary:   "With an end",
						UID:       "end-uid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Start:     time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
						End:       time.Date(2026, 1, 1, 11, 30, 0, 0, time.UTC),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:end-uid
DTSTAMP:20181201T011204Z
SUMMARY:With an end
DTSTART:20260101T090000Z
DURATION:PT2H30M0S
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "end with due writes neither DTEND nor DURATION",
			args: args{
				config: &Config{Name: "test", ProdID: "RandomProdID which is not random"},
				todos: []*Todo{
					{
						Summary:   "With an end and a due date",
						UID:       "end-due-uid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
						Start:     time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
						End:       time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
						DueDate:   time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:end-due-uid
DTSTAMP:20181201T011204Z
SUMMARY:With an end and a due date
DTSTART:20260101T090000Z
STATUS:NEEDS-ACTION
DUE:20260101T090000Z
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
		{
			name: "end without start writes neither DTEND nor DURATION",
			args: args{
				config: &Config{Name: "test", ProdID: "RandomProdID which is not random"},
				todos: []*Todo{
					{
						Summary:   "End only",
						UID:       "end-only-uid",
						Timestamp: time.Unix(1543626724, 0).In(config.GetTimeZone()),
						End:       time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC),
					},
				},
			},
			wantCaldavtasks: `BEGIN:VCALENDAR
VERSION:2.0
X-PUBLISHED-TTL:PT4H
X-WR-CALNAME:test
PRODID:-//RandomProdID which is not random//EN
BEGIN:VTODO
UID:end-only-uid
DTSTAMP:20181201T011204Z
SUMMARY:End only
STATUS:NEEDS-ACTION
LAST-MODIFIED:00010101T000000Z
END:VTODO
END:VCALENDAR`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotCaldavtasks := ParseTodos(tt.args.config, tt.args.todos)
			assert.Equal(t, tt.wantCaldavtasks, gotCaldavtasks)
			assert.NotContains(t, gotCaldavtasks, "METHOD:")
		})
	}
}

func TestParseTodosRichTextDescription(t *testing.T) {
	cfg := &Config{Name: "test", ProdID: "Vikunja"}
	ts := time.Unix(1543626724, 0).In(config.GetTimeZone())

	t.Run("rich html serializes as markdown", func(t *testing.T) {
		out := ParseTodos(cfg, []*Todo{{
			Summary:   "Todo",
			UID:       "uid",
			Timestamp: ts,
			Description: `<p>Hello <strong>bold</strong> and <mention-user data-id="user1" data-label="User One">@User One</mention-user></p>` +
				`<ul data-type="taskList"><li data-checked="true" data-type="taskItem"><label><input type="checkbox" checked="checked"><span></span></label><div><p>done</p></div></li></ul>`,
		}})
		// iCal escapes the markdown's newlines as "\n".
		assert.Contains(t, out, `DESCRIPTION:Hello **bold** and @user1\n\n- [x] done`)
	})

	t.Run("empty html omits the description line", func(t *testing.T) {
		out := ParseTodos(cfg, []*Todo{{Summary: "Todo", UID: "uid", Timestamp: ts, Description: "<p></p>"}})
		assert.NotContains(t, out, "DESCRIPTION:")
	})

	t.Run("plain text description is unaffected", func(t *testing.T) {
		out := ParseTodos(cfg, []*Todo{{Summary: "Todo", UID: "uid", Timestamp: ts, Description: "just plain text"}})
		assert.Contains(t, out, "DESCRIPTION:just plain text")
	})
}

func TestGetCaldavColor(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain hex", "ff8800", "\nX-APPLE-CALENDAR-COLOR:#ff8800FF\nX-OUTLOOK-COLOR:#ff8800FF\nX-FUNAMBOL-COLOR:#ff8800FF\nCOLOR:#ff8800FF"},
		{"leading hash", "#ff8800", "\nX-APPLE-CALENDAR-COLOR:#ff8800FF\nX-OUTLOOK-COLOR:#ff8800FF\nX-FUNAMBOL-COLOR:#ff8800FF\nCOLOR:#ff8800FF"},
		{"mixed case", "AaBbCc", "\nX-APPLE-CALENDAR-COLOR:#AaBbCcFF\nX-OUTLOOK-COLOR:#AaBbCcFF\nX-FUNAMBOL-COLOR:#AaBbCcFF\nCOLOR:#AaBbCcFF"},
		{"CRLF injection stripped", "a\r\nB", "\nX-APPLE-CALENDAR-COLOR:#aBFF\nX-OUTLOOK-COLOR:#aBFF\nX-FUNAMBOL-COLOR:#aBFF\nCOLOR:#aBFF"},
		{"property injection stripped", "ff\r\nATTACH:https://evil.com", "\nX-APPLE-CALENDAR-COLOR:#ffAACecFF\nX-OUTLOOK-COLOR:#ffAACecFF\nX-FUNAMBOL-COLOR:#ffAACecFF\nCOLOR:#ffAACecFF"},
		{"non-hex chars dropped entirely", "zz!@#", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getCaldavColor(tt.in)
			assert.Equal(t, tt.want, got)
			// No output may ever contain CR or LF inside a property value.
			assert.NotContains(t, got, "\r")
		})
	}
}

func Test_formatDuration(t *testing.T) {
	tests := []struct {
		name string
		in   time.Duration
		want string
	}{
		{"whole hours", time.Hour, "1H0M0S"},
		{"hours and minutes", time.Hour + 30*time.Minute, "1H30M0S"},
		{"minutes only", 30 * time.Minute, "0H30M0S"},
		{"minutes only, not a round hour", 45 * time.Minute, "0H45M0S"},
		{"hours, minutes and seconds", 2*time.Hour + 15*time.Minute + 30*time.Second, "2H15M30S"},
		{"seconds only", 30 * time.Second, "0H0M30S"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, formatDuration(tt.in))
		})
	}
}

func TestEscapeICalText(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain ASCII", "Hello World", "Hello World"},
		{"backslash", `a\b`, `a\\b`},
		{"semicolon", "a;b", `a\;b`},
		{"comma", "a,b", `a\,b`},
		{"newline LF", "a\nb", `a\nb`},
		{"carriage return LF pair", "a\r\nb", `a\nb`},
		{"lone carriage return", "a\rb", `a\nb`},
		{"multiple specials", `a\;b,c` + "\n" + "d", `a\\\;b\,c\nd`},
		{"backslash-n in source stays separate", `a\nb`, `a\\nb`},
		{"advisory PoC (CRLF + ATTACH)", "Meeting\r\nATTACH:https://evil.com/malware.exe", `Meeting\nATTACH:https://evil.com/malware.exe`},
		{"colon is NOT escaped (not a TEXT special)", "a:b", "a:b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := escapeICalText(tt.in)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTodoDatesOverlaps(t *testing.T) {
	type span struct {
		start time.Time
		end   time.Time
	}
	day := func(d int) time.Time { return time.Date(2026, time.March, d, 12, 0, 0, 0, time.UTC) }
	// Ranges relative to a task living on days 10 to 12.
	var (
		before = span{
			start: day(1),
			end:   day(5),
		}
		after = span{
			start: day(20),
			end:   day(25),
		}
		around = span{
			start: day(9),
			end:   day(13),
		}
		inside = span{
			start: day(11),
			end:   time.Date(2026, time.March, 11, 18, 0, 0, 0, time.UTC),
		}
		untilDay = func(d int) span { return span{end: day(d)} }
		fromDay  = func(d int) span {
			return span{
				start: day(d),
				end:   time.Date(9999, time.December, 31, 23, 59, 59, 0, time.UTC),
			}
		}
		exactly10 = span{
			start: day(10),
			end:   day(10).Add(time.Second),
		}
	)

	tests := []struct {
		name string
		task models.Task
		in   []span
		out  []span
	}{
		{
			// DTSTART + DURATION: start <= DTSTART+DURATION and (end > DTSTART or end >= DTSTART+DURATION).
			name: "start and end",
			task: models.Task{
				StartDate: day(10),
				EndDate:   day(12),
			},
			in: []span{
				around,
				inside,
				untilDay(11),
				fromDay(11),
				fromDay(12),
				exactly10,
			},
			out: []span{
				before,
				after,
				untilDay(10),
				fromDay(13),
			},
		},
		{
			// DTSTART + DUE: (start < DUE or start <= DTSTART) and (end > DTSTART or end >= DUE).
			name: "start and due",
			task: models.Task{
				StartDate: day(10),
				DueDate:   day(12),
			},
			in: []span{
				around,
				inside,
				untilDay(11),
				fromDay(11),
				exactly10,
			},
			out: []span{
				before,
				after,
				untilDay(10),
				fromDay(12),
			},
		},
		{
			// The due date takes the place of the end date, like in the rendered VTODO.
			name: "start, due and end",
			task: models.Task{
				StartDate: day(10),
				DueDate:   day(12),
				EndDate:   day(20),
			},
			in: []span{
				around,
				fromDay(11),
			},
			out: []span{
				fromDay(12),
				after,
			},
		},
		{
			// DTSTART only: start <= DTSTART and end > DTSTART.
			name: "start only",
			task: models.Task{StartDate: day(10)},
			in: []span{
				around,
				untilDay(11),
				fromDay(10),
				exactly10,
			},
			out: []span{
				before,
				after,
				inside,
				untilDay(10),
				fromDay(11),
			},
		},
		{
			// An end before the start is no duration, so it counts as start only.
			name: "end before start",
			task: models.Task{
				StartDate: day(10),
				EndDate:   day(5),
			},
			in: []span{fromDay(10)},
			out: []span{
				inside,
				fromDay(11),
			},
		},
		{
			// DUE only: start < DUE and end >= DUE.
			name: "due only",
			task: models.Task{DueDate: day(12)},
			in: []span{
				around,
				untilDay(12),
				fromDay(11),
			},
			out: []span{
				before,
				after,
				inside,
				untilDay(11),
				fromDay(12),
			},
		},
		{
			name: "repeating, due only",
			task: models.Task{
				DueDate:     day(12),
				RepeatAfter: 7 * 24 * 3600,
			},
			in: []span{{
				start: day(18),
				end:   day(20),
			}},
			out: []span{before},
		},
		{
			name: "repeating monthly",
			task: models.Task{
				DueDate:    day(12),
				RepeatMode: models.TaskRepeatModeMonth,
			},
			in:  []span{after},
			out: []span{before},
		},
		{
			// An end without a start is no duration.
			name: "end only",
			task: models.Task{
				EndDate: day(12),
				Created: day(10),
			},
			in: []span{
				fromDay(1),
				untilDay(11),
			},
			out: []span{
				untilDay(10),
				before,
			},
		},
		{
			// COMPLETED + CREATED: (start <= CREATED or start <= COMPLETED) and (end >= CREATED or end >= COMPLETED).
			name: "completed and created",
			task: models.Task{
				Done:    true,
				DoneAt:  day(12),
				Created: day(10),
			},
			in: []span{
				around,
				inside,
				untilDay(10),
				fromDay(12),
			},
			out: []span{
				before,
				after,
				untilDay(9),
				fromDay(13),
			},
		},
		{
			// COMPLETED only: start <= COMPLETED and end >= COMPLETED.
			name: "completed only",
			task: models.Task{
				Done:   true,
				DoneAt: day(12),
			},
			in: []span{
				around,
				untilDay(12),
				fromDay(12),
			},
			out: []span{
				before,
				after,
				inside,
				untilDay(11),
				fromDay(13),
			},
		},
		{
			// CREATED only: end > CREATED.
			name: "created only",
			task: models.Task{Created: day(10)},
			in: []span{
				around,
				after,
				untilDay(11),
				fromDay(1),
			},
			out: []span{
				before,
				untilDay(10),
			},
		},
		{
			// A reopened task keeps its done date, but renders no COMPLETED.
			name: "done date of an open task",
			task: models.Task{
				DoneAt:  day(12),
				Created: day(10),
			},
			in:  []span{after},
			out: []span{before},
		},
		{
			name: "nothing",
			task: models.Task{},
			in: []span{
				before,
				after,
				around,
				untilDay(1),
				fromDay(30),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dates := TaskDates(&tc.task)
			for _, r := range tc.in {
				assert.True(t, dates.Overlaps(r.start, r.end), "%s - %s must match", r.start, r.end)
			}
			for _, r := range tc.out {
				assert.False(t, dates.Overlaps(r.start, r.end), "%s - %s must not match", r.start, r.end)
			}
		})
	}
}
