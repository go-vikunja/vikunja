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
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http/httptest"
	"testing"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
)

func TestBuildUploadResult(t *testing.T) {
	log.InitLogger()

	t.Run("maps a domain error to its numeric code", func(t *testing.T) {
		// ErrTaskAttachmentIsTooLarge is an HTTPErrorProcessor, so its Code must surface.
		r := BuildUploadResult(nil, []error{models.ErrTaskAttachmentIsTooLarge{Size: 99}})
		assert.Empty(t, r.Success)
		if assert.Len(t, r.Errors, 1) {
			assert.Equal(t, models.ErrCodeTaskAttachmentIsTooLarge, r.Errors[0].Code)
			assert.NotEmpty(t, r.Errors[0].Message)
		}
	})

	t.Run("maps a wrapped domain error to its numeric code", func(t *testing.T) {
		err := fmt.Errorf("could not upload file: %w", models.ErrTaskAttachmentIsTooLarge{Size: 99})
		r := BuildUploadResult(nil, []error{err})
		if assert.Len(t, r.Errors, 1) {
			assert.Equal(t, models.ErrCodeTaskAttachmentIsTooLarge, r.Errors[0].Code)
		}
	})

	t.Run("plain error has no code and a generic message", func(t *testing.T) {
		r := BuildUploadResult(nil, []error{errors.New("Error 1366: Incorrect string value")})
		if assert.Len(t, r.Errors, 1) {
			assert.Zero(t, r.Errors[0].Code)
			assert.Equal(t, "The file could not be uploaded.", r.Errors[0].Message)
		}
	})

	t.Run("preserves success and failure order", func(t *testing.T) {
		success := []*models.TaskAttachment{{ID: 1}, {ID: 2}}
		r := BuildUploadResult(success, []error{models.ErrTaskAttachmentIsTooLarge{Size: 1}, errors.New("second")})
		assert.Equal(t, success, r.Success)
		if assert.Len(t, r.Errors, 2) {
			assert.Equal(t, models.ErrCodeTaskAttachmentIsTooLarge, r.Errors[0].Code)
			assert.Zero(t, r.Errors[1].Code)
		}
	})
}

type trackedCloser struct {
	io.Reader
	closed int
}

func (c *trackedCloser) Close() error {
	c.closed++
	return nil
}

func TestWriteAttachmentPreview(t *testing.T) {
	t.Run("preview", func(t *testing.T) {
		content := &trackedCloser{Reader: bytes.NewReader([]byte("preview"))}
		rec := httptest.NewRecorder()

		WriteAttachmentPreview(rec, &models.TaskAttachmentPreview{
			ReadCloser: content,
			Mime:       "image/jpeg",
			Size:       7,
		})

		assert.Equal(t, "preview", rec.Body.String())
		assert.Equal(t, "image/jpeg", rec.Header().Get("Content-Type"))
		assert.Equal(t, "7", rec.Header().Get("Content-Length"))
		assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
		assert.Equal(t, "nosniff", rec.Header().Get("X-Content-Type-Options"))
		assert.Equal(t, 1, content.closed)
	})

	t.Run("preview of unknown size", func(t *testing.T) {
		rec := httptest.NewRecorder()

		WriteAttachmentPreview(rec, &models.TaskAttachmentPreview{
			ReadCloser: io.NopCloser(bytes.NewReader([]byte("preview"))),
			Mime:       "image/jpeg",
			Size:       -1,
		})

		assert.Equal(t, "preview", rec.Body.String())
		assert.Empty(t, rec.Header().Get("Content-Length"))
	})
}
