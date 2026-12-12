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
	"net/url"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestHumaUserSearch covers the global user search. Emails must never leak.
func TestHumaUserSearch(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	token := humaTokenFor(t, &testuser1)

	t.Run("Search by username", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/users?q=user2", "", token, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

		usernames, emails := usersFromSearch(t, rec.Body.Bytes())
		assert.Contains(t, usernames, "user2")
		for _, em := range emails {
			assert.Empty(t, em, "user search must never return email addresses")
		}
	})
	t.Run("Unauthenticated", func(t *testing.T) {
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/users?q=user2", "", "", "")
		assert.Equal(t, http.StatusUnauthorized, rec.Code, "body: %s", rec.Body.String())
	})
}

// TestHumaProjectUserSearch covers the per-project user search used for share
// autocomplete. It requires read access to the project.
func TestHumaProjectUserSearch(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	token := humaTokenFor(t, &testuser1)

	t.Run("Owned project", func(t *testing.T) {
		// testuser1 owns project 1.
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/projects/1/users/search", "", token, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"items"`)
	})
	t.Run("Forbidden - no access", func(t *testing.T) {
		// project 2 is owned by user3; testuser1 has no access.
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/projects/2/users/search", "", token, "")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
	t.Run("Nonexistent project", func(t *testing.T) {
		// CanRead surfaces ErrProjectDoesNotExist (404), not a bare forbidden.
		rec := humaRequest(t, e, http.MethodGet, "/api/v2/projects/99999/users/search", "", token, "")
		assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
	})
}

func usersFromSearch(t *testing.T, body []byte) (usernames, emails []string) {
	t.Helper()
	var resp struct {
		Items []struct {
			Username string `json:"username"`
			Email    string `json:"email"`
		} `json:"items"`
	}
	require.NoError(t, json.Unmarshal(body, &resp), "search body must be a paginated envelope: %s", string(body))
	for _, it := range resp.Items {
		usernames = append(usernames, it.Username)
		emails = append(emails, it.Email)
	}
	return usernames, emails
}

// Exercise stored directory data through the actual v2 handlers, including
// same-name employees, username lookups and project visibility.
func TestHumaEmployeeDirectorySearch(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	defer s.Close()
	for _, entry := range []struct {
		id           int64
		number       string
		discoverable bool
	}{
		{1, "STAFF_001", true},
		{2, "STAFF_002", true},
		{3, "PRIVATE-003", false},
	} {
		_, err = s.ID(entry.id).Cols("name", "employee_number", "discoverable_by_name").Update(&user.User{
			Name: "王伟", EmployeeNumber: &entry.number, DiscoverableByName: entry.discoverable,
		})
		require.NoError(t, err)
	}
	require.NoError(t, s.Commit())
	token := humaTokenFor(t, &testuser1)

	type entry struct {
		Name           string `json:"name"`
		EmployeeNumber string `json:"employee_number"`
		Email          string `json:"email"`
	}
	search := func(path, q string) []entry {
		t.Helper()
		rec := humaRequest(t, e, http.MethodGet, path+"?q="+url.QueryEscape(q), "", token, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var body struct {
			Items []entry `json:"items"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		return body.Items
	}
	const global = "/api/v2/users"
	const project = "/api/v2/projects/1/users/search"
	assert.ElementsMatch(t, []entry{{"王伟", "STAFF_001", ""}, {"王伟", "STAFF_002", ""}}, search(global, "王"))
	assert.Equal(t, []entry{{"王伟", "STAFF_002", ""}}, search(global, " staff_002 "))
	assert.Empty(t, search(global, "PRIVATE-003"))
	assert.Equal(t, []entry{{"王伟", "", ""}}, search(global, "user3"))
	assert.Empty(t, search(global, "STAFF%01"), "LIKE wildcard must be literal")
	assert.ElementsMatch(t, []entry{{"王伟", "STAFF_001", ""}, {"王伟", "STAFF_002", ""}}, search(global, " 伟　王 "))
	assert.Equal(t, []entry{{"王伟", "STAFF_002", ""}}, search(global, "002 staff"))
	assert.Empty(t, search(global, "003 PRIVATE"), "tokenizing must not expose a hidden employee number")
	assert.Empty(t, search(global, "王 unrelated"), "all terms must match")
	assert.Equal(t, []entry{{"王伟", "STAFF_001", ""}}, search(project, "STAFF_001"))
	assert.Equal(t, []entry{{"王伟", "STAFF_001", ""}}, search(project, "王 staff 001"))
	assert.Empty(t, search(project, "PRIVATE-003"), "user3 has no access to this project")
}

func TestHumaPinyinDirectorySearch(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	s := db.NewSession()
	defer s.Close()
	for _, entry := range []user.User{
		{ID: 1, Name: "王小明", DiscoverableByName: true},
		{ID: 2, Name: "王小曼", DiscoverableByName: true},
		{ID: 3, Name: "王小麦", DiscoverableByName: false},
	} {
		_, err := s.ID(entry.ID).Cols("name", "discoverable_by_name").Update(&entry)
		require.NoError(t, err)
	}
	require.NoError(t, s.Commit())
	token := humaTokenFor(t, &testuser1)
	search := func(path, q string) []string {
		t.Helper()
		rec := humaRequest(t, e, http.MethodGet, path+"?q="+url.QueryEscape(q), "", token, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		names, _ := usersFromSearch(t, rec.Body.Bytes())
		return names
	}
	const global = "/api/v2/users"
	const project = "/api/v2/projects/1/users/search"
	assert.Equal(t, []string{"user1"}, search(global, "Wang Xiao Ming"))
	assert.Equal(t, []string{"user1"}, search(global, "xiaoming"))
	assert.ElementsMatch(t, []string{"user1", "user2"}, search(global, "WXM"))
	assert.Equal(t, []string{"user1"}, search(project, "wxm"))
	assert.Empty(t, search(global, "wangxiaomai"), "pinyin must not reveal hidden names")
	assert.NotContains(t, search(global, "w"), "user1", "single letters must not enumerate Chinese names")
}
