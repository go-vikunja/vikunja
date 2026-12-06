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
	"code.vikunja.io/api/pkg/web"
	"xorm.io/xorm"
)

// CanRead checks if the user can read the references of the task
func (r *TaskReference) CanRead(s *xorm.Session, a web.Auth) (bool, int, error) {
	t := &Task{ID: r.TaskID}
	return t.CanRead(s, a)
}

// CanUpdate checks if the user can upsert a reference on the task
func (r *TaskReference) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	t := &Task{ID: r.TaskID}
	return t.CanWrite(s, a)
}

// CanDelete checks if the user can delete a reference of the task
func (r *TaskReference) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	t := &Task{ID: r.TaskID}
	return t.CanWrite(s, a)
}

// CanCreate shadows the embedded web.Permissions method: Update is the only
// write path. An unshadowed promoted method breaks Huma's $schema wrapper (go#15924).
func (r *TaskReference) CanCreate(_ *xorm.Session, _ web.Auth) (bool, error) {
	return false, nil
}
