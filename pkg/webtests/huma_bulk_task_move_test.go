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
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
)

type bucketMoveResponse struct {
	TaskIDs []int64 `json:"task_ids"`
	Tasks   []struct {
		ID       int64     `json:"id"`
		Title    string    `json:"title"`
		BucketID int64     `json:"bucket_id"`
		Position float64   `json:"position"`
		Done     bool      `json:"done"`
		DoneAt   time.Time `json:"done_at"`
		DueDate  time.Time `json:"due_date"`
	} `json:"tasks"`
}

func TestBulkTaskBucketMoveV2(t *testing.T) {
	// The bucket in view 4 of project 1 holds the tasks 27@100, 29@250 and 30@700.
	setup := func(t *testing.T, limit int64) (e *echo.Echo, bucketID int64) {
		t.Helper()
		e, err := setupTestEnv()
		require.NoError(t, err)
		s := db.NewSession()
		defer s.Close()

		b := &models.Bucket{
			Title:         "target",
			ProjectViewID: 4,
			Limit:         limit,
			CreatedByID:   1,
			Position:      100,
		}
		_, err = s.Insert(b)
		require.NoError(t, err)

		seated := []*models.TaskBucket{}
		require.NoError(t, s.Where("project_view_id = ?", 4).OrderBy("task_id").Find(&seated))
		positions := map[int64]float64{
			27: 100,
			29: 250,
			30: 700,
		}
		for i, tb := range seated {
			position, held := positions[tb.TaskID]
			if held {
				_, err = s.Where("task_id = ? AND project_view_id = ?", tb.TaskID, 4).
					Cols("bucket_id").
					Update(&models.TaskBucket{BucketID: b.ID})
				require.NoError(t, err)
			} else {
				position = float64(10000 + 137*i)
			}
			_, err = s.Insert(&models.TaskPosition{
				TaskID:        tb.TaskID,
				ProjectViewID: 4,
				Position:      position,
			})
			require.NoError(t, err)
		}
		require.NoError(t, s.Commit())
		return e, b.ID
	}
	put := func(t *testing.T, e *echo.Echo, u *user.User, body string) (int, string) {
		t.Helper()
		rec := humaRequest(t, e, http.MethodPut, "/api/v2/tasks/bulk", body, humaTokenFor(t, u), "")
		return rec.Code, rec.Body.String()
	}
	move := func(ids string, bucketID, after int64) string {
		return fmt.Sprintf(`{"task_ids":%s,"bucket_move":{"bucket_id":%d,"after_task_id":%d}}`, ids, bucketID, after)
	}
	parse := func(t *testing.T, body string) (res bucketMoveResponse) {
		t.Helper()
		require.NoError(t, json.Unmarshal([]byte(body), &res))
		return res
	}
	assertBucket := func(t *testing.T, taskID, bucketID int64) {
		t.Helper()
		db.AssertExists(t, "task_buckets", map[string]interface{}{"task_id": taskID, "project_view_id": 4, "bucket_id": bucketID}, false)
	}
	assertProblem := func(t *testing.T, status, code int, gotStatus int, body string) {
		t.Helper()
		assert.Equal(t, status, gotStatus, "body: %s", body)
		if code == 0 {
			return
		}
		var problem struct {
			Code int `json:"code"`
		}
		require.NoError(t, json.Unmarshal([]byte(body), &problem))
		assert.Equal(t, code, problem.Code, "body: %s", body)
	}
	// Tasks 1 and 9 stay in the default bucket at their old positions, and the target keeps its cards.
	assertNothingMoved := func(t *testing.T, bucketID int64) {
		t.Helper()
		assertBucket(t, 1, 1)
		assertBucket(t, 9, 1)
		db.AssertExists(t, "task_positions", map[string]interface{}{"task_id": 1, "project_view_id": 4, "position": 10000}, false)
		db.AssertExists(t, "task_positions", map[string]interface{}{"task_id": 27, "project_view_id": 4, "position": 100}, false)
		db.AssertCount(t, "task_buckets", builder.Eq{"bucket_id": bucketID}, 3)
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 1, "done": false}, false)
	}

	t.Run("moves the tasks and returns their place", func(t *testing.T) {
		e, bucketID := setup(t, 0)

		status, body := put(t, e, &testuser1, move("[9,1]", bucketID, 29))
		require.Equal(t, http.StatusOK, status, "body: %s", body)

		res := parse(t, body)
		require.Len(t, res.Tasks, 2)
		for i, want := range []struct {
			id       int64
			position float64
		}{
			{id: 9, position: 400},
			{id: 1, position: 550},
		} {
			assert.Equal(t, want.id, res.Tasks[i].ID)
			assert.Equal(t, bucketID, res.Tasks[i].BucketID)
			assert.InDelta(t, want.position, res.Tasks[i].Position, 0.0001)
			assert.False(t, res.Tasks[i].Done)
			assert.NotEmpty(t, res.Tasks[i].Title)
			assertBucket(t, want.id, bucketID)
			db.AssertExists(t, "task_positions", map[string]interface{}{"task_id": want.id, "project_view_id": 4, "position": want.position}, false)
		}
	})

	t.Run("without after_task_id the tasks land on top", func(t *testing.T) {
		e, bucketID := setup(t, 0)

		status, body := put(t, e, &testuser1, fmt.Sprintf(`{"task_ids":[9,1],"bucket_move":{"bucket_id":%d}}`, bucketID))
		require.Equal(t, http.StatusOK, status, "body: %s", body)
		res := parse(t, body)
		require.Len(t, res.Tasks, 2)
		assert.Less(t, 0.0, res.Tasks[0].Position)
		assert.Less(t, res.Tasks[0].Position, res.Tasks[1].Position)
		assert.Less(t, res.Tasks[1].Position, 100.0)
	})

	t.Run("into the done bucket", func(t *testing.T) {
		e, _ := setup(t, 0)

		// Task 28 repeats, so it is rescheduled and stays in the default bucket.
		status, body := put(t, e, &testuser1, move("[9,28,1]", 3, 0))
		require.Equal(t, http.StatusOK, status, "body: %s", body)

		res := parse(t, body)
		require.Len(t, res.Tasks, 3)
		for i, id := range []int64{9, 28, 1} {
			require.Equal(t, id, res.Tasks[i].ID)
			if id == 28 {
				continue
			}
			assert.True(t, res.Tasks[i].Done)
			assert.False(t, res.Tasks[i].DoneAt.IsZero())
			assert.Equal(t, int64(3), res.Tasks[i].BucketID)
			db.AssertExists(t, "tasks", map[string]interface{}{"id": id, "done": true}, false)
			assertBucket(t, id, 3)
		}
		repeating := res.Tasks[1]
		assert.False(t, repeating.Done)
		assert.Equal(t, int64(1), repeating.BucketID)
		assert.True(t, repeating.DueDate.After(time.Now()))
		assertBucket(t, 28, 1)
		db.AssertExists(t, "task_positions", map[string]interface{}{"task_id": 28, "project_view_id": 4, "position": repeating.Position}, false)
	})

	t.Run("out of the done bucket", func(t *testing.T) {
		e, bucketID := setup(t, 0)

		status, body := put(t, e, &testuser1, move("[2]", bucketID, 0))
		require.Equal(t, http.StatusOK, status, "body: %s", body)
		res := parse(t, body)
		require.Len(t, res.Tasks, 1)
		assert.False(t, res.Tasks[0].Done)
		assert.True(t, res.Tasks[0].DoneAt.IsZero())
		db.AssertExists(t, "tasks", map[string]interface{}{"id": 2, "done": false}, false)
	})

	t.Run("with a selector", func(t *testing.T) {
		e, bucketID := setup(t, 0)

		status, body := put(t, e, &testuser1, fmt.Sprintf(
			`{"selector":{"project_id":1,"project_view_id":1,"filter":"id in 1, 9"},"bucket_move":{"bucket_id":%d,"after_task_id":29}}`, bucketID))
		require.Equal(t, http.StatusOK, status, "body: %s", body)
		res := parse(t, body)
		require.ElementsMatch(t, []int64{1, 9}, res.TaskIDs)
		require.Len(t, res.Tasks, 2)
		assert.Equal(t, res.TaskIDs[0], res.Tasks[0].ID)
		assert.Less(t, res.Tasks[0].Position, res.Tasks[1].Position)
		db.AssertCount(t, "task_buckets", builder.Eq{"bucket_id": bucketID}, 5)
	})

	t.Run("exceeding the limit changes nothing", func(t *testing.T) {
		e, bucketID := setup(t, 4)
		status, body := put(t, e, &testuser1, move("[9,1]", bucketID, 0))
		assertProblem(t, http.StatusPreconditionFailed, models.ErrCodeBucketLimitExceeded, status, body)
		assertNothingMoved(t, bucketID)
	})

	t.Run("exceeding the limit of the done bucket completes nothing", func(t *testing.T) {
		e, bucketID := setup(t, 0)
		s := db.NewSession()
		_, err := s.ID(3).Cols("limit").Update(&models.Bucket{Limit: 5})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		require.NoError(t, s.Close())

		status, body := put(t, e, &testuser1, move("[1,28,9]", 3, 0))
		assertProblem(t, http.StatusPreconditionFailed, models.ErrCodeBucketLimitExceeded, status, body)
		assertNothingMoved(t, bucketID)

		s = db.NewSession()
		defer s.Close()
		repeating, err := models.GetTaskByIDSimple(s, 28)
		require.NoError(t, err)
		assert.Equal(t, time.Date(2018, 12, 2, 22, 25, 24, 0, time.UTC).Unix(), repeating.DueDate.Unix())
	})

	t.Run("validation", func(t *testing.T) {
		tooMany := "[" + strings.Repeat("9,", models.MaxTasksPerBulkUpdate) + "9]"
		for name, tc := range map[string]struct {
			// %d is the target bucket.
			body   string
			status int
			code   int
		}{
			"after_task_id in another bucket": {
				body:   `{"task_ids":[9],"bucket_move":{"bucket_id":%d,"after_task_id":3}}`,
				status: http.StatusBadRequest,
				code:   models.ErrCodeInvalidData,
			},
			"after_task_id among the moved tasks": {
				body:   `{"task_ids":[9,27],"bucket_move":{"bucket_id":%d,"after_task_id":27}}`,
				status: http.StatusBadRequest,
				code:   models.ErrCodeInvalidData,
			},
			"after_task_id does not exist": {
				body:   `{"task_ids":[9],"bucket_move":{"bucket_id":%d,"after_task_id":99999}}`,
				status: http.StatusBadRequest,
				code:   models.ErrCodeInvalidData,
			},
			"with fields": {
				body:   `{"task_ids":[9],"fields":["done"],"values":{"done":true},"bucket_move":{"bucket_id":%d}}`,
				status: http.StatusBadRequest,
				code:   models.ErrCodeInvalidData,
			},
			"with label changes": {
				body:   `{"task_ids":[9],"label_changes":{"add":[4]},"bucket_move":{"bucket_id":%d}}`,
				status: http.StatusBadRequest,
				code:   models.ErrCodeInvalidData,
			},
			"one task does not exist": {
				body:   `{"task_ids":[9,99999],"bucket_move":{"bucket_id":%d}}`,
				status: http.StatusNotFound,
				code:   models.ErrCodeTaskDoesNotExist,
			},
			"too many task ids": {
				body:   `{"task_ids":` + tooMany + `,"bucket_move":{"bucket_id":%d}}`,
				status: http.StatusUnprocessableEntity,
			},
		} {
			t.Run(name, func(t *testing.T) {
				e, bucketID := setup(t, 0)
				status, body := put(t, e, &testuser1, fmt.Sprintf(tc.body, bucketID))
				assertProblem(t, tc.status, tc.code, status, body)
				assertNothingMoved(t, bucketID)
			})
		}

		t.Run("bucket does not exist", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			status, body := put(t, e, &testuser1, move("[9]", 99999, 0))
			assertProblem(t, http.StatusNotFound, models.ErrCodeBucketDoesNotExist, status, body)
			assertNothingMoved(t, bucketID)
		})

		t.Run("bucket in a list view", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			s := db.NewSession()
			list := &models.Bucket{
				Title:         "list",
				ProjectViewID: 1,
				CreatedByID:   1,
			}
			_, err := s.Insert(list)
			require.NoError(t, err)
			require.NoError(t, s.Commit())
			require.NoError(t, s.Close())

			status, body := put(t, e, &testuser1, move("[9]", list.ID, 0))
			assertProblem(t, http.StatusBadRequest, models.ErrCodeBucketNotInManualKanbanView, status, body)
			assertNothingMoved(t, bucketID)
		})
	})

	t.Run("permissions", func(t *testing.T) {
		share := func(t *testing.T, permission models.Permission) {
			t.Helper()
			s := db.NewSession()
			defer s.Close()
			_, err := s.Insert(&models.ProjectUser{
				UserID:     testuser10.ID,
				ProjectID:  1,
				Permission: permission,
			})
			require.NoError(t, err)
			require.NoError(t, s.Commit())
		}

		t.Run("write access is enough", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			share(t, models.PermissionWrite)
			status, body := put(t, e, &testuser10, move("[9,1]", bucketID, 0))
			require.Equal(t, http.StatusOK, status, "body: %s", body)
			assertBucket(t, 9, bucketID)
			assertBucket(t, 1, bucketID)
		})
		t.Run("read access is not", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			share(t, models.PermissionRead)
			status, body := put(t, e, &testuser10, move("[9,1]", bucketID, 0))
			assertProblem(t, http.StatusForbidden, 0, status, body)
			assertNothingMoved(t, bucketID)
		})
		t.Run("unrelated user", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			status, body := put(t, e, &testuser10, move("[9,1]", bucketID, 0))
			assertProblem(t, http.StatusForbidden, 0, status, body)
			assertNothingMoved(t, bucketID)
		})
		t.Run("one task in a read-only project", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			status, body := put(t, e, &testuser1, move("[9,32]", bucketID, 0))
			assertProblem(t, http.StatusForbidden, 0, status, body)
			assertNothingMoved(t, bucketID)
		})
		t.Run("one task of another writable project", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			status, body := put(t, e, &testuser1, move("[9,19]", bucketID, 0))
			assertProblem(t, http.StatusForbidden, 0, status, body)
			assertNothingMoved(t, bucketID)
			db.AssertMissing(t, "task_buckets", map[string]interface{}{"task_id": 19, "project_view_id": 4})
		})
		t.Run("bucket of a project without access", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			// Bucket 4 is in project 2, which user 1 cannot see.
			status, body := put(t, e, &testuser1, move("[9]", 4, 0))
			assertProblem(t, http.StatusForbidden, 0, status, body)
			assertNothingMoved(t, bucketID)
		})
	})

	t.Run("v1 ignores bucket_move", func(t *testing.T) {
		post := func(t *testing.T, e *echo.Echo, body string) (int, string) {
			t.Helper()
			rec := humaRequest(t, e, http.MethodPost, "/api/v1/tasks/bulk", body, humaTokenFor(t, &testuser1), "")
			return rec.Code, rec.Body.String()
		}

		t.Run("next to fields", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			status, body := post(t, e, fmt.Sprintf(
				`{"task_ids":[9,1],"fields":["priority"],"values":{"priority":4},"bucket_move":{"bucket_id":%d,"after_task_id":27}}`, bucketID))
			require.Equal(t, http.StatusOK, status, "body: %s", body)
			db.AssertExists(t, "tasks", map[string]interface{}{"id": 9, "priority": 4}, false)
			assertNothingMoved(t, bucketID)
		})
		t.Run("alone, fields stay required", func(t *testing.T) {
			e, bucketID := setup(t, 0)
			status, body := post(t, e, move("[9,1]", bucketID, 27))
			assertProblem(t, http.StatusBadRequest, models.ErrCodeBulkTaskFieldsRequired, status, body)
			assertNothingMoved(t, bucketID)
		})
	})
}
