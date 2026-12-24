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
	"io"
	"net/http"
	"os"

	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/user"
)

// SpooledFiles is a FileProvider which keeps downloaded attachments and backgrounds on disk, not in memory.
// Downloading up front keeps the slow requests out of the insert transaction.
type SpooledFiles struct {
	remaining   int64
	dir         string
	attachments map[*models.TaskAttachment]spooledFile
	backgrounds map[*models.ProjectWithTasksAndBuckets]spooledFile
}

type spooledFile struct {
	path string
	size int64
}

func NewSpooledFiles(u *user.User) (*SpooledFiles, error) {
	remaining, err := RemainingUserStorage(u)
	if err != nil {
		return nil, err
	}
	return newSpooledFiles(remaining)
}

func newSpooledFiles(remaining int64) (*SpooledFiles, error) {
	dir, err := os.MkdirTemp("", "vikunja-import-*")
	if err != nil {
		return nil, &ErrSpoolFailed{Err: err}
	}
	return &SpooledFiles{
		dir:         dir,
		remaining:   remaining,
		attachments: make(map[*models.TaskAttachment]spooledFile),
		backgrounds: make(map[*models.ProjectWithTasksAndBuckets]spooledFile),
	}, nil
}

func (s *SpooledFiles) Close() {
	if err := os.RemoveAll(s.dir); err != nil {
		log.Errorf("[Migration] Could not remove the temporary files of an import: %s", err)
	}
}

// DownloadAttachment returns files.ErrFileIsTooLarge for a file above files.maxsize.
func (s *SpooledFiles) DownloadAttachment(hc *http.Client, url string, headers http.Header, name string) (*models.TaskAttachment, error) {
	return s.spool(name, func(w io.Writer) (int64, error) {
		return downloadTo(w, hc, url, headers, MaxDownloadSize())
	})
}

// Spool returns files.ErrFileIsTooLarge for a file above files.maxsize.
func (s *SpooledFiles) Spool(r io.Reader, name string) (*models.TaskAttachment, error) {
	return s.spool(name, func(w io.Writer) (int64, error) {
		return copyLimited(w, r, MaxDownloadSize())
	})
}

// DownloadBackground returns files.ErrFileIsTooLarge for a file above files.maxsize.
func (s *SpooledFiles) DownloadBackground(hc *http.Client, url string, project *models.ProjectWithTasksAndBuckets) error {
	spooled, err := s.spoolFile(func(w io.Writer) (int64, error) {
		return downloadTo(w, hc, url, nil, MaxDownloadSize())
	})
	if err != nil {
		return err
	}
	if spooled.size > 0 {
		s.backgrounds[project] = spooled
	}
	return nil
}

func (s *SpooledFiles) spool(name string, write func(io.Writer) (int64, error)) (*models.TaskAttachment, error) {
	spooled, err := s.spoolFile(write)
	if err != nil {
		return nil, err
	}

	attachment := &models.TaskAttachment{
		File: &files.File{
			Name: name,
			Size: uint64(spooled.size), //nolint:gosec // size is never negative
		},
	}
	// Empty files are skipped, like InsertFromStructure does without a provider.
	if spooled.size > 0 {
		s.attachments[attachment] = spooled
	}
	return attachment, nil
}

func (s *SpooledFiles) spoolFile(write func(io.Writer) (int64, error)) (spooledFile, error) {
	f, err := os.CreateTemp(s.dir, "file-*")
	if err != nil {
		return spooledFile{}, &ErrSpoolFailed{Err: err}
	}

	size, err := write(&spoolWriter{f: f, remaining: s.remaining})
	if closeErr := f.Close(); err == nil && closeErr != nil {
		err = &ErrSpoolFailed{Err: closeErr}
	}
	if err != nil || size == 0 {
		_ = os.Remove(f.Name())
		return spooledFile{}, err
	}
	s.remaining -= size
	return spooledFile{path: f.Name(), size: size}, nil
}

// spoolWriter marks file write errors, which io.Copy would return like body read errors.
type spoolWriter struct {
	f         *os.File
	remaining int64
}

func (w *spoolWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.remaining {
		return 0, &ErrImportBudgetExceeded{Exceeded: "storage quota (migration.maxuserstorage)"}
	}
	n, err := w.f.Write(p)
	w.remaining -= int64(n)
	if err != nil {
		return n, &ErrSpoolFailed{Err: err}
	}
	return n, nil
}

func (s *SpooledFiles) OpenAttachment(attachment *models.TaskAttachment) (io.ReadSeekCloser, int64, error) {
	spooled, has := s.attachments[attachment]
	if !has {
		return nil, 0, nil
	}
	return spooled.open()
}

func (s *SpooledFiles) OpenBackground(project *models.ProjectWithTasksAndBuckets) (io.ReadSeekCloser, int64, error) {
	spooled, has := s.backgrounds[project]
	if !has {
		return nil, 0, nil
	}
	return spooled.open()
}

func (f spooledFile) open() (io.ReadSeekCloser, int64, error) {
	file, err := os.Open(f.path)
	if err != nil {
		return nil, 0, &ErrSpoolFailed{Err: err}
	}
	return RemoveOnClose{File: file}, f.size, nil
}

type RemoveOnClose struct {
	*os.File
}

func (f RemoveOnClose) Close() error {
	err := f.File.Close()
	_ = os.Remove(f.Name())
	return err
}
