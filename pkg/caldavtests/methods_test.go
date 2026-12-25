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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUnsupportedMethods(t *testing.T) {
	allow := map[string]string{
		"/dav/":               allowEntry,
		"/.well-known/caldav": allowEntry,
		user15Principal:       allowEntry,
		"/dav/projects":       allowHomeSet,
		taskHref:              allowReadWrite,
	}

	e := setupTestEnv(t)
	for path, want := range allow {
		for _, method := range []string{
			"MKCALENDAR",
			"MKCOL",
			"COPY",
			"MOVE",
			"LOCK",
			"UNLOCK",
			http.MethodPost,
			http.MethodPatch,
		} {
			t.Run(method+" "+path, func(t *testing.T) {
				rec := caldavRequest(t, e, method, path, "", nil)

				assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, "Body:\n%s", rec.Body.String())
				assert.Equal(t, want, rec.Header().Get("Allow"))
				assert.Empty(t, rec.Body.String())
			})
		}
	}

	for _, path := range []string{
		"/dav/",
		user15Principal,
		"/dav/projects",
	} {
		for _, method := range []string{
			"PROPPATCH",
			http.MethodPut,
			http.MethodDelete,
			"REPORT",
		} {
			rec := caldavRequest(t, e, method, path, "", nil)
			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, "%s %s", method, path)
			assert.Equal(t, allow[path], rec.Header().Get("Allow"), "%s %s", method, path)
		}
	}
}

func TestUnsupportedMethodsAccess(t *testing.T) {
	e := setupTestEnv(t)
	asUser1 := map[string]string{
		"Authorization": basicAuthHeader(testuser1.Username, fixturePassword),
	}

	t.Run("unreadable or missing resource", func(t *testing.T) {
		// user1 cannot read project 36.
		for _, path := range []string{
			"/dav/projects/36",
			"/dav/projects/999999",
			taskHref,
			user15Principal,
		} {
			rec := caldavRequest(t, e, "MKCALENDAR", path, "", asUser1)
			assert.Equal(t, http.StatusNotFound, rec.Code, "MKCALENDAR %s", path)
			assert.Empty(t, rec.Header().Get("Allow"), "MKCALENDAR %s", path)
		}
	})

	t.Run("read-only collection", func(t *testing.T) {
		// user1 has a read share on user6's project 9.
		for _, method := range []string{
			"MKCALENDAR",
			http.MethodDelete,
		} {
			rec := caldavRequest(t, e, method, "/dav/projects/9", "", asUser1)
			assert.Equal(t, http.StatusMethodNotAllowed, rec.Code, method)
			assert.Equal(t, allowReadOnly, rec.Header().Get("Allow"), method)
		}
	})

	t.Run("pseudo collection", func(t *testing.T) {
		rec := caldavRequest(t, e, "MKCALENDAR", "/dav/projects/-1", "", nil)
		assert.Equal(t, http.StatusMethodNotAllowed, rec.Code)
		assert.Equal(t, allowCollectionReadWrite, rec.Header().Get("Allow"))
	})
}

// Every route authenticates first, unsupported methods included.
func TestUnauthenticated(t *testing.T) {
	e := setupTestEnv(t)
	noCredentials := map[string]string{"Authorization": ""}
	// One method per path, so that every method's route is asked once.
	for path, method := range map[string]string{
		"/dav":                 http.MethodOptions,
		"/dav/":                http.MethodGet,
		"/.well-known/caldav":  "PROPFIND",
		"/.well-known/caldav/": "MKCALENDAR",
		user15Principal:        http.MethodHead,
		"/dav/projects":        "REPORT",
		"/dav/projects/":       http.MethodGet,
		"/dav/projects/36":     "PROPPATCH",
		"/dav/projects/36/":    http.MethodPut,
		taskHref:               http.MethodDelete,
	} {
		rec := caldavRequest(t, e, method, path, "", noCredentials)
		assert.Equal(t, http.StatusUnauthorized, rec.Code, "%s %s", method, path)
		assert.Empty(t, rec.Header().Get("Allow"), "%s %s", method, path)
	}

	// Each one costs a bcrypt run and counts against the failed login limit.
	for _, path := range []string{
		"/dav/projects/36",
		"/.well-known/caldav",
	} {
		rec := caldavRequest(t, e, "MKCALENDAR", path, "", map[string]string{
			"Authorization": basicAuthHeader(testuser15.Username, "wrong"),
		})
		assert.Equal(t, http.StatusUnauthorized, rec.Code, "MKCALENDAR %s", path)
		assert.Empty(t, rec.Header().Get("Allow"), "MKCALENDAR %s", path)
	}
}

// Apple clients append a slash to collection paths; both spellings must answer alike.
func TestTrailingSlash(t *testing.T) {
	entry := map[string]int{
		http.MethodOptions: 200,
		http.MethodGet:     200,
		"PROPFIND":         207,
		http.MethodPut:     405,
	}
	homeSet := map[string]int{
		http.MethodOptions: 200,
		"PROPFIND":         207,
		http.MethodGet:     405,
	}
	collection := map[string]int{
		http.MethodOptions: 200,
		http.MethodGet:     200,
		"PROPFIND":         207,
		"REPORT":           207,
		"PROPPATCH":        207,
		"MKCALENDAR":       405,
	}
	bodies := map[string]string{
		"REPORT":    ReportCalendarQuery,
		"PROPPATCH": proppatchDisplayName,
	}

	e := setupTestEnv(t)
	for path, statuses := range map[string]map[string]int{
		"/dav":                   entry,
		"/.well-known/caldav":    entry,
		"/dav/principals/user15": entry,
		"/dav/projects":          homeSet,
		"/dav/projects/36":       collection,
	} {
		for method, status := range statuses {
			t.Run(method+" "+path, func(t *testing.T) {
				without := caldavRequest(t, e, method, path, bodies[method], nil)
				with := caldavRequest(t, e, method, path+"/", bodies[method], nil)

				assert.Equal(t, status, without.Code)
				assert.Equal(t, status, with.Code)
				assert.Equal(t, without.Header().Get("Allow"), with.Header().Get("Allow"))
			})
		}
	}
}
