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
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

// TestBulkTaskV2 covers PUT /tasks/bulk. It drives the Echo+Huma stack directly
// (humaRequest/humaTokenFor) because webHandlerTestV2's buildURL only models
// base[/{id}] paths, not action sub-paths.
func TestBulkTaskV2(t *testing.T) {
	t.Run("updates multiple tasks the user can write", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)

		// Tasks 1 and 2 both live in project 1, which testuser1 owns.
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
			`{"task_ids":[1,2],"fields":["title"],"values":{"title":"bulkupdated"}}`, token, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "title": "bulkupdated"}, false)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 2, "title": "bulkupdated"}, false)
	})

	t.Run("label changes preserve other labels and task fields", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)
		for _, fields := range []string{"", `,"fields":["priority"],"values":{"priority":3}`} {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
				`{"task_ids":[1,3,1],"label_changes":{"add":[7,7],"remove":[2]}`+fields+`}`, token, "")
			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			var body models.BulkTask
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
			require.Len(t, body.Tasks, 2)
			for i, want := range [][]int64{{4, 7}, {7}} {
				var ids []int64
				for _, label := range body.Tasks[i].Labels {
					ids = append(ids, label.ID)
				}
				assert.ElementsMatch(t, want, ids)
			}
		}
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
			`{"task_ids":[1,3],"label_changes":{"remove":[4,7]}}`, token, "")
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		var cleared models.BulkTask
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cleared))
		require.Len(t, cleared.Tasks, 2)
		for _, task := range cleared.Tasks {
			assert.Equal(t, []*models.Label{}, task.Labels)
		}
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "description": "Lorem Ipsum", "priority": 3}, false)
		db.AssertMissing(t, "label_tasks", map[string]interface{}{"task_id": 1, "label_id": 4})
		db.AssertMissing(t, "label_tasks", map[string]interface{}{"task_id": 3, "label_id": 7})
		db.AssertExists(t, "label_tasks", map[string]interface{}{"task_id": 2, "label_id": 4}, false)
	})
	t.Run("invalid label edits leave fields and labels intact", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)
		for _, tc := range []struct {
			changes string
			status  int
		}{
			{`{"add":[7,6],"remove":[4]}`, http.StatusForbidden},
			{`{"add":[7],"remove":[7]}`, http.StatusBadRequest},
		} {
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
				`{"task_ids":[1,3],"fields":["title"],"values":{"title":"rolled back"},"label_changes":`+tc.changes+`}`, token, "")
			assert.Equal(t, tc.status, rec.Code, rec.Body.String())
			db.AssertMissing(t, "tasks", map[string]interface{}{"title": "rolled back"})
			db.AssertMissing(t, "label_tasks", map[string]interface{}{"task_id": 1, "label_id": 7})
			db.AssertExists(t, "label_tasks", map[string]interface{}{"task_id": 1, "label_id": 4}, false)
		}
	})

	t.Run("a rejected field rolls back label edits", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
			`{"task_ids":[1,3],"fields":["unknown"],"label_changes":{"add":[7],"remove":[4]}}`, token, "")
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		db.AssertExists(t, "label_tasks", map[string]interface{}{"task_id": 1, "label_id": 4}, false)
		db.AssertMissing(t, "label_tasks", map[string]interface{}{"task_id": 3, "label_id": 7})
	})

	t.Run("bucket id does not move the tasks and returns each stored bucket", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)

		// In kanban view 4, task 1 sits in bucket 1 and task 3 in bucket 2.
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
			`{"task_ids":[1,3],"fields":["bucket_id"],"values":{"bucket_id":3}}`, token, "")
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

		bt := &models.BulkTask{}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), bt))
		returned := map[int64]int64{}
		for _, task := range bt.Tasks {
			returned[task.ID] = task.BucketID
		}
		assert.Equal(t, map[int64]int64{
			1: 1,
			3: 2,
		}, returned)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":         1,
			"project_view_id": 4,
			"bucket_id":       1,
		}, false)
		db.AssertExists(t, "task_buckets", map[string]interface{}{
			"task_id":         3,
			"project_view_id": 4,
			"bucket_id":       2,
		}, false)
	})

	t.Run("forbidden when missing write on one involved project", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)

		// Task 1 is in project 1 (owned), task 32 in project 3 (read-only share).
		// CanUpdate fans the write check across both projects, so the whole
		// request is rejected and neither task changes.
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
			`{"task_ids":[1,32],"fields":["title"],"values":{"title":"shouldnothappen"}}`, token, "")
		require.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())

		db.AssertMissing(t, "tasks", map[string]interface{}{"title": "shouldnothappen"})
	})

	t.Run("empty task_ids is rejected", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		token := humaTokenFor(t, &testuser1)

		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
			`{"task_ids":[],"fields":["title"],"values":{"title":"bulkupdated"}}`, token, "")
		require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeBulkTasksNeedAtLeastOne), "body: %s", rec.Body.String())
	})

	t.Run("missing or empty fields is rejected", func(t *testing.T) {
		for name, body := range map[string]string{
			"missing":             `{"task_ids":[1],"values":{"priority":3}}`,
			"empty":               `{"task_ids":[1],"fields":[],"values":{"priority":3}}`,
			"empty label changes": `{"task_ids":[1],"label_changes":{"add":[],"remove":[]}}`,
		} {
			t.Run(name, func(t *testing.T) {
				e, err := setupTestEnv()
				require.NoError(t, err)
				token := humaTokenFor(t, &testuser1)

				rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk", body, token, "")
				require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
				assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeBulkTaskFieldsRequired), "body: %s", rec.Body.String())
				db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "description": "Lorem Ipsum"}, false)
			})
		}
	})

	t.Run("selector", func(t *testing.T) {
		put := func(t *testing.T, body string) (*httptest.ResponseRecorder, bulkResponse) {
			t.Helper()
			e, err := setupTestEnv()
			require.NoError(t, err)
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk", body, humaTokenFor(t, &testuser1), "")
			var res bulkResponse
			if rec.Code == http.StatusOK {
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
			}
			return rec, res
		}

		t.Run("updates what the list endpoint returns for the same filter and search", func(t *testing.T) {
			e, err := setupTestEnv()
			require.NoError(t, err)
			token := humaTokenFor(t, &testuser1)

			list := humaRequest(t, e, http.MethodGet, "/api/v2/projects/1/views/1/tasks?filter=done%3Dfalse&q=task&per_page=100", "", token, "")
			require.Equal(t, http.StatusOK, list.Code, "body: %s", list.Body.String())
			var listed struct {
				Items []struct {
					ID int64 `json:"id"`
				} `json:"items"`
			}
			require.NoError(t, json.Unmarshal(list.Body.Bytes(), &listed))
			want := []int64{}
			for _, it := range listed.Items {
				want = append(want, it.ID)
			}
			require.Greater(t, len(want), 1)

			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
				`{"selector":{"project_id":1,"project_view_id":1,"filter":"done=false","s":"task"},"fields":["title"],"values":{"title":"bulkupdated"}}`, token, "")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			var res bulkResponse
			require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
			got := []int64{}
			for _, tk := range res.Tasks {
				got = append(got, tk.ID)
			}
			assert.ElementsMatch(t, want, got)
			for _, id := range want {
				db.AssertExists(t, "tasks", map[string]interface{}{"id": id, "title": "bulkupdated"}, false)
			}
			db.AssertMissing(t, "tasks", map[string]interface{}{"id": 2, "title": "bulkupdated"})
		})

		t.Run("task_ids together with a selector is rejected", func(t *testing.T) {
			rec, _ := put(t, `{"task_ids":[1],"selector":{"project_id":1,"project_view_id":1},"fields":["title"],"values":{"title":"shouldnothappen"}}`)
			require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
			assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeBulkTaskSelectionConflict))
			db.AssertMissing(t, "tasks", map[string]interface{}{"title": "shouldnothappen"})
		})

		t.Run("selector matching nothing is rejected", func(t *testing.T) {
			rec, _ := put(t, `{"selector":{"project_id":1,"project_view_id":1,"filter":"id = 99999"},"fields":["title"],"values":{"title":"bulkupdated"}}`)
			require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
			assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeBulkTasksNeedAtLeastOne))
		})

		t.Run("missing project or view id is rejected", func(t *testing.T) {
			// Absent ids fail schema validation (422); explicit zeros reach the model (400).
			for name, tc := range map[string]struct {
				selector string
				status   int
			}{
				"no project": {`{"project_view_id":1}`, http.StatusUnprocessableEntity},
				"no view":    {`{"project_id":1}`, http.StatusUnprocessableEntity},
				"zero ids":   {`{"project_id":0,"project_view_id":0}`, http.StatusBadRequest},
			} {
				t.Run(name, func(t *testing.T) {
					rec, _ := put(t, `{"selector":`+tc.selector+`,"fields":["title"],"values":{"title":"shouldnothappen"}}`)
					require.Equal(t, tc.status, rec.Code, "body: %s", rec.Body.String())
					db.AssertMissing(t, "tasks", map[string]interface{}{"title": "shouldnothappen"})
				})
			}
		})

		t.Run("saved filter project is rejected", func(t *testing.T) {
			rec, _ := put(t, `{"selector":{"project_id":-2,"project_view_id":1},"fields":["title"],"values":{"title":"shouldnothappen"}}`)
			require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
			assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, models.ErrCodeInvalidData))
			db.AssertMissing(t, "tasks", map[string]interface{}{"title": "shouldnothappen"})
		})

		t.Run("forbidden without read access on the selector's project", func(t *testing.T) {
			rec, _ := put(t, `{"selector":{"project_id":2,"project_view_id":5},"fields":["title"],"values":{"title":"shouldnothappen"}}`)
			require.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
			db.AssertMissing(t, "tasks", map[string]interface{}{"title": "shouldnothappen"})
		})

		t.Run("forbidden with read-only access on the selector's project", func(t *testing.T) {
			rec, _ := put(t, `{"selector":{"project_id":3,"project_view_id":9},"fields":["title"],"values":{"title":"shouldnothappen"}}`)
			require.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
			db.AssertMissing(t, "tasks", map[string]interface{}{"title": "shouldnothappen"})
		})

		t.Run("move is forbidden without write on the target project", func(t *testing.T) {
			rec, _ := put(t, `{"selector":{"project_id":1,"project_view_id":1,"filter":"id = 1"},"fields":["project_id"],"values":{"project_id":3}}`)
			require.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
			db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "project_id": 1}, false)
		})

		t.Run("move succeeds with write on the target project", func(t *testing.T) {
			rec, _ := put(t, `{"selector":{"project_id":1,"project_view_id":1,"filter":"id = 1"},"fields":["project_id"],"values":{"project_id":10}}`)
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "project_id": 10}, false)
		})
	})

	t.Run("move into a bucket", func(t *testing.T) {
		// Project 1's kanban view 4: default bucket 1, done bucket 3, bucket 2 full (limit 3).
		// Tasks 19 and 20 live in the writable projects 10 and 11.
		type moved struct {
			Tasks []struct {
				ID       int64 `json:"id"`
				Done     bool  `json:"done"`
				BucketID int64 `json:"bucket_id"`
			} `json:"tasks"`
		}
		put := func(t *testing.T, body string) (*httptest.ResponseRecorder, moved) {
			t.Helper()
			e, err := setupTestEnv()
			require.NoError(t, err)
			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk", body, humaTokenFor(t, &testuser1), "")
			var res moved
			if rec.Code == http.StatusOK {
				require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
			}
			return rec, res
		}
		addBucket := func(t *testing.T, viewID int64) int64 {
			t.Helper()
			s := db.NewSession()
			defer s.Close()
			b := &models.Bucket{Title: "landing", ProjectViewID: viewID, CreatedByID: 1, Position: 100}
			_, err := s.Insert(b)
			require.NoError(t, err)
			require.NoError(t, s.Commit())
			return b.ID
		}
		body := func(ids string, bucketID int64) string {
			return fmt.Sprintf(`{"task_ids":%s,"fields":["project_id","bucket_id"],"values":{"project_id":1,"bucket_id":%d}}`, ids, bucketID)
		}
		assertNotMoved := func(t *testing.T) {
			t.Helper()
			db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "project_id": 10}, false)
			db.AssertExists(t, "tasks", map[string]interface{}{"id": 20, "project_id": 11}, false)
			db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": 40, "bucket_id": 10}, false)
			db.AssertMissing(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": 4})
			db.AssertMissing(t, "task_buckets", map[string]interface{}{"task_id": 20, "project_view_id": 4})
			db.AssertCount(t, "task_buckets", builder.Eq{"bucket_id": 2}, 3)
		}

		t.Run("lands in the chosen bucket", func(t *testing.T) {
			e, err := setupTestEnv()
			require.NoError(t, err)
			bucketID := addBucket(t, 4)

			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk", body("[19,20]", bucketID), humaTokenFor(t, &testuser1), "")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			for _, id := range []int64{19, 20} {
				db.AssertExists(t, "tasks", map[string]interface{}{"id": id, "project_id": 1}, false)
				db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": id, "project_view_id": 4, "bucket_id": bucketID}, false)
			}
		})

		t.Run("open task into the done bucket becomes done", func(t *testing.T) {
			rec, res := put(t, body("[19]", 3))
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			require.Len(t, res.Tasks, 1)
			assert.True(t, res.Tasks[0].Done)
			db.AssertExists(t, "tasks", map[string]interface{}{"id": 19, "project_id": 1, "done": true}, false)
			db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": 4, "bucket_id": 3}, false)
		})

		t.Run("limit overrun is 412 and changes nothing", func(t *testing.T) {
			rec, _ := put(t, body("[19,20]", 2))
			require.Equal(t, http.StatusPreconditionFailed, rec.Code, "body: %s", rec.Body.String())
			assertNotMoved(t)
		})

		t.Run("bucket of another project is 404 and changes nothing", func(t *testing.T) {
			rec, _ := put(t, body("[19,20]", 4))
			require.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
			assertNotMoved(t)
		})

		t.Run("unknown bucket is 404 and changes nothing", func(t *testing.T) {
			rec, _ := put(t, body("[19,20]", 99999))
			require.Equal(t, http.StatusNotFound, rec.Code, "body: %s", rec.Body.String())
			assertNotMoved(t)
		})

		t.Run("bucket in a list view is 400 and changes nothing", func(t *testing.T) {
			e, err := setupTestEnv()
			require.NoError(t, err)
			bucketID := addBucket(t, 1)

			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk", body("[19,20]", bucketID), humaTokenFor(t, &testuser1), "")
			require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
			assertNotMoved(t)
		})

		t.Run("works with a selector", func(t *testing.T) {
			e, err := setupTestEnv()
			require.NoError(t, err)
			bucketID := addBucket(t, 4)

			rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk",
				fmt.Sprintf(`{"selector":{"project_id":10,"project_view_id":37,"filter":"id = 19"},"fields":["project_id","bucket_id"],"values":{"project_id":1,"bucket_id":%d}}`, bucketID),
				humaTokenFor(t, &testuser1), "")
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())
			db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": 4, "bucket_id": bucketID}, false)
		})
	})
}

type bulkResponse struct {
	Tasks []struct {
		ID int64 `json:"id"`
	} `json:"tasks"`
}
