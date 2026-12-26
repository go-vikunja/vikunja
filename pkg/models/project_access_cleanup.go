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

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// AccessLossCleanup's zero value deletes webhooks and keeps link shares.
type AccessLossCleanup struct {
	// Kept webhooks move to an acting user with write access; otherwise they are disabled.
	KeepWebhooks     bool
	RevokeLinkShares bool
}

func cleanupAfterProjectAccessLoss(s *xorm.Session, doer web.Auth, userID int64, projectIDs []int64, cleanup AccessLossCleanup) error {
	return cleanupAfterProjectAccessLossForUsers(s, doer, []int64{userID}, projectIDs, cleanup)
}

func cleanupAfterProjectAccessLossForUsers(s *xorm.Session, doer web.Auth, userIDs []int64, projectIDs []int64, cleanup AccessLossCleanup) error {
	if len(userIDs) == 0 || len(projectIDs) == 0 {
		return nil
	}

	descendantIDs := []int64{}
	err := s.Table("project_ancestors").
		Cols("project_id").
		In("ancestor_id", projectIDs).
		Find(&descendantIDs)
	if err != nil {
		return err
	}

	// Deleted projects have no ancestor rows but may still hold the user's data.
	candidates := slices.Concat(projectIDs, descendantIDs)
	slices.Sort(candidates)
	candidates = slices.Compact(candidates)

	// Unscoped: trashed projects keep their access until they are purged.
	existing := map[int64]*Project{}
	if err := s.Unscoped().In("id", candidates).Find(&existing); err != nil {
		return err
	}

	deletedIDs := make([]int64, 0, len(candidates))
	for _, id := range candidates {
		if _, has := existing[id]; !has {
			deletedIDs = append(deletedIDs, id)
		}
	}

	err = cleanupProjectAccessLoss(s, doer, userIDs, existing, deletedIDs, nil, cleanup, false)
	if err != nil {
		return err
	}
	return dispatchProjectAccessChanged(s, userIDs, projectIDs)
}

func cleanupProjectAccessLoss(s *xorm.Session, doer web.Auth, userIDs []int64, existing map[int64]*Project, deletedIDs []int64, before projectPermissions, cleanup AccessLossCleanup, askBeforeAccessLoss bool) error {
	// Affected counts and revoked link shares are other users' data a link share can't access.
	if _, isLinkShare := doer.(*LinkSharing); isLinkShare {
		cleanup = AccessLossCleanup{}
		askBeforeAccessLoss = false
	}

	doerID := int64(0)
	if u, isUser := doer.(*user.User); isUser {
		doerID = u.ID
	}
	accessUserIDs := userIDs
	if cleanup.KeepWebhooks && doerID != 0 {
		accessUserIDs = slices.Concat(userIDs, []int64{doerID})
	}
	access, err := getProjectPermissionsForUsers(s, accessUserIDs, existing)
	if err != nil {
		return err
	}
	lostByUser := lostProjectAccess(userIDs, existing, before, access)

	if askBeforeAccessLoss {
		if err := checkAccessLossNeedsConfirmation(s, lostByUser); err != nil {
			return err
		}
	}

	for _, userID := range userIDs {
		userCleanup := cleanup
		if userID == doerID {
			userCleanup.KeepWebhooks = false
		}
		if err := deleteLostUserData(s, userID, lostByUser[userID], deletedIDs, userCleanup); err != nil {
			return err
		}
	}

	if !cleanup.KeepWebhooks {
		return nil
	}
	for userID, lost := range lostByUser {
		if userID == doerID {
			continue
		}
		if err := retainLostUserWebhooks(s, userID, doerID, lost, access[doerID]); err != nil {
			return err
		}
	}
	return nil
}

func lostProjectAccess(userIDs []int64, existing map[int64]*Project, before, after projectPermissions) map[int64][]int64 {
	lostByUser := make(map[int64][]int64, len(userIDs))
	for _, userID := range userIDs {
		for id := range existing {
			_, canRead := after[userID][id]
			_, couldRead := before[userID][id]
			if !canRead && (before == nil || couldRead) {
				lostByUser[userID] = append(lostByUser[userID], id)
			}
		}
	}
	return lostByUser
}

func deleteLostUserData(s *xorm.Session, userID int64, lost, deletedIDs []int64, cleanup AccessLossCleanup) error {
	if err := deleteUserDataInProjects(s, userID, slices.Concat(lost, deletedIDs)); err != nil {
		return err
	}
	// Nothing left to keep in deleted projects.
	if err := deleteUserWebhooksAndLinkShares(s, userID, deletedIDs, AccessLossCleanup{RevokeLinkShares: true}); err != nil {
		return err
	}
	return deleteUserWebhooksAndLinkShares(s, userID, lost, cleanup)
}

func retainLostUserWebhooks(s *xorm.Session, userID, doerID int64, lost []int64, doerAccess map[int64]Permission) error {
	transferIDs := []int64{}
	disableIDs := []int64{}
	for _, projectID := range lost {
		if doerAccess[projectID] >= PermissionWrite {
			transferIDs = append(transferIDs, projectID)
		} else {
			disableIDs = append(disableIDs, projectID)
		}
	}
	if len(transferIDs) > 0 {
		_, err := s.In("project_id", transferIDs).
			And("owner_id = ?", userID).
			Cols("owner_id").
			NoAutoTime().
			Update(&Webhook{OwnerID: doerID})
		if err != nil {
			return err
		}
	}
	if len(disableIDs) == 0 {
		return nil
	}
	_, err := s.In("project_id", disableIDs).
		And("owner_id = ?", userID).
		Cols("is_enabled").
		NoAutoTime().
		Update(&Webhook{IsEnabled: false})
	return err
}

// A user can read the projects present in their map.
type projectPermissions map[int64]map[int64]Permission

func getProjectPermissionsForUsers(s *xorm.Session, userIDs []int64, projects map[int64]*Project) (projectPermissions, error) {
	access := make(projectPermissions, len(userIDs))
	for _, userID := range userIDs {
		access[userID] = make(map[int64]Permission, len(projects))
		if IsInstanceAdmin(s, &user.User{ID: userID}) {
			for id := range projects {
				access[userID][id] = PermissionAdmin
			}
			continue
		}
		pa, err := getProjectAccessIncludingTrash(s, userID)
		if err != nil {
			return nil, err
		}
		for id := range projects {
			if permission, has := pa.permission(id); has {
				access[userID][id] = permission
			}
		}
	}
	return access, nil
}

func checkAccessLossNeedsConfirmation(s *xorm.Session, projectIDsByUser map[int64][]int64) error {
	userIDs := make([]int64, 0, len(projectIDsByUser))
	projectIDs := []int64{}
	for userID, ids := range projectIDsByUser {
		if len(ids) == 0 {
			continue
		}
		userIDs = append(userIDs, userID)
		projectIDs = append(projectIDs, ids...)
	}
	if len(userIDs) == 0 {
		return nil
	}
	slices.Sort(projectIDs)
	projectIDs = slices.Compact(projectIDs)

	webhooks := []*Webhook{}
	err := s.Cols("owner_id", "project_id").
		In("project_id", projectIDs).
		In("owner_id", userIDs).
		Find(&webhooks)
	if err != nil {
		return err
	}
	linkShares := []*LinkSharing{}
	err = s.Cols("shared_by_id", "project_id").
		In("project_id", projectIDs).
		In("shared_by_id", userIDs).
		Find(&linkShares)
	if err != nil {
		return err
	}

	affected := &ErrAccessLossNeedsConfirmation{}
	for _, w := range webhooks {
		if slices.Contains(projectIDsByUser[w.OwnerID], w.ProjectID) {
			affected.Webhooks++
		}
	}
	for _, share := range linkShares {
		if slices.Contains(projectIDsByUser[share.SharedByID], share.ProjectID) {
			affected.LinkShares++
		}
	}
	if affected.Webhooks > 0 || affected.LinkShares > 0 {
		return affected
	}
	return nil
}

type projectMoveAccess struct {
	userIDs  []int64
	projects map[int64]*Project
	access   projectPermissions
}

func projectAccessBeforeMove(s *xorm.Session, projectID int64) (*projectMoveAccess, error) {
	subtreeIDs := builder.Select("project_id").From("project_ancestors").Where(builder.Eq{"ancestor_id": projectID})
	inSubtree := builder.Or(builder.Eq{"project_id": projectID}, builder.In("project_id", subtreeIDs))
	taskIDs := builder.Select("id").From("tasks").Where(inSubtree)

	webhookOwnerIDs := []int64{}
	err := s.Table("webhooks").Cols("owner_id").Where(inSubtree).Find(&webhookOwnerIDs)
	if err != nil {
		return nil, err
	}

	linkShareCreatorIDs := []int64{}
	// DeleteUser keeps link shares, and a missing sharer would count as losing access.
	err = s.Table("link_shares").
		Cols("shared_by_id").
		Where(inSubtree).
		And(builder.In("shared_by_id", builder.Select("id").From("users"))).
		Find(&linkShareCreatorIDs)
	if err != nil {
		return nil, err
	}

	subscriberIDs := []int64{}
	err = s.Table("subscriptions").
		Cols("user_id").
		Where(builder.Or(
			builder.Eq{"entity_type": SubscriptionEntityProject}.And(
				builder.Or(builder.Eq{"entity_id": projectID}, builder.In("entity_id", subtreeIDs)),
			),
			builder.Eq{"entity_type": SubscriptionEntityTask}.And(builder.In("entity_id", taskIDs)),
		)).
		Find(&subscriberIDs)
	if err != nil {
		return nil, err
	}

	assigneeIDs := []int64{}
	err = s.Table("task_assignees").Cols("user_id").Where(builder.In("task_id", taskIDs)).Find(&assigneeIDs)
	if err != nil {
		return nil, err
	}

	userIDs := slices.Concat(webhookOwnerIDs, linkShareCreatorIDs, subscriberIDs, assigneeIDs)
	slices.Sort(userIDs)
	userIDs = slices.Compact(userIDs)

	projectIDs := []int64{projectID}
	descendants := []int64{}
	if err := s.Table("project_ancestors").Cols("project_id").Where("ancestor_id = ?", projectID).Find(&descendants); err != nil {
		return nil, err
	}
	// Unscoped: trashed projects keep their access until they are purged.
	projects := map[int64]*Project{}
	if err := s.Unscoped().In("id", append(projectIDs, descendants...)).Find(&projects); err != nil {
		return nil, err
	}
	access, err := getProjectPermissionsForUsers(s, userIDs, projects)
	if err != nil {
		return nil, err
	}
	return &projectMoveAccess{
		userIDs:  userIDs,
		projects: projects,
		access:   access,
	}, nil
}

func moveProjectWithAccessCleanup(s *xorm.Session, doer web.Auth, project *Project) error {
	before, err := projectAccessBeforeMove(s, project.ID)
	if err != nil {
		return err
	}
	previousReaders, err := getProjectReaders(s, project.ID)
	if err != nil {
		return err
	}

	err = moveProjectAncestors(s, project.ID, project.parentID())
	if err != nil {
		return err
	}

	err = cleanupProjectAccessLoss(s, doer, before.userIDs, before.projects, nil, before.access, project.AccessLossCleanup, project.AskBeforeAccessLoss)
	if err != nil {
		return err
	}

	readers, err := getProjectReaders(s, project.ID)
	if err != nil {
		return err
	}
	for userID, projectIDs := range previousReaders {
		readers[userID] = sortedUniqueIDs(readers[userID], projectIDs)
	}
	readers.dispatchAccessChanged(s)
	return nil
}

// Keep in sync with ProjectAccessCleanupList.vue.
func deleteUserDataInProjects(s *xorm.Session, userID int64, projectIDs []int64) error {
	if len(projectIDs) == 0 {
		return nil
	}

	// Subquery, not an id list: one bind param per task can exceed the DB limit.
	taskIDs := builder.Select("id").From("tasks").Where(builder.In("project_id", projectIDs))

	_, err := s.Where(builder.In("task_id", taskIDs)).
		And("user_id = ?", userID).
		Delete(&TaskAssginee{})
	if err != nil {
		return err
	}

	_, err = s.Where(builder.In("entity_id", taskIDs)).
		And("entity_type = ? AND user_id = ?", SubscriptionEntityTask, userID).
		Delete(&Subscription{})
	if err != nil {
		return err
	}

	_, err = s.In("entity_id", projectIDs).
		And("entity_type = ? AND user_id = ?", SubscriptionEntityProject, userID).
		Delete(&Subscription{})
	return err
}

func deleteUserWebhooksAndLinkShares(s *xorm.Session, userID int64, projectIDs []int64, cleanup AccessLossCleanup) error {
	if len(projectIDs) == 0 {
		return nil
	}

	if !cleanup.KeepWebhooks {
		_, err := s.In("project_id", projectIDs).
			And("owner_id = ?", userID).
			Delete(&Webhook{})
		if err != nil {
			return err
		}
	}

	if cleanup.RevokeLinkShares {
		_, err := s.In("project_id", projectIDs).
			And("shared_by_id = ?", userID).
			Delete(&LinkSharing{})
		if err != nil {
			return err
		}
	}
	return nil
}

func teamProjectIDs(s *xorm.Session, teamIDs ...int64) (projectIDs []int64, err error) {
	err = s.Table("team_projects").
		Cols("project_id").
		In("team_id", teamIDs).
		Find(&projectIDs)
	return
}

func teamMemberIDs(s *xorm.Session, teamID int64) (userIDs []int64, err error) {
	err = s.Table("team_members").
		Cols("user_id").
		Where("team_id = ?", teamID).
		Find(&userIDs)
	return
}
