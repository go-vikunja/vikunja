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

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
	"xorm.io/builder"
	"xorm.io/xorm"
)

// SearchUsersForProject performs the per-project user search shared by both API
// versions: it checks the caller can read the project, then lists the users
// with access to it. canRead is false (with no error) when the caller lacks
// read access, so each handler can map that to its own forbidden response.
func SearchUsersForProject(s *xorm.Session, project *Project, a web.Auth, currentUser *user.User, search string) (users []*user.User, canRead bool, err error) {
	canRead, _, err = project.CanRead(s, a)
	if err != nil {
		return nil, false, err
	}
	if !canRead {
		return nil, false, nil
	}
	users, err = ListUsersFromProject(s, project, currentUser, search)
	if err != nil {
		return nil, true, err
	}
	return users, true, nil
}

// ProjectUIDs hold all kinds of user IDs from accounts who have access to a project
type ProjectUIDs struct {
	ProjectUserID     int64 `xorm:"ulID"`
	TeamProjectUserID int64 `xorm:"tlUID"`
	// Carries the source team so filtering joined rows preserves direct shares.
	TeamProjectTeamID int64 `xorm:"tlTID"`
}

// getUserIDsWithProjectAccess returns the ids of all users who can access the project
// through ownership (of the project or any parent), a direct share or a team share.
func getUserIDsWithProjectAccess(s *xorm.Session, projectID int64) (uids []int64, err error) {
	return getUserIDsWithProjectAccessFiltered(s, projectID, nil)
}

func getUserIDsWithProjectAccessFiltered(s *xorm.Session, projectID int64, teamFilter func(teamIDs []int64) ([]int64, error)) (uids []int64, err error) {
	userids := []*ProjectUIDs{}

	currentProject, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		return nil, err
	}

	ownerIDs := []int64{}
	visited := map[int64]bool{}

	for !visited[currentProject.ID] {
		visited[currentProject.ID] = true

		currentUserIDs := []*ProjectUIDs{}
		err = s.
			Select(`ul.user_id as ulID,
			tm2.user_id as tlUID,
			tl.team_id as tlTID`).
			Table("projects").
			Alias("l").
			// User stuff
			Join("LEFT", []string{"users_projects", "ul"}, "ul.project_id = l.id").
			// Team stuff
			Join("LEFT", []string{"team_projects", "tl"}, "l.id = tl.project_id").
			Join("LEFT", []string{"team_members", "tm2"}, "tm2.team_id = tl.team_id").
			// The actual condition
			Where(
				builder.Or(
					builder.Or(builder.Eq{"ul.permission": PermissionRead}),
					builder.Or(builder.Eq{"tl.permission": PermissionRead}),

					builder.Or(builder.Eq{"ul.permission": PermissionWrite}),
					builder.Or(builder.Eq{"tl.permission": PermissionWrite}),

					builder.Or(builder.Eq{"ul.permission": PermissionAdmin}),
					builder.Or(builder.Eq{"tl.permission": PermissionAdmin}),
				),
				builder.Eq{"l.id": currentProject.ID},
			).
			Find(&currentUserIDs)
		if err != nil {
			return nil, err
		}
		userids = append(userids, currentUserIDs...)
		ownerIDs = append(ownerIDs, currentProject.OwnerID)

		if currentProject.parentID() == 0 {
			break
		}

		parent, err := GetProjectSimpleByID(s, currentProject.parentID())
		if err != nil && !IsErrProjectDoesNotExist(err) {
			return nil, err
		}
		if err != nil && IsErrProjectDoesNotExist(err) {
			break
		}

		currentProject = parent
	}

	// Unmatched LEFT JOIN rows scan as id 0.
	uidmap := make(map[int64]bool)
	addUID := func(id int64) {
		if id > 0 {
			uidmap[id] = true
		}
	}
	for _, id := range ownerIDs {
		addUID(id)
	}
	readableTeams, err := readableTeamIDs(userids, teamFilter)
	if err != nil {
		return nil, err
	}
	for _, u := range userids {
		addUID(u.ProjectUserID)
		if teamFilter == nil || readableTeams[u.TeamProjectTeamID] {
			addUID(u.TeamProjectUserID)
		}
	}

	uids = make([]int64, 0, len(uidmap))
	for id := range uidmap {
		uids = append(uids, id)
	}
	return uids, nil
}

func readableTeamIDs(userids []*ProjectUIDs, teamFilter func(teamIDs []int64) ([]int64, error)) (map[int64]bool, error) {
	readableTeams := make(map[int64]bool)
	if teamFilter == nil {
		return readableTeams, nil
	}
	teamIDSet := make(map[int64]bool)
	for _, u := range userids {
		if u.TeamProjectTeamID > 0 {
			teamIDSet[u.TeamProjectTeamID] = true
		}
	}
	if len(teamIDSet) == 0 {
		return readableTeams, nil
	}
	readable, err := teamFilter(slices.Collect(maps.Keys(teamIDSet)))
	if err != nil {
		return nil, err
	}
	for _, id := range readable {
		readableTeams[id] = true
	}
	return readableTeams, nil
}

func getProjectAccessForTasks(s *xorm.Session, tasks []*Task) (accessByProject map[int64]map[int64]bool, userIDs []int64, err error) {
	accessByProject = map[int64]map[int64]bool{}
	seen := map[int64]bool{}
	for _, task := range tasks {
		if _, done := accessByProject[task.ProjectID]; done {
			continue
		}
		access := map[int64]bool{}
		accessByProject[task.ProjectID] = access
		uids, err := getUserIDsWithProjectAccess(s, task.ProjectID)
		if err != nil {
			if IsErrProjectDoesNotExist(err) {
				continue
			}
			return nil, nil, err
		}
		for _, uid := range uids {
			access[uid] = true
			if !seen[uid] {
				seen[uid] = true
				userIDs = append(userIDs, uid)
			}
		}
	}
	return accessByProject, userIDs, nil
}

// VisibleProjectUserIDs returns the users with access to the project that a can see.
func VisibleProjectUserIDs(s *xorm.Session, projectID int64, a web.Auth) ([]int64, error) {
	isAdmin, err := (&Project{ID: projectID}).IsAdmin(s, a)
	if err != nil {
		return nil, err
	}
	if isAdmin {
		return getUserIDsWithProjectAccess(s, projectID)
	}
	var visible []builder.Cond
	if _, isShare := a.(*LinkSharing); !isShare {
		visible = append(visible, builder.In("id", builder.Select("team_id").From("team_members").Where(builder.Eq{"user_id": a.GetID()})))
	}
	if config.ServiceEnablePublicTeams.GetBool() {
		visible = append(visible, builder.Eq{"is_public": true})
	}
	return getUserIDsWithProjectAccessFiltered(s, projectID, func(teamIDs []int64) ([]int64, error) {
		if len(visible) == 0 {
			return nil, nil
		}
		var readable []int64
		err := s.Table("teams").Cols("id").Where(builder.And(builder.In("id", teamIDs), builder.Or(visible...))).Find(&readable)
		return readable, err
	})
}

// ListUsersFromProject returns a list with all users who have access to a project, regardless of the method which gave them access
func ListUsersFromProject(s *xorm.Session, l *Project, currentUser *user.User, search string) (users []*user.User, err error) {
	uids, err := VisibleProjectUserIDs(s, l.ID, currentUser)
	if err != nil {
		return nil, err
	}

	users, err = user.ListUsers(s, search, currentUser, &user.ProjectUserOpts{
		AdditionalCond:              builder.In("id", uids),
		ReturnAllIfNoSearchProvided: true,
		MatchFuzzily:                true,
	})
	return
}
