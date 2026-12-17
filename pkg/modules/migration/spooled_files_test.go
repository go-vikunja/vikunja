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

package migration

import (
	"bytes"
	"io"
	"io/fs"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func serveFile(t *testing.T, content []byte) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write(content)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func spooledFileCount(t *testing.T, spool *SpooledFiles) int {
	t.Helper()
	entries, err := os.ReadDir(spool.dir)
	require.NoError(t, err)
	return len(entries)
}

func TestSpooledFiles(t *testing.T) {
	hc := utils.NewSSRFSafeHTTPClient()

	t.Run("skips files above files.maxsize", func(t *testing.T) {
		require.NoError(t, config.SetMaxFileSizeMBytesFromString("1MB"))
		t.Cleanup(func() { _ = config.SetMaxFileSizeMBytesFromString(config.FilesMaxSize.GetString()) })
		spool, err := newSpooledFiles(math.MaxInt64)
		require.NoError(t, err)
		t.Cleanup(func() { _ = spool.Close() })

		big := serveFile(t, bytes.Repeat([]byte("x"), 2*1024*1024))
		_, err = spool.DownloadAttachment(hc, big, nil, "big", "")
		assert.True(t, files.IsErrFileIsTooLarge(err), "got %v", err)
		assert.Equal(t, 0, spooledFileCount(t, spool))

		err = spool.DownloadBackground(hc, big, &models.ProjectWithTasksAndBuckets{})
		assert.True(t, files.IsErrFileIsTooLarge(err), "got %v", err)
		assert.Equal(t, 0, spooledFileCount(t, spool))
	})

	t.Run("does not open empty attachments", func(t *testing.T) {
		spool, err := newSpooledFiles(math.MaxInt64)
		require.NoError(t, err)
		t.Cleanup(func() { _ = spool.Close() })

		empty, err := spool.DownloadAttachment(hc, serveFile(t, nil), nil, "empty", "")
		require.NoError(t, err)
		assert.Equal(t, 0, spooledFileCount(t, spool))
		file, _, err := spool.OpenAttachment(empty)
		require.NoError(t, err)
		assert.Nil(t, file)
	})

	t.Run("does not report an aborted download as a spool error", func(t *testing.T) {
		spool, err := newSpooledFiles(math.MaxInt64)
		require.NoError(t, err)
		t.Cleanup(func() { _ = spool.Close() })
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			_, _ = w.Write([]byte("short"))
		}))
		t.Cleanup(srv.Close)

		_, err = spool.DownloadAttachment(hc, srv.URL, nil, "file.txt", "text/plain")
		require.Error(t, err)
		assert.False(t, IsErrSpoolFailed(err), "got %v", err)
		assert.Equal(t, 0, spooledFileCount(t, spool))
	})

	t.Run("reports a failed spool file write as a spool error", func(t *testing.T) {
		f, err := os.Create(filepath.Join(t.TempDir(), "spool"))
		require.NoError(t, err)
		require.NoError(t, f.Close())

		_, err = (&spoolWriter{f: f, remaining: 1}).Write([]byte("x"))
		assert.True(t, IsErrSpoolFailed(err), "got %v", err)
	})

	t.Run("keeps the spool path out of the error message", func(t *testing.T) {
		spool, err := newSpooledFiles(math.MaxInt64)
		require.NoError(t, err)
		require.NoError(t, spool.Close())

		_, err = spool.DownloadAttachment(hc, serveFile(t, []byte("content")), nil, "file.txt", "text/plain")
		require.EqualError(t, err, "could not store a downloaded attachment on disk: no such file or directory")
		assert.ErrorIs(t, err, fs.ErrNotExist)
	})

	t.Run("keeps the spool path out of the open error message", func(t *testing.T) {
		spool, err := newSpooledFiles(math.MaxInt64)
		require.NoError(t, err)
		t.Cleanup(func() { _ = spool.Close() })

		attachment, err := spool.DownloadAttachment(hc, serveFile(t, []byte("content")), nil, "file.txt", "text/plain")
		require.NoError(t, err)
		entries, err := os.ReadDir(spool.dir)
		require.NoError(t, err)
		for _, entry := range entries {
			require.NoError(t, os.Remove(filepath.Join(spool.dir, entry.Name())))
		}

		_, _, err = spool.OpenAttachment(attachment)
		require.EqualError(t, err, "could not store a downloaded attachment on disk: no such file or directory")
	})

	t.Run("imports as a file provider", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		files.InitTestFileFixtures(t)
		spool, err := newSpooledFiles(math.MaxInt64)
		require.NoError(t, err)
		t.Cleanup(func() { _ = spool.Close() })

		attachment, err := spool.DownloadAttachment(hc, serveFile(t, []byte("content")), nil, "file.txt", "text/plain")
		require.NoError(t, err)
		attachment.ID = 42
		task := &models.TaskWithComments{Task: models.Task{
			Title:                  "spooled",
			Attachments:            []*models.TaskAttachment{attachment},
			CoverImageAttachmentID: 42,
		}}
		structure := []*models.ProjectWithTasksAndBuckets{{
			Project: models.Project{Title: "spooled attachments"},
			Tasks:   []*models.TaskWithComments{task},
		}}
		require.NoError(t, spool.DownloadBackground(hc, serveFile(t, testBackground(t)), structure[0]))

		require.NoError(t, InsertFromStructureWithFileProvider(structure, &user.User{ID: 1}, spool))

		require.NotZero(t, structure[0].Project.BackgroundFileID)
		db.AssertExists(t, "projects", map[string]interface{}{
			"id":                 structure[0].ID,
			"background_file_id": structure[0].Project.BackgroundFileID,
		}, false)

		require.NotZero(t, attachment.ID)
		assert.Equal(t, attachment.ID, task.CoverImageAttachmentID)
		db.AssertExists(t, "task_attachments", map[string]interface{}{
			"id":      attachment.ID,
			"task_id": task.ID,
		}, false)

		stored := &files.File{ID: attachment.FileID}
		require.NoError(t, stored.LoadFileByID())
		t.Cleanup(func() { _ = stored.File.Close() })
		content, err := io.ReadAll(stored.File)
		require.NoError(t, err)
		assert.Equal(t, "content", string(content))
		assert.Equal(t, 0, spooledFileCount(t, spool))
	})
}

func TestSpoolBackground(t *testing.T) {
	hc := utils.NewSSRFSafeHTTPClient()
	spool, err := newSpooledFiles(4)
	require.NoError(t, err)
	t.Cleanup(func() { _ = spool.Close() })
	project := &models.ProjectWithTasksAndBuckets{}
	other := &models.ProjectWithTasksAndBuckets{}

	require.NoError(t, spool.DownloadBackground(hc, serveFile(t, []byte("abc")), project))
	err = spool.DownloadBackground(hc, serveFile(t, []byte("de")), other)
	var budget *ErrImportBudgetExceeded
	require.ErrorAs(t, err, &budget)

	background, size, err := spool.OpenBackground(project)
	require.NoError(t, err)
	content, err := io.ReadAll(background)
	require.NoError(t, err)
	require.NoError(t, background.Close())
	assert.Equal(t, "abc", string(content))
	assert.Equal(t, int64(3), size)

	background, _, err = spool.OpenBackground(other)
	require.NoError(t, err)
	assert.Nil(t, background)
}

func TestSpoolStorageBudget(t *testing.T) {
	spool, err := newSpooledFiles(4)
	require.NoError(t, err)
	defer spool.Close()
	_, err = spool.Spool(io.MultiReader(bytes.NewBufferString("abc"), bytes.NewBufferString("de")), "chunked", "")
	var budget *ErrImportBudgetExceeded
	require.ErrorAs(t, err, &budget)
	require.Equal(t, 0, spooledFileCount(t, spool))
	_, err = spool.Spool(bytes.NewBufferString("abc"), "one", "")
	require.NoError(t, err)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("de")) }))
	defer server.Close()
	_, err = spool.DownloadAttachment(server.Client(), server.URL, nil, "two", "")
	require.ErrorAs(t, err, &budget)
	require.Equal(t, 1, spooledFileCount(t, spool))
	_, err = spool.Spool(bytes.NewBufferString("x"), "three", "")
	require.NoError(t, err)
}
