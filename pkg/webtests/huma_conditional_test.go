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
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHuma_ETag(t *testing.T) {
	tests := []struct {
		path string
		user *user.User
		// Sees the same resource with another permission, so must get another ETag.
		otherUser *user.User
	}{
		{
			path:      "/api/v2/labels/4",
			user:      &testuser1,
			otherUser: &testuser2,
		},
		{
			path:      "/api/v2/teams/1",
			user:      &testuser1,
			otherUser: &testuser2,
		},
		{
			path:      "/api/v2/tasks/18/comments/6",
			user:      &testuser6,
			otherUser: &testuser1,
		},
		{
			path: "/api/v2/tasks/1",
			user: &testuser1,
		},
		{
			path: "/api/v2/tasks/1/references/1",
			user: &testuser1,
		},
		{
			path: "/api/v2/filters/1",
			user: &testuser1,
		},
		{
			path: "/api/v2/projects/1/views/1",
			user: &testuser1,
		},
		{
			path: "/api/v2/user/bots/23",
			user: &botOwnerA,
		},
	}
	e, err := setupTestEnv()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			token := humaTokenFor(t, tt.user)
			rec := humaRequest(t, e, http.MethodGet, tt.path, "", token, "")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			etag := rec.Header().Get("ETag")
			require.NotEmpty(t, etag, "GET must return an ETag header")

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("If-None-Match", etag)
			notModified := httptest.NewRecorder()
			e.ServeHTTP(notModified, req)
			require.Equal(t, http.StatusNotModified, notModified.Code, "body: %s", notModified.Body.String())

			if tt.otherUser == nil {
				return
			}
			other := humaRequest(t, e, http.MethodGet, tt.path, "", humaTokenFor(t, tt.otherUser), "")
			require.Equal(t, http.StatusOK, other.Code, "body: %s", other.Body.String())
			require.NotEmpty(t, other.Header().Get("ETag"))
			assert.NotEqual(t, etag, other.Header().Get("ETag"))
		})
	}
}

// Each row also proves that the resource's read body is accepted by its PUT,
// which is what AutoPatch sends.
func TestHuma_MergePatch(t *testing.T) {
	tests := []struct {
		path string
		user *user.User
		// Empty patches path itself, otherwise the resource this creates there.
		create string
		patch  string
		want   map[string]any
	}{
		{
			path:   "/api/v2/labels",
			user:   &testuser1,
			create: `{"title":"before","description":"keep me","hex_color":"112233"}`,
			patch:  `{"title":"after"}`,
			want: map[string]any{
				"title":       "after",
				"description": "keep me",
				"hex_color":   "112233",
			},
		},
		{
			path:   "/api/v2/projects/1/views",
			user:   &testuser1,
			create: `{"title":"before","view_kind":"table"}`,
			patch:  `{"title":"after"}`,
			want: map[string]any{
				"title":     "after",
				"view_kind": "table",
			},
		},
		{
			path:  "/api/v2/filters/1",
			user:  &testuser1,
			patch: `{"title":"patched"}`,
			want: map[string]any{
				"title": "patched",
			},
		},
		{
			path:   "/api/v2/user/bots",
			user:   &botOwnerA,
			create: `{"username":"bot-patch-target","name":"keep me"}`,
			patch:  `{"username":"bot-patched"}`,
			want: map[string]any{
				"username": "bot-patched",
				"name":     "keep me",
			},
		},
	}
	e, err := setupTestEnv()
	require.NoError(t, err)

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			token := humaTokenFor(t, tt.user)
			path := tt.path
			if tt.create != "" {
				rec := humaRequest(t, e, http.MethodPost, path, tt.create, token, "")
				require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
				var created struct {
					ID int64 `json:"id"`
				}
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
				path += "/" + strconv.FormatInt(created.ID, 10)
			}

			rec := humaRequest(t, e, http.MethodPatch, path, tt.patch, token, "application/merge-patch+json")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

			rec = humaRequest(t, e, http.MethodGet, path, "", token, "")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			var after map[string]any
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &after))
			for field, want := range tt.want {
				assert.Equal(t, want, after[field], field)
			}
		})
	}
}
