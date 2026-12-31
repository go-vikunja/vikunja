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

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserSettingsLanguage(t *testing.T) {
	for _, api := range []struct {
		name         string
		method       string
		path         string
		contentType  string
		asAdmin      bool
		rejectedCode int
	}{
		{"v1", http.MethodPost, "/api/v1/user/settings/general", "", false, http.StatusPreconditionFailed},
		{"v2 put", http.MethodPut, "/api/v2/user/settings/general", "", false, http.StatusUnprocessableEntity},
		{"v2 patch", http.MethodPatch, "/api/v2/user/settings/general", "application/merge-patch+json", false, http.StatusUnprocessableEntity},
		{"v2 admin", http.MethodPut, "/api/v2/admin/users/1/settings/general", "", true, http.StatusUnprocessableEntity},
	} {
		t.Run(api.name, func(t *testing.T) {
			set := func(t *testing.T, stored, language string) (code int, body string) {
				e, err := setupTestEnv()
				require.NoError(t, err)

				s := db.NewSession()
				defer s.Close()
				_, err = s.ID(1).Cols("language", "overdue_tasks_reminders_time").
					Update(&user.User{Language: stored, OverdueTasksRemindersTime: "09:00"})
				require.NoError(t, err)
				require.NoError(t, s.Commit())

				token := humaTokenFor(t, &testuser1)
				if api.asAdmin {
					license.SetForTests([]license.Feature{license.FeatureAdminPanel})
					t.Cleanup(license.ResetForTests)
					token = humaTokenFor(t, promoteToAdmin(t, 2))
				}

				rec := humaRequest(t, e, api.method, api.path,
					`{"name":"Changed","overdue_tasks_reminders_time":"09:00","language":"`+language+`"}`, token, api.contentType)
				return rec.Code, rec.Body.String()
			}

			// fa-IR has no backend translations yet, but the frontend offers it.
			for _, language := range []string{"de-DE", "fa-IR", ""} {
				t.Run("allows '"+language+"'", func(t *testing.T) {
					code, body := set(t, "en", language)
					require.Equal(t, http.StatusOK, code, body)
					db.AssertExists(t, "users", map[string]any{"id": 1, "language": language}, false)
				})
			}

			for _, language := range []string{"english", "xx-XX"} {
				t.Run("rejects "+language, func(t *testing.T) {
					code, body := set(t, "en", language)
					assert.Equal(t, api.rejectedCode, code, body)
					assert.Contains(t, body, `"code":2002`)
					assert.Contains(t, body, language+" does not validate as language")
					db.AssertExists(t, "users", map[string]any{"id": 1, "language": "en"}, false)
					db.AssertMissing(t, "users", map[string]any{"id": 1, "name": "Changed"})
				})
			}

			t.Run("keeps an unchanged unknown language", func(t *testing.T) {
				code, body := set(t, "xx-XX", "xx-XX")
				require.Equal(t, http.StatusOK, code, body)
				db.AssertExists(t, "users", map[string]any{"id": 1, "name": "Changed", "language": "xx-XX"}, false)
			})
		})
	}
}
