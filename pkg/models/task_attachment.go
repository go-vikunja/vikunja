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
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"maps"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/modules/imageutils"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"github.com/disintegration/imaging"
	"github.com/gabriel-vasile/mimetype"
	"golang.org/x/sync/singleflight"
	"xorm.io/xorm"
)

// TaskAttachment is the definition of a task attachment
type TaskAttachment struct {
	ID     int64 `xorm:"bigint autoincr not null unique pk" json:"id" param:"attachment" readOnly:"true" doc:"The unique, numeric id of this attachment."`
	TaskID int64 `xorm:"bigint not null" json:"task_id" param:"task" readOnly:"true" doc:"The id of the task this attachment belongs to. Taken from the URL, not the body."`
	FileID int64 `xorm:"bigint not null index" json:"-"`

	CreatedByID int64      `xorm:"bigint not null" json:"-"`
	CreatedBy   *user.User `xorm:"-" json:"created_by" readOnly:"true" doc:"The user who uploaded this attachment."`

	File *files.File `xorm:"-" json:"file" readOnly:"true" doc:"Metadata of the uploaded file (name, mime type, size). The bytes are fetched from the download endpoint, not this field."`

	Created time.Time `xorm:"created" json:"created" readOnly:"true" doc:"A timestamp when this attachment was uploaded. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName returns the table name for task attachments
func (*TaskAttachment) TableName() string {
	return "task_attachments"
}

// DuplicateTo links an already authorized attachment to a new task.
func (ta *TaskAttachment) DuplicateTo(s *xorm.Session, taskID int64, a web.Auth) (*TaskAttachment, error) {
	file := &files.File{ID: ta.FileID}
	if err := file.LoadFileMetaByID(lockingSession(s)); err != nil {
		return nil, err
	}
	duplicate := &TaskAttachment{TaskID: taskID}
	return duplicate, duplicate.attachFile(s, file, a)
}

func duplicateTaskAttachments(s *xorm.Session, newTaskIDs, covers map[int64]int64, a web.Auth) error {
	var attachments []*TaskAttachment
	if err := s.In("task_id", slices.Collect(maps.Keys(newTaskIDs))).Asc("file_id").Find(&attachments); err != nil {
		return err
	}
	for _, src := range attachments {
		taskID := newTaskIDs[src.TaskID]
		duplicate, err := src.DuplicateTo(s, taskID, a)
		if files.IsErrFileDoesNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if covers[src.TaskID] == src.ID {
			if _, err := s.ID(taskID).Cols("cover_image_attachment_id").Update(&Task{CoverImageAttachmentID: duplicate.ID}); err != nil {
				return err
			}
		}
	}
	return nil
}

// NewAttachment creates a new task attachment. The unused size is kept for plugins.
func (ta *TaskAttachment) NewAttachment(s *xorm.Session, f io.ReadSeeker, realname string, _ uint64, a web.Auth) error {

	// Store the file using the existing session to avoid nested transactions
	file, err := files.CreateWithSession(s, f, realname, a)
	if err != nil {
		var tooLarge files.ErrFileIsTooLarge
		if errors.As(err, &tooLarge) {
			return ErrTaskAttachmentIsTooLarge{Size: tooLarge.Size}
		}
		return err
	}
	// After the upload, so a slow upload doesn't hold the task row lock.
	if err = ta.attachFile(s, file, a); err != nil && ta.ID == 0 {
		if cleanupErr := file.Delete(s); cleanupErr != nil {
			return cleanupErr
		}
	}
	return err
}

func (ta *TaskAttachment) attachFile(s *xorm.Session, file *files.File, a web.Auth) error {
	ta.File = file
	ta.FileID = file.ID
	creator, err := GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}
	ta.CreatedBy = creator
	ta.CreatedByID = creator.ID
	if _, err = lockTaskForWrite(s, a, ta.TaskID); err != nil {
		return err
	}
	if _, err = s.Insert(ta); err != nil {
		return err
	}

	task, err := GetTaskByIDSimple(s, ta.TaskID)
	if err != nil {
		return err
	}

	if err = touchTaskAndProject(s, &task); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TaskAttachmentCreatedEvent{
		Task:       &task,
		Attachment: ta,
		Doer:       ta.CreatedBy,
	})
	return nil
}

// AttachmentToUpload is a transport-neutral file to attach, so the upload logic
// can be shared by the multipart v1 handler and the Huma v2 handler.
type AttachmentToUpload struct {
	Reader   io.ReadSeeker
	Filename string
	Size     uint64
}

// UploadTaskAttachments checks create access to the task, then stores each file,
// collecting per-file failures rather than aborting. The caller owns the session
// and the commit. A returned err means the request as a whole failed (e.g.
// forbidden); per-file failures come back in failures instead.
func UploadTaskAttachments(s *xorm.Session, a web.Auth, taskID int64, uploads []*AttachmentToUpload) (success []*TaskAttachment, failures []error, err error) {
	ta := &TaskAttachment{TaskID: taskID}
	can, err := ta.CanCreate(s, a)
	if err != nil {
		return nil, nil, err
	}
	if !can {
		return nil, nil, ErrGenericForbidden{}
	}

	for _, upload := range uploads {
		attachment := &TaskAttachment{TaskID: taskID}
		if err := attachment.NewAttachment(s, upload.Reader, upload.Filename, upload.Size, a); err != nil {
			failures = append(failures, err)
			continue
		}
		success = append(success, attachment)
	}
	return success, failures, nil
}

// TaskAttachmentPreview is an encoded preview image. The caller must close it.
type TaskAttachmentPreview struct {
	io.ReadCloser
	Mime string
	Size int64 // -1 when the storage did not report it
}

// GetTaskAttachmentForDownload returns the attachment's file, opened for reading. The caller must close it.
// Returns ErrGenericForbidden on denied access.
func GetTaskAttachmentForDownload(a web.Auth, taskID, attachmentID int64) (*files.File, error) {
	ta, err := readTaskAttachment(a, taskID, attachmentID)
	if err != nil {
		return nil, err
	}
	if err := ta.File.LoadFileByID(); err != nil {
		return nil, err
	}
	return ta.File, nil
}

// GetTaskAttachmentPreview returns ErrTaskAttachmentNotPreviewable when no preview can be made of the attachment.
// Returns ErrGenericForbidden on denied access.
func GetTaskAttachmentPreview(ctx context.Context, a web.Auth, taskID, attachmentID int64, previewSize PreviewSize) (*TaskAttachmentPreview, error) {
	if !slices.Contains(files.StoredPreviewSizes, previewSize) {
		return nil, ErrInvalidPreviewSize{}
	}

	ta, err := readTaskAttachment(a, taskID, attachmentID)
	if err != nil {
		return nil, err
	}
	return ta.GetPreview(ctx, previewSize)
}

// Owns its own session and commits it before the caller touches storage so no pool connection is held.
func readTaskAttachment(a web.Auth, taskID, attachmentID int64) (*TaskAttachment, error) {
	s := db.NewSession()
	defer s.Close()

	ta := &TaskAttachment{ID: attachmentID, TaskID: taskID}
	can, _, err := ta.CanRead(s, a)
	if err != nil {
		_ = s.Rollback()
		return nil, err
	}
	if !can {
		_ = s.Rollback()
		return nil, ErrGenericForbidden{}
	}

	if err := ta.ReadOne(s, a); err != nil {
		_ = s.Rollback()
		return nil, err
	}

	if err := s.Commit(); err != nil {
		_ = s.Rollback()
		return nil, err
	}
	return ta, nil
}

// ReadOne returns a task attachment
func (ta *TaskAttachment) ReadOne(s *xorm.Session, _ web.Auth) (err error) {
	query := s.Where("id = ?", ta.ID).NoAutoCondition()

	// When TaskID is provided (e.g. from URL parameters), verify the attachment
	// belongs to that task to prevent IDOR attacks.
	if ta.TaskID != 0 {
		query = query.And("task_id = ?", ta.TaskID)
	}

	exists, err := query.Get(ta)
	if err != nil {
		return
	}
	if !exists {
		return ErrTaskAttachmentDoesNotExist{
			TaskID:       ta.TaskID,
			AttachmentID: ta.ID,
		}
	}

	// Get the file
	ta.File = &files.File{ID: ta.FileID}
	err = ta.File.LoadFileMetaByID(s)
	if err != nil {
		return
	}

	// Swallow missing/disabled/locked so the user-delete cascade can complete.
	ta.CreatedBy, err = user.GetUserByID(s, ta.CreatedByID)
	if err != nil && !user.IsErrUserDoesNotExist(err) && !user.IsErrUserStatusError(err) {
		return err
	}

	return nil
}

// ReadAll returns a project with all attachments
// @Summary Get  all attachments for one task.
// @Description Get all task attachments for one task.
// @tags task
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Param page query int false "The page number. Used for pagination. If not provided, the first page of results is returned."
// @Param per_page query int false "The maximum number of items per page. Note this parameter is limited by the configured maximum of items per page."
// @Security JWTKeyAuth
// @Success 200 {array} models.TaskAttachment "All attachments for this task"
// @Failure 403 {object} models.Message "No access to this task."
// @Failure 404 {object} models.Message "The task does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{id}/attachments [get]
func (ta *TaskAttachment) ReadAll(s *xorm.Session, a web.Auth, _ string, page int, perPage int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {
	task := Task{ID: ta.TaskID}
	canRead, _, err := task.CanRead(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if !canRead {
		return nil, 0, 0, ErrGenericForbidden{}
	}

	attachments := []*TaskAttachment{}

	limit, start := getLimitFromPageIndex(page, perPage)

	query := s.
		Where("task_id = ?", ta.TaskID)
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	err = query.Find(&attachments)
	if err != nil {
		return nil, 0, 0, err
	}

	if len(attachments) == 0 {
		return attachments, 0, 0, nil
	}

	fileIDs := make([]int64, 0, len(attachments))
	userIDs := make([]int64, 0, len(attachments))
	for _, r := range attachments {
		fileIDs = append(fileIDs, r.FileID)
		userIDs = append(userIDs, r.CreatedByID)
	}

	fs := make(map[int64]*files.File)
	err = s.In("id", fileIDs).Find(&fs)
	if err != nil {
		return nil, 0, 0, err
	}

	users, err := getUsersOrLinkSharesFromIDs(s, userIDs)
	if err != nil {
		return nil, 0, 0, err
	}

	for _, r := range attachments {
		if createdBy, has := users[r.CreatedByID]; has {
			r.CreatedBy = createdBy
		}

		// If the actual file does not exist, don't try to load it as that would fail with nil panic
		if _, exists := fs[r.FileID]; !exists {
			continue
		}
		r.File = fs[r.FileID]
	}

	numberOfTotalItems, err = s.
		Where("task_id = ?", ta.TaskID).
		Count(&TaskAttachment{})
	return attachments, len(attachments), numberOfTotalItems, err
}

// Redis kept these forever, and instances on the old version keep writing them.
func RemoveLegacyTaskAttachmentPreviews() error {
	return keyvalue.DelPrefix("task_attachment_preview_")
}

const maxPreviewSourceBytes = 50 << 20

var attachmentPreviews = &previewGenerator{}

type previewGenerator struct {
	flights singleflight.Group
}

// GetPreview returns ErrTaskAttachmentNotPreviewable when no preview can be made of the file.
func (ta *TaskAttachment) GetPreview(ctx context.Context, previewSize PreviewSize) (*TaskAttachmentPreview, error) {
	if !strings.HasPrefix(ta.File.Mime, "image") {
		return nil, ErrTaskAttachmentNotPreviewable{Err: fmt.Errorf("file is a %q, not an image", ta.File.Mime)}
	}
	if ta.File.Size > maxPreviewSourceBytes {
		return nil, ErrTaskAttachmentNotPreviewable{Err: fmt.Errorf("file is %d bytes, previews are limited to %d", ta.File.Size, maxPreviewSourceBytes)}
	}
	return attachmentPreviews.get(ctx, ta.File.ID, fileOpener(ta.File.ID), previewSize)
}

func newTaskAttachmentPreview(preview []byte) *TaskAttachmentPreview {
	return &TaskAttachmentPreview{
		ReadCloser: io.NopCloser(bytes.NewReader(preview)),
		Mime:       mimetype.Detect(preview).String(),
		Size:       int64(len(preview)),
	}
}

func (g *previewGenerator) get(ctx context.Context, fileID int64, open imageutils.Opener, previewSize PreviewSize) (*TaskAttachmentPreview, error) {
	preview, err := g.openStored(fileID, previewSize)
	if err == nil {
		return preview, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		log.Errorf("Could not use the stored %s preview of file %d: %v", previewSize, fileID, err)
	}

	flight := g.flights.DoChan(strconv.FormatInt(fileID, 10), func() (any, error) {
		// Detached: the flight is shared, so the caller who started it leaving must not fail the others.
		return g.generateAndStore(context.WithoutCancel(ctx), fileID, open)
	})

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("waiting for attachment preview: %w", context.Cause(ctx))
	case result := <-flight:
		if result.Err != nil {
			return nil, result.Err
		}
		previews, _ := result.Val.(map[PreviewSize][]byte)
		preview, exists := previews[previewSize]
		if !exists {
			return nil, fmt.Errorf("previews of size %q are not generated", previewSize)
		}
		return newTaskAttachmentPreview(preview), nil
	}
}

// Enough for every image format's magic number.
const previewHeaderLength = 512

// Any error means the preview is generated instead of failing the request.
func (g *previewGenerator) openStored(fileID int64, previewSize PreviewSize) (*TaskAttachmentPreview, error) {
	content, length, err := (&files.File{ID: fileID}).OpenPreview(previewSize)
	if err != nil {
		return nil, err
	}

	buffered := bufio.NewReaderSize(content, previewHeaderLength)
	header, err := buffered.Peek(previewHeaderLength)
	if err != nil && !errors.Is(err, io.EOF) {
		_ = content.Close()
		return nil, fmt.Errorf("reading its header: %w", err)
	}

	mime := mimetype.Detect(header).String()
	if mime != "image/jpeg" && mime != "image/png" {
		_ = content.Close()
		return nil, fmt.Errorf("not a jpeg or png but %s", mime)
	}

	return &TaskAttachmentPreview{
		ReadCloser: struct {
			io.Reader
			io.Closer
		}{
			Reader: buffered,
			Closer: content,
		},
		Mime: mime,
		Size: length,
	}, nil
}

// The caller's own lookup already logged why the stored preview is unusable.
func (g *previewGenerator) readStored(fileID int64, previewSize PreviewSize) (preview []byte, stored bool) {
	content, err := g.openStored(fileID, previewSize)
	if err != nil {
		return nil, false
	}
	defer content.Close()

	preview, err = io.ReadAll(content)
	if err != nil {
		log.Errorf("Could not read the stored %s preview of file %d: %v", previewSize, fileID, err)
		return nil, false
	}
	return preview, true
}

func (g *previewGenerator) readAllStored(fileID int64) (previews map[PreviewSize][]byte, stored bool) {
	previews = make(map[PreviewSize][]byte, len(files.StoredPreviewSizes))
	for _, size := range files.StoredPreviewSizes {
		if previews[size], stored = g.readStored(fileID, size); !stored {
			return nil, false
		}
	}
	return previews, true
}

func (g *previewGenerator) generateAndStore(ctx context.Context, fileID int64, open imageutils.Opener) (previews map[PreviewSize][]byte, err error) {
	// singleflight re-panics a DoChan callback on its own goroutine, which would crash the whole API.
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("Panic while generating the previews of file %d: %v\n%s", fileID, r, debug.Stack())
			err = fmt.Errorf("panic while generating the previews of file %d: %v", fileID, r)
		}
	}()

	// A flight that just finished may have stored them after this caller's lookup.
	if previews, stored := g.readAllStored(fileID); stored {
		return previews, nil
	}

	previews, err = generatePreviews(ctx, open)
	if err != nil {
		return nil, err
	}

	for _, size := range files.StoredPreviewSizes {
		if err := (&files.File{ID: fileID}).SavePreview(size, previews[size]); err != nil {
			log.Errorf("Could not store the %s preview of file %d: %v", size, fileID, err)
		}
	}
	log.Infof("Created the previews of file %d", fileID)
	return previews, nil
}

func fileOpener(fileID int64) imageutils.Opener {
	return func() (io.ReadCloser, error) {
		file := &files.File{ID: fileID}
		if err := file.LoadFileByID(); err != nil {
			return nil, err
		}
		return file.File, nil
	}
}

func generatePreviews(ctx context.Context, open imageutils.Opener) (map[PreviewSize][]byte, error) {
	var previews map[PreviewSize][]byte
	err := imageutils.Decode(ctx, open, func(img image.Image, _ string) (err error) {
		previews, err = renderPreviews(img)
		return err
	})
	switch {
	case err == nil:
		return previews, nil
	case errors.Is(err, imageutils.ErrUndecodable), imageutils.IsErrImageTooLarge(err):
		return nil, ErrTaskAttachmentNotPreviewable{Err: err}
	default:
		return nil, err
	}
}

func renderPreviews(img image.Image) (map[PreviewSize][]byte, error) {
	previews := make(map[PreviewSize][]byte, len(files.StoredPreviewSizes))
	for _, size := range files.StoredPreviewSizes {
		var err error
		previews[size], err = encodePreview(resizeImage(img, size.GetSize()))
		if err != nil {
			return nil, err
		}
	}
	return previews, nil
}

const previewJPEGQuality = 85

// encodePreview alone decides the format of a preview; its mime type is read back from the bytes.
func encodePreview(img *image.NRGBA) ([]byte, error) {
	buf := &bytes.Buffer{}

	// JPEG is much smaller for photos but has no alpha channel.
	var err error
	if img.Opaque() {
		err = jpeg.Encode(buf, img, &jpeg.Options{Quality: previewJPEGQuality})
	} else {
		err = png.Encode(buf, img)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type PreviewSize = files.PreviewSize

const (
	PreviewSizeUnknown = files.PreviewSizeUnknown
	PreviewSmall       = files.PreviewSmall
	PreviewMedium      = files.PreviewMedium
	PreviewLarge       = files.PreviewLarge
	PreviewExtraLarge  = files.PreviewExtraLarge
)

func GetPreviewSizeFromString(size string) PreviewSize {
	return files.GetPreviewSizeFromString(size)
}

func resizeImage(img image.Image, width int) *image.NRGBA {
	resizedImg := imaging.Fit(img, width, 4*width, imaging.Lanczos)
	log.Debugf(
		"Resized attachment image from %vx%v to %vx%v for a preview",
		img.Bounds().Size().X,
		img.Bounds().Size().Y,
		resizedImg.Bounds().Size().X,
		resizedImg.Bounds().Size().Y,
	)

	return resizedImg
}

// Delete removes an attachment
// @Summary Delete an attachment
// @Description Delete an attachment.
// @tags task
// @Accept json
// @Produce json
// @Param id path int true "Task ID"
// @Param attachmentID path int true "Attachment ID"
// @Security JWTKeyAuth
// @Success 200 {object} models.Message "The attachment was deleted successfully."
// @Failure 403 {object} models.Message "No access to this task."
// @Failure 404 {object} models.Message "The task does not exist."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{id}/attachments/{attachmentID} [delete]
func (ta *TaskAttachment) Delete(s *xorm.Session, a web.Auth) error {
	// Load the attachment
	err := ta.ReadOne(s, a)
	if err != nil && !files.IsErrFileDoesNotExist(err) {
		return err
	}
	if _, err := lockTaskForWrite(s, a, ta.TaskID); err != nil {
		return err
	}

	file, err := lockAttachmentFile(s, ta.FileID)
	if err != nil {
		return err
	}
	if _, err = s.Where("id = ? AND task_id = ?", ta.ID, ta.TaskID).Delete(&TaskAttachment{}); err != nil {
		return err
	}
	if file != nil {
		if err = deleteFileIfUnreferenced(s, file); err != nil {
			return err
		}
	}

	doer := doerFromAuth(s, a)
	task, err := GetTaskByIDSimple(s, ta.TaskID)
	if err != nil {
		return err
	}

	if err = touchTaskAndProject(s, &task); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TaskAttachmentDeletedEvent{
		Task:       &task,
		Attachment: ta,
		Doer:       doer,
	})
	return nil
}

func getTaskAttachmentsByTaskIDs(s *xorm.Session, taskIDs []int64) (attachments []*TaskAttachment, err error) {
	attachments = []*TaskAttachment{}
	err = s.
		In("task_id", taskIDs).
		Find(&attachments)
	if err != nil {
		return
	}

	if len(attachments) == 0 {
		return
	}

	fileIDs := []int64{}
	userIDs := []int64{}
	for _, a := range attachments {
		userIDs = append(userIDs, a.CreatedByID)
		fileIDs = append(fileIDs, a.FileID)
	}

	// Get all files
	fs := make(map[int64]*files.File)
	err = s.In("id", fileIDs).Find(&fs)
	if err != nil {
		return
	}

	users, err := getUsersOrLinkSharesFromIDs(s, userIDs)
	if err != nil {
		return nil, err
	}

	// Obfuscate all user emails
	for _, u := range users {
		u.Email = ""
	}

	for _, a := range attachments {
		if createdBy, has := users[a.CreatedByID]; has {
			a.CreatedBy = createdBy
		}
		a.File = fs[a.FileID]
	}

	return
}

// lockAttachmentFile returns nil if the file row is already gone.
func lockAttachmentFile(s *xorm.Session, fileID int64) (*files.File, error) {
	file := &files.File{ID: fileID}
	err := file.LoadFileMetaByID(lockingSession(s))
	if files.IsErrFileDoesNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return file, nil
}

func deleteFileIfUnreferenced(s *xorm.Session, file *files.File) error {
	// A locking read sees the latest references even under MySQL repeatable read.
	shared, err := lockingSession(s).Where("file_id = ?", file.ID).Cols("id").Get(&TaskAttachment{})
	if err != nil || shared {
		return err
	}
	return file.DeleteOnCommit(s)
}
