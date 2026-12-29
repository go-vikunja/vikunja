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
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/utils"

	"xorm.io/xorm"
)

func SyncExternalTeamsForUser(s *xorm.Session, u *user.User, teams []*Team, issuer, teamNameSuffix string) (err error) {

	if len(teams) == 0 {
		return removeUserFromAllTeamsForThisIssuer(s, u, issuer)
	}

	// Find old teams for user through LDAP
	oldLdapTeams, err := findAllExternalTeamIDsForUser(s, u.ID, issuer)
	if err != nil {
		return
	}

	// Assign or create teams for the user
	externalTeamIDs, err := assignOrCreateUserToTeams(s, u, teams, issuer, teamNameSuffix)
	if err != nil {
		return
	}

	// Remove user from teams they're no longer a member of
	teamIDsToLeave := utils.NotIn(oldLdapTeams, externalTeamIDs)
	err = removeUserFromTeamsByIDs(s, u, teamIDsToLeave)

	return
}

// GetTeamByExternalIDAndIssuer returns a team matching the given external_id
// For oidc team creation oidcID and Name need to be set
func GetTeamByExternalIDAndIssuer(s *xorm.Session, oidcID string, issuer string) (*Team, error) {
	team := &Team{}
	has, err := s.
		Table("teams").
		Where("external_id = ? AND issuer = ?", oidcID, issuer).
		Get(team)
	if !has || err != nil {
		return nil, ErrExternalTeamDoesNotExist{issuer, oidcID}
	}
	return team, nil
}

func findAllExternalTeamIDsForUser(s *xorm.Session, userID int64, issuer string) (ts []int64, err error) {
	err = s.
		Table("team_members").
		Where("team_members.user_id = ?", userID).
		Join("INNER", "teams", "teams.id = team_members.team_id").
		Where("teams.issuer = ? AND teams.external_id != ? AND teams.external_id IS NOT NULL", issuer, "").
		Cols("teams.id").
		Find(&ts)
	return
}

func assignOrCreateUserToTeams(s *xorm.Session, u *user.User, teamData []*Team, issuer, teamNameSuffix string) (syncedTeamIDs []int64, err error) {
	if len(teamData) == 0 {
		return
	}

	teams, err := getOrCreateTeamsByIssuer(s, teamData, u, issuer, teamNameSuffix)
	if err != nil {
		return nil, err
	}

	for _, team := range teams {
		syncedTeamIDs = append(syncedTeamIDs, team.ID)
	}

	memberOf := []int64{}
	err = s.
		Table("team_members").
		Where("user_id = ?", u.ID).
		In("team_id", syncedTeamIDs).
		Cols("team_id").
		Find(&memberOf)
	if err != nil {
		return nil, err
	}

	joinedTeamIDs := []int64{}
	for _, team := range teams {
		if slices.Contains(memberOf, team.ID) {
			continue
		}
		_, err = s.Insert(&TeamMember{TeamID: team.ID, UserID: u.ID})
		if err != nil {
			return nil, err
		}
		events.DispatchOnCommit(s, &TeamMemberAddedEvent{Team: team, Member: u, Doer: u})
		joinedTeamIDs = append(joinedTeamIDs, team.ID)
	}

	err = dispatchTeamProjectAccessChanged(s, u.ID, joinedTeamIDs...)
	return syncedTeamIDs, err
}

func removeUserFromTeamsByIDs(s *xorm.Session, u *user.User, teamIDs []int64) (err error) {
	if len(teamIDs) < 1 {
		return nil
	}

	log.Debugf("Removing team_member with user_id %v from team_ids %v", u.ID, teamIDs)
	return removeUserFromTeams(s, u, teamIDs)
}

func removeUserFromAllTeamsForThisIssuer(s *xorm.Session, u *user.User, issuer string) (err error) {
	teamIDs := []int64{}
	err = s.
		Table("teams").
		Join("INNER", "team_members", "team_members.team_id = teams.id").
		Where("teams.issuer = ? AND team_members.user_id = ?", issuer, u.ID).
		Cols("teams.id").
		Find(&teamIDs)
	if err != nil {
		return
	}

	return removeUserFromTeams(s, u, teamIDs)
}

func removeUserFromTeams(s *xorm.Session, u *user.User, teamIDs []int64) error {
	if len(teamIDs) == 0 {
		return nil
	}

	_, err := s.
		In("team_id", teamIDs).
		And("user_id = ?", u.ID).
		Delete(&TeamMember{})
	if err != nil {
		return err
	}

	projectIDs, err := teamProjectIDs(s, teamIDs...)
	if err != nil {
		return err
	}
	return cleanupAfterProjectAccessLoss(s, nil, u.ID, projectIDs, AccessLossCleanup{KeepWebhooks: true})
}

// getOrCreateTeamsByIssuer returns a deduplicated slice of teams for the external provider data,
// creating the ones that don't exist yet.
func getOrCreateTeamsByIssuer(s *xorm.Session, teamData []*Team, u *user.User, issuer, teamNameSuffix string) (teams []*Team, err error) {
	externalIDs := make([]string, 0, len(teamData))
	for _, externalTeam := range teamData {
		externalIDs = append(externalIDs, externalTeam.ExternalID)
	}

	existing := []*Team{}
	err = s.
		Where("issuer = ?", issuer).
		In("external_id", externalIDs).
		Find(&existing)
	if err != nil {
		return nil, err
	}
	byExternalID := make(map[string]*Team, len(existing))
	for _, t := range existing {
		byExternalID[t.ExternalID] = t
	}

	teams = []*Team{}
	seen := make(map[int64]bool, len(teamData))
	for _, externalTeam := range teamData {
		t, has := byExternalID[externalTeam.ExternalID]
		if !has {
			log.Debugf("Team with external ID %s and name %s for issuer %s does not exist. Creating team...", externalTeam.ExternalID, externalTeam.Name, issuer)
			t, err = createExternalTeam(s, externalTeam, u, issuer, teamNameSuffix)
			if err != nil {
				return nil, err
			}
			byExternalID[externalTeam.ExternalID] = t
		}

		if seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		teams = append(teams, t)

		name := getExternalTeamName(externalTeam.Name, teamNameSuffix)
		if !has || (t.Name == name && t.Description == externalTeam.Description) {
			continue
		}

		t.Name = name
		t.Description = externalTeam.Description
		_, err = s.ID(t.ID).Cols("name", "description").Update(t)
		if err != nil {
			return nil, err
		}
	}

	return teams, nil
}

func createExternalTeam(s *xorm.Session, teamData *Team, u *user.User, issuer, teamNameSuffix string) (team *Team, err error) {
	team = &Team{
		Name:        getExternalTeamName(teamData.Name, teamNameSuffix),
		Description: teamData.Description,
		ExternalID:  teamData.ExternalID,
		Issuer:      issuer,
	}
	err = team.CreateNewTeam(s, u, false)
	return team, err
}

func getExternalTeamName(name, suffix string) string {
	return name + " (" + suffix + ")"
}

// MigrateExternalTeamIDs leaves teams whose new id is already taken alone.
func MigrateExternalTeamIDs(s *xorm.Session, issuer string, newIDsByOldID map[string]string) error {
	if len(newIDsByOldID) == 0 {
		return nil
	}

	oldIDs := make([]string, 0, len(newIDsByOldID))
	for oldID := range newIDsByOldID {
		oldIDs = append(oldIDs, oldID)
	}

	teams := []*Team{}
	err := s.
		Where("issuer = ?", issuer).
		In("external_id", oldIDs).
		Find(&teams)
	if err != nil || len(teams) == 0 {
		return err
	}

	newIDs := make([]string, 0, len(teams))
	for _, t := range teams {
		newIDs = append(newIDs, newIDsByOldID[t.ExternalID])
	}

	takenIDs := []string{}
	err = s.
		Table("teams").
		Where("issuer = ?", issuer).
		In("external_id", newIDs).
		Cols("external_id").
		Find(&takenIDs)
	if err != nil {
		return err
	}
	taken := make(map[string]bool, len(takenIDs))
	for _, id := range takenIDs {
		taken[id] = true
	}

	for _, t := range teams {
		newID := newIDsByOldID[t.ExternalID]
		if taken[newID] {
			continue
		}

		log.Debugf("Migrating external id of team %d from %s to %s", t.ID, t.ExternalID, newID)
		_, err = s.
			Where("id = ?", t.ID).
			Cols("external_id").
			Update(&Team{ExternalID: newID})
		if err != nil {
			return err
		}
		taken[newID] = true
	}

	return nil
}
