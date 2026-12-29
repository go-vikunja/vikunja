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

package caldav

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/web"
	"code.vikunja.io/api/pkg/web/handler"

	"xorm.io/xorm"
)

// StatusError carries its HTTP status to the app's global error handler. It is no
// echo.HTTPStatusCoder: the static file middleware turns any such 404 into the frontend.
type StatusError struct {
	message string
	status  int
}

func NewStatusError(status int, message string) *StatusError {
	return &StatusError{message: message, status: status}
}

func (e *StatusError) Error() string { return "caldav: " + e.message }

func (e *StatusError) HTTPError() web.HTTPError {
	return web.HTTPError{HTTPCode: e.status, Message: e.message}
}

var (
	// Also for whatever the auth cannot read: unreadable must look missing.
	ErrNotFound           = NewStatusError(http.StatusNotFound, "not found")
	ErrPreconditionFailed = NewStatusError(http.StatusPreconditionFailed, "precondition failed")
	// RFC 4791 §5.3.2.1 CALDAV:no-uid-conflict: objects are addressed by UID.
	ErrUIDConflict = errors.New("caldav: the body's UID does not match the object")
	// RFC 4791 §5.3.2.1 CALDAV:valid-calendar-object-resource
	ErrMissingUID = errors.New("caldav: the calendar object has no UID")
)

// ETags is a parsed If-Match or If-None-Match header; the zero value is an absent one.
type ETags struct {
	Any  bool
	Tags []string
}

// MatchesWeak is the weak comparison of RFC 9110 §8.8.3.2, which If-None-Match uses.
func (e ETags) MatchesWeak(etag string) bool {
	return e.Any || slices.ContainsFunc(e.Tags, func(tag string) bool {
		return strings.TrimPrefix(tag, "W/") == strings.TrimPrefix(etag, "W/")
	})
}

// Our ETags are strong, so a weak tag never equals one.
func (e ETags) matchesStrong(etag string) bool {
	return e.Any || slices.Contains(e.Tags, etag)
}

func (e ETags) present() bool {
	return e.Any || len(e.Tags) > 0
}

// Preconditions are a write's If-Match and If-None-Match (RFC 9110 §13.1).
type Preconditions struct {
	IfMatch     ETags
	IfNoneMatch ETags
}

func (p Preconditions) allowCreate() bool {
	return !p.IfMatch.present()
}

func (p Preconditions) allowChange(etag string) bool {
	return (!p.IfMatch.present() || p.IfMatch.matchesStrong(etag)) && !p.IfNoneMatch.MatchesWeak(etag)
}

func checkRead(s *xorm.Session, cal Calendar, a web.Auth) error {
	can, err := cal.CanRead(s, a)
	if err != nil {
		return err
	}
	if !can {
		return ErrNotFound
	}
	return nil
}

func findTask(s *xorm.Session, cal Calendar, a web.Auth, uid string) (*models.Task, error) {
	tasks, err := cal.TasksByUIDs(s, a, []string{uid})
	if err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return nil, ErrNotFound
	}
	// tasks.uid is not unique; a saved filter's sort must not decide which one is meant.
	return slices.MinFunc(tasks, func(a, b *models.Task) int {
		return cmp.Compare(a.ID, b.ID)
	}), nil
}

// CheckRead answers ErrNotFound when the auth cannot read the calendar.
func CheckRead(cal Calendar, a web.Auth) error {
	s := db.NewReadSession()
	defer s.Close()
	return checkRead(s, cal, a)
}

// Advertising writes that always fail has clients retry them forever.
type Access struct {
	WriteObjects  bool
	CreateObjects bool
	SetColor      bool
}

// GetAccess answers ErrNotFound when the auth cannot read the calendar.
func GetAccess(cal Calendar, a web.Auth) (Access, error) {
	s := db.NewReadSession()
	defer s.Close()
	if err := checkRead(s, cal, a); err != nil {
		return Access{}, err
	}
	return calendarAccess(s, cal, a)
}

func calendarAccess(s *xorm.Session, cal Calendar, a web.Auth) (Access, error) {
	writeObjects, err := cal.CanWrite(s, a)
	if err != nil {
		return Access{}, err
	}
	createObjects, err := cal.CanCreate(s, a)
	if err != nil {
		return Access{}, err
	}
	setColor, err := cal.CanUpdate(s, a)
	if err != nil {
		return Access{}, err
	}
	return Access{
		WriteObjects:  writeObjects,
		CreateObjects: createObjects,
		SetColor:      setColor,
	}, nil
}

func GetObject(cal Calendar, a web.Auth, uid string) (*models.Task, error) {
	s := db.NewReadSession()
	defer s.Close()
	if err := checkRead(s, cal, a); err != nil {
		return nil, err
	}
	return findTask(s, cal, a, uid)
}

func GetObjects(cal Calendar, a web.Auth, uids []string) ([]*models.Task, error) {
	s := db.NewReadSession()
	defer s.Close()
	if err := checkRead(s, cal, a); err != nil {
		return nil, err
	}
	return cal.TasksByUIDs(s, a, uids)
}

func ListObjects(cal Calendar, a web.Auth) ([]*models.Task, error) {
	s := db.NewReadSession()
	defer s.Close()
	if err := checkRead(s, cal, a); err != nil {
		return nil, err
	}
	return cal.Tasks(s, a)
}

type PutResult struct {
	Created bool
	// Empty when the PUT changed relations: their listeners move the ETag after the commit.
	ETag string
}

func etagAfterPut(task *models.Task, relationsChanged bool) string {
	if relationsChanged {
		return ""
	}
	return TaskETag(task)
}

// PutObject stores parsed as uid, the object's name in the request URL.
func PutObject(ctx context.Context, cal Calendar, a web.Auth, uid string, parsed *ParsedTodo, cond Preconditions) (PutResult, error) {
	if parsed.UID == "" {
		return PutResult{}, ErrMissingUID
	}
	if parsed.UID == uid {
		return put(ctx, cal, a, parsed, cond)
	}
	// Only an existing object's UID is fixed; a new name is created under the body's UID, as main did.
	_, err := GetObject(cal, a, uid)
	switch {
	case err == nil:
		return PutResult{}, ErrUIDConflict
	case !errors.Is(err, ErrNotFound):
		return PutResult{}, err
	}
	return create(ctx, cal, a, parsed, cond)
}

// PutCollectionObject stores parsed under its own UID: a PUT on the collection URL.
func PutCollectionObject(ctx context.Context, cal Calendar, a web.Auth, parsed *ParsedTodo, cond Preconditions) (PutResult, error) {
	if parsed.UID == "" {
		return PutResult{}, ErrMissingUID
	}
	return put(ctx, cal, a, parsed, cond)
}

func put(ctx context.Context, cal Calendar, a web.Auth, parsed *ParsedTodo, cond Preconditions) (PutResult, error) {
	exists := false
	_, err := GetObject(cal, a, parsed.UID)
	switch {
	case err == nil:
		exists = true
	case !errors.Is(err, ErrNotFound):
		return PutResult{}, err
	}

	if !exists {
		return create(ctx, cal, a, parsed, cond)
	}

	updated := &objectUpdate{
		cal:    cal,
		parsed: parsed,
		cond:   cond,
	}
	if err := handler.DoUpdate(ctx, updated, a); err != nil {
		return PutResult{}, err
	}
	return PutResult{ETag: etagAfterPut(updated.Task, updated.relationsChanged)}, nil
}

// CanCreate refuses a UID the auth can already read, wherever it lives.
func create(ctx context.Context, cal Calendar, a web.Auth, parsed *ParsedTodo, cond Preconditions) (PutResult, error) {
	if parsed.Title == "" {
		return PutResult{}, models.ErrTaskCannotBeEmpty{}
	}
	created := newObjectCreate(cal, parsed, cond)
	if err := handler.DoCreate(ctx, created, a); err != nil {
		return PutResult{}, err
	}
	return PutResult{
		Created: true,
		ETag:    etagAfterPut(created.Task, created.relationsChanged),
	}, nil
}

func DeleteObject(ctx context.Context, cal Calendar, a web.Auth, uid string, cond Preconditions) error {
	return handler.DoDelete(ctx, &objectDelete{
		cal:  cal,
		uid:  uid,
		cond: cond,
	}, a)
}

type objectCreate struct {
	*models.Task
	cal              Calendar
	cond             Preconditions
	labels           []*models.Label
	relations        map[models.RelationKind][]string
	relationsChanged bool
}

func newObjectCreate(cal Calendar, parsed *ParsedTodo, cond Preconditions) *objectCreate {
	created := &objectCreate{
		Task:      parsed.Task,
		cal:       cal,
		cond:      cond,
		labels:    parsed.Labels,
		relations: ownedRelations(parsed.Task),
	}
	// Synced after Create, against a task without any.
	created.Labels = nil
	created.RelatedTasks = nil
	created.ProjectID = cal.Project().ID
	return created
}

func (o *objectCreate) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	if err := checkRead(s, o.cal, a); err != nil {
		return false, err
	}
	if !o.cond.allowCreate() {
		return false, ErrPreconditionFailed
	}

	// A known UID is a stale href (#3482): creating would fork it, a miss makes the client resync.
	existing, err := models.GetTasksByUIDs(s, []string{o.UID}, a)
	if err != nil {
		return false, err
	}
	if len(existing) > 0 {
		return false, ErrNotFound
	}

	return o.cal.CanCreate(s, a)
}

func (o *objectCreate) Create(s *xorm.Session, a web.Auth) (err error) {
	o.Description, err = descriptionToHTML(s, a, o.ProjectID, "", o.Description)
	if err != nil {
		return err
	}
	if err := o.Task.Create(s, a); err != nil {
		return err
	}
	if err := o.SetLabelsByTitle(s, a, labelTitles(o.labels)); err != nil {
		return err
	}
	o.relationsChanged, err = o.SetRelatedTasksByUID(s, a, o.relations)
	return err
}

// The task lives in the calendar's project or, for a pseudo calendar, its own.
type objectUpdate struct {
	*models.Task
	cal              Calendar
	parsed           *ParsedTodo
	cond             Preconditions
	relationsChanged bool
}

func (o *objectUpdate) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	if err := checkRead(s, o.cal, a); err != nil {
		return false, err
	}
	stored, err := findTask(s, o.cal, a, o.parsed.UID)
	if err != nil {
		return false, err
	}
	if !o.cond.allowChange(TaskETag(stored)) {
		return false, ErrPreconditionFailed
	}
	o.Task = stored
	return refuseArchived(stored.CanUpdate(s, a))
}

func (o *objectUpdate) Update(s *xorm.Session, a web.Auth) (err error) {
	o.parsed.Description, err = descriptionToHTML(s, a, o.ProjectID, o.Description, o.parsed.Description)
	if err != nil {
		return err
	}
	replaceOwnedFields(o.Task, o.parsed)
	if err := o.Task.Update(s, a); err != nil {
		return err
	}
	if err := o.SetLabelsByTitle(s, a, labelTitles(o.parsed.Labels)); err != nil {
		return err
	}
	o.relationsChanged, err = o.SetRelatedTasksByUID(s, a, ownedRelations(o.parsed.Task))
	return err
}

type objectDelete struct {
	*models.Task
	cal  Calendar
	uid  string
	cond Preconditions
}

func (o *objectDelete) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	if err := checkRead(s, o.cal, a); err != nil {
		return false, err
	}
	stored, err := findTask(s, o.cal, a, o.uid)
	if err != nil {
		return false, err
	}
	if !o.cond.allowChange(TaskETag(stored)) {
		return false, ErrPreconditionFailed
	}
	o.Task = stored
	return refuseArchived(stored.CanDelete(s, a))
}
