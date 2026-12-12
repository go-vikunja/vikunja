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

package webtests

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSavedFilterUser covers /filters/{filter}/users. Fixture: filter #1 is owned by
// testuser1 (saved_filters.yml) and shared with nobody. The whole test shares one Echo
// instance, so the subtests run in order: share with user2, use it as user2, remove it.
func TestSavedFilterUser(t *testing.T) {
	owner := webHandlerTestV2{
		user:     &testuser1,
		basePath: "/api/v2/filters/1/users",
		idParam:  "user",
		t:        t,
	}
	require.NoError(t, owner.ensureEnv())
	sharedUser := webHandlerTestV2{
		user:     &testuser2,
		basePath: "/api/v2/filters/1/users",
		idParam:  "user",
		t:        t,
		e:        owner.e,
	}
	sharedFilter := webHandlerTestV2{
		user:     &testuser2,
		basePath: "/api/v2/filters",
		idParam:  "filter",
		t:        t,
		e:        owner.e,
	}
	sharedProjects := webHandlerTestV2{
		user:     &testuser2,
		basePath: "/api/v2/projects",
		idParam:  "project",
		t:        t,
		e:        owner.e,
	}

	t.Run("Before sharing the filter is forbidden", func(t *testing.T) {
		_, err := sharedFilter.testReadOneWithUser(nil, map[string]string{"filter": "1"})
		require.Error(t, err)
		assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
	})

	t.Run("Create", func(t *testing.T) {
		t.Run("Forbidden - not owner", func(t *testing.T) {
			_, err := sharedUser.testCreateWithUser(nil, nil, `{"username":"user2"}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
		t.Run("Normal", func(t *testing.T) {
			rec, err := owner.testCreateWithUser(nil, nil, `{"username":"user2"}`)
			require.NoError(t, err)
			assert.Equal(t, http.StatusCreated, rec.Code)
			assert.Contains(t, rec.Body.String(), `"username":"user2"`)
		})
		t.Run("Twice", func(t *testing.T) {
			_, err := owner.testCreateWithUser(nil, nil, `{"username":"user2"}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusConflict, getHTTPErrorCode(err))
		})
		t.Run("With the owner", func(t *testing.T) {
			_, err := owner.testCreateWithUser(nil, nil, `{"username":"user1"}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusConflict, getHTTPErrorCode(err))
		})
		t.Run("Nonexisting user", func(t *testing.T) {
			_, err := owner.testCreateWithUser(nil, nil, `{"username":"nouser"}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))
		})
	})

	t.Run("ReadAll", func(t *testing.T) {
		t.Run("Owner", func(t *testing.T) {
			rec, err := owner.testReadAllWithUser(nil, nil)
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"username":"user2"`)
			assert.Contains(t, rec.Body.String(), `"total":1`)
		})
		t.Run("Forbidden - user the filter is shared with", func(t *testing.T) {
			_, err := sharedUser.testReadAllWithUser(nil, nil)
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
		t.Run("Shows no emails", func(t *testing.T) {
			rec, err := owner.testReadAllWithUser(nil, nil)
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"username":"user2"`)
			assert.NotContains(t, rec.Body.String(), `"email"`)
		})
		t.Run("Nonexisting filter", func(t *testing.T) {
			missing := webHandlerTestV2{
				user:     &testuser1,
				basePath: "/api/v2/filters/9999/users",
				t:        t,
				e:        owner.e,
			}
			_, err := missing.testReadAllWithUser(nil, nil)
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))
		})
	})

	t.Run("User the filter is shared with", func(t *testing.T) {
		t.Run("reads the filter read only", func(t *testing.T) {
			rec, err := sharedFilter.testReadOneWithUser(nil, map[string]string{"filter": "1"})
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"title":"testfilter1"`)
			assert.Contains(t, rec.Body.String(), `"max_permission":0`)
		})
		t.Run("sees it in the project list", func(t *testing.T) {
			rec, err := sharedProjects.testReadAllWithUser(nil, nil)
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"id":-2,`)
		})
		t.Run("may not change it", func(t *testing.T) {
			_, err := sharedFilter.testUpdateWithUser(nil, map[string]string{"filter": "1"},
				`{"title":"NewTitle","filters":{"filter":"done = true"}}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
		t.Run("may not delete it", func(t *testing.T) {
			_, err := sharedFilter.testDeleteWithUser(nil, map[string]string{"filter": "1"})
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
		t.Run("may not remove the share", func(t *testing.T) {
			_, err := sharedUser.testDeleteWithUser(nil, map[string]string{"user": "user2"})
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("Normal", func(t *testing.T) {
			rec, err := owner.testDeleteWithUser(nil, map[string]string{"user": "user2"})
			require.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, rec.Code)
		})
		t.Run("Not shared", func(t *testing.T) {
			_, err := owner.testDeleteWithUser(nil, map[string]string{"user": "user2"})
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))
		})
		t.Run("Filter is forbidden again", func(t *testing.T) {
			_, err := sharedFilter.testReadOneWithUser(nil, map[string]string{"filter": "1"})
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
	})
}
