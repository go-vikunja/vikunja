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

package webtests

import (
	"fmt"
	"net/http"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// GHSA-hjx8-qv73-f7cm
func TestProjectUserRemovalDeletesWebhooks(t *testing.T) {
	for api, wantStatus := range map[string]int{
		"v1": http.StatusOK,
		"v2": http.StatusNoContent,
	} {
		t.Run(api, func(t *testing.T) {
			e, err := setupTestEnv()
			require.NoError(t, err)

			// user1 has write access to project 10, owned by user6.
			s := db.NewSession()
			defer s.Close()
			w := &models.Webhook{
				TargetURL:   "https://example.com/removed-user",
				Events:      []string{"task.updated"},
				ProjectID:   10,
				CreatedByID: 1,
				OwnerID:     1,
				IsEnabled:   true,
			}
			_, err = s.Insert(w)
			require.NoError(t, err)
			require.NoError(t, s.Commit())

			rec := apiTokenReq(e, http.MethodDelete, "/api/"+api+"/projects/10/users/user1", userJWT(t, 6), "")
			assert.Equal(t, wantStatus, rec.Code, rec.Body.String())
			db.AssertMissing(t, "webhooks", map[string]interface{}{"id": w.ID})
			db.AssertExists(t, "webhooks", map[string]interface{}{"id": 3}, false)
		})
	}
}

type accessLossV2Fixture struct {
	webhook   *models.Webhook
	linkShare *models.LinkSharing
}

// user1 has write access to project 10, owned by user6.
func insertUser1DataInProject10(t *testing.T) *accessLossV2Fixture {
	t.Helper()
	s := db.NewSession()
	defer s.Close()
	f := &accessLossV2Fixture{
		webhook: &models.Webhook{
			TargetURL:   "https://example.com/removed-user",
			Events:      []string{"task.updated"},
			ProjectID:   10,
			CreatedByID: 1,
			OwnerID:     1,
			IsEnabled:   true,
		},
		linkShare: &models.LinkSharing{
			Hash:        "access-loss-v2",
			ProjectID:   10,
			SharingType: models.SharingTypeWithoutPassword,
			SharedByID:  1,
		},
	}
	_, err := s.Insert(f.webhook)
	require.NoError(t, err)
	_, err = s.Insert(f.linkShare)
	require.NoError(t, err)
	require.NoError(t, s.Commit())
	return f
}

func TestProjectUserRemovalCleanupOptions(t *testing.T) {
	t.Run("defaults delete webhooks and keep link shares", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		f := insertUser1DataInProject10(t)

		rec := apiTokenReq(e, http.MethodDelete, "/api/v2/projects/10/users/user1", userJWT(t, 6), "")
		assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
		db.AssertMissing(t, "webhooks", map[string]interface{}{"id": f.webhook.ID})
		db.AssertExists(t, "link_shares", map[string]interface{}{"id": f.linkShare.ID}, false)
	})
	t.Run("non-owner admin receives kept webhooks and revokes link shares", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		f := insertUser1DataInProject10(t)

		s := db.NewSession()
		defer s.Close()
		_, err = s.Insert(&models.ProjectUser{
			ProjectID:  10,
			UserID:     3,
			Permission: models.PermissionAdmin,
		})
		require.NoError(t, err)
		require.NoError(t, s.Commit())

		rec := apiTokenReq(e, http.MethodDelete, "/api/v2/projects/10/users/user1?delete_webhooks=false&revoke_link_shares=true", userJWT(t, 3), "")
		assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
		db.AssertExists(t, "webhooks", map[string]interface{}{
			"id":            f.webhook.ID,
			"owner_id":      3,
			"created_by_id": 1,
			"target_url":    f.webhook.TargetURL,
		}, false)
		db.AssertMissing(t, "link_shares", map[string]interface{}{"id": f.linkShare.ID})
	})
}

func TestTeamAccessRemovalCleanupOptions(t *testing.T) {
	setup := func(t *testing.T) (*accessLossV2Fixture, *models.Team) {
		t.Helper()
		f := insertUser1DataInProject10(t)
		s := db.NewSession()
		defer s.Close()
		team := &models.Team{
			Name:        "access loss v2",
			CreatedByID: 6,
		}
		_, err := s.Insert(team)
		require.NoError(t, err)
		_, err = s.Insert(&models.TeamMember{
			TeamID: team.ID,
			UserID: 6,
			Admin:  true,
		})
		require.NoError(t, err)
		_, err = s.Insert(&models.TeamMember{
			TeamID: team.ID,
			UserID: 1,
		})
		require.NoError(t, err)
		_, err = s.Insert(&models.TeamProject{
			TeamID:     team.ID,
			ProjectID:  10,
			Permission: models.PermissionWrite,
		})
		require.NoError(t, err)
		_, err = s.Where("project_id = 10 AND user_id = 1").Delete(&models.ProjectUser{})
		require.NoError(t, err)
		require.NoError(t, s.Commit())
		return f, team
	}

	for name, path := range map[string]func(team *models.Team) string{
		"remove member":     func(team *models.Team) string { return fmt.Sprintf("/api/v2/teams/%d/members/user1", team.ID) },
		"remove team share": func(team *models.Team) string { return fmt.Sprintf("/api/v2/projects/10/teams/%d", team.ID) },
		"delete team":       func(team *models.Team) string { return fmt.Sprintf("/api/v2/teams/%d", team.ID) },
	} {
		t.Run(name, func(t *testing.T) {
			e, err := setupTestEnv()
			require.NoError(t, err)
			f, team := setup(t)

			rec := apiTokenReq(e, http.MethodDelete, path(team)+"?delete_webhooks=false&revoke_link_shares=true", userJWT(t, 6), "")
			assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
			db.AssertExists(t, "webhooks", map[string]interface{}{
				"id":            f.webhook.ID,
				"owner_id":      6,
				"created_by_id": 1,
			}, false)
			db.AssertMissing(t, "link_shares", map[string]interface{}{"id": f.linkShare.ID})
		})
	}

	t.Run("a member leaving cannot keep their webhooks", func(t *testing.T) {
		e, err := setupTestEnv()
		require.NoError(t, err)
		f, team := setup(t)

		path := fmt.Sprintf("/api/v2/teams/%d/members/user1?delete_webhooks=false", team.ID)
		rec := apiTokenReq(e, http.MethodDelete, path, userJWT(t, 1), "")
		assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
		db.AssertMissing(t, "webhooks", map[string]interface{}{"id": f.webhook.ID})
	})
}
