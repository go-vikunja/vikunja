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

	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// Bounds the tasks one SetRelatedTasksByUID call can mint for unknown uids.
const maxRelationPlaceholders = 50

// SetRelatedTasksByUID replaces the relations of each kind in uidsByKind, giving unknown uids placeholder tasks
// so relations synced before their other end link up, and skipping relations it may not store.
func (t *Task) SetRelatedTasksByUID(s *xorm.Session, a web.Auth, uidsByKind map[RelationKind][]string) (changed bool, err error) {
	if len(uidsByKind) == 0 {
		return false, nil
	}

	changed, err = t.removeRelationsNotIn(s, a, uidsByKind)
	if err != nil {
		return false, err
	}

	// Inaccessible and missing uids must stay indistinguishable, so both get a placeholder.
	var allUIDs []string
	for _, uids := range uidsByKind {
		allUIDs = append(allUIDs, uids...)
	}
	related := make(map[string]*Task, len(allUIDs))
	if len(allUIDs) > 0 {
		accessible, err := GetTasksByUIDs(s, allUIDs, a)
		if err != nil {
			return false, err
		}
		for _, task := range accessible {
			related[task.UID] = task
		}
	}

	placeholders := 0
	for kind, uids := range uidsByKind {
		seen := make(map[string]bool, len(uids))
		for _, uid := range uids {
			if seen[uid] {
				continue
			}
			seen[uid] = true

			other, has := related[uid]
			if !has {
				// Dropped, not rejected: the rest of the write still goes through.
				if placeholders >= maxRelationPlaceholders {
					continue
				}
				placeholders++
				other = &Task{
					ProjectID: t.ProjectID,
					Title:     "DUMMY-UID-" + uid,
					UID:       uid,
				}
				if err := other.Create(s, a); err != nil {
					return false, err
				}
				related[uid] = other
			}

			rel := &TaskRelation{
				TaskID:       t.ID,
				OtherTaskID:  other.ID,
				RelationKind: kind,
			}
			can, err := rel.CanCreate(s, a)
			if err != nil {
				return false, err
			}
			if !can {
				continue
			}
			err = rel.Create(s, a)
			switch {
			case err == nil:
				changed = true
			case !IsErrRelationAlreadyExists(err) && !IsErrRelationTasksCannotBeTheSame(err) && !IsErrTaskRelationCycle(err):
				return false, err
			}
		}
	}
	return changed, nil
}

func (t *Task) removeRelationsNotIn(s *xorm.Session, a web.Auth, uidsByKind map[RelationKind][]string) (removed bool, err error) {
	kinds := make([]RelationKind, 0, len(uidsByKind))
	for kind := range uidsByKind {
		kinds = append(kinds, kind)
	}

	existing := []*TaskRelation{}
	err = s.
		Where(builder.Eq{"task_id": t.ID}).
		And(builder.In("relation_kind", kinds)).
		Find(&existing)
	if err != nil || len(existing) == 0 {
		return false, err
	}

	otherIDs := make([]int64, 0, len(existing))
	for _, rel := range existing {
		otherIDs = append(otherIDs, rel.OtherTaskID)
	}
	accessible, err := accessibleProjectIDsCond(s, a, "project_id")
	if err != nil {
		return false, err
	}
	others := []*Task{}
	err = s.
		In("id", otherIDs).
		And(accessible).
		And(taskNotDeletedCond("tasks")).
		Find(&others)
	if err != nil {
		return false, err
	}
	uidOf := make(map[int64]string, len(others))
	for _, other := range others {
		uidOf[other.ID] = other.UID
	}

	for _, rel := range existing {
		uid, readable := uidOf[rel.OtherTaskID]
		if !readable || slices.Contains(uidsByKind[rel.RelationKind], uid) {
			continue
		}
		can, err := rel.CanDelete(s, a)
		if err != nil {
			return false, err
		}
		if !can {
			continue
		}
		if err := rel.Delete(s, a); err != nil {
			return false, err
		}
		removed = true
	}
	return removed, nil
}
