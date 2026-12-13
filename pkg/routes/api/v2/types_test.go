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

package apiv2

import (
	"net/http"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/models"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/conditional"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConditionalReadResponse_SameTimestampDifferentPayload(t *testing.T) {
	updated := time.Unix(1797068089, 0).UTC()
	task1 := &taskReadOneBody{
		Task: models.Task{
			ID:       1,
			Title:    "Task",
			Priority: 1,
			Updated:  updated,
		},
		MaxPermission: models.PermissionAdmin,
	}
	task2 := &taskReadOneBody{
		Task: models.Task{
			ID:       1,
			Title:    "Task",
			Priority: 2,
			Updated:  updated,
		},
		MaxPermission: models.PermissionAdmin,
	}

	resp1, err := conditionalReadResponse(&conditional.Params{}, task1, updated, int(models.PermissionAdmin))
	require.NoError(t, err)
	require.NotEmpty(t, resp1.ETag)

	resp2, err := conditionalReadResponse(&conditional.Params{}, task2, updated, int(models.PermissionAdmin))
	require.NoError(t, err)
	require.NotEmpty(t, resp2.ETag)

	assert.NotEqual(t, resp1.ETag, resp2.ETag, "distinct payloads with the same updated timestamp must produce distinct ETags")

	// Revalidating task2 with task1's ETag must return the updated payload rather than 304.
	staleParams := &conditional.Params{IfNoneMatch: []string{resp1.ETag}}
	revalidated, err := conditionalReadResponse(staleParams, task2, updated, int(models.PermissionAdmin))
	require.NoError(t, err)
	assert.Equal(t, resp2.ETag, revalidated.ETag)
	assert.Equal(t, int64(2), revalidated.Body.Priority)

	// Revalidating task1 with its own ETag must return 304 Not Modified.
	freshParams := &conditional.Params{IfNoneMatch: []string{resp1.ETag}}
	_, err = conditionalReadResponse(freshParams, task1, updated, int(models.PermissionAdmin))
	var statusErr huma.StatusError
	require.ErrorAs(t, err, &statusErr)
	assert.Equal(t, http.StatusNotModified, statusErr.GetStatus())

	// Different permissions on the same body must produce distinct ETags.
	readOnlyResp, err := conditionalReadResponse(&conditional.Params{}, task1, updated, int(models.PermissionRead))
	require.NoError(t, err)
	assert.NotEqual(t, resp1.ETag, readOnlyResp.ETag)
}
