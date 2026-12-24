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

package files

import (
	"archive/zip"
	"bytes"
	"errors"
	"image"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/web"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testauth struct {
	id int64
}

func (a *testauth) GetID() int64 {
	return a.id
}

func createCommitted(f io.ReadSeeker, realname string, a web.Auth) (*File, error) {
	s := db.NewSession()
	defer s.Close()

	file, err := CreateWithSession(s, f, realname, a)
	if err != nil {
		return nil, err
	}
	return file, s.Commit()
}

func TestCreate(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		initFixtures(t)
		ta := &testauth{id: 1}
		content := []byte("testfile")
		createdFile, err := createCommitted(bytes.NewReader(content), "testfile", ta)
		require.NoError(t, err)

		// Check the file was created correctly
		s := db.NewSession()
		defer s.Close()
		file := &File{ID: createdFile.ID}
		err = file.LoadFileMetaByID(s)
		require.NoError(t, err)
		assert.Equal(t, int64(1), file.CreatedByID)
		assert.Equal(t, "testfile", file.Name)
		assert.Equal(t, uint64(len(content)), file.Size)

	})
	t.Run("Too Large", func(t *testing.T) {
		initFixtures(t)
		// initFixtures resets FilesMaxSize, so override afterwards.
		oldMax := config.FilesMaxSize.GetString()
		require.NoError(t, config.SetMaxFileSizeMBytesFromString("1MB"))
		t.Cleanup(func() { _ = config.SetMaxFileSizeMBytesFromString(oldMax) })

		ta := &testauth{id: 1}
		_, err := createCommitted(bytes.NewReader(make([]byte, 2*1024*1024)), "big.bin", ta)
		require.Error(t, err)
		assert.True(t, IsErrFileIsTooLarge(err))
	})
}

func TestCreate_SizeLimit(t *testing.T) {
	// setLimit must run AFTER initFixtures since initFixtures resets it.
	setLimit := func(t *testing.T, size string) {
		t.Helper()
		oldMax := config.FilesMaxSize.GetString()
		require.NoError(t, config.SetMaxFileSizeMBytesFromString(size))
		t.Cleanup(func() {
			_ = config.SetMaxFileSizeMBytesFromString(oldMax)
		})
	}

	ta := &testauth{id: 1}

	t.Run("sub-megabyte file sizes", func(t *testing.T) {
		initFixtures(t)
		setLimit(t, "500KB")
		require.Equal(t, int64(500*1024+2*1024*1024), config.MaxUploadBodyBytes())
		_, err := createCommitted(bytes.NewReader(make([]byte, 500*1024+1)), "big.bin", ta)
		require.True(t, IsErrFileIsTooLarge(err))
		_, err = createCommitted(bytes.NewReader(make([]byte, 500*1024)), "edge.bin", ta)
		require.NoError(t, err)
	})
	t.Run("content exactly at limit", func(t *testing.T) {
		initFixtures(t)
		setLimit(t, "1MB")
		payload := make([]byte, 1*1024*1024)
		f, err := createCommitted(bytes.NewReader(payload), "edge.bin", ta)
		require.NoError(t, err)
		assert.Equal(t, uint64(1*1024*1024), f.Size)
	})
}

func TestCreateDetectsMimeType(t *testing.T) {
	initFixtures(t)
	ta := &testauth{id: 1}

	// Minimal valid PNG (1x1 pixel)
	pngData := createMinimalPNG(t)

	f, err := createCommitted(bytes.NewReader(pngData), "test.png", ta)
	require.NoError(t, err)
	assert.Equal(t, "image/png", f.Mime)
}

func TestCreateDetectsMimeTypePlainText(t *testing.T) {
	initFixtures(t)
	ta := &testauth{id: 1}

	textData := []byte("hello world this is plain text")

	f, err := createCommitted(bytes.NewReader(textData), "readme.txt", ta)
	require.NoError(t, err)
	assert.Equal(t, "text/plain; charset=utf-8", f.Mime)
}

func createMinimalPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	buf := &bytes.Buffer{}
	require.NoError(t, png.Encode(buf, img))
	return buf.Bytes()
}

func TestFile_Delete(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		s := db.NewSession()
		defer s.Close()
		initFixtures(t)
		f := &File{ID: 1}
		err := f.Delete(s)
		require.NoError(t, err)
	})
	t.Run("Nonexisting", func(t *testing.T) {
		s := db.NewSession()
		defer s.Close()
		initFixtures(t)
		f := &File{ID: 9999}

		err := f.Delete(s)
		require.Error(t, err)
		assert.True(t, IsErrFileDoesNotExist(err))
	})
}

func TestFile_DeleteOnCommit(t *testing.T) {
	t.Run("removes the blob and previews once dispatched", func(t *testing.T) {
		s := db.NewSession()
		defer s.Close()
		initFixtures(t)
		f := &File{ID: 1}
		require.NoError(t, f.SavePreview(PreviewMedium, []byte("preview")))

		require.NoError(t, f.DeleteOnCommit(s))
		require.NoError(t, s.Commit())
		db.AssertMissing(t, "files", map[string]interface{}{"id": 1})
		_, err := FileStat(f)
		require.NoError(t, err)

		events.DispatchPending(t.Context(), s)
		_, err = FileStat(f)
		require.ErrorIs(t, err, fs.ErrNotExist)
		_, _, err = f.OpenPreview(PreviewMedium)
		require.ErrorIs(t, err, fs.ErrNotExist)
	})
	t.Run("keeps row and blob on rollback", func(t *testing.T) {
		s := db.NewSession()
		defer s.Close()
		initFixtures(t)
		f := &File{ID: 1}

		require.NoError(t, f.DeleteOnCommit(s))
		require.NoError(t, s.Rollback())
		events.CleanupPending(s)
		events.DispatchPending(t.Context(), s)

		db.AssertExists(t, "files", map[string]interface{}{"id": 1}, false)
		_, err := FileStat(f)
		require.NoError(t, err)
	})
	t.Run("Nonexisting", func(t *testing.T) {
		s := db.NewSession()
		defer s.Close()
		initFixtures(t)

		err := (&File{ID: 9999}).DeleteOnCommit(s)
		assert.True(t, IsErrFileDoesNotExist(err))
	})
}

func TestFile_LoadFileByID(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		initFixtures(t)
		f := &File{ID: 1}
		err := f.LoadFileByID()
		require.NoError(t, err)
	})
	t.Run("Nonexisting", func(t *testing.T) {
		initFixtures(t)
		f := &File{ID: 9999}
		err := f.LoadFileByID()
		require.Error(t, err)
		assert.True(t, IsErrFileDoesNotExist(err))
		assert.Equal(t, http.StatusNotFound, err.(ErrFileDoesNotExist).HTTPError().HTTPCode)
	})
}

func TestFileSave_UsesStorage(t *testing.T) {
	originalStorage := storage
	t.Cleanup(func() {
		storage = originalStorage
	})

	mem := newMemStorage()
	storage = mem

	content := []byte("test-content")
	file := &File{ID: 123}

	err := file.Save(bytes.NewReader(content))
	require.NoError(t, err)

	rc, _, err := mem.OpenWithSize(file.fileID())
	require.NoError(t, err)
	defer rc.Close()

	written, err := io.ReadAll(rc)
	require.NoError(t, err)
	assert.Equal(t, content, written)
}

type failingWriteStorage struct {
	*memStorage
}

func (failingWriteStorage) Write(string, io.ReadSeeker) error {
	return errors.New("write failed")
}

func TestCreateWithMimeAndSession_RemovesRowWhenSaveFails(t *testing.T) {
	initFixtures(t)
	useStorage(t, failingWriteStorage{newMemStorage()})

	s := db.NewSession()
	defer s.Close()

	file, err := CreateWithMimeAndSession(s, bytes.NewReader([]byte("content")), "failing.txt", &testauth{id: 1}, "text/plain", true)
	require.Error(t, err)
	assert.Nil(t, file)

	require.NoError(t, s.Commit())
	db.AssertMissing(t, "files", map[string]interface{}{"name": "failing.txt"})
}

type openCountingStorage struct {
	*memStorage
	open, maxOpen int
}

type countedReader struct {
	io.ReadCloser
	storage *openCountingStorage
}

func (r countedReader) Close() error {
	r.storage.open--
	return r.ReadCloser.Close()
}

func (s *openCountingStorage) OpenWithSize(path string) (io.ReadCloser, int64, error) {
	content, size, err := s.memStorage.OpenWithSize(path)
	if err != nil {
		return nil, 0, err
	}
	s.open++
	s.maxOpen = max(s.maxOpen, s.open)
	return countedReader{
		ReadCloser: content,
		storage:    s,
	}, size, nil
}

func TestWriteToZip(t *testing.T) {
	backend := &openCountingStorage{memStorage: newMemStorage()}
	useStorage(t, backend)
	want := map[string]string{
		"files/1": "one",
		"files/2": "two",
	}
	require.NoError(t, (&File{ID: 1}).Save(bytes.NewReader([]byte("one"))))
	require.NoError(t, (&File{ID: 2}).Save(bytes.NewReader([]byte("two"))))

	var buf bytes.Buffer
	wr := zip.NewWriter(&buf)
	require.NoError(t, WriteToZip(wr, []int64{2, 404, 1, 2}))
	require.NoError(t, wr.Close())
	assert.Equal(t, 1, backend.maxOpen)
	assert.Zero(t, backend.open)

	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	require.NoError(t, err)
	require.Len(t, r.File, len(want))
	for _, f := range r.File {
		content, err := fs.ReadFile(r, f.Name)
		require.NoError(t, err)
		assert.Equal(t, want[f.Name], string(content))
	}
}

func TestFile_LoadFileMetaByID(t *testing.T) {
	t.Run("Normal", func(t *testing.T) {
		initFixtures(t)
		s := db.NewSession()
		defer s.Close()
		f := &File{ID: 1}
		err := f.LoadFileMetaByID(s)
		require.NoError(t, err)
		assert.Equal(t, "test", f.Name)
	})
	t.Run("Nonexisting", func(t *testing.T) {
		initFixtures(t)
		s := db.NewSession()
		defer s.Close()
		f := &File{ID: 9999}
		err := f.LoadFileMetaByID(s)
		require.Error(t, err)
		assert.True(t, IsErrFileDoesNotExist(err))
	})
}
