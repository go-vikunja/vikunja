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
	"maps"

	"xorm.io/xorm"
)

// changedTaskFields compares two stored states of a task's own columns and reminders.
func changedTaskFields(before, after *Task) (fields []string) {
	for _, field := range []struct {
		name    string
		changed bool
	}{
		{taskPropertyTitle, before.Title != after.Title},
		{taskPropertyDescription, before.Description != after.Description},
		{taskPropertyDone, before.Done != after.Done},
		{taskPropertyDoneAt, !before.DoneAt.Equal(after.DoneAt)},
		{taskPropertyDueDate, !before.DueDate.Equal(after.DueDate)},
		{taskPropertyStartDate, !before.StartDate.Equal(after.StartDate)},
		{taskPropertyEndDate, !before.EndDate.Equal(after.EndDate)},
		{taskPropertyPriority, before.Priority != after.Priority},
		{taskPropertyHexColor, before.HexColor != after.HexColor},
		{taskPropertyPercentDone, before.PercentDone != after.PercentDone},
		{taskPropertyRepeatAfter, before.RepeatAfter != after.RepeatAfter},
		{"repeat_mode", before.RepeatMode != after.RepeatMode},
		{"cover_image_attachment_id", before.CoverImageAttachmentID != after.CoverImageAttachmentID},
		{taskPropertyProjectID, before.ProjectID != after.ProjectID},
		{taskPropertyIndex, before.Index != after.Index},
		{taskPropertyReminders, !maps.Equal(comparableReminders(before.Reminders), comparableReminders(after.Reminders))},
	} {
		if field.changed {
			fields = append(fields, field.name)
		}
	}
	return fields
}

type comparableReminder struct {
	relativePeriod int64
	relativeTo     ReminderRelation
}

// Keyed by the second, like updateReminders deduplicates them.
func comparableReminders(reminders []*TaskReminder) map[int64]comparableReminder {
	result := make(map[int64]comparableReminder, len(reminders))
	for _, reminder := range reminders {
		result[reminder.Reminder.Unix()] = comparableReminder{
			relativePeriod: reminder.RelativePeriod,
			relativeTo:     reminder.RelativeTo,
		}
	}
	return result
}

// taskPlacement maps view IDs to the task's bucket and position there.
type taskPlacement struct {
	buckets   map[int64]int64
	positions map[int64]float64
}

func getTaskPlacement(s *xorm.Session, taskID int64) (*taskPlacement, error) {
	buckets := []*TaskBucket{}
	if err := s.Where("task_id = ?", taskID).Find(&buckets); err != nil {
		return nil, err
	}
	positions := []*TaskPosition{}
	if err := s.Where("task_id = ?", taskID).Find(&positions); err != nil {
		return nil, err
	}

	placement := &taskPlacement{
		buckets:   make(map[int64]int64, len(buckets)),
		positions: make(map[int64]float64, len(positions)),
	}
	for _, bucket := range buckets {
		placement.buckets[bucket.ProjectViewID] = bucket.BucketID
	}
	for _, position := range positions {
		placement.positions[position.ProjectViewID] = position.Position
	}
	return placement, nil
}

func (before *taskPlacement) changedFields(after *taskPlacement) (fields []string) {
	if !maps.Equal(before.buckets, after.buckets) {
		fields = append(fields, taskPropertyBucketID)
	}
	if !maps.Equal(before.positions, after.positions) {
		fields = append(fields, taskPropertyPosition)
	}
	return fields
}
