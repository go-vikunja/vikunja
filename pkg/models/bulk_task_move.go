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

import "slices"

// BulkTaskBucketMove moves all tasks of a bulk update into one bucket.
type BulkTaskBucketMove struct {
	BucketID    int64 `json:"bucket_id" doc:"The bucket to move the tasks into. It must be in a kanban view with manual buckets, whose project the user can write to. Every task must be listed in that view."`
	AfterTaskID int64 `json:"after_task_id,omitempty" doc:"The task of that bucket the moved tasks are placed after. It cannot be one of the moved tasks. Omit it or send 0 to place them at the top."`
}

func (bt *BulkTaskUpdate) validateBucketMove() error {
	if len(bt.Fields) > 0 || !bt.LabelChanges.empty() {
		return ErrInvalidData{Message: "A bucket move cannot be combined with fields or label changes."}
	}
	if after := bt.BucketMove.AfterTaskID; after != 0 && slices.Contains(bt.TaskIDs, after) {
		return ErrInvalidData{Message: "Tasks cannot be moved after one of the moved tasks."}
	}
	return nil
}
