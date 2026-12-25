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

	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTaskFromVTODOUnreadableProperties(t *testing.T) {
	parse := func(t *testing.T, lines string) unreadableProperties {
		t.Helper()
		todo, err := ParseTaskFromVTODO("BEGIN:VCALENDAR\r\nVERSION:2.0\r\nPRODID:-//test//EN\r\nBEGIN:VTODO\r\nUID:uid\r\nSUMMARY:Title\r\n" + lines + "END:VTODO\r\nEND:VCALENDAR\r\n")
		require.NoError(t, err)
		return todo.unreadable
	}

	tests := []struct {
		name  string
		lines string
		want  unreadableProperties
	}{
		{
			name: "absent",
		},
		{
			name:  "readable",
			lines: "DUE:20240506T070809Z\r\nDTSTART:20240501T070809Z\r\nDTEND:20240502T070809Z\r\nCOLOR:#ff0000\r\n",
		},
		{
			name:  "empty",
			lines: "DUE:\r\nDTSTART:\r\nDTEND:\r\nCOLOR:\r\n",
		},
		{
			name:  "garbage",
			lines: "DUE:garbage\r\nDTSTART:garbage\r\nDTEND:garbage\r\nCOLOR:notacolor\r\n",
			want: unreadableProperties{
				due:   true,
				start: true,
				end:   true,
				color: true,
			},
		},
		{
			name:  "zero DURATION",
			lines: "DTSTART:20240501T070809Z\r\nDURATION:PT0S\r\n",
			want:  unreadableProperties{end: true},
		},
		{
			name:  "DURATION",
			lines: "DTSTART:20240501T070809Z\r\nDURATION:PT1H\r\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, parse(t, tc.lines))
		})
	}
}

func TestOwnedRelations(t *testing.T) {
	t.Run("CHILD lines replace the subtasks", func(t *testing.T) {
		parsed := &models.Task{
			RelatedTasks: models.RelatedTaskMap{
				models.RelationKindSubtask: {
					{UID: "child-1"},
					{UID: "child-2"},
				},
			},
		}

		assert.Equal(t, map[models.RelationKind][]string{
			models.RelationKindParenttask: {},
			models.RelationKindSubtask: {
				"child-1",
				"child-2",
			},
		}, ownedRelations(parsed))
	})

	t.Run("PARENT lines replace the parent", func(t *testing.T) {
		parsed := &models.Task{
			RelatedTasks: models.RelatedTaskMap{
				models.RelationKindParenttask: {
					{UID: "parent"},
				},
			},
		}

		assert.Equal(t, map[models.RelationKind][]string{
			models.RelationKindParenttask: {"parent"},
		}, ownedRelations(parsed))
	})
}
