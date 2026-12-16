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

// CanCreate checks if the user can share a saved filter with another user
func (fu *SavedFilterUser) CanCreate(s *xorm.Session, a web.Auth) (bool, error) {
	return fu.canDoSavedFilterUser(s, a)
}

// CanDelete checks if the user can stop sharing a saved filter with a user
func (fu *SavedFilterUser) CanDelete(s *xorm.Session, a web.Auth) (bool, error) {
	return fu.canDoSavedFilterUser(s, a)
}

// CanRead checks if the user can list the users a saved filter is shared with
func (fu *SavedFilterUser) CanRead(s *xorm.Session, a web.Auth) (bool, int, error) {
	can, err := fu.canDoSavedFilterUser(s, a)
	return can, int(PermissionAdmin), err
}

// Only the owner of a filter decides who it is shared with.
func (fu *SavedFilterUser) canDoSavedFilterUser(s *xorm.Session, a web.Auth) (bool, error) {
	sf := &SavedFilter{ID: fu.FilterID}
	return sf.CanUpdate(s, a)
}
