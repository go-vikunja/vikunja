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
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// SavedFilterUser shares a saved filter read only with a user. The user sees the filter with its
// views and the owner's kanban buckets, but only the tasks of projects they can read themselves.
type SavedFilterUser struct {
	ID       int64  `xorm:"bigint autoincr not null unique pk" json:"id" readOnly:"true" doc:"The unique, numeric id of this saved filter <-> user relation."`
	Username string `xorm:"-" json:"username" doc:"The username of the user to share the filter with."`
	FilterID int64  `xorm:"bigint not null unique(filter_user)" json:"-"`
	UserID   int64  `xorm:"bigint not null index unique(filter_user)" json:"-"`

	Created time.Time `xorm:"created not null" json:"created" readOnly:"true" doc:"A timestamp when this relation was created. You cannot change this value."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

// TableName is the table name for SavedFilterUser
func (*SavedFilterUser) TableName() string {
	return "saved_filter_users"
}

// Create shares a saved filter with a user
func (fu *SavedFilterUser) Create(s *xorm.Session, _ web.Auth) (err error) {
	sf, err := GetSavedFilterSimpleByID(s, fu.FilterID)
	if err != nil {
		return err
	}

	u, err := user.GetUserByUsername(s, fu.Username)
	if err != nil {
		return err
	}
	fu.UserID = u.ID

	shared, err := isSavedFilterSharedWithUser(s, fu.FilterID, fu.UserID)
	if err != nil {
		return err
	}
	if shared || sf.OwnerID == fu.UserID {
		return ErrSavedFilterAlreadySharedWithUser{SavedFilterID: fu.FilterID, UserID: fu.UserID}
	}

	fu.ID = 0
	_, err = s.Insert(fu)
	return err
}

// Delete stops sharing a saved filter with a user
func (fu *SavedFilterUser) Delete(s *xorm.Session, _ web.Auth) (err error) {
	u, err := user.GetUserByUsername(s, fu.Username)
	if err != nil && !user.IsErrUserStatusError(err) {
		return err
	}
	fu.UserID = u.ID

	deleted, err := s.
		Where("filter_id = ? AND user_id = ?", fu.FilterID, fu.UserID).
		Delete(&SavedFilterUser{})
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrSavedFilterNotSharedWithUser{SavedFilterID: fu.FilterID, UserID: fu.UserID}
	}
	return nil
}

// ReadAll returns the users a saved filter is shared with
func (fu *SavedFilterUser) ReadAll(s *xorm.Session, a web.Auth, search string, page int, perPage int) (result interface{}, resultCount int, numberOfTotalItems int64, err error) {
	// The generic handler does not check permissions for lists.
	can, _, err := fu.CanRead(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if !can {
		return nil, 0, 0, ErrGenericForbidden{}
	}

	cond := builder.And(
		builder.Eq{"saved_filter_users.filter_id": fu.FilterID},
		db.ILIKE("users.username", search),
	)

	limit, start := getLimitFromPageIndex(page, perPage)
	users := []*user.User{}
	query := s.
		Join("INNER", "saved_filter_users", "saved_filter_users.user_id = users.id").
		Where(cond).
		OrderBy("users.id ASC")
	if limit > 0 {
		query = query.Limit(limit, start)
	}
	if err = query.Find(&users); err != nil {
		return nil, 0, 0, err
	}

	for _, u := range users {
		u.Email = ""
	}

	numberOfTotalItems, err = s.
		Join("INNER", "saved_filter_users", "saved_filter_users.user_id = users.id").
		Where(cond).
		Count(&user.User{})
	return users, len(users), numberOfTotalItems, err
}
