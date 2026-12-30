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
// The conditions on team_projects limit which team shares count.
func getUserIDsWithProjectAccess(s *xorm.Session, projectID int64, teamConds ...builder.Cond) (uids []int64, err error) {
	if _, err := GetProjectSimpleByID(s, projectID); err != nil {
		return nil, err
	}

	chain, err := GetAllParentProjects(s, projectID)
	if err != nil {
		return nil, err
	}
	projectIDs := make([]int64, 0, len(chain))
	ownerIDs := make([]int64, 0, len(chain))
	for id, project := range chain {
		projectIDs = append(projectIDs, id)
		ownerIDs = append(ownerIDs, project.OwnerID)
	}

	shareUserIDs := []int64{}
	err = s.
		Table("users_projects").
		Cols("user_id").
		In("project_id", projectIDs).
		And("permission BETWEEN ? AND ?", PermissionRead, PermissionAdmin).
		Find(&shareUserIDs)
	if err != nil {
		return nil, err
	}

	teamUserIDs := []int64{}
	err = s.
		Table("team_projects").
		Join("INNER", "team_members", "team_members.team_id = team_projects.team_id").
		Cols("team_members.user_id").
		In("team_projects.project_id", projectIDs).
		And("team_projects.permission BETWEEN ? AND ?", PermissionRead, PermissionAdmin).
		And(builder.And(teamConds...)).
		Find(&teamUserIDs)
	if err != nil {
		return nil, err
	}

	uids = slices.Concat(ownerIDs, shareUserIDs, teamUserIDs)
	slices.Sort(uids)
	uids = slices.Compact(uids)
	return slices.DeleteFunc(uids, func(id int64) bool { return id < 1 }), nil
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

	// Link shares have a negative id, so they are in no team.
	readable := builder.In("id", builder.Select("team_id").From("team_members").Where(builder.Eq{"user_id": a.GetID()}))
	if config.ServiceEnablePublicTeams.GetBool() {
		readable = builder.Or(readable, builder.Eq{"is_public": true})
	}
	return getUserIDsWithProjectAccess(s, projectID, builder.In("team_projects.team_id", builder.Select("id").From("teams").Where(readable)))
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
