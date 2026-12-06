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
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
	"xorm.io/xorm/dialects"
	"xorm.io/xorm/schemas"
)

// TaskReferenceURLMaxBytes keeps (task_id, url) within MySQL's index key limit.
const TaskReferenceURLMaxBytes = 750

const (
	taskReferenceProviderMaxLength    = 100
	taskReferenceKindMaxLength        = 100
	taskReferenceStatusLabelMaxLength = 250
	taskReferenceMimeTypeMaxLength    = 250
)

// TaskReferenceStatusTone only picks the badge color; Vikunja attaches no logic to it.
type TaskReferenceStatusTone string

const (
	TaskReferenceStatusToneNeutral TaskReferenceStatusTone = "neutral"
	TaskReferenceStatusToneInfo    TaskReferenceStatusTone = "info"
	TaskReferenceStatusToneSuccess TaskReferenceStatusTone = "success"
	TaskReferenceStatusToneWarning TaskReferenceStatusTone = "warning"
	TaskReferenceStatusToneDanger  TaskReferenceStatusTone = "danger"
)

func (t TaskReferenceStatusTone) valid() bool {
	switch t {
	case TaskReferenceStatusToneNeutral,
		TaskReferenceStatusToneInfo,
		TaskReferenceStatusToneSuccess,
		TaskReferenceStatusToneWarning,
		TaskReferenceStatusToneDanger:
		return true
	}
	return false
}

// TaskReferenceStatus is nested so a tone without a label cannot be expressed.
type TaskReferenceStatus struct {
	Label string                  `json:"label" required:"true" minLength:"1" maxLength:"250" doc:"The external state as the pushing tool names it, e.g. \"merged\" or \"failing\". Shown verbatim as a badge."`
	Tone  TaskReferenceStatusTone `json:"tone,omitempty" enum:"neutral,info,success,warning,danger" default:"neutral" doc:"Picks the badge color. Presentation only: Vikunja attaches no logic to it. Defaults to neutral."`
}

// TaskReference points from a task to something that lives in another system,
// such as a pull request or a file. Vikunja never fetches the URL.
type TaskReference struct {
	ID     int64 `xorm:"bigint autoincr not null unique pk" json:"id" param:"reference" readOnly:"true" doc:"The unique, numeric id of this reference."`
	TaskID int64 `xorm:"bigint not null index unique(task_url)" json:"task_id" param:"task" readOnly:"true" doc:"The task this reference belongs to. Taken from the URL path."`

	URL      string `xorm:"varchar(750) not null collate utf8mb4_bin unique(task_url) 'url'" json:"url" required:"true" minLength:"1" doc:"The http or https URL of the external item. Identifies the reference within its task: scheme and host are lowercased, the default port is dropped, and the path, query and fragment are kept as sent. At most 750 bytes after normalization."`
	Title    string `xorm:"text not null" json:"title" required:"true" minLength:"1" doc:"The display title of the external item."`
	Provider string `xorm:"varchar(100) null" json:"provider" maxLength:"100" doc:"The system the item lives in, e.g. github or google_drive. Free text, lowercased on write. Picks the icon in the web UI from a built-in set, with a generic fallback."`
	Kind     string `xorm:"varchar(100) null" json:"kind" maxLength:"100" doc:"What the item is within its provider, e.g. pull_request or file. Free text."`
	MimeType string `xorm:"varchar(250) null" json:"mime_type" maxLength:"250" doc:"The mime type of a file-like item, used to pick a file-type icon."`

	Status      *TaskReferenceStatus `xorm:"-" json:"status,omitempty" doc:"The external state of the item. Omit it to show no status."`
	StatusLabel string               `xorm:"varchar(250) null" json:"-"`
	StatusTone  string               `xorm:"varchar(20) null" json:"-"`

	CreatedByID int64      `xorm:"bigint not null" json:"-"`
	CreatedBy   *user.User `xorm:"-" json:"created_by" readOnly:"true" doc:"The user who first pushed this reference. Later upserts keep it."`

	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this reference was created."`
	Updated time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"A timestamp when this reference was last upserted."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName returns the table name for task references
func (*TaskReference) TableName() string {
	return "task_references"
}

// NormalizeTaskReferenceURL trims the URL, lowercases scheme and host and drops
// the default port. Path, query and fragment are kept byte for byte.
func NormalizeTaskReferenceURL(raw string) (string, error) {
	invalid := InvalidFieldErrorWithMessage([]string{"url: must be an absolute http or https URL"}, "Invalid reference url")

	raw = strings.TrimSpace(raw)
	schemeEnd := strings.Index(raw, "://")
	if schemeEnd < 0 {
		return "", invalid
	}
	scheme := strings.ToLower(raw[:schemeEnd])
	if scheme != "http" && scheme != "https" {
		return "", invalid
	}

	rest := raw[schemeEnd+len("://"):]
	authorityEnd := strings.IndexAny(rest, "/?#")
	if authorityEnd < 0 {
		authorityEnd = len(rest)
	}
	authority, tail := rest[:authorityEnd], rest[authorityEnd:]

	parsed, err := url.Parse(scheme + "://" + authority)
	if err != nil || parsed.Hostname() == "" {
		return "", invalid
	}

	host := strings.ToLower(parsed.Hostname())
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	port := parsed.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}
	if port != "" {
		host += ":" + port
	}

	userinfo := ""
	if at := strings.LastIndex(authority, "@"); at >= 0 {
		userinfo = authority[:at+1]
	}

	normalized := scheme + "://" + userinfo + host + tail
	if _, err := url.Parse(normalized); err != nil {
		return "", invalid
	}
	if len(normalized) > TaskReferenceURLMaxBytes {
		return "", InvalidFieldErrorWithMessage([]string{"url: must be at most 750 bytes after normalization"}, "Reference url is too long")
	}
	return normalized, nil
}

// normalize validates the reference and brings it into its stored shape.
func (r *TaskReference) normalize() error {
	normalizedURL, err := NormalizeTaskReferenceURL(r.URL)
	if err != nil {
		return err
	}
	r.URL = normalizedURL

	r.Title = strings.TrimSpace(r.Title)
	r.Provider = strings.ToLower(strings.TrimSpace(r.Provider))
	r.Kind = strings.TrimSpace(r.Kind)
	r.MimeType = strings.TrimSpace(r.MimeType)

	invalid := []string{}
	if r.Title == "" {
		invalid = append(invalid, "title: is required")
	}
	if utf8.RuneCountInString(r.Provider) > taskReferenceProviderMaxLength {
		invalid = append(invalid, "provider: must be at most 100 characters")
	}
	if utf8.RuneCountInString(r.Kind) > taskReferenceKindMaxLength {
		invalid = append(invalid, "kind: must be at most 100 characters")
	}
	if utf8.RuneCountInString(r.MimeType) > taskReferenceMimeTypeMaxLength {
		invalid = append(invalid, "mime_type: must be at most 250 characters")
	}

	r.StatusLabel = ""
	r.StatusTone = ""
	if r.Status != nil {
		r.Status.Label = strings.TrimSpace(r.Status.Label)
		if r.Status.Tone == "" {
			r.Status.Tone = TaskReferenceStatusToneNeutral
		}
		switch {
		case r.Status.Label == "":
			invalid = append(invalid, "status.label: is required")
		case utf8.RuneCountInString(r.Status.Label) > taskReferenceStatusLabelMaxLength:
			invalid = append(invalid, "status.label: must be at most 250 characters")
		}
		if !r.Status.Tone.valid() {
			invalid = append(invalid, "status.tone: must be one of neutral, info, success, warning, danger")
		}
		r.StatusLabel = r.Status.Label
		r.StatusTone = string(r.Status.Tone)
	}

	if len(invalid) > 0 {
		return InvalidFieldError(invalid)
	}
	return nil
}

func (r *TaskReference) loadStatus() {
	r.Status = nil
	if r.StatusLabel == "" {
		return
	}
	tone := TaskReferenceStatusTone(r.StatusTone)
	if !tone.valid() {
		tone = TaskReferenceStatusToneNeutral
	}
	r.Status = &TaskReferenceStatus{Label: r.StatusLabel, Tone: tone}
}

func addCreatorsToTaskReferences(s *xorm.Session, refs []*TaskReference) error {
	ids := make([]int64, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.CreatedByID)
	}
	creators, err := getUsersOrLinkSharesFromIDs(s, ids)
	if err != nil {
		return err
	}
	for _, r := range refs {
		r.CreatedBy = creators[r.CreatedByID]
		r.loadStatus()
	}
	return nil
}

func getTaskReference(s *xorm.Session, r *TaskReference) error {
	exists, err := s.
		Where("id = ? AND task_id = ?", r.ID, r.TaskID).
		NoAutoCondition().
		Get(r)
	if err != nil {
		return err
	}
	if !exists {
		return ErrTaskReferenceDoesNotExist{ID: r.ID, TaskID: r.TaskID}
	}
	return nil
}

// ReadOne returns one reference of a task.
func (r *TaskReference) ReadOne(s *xorm.Session, _ web.Auth) error {
	if err := getTaskReference(s, r); err != nil {
		return err
	}
	return addCreatorsToTaskReferences(s, []*TaskReference{r})
}

// ReadAll returns the references of a task, oldest first.
func (r *TaskReference) ReadAll(s *xorm.Session, a web.Auth, _ string, page int, perPage int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {
	can, _, err := r.CanRead(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if !can {
		return nil, 0, 0, ErrGenericForbidden{}
	}

	refs := []*TaskReference{}
	query := s.Where("task_id = ?", r.TaskID).OrderBy("created asc, id asc")
	limit, start := getLimitFromPageIndex(page, perPage)
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	if err := query.Find(&refs); err != nil {
		return nil, 0, 0, err
	}
	if err := addCreatorsToTaskReferences(s, refs); err != nil {
		return nil, 0, 0, err
	}

	total, err := s.Where("task_id = ?", r.TaskID).Count(&TaskReference{})
	return refs, len(refs), total, err
}

func getTaskReferencesByTaskIDs(s *xorm.Session, taskIDs []int64) ([]*TaskReference, error) {
	refs := []*TaskReference{}
	if len(taskIDs) == 0 {
		return refs, nil
	}
	err := s.In("task_id", taskIDs).OrderBy("created asc, id asc").Find(&refs)
	if err != nil {
		return nil, err
	}
	return refs, addCreatorsToTaskReferences(s, refs)
}

// copyTaskReferences copies the references of the keys of newTaskIDs onto
// their values. Copies keep their creator; no events are dispatched.
func copyTaskReferences(s *xorm.Session, newTaskIDs map[int64]int64) error {
	if len(newTaskIDs) == 0 {
		return nil
	}
	oldTaskIDs := make([]int64, 0, len(newTaskIDs))
	for oldID := range newTaskIDs {
		oldTaskIDs = append(oldTaskIDs, oldID)
	}

	refs := []*TaskReference{}
	if err := s.In("task_id", oldTaskIDs).OrderBy("id asc").Find(&refs); err != nil {
		return err
	}
	if len(refs) == 0 {
		return nil
	}
	for _, r := range refs {
		r.ID = 0
		r.TaskID = newTaskIDs[r.TaskID]
	}
	_, err := s.Insert(&refs)
	return err
}

// Update upserts the reference, keyed on the task and the normalized URL.
// Fields left out of the body are cleared; created_by and created survive.
func (r *TaskReference) Update(s *xorm.Session, a web.Auth) error {
	if err := r.normalize(); err != nil {
		return err
	}

	task, err := lockTaskForWrite(s, a, r.TaskID)
	if err != nil {
		return err
	}

	existing := &TaskReference{}
	existed, err := s.Where("task_id = ? AND url = ?", r.TaskID, r.URL).NoAutoCondition().Get(existing)
	if err != nil {
		return err
	}
	// Integrations re-push unchanged state; that must not bump updated or fire events.
	if existed && existing.sameContent(r) {
		*r = *existing
		return addCreatorsToTaskReferences(s, []*TaskReference{r})
	}

	doer, err := GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}

	if err := upsertTaskReferenceRow(s, r, doer.ID, time.Now()); err != nil {
		return err
	}

	r.ID = 0
	if _, err := s.Where("task_id = ? AND url = ?", r.TaskID, r.URL).NoAutoCondition().Get(r); err != nil {
		return err
	}
	if err := addCreatorsToTaskReferences(s, []*TaskReference{r}); err != nil {
		return err
	}

	if existed {
		events.DispatchOnCommit(s, &TaskReferenceUpdatedEvent{Task: &task, Reference: r, Doer: doer})
	} else {
		events.DispatchOnCommit(s, &TaskReferenceCreatedEvent{Task: &task, Reference: r, Doer: doer})
	}
	return nil
}

func (r *TaskReference) sameContent(other *TaskReference) bool {
	return r.Title == other.Title &&
		r.Provider == other.Provider &&
		r.Kind == other.Kind &&
		r.MimeType == other.MimeType &&
		r.StatusLabel == other.StatusLabel &&
		r.StatusTone == other.StatusTone
}

// upsertTaskReferenceRow is one atomic statement so concurrent upserts of the
// same URL collapse onto the unique (task_id, url) row instead of failing on it.
func upsertTaskReferenceRow(s *xorm.Session, r *TaskReference, doerID int64, now time.Time) error {
	onConflict := `ON CONFLICT (task_id, url) DO UPDATE SET
		title = excluded.title, provider = excluded.provider, kind = excluded.kind,
		status_label = excluded.status_label, status_tone = excluded.status_tone,
		mime_type = excluded.mime_type, updated = excluded.updated`
	if db.Type() == schemas.MYSQL {
		onConflict = `ON DUPLICATE KEY UPDATE
		title = VALUES(title), provider = VALUES(provider), kind = VALUES(kind),
		status_label = VALUES(status_label), status_tone = VALUES(status_tone),
		mime_type = VALUES(mime_type), updated = VALUES(updated)`
	}

	// Raw SQL bypasses xorm's bean-based table-name handling, so qualify the
	// table ourselves to honor a configured postgres schema (database.schema).
	e := s.Engine()
	table := e.TableName(r, true)
	info, err := e.TableInfo(r)
	if err != nil {
		return err
	}
	// Formatted like xorm's own inserts so raw and ORM-written times agree.
	created, err := dialects.FormatColumnTime(e.Dialect(), e.DatabaseTZ, info.GetColumn("created"), now)
	if err != nil {
		return err
	}
	updated, err := dialects.FormatColumnTime(e.Dialect(), e.DatabaseTZ, info.GetColumn("updated"), now)
	if err != nil {
		return err
	}
	_, err = s.Exec(
		"INSERT INTO "+table+" (task_id, url, title, provider, kind, status_label, status_tone, mime_type, created_by_id, created, updated) "+
			"VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) "+onConflict,
		r.TaskID, r.URL, r.Title, r.Provider, r.Kind, r.StatusLabel, r.StatusTone, r.MimeType, doerID, created, updated,
	)
	return err
}

// Delete removes a reference from its task.
func (r *TaskReference) Delete(s *xorm.Session, a web.Auth) error {
	if err := getTaskReference(s, r); err != nil {
		return err
	}
	task, err := lockTaskForWrite(s, a, r.TaskID)
	if err != nil {
		return err
	}

	_, err = s.Where("id = ? AND task_id = ?", r.ID, r.TaskID).NoAutoCondition().Delete(&TaskReference{})
	if err != nil {
		return err
	}
	if err := addCreatorsToTaskReferences(s, []*TaskReference{r}); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TaskReferenceDeletedEvent{Task: &task, Reference: r, Doer: doerFromAuth(s, a)})
	return nil
}

// Create shadows the embedded web.CRUDable method: references are created by
// upserting through Update. An unshadowed promoted method breaks Huma's
// $schema wrapper (go#15924).
func (r *TaskReference) Create(_ *xorm.Session, _ web.Auth) error {
	return ErrGenericForbidden{}
}
