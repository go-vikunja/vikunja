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
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

type accessExpectation struct {
	propfind, get, report, options, putUpdate, putCreate, del, delCollection int
	// The colour's propstat status, or the response status if there is no multistatus.
	proppatch                  int
	allowTask, allowCollection string
}

var (
	readOnlyAccess = accessExpectation{
		propfind:        207,
		get:             200,
		report:          207,
		options:         200,
		allowTask:       allowReadOnly,
		allowCollection: allowReadOnly,
		putUpdate:       403,
		putCreate:       403,
		del:             403,
		delCollection:   405,
		proppatch:       403,
	}
	readWriteAccess = accessExpectation{
		propfind:        207,
		get:             200,
		report:          207,
		options:         200,
		allowTask:       allowReadWrite,
		allowCollection: allowCollectionWithColor,
		putUpdate:       204,
		putCreate:       201,
		del:             204,
		delCollection:   405,
		proppatch:       200,
	}
	noAccess = accessExpectation{
		propfind:      404,
		get:           404,
		report:        404,
		options:       404,
		putUpdate:     404,
		putCreate:     404,
		del:           404,
		delCollection: 404,
		proppatch:     404,
	}
)

// Writes run last so the reads see the fixture state.
func assertAccess(t *testing.T, e *echo.Echo, username, project, taskUID, ownerUsername string, want accessExpectation) {
	t.Helper()
	auth := basicAuthHeader(username, fixturePassword)
	collection := "/dav/projects/" + project
	task := collection + "/" + taskUID + ".ics"
	as := map[string]string{"Authorization": auth}

	propfind := caldavRequest(t, e, "PROPFIND", collection, PropfindCalendarCollectionProperties, map[string]string{
		"Authorization": auth,
		"Depth":         "0",
	})
	assert.Equal(t, want.propfind, propfind.Code, "PROPFIND %s", collection)
	propfind = caldavRequest(t, e, "PROPFIND", task, PropfindResourceProperties, map[string]string{
		"Authorization": auth,
		"Depth":         "0",
	})
	assert.Equal(t, want.propfind, propfind.Code, "PROPFIND %s", task)

	for _, method := range []string{
		http.MethodGet,
		http.MethodHead,
	} {
		assert.Equal(t, want.get, caldavRequest(t, e, method, task, "", as).Code, "%s %s", method, task)
		assert.Equal(t, want.get, caldavRequest(t, e, method, collection, "", as).Code, "%s %s", method, collection)
	}
	assert.Equal(t, want.report, caldavRequest(t, e, "REPORT", collection, ReportCalendarQuery, as).Code, "REPORT %s", collection)

	for path, allow := range map[string]string{
		task:       want.allowTask,
		collection: want.allowCollection,
	} {
		options := caldavRequest(t, e, http.MethodOptions, path, "", as)
		assert.Equal(t, want.options, options.Code, "OPTIONS %s", path)
		assert.Equal(t, allow, options.Header().Get("Allow"), "OPTIONS %s Allow", path)
	}

	delCollection := caldavRequest(t, e, http.MethodDelete, collection, "", as)
	assert.Equal(t, want.delCollection, delCollection.Code, "DELETE %s", collection)
	assert.Equal(t, want.allowCollection, delCollection.Header().Get("Allow"), "DELETE %s Allow", collection)

	projectID, err := strconv.ParseInt(project, 10, 64)
	require.NoError(t, err)
	color := storedProject(t, projectID).HexColor
	if want.proppatch == http.StatusNotFound {
		assert.Equal(t, want.proppatch, caldavRequest(t, e, "PROPPATCH", collection, proppatchIOSColor, as).Code, "PROPPATCH %s", collection)
	} else {
		_, statuses := proppatch(t, e, collection, proppatchIOSColor, as)
		assert.Equal(t, []propStatus{{
			name:   calendarColor,
			status: want.proppatch,
		}}, statuses, "PROPPATCH %s", collection)
		if want.proppatch == http.StatusOK {
			color = "007AFF"
		}
	}
	assert.Equal(t, color, storedProject(t, projectID).HexColor, "PROPPATCH %s colour", collection)

	ownerAs := map[string]string{"Authorization": basicAuthHeader(ownerUsername, fixturePassword)}
	ownerGet := func() *httptest.ResponseRecorder {
		return caldavRequest(t, e, http.MethodGet, task, "", ownerAs)
	}

	updated := "Updated by " + username
	update := caldavPUTWith(t, e, task, NewVTodo(taskUID, updated).Build(), as)
	assert.Equal(t, want.putUpdate, update.Code, "PUT update %s", task)
	if want.putUpdate == http.StatusNoContent {
		assert.Contains(t, ownerGet().Body.String(), "SUMMARY:"+updated, "PUT must change %s", task)
	}
	viaCollection := "Updated via collection by " + username
	update = caldavPUTWith(t, e, collection, NewVTodo(taskUID, viaCollection).Build(), as)
	assert.Equal(t, want.putUpdate, update.Code, "PUT update via %s", collection)
	if want.putUpdate == http.StatusNoContent {
		assert.Contains(t, ownerGet().Body.String(), "SUMMARY:"+viaCollection, "PUT via %s must change %s", collection, task)
	} else {
		body := ownerGet().Body.String()
		assert.NotContains(t, body, updated, "denied PUT must not change %s", task)
		assert.NotContains(t, body, viaCollection, "denied PUT must not change %s", task)
	}

	newUID := taskUID + "-new-" + username
	newTask := collection + "/" + newUID + ".ics"
	create := caldavPUTWith(t, e, newTask, NewVTodo(newUID, "Created").Build(), as)
	assert.Equal(t, want.putCreate, create.Code, "PUT create in %s", collection)
	newViaCollectionUID := newUID + "-c"
	newViaCollection := collection + "/" + newViaCollectionUID + ".ics"
	create = caldavPUTWith(t, e, collection, NewVTodo(newViaCollectionUID, "Created").Build(), as)
	assert.Equal(t, want.putCreate, create.Code, "PUT create via %s", collection)
	if want.putCreate == http.StatusCreated {
		assert.Equal(t, http.StatusOK, caldavRequest(t, e, http.MethodGet, newTask, "", ownerAs).Code, "created %s", newTask)
		assert.Equal(t, http.StatusOK, caldavRequest(t, e, http.MethodGet, newViaCollection, "", ownerAs).Code, "created %s", newViaCollection)
	} else {
		db.AssertMissing(t, "tasks", map[string]interface{}{"uid": newUID})
		db.AssertMissing(t, "tasks", map[string]interface{}{"uid": newViaCollectionUID})
	}

	assert.Equal(t, want.del, caldavRequest(t, e, http.MethodDelete, task, "", as).Code, "DELETE %s", task)
	if want.del == http.StatusNoContent {
		assert.Equal(t, http.StatusNotFound, ownerGet().Code, "deleted %s", task)
	} else {
		assert.Equal(t, http.StatusOK, ownerGet().Code, "denied DELETE must keep %s", task)
	}
}

func TestAccessPaths(t *testing.T) {
	// user6 owns projects 6-12; user1 reaches them through the path named, user13 has no access.
	tests := []struct {
		name    string
		project string
		access  accessExpectation
	}{
		{
			name:    "team read",
			project: "6",
			access:  readOnlyAccess,
		},
		{
			name:    "team write",
			project: "7",
			access:  readWriteAccess,
		},
		{
			name:    "team admin",
			project: "8",
			access:  readWriteAccess,
		},
		{
			name:    "user share read",
			project: "9",
			access:  readOnlyAccess,
		},
		{
			name:    "user share write",
			project: "10",
			access:  readWriteAccess,
		},
		{
			name:    "user share admin",
			project: "11",
			access:  readWriteAccess,
		},
		{
			name:    "read share inherited from parent",
			project: "12",
			access:  readOnlyAccess,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			e := setupTestEnv(t)
			uid := "access-" + tc.project
			created := caldavPUTWith(t, e, "/dav/projects/"+tc.project+"/"+uid+".ics", NewVTodo(uid, "Owned by user6").Build(), map[string]string{
				"Authorization": basicAuthHeader("user6", fixturePassword),
			})
			require.Equal(t, http.StatusCreated, created.Code)

			t.Run("unrelated user", func(t *testing.T) {
				assertAccess(t, e, "user13", tc.project, uid, "user6", noAccess)
			})
			t.Run("shared user", func(t *testing.T) {
				assertAccess(t, e, testuser1.Username, tc.project, uid, "user6", tc.access)
			})
		})
	}

	t.Run("owner", func(t *testing.T) {
		e := setupTestEnv(t)

		t.Run("unrelated user", func(t *testing.T) {
			assertAccess(t, e, testuser1.Username, "36", "uid-caldav-test", testuser15.Username, noAccess)
		})
		t.Run("owner", func(t *testing.T) {
			assertAccess(t, e, testuser15.Username, "36", "uid-caldav-test", testuser15.Username, readWriteAccess)
		})
	})

	t.Run("archived own project", func(t *testing.T) {
		e := setupTestEnv(t)
		archive(t, 36)
		assertAccess(t, e, testuser15.Username, "36", "uid-caldav-test", testuser15.Username, readOnlyAccess)
	})
}

func TestAccessCollectionOnly(t *testing.T) {
	type collectionExpectation struct {
		propfind, report, options, putCreate int
		allow                                string
	}

	tests := []struct {
		name     string
		project  string
		username string
		want     collectionExpectation
	}{
		{
			name:     "archived own project",
			project:  "22",
			username: testuser1.Username,
			want: collectionExpectation{
				propfind:  207,
				report:    207,
				options:   200,
				putCreate: 403,
				allow:     allowReadOnly,
			},
		},
		{
			name:     "archived project, unrelated user",
			project:  "22",
			username: "user13",
			want: collectionExpectation{
				propfind:  404,
				report:    404,
				options:   404,
				putCreate: 404,
			},
		},
		{
			name:     "own saved filter",
			project:  "-2",
			username: testuser1.Username,
			want: collectionExpectation{
				propfind:  207,
				report:    207,
				options:   200,
				putCreate: 403,
				allow:     allowCollectionReadWrite,
			},
		},
		{
			name:     "saved filter, unrelated user",
			project:  "-2",
			username: "user13",
			want: collectionExpectation{
				propfind:  404,
				report:    404,
				options:   404,
				putCreate: 404,
			},
		},
	}

	e := setupTestEnv(t)
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			auth := basicAuthHeader(tc.username, fixturePassword)
			collection := "/dav/projects/" + tc.project

			propfind := caldavRequest(t, e, "PROPFIND", collection, PropfindCalendarCollectionProperties, map[string]string{
				"Authorization": auth,
				"Depth":         "0",
			})
			assert.Equal(t, tc.want.propfind, propfind.Code, "PROPFIND")
			report := caldavRequest(t, e, "REPORT", collection, ReportCalendarQuery, map[string]string{"Authorization": auth})
			assert.Equal(t, tc.want.report, report.Code, "REPORT")
			options := caldavRequest(t, e, http.MethodOptions, collection, "", map[string]string{"Authorization": auth})
			assert.Equal(t, tc.want.options, options.Code, "OPTIONS")
			assert.Equal(t, tc.want.allow, options.Header().Get("Allow"), "Allow")
			create := caldavPUTWith(t, e, collection+"/access-create.ics", NewVTodo("access-create", "Created").Build(), map[string]string{"Authorization": auth})
			assert.Equal(t, tc.want.putCreate, create.Code, "PUT create")
			db.AssertMissing(t, "tasks", map[string]interface{}{"uid": "access-create"})
		})
	}
}

// Unreadable must look missing, body included: the id of a project or saved filter is no secret to keep otherwise.
func TestMissingAndUnreadableCollectionsAnswerAlike(t *testing.T) {
	e := setupTestEnv(t)

	// user15 reads neither user1's project 1 nor user1's saved filter -2.
	tests := []struct {
		name, unreadable, missing string
	}{
		{
			name:       "project",
			unreadable: "/dav/projects/1",
			missing:    "/dav/projects/999999",
		},
		{
			name:       "saved filter",
			unreadable: "/dav/projects/-2",
			missing:    "/dav/projects/-999",
		},
	}
	requests := []struct {
		method, suffix, body string
	}{
		{method: http.MethodGet},
		{method: http.MethodOptions},
		{method: "PROPFIND", body: PropfindCalendarCollectionProperties},
		{method: "REPORT", body: ReportCalendarQuery},
		{method: "PROPPATCH", body: proppatchIOSColor},
		{method: http.MethodGet, suffix: "/task.ics"},
		{method: http.MethodDelete, suffix: "/task.ics"},
		{method: http.MethodPut, suffix: "/task.ics", body: NewVTodo("task", "Created").Build()},
	}

	for _, tc := range tests {
		for _, req := range requests {
			t.Run(tc.name+" "+req.method+" "+req.suffix, func(t *testing.T) {
				unreadable := caldavRequest(t, e, req.method, tc.unreadable+req.suffix, req.body, nil)
				missing := caldavRequest(t, e, req.method, tc.missing+req.suffix, req.body, nil)

				require.Equal(t, http.StatusNotFound, unreadable.Code)
				assert.Equal(t, unreadable.Code, missing.Code)
				assert.Equal(t, unreadable.Header().Get("Content-Type"), missing.Header().Get("Content-Type"))
				assert.Equal(t, unreadable.Body.String(), missing.Body.String())
			})
		}
	}
}

func TestAccessForeignPrincipal(t *testing.T) {
	e := setupTestEnv(t)

	for _, path := range []string{
		"/dav/principals/user1/",
		"/dav/principals/does-not-exist/",
		"/dav/principals/user15/sub/",
		"/dav/principals/",
		"/dav/principals/user15x",
	} {
		rec := caldavPROPFIND(t, e, path, "0", PropfindDiscoveryProps)
		assert.Equal(t, http.StatusNotFound, rec.Code, "PROPFIND %s", path)
	}
}

// Neither URL names a collection and a task, so neither may fall back to a lookup by UID alone.
func TestMalformedTaskURLs(t *testing.T) {
	e := setupTestEnv(t)

	// Without it a lookup of the empty UID finds nothing and the empty-UID case passes by accident.
	s := db.NewSession()
	_, err := s.Insert(&models.Task{
		Title:       "Task without uid",
		ProjectID:   36,
		Index:       999,
		CreatedByID: testuser15.ID,
	})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	for _, path := range []string{
		"/dav/projects//uid-caldav-test.ics",
		"/dav/projects/36/.ics",
	} {
		t.Run(path, func(t *testing.T) {
			for _, method := range []string{
				http.MethodGet,
				http.MethodHead,
				http.MethodDelete,
				http.MethodOptions,
			} {
				rec := caldavRequest(t, e, method, path, "", nil)
				assert.Equal(t, http.StatusNotFound, rec.Code, "%s. Body:\n%s", method, rec.Body.String())
			}

			rec := caldavPROPFIND(t, e, path, "0", PropfindResourceProperties)
			assert.Equal(t, http.StatusNotFound, rec.Code, "PROPFIND. Body:\n%s", rec.Body.String())

			rec = caldavPUT(t, e, path, NewVTodo("uid-caldav-test", "Overwritten").Build())
			assert.Equal(t, http.StatusNotFound, rec.Code, "PUT. Body:\n%s", rec.Body.String())
		})
	}

	assert.Equal(t, http.StatusOK, caldavGET(t, e, taskHref).Code, "the task must survive")
	assert.NotContains(t, caldavGET(t, e, taskHref).Body.String(), "Overwritten")
}

// tasks.uid is not unique: a same-UID task in another project must not hide this one.
func TestSameUIDInAnotherProject(t *testing.T) {
	e := setupTestEnv(t)

	s := db.NewSession()
	_, err := s.Insert(&models.Task{
		Title:       "Duplicate UID task",
		UID:         "uid-caldav-test",
		ProjectID:   38,
		Index:       999,
		CreatedByID: testuser15.ID,
	})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()

	const duplicate = "/dav/projects/38/uid-caldav-test.ics"
	rec := caldavGET(t, e, duplicate)
	require.Equal(t, http.StatusOK, rec.Code, "Body:\n%s", rec.Body.String())
	assert.Contains(t, rec.Body.String(), "SUMMARY:Duplicate UID task")

	rec = caldavPROPFIND(t, e, duplicate, "0", PropfindDiscoveryProps)
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{expectTask(duplicate, "Duplicate UID task")})

	rec = caldavPUT(t, e, duplicate, NewVTodo("uid-caldav-test", "Duplicate updated").Build())
	require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
	assert.Contains(t, caldavGET(t, e, duplicate).Body.String(), "SUMMARY:Duplicate updated")

	original := caldavGET(t, e, taskHref).Body.String()
	assert.Contains(t, original, "SUMMARY:Title Caldav Test")

	require.Equal(t, http.StatusNoContent, caldavDELETE(t, e, duplicate).Code)
	assert.Equal(t, http.StatusNotFound, caldavGET(t, e, duplicate).Code)
	assert.Equal(t, http.StatusOK, caldavGET(t, e, taskHref).Code)
}

// The filter's sort, which a same-UID task in a readable project can exploit, must not pick.
func TestSameUIDInASortedSavedFilter(t *testing.T) {
	e := setupTestEnv(t)

	s := db.NewSession()
	lower := &models.Task{
		Title:       "Lower ID",
		UID:         "dup-in-filter",
		ProjectID:   36,
		Index:       998,
		CreatedByID: testuser15.ID,
		DueDate:     time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	higher := &models.Task{
		Title:       "Higher ID",
		UID:         "dup-in-filter",
		ProjectID:   38,
		Index:       999,
		CreatedByID: testuser15.ID,
		DueDate:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	_, err := s.Insert(lower)
	require.NoError(t, err)
	_, err = s.Insert(higher)
	require.NoError(t, err)
	sf := &models.SavedFilter{
		Title: "sorted caldav filter",
		Filters: &models.TaskCollection{
			Filter: "due_date > '2023-01-01T00:00:00+00:00'",
			SortBy: []string{"due_date"},
		},
	}
	require.NoError(t, sf.Create(s, &testuser15))
	require.NoError(t, s.Commit())
	s.Close()
	require.Less(t, lower.ID, higher.ID)

	filter := "/dav/projects/" + strconv.FormatInt(-sf.ID-1, 10)
	rec := caldavGET(t, e, filter+"/dup-in-filter.ics")
	require.Equal(t, http.StatusOK, rec.Code, "Body:\n%s", rec.Body.String())
	assert.Contains(t, rec.Body.String(), "SUMMARY:Lower ID")

	rec = caldavREPORT(t, e, filter, ReportCalendarQuery)
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	var dups []davResponse
	for _, r := range parseDAVResponses(t, rec) {
		if r.Href == filter+"/dup-in-filter.ics" {
			dups = append(dups, r)
		}
	}
	require.Len(t, dups, 1, "Body:\n%s", rec.Body.String())
	assert.Contains(t, dups[0].Propstats[http.StatusOK][calName("calendar-data")].Text, "SUMMARY:Lower ID")
}

// GHSA-48ch-p4gq-x46x: user1 writes project 7 but only reads project 6.
func TestWriteThroughAnotherProject(t *testing.T) {
	e := setupTestEnv(t)
	owner := map[string]string{"Authorization": basicAuthHeader("user6", fixturePassword)}
	user1 := map[string]string{"Authorization": basicAuthHeader(testuser1.Username, fixturePassword)}
	const victim = "/dav/projects/6/cross-project.ics"
	const viaWritable = "/dav/projects/7/cross-project.ics"

	require.Equal(t, http.StatusCreated, caldavPUTWith(t, e, victim, NewVTodo("cross-project", "Read-only task").Build(), owner).Code)

	assert.Equal(t, http.StatusNotFound, caldavRequest(t, e, http.MethodDelete, viaWritable, "", user1).Code, "DELETE")
	assert.Equal(t, http.StatusNotFound, caldavPUTWith(t, e, viaWritable, NewVTodo("cross-project", "Overwritten").Build(), user1).Code, "PUT")
	assert.Equal(t, http.StatusNotFound, caldavPUTWith(t, e, "/dav/projects/7", NewVTodo("cross-project", "Overwritten").Build(), user1).Code, "collection PUT")

	rec := caldavRequest(t, e, http.MethodGet, victim, "", owner)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "SUMMARY:Read-only task")
}

// #3482: a client that still holds the href from before the task moved to another
// project completes it there. The stale collection must not gain a copy.
func TestCompleteThroughStaleCollection(t *testing.T) {
	e := setupTestEnv(t)

	const uid = "issue-3482"
	created := caldavPUT(t, e, "/dav/projects/36/"+uid+".ics", NewVTodo(uid, "Task G").Build())
	assert.Equal(t, http.StatusCreated, created.Code)

	stale := caldavPUT(t, e, "/dav/projects/38/"+uid+".ics", NewVTodo(uid, "Task G").Status("COMPLETED").Build())
	assert.Equal(t, http.StatusNotFound, stale.Code)

	assert.Equal(t, http.StatusNotFound, caldavGET(t, e, "/dav/projects/38/"+uid+".ics").Code)
	assert.Equal(t, http.StatusOK, caldavGET(t, e, "/dav/projects/36/"+uid+".ics").Code)

	report := caldavREPORT(t, e, "/dav/projects/38/", ReportCalendarQuery)
	assert.NotContains(t, report.Body.String(), uid)
}

// A pseudo collection has no permissions: the task's project decides, creating is refused.
func TestAccessPerMethodFavorites(t *testing.T) {
	const favorites = "/dav/projects/-1"
	const task = favorites + "/uid-caldav-test.ics"
	putHeaders := map[string]string{"Content-Type": "text/calendar; charset=utf-8"}

	favorite := func(t *testing.T) {
		t.Helper()
		s := db.NewSession()
		defer s.Close()
		_, err := s.Insert(&models.Favorite{
			EntityID: 40,
			UserID:   testuser15.ID,
			Kind:     models.FavoriteKindTask,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
	}

	t.Run("a favorite in a writable project", func(t *testing.T) {
		e := setupTestEnv(t)
		favorite(t)

		assert.Equal(t, http.StatusOK, caldavGET(t, e, task).Code)
		options := caldavOPTIONS(t, e, task)
		assert.Equal(t, http.StatusOK, options.Code)
		assert.Equal(t, allowReadWrite, options.Header().Get("Allow"))
		assert.Equal(t, http.StatusNoContent, caldavRequest(t, e, http.MethodPut, task, NewVTodo("uid-caldav-test", "Via favorites").Build(), putHeaders).Code)
		assert.Contains(t, caldavGET(t, e, taskHref).Body.String(), "SUMMARY:Via favorites")
		assert.Equal(t, http.StatusForbidden, caldavRequest(t, e, http.MethodPut, favorites+"/new-favorite.ics", NewVTodo("new-favorite", "New").Build(), putHeaders).Code)
		assert.Equal(t, http.StatusNoContent, caldavDELETE(t, e, task).Code)
		assert.Equal(t, http.StatusNotFound, caldavGET(t, e, taskHref).Code)
	})

	t.Run("a favorite in an archived project", func(t *testing.T) {
		e := setupTestEnv(t)
		favorite(t)
		archive(t, 36)

		assert.Equal(t, http.StatusOK, caldavGET(t, e, task).Code)
		assert.Equal(t, http.StatusForbidden, caldavRequest(t, e, http.MethodPut, task, NewVTodo("uid-caldav-test", "Via favorites").Build(), putHeaders).Code)
		assert.Equal(t, http.StatusForbidden, caldavDELETE(t, e, task).Code)
		assert.Equal(t, http.StatusOK, caldavGET(t, e, taskHref).Code)
	})

	t.Run("a task that is no favorite", func(t *testing.T) {
		e := setupTestEnv(t)

		assert.Equal(t, http.StatusNotFound, caldavGET(t, e, task).Code)
		assert.Equal(t, http.StatusNotFound, caldavPROPFIND(t, e, task, "0", PropfindResourceProperties).Code)
		assert.Equal(t, http.StatusNotFound, caldavRequest(t, e, http.MethodPut, task, NewVTodo("uid-caldav-test", "Via favorites").Build(), putHeaders).Code)
		assert.Equal(t, http.StatusNotFound, caldavDELETE(t, e, task).Code)
		assert.NotContains(t, caldavGET(t, e, taskHref).Body.String(), "Via favorites")
	})
}

func archive(t *testing.T, projectID int64) {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	_, err := s.Where(builder.Eq{"id": projectID}).Cols("is_archived").Update(&models.Project{IsArchived: true})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
}

// A saved filter has no permissions: membership gates, the task's project decides, creating is refused.
func TestAccessPerMethodSavedFilter(t *testing.T) {
	putHeaders := map[string]string{"Content-Type": "text/calendar; charset=utf-8"}

	const matchingTasks = "due_date > '2023-01-01T00:00:00+00:00'"
	const matchingNothing = "done = true"

	t.Run("a member", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilter(t, &testuser15, matchingTasks)
		task := filter + "/uid-caldav-test.ics"

		assert.Equal(t, http.StatusOK, caldavGET(t, e, task).Code)
		options := caldavOPTIONS(t, e, task)
		assert.Equal(t, http.StatusOK, options.Code)
		assert.Equal(t, allowReadWrite, options.Header().Get("Allow"))

		multiget := caldavREPORT(t, e, filter, ReportCalendarMultiget(task))
		require.Equal(t, http.StatusMultiStatus, multiget.Code)
		responses := parseDAVResponses(t, multiget)
		require.Len(t, responses, 1)
		assert.Equal(t, task, responses[0].Href)
		assert.Zero(t, responses[0].Status)

		assert.Equal(t, http.StatusNoContent, caldavRequest(t, e, http.MethodPut, task, NewVTodo("uid-caldav-test", "Via filter").Due(time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)).Build(), putHeaders).Code)
		db.AssertExists(t, "tasks", map[string]interface{}{
			"id":         40,
			"title":      "Via filter",
			"project_id": 36,
		}, false)
		assert.Equal(t, http.StatusForbidden, caldavRequest(t, e, http.MethodPut, filter+"/new-in-filter.ics", NewVTodo("new-in-filter", "New").Build(), putHeaders).Code)
		db.AssertMissing(t, "tasks", map[string]interface{}{"uid": "new-in-filter"})
		assert.Equal(t, http.StatusNoContent, caldavDELETE(t, e, task).Code)
		assert.Equal(t, http.StatusNotFound, caldavGET(t, e, taskHref).Code)
	})

	t.Run("its members are listed under its own path", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilter(t, &testuser15, matchingTasks)

		rec := caldavPROPFIND(t, e, filter, "1", PropfindResourceProperties)
		require.Equal(t, http.StatusMultiStatus, rec.Code)
		hrefs := []string{}
		for _, r := range parseDAVResponses(t, rec) {
			hrefs = append(hrefs, r.Href)
		}
		assert.ElementsMatch(t, []string{
			filter,
			filter + "/uid-caldav-test.ics",
			filter + "/uid-caldav-test-parent-task.ics",
			filter + "/uid-caldav-test-parent-task-2.ics",
			filter + "/uid-caldav-test-child-task.ics",
			filter + "/uid-caldav-test-child-task-2.ics",
			filter + "/uid-caldav-test-parent-task-another-list.ics",
			filter + "/uid-caldav-test-child-task-another-list.ics",
		}, hrefs)
	})

	t.Run("a task it does not contain", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilter(t, &testuser15, matchingNothing)
		task := filter + "/uid-caldav-test.ics"

		assert.Equal(t, http.StatusNotFound, caldavGET(t, e, task).Code)
		assert.Equal(t, http.StatusNotFound, caldavPROPFIND(t, e, task, "0", PropfindResourceProperties).Code)
		assert.Equal(t, http.StatusNotFound, caldavRequest(t, e, http.MethodPut, task, NewVTodo("uid-caldav-test", "Via filter").Build(), putHeaders).Code)
		assert.Equal(t, http.StatusNotFound, caldavDELETE(t, e, task).Code)
		multiget := parseDAVResponses(t, caldavREPORT(t, e, filter, ReportCalendarMultiget(task)))
		require.Len(t, multiget, 1)
		assert.Equal(t, http.StatusNotFound, multiget[0].Status)
		assertSummary(t, e, taskHref, "Title Caldav Test")
	})

	t.Run("a task in a project its owner cannot read", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilter(t, &testuser1, matchingTasks)
		user1 := map[string]string{"Authorization": basicAuthHeader(testuser1.Username, fixturePassword)}

		assert.Equal(t, http.StatusOK, caldavRequest(t, e, http.MethodOptions, filter, "", user1).Code)
		assert.Equal(t, http.StatusNotFound, caldavRequest(t, e, http.MethodGet, filter+"/uid-caldav-test.ics", "", user1).Code)

		rec := caldavRequest(t, e, "PROPFIND", filter, PropfindResourceProperties, map[string]string{
			"Authorization": user1["Authorization"],
			"Depth":         "1",
		})
		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		for _, r := range parseDAVResponses(t, rec) {
			assert.NotEqual(t, filter+"/uid-caldav-test.ics", r.Href)
		}
	})

	t.Run("a task in an archived project", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilter(t, &testuser15, matchingTasks)
		archive(t, 36)

		assert.Equal(t, http.StatusNotFound, caldavRequest(t, e, http.MethodPut, filter+"/uid-caldav-test.ics", NewVTodo("uid-caldav-test", "Via filter").Build(), putHeaders).Code)
		assertSummary(t, e, taskHref, "Title Caldav Test")
	})
}

func TestAccessInstanceAdmin(t *testing.T) {
	e := setupTestEnv(t)
	license.SetForTests([]license.Feature{license.FeatureAdminPanel})
	t.Cleanup(license.ResetForTests)

	s := db.NewSession()
	_, err := s.ID(int64(2)).Cols("is_admin").Update(&user.User{IsAdmin: true})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	s.Close()
	admin := map[string]string{"Authorization": basicAuthHeader("user2", fixturePassword)}

	assert.Equal(t, http.StatusOK, caldavRequest(t, e, http.MethodOptions, "/dav/projects/-1", "", admin).Code, "own favorites")
	assert.Equal(t, http.StatusNotFound, caldavRequest(t, e, http.MethodOptions, "/dav/projects/-2", "", admin).Code, "another user's saved filter")
}

// Project 21 is not archived itself, but its parent 22 is.
func TestAccessArchivedParent(t *testing.T) {
	e := setupTestEnv(t)
	user1 := map[string]string{"Authorization": basicAuthHeader(testuser1.Username, fixturePassword)}

	rec := caldavPUTWith(t, e, "/dav/projects/21/archived-parent.ics", NewVTodo("archived-parent", "Created").Build(), user1)

	assert.Equal(t, http.StatusForbidden, rec.Code)
	db.AssertMissing(t, "tasks", map[string]interface{}{"uid": "archived-parent"})
}

// errReader fails the request the moment the handler reads the body.
type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("the body must not be read") }

// A bad body must not tell an unreadable target from a missing one, and neither reads it.
func TestDecidesAccessBeforeReadingTheBody(t *testing.T) {
	methods := []struct {
		method string
		body   string
		limit  int
		// PUT to a missing object in a readable collection creates it.
		creates  bool
		readable map[string]int
	}{
		{
			method: "PROPFIND",
			body:   PropfindDiscoveryProps,
			limit:  64 * 1024,
			readable: map[string]int{
				"malformed body":  http.StatusBadRequest,
				"oversized body":  http.StatusRequestEntityTooLarge,
				"unreadable body": http.StatusBadRequest,
			},
		},
		{
			method: "REPORT",
			body:   ReportCalendarQuery,
			limit:  1 << 20,
			readable: map[string]int{
				"malformed body":  http.StatusBadRequest,
				"oversized body":  http.StatusRequestEntityTooLarge,
				"unreadable body": http.StatusBadRequest,
			},
		},
		{
			method: "PROPPATCH",
			body:   proppatchDisplayName,
			limit:  64 * 1024,
			readable: map[string]int{
				"malformed body":  http.StatusBadRequest,
				"oversized body":  http.StatusRequestEntityTooLarge,
				"unreadable body": http.StatusBadRequest,
			},
		},
		{
			method:  http.MethodPut,
			body:    NewVTodo("before-body", "Before the body").Build(),
			limit:   1 << 20,
			creates: true,
			readable: map[string]int{
				"malformed body":  http.StatusForbidden,
				"oversized body":  http.StatusRequestEntityTooLarge,
				"unreadable body": http.StatusBadRequest,
			},
		},
	}
	targets := []struct {
		name string
		path string
	}{
		{
			name: "unreadable collection",
			path: "/dav/projects/1",
		},
		{
			name: "unreadable object",
			path: "/dav/projects/1/uid-caldav-test.ics",
		},
		{
			name: "unreadable saved filter",
			path: "/dav/projects/-2",
		},
		{
			name: "missing collection",
			path: "/dav/projects/99999",
		},
		{
			name: "object in a missing collection",
			path: "/dav/projects/99999/uid-caldav-test.ics",
		},
	}

	e := setupTestEnv(t)
	for _, m := range methods {
		bodies := map[string]func() io.Reader{
			"malformed body":  func() io.Reader { return strings.NewReader("this is not xml") },
			"oversized body":  func() io.Reader { return strings.NewReader(m.body + strings.Repeat(" ", m.limit)) },
			"unreadable body": func() io.Reader { return errReader{} },
		}
		request := func(path, body string) int {
			req := httptest.NewRequest(m.method, path, bodies[body]())
			req.Header.Set("Authorization", basicAuthHeader(testuser15.Username, fixturePassword))
			req.Header.Set("Depth", "0")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			return rec.Code
		}
		for body := range bodies {
			for _, target := range targets {
				t.Run(m.method+" "+target.name+" "+body, func(t *testing.T) {
					assert.Equal(t, http.StatusNotFound, request(target.path, body))
				})
			}
			if !m.creates {
				t.Run(m.method+" missing object in a readable collection "+body, func(t *testing.T) {
					assert.Equal(t, http.StatusNotFound, request("/dav/projects/36/no-such-object.ics", body))
				})
			}
			t.Run(m.method+" readable collection "+body, func(t *testing.T) {
				assert.Equal(t, m.readable[body], request("/dav/projects/36", body))
			})
		}
	}
}
