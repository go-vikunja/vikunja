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
	"strings"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

// TestHumaTask mirrors v1's TestTask so v2 contract parity is readable
// side-by-side. Read/update/delete address a task by its numeric id; create
// and by-index live on project-scoped paths that don't fit the harness's
// basePath/{id} shape, so those use humaRequest against a shared env.
//
// Fixture topology the matrix relies on (pkg/db/fixtures/tasks.yml +
// project shares):
//   - #1: user1's own task in project 1 (admin) — readable/updatable/deletable.
//   - #14: project shared read-only via team — forbidden to write/delete.
//   - #34: project 20, private to user13 — invisible to user1.
//   - project 6: shared read-only; project 7/8: shared write/admin via team.
func TestHumaTask(t *testing.T) {
	testHandler := webHandlerTestV2{
		user:     &testuser1,
		basePath: "/api/v2/tasks",
		idParam:  "task",
		t:        t,
	}

	t.Run("ReadOne", func(t *testing.T) {
		t.Run("Normal", func(t *testing.T) {
			rec, err := testHandler.testReadOneWithUser(nil, map[string]string{"task": "1"})
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"id":1`)
			assert.Contains(t, rec.Body.String(), `"title":"task #1"`)
			assert.Contains(t, rec.Body.String(), `"max_permission":2`) // owner = admin
			assert.NotEmpty(t, rec.Result().Header.Get("ETag"))
		})
		t.Run("Nonexisting", func(t *testing.T) {
			_, err := testHandler.testReadOneWithUser(nil, map[string]string{"task": "99999"})
			require.Error(t, err)
			// CanRead resolves the task before the project check, so a missing
			// task surfaces as 404, not the 403 the label read uses.
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))
		})
		t.Run("Forbidden - private project", func(t *testing.T) {
			// Task #34 lives in project 20, private to user13.
			_, err := testHandler.testReadOneWithUser(nil, map[string]string{"task": "34"})
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
	})

	// The v2 harness loads fixtures once and reuses the env across subtests,
	// so each mutating subtest targets a distinct task to stay order-independent
	// (unlike v1's webHandlerTest, which reloads fixtures per request).
	t.Run("Update", func(t *testing.T) {
		t.Run("Normal", func(t *testing.T) {
			rec, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "3"}, `{"title":"Lorem Ipsum"}`)
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"title":"Lorem Ipsum"`)
			assert.NotContains(t, rec.Body.String(), `"title":"task #3 high prio"`)
		})
		t.Run("Move to another project", func(t *testing.T) {
			rec, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "4"}, `{"project_id":7}`)
			require.NoError(t, err)
			assert.Contains(t, rec.Body.String(), `"project_id":7`)
		})
		t.Run("Nonexisting", func(t *testing.T) {
			_, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "99999"}, `{"title":"x"}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))
		})
		t.Run("Forbidden - read-only share", func(t *testing.T) {
			_, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "14"}, `{"title":"x"}`)
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
		t.Run("Forbidden - move into a project the user can't write", func(t *testing.T) {
			_, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "5"}, `{"project_id":20}`)
			require.Error(t, err)
			assertHandlerErrorCode(t, err, models.ErrorCodeGenericForbidden)
		})
		t.Run("Bucket id does not move the task and returns the stored bucket", func(t *testing.T) {
			// Task 9 sits in bucket 1 of kanban view 4; bucket 2 is in the same view.
			rec, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "9"}, `{"title":"bucket stays","bucket_id":2}`)
			require.NoError(t, err)
			updated := &models.Task{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), updated))
			assert.Equal(t, int64(1), updated.BucketID)
			db.AssertExists(t, "task_buckets", map[string]interface{}{
				"task_id":         9,
				"project_view_id": 4,
				"bucket_id":       1,
			}, false)
		})
		t.Run("Bucket id outside the task's project returns 0", func(t *testing.T) {
			// Bucket 4 belongs to project 2's kanban view; task 10 is in project 1.
			rec, err := testHandler.testUpdateWithUser(nil, map[string]string{"task": "10"}, `{"title":"foreign bucket","bucket_id":4}`)
			require.NoError(t, err)
			updated := &models.Task{}
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), updated))
			assert.Equal(t, int64(0), updated.BucketID)
			db.AssertExists(t, "task_buckets", map[string]interface{}{
				"task_id":         10,
				"project_view_id": 4,
				"bucket_id":       1,
			}, false)
		})
	})

	t.Run("Delete", func(t *testing.T) {
		t.Run("Normal", func(t *testing.T) {
			rec, err := testHandler.testDeleteWithUser(nil, map[string]string{"task": "2"})
			require.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, rec.Code)
			assert.Empty(t, rec.Body.String())

			// The task is soft-deleted: gone through the API, still in the db
			_, err = testHandler.testReadOneWithUser(nil, map[string]string{"task": "2"})
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))

			collection := humaRequest(t, testHandler.e, http.MethodGet, "/api/v2/projects/1/tasks", "", humaTokenFor(t, &testuser1), "")
			require.Equal(t, http.StatusOK, collection.Code)
			for _, raw := range decodePaginatedTaskItems(t, collection) {
				var item struct {
					ID int64 `json:"id"`
				}
				require.NoError(t, json.Unmarshal(raw, &item))
				assert.NotEqual(t, int64(2), item.ID, "the soft-deleted task must not appear in the project collection")
			}

			db.AssertCount(t, "tasks", builder.And(builder.Eq{"id": 2}, builder.NotNull{"deleted_at"}), 1)
		})
		t.Run("Nonexisting", func(t *testing.T) {
			_, err := testHandler.testDeleteWithUser(nil, map[string]string{"task": "99999"})
			require.Error(t, err)
			assert.Equal(t, http.StatusNotFound, getHTTPErrorCode(err))
		})
		t.Run("Forbidden - read-only share", func(t *testing.T) {
			_, err := testHandler.testDeleteWithUser(nil, map[string]string{"task": "14"})
			require.Error(t, err)
			assert.Equal(t, http.StatusForbidden, getHTTPErrorCode(err))
		})
		t.Run("Shared via team write", func(t *testing.T) {
			rec, err := testHandler.testDeleteWithUser(nil, map[string]string{"task": "16"})
			require.NoError(t, err)
			assert.Equal(t, http.StatusNoContent, rec.Code)
		})
	})
}

// TestHumaTask_Create covers the project-scoped create path, which the harness
// basePath shape can't express. Mirrors v1's TestTask/Create matrix.
func TestHumaTask_Create(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())

	create := func(project, body string) *httptest.ResponseRecorder {
		return humaRequest(t, h.e, http.MethodPost, "/api/v2/projects/"+project+"/tasks", body, humaTokenFor(t, &testuser1), "")
	}

	t.Run("Normal", func(t *testing.T) {
		rec := create("1", `{"title":"Lorem Ipsum"}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"title":"Lorem Ipsum"`)
		assert.Contains(t, rec.Body.String(), `"project_id":1`)
	})
	t.Run("Labels are not echoed", func(t *testing.T) {
		rec := create("1", `{"title":"no labels","labels":[{"title":"newlabel"}]}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		created := &models.Task{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), created))
		assert.Empty(t, created.Labels)
	})
	t.Run("Project id from body is ignored - URL wins", func(t *testing.T) {
		rec := create("1", `{"title":"url wins","project_id":7}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"project_id":1`)
		assert.NotContains(t, rec.Body.String(), `"project_id":7`)
	})
	t.Run("Read-only index is ignored", func(t *testing.T) {
		// Reload so project 1's counter (fixture: 34) is deterministic despite earlier subtests advancing it.
		require.NoError(t, db.LoadFixtures())

		rec := create("1", `{"title":"client index","index":9223372036854775807}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		first := &models.Task{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), first))
		assert.Equal(t, int64(35), first.Index)

		rec = create("1", `{"title":"next index"}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		next := &models.Task{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), next))
		assert.Equal(t, int64(36), next.Index)
	})
	t.Run("Returns the stored position for every view", func(t *testing.T) {
		rec := create("1", `{"title":"positioned"}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		created := &models.Task{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), created))

		s := db.NewSession()
		defer s.Close()
		stored := []*models.TaskPosition{}
		require.NoError(t, s.Where("task_id = ?", created.ID).OrderBy("project_view_id asc").Find(&stored))
		require.NotEmpty(t, stored)
		assertPositionsMatch(t, stored, created.Positions)
	})
	t.Run("Nonexisting project", func(t *testing.T) {
		rec := create("9999", `{"title":"x"}`)
		assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeProjectDoesNotExist))
	})
	t.Run("Forbidden - private project", func(t *testing.T) {
		rec := create("20", `{"title":"x"}`)
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
	t.Run("Forbidden - read-only share", func(t *testing.T) {
		rec := create("6", `{"title":"x"}`)
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
	t.Run("Shared via team write", func(t *testing.T) {
		rec := create("7", `{"title":"Lorem Ipsum"}`)
		require.Equal(t, http.StatusCreated, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"title":"Lorem Ipsum"`)
	})
	t.Run("Empty title is rejected", func(t *testing.T) {
		rec := create("1", `{"title":""}`)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, "body: %s", rec.Body.String())
	})
}

func assertPositionsMatch(t *testing.T, stored, returned []*models.TaskPosition) {
	t.Helper()
	byView := func(positions []*models.TaskPosition) map[int64]float64 {
		m := make(map[int64]float64, len(positions))
		for _, p := range positions {
			m[p.ProjectViewID] = p.Position
		}
		return m
	}
	assert.Equal(t, byView(stored), byView(returned))
}

// TestHumaTask_ReadByIndex covers the by-index route, including the textual
// project-identifier resolution that v1 does in echo middleware. Mirrors v1's
// TestTaskByProjectIndex and TestTask/ReadOneByIndex.
func TestHumaTask_ReadByIndex(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())

	get := func(project, index string) *httptest.ResponseRecorder {
		return humaRequest(t, h.e, http.MethodGet,
			fmt.Sprintf("/api/v2/projects/%s/tasks/by-index/%s", project, index), "", humaTokenFor(t, &testuser1), "")
	}

	t.Run("By numeric project id", func(t *testing.T) {
		rec := get("1", "1")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"id":1`)
		assert.Contains(t, rec.Body.String(), `"index":1`)
	})
	t.Run("By textual project identifier", func(t *testing.T) {
		// Project 1 has identifier "TEST1".
		rec := get("TEST1", "1")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"id":1`)
	})
	t.Run("Identifier match is case-insensitive", func(t *testing.T) {
		rec := get("test1", "1")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"id":1`)
	})
	t.Run("Unknown identifier returns ErrProjectDoesNotExist", func(t *testing.T) {
		rec := get("does-not-exist", "1")
		assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeProjectDoesNotExist))
	})
	t.Run("Identifier of an inaccessible project looks like an unknown one", func(t *testing.T) {
		rec := get("TEST2", "1")
		assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeProjectDoesNotExist))
	})
	t.Run("Nonexistent index returns 404", func(t *testing.T) {
		rec := get("1", "99999")
		assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
	})
	t.Run("No permission returns 403", func(t *testing.T) {
		// Project 2 is inaccessible to user1; must be 403, not a 404 oracle.
		rec := get("2", "1")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
	t.Run("Trashed task returns ErrTaskIsInTrash", func(t *testing.T) {
		rec := get("1", "34")
		assert.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeTaskIsInTrash))

		rec = humaRequest(t, h.e, http.MethodGet, "/api/v2/projects/1/tasks/by-index/34", "", humaTokenFor(t, &testuser13), "")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})
}

func TestHumaTask_ReadByIndexAliases(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())
	token := humaTokenFor(t, &testuser1)

	s := db.NewSession()
	_, err := s.Insert(
		&models.TaskIndexAlias{ProjectID: 3, Index: 90, TaskID: 1},
		&models.TaskIndexAlias{ProjectID: 3, Index: 91, TaskID: 2},
		&models.TaskIndexAlias{ProjectID: 3, Index: 92, TaskID: 34},
		&models.TaskIndexAlias{ProjectID: 3, Index: 93, TaskID: 1},
		&models.TaskIndexAlias{ProjectID: 3, Index: 94, TaskID: 12},
		&models.TaskIndexAlias{ProjectID: 3, Index: 95, TaskID: 99999},
		&models.TaskIndexAlias{ProjectID: 4, Index: 90, TaskID: 1},
		&models.TaskIndexAlias{ProjectID: 1, Index: 1, TaskID: 13},
		&models.TaskIndexAlias{ProjectID: 2, Index: 1, TaskID: 1},
	)
	require.NoError(t, err)
	require.NoError(t, (&models.Task{ID: 2}).Delete(s, &testuser1))
	moved := &models.Task{ID: 12, ProjectID: 7}
	require.NoError(t, moved.Update(s, &testuser1))
	require.Equal(t, int64(2), moved.Index)
	require.NoError(t, s.Commit())
	require.NoError(t, s.Close())

	get := func(path string) *httptest.ResponseRecorder {
		return humaRequest(t, h.e, http.MethodGet, path, "", token, "")
	}

	t.Run("redirect preserves the raw query", func(t *testing.T) {
		rec := get("/api/v2/projects/3/tasks/by-index/90?expand=comments&expand=reactions&format=markdown")
		require.Equal(t, http.StatusTemporaryRedirect, rec.Code, "body: %s", rec.Body.String())
		assert.Equal(t, "/api/v2/projects/1/tasks/by-index/1?expand=comments&expand=reactions&format=markdown", rec.Header().Get("Location"))
		assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	})

	t.Run("multiple aliases redirect directly to the current address", func(t *testing.T) {
		for _, index := range []string{"90", "93"} {
			rec := get("/api/v2/projects/3/tasks/by-index/" + index)
			require.Equal(t, http.StatusTemporaryRedirect, rec.Code)
			assert.Equal(t, "/api/v2/projects/1/tasks/by-index/1", rec.Header().Get("Location"))
		}
	})

	t.Run("a later move changes the redirect destination", func(t *testing.T) {
		rec := get("/api/v2/projects/3/tasks/by-index/94")
		require.Equal(t, http.StatusTemporaryRedirect, rec.Code)
		assert.Equal(t, "/api/v2/projects/7/tasks/by-index/2", rec.Header().Get("Location"))

		s := db.NewSession()
		movedAgain := &models.Task{ID: 12, ProjectID: 1}
		require.NoError(t, movedAgain.Update(s, &testuser1))
		require.Equal(t, int64(35), movedAgain.Index)
		require.NoError(t, s.Commit())
		require.NoError(t, s.Close())

		rec = get("/api/v2/projects/3/tasks/by-index/94")
		require.Equal(t, http.StatusTemporaryRedirect, rec.Code)
		assert.Equal(t, "/api/v2/projects/1/tasks/by-index/35", rec.Header().Get("Location"))
	})

	t.Run("current task wins over an inconsistent alias", func(t *testing.T) {
		rec := get("/api/v2/projects/1/tasks/by-index/1")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"id":1`)
		assert.Empty(t, rec.Header().Get("Location"))
	})

	t.Run("direct permission errors do not fall back", func(t *testing.T) {
		rec := get("/api/v2/projects/2/tasks/by-index/1")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		assert.Empty(t, rec.Header().Get("Location"))
	})

	t.Run("unauthorized alias target is forbidden without a location", func(t *testing.T) {
		rec := get("/api/v2/projects/3/tasks/by-index/92")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		assert.Empty(t, rec.Header().Get("Location"))
	})

	t.Run("alias in an unreadable source project is forbidden without a location", func(t *testing.T) {
		rec := get("/api/v2/projects/4/tasks/by-index/90")
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
		assert.Empty(t, rec.Header().Get("Location"))
	})

	t.Run("missing aliases and targets return not found", func(t *testing.T) {
		for _, index := range []string{"91", "95", "999"} {
			rec := get("/api/v2/projects/3/tasks/by-index/" + index)
			assert.Equal(t, http.StatusNotFound, rec.Code, "index %s body: %s", index, rec.Body.String())
			assert.Empty(t, rec.Header().Get("Location"))
		}
	})
}

func TestHumaTask_ReadByIndexOpenAPI(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	rec := humaRequest(t, e, http.MethodGet, "/api/v2/openapi.json", "", "", "")
	require.Equal(t, http.StatusOK, rec.Code)

	var spec map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &spec))
	paths, ok := spec["paths"].(map[string]any)
	require.True(t, ok)
	path, ok := paths["/projects/{project}/tasks/by-index/{index}"].(map[string]any)
	require.True(t, ok)
	operation, ok := path["get"].(map[string]any)
	require.True(t, ok)
	responses, ok := operation["responses"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, responses, "200")
	redirect, ok := responses["307"].(map[string]any)
	require.True(t, ok)
	headers, ok := redirect["headers"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, headers, "Location")
	assert.Contains(t, headers, "Cache-Control")

	defaultError, ok := responses["default"].(map[string]any)
	require.True(t, ok)
	content, ok := defaultError["content"].(map[string]any)
	require.True(t, ok)
	problem, ok := content["application/problem+json"].(map[string]any)
	require.True(t, ok)
	schema, ok := problem["schema"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "#/components/schemas/VikunjaErrorModel", schema["$ref"])
}

// TestHumaTask_Expand asserts the expand query param populates the extra,
// more expensive fields, is repeatable (explode), and rejects unknown values.
// comment_count and reactions are genuinely gated on the flag, so they prove
// the param is wired through; subtasks-as-related-tasks load regardless.
func TestHumaTask_Expand(t *testing.T) {
	h := webHandlerTestV2{user: &testuser1, t: t}
	require.NoError(t, h.ensureEnv())
	tok := humaTokenFor(t, &testuser1)

	t.Run("absent leaves expand-gated fields empty", func(t *testing.T) {
		rec := humaRequest(t, h.e, http.MethodGet, "/api/v2/tasks/1", "", tok, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.NotContains(t, rec.Body.String(), `"comment_count":`)
		assert.NotContains(t, rec.Body.String(), `"reactions":{`)
	})
	t.Run("comment_count", func(t *testing.T) {
		rec := humaRequest(t, h.e, http.MethodGet, "/api/v2/tasks/1?expand=comment_count", "", tok, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"comment_count":`, "comment_count must be present: %s", rec.Body.String())
	})
	t.Run("reactions", func(t *testing.T) {
		// Task #1 has reaction fixture #1.
		rec := humaRequest(t, h.e, http.MethodGet, "/api/v2/tasks/1?expand=reactions", "", tok, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"reactions":{`, "reactions must be embedded: %s", rec.Body.String())
	})
	t.Run("repeated param applies every value", func(t *testing.T) {
		// explode binding: both ?expand= values take effect, not just the first.
		rec := humaRequest(t, h.e, http.MethodGet, "/api/v2/tasks/1?expand=comment_count&expand=reactions", "", tok, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), `"comment_count":`)
		assert.Contains(t, rec.Body.String(), `"reactions":{`)
	})
	t.Run("invalid value is rejected", func(t *testing.T) {
		rec := humaRequest(t, h.e, http.MethodGet, "/api/v2/tasks/1?expand=bogus", "", tok, "")
		// enum on the query param makes Huma reject it as a 422 before the handler.
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, "body: %s", rec.Body.String())
	})
}

// TestHumaTask_ETagReturns304 covers the v2-only conditional-read behaviour.
func TestHumaTask_ETagReturns304(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	token := humaTokenFor(t, &testuser1)

	rec := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1", "", token, "")
	require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
	etag := rec.Header().Get("ETag")
	require.NotEmpty(t, etag)

	req := httptest.NewRequest(http.MethodGet, "/api/v2/tasks/1", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("If-None-Match", etag)
	rec = httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNotModified, rec.Code, "body: %s", rec.Body.String())
}

func TestHumaTask_ETagChangesAcrossSameSecondWrites(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	token := humaTokenFor(t, &testuser1)

	rec := humaRequest(t, e, http.MethodPatch, "/api/v2/tasks/1", `{"priority":1}`, token, "application/merge-patch+json")
	require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
	get1 := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1", "", token, "")
	require.Equal(t, http.StatusOK, get1.Code, "body: %s", get1.Body.String())
	etag1 := get1.Header().Get("ETag")
	require.NotEmpty(t, etag1)

	rec = humaRequest(t, e, http.MethodPatch, "/api/v2/tasks/1", `{"priority":2}`, token, "application/merge-patch+json")
	require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
	get2 := humaRequest(t, e, http.MethodGet, "/api/v2/tasks/1", "", token, "")
	require.Equal(t, http.StatusOK, get2.Code, "body: %s", get2.Body.String())
	etag2 := get2.Header().Get("ETag")
	require.NotEmpty(t, etag2)

	assert.NotEqual(t, etag1, etag2)

	req := httptest.NewRequest(http.MethodGet, "/api/v2/tasks/1", strings.NewReader(""))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("If-None-Match", etag1)
	revalidated := httptest.NewRecorder()
	e.ServeHTTP(revalidated, req)
	require.Equal(t, http.StatusOK, revalidated.Code, "body: %s", revalidated.Body.String())
	assert.Equal(t, etag2, revalidated.Header().Get("ETag"))

	var body models.Task
	require.NoError(t, json.Unmarshal(revalidated.Body.Bytes(), &body))
	assert.Equal(t, int64(2), body.Priority)
}
