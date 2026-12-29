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

func TestConditionalReadResponseSameSecondWrites(t *testing.T) {
	updated := time.Unix(1797068089, 0)
	before := &taskReadOneBody{Task: models.Task{ID: 1, Priority: 1, Updated: updated}}
	after := &taskReadOneBody{Task: models.Task{ID: 1, Priority: 2, Updated: updated}}

	stale, err := conditionalReadResponse(&conditional.Params{}, before, updated)
	require.NoError(t, err)
	fresh, err := conditionalReadResponse(&conditional.Params{IfNoneMatch: []string{stale.ETag}}, after, updated)
	require.NoError(t, err, "a changed body must not revalidate as 304")
	assert.NotEqual(t, stale.ETag, fresh.ETag)

	_, err = conditionalReadResponse(&conditional.Params{IfNoneMatch: []string{fresh.ETag}}, after, updated)
	var statusErr huma.StatusError
	require.ErrorAs(t, err, &statusErr)
	assert.Equal(t, http.StatusNotModified, statusErr.GetStatus())
}
