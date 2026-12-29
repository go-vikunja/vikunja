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

package websocket

import (
	"encoding/json"
	"slices"
	"testing"

	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskChange_DeliveryFor(t *testing.T) {
	const (
		granted = models.ProjectReadAccessGranted
		bypass  = models.ProjectReadAccessAdminBypass
	)
	type access = map[int64]models.ProjectReadAccess

	created := taskChange{
		event:     recordCreated,
		taskID:    42,
		projectID: 12,
	}
	updated := taskChange{
		event:     recordUpdated,
		taskID:    42,
		projectID: 12,
	}
	deleted := taskChange{
		event:     recordDeleted,
		taskID:    42,
		projectID: 12,
	}
	moved := taskChange{
		event:             recordUpdated,
		taskID:            42,
		projectID:         12,
		previousProjectID: 11,
	}
	movedThenDeleted := taskChange{
		event:             recordDeleted,
		taskID:            42,
		projectID:         12,
		previousProjectID: 11,
	}
	movedBack := taskChange{
		event:             recordUpdated,
		taskID:            42,
		projectID:         12,
		previousProjectID: 12,
	}

	tests := []struct {
		name     string
		change   taskChange
		scopes   []string
		access   access
		expected *recordDelivery
	}{
		// Without a move
		{
			name:   "created, following the project",
			change: created,
			scopes: []string{"project:12"},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordCreated,
				projectID: 12,
			},
		},
		{
			name:   "updated, following the project",
			change: updated,
			scopes: []string{"project:12"},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "updated, following the task",
			change: updated,
			scopes: []string{"task:42"},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "updated, following all tasks",
			change: updated,
			scopes: []string{"tasks"},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "updated, following it three ways",
			change: updated,
			scopes: []string{
				"tasks",
				"project:12",
				"task:42",
			},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "deleted, following the task",
			change: deleted,
			scopes: []string{"task:42"},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 12,
			},
		},
		{
			name:   "no subscription",
			change: updated,
			access: access{12: granted},
		},
		{
			name:   "other scopes only",
			change: updated,
			scopes: []string{
				"project:99",
				"task:43",
				"projects",
				"notification.created",
			},
			access: access{12: granted},
		},
		{
			name:   "updated without access",
			change: updated,
			scopes: []string{
				"tasks",
				"project:12",
				"task:42",
			},
			access: access{},
		},
		{
			name:   "deleted without access",
			change: deleted,
			scopes: []string{
				"tasks",
				"project:12",
				"task:42",
			},
			access: access{},
		},
		{
			name:   "access to an unrelated project only",
			change: updated,
			scopes: []string{
				"tasks",
				"project:12",
			},
			access: access{99: granted},
		},

		// Instance admins
		{
			name:   "admin bypass does not reach the tasks scope",
			change: updated,
			scopes: []string{"tasks"},
			access: access{12: bypass},
		},
		{
			name:   "admin bypass reaches an open project",
			change: updated,
			scopes: []string{
				"tasks",
				"project:12",
			},
			access: access{12: bypass},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "admin bypass reaches an open task",
			change: updated,
			scopes: []string{"task:42"},
			access: access{12: bypass},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},

		// Moved from 11 to 12
		{
			name:   "moved, following both",
			change: moved,
			scopes: []string{
				"project:11",
				"project:12",
			},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "moved, following all tasks",
			change: moved,
			scopes: []string{"tasks"},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "moved, following the task",
			change: moved,
			scopes: []string{"task:42"},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "moved, following the destination",
			change: moved,
			scopes: []string{"project:12"},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordCreated,
				projectID: 12,
			},
		},
		{
			name:   "moved, following the destination and the task",
			change: moved,
			scopes: []string{
				"project:12",
				"task:42",
			},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
		{
			name:   "moved, following the source",
			change: moved,
			scopes: []string{"project:11"},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 11,
			},
		},
		{
			name:   "moved in from an unreadable project",
			change: moved,
			scopes: []string{
				"tasks",
				"project:11",
			},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordCreated,
				projectID: 12,
			},
		},
		{
			name:   "moved out to an unreadable project",
			change: moved,
			scopes: []string{
				"tasks",
				"project:12",
			},
			access: access{11: granted},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 11,
			},
		},
		{
			name:   "moved out of reach of an open task",
			change: moved,
			scopes: []string{"task:42"},
			access: access{11: granted},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 11,
			},
		},
		{
			name:   "moved between unreadable projects",
			change: moved,
			scopes: []string{
				"tasks",
				"task:42",
				"project:11",
				"project:12",
			},
			access: access{},
		},
		{
			name:   "moved into a project only the admin bypass reads",
			change: moved,
			scopes: []string{"tasks"},
			access: access{
				11: granted,
				12: bypass,
			},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 11,
			},
		},

		// The state overtook the event
		{
			name:   "moved then deleted, following the source",
			change: movedThenDeleted,
			scopes: []string{"project:11"},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 11,
			},
		},
		{
			name:   "moved then deleted, following the destination",
			change: movedThenDeleted,
			scopes: []string{"project:12"},
			access: access{
				11: granted,
				12: granted,
			},
			expected: &recordDelivery{
				event:     recordDeleted,
				projectID: 12,
			},
		},
		{
			name:   "moved away and back",
			change: movedBack,
			scopes: []string{"project:12"},
			access: access{12: granted},
			expected: &recordDelivery{
				event:     recordUpdated,
				projectID: 12,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			delivery, deliver := tt.change.deliveryFor(func(scope string) bool {
				return slices.Contains(tt.scopes, scope)
			}, tt.access)

			if tt.expected == nil {
				assert.False(t, deliver)
				return
			}
			require.True(t, deliver)
			assert.Equal(t, *tt.expected, delivery)
		})
	}
}

func TestTaskChange_Scopes(t *testing.T) {
	assert.ElementsMatch(t, []string{
		"tasks",
		"task:42",
		"project:12",
	}, taskChange{
		taskID:    42,
		projectID: 12,
	}.scopes())
	assert.ElementsMatch(t, []string{
		"tasks",
		"task:42",
		"project:12",
		"project:11",
	}, taskChange{
		taskID:            42,
		projectID:         12,
		previousProjectID: 11,
	}.scopes())
}

func TestRecordMessage_JSON(t *testing.T) {
	marshal := func(t *testing.T, m RecordMessage) string {
		t.Helper()
		raw, err := json.Marshal(m)
		require.NoError(t, err)
		return string(raw)
	}

	t.Run("deletion carries nothing else", func(t *testing.T) {
		assert.JSONEq(t, `{"resource":"task","id":42,"project_id":12}`, marshal(t, RecordMessage{
			Resource:  resourceTask,
			ID:        42,
			ProjectID: 12,
		}))
	})

	t.Run("an update keeps empty placements", func(t *testing.T) {
		assert.JSONEq(t, `{"resource":"task","id":42,"project_id":12,"record":{},"placements":[],"changed_fields":["title"]}`, marshal(t, RecordMessage{
			Resource:      resourceTask,
			ID:            42,
			ProjectID:     12,
			Record:        struct{}{},
			Placements:    []*models.TaskPlacement{},
			ChangedFields: []string{"title"},
		}))
	})

	t.Run("a comment count of zero is sent", func(t *testing.T) {
		count := int64(0)
		assert.JSONEq(t, `{"resource":"comment","id":17,"task_id":42,"comment_count":0}`, marshal(t, RecordMessage{
			Resource:     resourceComment,
			ID:           17,
			TaskID:       42,
			CommentCount: &count,
		}))
	})
}
