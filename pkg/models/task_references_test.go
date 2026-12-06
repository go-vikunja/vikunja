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

package models

import (
	"strings"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/builder"
	"xorm.io/xorm/schemas"
)

func upsertTaskReference(t *testing.T, ref *TaskReference, a web.Auth) error {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	if err := ref.Update(s, a); err != nil {
		_ = s.Rollback()
		return err
	}
	return s.Commit()
}

func TestNormalizeTaskReferenceURL(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"https://github.com/a/b/pull/1", "https://github.com/a/b/pull/1"},
		{"  HTTPS://GitHub.COM/A/B/pull/1  ", "https://github.com/A/B/pull/1"},
		{"https://example.com:443/x", "https://example.com/x"},
		{"http://example.com:80/x", "http://example.com/x"},
		{"http://example.com:443/x", "http://example.com:443/x"},
		{"https://example.com:8443", "https://example.com:8443"},
		{"https://Example.com?Q=A#Frag", "https://example.com?Q=A#Frag"},
		{"https://example.com/a%2Fb/C?x=%20y#Top", "https://example.com/a%2Fb/C?x=%20y#Top"},
		{"https://User:Pw@Example.com/", "https://User:Pw@example.com/"},
		{"https://[2001:DB8::1]:443/x", "https://[2001:db8::1]/x"},
	} {
		got, err := NormalizeTaskReferenceURL(tc.in)
		require.NoError(t, err, tc.in)
		assert.Equal(t, tc.want, got, tc.in)
	}

	for _, in := range []string{
		"",
		"github.com/a/b",
		"ftp://example.com/file",
		"javascript://alert(1)",
		"mailto:someone@example.com",
		"https://",
		"https:///path",
		"https://exa mple.com/",
	} {
		_, err := NormalizeTaskReferenceURL(in)
		require.Error(t, err, in)
		assert.True(t, isValidationError(err), in)
	}
}

func isValidationError(err error) bool {
	_, ok := err.(ValidationHTTPError)
	return ok
}

func TestTaskReference_Upsert(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("creates a reference", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{
			TaskID:   1,
			URL:      "https://github.com/go-vikunja/vikunja/pull/2",
			Title:    "  Second PR ",
			Provider: " GitHub ",
			Kind:     "pull_request",
			Status:   &TaskReferenceStatus{Label: "open"},
		}
		require.NoError(t, upsertTaskReference(t, ref, u))

		assert.NotZero(t, ref.ID)
		assert.Equal(t, "Second PR", ref.Title)
		assert.Equal(t, "github", ref.Provider)
		require.NotNil(t, ref.Status)
		assert.Equal(t, TaskReferenceStatusToneNeutral, ref.Status.Tone)
		require.NotNil(t, ref.CreatedBy)
		assert.Equal(t, int64(1), ref.CreatedBy.ID)
		db.AssertExists(t, "task_references", map[string]interface{}{
			"id":            ref.ID,
			"task_id":       1,
			"url":           "https://github.com/go-vikunja/vikunja/pull/2",
			"provider":      "github",
			"status_label":  "open",
			"status_tone":   "neutral",
			"created_by_id": 1,
		}, false)
	})

	t.Run("same url updates the existing reference", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{
			TaskID: 1,
			URL:    "https://github.com/go-vikunja/vikunja/pull/1",
			Title:  "Add task references (renamed)",
			Status: &TaskReferenceStatus{Label: "merged", Tone: TaskReferenceStatusToneSuccess},
		}
		require.NoError(t, upsertTaskReference(t, ref, &user.User{ID: 1}))

		assert.Equal(t, int64(1), ref.ID)
		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 2)
		db.AssertExists(t, "task_references", map[string]interface{}{
			"id":           1,
			"title":        "Add task references (renamed)",
			"status_label": "merged",
			"status_tone":  "success",
		}, false)
	})

	t.Run("differently spelled url updates the existing reference", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{
			TaskID: 1,
			URL:    " HTTPS://GITHUB.com:443/go-vikunja/vikunja/pull/1 ",
			Title:  "Respelled",
		}
		require.NoError(t, upsertTaskReference(t, ref, u))

		assert.Equal(t, int64(1), ref.ID)
		assert.Equal(t, "https://github.com/go-vikunja/vikunja/pull/1", ref.URL)
		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 2)
	})

	t.Run("path case is significant", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{
			TaskID: 1,
			URL:    "https://github.com/Go-Vikunja/Vikunja/pull/1",
			Title:  "Other path",
		}
		require.NoError(t, upsertTaskReference(t, ref, u))

		assert.NotEqual(t, int64(1), ref.ID)
		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 3)
	})

	t.Run("upsert replaces omitted fields and keeps the creator", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{
			TaskID: 1,
			URL:    "https://github.com/go-vikunja/vikunja/pull/1",
			Title:  "No status",
		}
		require.NoError(t, upsertTaskReference(t, ref, &user.User{ID: 1}))

		assert.Nil(t, ref.Status)
		assert.Empty(t, ref.Provider)
		assert.Equal(t, int64(1), ref.CreatedByID)
		db.AssertExists(t, "task_references", map[string]interface{}{
			"id":           1,
			"provider":     "",
			"status_label": "",
			"status_tone":  "",
		}, false)
		assert.Equal(t, 2024, ref.Created.Year())
	})

	t.Run("upserting twice is idempotent", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		for range 2 {
			ref := &TaskReference{TaskID: 1, URL: "https://ci.example.com/runs/1", Title: "CI run"}
			require.NoError(t, upsertTaskReference(t, ref, u))
		}
		db.AssertCount(t, "task_references", builder.Eq{"url": "https://ci.example.com/runs/1"}, 1)
	})

	t.Run("conflicting insert updates instead of failing", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ref := &TaskReference{TaskID: 1, URL: "https://github.com/go-vikunja/vikunja/pull/1", Title: "Raced", StatusLabel: "closed", StatusTone: "danger"}
		require.NoError(t, upsertTaskReferenceRow(s, ref, 2, time.Now()))
		require.NoError(t, s.Commit())

		db.AssertCount(t, "task_references", builder.Eq{"task_id": 1}, 2)
		db.AssertExists(t, "task_references", map[string]interface{}{
			"id":            1,
			"title":         "Raced",
			"status_label":  "closed",
			"created_by_id": 1,
		}, false)
	})

	t.Run("nonexisting task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{TaskID: 99999, URL: "https://example.com", Title: "x"}
		err := upsertTaskReference(t, ref, u)
		require.Error(t, err)
		assert.True(t, IsErrTaskDoesNotExist(err))
	})
}

func TestTaskReference_UpsertConcurrent(t *testing.T) {
	if db.Type() != schemas.MYSQL && db.Type() != schemas.POSTGRES {
		t.Skip("Requires concurrent write transactions")
	}
	db.LoadAndAssertFixtures(t)

	const writers = 4
	start := make(chan struct{})
	results := make(chan error, writers)
	for i := range writers {
		go func() {
			<-start
			ref := &TaskReference{
				TaskID: 1,
				URL:    []string{"https://ci.example.com/runs/7", "HTTPS://CI.example.com:443/runs/7"}[i%2],
				Title:  "CI run 7",
			}
			results <- upsertTaskReference(t, ref, &user.User{ID: 1})
		}()
	}
	close(start)
	for range writers {
		require.NoError(t, <-results)
	}
	db.AssertCount(t, "task_references", builder.Eq{"url": "https://ci.example.com/runs/7"}, 1)
}

func TestTaskReference_Validation(t *testing.T) {
	u := &user.User{ID: 1}
	valid := func() *TaskReference {
		return &TaskReference{TaskID: 1, URL: "https://example.com/x", Title: "x"}
	}

	for name, mutate := range map[string]func(r *TaskReference){
		"missing url":   func(r *TaskReference) { r.URL = "" },
		"non-http url":  func(r *TaskReference) { r.URL = "file:///etc/passwd" },
		"missing title": func(r *TaskReference) { r.Title = "   " },
		"status without label": func(r *TaskReference) {
			r.Status = &TaskReferenceStatus{Tone: TaskReferenceStatusToneSuccess}
		},
		"invalid tone": func(r *TaskReference) {
			r.Status = &TaskReferenceStatus{Label: "x", Tone: "purple"}
		},
		"long provider":     func(r *TaskReference) { r.Provider = strings.Repeat("p", 101) },
		"long kind":         func(r *TaskReference) { r.Kind = strings.Repeat("k", 101) },
		"long mime type":    func(r *TaskReference) { r.MimeType = strings.Repeat("m", 251) },
		"long status label": func(r *TaskReference) { r.Status = &TaskReferenceStatus{Label: strings.Repeat("s", 251)} },
	} {
		t.Run(name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			r := valid()
			mutate(r)
			err := upsertTaskReference(t, r, u)
			require.Error(t, err)
			assert.True(t, isValidationError(err))
		})
	}

	t.Run("url length cap", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		prefix := "https://example.com/"

		r := valid()
		r.URL = prefix + strings.Repeat("a", TaskReferenceURLMaxBytes-len(prefix))
		require.NoError(t, upsertTaskReference(t, r, u))

		r = valid()
		r.URL = prefix + strings.Repeat("a", TaskReferenceURLMaxBytes-len(prefix)+1)
		err := upsertTaskReference(t, r, u)
		require.Error(t, err)
		assert.True(t, isValidationError(err))
	})

	t.Run("url length is checked after normalization", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		prefix := "https://example.com/"
		// The default port and padding are dropped, leaving exactly the cap.
		r := valid()
		r.URL = "  HTTPS://EXAMPLE.COM:443/" + strings.Repeat("a", TaskReferenceURLMaxBytes-len(prefix)) + "  "
		require.NoError(t, upsertTaskReference(t, r, u))
	})

	t.Run("url length counts bytes, not characters", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		r := valid()
		r.URL = "https://example.com/" + strings.Repeat("ä", 400)
		err := upsertTaskReference(t, r, u)
		require.Error(t, err)
		assert.True(t, isValidationError(err))
	})
}

func TestTaskReference_ReadAll(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	result, count, total, err := (&TaskReference{TaskID: 1}).ReadAll(s, &user.User{ID: 1}, "", 0, 50)
	require.NoError(t, err)
	refs, ok := result.([]*TaskReference)
	require.True(t, ok)
	assert.Equal(t, 2, count)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, int64(1), refs[0].ID)
	assert.Equal(t, int64(2), refs[1].ID)
	require.NotNil(t, refs[0].Status)
	assert.Equal(t, "open", refs[0].Status.Label)
	assert.Equal(t, TaskReferenceStatusToneInfo, refs[0].Status.Tone)
	assert.Nil(t, refs[1].Status)
	require.NotNil(t, refs[0].CreatedBy)
	assert.Equal(t, "user1", refs[0].CreatedBy.Username)

	_, _, _, err = (&TaskReference{TaskID: 14}).ReadAll(s, &user.User{ID: 1}, "", 0, 50)
	require.Error(t, err)
	assert.True(t, IsErrGenericForbidden(err))
}

func TestTaskReference_ReadOne(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ref := &TaskReference{ID: 1, TaskID: 1}
		require.NoError(t, ref.ReadOne(s, &user.User{ID: 1}))
		assert.Equal(t, "Add task references", ref.Title)
	})
	t.Run("reference of another task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ref := &TaskReference{ID: 3, TaskID: 1}
		err := ref.ReadOne(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTaskReferenceDoesNotExist(err))
	})
}

func TestTaskReference_Delete(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		require.NoError(t, (&TaskReference{ID: 1, TaskID: 1}).Delete(s, &user.User{ID: 1}))
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "task_references", map[string]interface{}{"id": 1})
	})
	t.Run("reference of another task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&TaskReference{ID: 3, TaskID: 1}).Delete(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTaskReferenceDoesNotExist(err))
		require.NoError(t, s.Commit())
		db.AssertExists(t, "task_references", map[string]interface{}{"id": 3}, false)
	})
	t.Run("nonexisting", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		err := (&TaskReference{ID: 9999, TaskID: 1}).Delete(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTaskReferenceDoesNotExist(err))
	})
}

func TestTaskReference_Permissions(t *testing.T) {
	readShare := &LinkSharing{ID: 1, ProjectID: 1, Permission: PermissionRead}
	writeShare := &LinkSharing{ID: 2, ProjectID: 1, Permission: PermissionWrite}

	for _, tc := range []struct {
		name     string
		auth     web.Auth
		taskID   int64
		canRead  bool
		canWrite bool
	}{
		{name: "owner", auth: &user.User{ID: 1}, taskID: 1, canRead: true, canWrite: true},
		{name: "unrelated user", auth: &user.User{ID: 1}, taskID: 14},
		{name: "read-only team access", auth: &user.User{ID: 1}, taskID: 15, canRead: true},
		{name: "writable team access", auth: &user.User{ID: 1}, taskID: 16, canRead: true, canWrite: true},
		{name: "read-only link share", auth: readShare, taskID: 1, canRead: true},
		{name: "writable link share", auth: writeShare, taskID: 1, canRead: true, canWrite: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db.LoadAndAssertFixtures(t)
			s := db.NewSession()
			defer s.Close()

			ref := &TaskReference{TaskID: tc.taskID}
			canRead, _, err := ref.CanRead(s, tc.auth)
			require.NoError(t, err)
			canUpdate, err := ref.CanUpdate(s, tc.auth)
			require.NoError(t, err)
			canDelete, err := ref.CanDelete(s, tc.auth)
			require.NoError(t, err)
			assert.Equal(t, tc.canRead, canRead, "read")
			assert.Equal(t, tc.canWrite, canUpdate, "update")
			assert.Equal(t, tc.canWrite, canDelete, "delete")
		})
	}

	t.Run("writable link share is recorded as creator", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{TaskID: 1, URL: "https://example.com/share", Title: "From a share"}
		require.NoError(t, upsertTaskReference(t, ref, writeShare))
		assert.Equal(t, writeShare.GetID(), ref.CreatedByID)
		require.NotNil(t, ref.CreatedBy)
	})

	t.Run("read-only link share cannot upsert", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		ref := &TaskReference{TaskID: 1, URL: "https://example.com/share", Title: "From a share"}
		err := upsertTaskReference(t, ref, readShare)
		require.Error(t, err)
		assert.True(t, IsErrGenericForbidden(err))
	})
}
