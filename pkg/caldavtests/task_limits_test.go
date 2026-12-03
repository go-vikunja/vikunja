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
package caldavtests

import (
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/caldav"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/richtext"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPUTRejectsTooManyAlarms(t *testing.T) {
	e := setupTestEnv(t)

	builder := NewVTodo("too-many-alarms", "Too many alarms")
	for i := 0; i <= models.MaxRemindersPerTask; i++ {
		builder.AlarmAbsolute(time.Date(2030, 1, 1, 0, i, 0, 0, time.UTC))
	}

	rec := caldavPUT(t, e, "/dav/projects/36/too-many-alarms.ics", builder.Build())
	assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())

	rec = caldavRequest(t, e, http.MethodGet, "/dav/projects/36/too-many-alarms.ics", "", nil)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestPUTRejectsTooManyTableCells(t *testing.T) {
	e := setupTestEnv(t)

	// One delimiter row wider than the whole cell budget.
	table := "a\\n" + strings.Repeat("|", richtext.MaxTableCells) + "-"

	t.Run("create", func(t *testing.T) {
		rec := caldavPUT(t, e, "/dav/projects/36/too-many-cells.ics", NewVTodo("too-many-cells", "Too many cells").Description(table).Build())
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("update", func(t *testing.T) {
		const path = "/dav/projects/36/too-many-cells-update.ics"
		rec := caldavPUT(t, e, path, NewVTodo("too-many-cells-update", "Too many cells").Build())
		assert.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())

		rec = caldavPUT(t, e, path, NewVTodo("too-many-cells-update", "Too many cells").Description(table).Build())
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
}

// An unknown RELATED-TO uid becomes a placeholder titled after it.
func TestPUTRejectsRelationsFailingValidation(t *testing.T) {
	e := setupTestEnv(t)
	parent := strings.Repeat("p", models.MaxTaskTitleLength)

	rec := caldavPUT(t, e, "/dav/projects/36/overlong-relation.ics", NewVTodo("overlong-relation", "Overlong relation").RelatedToParent(parent).Build())
	assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())

	rec = caldavRequest(t, e, http.MethodGet, "/dav/projects/36/overlong-relation.ics", "", nil)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestPUTRejectsEmptySummary(t *testing.T) {
	e := setupTestEnv(t)

	t.Run("create", func(t *testing.T) {
		rec := caldavPUT(t, e, "/dav/projects/36/empty-summary.ics", NewVTodo("empty-summary", "").Build())
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		db.AssertMissing(t, "tasks", map[string]interface{}{"uid": "empty-summary"})
	})

	t.Run("update", func(t *testing.T) {
		const path = "/dav/projects/36/empty-summary-update.ics"
		rec := caldavPUT(t, e, path, NewVTodo("empty-summary-update", "Kept").Build())
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())

		rec = caldavPUT(t, e, path, NewVTodo("empty-summary-update", "").Build())
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		db.AssertExists(t, "tasks", map[string]interface{}{
			"uid":   "empty-summary-update",
			"title": "Kept",
		}, false)
	})
}

func TestPUTBodyLimits(t *testing.T) {
	var params strings.Builder
	params.WriteString("X-TEST")
	for i := range caldav.MaxPropertyParameters + 1 {
		params.WriteString(";P" + strconv.Itoa(i) + "=v")
	}
	tooManyParameters := NewVTodo("put-limits", "Limits").ExtraProp(params.String() + ":v").Build()
	oversized := NewVTodo("put-limits", "Limits").Description(strings.Repeat("a", caldav.MaxVCalendarSize)).Build()

	tests := []struct {
		name   string
		path   string
		body   string
		status int
	}{
		{
			name:   "too many property parameters",
			path:   "/dav/projects/36/put-limits.ics",
			body:   tooManyParameters,
			status: http.StatusBadRequest,
		},
		{
			name:   "too many property parameters on the collection",
			path:   "/dav/projects/36",
			body:   tooManyParameters,
			status: http.StatusBadRequest,
		},
		{
			name:   "oversized body",
			path:   "/dav/projects/36/put-limits.ics",
			body:   oversized,
			status: http.StatusRequestEntityTooLarge,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := setupTestEnv(t)

			rec := caldavPUT(t, e, tc.path, tc.body)

			assert.Equal(t, tc.status, rec.Code, "body: %s", rec.Body.String())
			db.AssertMissing(t, "tasks", map[string]interface{}{"uid": "put-limits"})
		})
	}
}
