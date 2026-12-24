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
	"fmt"
	"time"

	"code.vikunja.io/api/pkg/user"

	"xorm.io/xorm"
)

// TaskRecord is a task as every reader of its project sees it, without anything specific to one of them.
type TaskRecord struct {
	ID                     int64             `json:"id"`
	Title                  string            `json:"title"`
	Description            string            `json:"description"`
	ProjectID              int64             `json:"project_id"`
	Done                   bool              `json:"done"`
	DoneAt                 time.Time         `json:"done_at"`
	DueDate                time.Time         `json:"due_date"`
	StartDate              time.Time         `json:"start_date"`
	EndDate                time.Time         `json:"end_date"`
	Reminders              []*TaskReminder   `json:"reminders"`
	RepeatAfter            int64             `json:"repeat_after"`
	RepeatMode             TaskRepeatMode    `json:"repeat_mode"`
	Priority               int64             `json:"priority"`
	PercentDone            float64           `json:"percent_done"`
	HexColor               string            `json:"hex_color"`
	CoverImageAttachmentID int64             `json:"cover_image_attachment_id"`
	Identifier             string            `json:"identifier"`
	Index                  int64             `json:"index"`
	Labels                 []*Label          `json:"labels"`
	Assignees              []*user.User      `json:"assignees"`
	Attachments            []*TaskAttachment `json:"attachments"`
	CreatedBy              *user.User        `json:"created_by"`
	Created                time.Time         `json:"created"`
	Updated                time.Time         `json:"updated"`
}

// TaskPlacement is where a task sits in one view of its own project.
type TaskPlacement struct {
	ProjectViewID int64   `json:"project_view_id"`
	BucketID      int64   `json:"bucket_id"`
	Position      float64 `json:"position"`
}

// LoadTaskRecord returns a nil record for a missing or trashed task.
func LoadTaskRecord(s *xorm.Session, taskID int64) (*TaskRecord, []*TaskPlacement, error) {
	task, err := GetTaskByIDSimple(s, taskID)
	if IsErrTaskDoesNotExist(err) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("load task %d: %w", taskID, err)
	}

	if err := addSharedInfoToTask(s, &task); err != nil {
		return nil, nil, fmt.Errorf("load details of task %d: %w", taskID, err)
	}

	placements, err := getTaskPlacements(s, &task)
	if err != nil {
		return nil, nil, fmt.Errorf("load placements of task %d: %w", taskID, err)
	}

	return newTaskRecord(&task), placements, nil
}

// addSharedInfoToTask is addMoreInfoToTasks without everything that depends on the reader.
func addSharedInfoToTask(s *xorm.Session, task *Task) error {
	taskIDs := []int64{task.ID}
	taskMap := map[int64]*Task{task.ID: task}

	if err := addAssigneesToTasks(s, taskIDs, taskMap); err != nil {
		return err
	}
	if err := addLabelsToTasks(s, taskIDs, taskMap); err != nil {
		return err
	}
	if err := addAttachmentsToTasks(s, taskIDs, taskMap); err != nil {
		return err
	}

	reminders, err := getRemindersForTasks(s, taskIDs)
	if err != nil {
		return err
	}
	task.Reminders = reminders

	creators, err := getUsersOrLinkSharesFromIDs(s, []int64{task.CreatedByID})
	if err != nil {
		return err
	}
	task.CreatedBy = creators[task.CreatedByID]

	projects, err := GetProjectsMapByIDs(s, []int64{task.ProjectID})
	if err != nil {
		return err
	}
	task.setIdentifier(projects[task.ProjectID])
	return nil
}

func newTaskRecord(task *Task) *TaskRecord {
	return &TaskRecord{
		ID:                     task.ID,
		Title:                  task.Title,
		Description:            task.Description,
		ProjectID:              task.ProjectID,
		Done:                   task.Done,
		DoneAt:                 task.DoneAt,
		DueDate:                task.DueDate,
		StartDate:              task.StartDate,
		EndDate:                task.EndDate,
		Reminders:              nonNil(task.Reminders),
		RepeatAfter:            task.RepeatAfter,
		RepeatMode:             task.RepeatMode,
		Priority:               task.Priority,
		PercentDone:            task.PercentDone,
		HexColor:               task.HexColor,
		CoverImageAttachmentID: task.CoverImageAttachmentID,
		Identifier:             task.Identifier,
		Index:                  task.Index,
		Labels:                 nonNil(task.Labels),
		Assignees:              nonNil(task.Assignees),
		Attachments:            nonNil(task.Attachments),
		CreatedBy:              task.CreatedBy,
		Created:                task.Created,
		Updated:                task.Updated,
	}
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}

func getTaskPlacements(s *xorm.Session, task *Task) ([]*TaskPlacement, error) {
	views, err := getViewsForProject(s, task.ProjectID)
	if err != nil {
		return nil, err
	}

	positions := []*TaskPosition{}
	if err := s.Where("task_id = ?", task.ID).Find(&positions); err != nil {
		return nil, err
	}
	positionByView := make(map[int64]float64, len(positions))
	for _, p := range positions {
		positionByView[p.ProjectViewID] = p.Position
	}

	taskBuckets := []*TaskBucket{}
	if err := s.Where("task_id = ?", task.ID).Find(&taskBuckets); err != nil {
		return nil, err
	}
	bucketByView := make(map[int64]int64, len(taskBuckets))
	for _, tb := range taskBuckets {
		bucketByView[tb.ProjectViewID] = tb.BucketID
	}

	placements := make([]*TaskPlacement, 0, len(views))
	for _, view := range views {
		// Filter buckets are not stored: only running their filters tells which of them hold the task.
		if view.BucketConfigurationMode == BucketConfigurationModeFilter {
			continue
		}
		placement := &TaskPlacement{
			ProjectViewID: view.ID,
			Position:      positionByView[view.ID],
		}
		if view.BucketConfigurationMode == BucketConfigurationModeManual {
			placement.BucketID = bucketByView[view.ID]
		}
		placements = append(placements, placement)
	}
	return placements, nil
}
