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
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/richtext"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// TaskComment represents a task comment
type TaskComment struct {
	ID       int64      `xorm:"autoincr pk unique not null" json:"id" param:"commentid" readOnly:"true" doc:"The unique, numeric id of this comment."`
	Comment  string     `xorm:"text not null" json:"comment" valid:"dbtext,required" doc:"The comment text. May contain HTML; mentions are parsed and notify the mentioned users."`
	AuthorID int64      `xorm:"not null" json:"-"`
	Author   *user.User `xorm:"-" json:"author" readOnly:"true" doc:"The user who wrote the comment. Set from the authenticated user on create; ignored on write."`
	TaskID   int64      `xorm:"index not null" json:"-" param:"task"`

	Reactions ReactionMap `xorm:"-" json:"reactions" readOnly:"true" doc:"The reactions on this comment, keyed by reaction value. Managed through the reactions endpoints, not by writing here."`

	OrderBy string `xorm:"-" json:"-" query:"order_by"`

	Created time.Time `xorm:"created" json:"created" readOnly:"true" doc:"A timestamp when this comment was created. You cannot change this value."`
	Updated time.Time `xorm:"updated" json:"updated" readOnly:"true" doc:"A timestamp when this comment was last updated. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName holds the table name for the task comments table
func (tc *TaskComment) TableName() string {
	return "task_comments"
}

// Create creates a new task comment
// @Summary Create a new task comment
// @Description Create a new task comment. The user doing this need to have at least write access to the task this comment should belong to.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param relation body models.TaskComment true "The task comment object"
// @Param taskID path int true "Task ID"
// @Success 201 {object} models.TaskComment "The created task comment object."
// @Failure 400 {object} web.HTTPError "Invalid task comment object provided."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{taskID}/comments [put]
func (tc *TaskComment) Create(s *xorm.Session, a web.Auth) (err error) {

	tc.ID = 0
	tc.Created = time.Time{}
	tc.Updated = time.Time{}

	// Not in CreateWithTimestamps: one empty comment would abort a whole import.
	if err = tc.validateNotEmpty(); err != nil {
		return err
	}

	return tc.CreateWithTimestamps(s, a)
}

func (tc *TaskComment) validateNotEmpty() error {
	if richtext.HTMLIsEmpty(tc.Comment) {
		return InvalidFieldError([]string{"comment: non zero value required"})
	}
	return nil
}

func (tc *TaskComment) CreateWithTimestamps(s *xorm.Session, a web.Auth) (err error) {
	task, err := lockTaskForWrite(s, a, tc.TaskID)
	if err != nil {
		return err
	}

	tc.Author, err = GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}
	tc.AuthorID = tc.Author.ID

	if !tc.Created.IsZero() && !tc.Updated.IsZero() {
		_, err = s.NoAutoTime().Insert(tc)
		if err != nil {
			return
		}
	} else {
		_, err = s.Insert(tc)
		if err != nil {
			return
		}
	}

	if err = touchTaskAndProject(s, &task); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TaskCommentCreatedEvent{
		Task:    &task,
		Comment: tc,
		Doer:    tc.Author,
	})
	return nil
}

// Delete removes a task comment
// @Summary Remove a task comment
// @Description Remove a task comment. The user doing this need to have at least write access to the task this comment belongs to.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param taskID path int true "Task ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} models.Message "The task comment was successfully deleted."
// @Failure 400 {object} web.HTTPError "Invalid task comment object provided."
// @Failure 404 {object} web.HTTPError "The task comment was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{taskID}/comments/{commentID} [delete]
func (tc *TaskComment) Delete(s *xorm.Session, a web.Auth) error {
	err := tc.ReadOne(s, a)
	if err != nil {
		return err
	}
	if _, err = lockTaskForWrite(s, a, tc.TaskID); err != nil {
		return err
	}

	deleted, err := s.
		ID(tc.ID).
		NoAutoCondition().
		Delete(tc)
	if deleted == 0 {
		return ErrTaskCommentDoesNotExist{ID: tc.ID}
	}

	if err != nil {
		return err
	}

	doer := doerFromAuth(s, a)
	task, err := GetTaskByIDSimple(s, tc.TaskID)
	if err != nil {
		return err
	}

	if err = touchTaskAndProject(s, &task); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TaskCommentDeletedEvent{
		Task:    &task,
		Comment: tc,
		Doer:    doer,
	})
	return nil
}

// Update updates a task text by its ID
// @Summary Update an existing task comment
// @Description Update an existing task comment. The user doing this need to have at least write access to the task this comment belongs to.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param taskID path int true "Task ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} models.TaskComment "The updated task comment object."
// @Failure 400 {object} web.HTTPError "Invalid task comment object provided."
// @Failure 404 {object} web.HTTPError "The task comment was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{taskID}/comments/{commentID} [post]
func (tc *TaskComment) Update(s *xorm.Session, a web.Auth) error {
	// TaskID is optional here: only routes carrying it in the URL bind it, so fall back to the stored row.
	saved := &TaskComment{
		ID:     tc.ID,
		TaskID: tc.TaskID,
	}
	if err := getTaskCommentSimple(s, saved); err != nil {
		return err
	}
	tc.TaskID = saved.TaskID

	if err := tc.validateNotEmpty(); err != nil {
		return err
	}

	task, err := lockTaskForWrite(s, a, tc.TaskID)
	if err != nil {
		return err
	}

	updated, err := s.
		ID(tc.ID).
		Cols("comment").
		Update(tc)
	if updated == 0 {
		return ErrTaskCommentDoesNotExist{ID: tc.ID}
	}

	if err != nil {
		return err
	}

	// Resolve the doer from the session, not from tc.Author: the latter is bound
	// from the request body and could be omitted (nil) or spoofed.
	doer, err := GetUserOrLinkShareUser(s, a)
	if err != nil {
		return err
	}

	if err = touchTaskAndProject(s, &task); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &TaskCommentUpdatedEvent{
		Task:    &task,
		Comment: tc,
		Doer:    doer,
	})
	return nil
}

func getTaskCommentSimple(s *xorm.Session, tc *TaskComment) error {
	query := s.
		Where("id = ?", tc.ID).
		NoAutoCondition()

	// When TaskID is provided (e.g. from URL parameters), verify the comment
	// belongs to that task to prevent IDOR attacks.
	if tc.TaskID != 0 {
		query = query.And("task_id = ?", tc.TaskID)
	}

	exists, err := query.Get(tc)
	if err != nil {
		return err
	}
	if !exists {
		return ErrTaskCommentDoesNotExist{
			ID:     tc.ID,
			TaskID: tc.TaskID,
		}
	}

	return nil
}

// ReadOne handles getting a single comment
// @Summary Get a task comment
// @Description Get a task comment. The user doing this need to have at least read access to the task this comment belongs to.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param taskID path int true "Task ID"
// @Param commentID path int true "Comment ID"
// @Success 200 {object} models.TaskComment "The task comment object."
// @Failure 400 {object} web.HTTPError "Invalid task comment object provided."
// @Failure 404 {object} web.HTTPError "The task comment was not found."
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{taskID}/comments/{commentID} [get]
func (tc *TaskComment) ReadOne(s *xorm.Session, _ web.Auth) (err error) {
	err = getTaskCommentSimple(s, tc)
	if err != nil {
		return err
	}

	authors, err := getUsersOrLinkSharesFromIDs(s, []int64{tc.AuthorID})
	if err != nil {
		return err
	}

	tc.Author = authors[tc.AuthorID]
	return nil
}

// ReadAll returns all comments for a task
// @Summary Get all task comments
// @Description Get all task comments. The user doing this need to have at least read access to the task.
// @tags task
// @Accept json
// @Produce json
// @Security JWTKeyAuth
// @Param taskID path int true "Task ID"
// @Param order_by query string false "Sort order. Can be 'asc' for ascending or 'desc' for descending. Defaults to 'asc'."
// @Success 200 {array} models.TaskComment "The array with all task comments"
// @Failure 500 {object} models.Message "Internal error"
// @Router /tasks/{taskID}/comments [get]
func (tc *TaskComment) ReadAll(s *xorm.Session, auth web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {

	// Check if the user has access to the task
	canRead, _, err := tc.CanRead(s, auth)
	if err != nil {
		return nil, 0, 0, err
	}
	if !canRead {
		return nil, 0, 0, ErrGenericForbidden{}
	}

	return getAllCommentsForTasksWithoutPermissionCheck(s, []int64{tc.TaskID}, search, page, perPage, tc.OrderBy)
}

func addCommentsToTasks(s *xorm.Session, taskIDs []int64, taskMap map[int64]*Task) (err error) {
	// Only fetch the first page of comments when expanding tasks to avoid
	// loading all comments for tasks with many comments.
	comments, _, _, err := getAllCommentsForTasksWithoutPermissionCheck(s, taskIDs, "", 1, 50, "asc")
	if err != nil {
		return err
	}

	for _, comment := range comments {
		if task, exists := taskMap[comment.TaskID]; exists {
			if task.Comments == nil {
				task.Comments = []*TaskComment{}
			}
			task.Comments = append(task.Comments, comment)
		}
	}

	return nil
}

func addCommentCountToTasks(s *xorm.Session, taskIDs []int64, taskMap map[int64]*Task) error {
	if len(taskIDs) == 0 {
		return nil
	}

	zero := int64(0)
	for _, taskID := range taskIDs {
		if task, ok := taskMap[taskID]; ok {
			task.CommentCount = &zero
		}
	}

	type CommentCount struct {
		TaskID int64 `xorm:"task_id"`
		Count  int64 `xorm:"count"`
	}

	counts := []CommentCount{}

	if err := s.
		Select("task_id, COUNT(*) as count").
		Where(builder.In("task_id", taskIDs)).
		GroupBy("task_id").
		Table("task_comments").
		Find(&counts); err != nil {
		return err
	}

	for _, c := range counts {
		if task, ok := taskMap[c.TaskID]; ok {
			task.CommentCount = &c.Count
		}
	}

	return nil
}

func getAllCommentsForTasksWithoutPermissionCheck(s *xorm.Session, taskIDs []int64, search string, page int, perPage int, orderBy string) (result []*TaskComment, resultCount int, numberOfTotalItems int64, err error) {
	// Because we can't extend the type in general, we need to do this here.
	// Not a good solution, but saves performance.
	type TaskCommentWithAuthor struct {
		TaskComment
		AuthorFromDB *user.User `xorm:"extends" json:"-"`
	}

	order := "asc"
	if orderBy == "desc" {
		order = "desc"
	}

	limit, start := getLimitFromPageIndex(page, perPage)
	comments := []*TaskComment{}
	where := []builder.Cond{
		builder.In("task_id", taskIDs),
	}

	if search != "" {
		where = append(where, db.ILIKE("comment", search))
	}
	query := s.
		Where(builder.And(where...)).
		Join("LEFT", "users", "users.id = task_comments.author_id").
		OrderBy("task_comments.created " + order)
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	err = query.Find(&comments)
	if err != nil {
		return
	}

	var authorIDs []int64
	var commentIDs []int64
	for _, comment := range comments {
		authorIDs = append(authorIDs, comment.AuthorID)
		commentIDs = append(commentIDs, comment.ID)
	}

	authors, err := getUsersOrLinkSharesFromIDs(s, authorIDs)
	if err != nil {
		return
	}

	reactions, err := getReactionsForEntityIDs(s, ReactionKindComment, commentIDs)
	if err != nil {
		return
	}

	for _, comment := range comments {
		comment.Author = authors[comment.AuthorID]
		r, has := reactions[comment.ID]
		if has {
			comment.Reactions = r
		}
	}

	var totalItemsQuery = s.In("task_id", taskIDs)
	if search != "" {
		totalItemsQuery = totalItemsQuery.And("comment like ?", "%"+search+"%")
	}
	numberOfTotalItems, err = totalItemsQuery.Count(&TaskCommentWithAuthor{})
	return comments, len(comments), numberOfTotalItems, err
}
