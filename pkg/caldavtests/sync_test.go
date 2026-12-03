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
	"strconv"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestConditionalRequests(t *testing.T) {
	// RFC 4918 requires support for conditional requests using ETags.
	// If-Match prevents lost updates (optimistic concurrency).
	// If-None-Match prevents unnecessary downloads.

	t.Run("GET with matching If-None-Match returns 304", func(t *testing.T) {
		t.Skip("Known limitation: caldav-go does not implement If-None-Match conditional requests")
		e := setupTestEnv(t)

		// Get the task and its ETag
		rec1 := caldavGET(t, e, "/dav/projects/36/uid-caldav-test.ics")
		etag := rec1.Header().Get("ETag")
		require.NotEmpty(t, etag, "Need an ETag for this test")

		// Request again with If-None-Match
		rec2 := caldavRequest(t, e, http.MethodGet, "/dav/projects/36/uid-caldav-test.ics", "", map[string]string{
			"If-None-Match": etag,
		})

		assert.Equal(t, http.StatusNotModified, rec2.Code,
			"GET with matching If-None-Match should return 304 Not Modified. Got %d.\n"+
				"If this fails, the server doesn't support conditional GET — clients re-download unnecessarily.", rec2.Code)
	})
}

func syncCollection(token string) string {
	return `<D:sync-collection xmlns:D="DAV:"><D:sync-token>` + token +
		`</D:sync-token><D:sync-level>1</D:sync-level><D:prop><D:getetag/></D:prop></D:sync-collection>`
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
