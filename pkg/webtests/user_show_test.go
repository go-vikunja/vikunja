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
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/modules/auth/openid"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	apiv1 "code.vikunja.io/api/pkg/routes/api/v1"
	"code.vikunja.io/api/pkg/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserShow(t *testing.T) {
	t.Run("Normal test", func(t *testing.T) {
		rec, err := newTestRequestWithUser(t, http.MethodPost, apiv1.UserShow, &testuser1, "", nil, nil)
		require.NoError(t, err)
		assert.Contains(t, rec.Body.String(), `"id":1`)
		assert.Contains(t, rec.Body.String(), `"username":"user1"`)
		assert.Contains(t, rec.Body.String(), `"email":"user1@example.com"`)
	})
}

func TestUserShowPendingEmail(t *testing.T) {
	// One env for the whole test: setupTestEnv reloads the fixtures, which would
	// undo the pending email change between the two requests.
	e, err := setupTestEnv()
	require.NoError(t, err)

	config.MailerEnabled.Set(true)
	defer config.MailerEnabled.Set(false)

	show := func() string {
		c, rec := createRequest(e, http.MethodGet, "", nil, nil)
		addUserTokenToContext(t, &testuser1, c)
		require.NoError(t, apiv1.UserShow(c))
		return rec.Body.String()
	}

	assert.NotContains(t, show(), "pending_email")

	c, _ := createRequest(e, http.MethodPost, `{"new_email":"pending@example.com","password":"12345678"}`, nil, nil)
	addUserTokenToContext(t, &testuser1, c)
	require.NoError(t, apiv1.UpdateUserEmail(c))

	assert.Contains(t, show(), `"pending_email":"pending@example.com"`)
}

// Providers read from Redis have no connection yet and dial on every request.
func TestUserShowUnreachableProvider(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	config.AuthOpenIDEnabled.Set(true)
	baseDelay := utils.RetryBaseDelay
	utils.RetryBaseDelay = time.Millisecond
	t.Cleanup(func() {
		config.AuthOpenIDEnabled.Set(false)
		utils.RetryBaseDelay = baseDelay
	})
	require.NoError(t, keyvalue.Put("openid_providers", []*openid.Provider{
		{
			Name:            "unreachable",
			OriginalAuthURL: "http://127.0.0.1:1",
		},
	}))

	for _, path := range []string{"/api/v1/user", "/api/v2/user"} {
		rec := humaRequest(t, e, http.MethodGet, path, "", humaTokenFor(t, &testuser14), "")
		require.Equal(t, http.StatusOK, rec.Code, "%s body: %s", path, rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"auth_provider":""`)
	}
}
