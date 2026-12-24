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
	"code.vikunja.io/api/pkg/license"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// Includes the projects themselves.
func liveSubtreesCond(projectIDs []int64) builder.Cond {
	return builder.And(
		builder.IsNull{"deleted_at"},
		builder.In("id", builder.Select("project_id").
			From("project_ancestors").
			Where(builder.In("ancestor_id", projectIDs))),
	)
}

// Covers the live sub-projects too. Call it while the projects are live: before trashing, after restoring.
func dispatchProjectAccessChanged(s *xorm.Session, userIDs, projectIDs []int64) error {
	if len(userIDs) == 0 || len(projectIDs) == 0 {
		return nil
	}

	affectedIDs := []int64{}
	err := s.Table("projects").
		Where(liveSubtreesCond(projectIDs)).
		Cols("id").
		OrderBy("id").
		Find(&affectedIDs)
	if err != nil || len(affectedIDs) == 0 {
		return err
	}

	events.DispatchOnCommit(s, &ProjectAccessChangedEvent{
		UserIDs:    slices.Compact(slices.Sorted(slices.Values(userIDs))),
		ProjectIDs: affectedIDs,
	})
	return nil
}

func dispatchTeamProjectAccessChanged(s *xorm.Session, userID int64, teamIDs ...int64) error {
	if len(teamIDs) == 0 {
		return nil
	}
	projectIDs, err := teamProjectIDs(s, teamIDs...)
	if err != nil {
		return err
	}
	return dispatchProjectAccessChanged(s, []int64{userID}, projectIDs)
}

// Everyone who can read at least one of the projects or their live sub-projects, except through instance admin rights.
func projectReaderIDs(s *xorm.Session, projectIDs ...int64) ([]int64, error) {
	grantingIDs := builder.Select("ancestor_id").
		From("project_ancestors").
		Where(builder.In("project_id", builder.Select("id").
			From("projects").
			Where(liveSubtreesCond(projectIDs))))

	ownerIDs := []int64{}
	err := s.Table("projects").
		Where(builder.In("id", grantingIDs)).
		Distinct("owner_id").
		Find(&ownerIDs)
	if err != nil {
		return nil, err
	}

	sharedWithIDs := []int64{}
	err = s.Table("users_projects").
		Where(builder.In("project_id", grantingIDs)).
		Distinct("user_id").
		Find(&sharedWithIDs)
	if err != nil {
		return nil, err
	}

	memberIDs := []int64{}
	err = s.Table("team_members").
		Where(builder.In("team_id", builder.Select("team_id").
			From("team_projects").
			Where(builder.In("project_id", grantingIDs)))).
		Distinct("user_id").
		Find(&memberIDs)
	if err != nil {
		return nil, err
	}

	readerIDs := slices.Concat(ownerIDs, sharedWithIDs, memberIDs)
	slices.Sort(readerIDs)
	return slices.Compact(readerIDs), nil
}

func dispatchProjectTrashChanged(s *xorm.Session, projectID int64) error {
	userIDs, err := projectReaderIDs(s, projectID)
	if err != nil {
		return err
	}

	// Not even instance admins can read a trashed project.
	if license.IsFeatureEnabled(license.FeatureAdminPanel) {
		adminIDs := []int64{}
		err = s.Table("users").
			Where(builder.Eq{"is_admin": true}).
			Cols("id").
			Find(&adminIDs)
		if err != nil {
			return err
		}
		userIDs = append(userIDs, adminIDs...)
	}

	return dispatchProjectAccessChanged(s, userIDs, []int64{projectID})
}
