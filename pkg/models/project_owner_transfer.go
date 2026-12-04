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
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/xorm"
)

type ProjectOwnerTransfer struct {
	ProjectID int64 `json:"-"`
	OwnerID   int64 `json:"owner_id" required:"true" minimum:"1" doc:"The numeric ID of the user who should become the project's owner. The user must already have a direct user share on the project."`

	Project *Project `json:"project" readOnly:"true" doc:"The project with its new owner, populated by the server in the response."`

	web.Permissions `json:"-"`
	web.CRUDable    `json:"-"`
}

// CanUpdate allows only the current owner, never an admin share, link share or instance admin.
func (pt *ProjectOwnerTransfer) CanUpdate(s *xorm.Session, a web.Auth) (bool, error) {
	if IsPseudoProjectID(pt.ProjectID) {
		return false, nil
	}
	if _, isShare := a.(*LinkSharing); isShare {
		return false, nil
	}

	p, err := GetProjectSimpleByID(s, pt.ProjectID)
	if err != nil {
		return false, err
	}
	pt.Project = p
	return p.OwnerID == a.GetID(), nil
}

func (pt *ProjectOwnerTransfer) Update(s *xorm.Session, a web.Auth) error {
	doer, err := user.GetFromAuth(a)
	if err != nil {
		return err
	}

	p := pt.Project
	if p.IsArchived {
		return ErrProjectIsArchived{ProjectID: p.ID}
	}

	oldOwnerID := p.OwnerID
	if pt.OwnerID == oldOwnerID {
		return ErrInvalidData{Message: "the project already belongs to this user"}
	}

	isDefault, err := p.isDefaultProject(s)
	if err != nil {
		return err
	}
	if isDefault {
		return &ErrCannotTransferDefaultProject{ProjectID: p.ID}
	}

	// Team or inherited access does not count, only a direct share.
	deleted, err := s.Where("project_id = ? AND user_id = ?", p.ID, pt.OwnerID).Delete(&ProjectUser{})
	if err != nil {
		return err
	}
	if deleted == 0 {
		return &ErrOwnerTransferTargetNotShared{
			ProjectID: p.ID,
			UserID:    pt.OwnerID,
		}
	}

	newOwner, err := getAssignableProjectOwner(s, pt.OwnerID)
	if err != nil {
		return err
	}
	if newOwner.IsBot() {
		return ErrInvalidData{Message: "bot users cannot own projects"}
	}
	if newOwner.Status != user.StatusActive {
		return ErrInvalidData{Message: "new owner is not an active user"}
	}

	if err := setProjectOwner(s, p, newOwner); err != nil {
		return err
	}

	if _, err := s.Where("project_id = ? AND user_id = ?", p.ID, oldOwnerID).Delete(&ProjectUser{}); err != nil {
		return err
	}
	if _, err := s.Insert(&ProjectUser{
		ProjectID:  p.ID,
		UserID:     oldOwnerID,
		Permission: PermissionAdmin,
	}); err != nil {
		return err
	}

	events.DispatchOnCommit(s, &ProjectOwnerTransferredEvent{
		Project:    p,
		Doer:       doer,
		OldOwnerID: oldOwnerID,
		NewOwnerID: pt.OwnerID,
	})
	return nil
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
