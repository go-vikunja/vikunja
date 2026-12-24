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

func liveSubtreeIDs(s *xorm.Session, projectIDs []int64) ([]int64, error) {
	ids := []int64{}
	err := s.Table("projects").
		Where(liveSubtreesCond(projectIDs)).
		Cols("id").
		OrderBy("id").
		Find(&ids)
	return ids, err
}

// Only for users who gain or lose access to every given project, and with it to the live sub-projects.
func dispatchProjectAccessChanged(s *xorm.Session, userIDs, projectIDs []int64) error {
	if len(userIDs) == 0 || len(projectIDs) == 0 {
		return nil
	}

	affectedIDs, err := liveSubtreeIDs(s, projectIDs)
	if err != nil || len(affectedIDs) == 0 {
		return err
	}

	events.DispatchOnCommit(s, &ProjectAccessChangedEvent{
		Changes: []*ProjectAccessChange{
			{
				UserIDs:    sortedUniqueIDs(userIDs),
				ProjectIDs: affectedIDs,
			},
		},
	})
	return nil
}

func sortedUniqueIDs(ids ...[]int64) []int64 {
	all := slices.Concat(ids...)
	slices.Sort(all)
	return slices.Compact(all)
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

// The sorted ids of the projects each user can read.
type projectReaders map[int64][]int64

func (readers projectReaders) dispatchAccessChanged(s *xorm.Session) {
	changes := []*ProjectAccessChange{}
	for _, userID := range slices.Sorted(maps.Keys(readers)) {
		i := slices.IndexFunc(changes, func(change *ProjectAccessChange) bool {
			return slices.Equal(change.ProjectIDs, readers[userID])
		})
		if i >= 0 {
			changes[i].UserIDs = append(changes[i].UserIDs, userID)
			continue
		}
		changes = append(changes, &ProjectAccessChange{
			UserIDs:    []int64{userID},
			ProjectIDs: readers[userID],
		})
	}
	if len(changes) == 0 {
		return
	}
	events.DispatchOnCommit(s, &ProjectAccessChangedEvent{Changes: changes})
}

type projectGrant struct {
	UserID    int64
	ProjectID int64
}

func grantsOnProjects(s *xorm.Session, projectIDs *builder.Builder) ([]*projectGrant, error) {
	validPermissions := []Permission{
		PermissionRead,
		PermissionWrite,
		PermissionAdmin,
	}

	owners := []*projectGrant{}
	err := s.Table("projects").
		Select("owner_id AS user_id, id AS project_id").
		Where(builder.In("id", projectIDs)).
		Find(&owners)
	if err != nil {
		return nil, err
	}

	userShares := []*projectGrant{}
	err = s.Table("users_projects").
		Cols("user_id", "project_id").
		Where(builder.And(
			builder.In("project_id", projectIDs),
			builder.In("permission", validPermissions),
		)).
		Find(&userShares)
	if err != nil {
		return nil, err
	}

	teamShares := []*projectGrant{}
	err = s.Table("team_projects").
		Join("INNER", "team_members", "team_members.team_id = team_projects.team_id").
		Cols("team_members.user_id", "team_projects.project_id").
		Where(builder.And(
			builder.In("team_projects.project_id", projectIDs),
			builder.In("team_projects.permission", validPermissions),
		)).
		Find(&teamShares)
	if err != nil {
		return nil, err
	}

	return slices.Concat(owners, userShares, teamShares), nil
}

// Covers the live sub-projects of the given projects. Instance admin rights don't count.
func getProjectReaders(s *xorm.Session, projectIDs ...int64) (projectReaders, error) {
	inSubtrees := builder.In("project_id", builder.Select("id").
		From("projects").
		Where(liveSubtreesCond(projectIDs)))

	links := []*ProjectAncestor{}
	err := s.Where(inSubtrees).Find(&links)
	if err != nil {
		return nil, err
	}
	reachableFrom := make(map[int64][]int64)
	for _, link := range links {
		reachableFrom[link.AncestorID] = append(reachableFrom[link.AncestorID], link.ProjectID)
	}

	grants, err := grantsOnProjects(s, builder.Select("ancestor_id").From("project_ancestors").Where(inSubtrees))
	if err != nil {
		return nil, err
	}
	reachable := make(map[int64][][]int64)
	for _, grant := range grants {
		reachable[grant.UserID] = append(reachable[grant.UserID], reachableFrom[grant.ProjectID])
	}

	readers := make(projectReaders, len(reachable))
	for userID, ids := range reachable {
		readers[userID] = sortedUniqueIDs(ids...)
	}
	return readers, nil
}

// Call it while the project is live: before trashing, after restoring.
func dispatchProjectTrashChanged(s *xorm.Session, projectID int64) error {
	readers, err := getProjectReaders(s, projectID)
	if err != nil {
		return err
	}

	// Not even instance admins can read a trashed project.
	if license.IsFeatureEnabled(license.FeatureAdminPanel) {
		if err := addInstanceAdmins(s, readers, projectID); err != nil {
			return err
		}
	}

	readers.dispatchAccessChanged(s)
	return nil
}

func addInstanceAdmins(s *xorm.Session, readers projectReaders, projectID int64) error {
	adminIDs := []int64{}
	err := s.Table("users").
		Where(builder.Eq{"is_admin": true}).
		Cols("id").
		Find(&adminIDs)
	if err != nil {
		return err
	}
	allIDs, err := liveSubtreeIDs(s, []int64{projectID})
	if err != nil {
		return err
	}
	for _, id := range adminIDs {
		readers[id] = allIDs
	}
	return nil
}
