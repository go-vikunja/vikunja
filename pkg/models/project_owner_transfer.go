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
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"

	"xorm.io/xorm"
)

// TransferProjectOwnership hands a project to a user it is already shared
// with directly. The old owner keeps admin access through a share. Callers
// must have checked Project.CanTransferOwnership.
func TransferProjectOwnership(s *xorm.Session, doer *user.User, projectID, newOwnerID int64) (*Project, error) {
	if IsPseudoProjectID(projectID) {
		return nil, ErrInvalidData{Message: "pseudo projects cannot be transferred"}
	}

	p, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		return nil, err
	}
	if err := p.CheckIsArchived(s); err != nil {
		return nil, err
	}

	oldOwnerID := p.OwnerID
	if newOwnerID == oldOwnerID {
		return nil, ErrInvalidData{Message: "the project already belongs to this user"}
	}

	isDefault, err := p.isDefaultProject(s)
	if err != nil {
		return nil, err
	}
	if isDefault {
		return nil, &ErrCannotTransferDefaultProject{ProjectID: p.ID}
	}

	// Team membership or inherited access is not enough: the share row is
	// what keeps the new owner's access explicit and the old owner's replaceable.
	deleted, err := s.Where("project_id = ? AND user_id = ?", p.ID, newOwnerID).Delete(&ProjectUser{})
	if err != nil {
		return nil, err
	}
	if deleted == 0 {
		return nil, &ErrOwnerTransferTargetNotShared{ProjectID: p.ID, UserID: newOwnerID}
	}

	newOwner, err := getAssignableProjectOwner(s, newOwnerID)
	if err != nil {
		return nil, err
	}
	if newOwner.IsBot() {
		return nil, ErrInvalidData{Message: "bot users cannot own projects"}
	}
	if newOwner.Status != user.StatusActive {
		return nil, ErrInvalidData{Message: "new owner is not an active user"}
	}

	if err := setProjectOwner(s, p, newOwner); err != nil {
		return nil, err
	}
	db.Forget(s, projectMemoKey(p.ID))

	if _, err := s.Where("project_id = ? AND user_id = ?", p.ID, oldOwnerID).Delete(&ProjectUser{}); err != nil {
		return nil, err
	}
	if _, err := s.Insert(&ProjectUser{ProjectID: p.ID, UserID: oldOwnerID, Permission: PermissionAdmin}); err != nil {
		return nil, err
	}

	events.DispatchOnCommit(s, &ProjectOwnerTransferredEvent{
		Project:    p,
		Doer:       doer,
		OldOwnerID: oldOwnerID,
		NewOwnerID: newOwnerID,
	})
	return p, nil
}

// getAssignableProjectOwner refuses owners scheduled for deletion because DeleteUser cascades to their projects.
func getAssignableProjectOwner(s *xorm.Session, userID int64) (*user.User, error) {
	u, err := user.GetUserByID(s, userID)
	if err != nil {
		return nil, err
	}
	if !u.DeletionScheduledAt.IsZero() {
		return nil, ErrInvalidData{Message: "new owner is scheduled for deletion"}
	}
	return u, nil
}

func setProjectOwner(s *xorm.Session, p *Project, newOwner *user.User) error {
	p.OwnerID = newOwner.ID
	if _, err := s.ID(p.ID).Cols("owner_id").Update(p); err != nil {
		return err
	}
	p.Owner = newOwner
	return nil
}
