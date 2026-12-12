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

// CanRead checks if a user has the permission to read a saved filter: its owner as admin,
// a user it is shared with read only.
func (sf *SavedFilter) CanRead(s *xorm.Session, auth web.Auth) (bool, int, error) {
	sff, err := getSavedFilterForAuth(s, sf.ID, auth)
	if err != nil {
		return false, 0, err
	}

	permission := PermissionAdmin
	if sff.OwnerID != auth.GetID() {
		shared, err := isSavedFilterSharedWithUser(s, sff.ID, auth.GetID())
		if err != nil || !shared {
			return false, 0, err
		}
		permission = PermissionRead
	}

	*sf = *sff
	return true, int(permission), nil
}

// CanDelete checks if a user has the permission to delete a saved filter
func (sf *SavedFilter) CanDelete(s *xorm.Session, auth web.Auth) (bool, error) {
	return sf.canDoFilter(s, auth)
}

// CanUpdate checks if a user has the permission to update a saved filter
func (sf *SavedFilter) CanUpdate(s *xorm.Session, auth web.Auth) (bool, error) {
	// A normal check would replace the passed struct which in our case would override the values we want to update.
	sff := &SavedFilter{ID: sf.ID}
	return sff.canDoFilter(s, auth)
}

// CanCreate checks if a user has the permission to update a saved filter
func (sf *SavedFilter) CanCreate(_ *xorm.Session, auth web.Auth) (bool, error) {
	if _, is := auth.(*LinkSharing); is {
		return false, nil
	}

	return true, nil
}

// Helper function to check the permissions to change a saved filter, which only its owner has.
func (sf *SavedFilter) canDoFilter(s *xorm.Session, auth web.Auth) (can bool, err error) {
	sff, err := getSavedFilterForAuth(s, sf.ID, auth)
	if err != nil {
		return false, err
	}

	if sff.OwnerID != auth.GetID() {
		return false, nil
	}

	*sf = *sff

	return true, nil
}

func getSavedFilterForAuth(s *xorm.Session, filterID int64, auth web.Auth) (*SavedFilter, error) {
	// Link shares can't view or modify saved filters, therefore we can error out right away.
	// This also keeps a link share id from matching a user id in the checks after it.
	if share, is := auth.(*LinkSharing); is {
		return nil, ErrSavedFilterNotAvailableForLinkShare{LinkShareID: share.ID, SavedFilterID: filterID}
	}

	return GetSavedFilterSimpleByID(s, filterID)
}

func isSavedFilterSharedWithUser(s *xorm.Session, filterID, userID int64) (bool, error) {
	return s.
		Where("filter_id = ? AND user_id = ?", filterID, userID).
		Exist(&SavedFilterUser{})
}
