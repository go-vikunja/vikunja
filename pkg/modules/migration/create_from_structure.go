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
	"context"
	"errors"
	"io"
	"io/fs"
	"math"
	"strings"
	"time"

	"xorm.io/xorm"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/files"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/background/handler"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"
)

// FileProvider opens attachment and background bytes lazily.
// Readers must be seekable; the second return value is their size in bytes.
type FileProvider interface {
	OpenAttachment(attachment *models.TaskAttachment) (io.ReadSeekCloser, int64, error)
	OpenBackground(project *models.ProjectWithTasksAndBuckets) (io.ReadSeekCloser, int64, error)
}

// File names are stored on the shared file row.
type attachmentKey struct {
	entry string
	name  string
}

type sharedAttachmentProvider interface {
	AttachmentKey(*models.TaskAttachment) string
}

type backgroundFileStorageCounter interface {
	CountBackgroundFile(size int64) error
}

// InsertFromStructure takes a fully nested Vikunja data structure and a user and then creates everything for this user
// (Projects, tasks, etc. Even relations, but no files.)
func InsertFromStructure(str []*models.ProjectWithTasksAndBuckets, u *user.User) (err error) {
	return InsertFromStructureWithFileProvider(str, u, &SpooledFiles{})
}

// InsertFromStructureWithFileProvider imports lazily opened attachment and background bytes.
func InsertFromStructureWithFileProvider(str []*models.ProjectWithTasksAndBuckets, u *user.User, provider FileProvider) (err error) {
	if err := CheckItemLimit(str); err != nil {
		return err
	}

	s := db.NewSession()
	defer s.Close()

	imp := &structureImporter{
		s:            s,
		provider:     provider,
		labels:       make(map[string]*models.Label),
		attachments:  make(map[attachmentKey]*models.TaskAttachment),
		tasksByOldID: make(map[int64]*models.Task),
	}

	// Callers may pass a user built from jwt claims; load the stored one so
	// assignee matching sees the current email/username.
	imp.user, err = user.GetUserWithEmail(s, &user.User{ID: u.ID})
	if err != nil {
		return err
	}

	// Failed transactions roll back file rows, not blobs written before commit.
	// Deferred so a panic can't skip it.
	committed := false
	defer func() {
		if committed {
			return
		}
		cleanupAndRollback(s, imp.createdFiles)
		events.CleanupPending(s)
	}()

	err = imp.insert(str)
	if err != nil {
		log.Errorf("[creating structure] Error while creating structure: %s", err.Error())
		return err
	}

	err = s.Commit()
	if err != nil {
		return err
	}
	committed = true

	events.DispatchPending(context.Background(), s)
	return nil
}

func cleanupAndRollback(s *xorm.Session, fileIDs []int64) {
	cleanupCreatedFiles(fileIDs)
	_ = s.Rollback()
}

// Delete blobs before rollback releases their reusable database IDs.
func cleanupCreatedFiles(fileIDs []int64) {
	for _, id := range fileIDs {
		if err := files.DeleteBlob(id); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			log.Errorf("[creating structure] Could not clean up file %d of a failed import: %s", id, err)
		}
	}
}

// structureImporter holds what the projects of one import share.
type structureImporter struct {
	s                *xorm.Session
	user             *user.User
	provider         FileProvider
	createdFiles     []int64
	archivedProjects []int64
	labels           map[string]*models.Label // title and color are the key
	attachments      map[attachmentKey]*models.TaskAttachment
	// The tasks of all projects, so relations can point across projects.
	tasks        []*models.Task
	tasksByOldID map[int64]*models.Task
	// References without a title to tasks of other projects, resolved once every project exists.
	pendingRelations []pendingRelation
}

type pendingRelation struct {
	task     *models.Task
	kind     models.RelationKind
	oldOther int64
}

func (imp *structureImporter) insert(str []*models.ProjectWithTasksAndBuckets) (err error) {
	log.Infof("[creating structure] Creating %d projects for user %d", len(str), imp.user.ID)

	// Seed the dedup map with the user's existing labels so re-imports
	// reuse them instead of creating duplicates (see issue #2742).
	existingLabels := []*models.Label{}
	if err = imp.s.Where("created_by_id = ?", imp.user.ID).Find(&existingLabels); err != nil {
		return err
	}
	for _, l := range existingLabels {
		imp.labels[l.Title+utils.NormalizeHex(l.HexColor)] = l
	}

	childRelations := make(map[int64][]int64)          // old id is the key, slice of old children ids
	projectsByOldID := make(map[int64]*models.Project) // old id is the key
	// Create all projects
	for i, p := range str {
		if p.ID == models.FavoritesPseudoProjectID {
			continue
		}

		oldID := p.ID

		if p.ParentProjectID != nil && *p.ParentProjectID != 0 {
			childRelations[*p.ParentProjectID] = append(childRelations[*p.ParentProjectID], oldID)
			p.ParentProjectID = nil
		}

		err = imp.createProject(p)
		if err != nil {
			return err
		}
		projectsByOldID[oldID] = &str[i].Project
	}

	err = imp.createRelations()
	if err != nil {
		return err
	}

	// parent / child relations
	for parentID, children := range childRelations {
		parent, has := projectsByOldID[parentID]
		if !has {
			log.Debugf("[creating structure] could not find parentID project with old id %d", parentID)
			continue
		}
		for _, childID := range children {
			child, has := projectsByOldID[childID]
			if !has {
				log.Debugf("[creating structure] could not find child project with old id %d for parent project with old id %d", childID, parentID)
				continue
			}

			child.ParentProjectID = models.Ptr(parent.ID)
			err = child.Update(imp.s, imp.user)
			if err != nil {
				return err
			}
		}
	}

	if len(imp.archivedProjects) > 0 {
		_, err = imp.s.
			Cols("is_archived").
			In("id", imp.archivedProjects).
			Update(&models.Project{IsArchived: true})
		if err != nil {
			return err
		}
	}

	// Exports written before archiving cascaded carry unflagged children under archived parents.
	for _, projectID := range imp.archivedProjects {
		err = models.SetArchiveStateForProjectDescendants(imp.s, projectID, true)
		if err != nil {
			return err
		}
	}

	log.Infof("[creating structure] Done inserting new task structure")

	return nil
}

// seedMissingTaskPositions numbers the tasks of an export that carries no order
// information at all. A task without a position is inserted in front of the lowest one
// by halving it, which hits the minimum spacing every few dozen inserts and then
// recalculates every position in the view - O(n²) for a large import (#3297).
// Seeding also keeps the order the export was written in.
func seedMissingTaskPositions(tasks []*models.TaskWithComments) {
	for _, t := range tasks {
		if t.Position != 0 {
			return
		}
	}

	for i, t := range tasks {
		t.Position = float64(i+1) * math.Pow(2, 16)
	}
}

func (imp *structureImporter) createRelations() error {
	for _, p := range imp.pendingRelations {
		other, has := imp.tasksByOldID[p.oldOther]
		if !has {
			log.Debugf("[creating structure] Could not find related task with old id %d", p.oldOther)
			continue
		}
		p.task.RelatedTasks[p.kind] = append(p.task.RelatedTasks[p.kind], other)
	}
	return models.CreateTaskRelationsForImport(imp.s, imp.tasks, imp.user)
}

// projectImporter resolves the ids of the import data within one project.
type projectImporter struct {
	*structureImporter
	project        *models.ProjectWithTasksAndBuckets
	bucketsByOldID map[int64]*models.Bucket
	viewsByOldID   map[int64]*models.ProjectView
	queue          []queuedTask
	// Duplicate old ids resolve to the first queued struct.
	canonicalByOldID map[int64]*models.Task
}

type queuedTask struct {
	task     *models.Task
	comments []*models.TaskComment
	bucketID int64
}

func (imp *structureImporter) createProject(project *models.ProjectWithTasksAndBuckets) error {
	p := &projectImporter{
		structureImporter: imp,
		project:           project,
		bucketsByOldID:    make(map[int64]*models.Bucket),
		viewsByOldID:      make(map[int64]*models.ProjectView),
		canonicalByOldID:  make(map[int64]*models.Task),
	}

	for _, step := range []func() error{
		p.createEmptyProject,
		p.createBackground,
		p.createBuckets,
		p.createViews,
		p.createTasks,
		p.restoreDoneTasks,
		p.deleteDefaultBuckets,
		p.restorePositions,
		p.restoreTaskBuckets,
	} {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

func (imp *projectImporter) createEmptyProject() error {
	project := imp.project

	// Saving the archived status to archive the project again after creating it
	wasArchived := project.IsArchived
	project.IsArchived = false

	// CreateProject would look up whether a project with the old id is archived.
	project.ID = 0
	err := models.CreateProject(imp.s, &project.Project, imp.user, false, false)
	if err != nil && models.IsErrProjectIdentifierIsNotUnique(err) {
		project.Identifier = ""
		err = models.CreateProject(imp.s, &project.Project, imp.user, false, false)
	}
	if err != nil {
		return err
	}

	if wasArchived {
		imp.archivedProjects = append(imp.archivedProjects, project.ID)
	}

	log.Debugf("[creating structure] Created project %d", project.ID)
	return nil
}

func (imp *projectImporter) createBackground() error {
	project := imp.project
	backgroundFile, _, err := imp.provider.OpenBackground(project)
	if err != nil {
		return err
	}
	if backgroundFile == nil {
		return nil
	}

	log.Debugf("[creating structure] Creating a background file for project %d", project.ID)

	bg, prepErr := handler.PrepareBackground(context.Background(), backgroundFile, "")
	closeErr := backgroundFile.Close()
	if prepErr != nil {
		log.Warningf("[creating structure] Could not prepare the background for project %d, skipping it: %v", project.ID, prepErr)
		return closeErr
	}

	if err = handler.SaveBackground(imp.s, imp.user, &project.Project, bg); err != nil {
		return err
	}
	imp.createdFiles = append(imp.createdFiles, project.Project.BackgroundFileID)
	if counter, ok := imp.provider.(backgroundFileStorageCounter); ok {
		if err = counter.CountBackgroundFile(bg.Size()); err != nil {
			return err
		}
	}
	log.Debugf("[creating structure] Created a background file for project %d", project.ID)

	return closeErr
}

func (imp *projectImporter) createBuckets() error {
	log.Debugf("[creating structure] Creating %d buckets", len(imp.project.Buckets))

	for _, bucket := range imp.project.Buckets {
		if _, exists := imp.bucketsByOldID[bucket.ID]; exists {
			continue
		}

		oldID := bucket.ID
		bucket.ID = 0 // We want a new id
		bucket.ProjectID = imp.project.ID
		if err := bucket.Create(imp.s, imp.user); err != nil {
			return err
		}

		imp.bucketsByOldID[oldID] = bucket
		log.Debugf("[creating structure] Created bucket %d, old ID was %d", bucket.ID, oldID)
	}
	return nil
}

func (imp *projectImporter) createViews() error {
	if len(imp.project.Views) == 0 {
		return imp.createDefaultViews()
	}

	type bucketReferences struct{ defaultID, doneID int64 }
	references := make(map[*models.ProjectView]bucketReferences)
	for _, view := range imp.project.Views {
		oldID := view.ID
		view.ID = 0

		if view.DefaultBucketID != 0 || view.DoneBucketID != 0 {
			references[view] = bucketReferences{view.DefaultBucketID, view.DoneBucketID}
		}

		view.ProjectID = imp.project.ID
		if err := view.Create(imp.s, imp.user); err != nil {
			return err
		}
		imp.viewsByOldID[oldID] = view
	}

	for oldID, bucket := range imp.bucketsByOldID {
		newView, has := imp.viewsByOldID[bucket.ProjectViewID]
		if !has {
			if err := bucket.Delete(imp.s, imp.user); err != nil {
				return err
			}
			delete(imp.bucketsByOldID, oldID)
			continue
		}

		if err := imp.moveBucketToView(bucket, newView.ID); err != nil {
			return err
		}
	}

	// view.Create re-points bucket refs at its seeded buckets; restore them.
	for view, refs := range references {
		if bucket := imp.bucketsByOldID[refs.defaultID]; refs.defaultID != 0 && bucket != nil && bucket.ProjectViewID == view.ID {
			view.DefaultBucketID = bucket.ID
		}
		if bucket := imp.bucketsByOldID[refs.doneID]; refs.doneID != 0 && bucket != nil && bucket.ProjectViewID == view.ID {
			view.DoneBucketID = bucket.ID
		}
		if err := view.Update(imp.s, imp.user); err != nil {
			return err
		}
	}
	return nil
}

func (imp *projectImporter) createDefaultViews() error {
	err := models.CreateDefaultViewsForProject(imp.s, &imp.project.Project, imp.user, true, true)
	if err != nil {
		return err
	}

	kanbanViewID := imp.kanbanViewID()
	for _, bucket := range imp.bucketsByOldID {
		if err := imp.moveBucketToView(bucket, kanbanViewID); err != nil {
			return err
		}
	}
	return nil
}

// Returns 0 if the project has no kanban view.
func (imp *projectImporter) kanbanViewID() int64 {
	for _, view := range imp.project.Views {
		if view.ViewKind == models.ProjectViewKindKanban {
			return view.ID
		}
	}
	return 0
}

// project_view_id is intentionally not writable through Bucket.Update
// (blocks cross-tenant relocation, GHSA-569v). The importer legitimately
// remaps buckets onto same-project views, so persist that column directly.
func (imp *projectImporter) moveBucketToView(bucket *models.Bucket, viewID int64) error {
	bucket.ProjectViewID = viewID
	_, err := imp.s.Where("id = ?", bucket.ID).Cols("project_view_id").Update(bucket)
	return err
}

func (imp *projectImporter) createTasks() error {
	log.Debugf("[creating structure] Creating %d tasks", len(imp.project.Tasks))

	seedMissingTaskPositions(imp.project.Tasks)
	imp.queueTasks()

	tasks := make([]*models.Task, 0, len(imp.queue))
	for _, queued := range imp.queue {
		queued.task.ProjectID = imp.project.ID
		queued.task.BucketID = 0
		queued.task.Assignees = remapAssignees(queued.task.Assignees, imp.user)
		tasks = append(tasks, queued.task)
	}
	err := models.CreateTasksForImport(imp.s, imp.project.ID, tasks, imp.user)
	if err != nil {
		return err
	}
	imp.tasks = append(imp.tasks, tasks...)

	for _, queued := range imp.queue {
		if err := imp.createTaskDetails(queued); err != nil {
			return err
		}
	}
	return nil
}

func (imp *projectImporter) queueTasks() {
	for _, t := range imp.project.Tasks {
		if t == nil || t.Title == "" {
			continue
		}
		imp.queueTask(&t.Task, t.Comments)
		if _, exists := imp.tasksByOldID[t.ID]; t.ID != 0 && !exists {
			imp.tasksByOldID[t.ID] = &t.Task
		}
	}
	for i := 0; i < len(imp.queue); i++ {
		task := imp.queue[i].task
		for kind, relatedTasks := range task.RelatedTasks {
			kept := make([]*models.Task, 0, len(relatedTasks))
			for _, related := range relatedTasks {
				if related == nil {
					continue
				}
				// Id-only references (TickTick parents) must resolve before the title check.
				if canonical, exists := imp.canonicalByOldID[related.ID]; exists {
					kept = append(kept, canonical)
					continue
				}
				if related.Title == "" {
					if related.ID != 0 {
						imp.pendingRelations = append(imp.pendingRelations, pendingRelation{task: task, kind: kind, oldOther: related.ID})
					}
					continue
				}
				imp.queueTask(related, nil)
				kept = append(kept, related)
			}
			task.RelatedTasks[kind] = kept
		}
	}
}

func (imp *projectImporter) queueTask(task *models.Task, comments []*models.TaskComment) {
	imp.queue = append(imp.queue, queuedTask{
		task:     task,
		comments: comments,
		bucketID: task.BucketID,
	})
	if _, exists := imp.canonicalByOldID[task.ID]; task.ID != 0 && !exists {
		imp.canonicalByOldID[task.ID] = task
	}
}

func (imp *projectImporter) createTaskDetails(queued queuedTask) error {
	t := queued.task
	t.BucketID = queued.bucketID

	if bucket, exists := imp.bucketsByOldID[t.BucketID]; exists {
		tb := &models.TaskBucket{
			TaskID:        t.ID,
			BucketID:      bucket.ID,
			ProjectID:     t.ProjectID,
			ProjectViewID: bucket.ProjectViewID,
		}
		if err := tb.Update(imp.s, imp.user); err != nil {
			log.Debugf("[creating structure] Error while updating task bucket %d for task %d: %s", bucket.ID, t.ID, err.Error())
			return err
		}
	} else {
		log.Debugf("[creating structure] No bucket created for original bucket id %d", t.BucketID)
	}

	log.Debugf("[creating structure] Created task %d", t.ID)

	if len(t.Attachments) > 0 {
		log.Debugf("[creating structure] Creating %d attachments", len(t.Attachments))
	}
	for _, a := range t.Attachments {
		if err := imp.createAttachmentFromProvider(t, a); err != nil {
			return err
		}
	}

	for _, label := range t.Labels {
		if label == nil {
			continue
		}
		if err := imp.addLabel(t, label); err != nil {
			return err
		}
	}

	for _, comment := range queued.comments {
		comment.TaskID = t.ID
		comment.ID = 0
		if err := comment.CreateWithTimestamps(imp.s, imp.user); err != nil {
			return err
		}
		log.Debugf("[creating structure] Created new comment %d", comment.ID)
	}
	return nil
}

// addLabel reuses a label with the same title and color.
func (imp *structureImporter) addLabel(t *models.Task, label *models.Label) error {
	key := label.Title + utils.NormalizeHex(label.HexColor)
	if existing, exists := imp.labels[key]; exists {
		label = existing
	} else {
		if err := label.Create(imp.s, imp.user); err != nil {
			return err
		}
		log.Debugf("[creating structure] Created new label %d", label.ID)
		imp.labels[key] = label
	}

	lt := &models.LabelTask{
		LabelID: label.ID,
		TaskID:  t.ID,
	}
	err := lt.Create(imp.s, imp.user)
	if err != nil && !models.IsErrLabelIsAlreadyOnTask(err) {
		return err
	}
	log.Debugf("[creating structure] Associated task %d with label %d", t.ID, label.ID)
	return nil
}

// Moving a done task into an imported bucket flips it back to open (it left the view's done bucket).
func (imp *projectImporter) restoreDoneTasks() error {
	now := time.Now()
	taskIDsByDoneAt := make(map[time.Time][]int64)
	for _, queued := range imp.queue {
		if _, moved := imp.bucketsByOldID[queued.bucketID]; !moved || !queued.task.Done {
			continue
		}
		doneAt := queued.task.DoneAt
		if doneAt.IsZero() {
			doneAt = now
		}
		taskIDsByDoneAt[doneAt] = append(taskIDsByDoneAt[doneAt], queued.task.ID)
	}

	for doneAt, taskIDs := range taskIDsByDoneAt {
		_, err := imp.s.In("id", taskIDs).Cols("done", "done_at").Update(&models.Task{Done: true, DoneAt: doneAt})
		if err != nil {
			return err
		}
	}
	return nil
}

// deleteDefaultBuckets removes the auto-generated buckets ("To-Do", "Doing", "Done") if all tasks brought their own.
func (imp *projectImporter) deleteDefaultBuckets() error {
	for _, queued := range imp.queue {
		if _, exists := imp.bucketsByOldID[queued.bucketID]; !exists {
			return nil
		}
	}

	b := &models.Bucket{
		ProjectID:     imp.project.ID,
		ProjectViewID: imp.kanbanViewID(),
	}
	bucketsIn, _, _, err := b.ReadAll(imp.s, imp.user, "", 1, 1)
	if err != nil {
		return err
	}
	buckets := bucketsIn.([]*models.Bucket)

	migrationBucketIDs := make(map[int64]bool)
	for _, mb := range imp.bucketsByOldID {
		migrationBucketIDs[mb.ID] = true
	}

	for _, b := range buckets {
		if migrationBucketIDs[b.ID] {
			continue
		}
		b.ProjectID = imp.project.ID
		err = b.Delete(imp.s, imp.user)
		if err != nil && !models.IsErrCannotRemoveLastBucket(err) {
			return err
		}
	}
	return nil
}

func (imp *projectImporter) restorePositions() error {
	positions := []*models.TaskPosition{}
	taskIDs := []int64{}
	for _, pos := range imp.project.Positions {
		if pos == nil {
			continue
		}
		task, hasTask := imp.canonicalByOldID[pos.TaskID]
		view, hasView := imp.viewsByOldID[pos.ProjectViewID]
		if !hasTask || !hasView {
			continue
		}
		positions = append(positions, &models.TaskPosition{
			TaskID:        task.ID,
			ProjectViewID: view.ID,
			Position:      pos.Position,
		})
		taskIDs = append(taskIDs, task.ID)
	}
	return replaceTaskRows(imp.s, taskIDs, positions)
}

func (imp *projectImporter) restoreTaskBuckets() error {
	if len(imp.viewsByOldID) == 0 {
		return nil
	}

	taskBuckets := []*models.TaskBucket{}
	taskIDs := []int64{}
	for _, tb := range imp.project.TaskBuckets {
		if tb == nil {
			continue
		}
		task, hasTask := imp.canonicalByOldID[tb.TaskID]
		bucket, hasBucket := imp.bucketsByOldID[tb.BucketID]
		if !hasTask || !hasBucket {
			continue
		}
		taskBuckets = append(taskBuckets, &models.TaskBucket{
			TaskID:        task.ID,
			BucketID:      bucket.ID,
			ProjectViewID: bucket.ProjectViewID,
		})
		taskIDs = append(taskIDs, task.ID)
	}
	return replaceTaskRows(imp.s, taskIDs, taskBuckets)
}

func replaceTaskRows[T any](s *xorm.Session, taskIDs []int64, rows []*T) error {
	if len(rows) == 0 {
		return nil
	}
	if _, err := s.In("task_id", taskIDs).Delete(new(T)); err != nil {
		return err
	}
	_, err := s.Insert(rows)
	return err
}

func (imp *structureImporter) createAttachmentFromProvider(t *models.Task, a *models.TaskAttachment) error {
	oldID := a.ID
	var key attachmentKey
	if shared, ok := imp.provider.(sharedAttachmentProvider); ok {
		key = attachmentKey{entry: shared.AttachmentKey(a), name: a.File.Name}
	}
	if src := imp.attachments[key]; src != nil {
		duplicate, err := src.DuplicateTo(imp.s, t.ID, imp.user)
		if err != nil {
			return err
		}
		*a = *duplicate
	} else {
		created, err := imp.uploadProviderAttachment(t, a)
		if err != nil || !created {
			return err
		}
		imp.createdFiles = append(imp.createdFiles, a.File.ID)
		if key.entry != "" {
			imp.attachments[key] = a
		}
	}

	if oldID != 0 && t.CoverImageAttachmentID == oldID {
		t.CoverImageAttachmentID = a.ID
		_, err := imp.s.ID(t.ID).Cols("cover_image_attachment_id").Update(&models.Task{CoverImageAttachmentID: a.ID})
		return err
	}
	return nil
}

func (imp *structureImporter) uploadProviderAttachment(t *models.Task, a *models.TaskAttachment) (bool, error) {
	content, size, err := imp.provider.OpenAttachment(a)
	if err != nil {
		if files.IsErrFileIsTooLarge(err) {
			log.Warningf("[creating structure] Attachment %s is too large, skipping: %v", a.File.Name, err)
			return false, nil
		}
		return false, err
	}
	if content == nil {
		return false, nil
	}
	defer func() {
		_ = content.Close()
	}()

	a.ID = 0
	a.TaskID = t.ID
	// Import metadata can forge a smaller size than the stream (GHSA-qh78-rvg3-cv54).
	a.File.Size = uint64(size) //nolint:gosec // size is bounded by the import budget
	err = a.NewAttachment(imp.s, content, a.File.Name, uint64(size), imp.user)
	if err != nil {
		if models.IsErrTaskAttachmentIsTooLarge(err) {
			log.Warningf("[creating structure] Attachment %s is too large (%d bytes), skipping: %v", a.File.Name, size, err)
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// Foreign assignee IDs are invalid; only the importer can be matched by email or username.
func remapAssignees(assignees []*user.User, importer *user.User) []*user.User {
	for _, a := range assignees {
		if a == nil {
			continue
		}
		emailMatch := a.Email != "" && importer.Email != "" && strings.EqualFold(a.Email, importer.Email)
		usernameMatch := a.Username != "" && strings.EqualFold(a.Username, importer.Username)
		if emailMatch || usernameMatch {
			return []*user.User{importer}
		}
	}
	return nil
}
