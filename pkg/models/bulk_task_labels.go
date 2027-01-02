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
	"slices"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

type BulkTaskUpdate struct {
	BulkTask
	Selector     *BulkTaskSelector     `json:"selector,omitempty" doc:"Selects the tasks to update by what a task list request for a project view would return, across all pages. More than 1000 matching tasks are rejected. Exactly one of task_ids and selector is required. The selection is whatever matches when the request runs, and the same write checks as for task_ids apply to it. Echoed back with the resolved task_ids."`
	LabelChanges *BulkTaskLabelChanges `json:"label_changes,omitempty" doc:"Label IDs to add or remove on every selected task, alone or alongside fields. Other labels are preserved."`
	BucketMove   *BulkTaskBucketMove   `json:"bucket_move,omitempty" doc:"Moves the selected tasks into a kanban bucket, in the order of task_ids. Cannot be combined with fields or label_changes."`
}

type BulkTaskLabelChanges struct {
	Add    []int64 `json:"add,omitempty" doc:"Visible labels to attach where missing."`
	Remove []int64 `json:"remove,omitempty" doc:"Labels to detach where present. An ID cannot appear in both lists."`
}

func (bt *BulkTaskUpdate) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	maxTasks := MaxTasksPerBulkUpdate
	if bt.Selector != nil {
		if err := bt.resolveSelection(s, a); err != nil {
			return false, err
		}
		maxTasks = MaxTasksPerBulkSelectorUpdate
	}
	if bt.BucketMove != nil {
		if err := bt.validateBucketMove(); err != nil {
			return false, err
		}
		can, err := bt.canWriteTasks(s, a, maxTasks)
		if err != nil || !can {
			return false, err
		}
		return bt.BucketMove.canMove(s, a, bt.TaskIDs)
	}
	if bt.LabelChanges.empty() {
		return bt.canUpdate(s, a, maxTasks)
	}
	return bt.canWriteTasks(s, a, maxTasks)
}

func (bt *BulkTaskUpdate) Update(s *xorm.Session, a web.Auth) error {
	if bt.BucketMove != nil {
		return bt.moveToBucket(s, a)
	}
	return bt.update(s, a, bt.LabelChanges, true)
}

func (changes *BulkTaskLabelChanges) empty() bool {
	return changes == nil || len(changes.Add)+len(changes.Remove) == 0
}

func (changes *BulkTaskLabelChanges) validate(s *xorm.Session, a web.Auth, add []int64) error {
	ids := slices.Concat(add, changes.Remove)
	for _, id := range ids {
		if id <= 0 {
			return ErrInvalidData{Message: "Label IDs must be positive."}
		}
	}
	for _, id := range changes.Remove {
		if _, both := slices.BinarySearch(add, id); both {
			return ErrInvalidData{Message: "A label cannot be both added and removed."}
		}
	}

	if len(add) > 0 {
		visible, err := labelVisibleCond(s, a)
		if err != nil {
			return err
		}
		count, err := s.Where(builder.And(visible, builder.In("labels.id", add))).Count(&Label{})
		if err != nil {
			return err
		}
		if count != int64(len(add)) {
			return ErrGenericForbidden{}
		}
	}
	return nil
}

// The caller holds all target task locks until commit.
func (changes *BulkTaskLabelChanges) apply(s *xorm.Session, a web.Auth, taskIDs []int64) (map[int64]bool, error) {
	add := slices.Compact(slices.Sorted(slices.Values(changes.Add)))
	if err := changes.validate(s, a, add); err != nil {
		return nil, err
	}
	ids := slices.Concat(add, changes.Remove)

	var attached []LabelTask
	if err := s.Cols("task_id", "label_id").In("task_id", taskIDs).In("label_id", ids).Find(&attached); err != nil {
		return nil, err
	}
	type pair struct{ task, label int64 }
	present := make(map[pair]bool, len(attached))
	changed := make(map[int64]bool)
	for _, row := range attached {
		if _, keep := slices.BinarySearch(add, row.LabelID); keep {
			present[pair{row.TaskID, row.LabelID}] = true
		} else {
			changed[row.TaskID] = true
		}
	}
	if len(changed) > 0 {
		if _, err := s.In("task_id", taskIDs).In("label_id", changes.Remove).Delete(&LabelTask{}); err != nil {
			return nil, err
		}
	}
	for _, labelID := range add {
		var rows []LabelTask
		for _, taskID := range taskIDs {
			if !present[pair{taskID, labelID}] {
				rows = append(rows, LabelTask{TaskID: taskID, LabelID: labelID})
				changed[taskID] = true
			}
		}
		for batch := range slices.Chunk(rows, 200) {
			if _, err := s.Insert(batch); err != nil {
				return nil, err
			}
		}
	}
	return changed, nil
}

func finishBulkLabelUpdate(s *xorm.Session, a web.Auth, ids []int64, existing map[int64]Task, changed map[int64]bool) ([]*Task, error) {
	tasks := make([]*Task, 0, len(ids))
	taskMap := make(map[int64]*Task, len(ids))
	for _, id := range ids {
		task := existing[id]
		task.Labels = []*Label{}
		tasks = append(tasks, &task)
		taskMap[id] = &task
		if changed[id] {
			if err := updateTaskLastUpdated(s, &task); err != nil {
				return nil, err
			}
			if err := updateProjectLastUpdated(s, &Project{ID: task.ProjectID}); err != nil {
				return nil, err
			}
			events.DispatchOnCommit(s, &TaskUpdatedEvent{Task: &task, Doer: doerFromAuth(s, a)})
		}
	}
	return tasks, addMoreInfoToTasks(s, taskMap, a, nil, nil)
}
