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
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/imageutils"
	"code.vikunja.io/api/pkg/routes"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func multipartFileBody(t *testing.T, fieldName, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	buf := &bytes.Buffer{}
	w := multipart.NewWriter(buf)
	fw, err := w.CreateFormFile(fieldName, filename)
	require.NoError(t, err)
	_, err = fw.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return buf, w.FormDataContentType()
}

func uploadBackgroundRequest(t *testing.T, e *echo.Echo, project, token string, body *bytes.Buffer, contentType string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPut, "/api/v2/projects/"+project+"/backgrounds/upload", body)
	req.Header.Set("Content-Type", contentType)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestHumaProjectBackgroundUpload(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	t.Run("Owner uploads a background", func(t *testing.T) {
		body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
		rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

		s := db.NewSession()
		defer s.Close()
		project := models.Project{ID: 1}
		has, err := s.Get(&project)
		require.NoError(t, err)
		require.True(t, has)
		assert.NotZero(t, project.BackgroundFileID, "the upload must set a background file id")
		assert.NotEmpty(t, project.BackgroundBlurHash, "the upload must compute a blur hash")
	})

	t.Run("A new background replaces the stored file", func(t *testing.T) {
		upload := func() *files.File {
			body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
			rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
			require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

			s := db.NewSession()
			defer s.Close()
			project := models.Project{ID: 1}
			_, err := s.Get(&project)
			require.NoError(t, err)
			return &files.File{ID: project.BackgroundFileID}
		}

		replaced := upload()
		current := upload()

		_, err := files.FileStat(current)
		require.NoError(t, err)
		_, err = files.FileStat(replaced)
		require.ErrorIs(t, err, fs.ErrNotExist)
	})

	t.Run("Non-image rejected with 400", func(t *testing.T) {
		body, contentType := multipartFileBody(t, "background", "not-an-image.txt", []byte("this is plain text, not an image"))
		rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
		require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("Truncated image rejected with 400", func(t *testing.T) {
		// Signature and IHDR intact, pixel data cut off.
		body, contentType := multipartFileBody(t, "background", "truncated.png", pngBytes(t)[:40])
		rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
		require.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
		var problem struct {
			Detail string `json:"detail"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &problem))
		assert.Equal(t, "file is not a supported image format [Mime: image/png]", problem.Detail)
	})

	t.Run("Read-only user is forbidden", func(t *testing.T) {
		body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
		rec := uploadBackgroundRequest(t, e, "35", humaTokenFor(t, &testuser15), body, contentType)
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("No access at all is forbidden", func(t *testing.T) {
		body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
		rec := uploadBackgroundRequest(t, e, "35", humaTokenFor(t, &testuser1), body, contentType)
		assert.Equal(t, http.StatusForbidden, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("Unauthenticated", func(t *testing.T) {
		body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
		rec := uploadBackgroundRequest(t, e, "1", "", body, contentType)
		require.Equal(t, http.StatusUnauthorized, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("Renders as multipart in the OpenAPI spec", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v2/openapi.json", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		require.Equal(t, http.StatusOK, rec.Code)

		var spec map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &spec))

		paths, _ := spec["paths"].(map[string]any)
		op, _ := paths["/projects/{project}/backgrounds/upload"].(map[string]any)
		put, ok := op["put"].(map[string]any)
		require.True(t, ok, "PUT /projects/{project}/backgrounds/upload must be in the spec")
		content, _ := put["requestBody"].(map[string]any)
		contentMap, _ := content["content"].(map[string]any)
		mp, ok := contentMap["multipart/form-data"].(map[string]any)
		require.True(t, ok, "background upload must be modeled as multipart/form-data")
		schema, _ := mp["schema"].(map[string]any)
		props, _ := schema["properties"].(map[string]any)
		bgProp, ok := props["background"].(map[string]any)
		require.True(t, ok, "the background field must appear in the multipart schema")
		assert.Equal(t, "binary", bgProp["format"], "background field must be a binary file in the spec")
	})
}

func TestHumaProjectBackgroundUploadDisabledByConfig(t *testing.T) {
	_, err := setupTestEnv()
	require.NoError(t, err)

	config.BackgroundsUploadEnabled.Set(false)
	defer config.BackgroundsUploadEnabled.Set(true)

	e := routes.NewEcho()
	routes.RegisterRoutes(e)

	body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
	rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
	assert.Equal(t, http.StatusNotFound, rec.Code, "route must be absent when background upload is disabled; body: %s", rec.Body.String())
}

// Guards image allocation bounds (GHSA-4vh2-39rq-rq8j).
func TestHumaProjectBackgroundUploadImageBounds(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)

	t.Run("8000 by 8000 background is rejected", func(t *testing.T) {
		data := pngBytes(t)
		binary.BigEndian.PutUint32(data[16:20], uint32(8000))
		binary.BigEndian.PutUint32(data[20:24], uint32(8000))
		binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))

		body, contentType := multipartFileBody(t, "background", "bomb.png", data)
		rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
		assert.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
	})

	t.Run("extremely wide background is rejected", func(t *testing.T) {
		data := pngBytes(t)
		binary.BigEndian.PutUint32(data[16:20], uint32(1_000_000))
		binary.BigEndian.PutUint32(data[20:24], uint32(1))
		binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))

		body, contentType := multipartFileBody(t, "background", "wide.png", data)
		rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
		assert.Equal(t, http.StatusBadRequest, rec.Code, "body: %s", rec.Body.String())
		assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, imageutils.ErrCodeImageTooLarge))
	})

	t.Run("normal background keeps its native size when smaller than the cap", func(t *testing.T) {
		body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
		rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
		require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

		s := db.NewSession()
		defer s.Close()
		project := models.Project{ID: 1}
		has, err := s.Get(&project)
		require.NoError(t, err)
		require.True(t, has)
		assert.NotEmpty(t, project.BackgroundBlurHash, "the blur hash must be computed from the single decode")

		f := &files.File{ID: project.BackgroundFileID}
		require.NoError(t, f.LoadFileByID())
		data, err := io.ReadAll(f.File)
		require.NoError(t, err)
		img, _, err := image.Decode(bytes.NewReader(data))
		require.NoError(t, err)
		assert.Equal(t, 8, img.Bounds().Dx(), "a small background must keep its native size")
		assert.Equal(t, 8, img.Bounds().Dy())
	})
}

func TestHumaProjectBackgroundUploadDecodeIsBounded(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	backgroundFileID := func() int64 {
		s := db.NewSession()
		defer s.Close()
		project := models.Project{ID: 1}
		has, err := s.Get(&project)
		require.NoError(t, err)
		require.True(t, has)
		return project.BackgroundFileID
	}
	before := backgroundFileID()
	t.Cleanup(imageutils.ExhaustBudgetForTests(10 * time.Millisecond))

	body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
	rec := uploadBackgroundRequest(t, e, "1", humaTokenFor(t, &testuser1), body, contentType)
	assert.Equal(t, http.StatusServiceUnavailable, rec.Code, "body: %s", rec.Body.String())
	assert.Contains(t, rec.Body.String(), fmt.Sprintf(`"code":%d`, imageutils.ErrCodeDecodeBusy))
	assert.Equal(t, before, backgroundFileID())
}

func TestHumaProjectBackgroundUploadHoldsNoTransactionWhileQueued(t *testing.T) {
	e, err := setupTestEnv()
	require.NoError(t, err)
	release := imageutils.ExhaustBudgetForTests(time.Minute)
	t.Cleanup(release)

	ctx := &doneSignalCtx{Context: t.Context(), waiting: make(chan struct{})}
	body, contentType := multipartFileBody(t, "background", "bg.png", pngBytes(t))
	req := httptest.NewRequest(http.MethodPut, "/api/v2/projects/1/backgrounds/upload", body).WithContext(ctx)
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Authorization", "Bearer "+humaTokenFor(t, &testuser1))
	rec := httptest.NewRecorder()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		e.ServeHTTP(rec, req)
	}()

	select {
	case <-ctx.waiting:
	case <-time.After(5 * time.Second):
		require.FailNow(t, "the upload never queued for decode capacity")
	}

	// A transaction left open by the queued upload table-locks the shared-cache SQLite test db.
	s := db.NewSession()
	defer s.Close()
	_, err = s.ID(2).Cols("title").Update(&models.Project{Title: "written while the upload is queued"})
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	release()
	select {
	case <-finished:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "the upload did not finish after the budget was released")
	}
	require.Equal(t, http.StatusOK, rec.Code, "body: %s", rec.Body.String())

	project := models.Project{ID: 1}
	has, err := s.Get(&project)
	require.NoError(t, err)
	require.True(t, has)
	assert.NotZero(t, project.BackgroundFileID)
	assert.NotEmpty(t, project.BackgroundBlurHash)
}
