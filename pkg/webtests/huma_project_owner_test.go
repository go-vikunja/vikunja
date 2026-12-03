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
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProjectTransferOwnerV2 covers PUT /projects/{id}/owner. Project 3 is owned
// by user 3 and shared directly (read) with users 1 and 2.
func TestProjectTransferOwnerV2(t *testing.T) {
	owner := &user.User{ID: 3, Username: "user3", Issuer: "local"}
	put := func(t *testing.T, path, body string, u *user.User) (int, string) {
		t.Helper()
		e, err := setupTestEnv()
		require.NoError(t, err)
		rec := humaRequest(t, e, http.MethodPut, path, body, humaTokenFor(t, u), "")
		return rec.Code, rec.Body.String()
	}
	errorCode := func(t *testing.T, body string) int {
		t.Helper()
		var resp struct {
			Code int `json:"code"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &resp))
		return resp.Code
	}

	t.Run("owner transfers to a direct share", func(t *testing.T) {
		code, body := put(t, "/api/v2/projects/3/owner", `{"owner_id":2}`, owner)
		require.Equal(t, http.StatusOK, code, body)

		var resp struct {
			OwnerID int64 `json:"owner_id"`
			Owner   struct {
				ID int64 `json:"id"`
			} `json:"owner"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &resp))
		assert.Equal(t, int64(2), resp.Owner.ID)

		s := db.NewSession()
		defer s.Close()
		p, err := models.GetProjectSimpleByID(s, 3)
		require.NoError(t, err)
		assert.Equal(t, int64(2), p.OwnerID)
		var old models.ProjectUser
		ok, err := s.Where("project_id = 3 AND user_id = 3").Get(&old)
		require.NoError(t, err)
		require.True(t, ok)
		assert.Equal(t, models.PermissionAdmin, old.Permission)
	})

	t.Run("project admin who is not the owner gets 403", func(t *testing.T) {
		// user 13 holds an admin share on project 29
		code, _ := put(t, "/api/v2/projects/29/owner", `{"owner_id":12}`, &user.User{ID: 13, Username: "user13", Issuer: "local"})
		assert.Equal(t, http.StatusForbidden, code)
	})

	t.Run("write member gets 403", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/10/owner", `{"owner_id":1}`, &testuser1)
		assert.Equal(t, http.StatusForbidden, code)
	})

	t.Run("link share gets 403", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		tok, err := auth.NewLinkShareJWTAuthtoken(&models.LinkSharing{
			ID: 1, Hash: "test", ProjectID: 3, Permission: models.PermissionAdmin,
			SharingType: models.SharingTypeWithoutPassword, SharedByID: 3,
		})
		require.NoError(t, err)
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/projects/3/owner", `{"owner_id":2}`, tok, "")
		assert.Equal(t, http.StatusForbidden, rec.Code, rec.Body.String())
	})

	t.Run("nonexistent project gets 404", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/99999/owner", `{"owner_id":2}`, owner)
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("owner_id below 1 gets 422", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/3/owner", `{"owner_id":0}`, owner)
		assert.Equal(t, http.StatusUnprocessableEntity, code)
	})

	t.Run("nonexistent target user gets 404", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/3/owner", `{"owner_id":99999}`, owner)
		assert.Equal(t, http.StatusNotFound, code)
	})

	t.Run("target without a direct share gets 412 with code 3022", func(t *testing.T) {
		code, body := put(t, "/api/v2/projects/3/owner", `{"owner_id":6}`, owner)
		assert.Equal(t, http.StatusPreconditionFailed, code, body)
		assert.Equal(t, models.ErrCodeOwnerTransferTargetNotShared, errorCode(t, body))
	})

	t.Run("transfer to yourself gets 400", func(t *testing.T) {
		code, body := put(t, "/api/v2/projects/3/owner", `{"owner_id":3}`, owner)
		assert.Equal(t, http.StatusBadRequest, code, body)
		assert.Equal(t, models.ErrCodeInvalidData, errorCode(t, body))
	})

	t.Run("bot target gets 400", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/44/owner", `{"owner_id":23}`, &testuser21)
		assert.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("disabled target gets 412", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/3/owner", `{"owner_id":17}`, owner)
		assert.Equal(t, http.StatusPreconditionFailed, code)
	})

	t.Run("target scheduled for deletion gets 400", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/3/owner", `{"owner_id":20}`, owner)
		assert.Equal(t, http.StatusBadRequest, code)
	})

	t.Run("default project gets 412 with code 3023", func(t *testing.T) {
		// Project 4 is user 3's default project. Share it first so the target check cannot be what refuses.
		e, err := setupTestEnv()
		require.NoError(t, err)
		s := db.NewSession()
		_, err = s.Insert(&models.ProjectUser{ProjectID: 4, UserID: 2})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()

		rec := humaRequest(t, e, http.MethodPut, "/api/v2/projects/4/owner", `{"owner_id":2}`, humaTokenFor(t, owner), "")
		assert.Equal(t, http.StatusPreconditionFailed, rec.Code, rec.Body.String())
		assert.Equal(t, models.ErrCodeCannotTransferDefaultProject, errorCode(t, rec.Body.String()))
	})

	t.Run("saved filter pseudo project gets 403", func(t *testing.T) {
		code, _ := put(t, "/api/v2/projects/-2/owner", `{"owner_id":2}`, &testuser1)
		assert.Equal(t, http.StatusForbidden, code)
	})
}
