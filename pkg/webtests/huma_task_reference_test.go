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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type taskReferenceJSON struct {
	ID     int64  `json:"id"`
	TaskID int64  `json:"task_id"`
	URL    string `json:"url"`
	Title  string `json:"title"`
	Status *struct {
		Label string `json:"label"`
		Tone  string `json:"tone"`
	} `json:"status"`
	CreatedBy *struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	} `json:"created_by"`
	MaxPermission *int `json:"max_permission"`
}

func decodeTaskReferences(t *testing.T, rec *httptest.ResponseRecorder) []taskReferenceJSON {
	t.Helper()
	var body struct {
		Items []taskReferenceJSON `json:"items"`
		Total int64               `json:"total"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body), rec.Body.String())
	return body.Items
}

func decodeTaskReference(t *testing.T, rec *httptest.ResponseRecorder) taskReferenceJSON {
	t.Helper()
	var ref taskReferenceJSON
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &ref), rec.Body.String())
	return ref
}

func linkShareToken(t *testing.T, id int64, hash string, projectID int64, permission models.Permission) string {
	t.Helper()
	token, err := auth.NewLinkShareJWTAuthtoken(&models.LinkSharing{
		ID:          id,
		Hash:        hash,
		ProjectID:   projectID,
		Permission:  permission,
		SharingType: models.SharingTypeWithoutPassword,
		SharedByID:  1,
	})
	require.NoError(t, err)
	return token
}

func TestHumaTaskReference(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	owner := humaTokenFor(t, &testuser1)
	stranger := humaTokenFor(t, &testuser6)

	t.Run("ReadAll", func(t *testing.T) {
		t.Run("Normal", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references", "", owner, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			refs := decodeTaskReferences(t, rec)
			require.Len(t, refs, 2)
			assert.Equal(t, "https://github.com/go-vikunja/vikunja/pull/1", refs[0].URL)
			require.NotNil(t, refs[0].Status)
			assert.Equal(t, "open", refs[0].Status.Label)
			assert.Equal(t, "info", refs[0].Status.Tone)
			assert.Nil(t, refs[1].Status)
			require.NotNil(t, refs[0].CreatedBy)
			assert.Equal(t, "user1", refs[0].CreatedBy.Username)
			assert.NotContains(t, rec.Body.String(), "sentry.io", "references of other tasks must not leak in")
		})
		t.Run("Forbidden", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references", "", stranger, "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
		t.Run("Read-only link share", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references", "", linkShareToken(t, 1, "test", 1, models.PermissionRead), "")
			assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		})
	})

	t.Run("ReadOne", func(t *testing.T) {
		t.Run("Normal", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references/1", "", owner, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			ref := decodeTaskReference(t, rec)
			assert.Equal(t, int64(1), ref.ID)
			require.NotNil(t, ref.MaxPermission)
			etag := rec.Header().Get("ETag")
			require.NotEmpty(t, etag)

			req := httptest.NewRequest(http.MethodGet, "/api/v2/tasks/1/references/1", nil)
			req.Header.Set("Authorization", "Bearer "+owner)
			req.Header.Set("If-None-Match", etag)
			notModified := httptest.NewRecorder()
			e.ServeHTTP(notModified, req)
			assert.Equal(t, http.StatusNotModified, notModified.Code)
		})
		t.Run("Reference of another task", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references/3", "", owner, "")
			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
		t.Run("Forbidden", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references/1", "", stranger, "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
	})

	t.Run("Upsert", func(t *testing.T) {
		t.Run("Creates, then updates the same normalized url", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/2/references",
				`{"url":"https://GitHub.com:443/go-vikunja/vikunja/pull/9","title":"PR 9","provider":"GitHub","kind":"pull_request","status":{"label":"open"}}`, owner, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			created := decodeTaskReference(t, rec)
			assert.NotZero(t, created.ID)
			assert.Equal(t, int64(2), created.TaskID)
			assert.Equal(t, "https://github.com/go-vikunja/vikunja/pull/9", created.URL)
			require.NotNil(t, created.Status)
			assert.Equal(t, "neutral", created.Status.Tone)
			require.NotNil(t, created.CreatedBy)
			assert.Equal(t, int64(1), created.CreatedBy.ID)

			rec = humaRequest(t, e, http.MethodPut, "/api/v2/tasks/2/references",
				`{"url":"https://github.com/go-vikunja/vikunja/pull/9","title":"PR 9","status":{"label":"merged","tone":"success"}}`, owner, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			updated := decodeTaskReference(t, rec)
			assert.Equal(t, created.ID, updated.ID)
			assert.Equal(t, "success", updated.Status.Tone)

			rec = humaRequest(t, e, http.MethodGet, "/api/v2/tasks/2/references", "", owner, "")
			require.Equal(t, http.StatusOK, rec.Code)
			assert.Len(t, decodeTaskReferences(t, rec), 1)
		})
		t.Run("Task id comes from the path", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/2/references",
				`{"task_id":14,"id":3,"url":"https://example.com/path-wins","title":"x"}`, owner, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			ref := decodeTaskReference(t, rec)
			assert.Equal(t, int64(2), ref.TaskID)
			assert.NotEqual(t, int64(3), ref.ID)
			db.AssertExists(t, "task_references", map[string]interface{}{"id": 3, "task_id": 14, "title": "Crash on save"}, false)
		})
		t.Run("Invalid url", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"ftp://example.com/x","title":"x"}`, owner, "")
			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
			assert.Contains(t, rec.Body.String(), `"location":"body.url"`)
		})
		t.Run("Missing title", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"https://example.com/x"}`, owner, "")
			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
		})
		t.Run("Status tone without a label", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"https://example.com/x","title":"x","status":{"tone":"success"}}`, owner, "")
			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
		})
		t.Run("Unknown tone", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"https://example.com/x","title":"x","status":{"label":"x","tone":"purple"}}`, owner, "")
			assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
		})
		t.Run("Forbidden", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"https://example.com/x","title":"x"}`, stranger, "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
		t.Run("Nonexisting task", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/99999/references", `{"url":"https://example.com/x","title":"x"}`, owner, "")
			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
		t.Run("Read-only link share", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"https://example.com/x","title":"x"}`, linkShareToken(t, 1, "test", 1, models.PermissionRead), "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
		t.Run("Writable link share", func(t *testing.T) {
			// Link shares cannot push references even with write access.
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/13/references", `{"url":"https://example.com/from-share","title":"x"}`, linkShareToken(t, 2, "test2", 2, models.PermissionWrite), "")
			assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
			db.AssertMissing(t, "task_references", map[string]interface{}{"url": "https://example.com/from-share"})
		})
		t.Run("No PATCH and no POST", func(t *testing.T) {
			for _, method := range []string{http.MethodPatch, http.MethodPost} {
				rec := humaRequest(t, e, method, "/api/v2/tasks/1/references", `{"url":"https://example.com/x","title":"x"}`, owner, "application/merge-patch+json")
				assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, method)
			}
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("Forbidden", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodDelete, "/api/v2/tasks/1/references/2", "", stranger, "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
		t.Run("Read-only link share", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodDelete, "/api/v2/tasks/1/references/2", "", linkShareToken(t, 1, "test", 1, models.PermissionRead), "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
		})
		t.Run("Writable link share", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/13/references", `{"url":"https://example.com/shared","title":"x"}`, humaTokenFor(t, &user.User{ID: 3}), "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			ref := decodeTaskReference(t, rec)

			rec = humaRequest(t, e, http.MethodDelete, fmt.Sprintf("/api/v2/tasks/13/references/%d", ref.ID), "", linkShareToken(t, 2, "test2", 2, models.PermissionWrite), "")
			assert.Equal(t, http.StatusForbidden, rec.Code)
			db.AssertExists(t, "task_references", map[string]interface{}{"id": ref.ID}, false)
		})
		t.Run("Reference of another task", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodDelete, "/api/v2/tasks/1/references/3", "", owner, "")
			assert.Equal(t, http.StatusNotFound, rec.Code)
			db.AssertExists(t, "task_references", map[string]interface{}{"id": 3}, false)
		})
		t.Run("Normal", func(t *testing.T) {
			rec := humaRequest(t, e, http.MethodDelete, "/api/v2/tasks/1/references/2", "", owner, "")
			assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
			db.AssertMissing(t, "task_references", map[string]interface{}{"id": 2})

			rec = humaRequest(t, e, http.MethodDelete, "/api/v2/tasks/1/references/2", "", owner, "")
			assert.Equal(t, http.StatusNotFound, rec.Code)
		})
	})
}

func TestHumaTaskReference_APITokenScopes(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	routes := map[string]tokenRoute{
		"read_all": {http.MethodGet, "/api/v2/tasks/:task/references"},
		"update":   {http.MethodPut, "/api/v2/tasks/:task/references"},
		"read_one": {http.MethodGet, "/api/v2/tasks/:task/references/:reference"},
		"delete":   {http.MethodDelete, "/api/v2/tasks/:task/references/:reference"},
	}
	for perm := range routes {
		t.Run(perm, func(t *testing.T) {
			token := &models.APIToken{APIPermissions: models.APIPermissions{"tasks_references": {perm}}}
			for otherPerm, other := range routes {
				c := e.NewContext(httptest.NewRequest(other.Method, other.Path, nil), httptest.NewRecorder())
				assert.Equal(t, otherPerm == perm, models.CanDoAPIRoute(c, token), "%s %s", other.Method, other.Path)
			}
		})
	}

	t.Run("an integration token can upsert but not delete", func(t *testing.T) {
		const cleartext = "tk_task_references_integration_00000001"
		const salt = "refsalt"
		token := &models.APIToken{
			Title:          "integration",
			TokenSalt:      salt,
			TokenHash:      models.HashToken(cleartext, salt),
			TokenLastEight: cleartext[len(cleartext)-8:],
			APIPermissions: models.APIPermissions{"tasks_references": {"update", "read_all"}},
			ExpiresAt:      time.Now().Add(24 * time.Hour),
			OwnerID:        1,
		}
		s := db.NewSession()
		_, err := s.Nullable("token_sha256").Insert(token)
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		_ = s.Close()

		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/1/references", `{"url":"https://ci.example.com/runs/1","title":"CI"}`, cleartext, "")
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		rec = humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1/references", "", cleartext, "")
		assert.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		rec = humaRequest(t, e, http.MethodDelete, "/api/v2/tasks/1/references/1", "", cleartext, "")
		assert.Equal(t, http.StatusUnauthorized, rec.Code, rec.Body.String())
	})
}
