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
	"encoding/json"
	"maps"
	"slices"
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// TimeEntry is a tracked time span on a task, a project, or neither.
type TimeEntry struct {
	ID int64 `xorm:"bigint autoincr not null unique pk" json:"id" param:"timeentry" readOnly:"true" doc:"The unique, numeric id of this time entry."`

	UserID int64      `xorm:"bigint not null INDEX" json:"-"`
	User   *user.User `xorm:"-" json:"user" readOnly:"true" doc:"The user who logged this time entry. Set by the server."`

	TaskID    int64 `xorm:"bigint null INDEX" json:"task_id" doc:"The task this entry is attached to; 0 means none. At most one of task_id / project_id may be set. On update, omitting both keeps the current container; sending either replaces it."`
	Task      *Task `xorm:"-" json:"task,omitempty" readOnly:"true" doc:"The attached task with its details. Omitted when there is no task or the caller cannot read it."`
	ProjectID int64 `xorm:"bigint null INDEX" json:"project_id" doc:"The project this entry is attached to directly; 0 means none. At most one of task_id / project_id may be set. Entries without task and project are only visible to their author."`

	StartTime time.Time  `xorm:"not null INDEX" json:"start_time" doc:"When the tracked time started."`
	EndTime   *time.Time `xorm:"null" json:"end_time" doc:"When the tracked time ended. Null means a live timer is still running."`

	Comment string `xorm:"text null" json:"comment" doc:"An optional comment describing the logged time."`

	InTrash bool `xorm:"-" json:"in_trash" readOnly:"true" doc:"Whether the entry's task or project is in the trash. Such entries are read-only; while a project is in the trash, only their author sees them."`

	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this time entry was created. You cannot change this value."`
	Updated time.Time `xorm:"updated not null" json:"updated" readOnly:"true" doc:"A timestamp when this time entry was last updated. You cannot change this value."`

	// Filter-only fields (not persisted): set by the v2 list route, read by ReadAll.
	Filter         string `xorm:"-" json:"-"`
	FilterTimezone string `xorm:"-" json:"-"`

	containerSent bool

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// UnmarshalJSON records whether task_id/project_id were sent, so updates can tell detach from keep.
func (te *TimeEntry) UnmarshalJSON(data []byte) error {
	type plain TimeEntry
	if err := json.Unmarshal(data, (*plain)(te)); err != nil {
		return err
	}
	keys := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &keys); err != nil {
		return err
	}
	_, hasTask := keys["task_id"]
	_, hasProject := keys["project_id"]
	te.containerSent = hasTask || hasProject
	return nil
}

// TableName is time_entries, not the xorm-default time_entry.
func (*TimeEntry) TableName() string {
	return "time_entries"
}

// --- CRUDable ---

func (te *TimeEntry) Create(s *xorm.Session, a web.Auth) (err error) {
	te.ID = 0
	te.UserID = a.GetID()

	// Starting a new running timer ends the entries it overlaps and auto-stops the
	// previous one; a completed manual entry (EndTime set) must leave both alone.
	if te.EndTime == nil {
		if err = endEntriesSpanning(s, te.UserID, te.StartTime); err != nil {
			return err
		}
		if _, err = stopRunningTimerForUser(s, te.UserID); err != nil {
			return err
		}
	}

	if te.StartTime.IsZero() {
		te.StartTime = time.Now()
	}

	if err = te.validateTimes(); err != nil {
		return err
	}

	if _, err = s.Insert(te); err != nil {
		return err
	}

	doer, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}
	if err = loadTimeEntryDetails(s, doer, []*TimeEntry{te}); err != nil {
		return err
	}
	events.DispatchOnCommit(s, &TimeEntryCreatedEvent{TimeEntry: te, Doer: doer})
	return nil
}

func (te *TimeEntry) ReadOne(_ *xorm.Session, _ web.Auth) (err error) {
	// entry got already fetched in CanRead, nothing left to do here
	return nil
}

// endEntriesSpanning ends the user's entries that span at, so a timer started
// there doesn't overlap them. A running timer counts as ending now.
func endEntriesSpanning(s *xorm.Session, userID int64, at time.Time) error {
	if !at.Before(time.Now()) {
		return nil
	}

	// UTC: the driver drops a bound parameter's offset.
	spanning := []*TimeEntry{}
	err := s.Where(builder.And(
		builder.Eq{"user_id": userID},
		builder.Lt{"start_time": at.UTC()},
		builder.Or(builder.IsNull{"end_time"}, builder.Gt{"end_time": at.UTC()}),
	)).Find(&spanning)
	if err != nil || len(spanning) == 0 {
		return err
	}

	for _, entry := range spanning {
		entry.EndTime = &at
		if _, err = s.ID(entry.ID).Cols("end_time").Update(entry); err != nil {
			return err
		}
	}

	doer, err := user.GetUserByID(s, userID)
	if err != nil {
		return err
	}
	if err = loadTimeEntryDetails(s, doer, spanning); err != nil {
		return err
	}
	for _, entry := range spanning {
		events.DispatchOnCommit(s, &TimeEntryUpdatedEvent{TimeEntry: entry, Doer: doer})
	}
	return nil
}

// stopRunningTimerForUser stops the user's active timer (end_time = now) and
// returns it, or nil if no timer is running.
func stopRunningTimerForUser(s *xorm.Session, userID int64) (*TimeEntry, error) {
	running := &TimeEntry{}
	exists, err := s.Where("user_id = ? AND end_time IS NULL", userID).Get(running)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, nil
	}
	if err := running.stop(s); err != nil {
		return nil, err
	}

	doer, err := user.GetUserByID(s, userID)
	if err != nil {
		return nil, err
	}
	if err := loadTimeEntryDetails(s, doer, []*TimeEntry{running}); err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &TimeEntryUpdatedEvent{TimeEntry: running, Doer: doer})
	return running, nil
}

// Stops every user's running timer on the task, not just the doer's.
func stopRunningTimersOnTrashedTask(s *xorm.Session, taskID int64, doer *user.User) error {
	running := []*TimeEntry{}
	if err := s.Where("task_id = ? AND end_time IS NULL", taskID).Find(&running); err != nil {
		return err
	}
	// the websocket listener routes the event by entry.User
	if err := addUsersToTimeEntries(s, running); err != nil {
		return err
	}
	for _, entry := range running {
		if err := entry.stop(s); err != nil {
			return err
		}
		entry.InTrash = true
		events.DispatchOnCommit(s, &TimeEntryUpdatedEvent{
			TimeEntry: entry,
			Doer:      doer,
		})
	}
	return nil
}

// StopRunningTimer stops the authenticated user's active timer and returns it,
// or ErrNoRunningTimer when none is running. The stop time is the server's now.
func StopRunningTimer(s *xorm.Session, a web.Auth) (*TimeEntry, error) {
	// Link shares have no time tracking (mirrors the Can* methods). Their id is a
	// share id, not a user id, so without this a share whose id collides with a
	// user's would stop and read that user's running timer.
	if _, isShare := a.(*LinkSharing); isShare {
		return nil, ErrGenericForbidden{}
	}

	running, err := stopRunningTimerForUser(s, a.GetID())
	if err != nil {
		return nil, err
	}
	if running == nil {
		return nil, ErrNoRunningTimer{UserID: a.GetID()}
	}
	return running, nil
}

// readableTimeEntriesCond restricts a query to entries the auth can read: a
// standalone entry on an accessible project, one on a task in such a project,
// or the auth's own entries without any container or in a trashed project.
func readableTimeEntriesCond(s *xorm.Session, a web.Auth) (builder.Cond, error) {
	accessible, err := accessibleProjectIDsCond(s, a, "project_id")
	if err != nil {
		return nil, err
	}
	return builder.Or(
		entriesForProjectCond(accessible),
		builder.And(
			builder.Eq{"user_id": a.GetID()},
			builder.Or(timeEntryWithoutContainerCond(), timeEntryInTrashedProjectCond()),
		),
	), nil
}

func timeEntryWithoutContainerCond() builder.Cond {
	return builder.And(
		zeroOrNullCond("task_id"),
		zeroOrNullCond("project_id"),
	)
}

func zeroOrNullCond(col string) builder.Cond {
	return builder.Or(builder.Eq{col: 0}, builder.IsNull{col})
}

func deleteUserPrivateTimeEntries(s *xorm.Session, userID int64) error {
	_, err := s.Where(builder.And(
		builder.Eq{"user_id": userID},
		timeEntryWithoutContainerCond(),
	)).Delete(&TimeEntry{})
	return err
}

func (te *TimeEntry) ReadAll(s *xorm.Session, a web.Auth, search string, page int, perPage int) (result any, resultCount int, numberOfTotalItems int64, err error) {
	// Link shares have no time-tracking access (mirrors the Can* methods);
	// DoReadAll skips the permission check, so it must be guarded here too.
	if _, isShareAuth := a.(*LinkSharing); isShareAuth {
		return []*TimeEntry{}, 0, 0, nil
	}

	cond, err := readableTimeEntriesCond(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if te.TaskID > 0 {
		cond = cond.And(builder.Eq{"task_id": te.TaskID})
	}
	if te.ProjectID > 0 {
		cond = cond.And(entriesForProjectCond(builder.Eq{"project_id": te.ProjectID}))
	}

	filterCond, err := timeEntryFilterCond(te.Filter, te.FilterTimezone)
	if err != nil {
		return nil, 0, 0, err
	}
	if filterCond != nil {
		cond = cond.And(filterCond)
	}

	if search != "" {
		cond = cond.And(db.MultiFieldSearch([]string{"comment"}, search))
	}

	total, err := s.Where(cond).
		Count(&TimeEntry{})
	if err != nil {
		return nil, 0, 0, err
	}

	entries := []*TimeEntry{}
	err = s.Where(cond).
		OrderBy("start_time ASC").
		Limit(getLimitFromPageIndex(page, perPage)).
		Find(&entries)
	if err != nil {
		return nil, 0, 0, err
	}

	if err = loadTimeEntryDetails(s, a, entries); err != nil {
		return nil, 0, 0, err
	}
	if err = markTimeEntriesInTrash(s, entries); err != nil {
		return nil, 0, 0, err
	}
	return entries, len(entries), total, nil
}

func loadTimeEntryDetails(s *xorm.Session, a web.Auth, entries []*TimeEntry) error {
	if err := addUsersToTimeEntries(s, entries); err != nil {
		return err
	}
	taskIDs := make(map[int64]struct{})
	for _, entry := range entries {
		entry.Task = nil
		if entry.TaskID != 0 {
			taskIDs[entry.TaskID] = struct{}{}
		}
	}
	if len(taskIDs) == 0 {
		return nil
	}
	u, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}
	accessible, err := accessibleProjectIDsCond(s, u, "project_id")
	if err != nil {
		return err
	}
	tasks := make(map[int64]*Task)
	if err := s.In("id", slices.Collect(maps.Keys(taskIDs))).And(accessible).Find(&tasks); err != nil || len(tasks) == 0 {
		return err
	}
	if err := addMoreInfoToTasks(s, tasks, u, nil, nil); err != nil {
		return err
	}
	subs, err := GetSubscriptionsForEntitiesAndUser(s, SubscriptionEntityTask, slices.Collect(maps.Keys(tasks)), u)
	if err != nil {
		return err
	}
	for id, subscriptions := range subs {
		if len(subscriptions) > 0 {
			tasks[id].Subscription = &subscriptions[0].Subscription
		}
	}
	for _, entry := range entries {
		entry.Task = tasks[entry.TaskID]
	}
	return nil
}

func addUsersToTimeEntries(s *xorm.Session, entries []*TimeEntry) error {
	userIDs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		userIDs = append(userIDs, entry.UserID)
	}
	users, err := user.GetUsersByIDs(s, userIDs)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		entry.User = users[entry.UserID]
	}
	return nil
}

func (te *TimeEntry) Update(s *xorm.Session, a web.Auth) (err error) {
	// A completed entry can't be reopened into a running timer via update — that
	// would sidestep Create's single-active-timer rule; start a new one instead.
	existing, err := getTimeEntryByID(s, te.ID)
	if err != nil {
		return err
	}
	if existing.EndTime != nil && te.EndTime == nil {
		return ErrTimeEntryAlreadyEnded{TimeEntryID: te.ID}
	}

	if err = te.validateTimes(); err != nil {
		return err
	}

	// task_id / project_id are listed so a reassignment (and the zero value of
	// the side being cleared) is written.
	_, err = s.
		Where("id = ?", te.ID).
		Cols("task_id", "project_id", "start_time", "end_time", "comment").
		Update(te)
	if err != nil {
		return err
	}

	// reload: Update wrote only the editable columns
	updated, err := getTimeEntryByID(s, te.ID)
	if err != nil {
		return err
	}
	*te = *updated

	doer, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}
	if err = loadTimeEntryDetails(s, doer, []*TimeEntry{te}); err != nil {
		return err
	}
	events.DispatchOnCommit(s, &TimeEntryUpdatedEvent{TimeEntry: te, Doer: doer})
	return nil
}

func (te *TimeEntry) Delete(s *xorm.Session, a web.Auth) (err error) {
	entry, err := getTimeEntryByID(s, te.ID)
	if err != nil {
		return err
	}
	// the websocket listener routes the event by entry.User
	if err = addUsersToTimeEntries(s, []*TimeEntry{entry}); err != nil {
		return err
	}
	if _, err = s.Where("id = ?", te.ID).Delete(&TimeEntry{}); err != nil {
		return err
	}

	doer, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}
	events.DispatchOnCommit(s, &TimeEntryDeletedEvent{TimeEntry: entry, Doer: doer})
	return nil
}

func getTimeEntryByID(s *xorm.Session, id int64) (*TimeEntry, error) {
	entry := &TimeEntry{}
	exists, err := s.Where("id = ?", id).Get(entry)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrTimeEntryDoesNotExist{TimeEntryID: id}
	}
	return entry, nil
}

func (te *TimeEntry) stop(s *xorm.Session) (err error) {
	now := time.Now()
	te.EndTime = &now
	_, err = s.ID(te.ID).Update(te)
	return err
}

// --- Permissions ---

// Returns the loaded entry rather than mutating te, so Update keeps its payload.
func (te *TimeEntry) canDoTimeEntry(s *xorm.Session, a web.Auth, fetch bool) (*TimeEntry, bool, int, error) {
	entry := &TimeEntry{TaskID: te.TaskID, ProjectID: te.ProjectID}
	if fetch {
		var err error
		entry, err = getTimeEntryByID(s, te.ID)
		if err != nil {
			return nil, false, -1, err
		}
	}

	projectID := entry.ProjectID
	if entry.TaskID != 0 {
		task := &Task{}
		has, err := s.Unscoped().Where("id = ?", entry.TaskID).Get(task)
		if err != nil {
			return entry, false, -1, err
		}
		if !has {
			return entry, false, -1, ErrTaskDoesNotExist{ID: entry.TaskID}
		}
		projectID = task.ProjectID
	}
	if projectID == 0 {
		// CanUpdate checks authorship first.
		return entry, !fetch || entry.UserID == a.GetID(), int(PermissionWrite), nil
	}
	// Pseudo projects (favorites, saved filters) pass CanRead but can't hold entries.
	if projectID < 0 {
		return entry, false, -1, ErrProjectDoesNotExist{ID: projectID}
	}

	if err := entry.markInTrash(s); err != nil {
		return entry, false, -1, err
	}
	can, maxPerm, err := (&Project{ID: projectID}).CanRead(s, a)
	if !entry.InTrash {
		return entry, can, maxPerm, err
	}
	// A trashed project errors here: its entries only reach the author.
	if IsErrProjectIsInTrash(err) || IsErrProjectDoesNotExist(err) {
		return entry, fetch && entry.UserID == a.GetID(), int(PermissionRead), nil
	}
	return entry, can, int(PermissionRead), err
}

func (te *TimeEntry) CanRead(s *xorm.Session, a web.Auth) (bool, int, error) {
	if _, isShareAuth := a.(*LinkSharing); isShareAuth {
		return false, 0, nil
	}

	entry, can, maxPerm, err := te.canDoTimeEntry(s, a, true)
	if err != nil {
		return false, maxPerm, err
	}
	if can {
		if err = loadTimeEntryDetails(s, a, []*TimeEntry{entry}); err != nil {
			return false, maxPerm, err
		}
	}
	*te = *entry // ReadOne is a no-op; populate te here
	return can, maxPerm, nil
}

func (te *TimeEntry) validateContainer() error {
	if te.TaskID != 0 && te.ProjectID != 0 {
		return ErrTimeEntryInvalidContainer{TaskID: te.TaskID, ProjectID: te.ProjectID}
	}
	return nil
}

// validateTimes rejects a completed entry whose end precedes its start (a
// negative interval). A null end is a running timer and is always valid; an end
// equal to the start is allowed (a zero-length entry).
func (te *TimeEntry) validateTimes() error {
	if te.EndTime != nil && te.EndTime.Before(te.StartTime) {
		return ErrTimeEntryEndBeforeStart{TimeEntryID: te.ID}
	}
	return nil
}

func (te *TimeEntry) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	if _, isShareAuth := a.(*LinkSharing); isShareAuth {
		return false, nil
	}

	if err := te.validateContainer(); err != nil {
		return false, err
	}

	_, can, err := te.canDoLiveTimeEntry(s, a, false)
	return can, err
}

// CanUpdate allows the author to edit their entry, including moving it between
// task / project: on top of the author check it validates the (possibly new)
// container and requires read access to it, mirroring create.
func (te *TimeEntry) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	if _, isShareAuth := a.(*LinkSharing); isShareAuth {
		return false, nil
	}

	existing, err := getTimeEntryByID(s, te.ID)
	if err != nil {
		return false, err
	}
	if existing.UserID != a.GetID() {
		return false, nil
	}
	if err = markTimeEntriesInTrash(s, []*TimeEntry{existing}); err != nil || existing.InTrash {
		return false, err
	}

	if te.TaskID == 0 && te.ProjectID == 0 && !te.containerSent {
		te.TaskID = existing.TaskID
		te.ProjectID = existing.ProjectID
	}
	if err := te.validateContainer(); err != nil {
		return false, err
	}

	_, can, err := te.canDoLiveTimeEntry(s, a, false)
	return can, err
}

func (te *TimeEntry) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	return te.canModify(s, a)
}

// canModify gates delete: read access to the container plus being the author.
func (te *TimeEntry) canModify(s *xorm.Session, a web.Auth) (bool, error) {
	if _, isShareAuth := a.(*LinkSharing); isShareAuth {
		return false, nil
	}

	entry, can, err := te.canDoLiveTimeEntry(s, a, true)
	if err != nil || !can {
		return false, err
	}
	return entry.UserID == a.GetID(), nil
}

// Entries in the trash are read-only.
func (te *TimeEntry) canDoLiveTimeEntry(s *xorm.Session, a web.Auth, fetch bool) (*TimeEntry, bool, error) {
	entry, can, _, err := te.canDoTimeEntry(s, a, fetch)
	if err != nil {
		return nil, false, err
	}
	return entry, can && !entry.InTrash, nil
}

func trashedProjectIDsQuery() *builder.Builder {
	return builder.Select("id").From("projects").Where(builder.NotNull{"deleted_at"})
}

func taskInTrashCond() builder.Cond {
	return builder.Or(
		builder.NotNull{"deleted_at"},
		builder.In("project_id", trashedProjectIDsQuery()),
	)
}

// Narrower than timeEntryInTrashCond: a trashed task in a live project stays with the project's readers.
func timeEntryInTrashedProjectCond() builder.Cond {
	return builder.Or(
		builder.In("project_id", trashedProjectIDsQuery()),
		builder.In("task_id", builder.Select("id").
			From("tasks").
			Where(builder.In("project_id", trashedProjectIDsQuery())),
		),
	)
}

// Trashed task, trashed project, or task in a trashed project.
func timeEntryInTrashCond() builder.Cond {
	return builder.Or(
		builder.In("project_id", trashedProjectIDsQuery()),
		builder.In("task_id", builder.Select("id").From("tasks").Where(taskInTrashCond())),
	)
}

// timeEntryInTrashCond for an entry that may not be stored yet.
func (te *TimeEntry) markInTrash(s *xorm.Session) (err error) {
	switch {
	case te.TaskID != 0:
		te.InTrash, err = s.Table("tasks").
			Where(builder.And(
				builder.Eq{"id": te.TaskID},
				taskInTrashCond(),
			)).
			Exist()
	case te.ProjectID != 0:
		te.InTrash, err = s.Table("projects").
			Where(builder.And(
				builder.Eq{"id": te.ProjectID},
				builder.NotNull{"deleted_at"},
			)).
			Exist()
	}
	return err
}

func markTimeEntriesInTrash(s *xorm.Session, entries []*TimeEntry) error {
	ids := make([]int64, 0, len(entries))
	for _, e := range entries {
		ids = append(ids, e.ID)
	}
	if len(ids) == 0 {
		return nil
	}

	inTrashIDs := []int64{}
	err := s.Table("time_entries").
		Cols("id").
		Where(builder.And(
			builder.In("id", ids),
			timeEntryInTrashCond(),
		)).
		Find(&inTrashIDs)
	if err != nil {
		return err
	}
	inTrash := make(map[int64]bool, len(inTrashIDs))
	for _, id := range inTrashIDs {
		inTrash[id] = true
	}
	for _, e := range entries {
		e.InTrash = inTrash[e.ID]
	}
	return nil
}

// addTimeEntriesCountToTasks attaches each task's time-entry count for the
// `time_entries_count` expand. Mirrors addCommentCountToTasks, but follows the
// same gates as the time-entry endpoints: the count is left unset (absent) for
// link shares or when the feature is unlicensed, so it can't leak that way.
func addTimeEntriesCountToTasks(s *xorm.Session, a web.Auth, taskIDs []int64, taskMap map[int64]*Task) error {
	if _, isShare := a.(*LinkSharing); isShare {
		return nil
	}
	if !license.IsFeatureEnabled(license.FeatureTimeTracking) {
		return nil
	}
	if len(taskIDs) == 0 {
		return nil
	}

	zero := int64(0)
	for _, taskID := range taskIDs {
		if task, ok := taskMap[taskID]; ok {
			task.TimeEntriesCount = &zero
		}
	}

	type timeEntriesCount struct {
		TaskID int64 `xorm:"task_id"`
		Count  int64 `xorm:"count"`
	}

	counts := []timeEntriesCount{}
	if err := s.
		Select("task_id, COUNT(*) as count").
		Where(builder.In("task_id", taskIDs)).
		GroupBy("task_id").
		Table("time_entries").
		Find(&counts); err != nil {
		return err
	}

	for _, c := range counts {
		if task, ok := taskMap[c.TaskID]; ok {
			task.TimeEntriesCount = &c.Count
		}
	}

	return nil
}
