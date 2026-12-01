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
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

func TestETagBehavior(t *testing.T) {
	t.Run("Same resource returns same ETag on repeated GET", func(t *testing.T) {
		e := setupTestEnv(t)

		rec1 := caldavGET(t, e, "/dav/projects/36/uid-caldav-test.ics")
		rec2 := caldavGET(t, e, "/dav/projects/36/uid-caldav-test.ics")

		etag1 := rec1.Header().Get("ETag")
		etag2 := rec2.Header().Get("ETag")

		assert.Equal(t, etag1, etag2,
			"Same resource should return same ETag on consecutive GETs")
	})

	t.Run("ETag changes after PUT update", func(t *testing.T) {
		e := setupTestEnv(t)

		// Create a task
		vtodo := NewVTodo("etag-change-test", "ETag Change Test").Build()
		rec1 := caldavPUT(t, e, "/dav/projects/36/etag-change-test.ics", vtodo)
		require.Equal(t, http.StatusCreated, rec1.Code)

		// Get its ETag
		rec2 := caldavGET(t, e, "/dav/projects/36/etag-change-test.ics")
		etag1 := rec2.Header().Get("ETag")

		// ETag uses second-precision timestamps, so we must wait to ensure a different value
		time.Sleep(time.Second)

		// Update the task
		vtodoUpdated := NewVTodo("etag-change-test", "ETag Change Test UPDATED").
			DtStamp(time.Now().Add(time.Second).UTC()).
			Build()
		rec3 := caldavPUT(t, e, "/dav/projects/36/etag-change-test.ics", vtodoUpdated)
		require.True(t, rec3.Code >= 200 && rec3.Code < 300)

		// Get the new ETag
		rec4 := caldavGET(t, e, "/dav/projects/36/etag-change-test.ics")
		etag2 := rec4.Header().Get("ETag")

		require.NotEmpty(t, etag1)
		require.NotEmpty(t, etag2)
		assert.NotEqual(t, etag1, etag2,
			"ETag should change after task is updated. Before: %s, After: %s", etag1, etag2)
	})

	t.Run("Different tasks have different ETags", func(t *testing.T) {
		e := setupTestEnv(t)

		rec1 := caldavGET(t, e, "/dav/projects/36/uid-caldav-test.ics")
		rec2 := caldavGET(t, e, "/dav/projects/36/uid-caldav-test-parent-task.ics")

		etag1 := rec1.Header().Get("ETag")
		etag2 := rec2.Header().Get("ETag")

		require.NotEmpty(t, etag1)
		require.NotEmpty(t, etag2)
		assert.NotEqual(t, etag1, etag2,
			"Different tasks should have different ETags")
	})
}

func TestCTagBehavior(t *testing.T) {
	// Apple CalendarServer getctag extension:
	// A collection-level tag that changes when any resource within is modified.
	// Used by DAVx5, Thunderbird, Apple clients for efficient sync.

	t.Run("CTag changes after task is added", func(t *testing.T) {
		e := setupTestEnv(t)

		// Get initial CTag
		rec1 := caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindCalendarCollectionProperties)
		assertResponseStatus(t, rec1, 207)
		ms1 := parseMultistatus(t, rec1)
		ctag1 := getSuccessfulProp(t, ms1.Responses[0]).GetCTag

		// Add a task
		vtodo := NewVTodo("ctag-test-add", "CTag Test Add").Build()
		addRec := caldavPUT(t, e, "/dav/projects/36/ctag-test-add.ics", vtodo)
		require.True(t, addRec.Code >= 200 && addRec.Code < 300)

		// Get new CTag
		rec2 := caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindCalendarCollectionProperties)
		assertResponseStatus(t, rec2, 207)
		ms2 := parseMultistatus(t, rec2)
		ctag2 := getSuccessfulProp(t, ms2.Responses[0]).GetCTag

		require.NotEmpty(t, ctag1)
		require.NotEmpty(t, ctag2)
		assert.NotEqual(t, ctag1, ctag2,
			"CTag should change after a task is added. Before: %s, After: %s", ctag1, ctag2)
	})

	t.Run("CTag changes after task is deleted", func(t *testing.T) {
		e := setupTestEnv(t)

		// Get initial CTag
		rec1 := caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindCalendarCollectionProperties)
		assertResponseStatus(t, rec1, 207)
		ms1 := parseMultistatus(t, rec1)
		ctag1 := getSuccessfulProp(t, ms1.Responses[0]).GetCTag

		// Delete a task
		delRec := caldavDELETE(t, e, "/dav/projects/36/uid-caldav-test.ics")
		require.Equal(t, http.StatusNoContent, delRec.Code)

		// Get new CTag
		rec2 := caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindCalendarCollectionProperties)
		assertResponseStatus(t, rec2, 207)
		ms2 := parseMultistatus(t, rec2)
		ctag2 := getSuccessfulProp(t, ms2.Responses[0]).GetCTag

		require.NotEmpty(t, ctag1)
		require.NotEmpty(t, ctag2)
		assert.NotEqual(t, ctag1, ctag2,
			"CTag should change after a task is deleted. Before: %s, After: %s", ctag1, ctag2)
	})
}

// iOS Reminders polls only the home-set listing.
func TestHomeSetCTag(t *testing.T) {
	homeSetCTag := func(t *testing.T, e *echo.Echo) string {
		t.Helper()
		for _, r := range parseDAVResponses(t, caldavPROPFIND(t, e, "/dav/projects", "1", PropfindDiscoveryProps)) {
			if r.Href == "/dav/projects/36" {
				ctag := r.Propstats[200][csGetCTag].canonical()
				require.NotEmpty(t, ctag)
				return ctag
			}
		}
		t.Fatal("project 36 is not listed")
		return ""
	}

	t.Run("changes after a task is created", func(t *testing.T) {
		e := setupTestEnv(t)
		before := homeSetCTag(t, e)

		require.Equal(t, http.StatusCreated, caldavPUT(t, e, "/dav/projects/36/home-ctag.ics", NewVTodo("home-ctag", "Home CTag").Build()).Code)

		assert.NotEqual(t, before, homeSetCTag(t, e))
	})

	t.Run("changes after a label is added to a task", func(t *testing.T) {
		e := setupTestEnv(t)
		before := homeSetCTag(t, e)

		s := db.NewSession()
		defer s.Close()
		labelTask := &models.LabelTask{
			TaskID:  40,
			LabelID: 5,
		}
		require.NoError(t, labelTask.Create(s, &testuser15))
		require.NoError(t, s.Commit())

		assert.NotEqual(t, before, homeSetCTag(t, e))
	})
}

const filterMatchingCaldavTasks = "due_date > '2023-01-01T00:00:00+00:00'"

func favoriteTask40(t *testing.T) {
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

// A new saved filter was updated just now, which would hide a change made in the same second.
func savedFilterUpdatedLongAgo(t *testing.T) string {
	t.Helper()
	filter := savedFilter(t, &testuser15, filterMatchingCaldavTasks)
	s := db.NewSession()
	defer s.Close()
	_, err := s.Table("saved_filters").
		Where(builder.Eq{"owner_id": testuser15.ID}).
		NoAutoTime().
		Update(map[string]interface{}{"updated": time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	return filter
}

func calendarProps(t *testing.T, rec *httptest.ResponseRecorder) map[xml.Name]xmlNode {
	t.Helper()
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	responses := parseDAVResponses(t, rec)
	require.NotEmpty(t, responses)
	return responses[0].Propstats[200]
}

// Their tasks live in other projects, so the ctag must come from their own members.
func TestCTagOfPseudoCalendars(t *testing.T) {
	update := func(t *testing.T, e *echo.Echo) {
		t.Helper()
		rec := caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Changed").Due(time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)).Build())
		require.Equal(t, http.StatusNoContent, rec.Code, "Body:\n%s", rec.Body.String())
	}
	ctagOf := func(t *testing.T, e *echo.Echo, path string) string {
		t.Helper()
		ctag := calendarProps(t, caldavPROPFIND(t, e, path, "0", PropfindDiscoveryProps))[csGetCTag].canonical()
		require.NotEmpty(t, ctag)
		return ctag
	}

	t.Run("saved filter", func(t *testing.T) {
		e := setupTestEnv(t)
		filter := savedFilterUpdatedLongAgo(t)

		before := ctagOf(t, e, filter)
		update(t, e)
		assert.NotEqual(t, before, ctagOf(t, e, filter))
	})

	t.Run("favorites", func(t *testing.T) {
		e := setupTestEnv(t)
		favoriteTask40(t)

		before := ctagOf(t, e, "/dav/projects/-1")
		update(t, e)
		assert.NotEqual(t, before, ctagOf(t, e, "/dav/projects/-1"))
	})
}

// Every place a calendar's version shows reports the same one.
func TestCalendarVersionIsTheSameEverywhere(t *testing.T) {
	e := setupTestEnv(t)
	favoriteTask40(t)
	filter := savedFilterUpdatedLongAgo(t)

	listed := map[string]string{}
	for _, r := range parseDAVResponses(t, caldavPROPFIND(t, e, "/dav/projects", "1", PropfindDiscoveryProps)) {
		listed[r.Href] = r.Propstats[200][csGetCTag].canonical()
	}

	for _, path := range []string{
		"/dav/projects/36",
		"/dav/projects/-1",
		filter,
	} {
		t.Run(path, func(t *testing.T) {
			props := calendarProps(t, caldavPROPFIND(t, e, path, "0", PropfindDiscoveryProps))
			etag := props[davName("getetag")].canonical()
			require.NotEmpty(t, etag)
			assert.Equal(t, etag, props[csGetCTag].canonical())
			assert.Equal(t, "data:,"+etag, props[davName("sync-token")].canonical())
			assert.Equal(t, etag, listed[path], "home-set listing")
			for _, method := range []string{
				http.MethodGet,
				http.MethodHead,
			} {
				rec := caldavRequest(t, e, method, path, "", nil)
				require.Equal(t, http.StatusOK, rec.Code, method)
				assert.Equal(t, etag, rec.Header().Get("ETag"), method)
			}
		})
	}

	t.Run("sync-collection", func(t *testing.T) {
		props := calendarProps(t, caldavPROPFIND(t, e, "/dav/projects/36", "0", PropfindDiscoveryProps))
		rec := caldavREPORT(t, e, "/dav/projects/36", `<D:sync-collection xmlns:D="DAV:"><D:sync-token/><D:sync-level>1</D:sync-level><D:prop><D:getetag/></D:prop></D:sync-collection>`)
		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		var report struct {
			SyncToken string `xml:"sync-token"`
		}
		require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &report))
		assert.Equal(t, props[davName("sync-token")].canonical(), report.SyncToken)
	})
}

func syncCollection(token string) string {
	return `<D:sync-collection xmlns:D="DAV:"><D:sync-token>` + token +
		`</D:sync-token><D:sync-level>1</D:sync-level><D:prop><D:getetag/></D:prop></D:sync-collection>`
}

// Their deletions leave no trace, so every delta is refused and clients sync from scratch.
func TestSyncCollectionOnPseudoCalendars(t *testing.T) {
	e := setupTestEnv(t)
	favoriteTask40(t)
	filter := savedFilter(t, &testuser15, filterMatchingCaldavTasks)

	for path, members := range map[string][]string{
		"/dav/projects/-1": {"uid-caldav-test"},
		filter: {
			"uid-caldav-test",
			"uid-caldav-test-parent-task",
			"uid-caldav-test-parent-task-2",
			"uid-caldav-test-child-task",
			"uid-caldav-test-child-task-2",
			"uid-caldav-test-parent-task-another-list",
			"uid-caldav-test-child-task-another-list",
		},
	} {
		t.Run(path, func(t *testing.T) {
			rec := caldavREPORT(t, e, path, syncCollection(""))
			require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
			var want, got []string
			for _, uid := range members {
				want = append(want, path+"/"+uid+".ics")
			}
			for _, r := range parseDAVResponses(t, rec) {
				got = append(got, r.Href)
			}
			assert.ElementsMatch(t, want, got)
			var full struct {
				SyncToken string `xml:"sync-token"`
			}
			require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &full))
			require.NotEmpty(t, full.SyncToken)

			assertDAVError(t, caldavREPORT(t, e, path, syncCollection(full.SyncToken)), davName("valid-sync-token"))
		})
	}

	t.Run("a saved filter of another user", func(t *testing.T) {
		rec := caldavRequest(t, e, "REPORT", filter, syncCollection(`data:,"`+strings.TrimPrefix(filter, "/dav/projects/")+`-1"`), map[string]string{
			"Authorization": basicAuthHeader(testuser1.Username, fixturePassword),
		})
		assert.Equal(t, http.StatusNotFound, rec.Code, "Body:\n%s", rec.Body.String())
	})
}

func TestSyncCollectionMemberProperties(t *testing.T) {
	e := setupTestEnv(t)

	rec := caldavREPORT(t, e, "/dav/projects/36", `<?xml version="1.0" encoding="utf-8" ?>
<D:sync-collection xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:caldav" xmlns:X="urn:example">
  <D:sync-token/>
  <D:sync-level>1</D:sync-level>
  <D:prop><D:getetag/><C:calendar-data/><D:displayname/><X:unknown/></D:prop>
</D:sync-collection>`)
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	var synced davResponse
	for _, r := range parseDAVResponses(t, rec) {
		if r.Href == taskHref {
			synced = r
		}
	}
	require.Equal(t, taskHref, synced.Href, "Body:\n%s", rec.Body.String())

	rec = caldavREPORT(t, e, "/dav/projects/36", ReportCalendarMultiget(taskHref))
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	fetched := parseDAVResponses(t, rec)
	require.Len(t, fetched, 1)

	// The same task looks the same, whichever report fetched it.
	for _, name := range []xml.Name{
		davName("getetag"),
		calName("calendar-data"),
	} {
		assert.Equal(t, fetched[0].Propstats[200][name].canonical(), synced.Propstats[200][name].canonical(), "%v", name)
	}
	assert.Equal(t, "Title Caldav Test", synced.Propstats[200][davName("displayname")].canonical())
	assert.Contains(t, synced.Propstats[404], xml.Name{
		Space: "urn:example",
		Local: "unknown",
	})
}

// The href names an object again, so reporting it deleted would make clients drop it.
func TestSyncCollectionDeletedAndRecreated(t *testing.T) {
	e := setupTestEnv(t)
	token := `data:,"36-` + strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10) + `"`

	require.Equal(t, http.StatusNoContent, caldavDELETE(t, e, taskHref).Code)
	require.Equal(t, http.StatusCreated, caldavPUT(t, e, taskHref, NewVTodo("uid-caldav-test", "Recreated").Build()).Code)

	rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(token))
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{{
		href: taskHref,
		ok:   map[xml.Name]string{davName("getetag"): anyValue},
	}})
}

// Project 36 last changed years ago, longer than the trash retention.
func TestSyncCollectionQuietCalendar(t *testing.T) {
	e := setupTestEnv(t)
	rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(""))
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	var full struct {
		SyncToken string `xml:"sync-token"`
	}
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &full))

	rec = caldavREPORT(t, e, "/dav/projects/36", syncCollection(full.SyncToken))
	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, nil)
	var delta struct {
		SyncToken string `xml:"sync-token"`
	}
	require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &delta))
	assert.Equal(t, full.SyncToken, delta.SyncToken)
}

func TestSyncCollectionTokens(t *testing.T) {
	e := setupTestEnv(t)

	for name, token := range map[string]string{
		"malformed":                   "not-a-valid-token",
		"of another calendar":         `data:,"99-1000000000"`,
		"older than the trash window": `data:,"36-` + strconv.FormatInt(time.Now().Add(-models.TrashRetention-time.Hour).Unix(), 10) + `"`,
	} {
		t.Run(name, func(t *testing.T) {
			assertDAVError(t, caldavREPORT(t, e, "/dav/projects/36", syncCollection(token)), davName("valid-sync-token"))
		})
	}

	t.Run("from the future", func(t *testing.T) {
		rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(`data:,"36-9999999999"`))
		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		assertDAVResponses(t, rec, nil)
	})
}

func TestSyncCollectionReportsADeletion(t *testing.T) {
	e := setupTestEnv(t)
	token := `data:,"36-` + strconv.FormatInt(time.Now().Add(-time.Hour).Unix(), 10) + `"`
	require.Equal(t, http.StatusNoContent, caldavDELETE(t, e, taskHref).Code)

	rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(token))

	require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
	assertDAVResponses(t, rec, []expectedDAVResponse{{
		href:   taskHref,
		status: http.StatusNotFound,
	}})
}

func TestSyncCollectionAfterPurge(t *testing.T) {
	deletedAt := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	purge := func(t *testing.T, taskID int64) {
		t.Helper()
		s := db.NewSession()
		defer s.Close()
		_, err := s.Unscoped().ID(taskID).Cols("deleted_at").NoAutoTime().Update(&models.Task{
			DeletedAt: deletedAt,
		})
		require.NoError(t, err)
		task := &models.Task{ID: taskID}
		can, err := task.CanDeletePermanently(s, &testuser15)
		require.NoError(t, err)
		require.True(t, can)
		require.NoError(t, task.DeletePermanently(s, &testuser15))
		_, err = s.ID(int64(36)).Cols("updated").NoAutoTime().Update(&models.Project{
			Updated: deletedAt,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
	}
	tokenAt := func(at time.Time) string {
		return `data:,"36-` + strconv.FormatInt(at.Unix(), 10) + `"`
	}
	fullSync := func(t *testing.T, e *echo.Echo) string {
		t.Helper()
		rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(""))
		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		for _, r := range parseDAVResponses(t, rec) {
			assert.NotEqual(t, taskHref, r.Href)
		}
		var full struct {
			SyncToken string `xml:"sync-token"`
		}
		require.NoError(t, xml.Unmarshal(rec.Body.Bytes(), &full))
		require.NotEmpty(t, full.SyncToken)
		return full.SyncToken
	}

	t.Run("refuses tokens older than or from the second of the purge", func(t *testing.T) {
		e := setupTestEnv(t)
		purge(t, 40)
		for _, token := range []string{
			tokenAt(deletedAt.Add(-time.Second)),
			tokenAt(deletedAt),
		} {
			assertDAVError(t, caldavREPORT(t, e, "/dav/projects/36", syncCollection(token)), davName("valid-sync-token"))
		}
	})

	t.Run("accepts the token of the full resync", func(t *testing.T) {
		e := setupTestEnv(t)
		purge(t, 40)
		token := fullSync(t, e)

		rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(token))

		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		assertDAVResponses(t, rec, nil)
	})

	t.Run("lists a change from the second of the purge", func(t *testing.T) {
		e := setupTestEnv(t)
		purge(t, 40)
		token := fullSync(t, e)
		s := db.NewSession()
		_, err := s.ID(int64(41)).Cols("updated").NoAutoTime().Update(&models.Task{
			Updated: deletedAt,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		s.Close()

		rec := caldavREPORT(t, e, "/dav/projects/36", syncCollection(token))

		require.Equal(t, http.StatusMultiStatus, rec.Code, "Body:\n%s", rec.Body.String())
		assertDAVResponses(t, rec, etagOnly("/dav/projects/36/uid-caldav-test-parent-task.ics"))
	})

	t.Run("refuses the resync token after a second purge in the same second", func(t *testing.T) {
		e := setupTestEnv(t)
		purge(t, 40)
		token := fullSync(t, e)
		purge(t, 41)

		assertDAVError(t, caldavREPORT(t, e, "/dav/projects/36", syncCollection(token)), davName("valid-sync-token"))
	})
}
