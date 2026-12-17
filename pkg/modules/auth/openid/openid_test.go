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

package openid

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/avatar"
	"code.vikunja.io/api/pkg/modules/imageutils"
	"code.vikunja.io/api/pkg/modules/keyvalue"
	"code.vikunja.io/api/pkg/utils"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetOrCreateUser(t *testing.T) {
	t.Run("new user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:             "test@example.com",
			Name:              strings.Repeat("ü", 251),
			PreferredUsername: "someUserWhoDoesNotExistYet",
		}
		provider := &Provider{}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "12345"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		require.Equal(t, strings.Repeat("ü", 250), u.Name)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "users", map[string]interface{}{
			"id":       u.ID,
			"email":    cl.Email,
			"username": "someUserWhoDoesNotExistYet",
		}, false)
	})
	t.Run("new user, no username provided", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:             "test@example.com",
			PreferredUsername: "",
		}
		provider := &Provider{}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "12345"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.NotEmpty(t, u.Username)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "users", map[string]interface{}{
			"id":    u.ID,
			"email": cl.Email,
		}, false)
	})
	t.Run("new user, no email address", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email: "",
		}
		provider := &Provider{}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "12345"}

		_, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.Error(t, err)
	})
	t.Run("existing user, different email address", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email: "other-email-address@some.service.com",
		}
		provider := &Provider{}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "12345"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "users", map[string]interface{}{
			"id":    u.ID,
			"email": cl.Email,
		}, false)
	})
	t.Run("existing user, non existing team", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		team := "new sso team"
		oidcID := "47404"
		cl := &claims{
			Email: "other-email-address@some.service.com",
			VikunjaGroups: []map[string]interface{}{
				{"name": team, "oidcID": oidcID},
			},
		}

		provider := &Provider{Name: "Vikunja Login"}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "12345"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		teamData := getTeamDataFromToken(cl.VikunjaGroups, nil)
		require.NoError(t, err)
		err = models.SyncExternalTeamsForUser(s, u, teamData, "https://some.issuer", provider.Name)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "users", map[string]interface{}{
			"id":    u.ID,
			"email": cl.Email,
		}, false)
		db.AssertExists(t, "teams", map[string]interface{}{
			"name":        team + " (" + provider.Name + ")",
			"external_id": oidcID,
			"is_public":   false,
		}, false)
	})

	t.Run("existing user, non existing team from groups claim", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		group := "new sso group"
		cl := &claims{
			Email: "other-email-address@some.service.com",
			Groups: stringList{
				group,
				"",
			},
		}

		provider := &Provider{Name: "Vikunja Login"}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "12345"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		teamData := getTeamDataFromGroupsClaim(cl.Groups)
		require.Len(t, teamData, 1, "empty group names must be skipped")
		err = models.SyncExternalTeamsForUser(s, u, teamData, "https://some.issuer", provider.Name)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "teams", map[string]interface{}{
			"name":        group + " (" + provider.Name + ")",
			"external_id": group,
		}, false)
	})

	t.Run("Update IsPublic flag for existing team", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		team := "testteam15"
		oidcID := "15"
		cl := &claims{
			Email: "other-email-address@some.service.com",
			VikunjaGroups: []map[string]interface{}{
				{"name": team, "oidcID": oidcID, "isPublic": true},
			},
		}

		provider := &Provider{Name: "Vikunja Login"}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "12345"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		teamData := getTeamDataFromToken(cl.VikunjaGroups, nil)
		err = models.SyncExternalTeamsForUser(s, u, teamData, "https://some.issuer", provider.Name)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "teams", map[string]interface{}{
			"name":        team + " (" + provider.Name + ")",
			"external_id": oidcID,
			"is_public":   true,
		}, false)
	})

	t.Run("existing user, assign to existing team", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		team := "testteam14"
		oidcID := "14"
		cl := &claims{
			Email: "other-email-address@some.service.com",
			VikunjaGroups: []map[string]interface{}{
				{"name": team, "oidcID": oidcID},
			},
		}

		u := &user.User{ID: 10}
		teamData := getTeamDataFromToken(cl.VikunjaGroups, nil)
		err := models.SyncExternalTeamsForUser(s, u, teamData, "https://some.issuer", "Vikunja Login")
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertExists(t, "team_members", map[string]interface{}{
			"user_id": u.ID,
		}, false)
	})
	t.Run("existing user, remove from existing team", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:         "other-email-address@some.service.com",
			VikunjaGroups: []map[string]interface{}{},
		}

		u := &user.User{ID: 10}
		teamData := getTeamDataFromToken(cl.VikunjaGroups, nil)
		err := models.SyncExternalTeamsForUser(s, u, teamData, "https://some.issuer", "Vikunja Login")
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		db.AssertMissing(t, "team_members", map[string]interface{}{
			"team_id": 14,
			"user_id": u.ID,
		})
		db.AssertMissing(t, "team_members", map[string]interface{}{
			"team_id": 15,
			"user_id": u.ID,
		})
		// This team is not external and should not be touched
		db.AssertExists(t, "team_members", map[string]interface{}{
			"team_id": 13,
			"user_id": u.ID,
		}, false)
	})
	t.Run("ProviderFallback: Match to existing local user on username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{}
		provider := &Provider{
			UsernameFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "user11"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.Equal(t, idToken.Subject, u.Username, "subject match username")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")
	})
	t.Run("ProviderFallback: Match to existing local user on preferred_username when sub differs", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			PreferredUsername: "user11",
		}
		provider := &Provider{
			UsernameFallback: true,
		}
		// PocketID-style: the subject is an opaque UUID that does not match any local username.
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "c0ffee00-dead-beef-cafe-000000000011"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		assert.Equal(t, "user11", u.Username, "should link to the local user matching preferred_username")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")

		// No duplicate user must be created for the opaque subject.
		db.AssertMissing(t, "users", map[string]interface{}{
			"subject": idToken.Subject,
		})
	})
	t.Run("ProviderFallback: reject bot matched by preferred_username", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		logged := captureWarnings(t)

		cl := &claims{
			Email:             "bot@example.com",
			PreferredUsername: "bot-owner-a-assistant",
		}
		provider := &Provider{
			UsernameFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "c0ffee00-dead-beef-cafe-000000000023"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		assert.True(t, user.IsErrAccountIsBot(err))
		assert.Nil(t, u)
		assert.NotContains(t, logged(), fallbackWarningMarker)
	})
	t.Run("ProviderFallback: Falls back to sub when preferred_username is empty", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			PreferredUsername: "",
		}
		provider := &Provider{
			UsernameFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "user11"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.Equal(t, idToken.Subject, u.Username, "subject should match username")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")
	})
	t.Run("ProviderFallback: Match to existing local user on email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usersBefore, err := s.Count(&user.User{})
		require.NoError(t, err)

		cl := &claims{
			Email:         "user11@example.com",
			EmailVerified: true,
		}
		provider := &Provider{
			EmailFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "user11"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.Equal(t, cl.Email, u.Email, "email should match")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")

		// The email-only fallback must link the existing user, not create a duplicate.
		usersAfter, err := s.Count(&user.User{})
		require.NoError(t, err)
		assert.Equal(t, usersBefore, usersAfter, "no new user should have been created")
	})
	t.Run("ProviderFallback: unverified email does not link to an existing local user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// GHSA-xv7q-fvmc-jx96: an attacker asserting a victim's email without
		// email_verified must not be linked to the victim's local account.
		cl := &claims{
			Email:             "user11@example.com",
			EmailVerified:     false,
			PreferredUsername: "attackerUser",
		}
		provider := &Provider{
			EmailFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "attacker-subject"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		assert.NotEqual(t, 11, int(u.ID), "must not link to user 11 via an unverified email")
		assert.Equal(t, "https://some.issuer", u.Issuer, "a new separate account should have been created")
		assert.Equal(t, "attacker-subject", u.Subject)
	})
	t.Run("ProviderFallback: verified email links to existing local user despite unknown subject", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:         "user11@example.com",
			EmailVerified: true,
		}
		provider := &Provider{
			EmailFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "attacker-subject"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")
	})
	t.Run("ProviderFallback: empty email claim does not link to an arbitrary local user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usersBefore, err := s.Count(&user.User{})
		require.NoError(t, err)

		// EmailFallback on, no username fallback, and the IdP sent no email claim. The
		// email-only search must not degenerate to an issuer-only lookup matching an
		// arbitrary local user. With no email there is nothing safe to match on, so the
		// flow falls through to user creation (which then errors because an email is
		// required) rather than silently linking an existing local account.
		cl := &claims{
			Email:             "",
			PreferredUsername: "brandNewOidcUser",
		}
		provider := &Provider{
			EmailFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "opaque-subject-no-email"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		// Must not have linked an existing local user.
		require.Error(t, err, "an empty email must not silently link an existing local user")
		assert.Nil(t, u, "no existing local user should be returned for an empty email claim")

		usersAfter, err := s.Count(&user.User{})
		require.NoError(t, err)
		assert.Equal(t, usersBefore, usersAfter, "no user should have been linked or created from an empty email claim")
	})
	t.Run("ProviderFallback: Match to existing local user  on username and email", func(t *testing.T) {

		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:         "user11@example.com",
			EmailVerified: true,
		}
		provider := &Provider{
			UsernameFallback: true,
			EmailFallback:    true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "user11"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.Equal(t, cl.Email, u.Email, "email should match")
		assert.Equal(t, idToken.Subject, u.Username, "subject match username")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")
	})
	t.Run("ProviderFallback: both enabled, username mismatch still links on verified email", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usersBefore, err := s.Count(&user.User{})
		require.NoError(t, err)

		cl := &claims{
			Email:             "user11@example.com",
			EmailVerified:     true,
			PreferredUsername: "someone-else",
		}
		provider := &Provider{
			UsernameFallback: true,
			EmailFallback:    true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "c0ffee00-dead-beef-cafe-000000000011"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.Equal(t, 11, int(u.ID), "user id 11 expected")
		assert.Equal(t, user.IssuerLocal, u.Issuer, "User should be a local one")

		usersAfter, err := s.Count(&user.User{})
		require.NoError(t, err)
		assert.Equal(t, usersBefore, usersAfter, "no new user should have been created")
	})
	t.Run("ProviderFallback: both enabled, username mismatch and unverified email creates a new user", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:             "user11@example.com",
			EmailVerified:     false,
			PreferredUsername: "attackerUser",
		}
		provider := &Provider{
			UsernameFallback: true,
			EmailFallback:    true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "attacker-subject"}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		err = s.Commit()
		require.NoError(t, err)

		assert.NotEqual(t, 11, int(u.ID), "must not link to user 11 via an unverified email")
		assert.Equal(t, "https://some.issuer", u.Issuer, "a new separate account should have been created")
	})
	t.Run("LinkedIdentity: takes precedence over the fallback", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:             "user11@example.com",
			EmailVerified:     true,
			PreferredUsername: "user11",
		}
		provider := &Provider{
			EmailFallback:    true,
			UsernameFallback: true,
		}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "linked-user1"}

		u, linked, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		assert.True(t, linked)
		assert.Equal(t, int64(1), u.ID)
	})
	t.Run("LinkedIdentity: only matches its own issuer", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		cl := &claims{
			Email:             "linked-elsewhere@example.com",
			PreferredUsername: "linkedElsewhere",
		}
		idToken := &oidc.IDToken{Issuer: "https://unrelated.issuer", Subject: "linked-user1"}

		u, linked, err := getOrCreateUser(s, cl, &Provider{}, idToken)
		require.NoError(t, err)
		assert.False(t, linked)
		assert.NotEqual(t, int64(1), u.ID)
		assert.Equal(t, "https://unrelated.issuer", u.Issuer)
	})
	t.Run("LinkedIdentity: bot user is refused", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		usersBefore, err := s.Count(&user.User{})
		require.NoError(t, err)

		cl := &claims{
			Email:             "idp-bot@example.com",
			EmailVerified:     true,
			PreferredUsername: "idpBot",
		}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "linked-bot"}

		u, linked, err := getOrCreateUser(s, cl, &Provider{}, idToken)
		require.Error(t, err)
		var botErr *user.ErrAccountIsBot
		require.ErrorAs(t, err, &botErr)
		assert.Equal(t, int64(23), botErr.UserID)
		assert.False(t, linked)
		assert.Nil(t, u)
		usersAfter, err := s.Count(&user.User{})
		require.NoError(t, err)
		assert.Equal(t, usersBefore, usersAfter, "no new user should have been created")
	})
	t.Run("LinkedIdentity: identity of a deleted user fails instead of creating an account", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		_, err := s.Insert(&user.Identity{
			UserID:  9999,
			Issuer:  "https://some.service.com",
			Subject: "linked-orphan",
		})
		require.NoError(t, err)
		usersBefore, err := s.Count(&user.User{})
		require.NoError(t, err)

		cl := &claims{
			Email:             "idp-orphan@example.com",
			EmailVerified:     true,
			PreferredUsername: "idpOrphan",
		}
		idToken := &oidc.IDToken{Issuer: "https://some.service.com", Subject: "linked-orphan"}

		u, linked, err := getOrCreateUser(s, cl, &Provider{}, idToken)
		require.Error(t, err)
		assert.True(t, user.IsErrUserDoesNotExist(err))
		assert.False(t, linked)
		assert.Nil(t, u)
		usersAfter, err := s.Count(&user.User{})
		require.NoError(t, err)
		assert.Equal(t, usersBefore, usersAfter, "no new user should have been created")
	})
}

func captureWarnings(t *testing.T) func() string {
	t.Helper()
	dir := t.TempDir()
	log.ConfigureStandardLogger(true, "file", dir, "WARNING", "text")
	t.Cleanup(log.InitLogger)

	return func() string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(dir, "standard.log"))
		require.NoError(t, err)
		return string(content)
	}
}

const fallbackWarningMarker = "via the deprecated emailfallback/usernamefallback option"

func expectedFallbackWarning(userID int) string {
	return fmt.Sprintf(
		`OpenID provider \"test\" matched local user %d %s. `+
			"Both options will be removed in a future release; the user must link the provider from their account settings before then.",
		userID, fallbackWarningMarker,
	)
}

func TestFallbackLogsDeprecationWarning(t *testing.T) {
	t.Run("username fallback match", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		logged := captureWarnings(t)

		provider := &Provider{
			Key:              "test",
			UsernameFallback: true,
		}
		idToken := &oidc.IDToken{
			Issuer:  "https://some.issuer",
			Subject: "user11",
		}

		u, _, err := getOrCreateUser(s, &claims{}, provider, idToken)
		require.NoError(t, err)
		require.Equal(t, int64(11), u.ID)

		out := logged()
		assert.Contains(t, out, "level=WARN")
		assert.Contains(t, out, expectedFallbackWarning(11))
		assert.Equal(t, 1, strings.Count(out, fallbackWarningMarker))
	})
	t.Run("email fallback match", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		logged := captureWarnings(t)

		cl := &claims{
			Email:         "user11@example.com",
			EmailVerified: true,
		}
		provider := &Provider{
			Key:           "test",
			EmailFallback: true,
		}
		idToken := &oidc.IDToken{
			Issuer:  "https://some.issuer",
			Subject: "unknown-subject",
		}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		require.Equal(t, int64(11), u.ID)

		out := logged()
		assert.Contains(t, out, "level=WARN")
		assert.Contains(t, out, expectedFallbackWarning(11))
		assert.Equal(t, 1, strings.Count(out, fallbackWarningMarker))
	})
	t.Run("miss then hit", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		logged := captureWarnings(t)

		cl := &claims{
			Email:             "user11@example.com",
			EmailVerified:     true,
			PreferredUsername: "nobody",
		}
		provider := &Provider{
			Key:              "test",
			UsernameFallback: true,
			EmailFallback:    true,
		}
		idToken := &oidc.IDToken{
			Issuer:  "https://some.issuer",
			Subject: "nobody-subject",
		}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		require.Equal(t, int64(11), u.ID)

		out := logged()
		assert.Contains(t, out, expectedFallbackWarning(11))
		assert.Equal(t, 1, strings.Count(out, fallbackWarningMarker))
	})
	t.Run("disabled user fallback match", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		logged := captureWarnings(t)

		provider := &Provider{
			Key:              "test",
			UsernameFallback: true,
		}
		idToken := &oidc.IDToken{
			Issuer:  "https://some.issuer",
			Subject: "user17",
		}

		u, _, err := getOrCreateUser(s, &claims{}, provider, idToken)
		require.NoError(t, err)
		require.Equal(t, int64(17), u.ID)

		out := logged()
		assert.Contains(t, out, expectedFallbackWarning(17))
		assert.Equal(t, 1, strings.Count(out, fallbackWarningMarker))
	})
	t.Run("no fallback match", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		logged := captureWarnings(t)

		cl := &claims{
			Email:             "nobody@example.com",
			EmailVerified:     true,
			PreferredUsername: "nobody",
		}
		provider := &Provider{
			Key:              "test",
			UsernameFallback: true,
			EmailFallback:    true,
		}
		idToken := &oidc.IDToken{
			Issuer:  "https://some.issuer",
			Subject: "nobody-subject",
		}

		u, _, err := getOrCreateUser(s, cl, provider, idToken)
		require.NoError(t, err)
		require.Equal(t, "https://some.issuer", u.Issuer)

		assert.NotContains(t, logged(), fallbackWarningMarker)
	})
}

// TestMergeClaims tests the mergeClaims function with different configurations including forceUserInfo
func TestMergeClaims(t *testing.T) {
	t.Run("ForceUserInfo enabled - should use userinfo values", func(t *testing.T) {
		// Setup token claims
		tokenClaims := &claims{
			Email:             "token-email@example.com",
			Name:              "Token Name",
			PreferredUsername: "token_username",
		}

		// Setup userinfo claims
		userinfoClaims := &claims{
			Email:             "userinfo-email@example.com",
			Name:              "UserInfo Name",
			PreferredUsername: "userinfo_username",
		}

		// Test with ForceUserInfo enabled
		err := mergeClaims(tokenClaims, userinfoClaims, true)
		require.NoError(t, err)

		// Verify userinfo data was used
		assert.Equal(t, "userinfo-email@example.com", tokenClaims.Email)
		assert.Equal(t, "UserInfo Name", tokenClaims.Name)
		assert.Equal(t, "userinfo_username", tokenClaims.PreferredUsername)
	})

	t.Run("ForceUserInfo disabled - should use token values if present", func(t *testing.T) {
		// Setup token claims with all values
		tokenClaims := &claims{
			Email:             "token-email@example.com",
			Name:              "Token Name",
			PreferredUsername: "token_username",
		}

		// Setup userinfo claims
		userinfoClaims := &claims{
			Email:             "userinfo-email@example.com",
			Name:              "UserInfo Name",
			PreferredUsername: "userinfo_username",
		}

		// Test with ForceUserInfo disabled
		err := mergeClaims(tokenClaims, userinfoClaims, false)
		require.NoError(t, err)

		// Verify token data was preserved
		assert.Equal(t, "token-email@example.com", tokenClaims.Email)
		assert.Equal(t, "Token Name", tokenClaims.Name)
		assert.Equal(t, "token_username", tokenClaims.PreferredUsername)
	})

	t.Run("Missing values - should use userinfo when token is missing values", func(t *testing.T) {
		// Setup token claims with missing values
		tokenClaims := &claims{
			Email: "token-email@example.com",
			// Missing Name and PreferredUsername
		}

		// Setup userinfo claims
		userinfoClaims := &claims{
			Email:             "userinfo-email@example.com",
			Name:              "UserInfo Name",
			PreferredUsername: "userinfo_username",
		}

		// Test with ForceUserInfo disabled, but missing values in token
		err := mergeClaims(tokenClaims, userinfoClaims, false)
		require.NoError(t, err)

		// Verify token email was kept, but missing fields were filled from userinfo
		assert.Equal(t, "token-email@example.com", tokenClaims.Email)
		assert.Equal(t, "UserInfo Name", tokenClaims.Name)
		assert.Equal(t, "userinfo_username", tokenClaims.PreferredUsername)
	})

	t.Run("Use nickname when preferred_username is missing", func(t *testing.T) {
		// Setup token claims with missing preferred_username
		tokenClaims := &claims{
			Email: "token-email@example.com",
			Name:  "Token Name",
			// Missing PreferredUsername
		}

		// Setup userinfo claims with nickname but no preferred_username
		userinfoClaims := &claims{
			Email:    "userinfo-email@example.com",
			Name:     "UserInfo Name",
			Nickname: "userinfo_nickname",
			// Missing PreferredUsername to test fallback to nickname
		}

		// Test with ForceUserInfo disabled
		err := mergeClaims(tokenClaims, userinfoClaims, false)
		require.NoError(t, err)

		// Verify nickname was used for preferred_username
		assert.Equal(t, "userinfo_nickname", tokenClaims.PreferredUsername)
	})

	t.Run("Use groups from userinfo when the token has none", func(t *testing.T) {
		tokenClaims := &claims{
			Email: "token-email@example.com",
		}
		userinfoClaims := &claims{
			Groups: stringList{"userinfo-group"},
		}

		err := mergeClaims(tokenClaims, userinfoClaims, false)
		require.NoError(t, err)

		assert.Equal(t, stringList{"userinfo-group"}, tokenClaims.Groups)
	})

	t.Run("Error when email is missing", func(t *testing.T) {
		// Setup token claims with missing email
		tokenClaims := &claims{
			// Missing Email
			Name:              "Token Name",
			PreferredUsername: "token_username",
		}

		// Setup userinfo claims also with missing email
		userinfoClaims := &claims{
			// Missing Email
			Name:              "UserInfo Name",
			PreferredUsername: "userinfo_username",
		}

		// Test with ForceUserInfo disabled
		err := mergeClaims(tokenClaims, userinfoClaims, false)

		// Verify error is returned for missing email
		require.Error(t, err)
		var expectedErr *user.ErrNoOpenIDEmailProvided
		assert.ErrorAs(t, err, &expectedErr)
	})
}

func TestEnforceTOTPIfRequired(t *testing.T) {
	// user 10 has TOTP enabled in pkg/db/fixtures/totp.yml with this secret.
	const user10Secret = "JBSWY3DPEHPK3PXP"

	t.Run("user without TOTP - no passcode required", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// user 1 has a totp row but with enabled=false.
		u := &user.User{ID: 1}
		err := enforceTOTPIfRequired(s, u, "")
		require.NoError(t, err)
	})

	t.Run("TOTP enabled - missing passcode returns ErrInvalidTOTPPasscode", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 10}
		err := enforceTOTPIfRequired(s, u, "")
		require.Error(t, err)
		assert.True(t, user.IsErrInvalidTOTPPasscode(err))
	})

	t.Run("TOTP enabled - invalid passcode returns ErrInvalidTOTPPasscode", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u := &user.User{ID: 10}
		err := enforceTOTPIfRequired(s, u, "000000")
		require.Error(t, err)
		assert.True(t, user.IsErrInvalidTOTPPasscode(err))
	})

	t.Run("TOTP enabled - valid passcode succeeds and resets the failed attempts", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		passcode, err := totp.GenerateCode(user10Secret, time.Now())
		require.NoError(t, err)

		u := &user.User{ID: 10}
		require.NoError(t, keyvalue.IncrBy(u.GetFailedTOTPAttemptsKey(), 3))
		err = enforceTOTPIfRequired(s, u, passcode)
		require.NoError(t, err)
		_, exists, err := keyvalue.Get(u.GetFailedTOTPAttemptsKey())
		require.NoError(t, err)
		assert.False(t, exists)
	})
}

func TestResetOpenIDAvatar(t *testing.T) {
	t.Run("resets openid provider to default", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u, err := user.GetUserByID(s, 19)
		require.NoError(t, err)
		assert.Equal(t, "openid", u.AvatarProvider, "precondition: user should have openid avatar provider")

		require.NoError(t, resetOpenIDAvatar(s, u))
		require.NoError(t, s.Commit())

		db.AssertExists(t, "users", map[string]interface{}{
			"id":              19,
			"avatar_provider": "default",
		}, false)
	})

	t.Run("does not reset non-openid provider", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		u, err := user.GetUserByID(s, 1)
		require.NoError(t, err)

		require.NoError(t, resetOpenIDAvatar(s, u))
		require.NoError(t, s.Commit())

		s2 := db.NewSession()
		defer s2.Close()
		updatedUser, err := user.GetUserByID(s2, 1)
		require.NoError(t, err)
		assert.Empty(t, updatedUser.AvatarProvider, "avatar provider should remain empty for non-openid user")
	})
}

func servePicture(t *testing.T) (url string, hits *atomic.Int32) {
	t.Helper()
	config.OutgoingRequestsAllowNonRoutableIPs.Set("true")
	t.Cleanup(func() { config.OutgoingRequestsAllowNonRoutableIPs.Set("false") })

	picture := &bytes.Buffer{}
	require.NoError(t, png.Encode(picture, image.NewNRGBA(image.Rect(0, 0, 8, 4))))
	hits = &atomic.Int32{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(picture.Bytes())
	}))
	t.Cleanup(srv.Close)
	return srv.URL, hits
}

func TestGetOrCreateUserLeavesPictureToTheCaller(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	pictureURL, hits := servePicture(t)

	s := db.NewSession()
	defer s.Close()
	cl := &claims{
		Email:             "picture-later@example.com",
		PreferredUsername: "pictureLaterUser",
		Picture:           pictureURL,
	}
	idToken := &oidc.IDToken{Issuer: "https://some.issuer", Subject: "picture-later"}

	u, _, err := getOrCreateUser(s, cl, &Provider{}, idToken)
	require.NoError(t, err)
	require.NoError(t, s.Commit())

	assert.Equal(t, int32(0), hits.Load())
	s2 := db.NewSession()
	defer s2.Close()
	stored, err := user.GetUserByID(s2, u.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(0), stored.AvatarFileID)
	assert.Equal(t, config.DefaultSettingsAvatarProvider.GetString(), stored.AvatarProvider)
}

func TestSyncUserAvatarFromOpenID(t *testing.T) {
	t.Run("stores the downloaded picture", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		pictureURL, hits := servePicture(t)

		syncUserAvatarFromOpenID(t.Context(), 1, pictureURL)
		avatar.WaitForProviderSyncsForTests()

		assert.Equal(t, int32(1), hits.Load())
		s := db.NewSession()
		defer s.Close()
		stored, err := user.GetUserByID(s, 1)
		require.NoError(t, err)
		assert.Equal(t, "openid", stored.AvatarProvider)
		assert.NotZero(t, stored.AvatarFileID)
	})

	t.Run("busy decoder leaves the avatar unchanged", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		pictureURL, hits := servePicture(t)
		t.Cleanup(imageutils.ExhaustBudgetForTests(10 * time.Millisecond))

		syncUserAvatarFromOpenID(t.Context(), 19, pictureURL)
		avatar.WaitForProviderSyncsForTests()

		assert.Equal(t, int32(1), hits.Load())
		s := db.NewSession()
		defer s.Close()
		stored, err := user.GetUserByID(s, 19)
		require.NoError(t, err)
		assert.Equal(t, "openid", stored.AvatarProvider)
		assert.Equal(t, int64(0), stored.AvatarFileID)
	})
}

func TestEmailVerifiedClaimDecoding(t *testing.T) {
	// Some OIDC providers emit email_verified as a JSON string; both forms must
	// decode without breaking the whole claims parse (GHSA-xv7q-fvmc-jx96).
	cases := map[string]bool{
		`{"email_verified": true}`:    true,
		`{"email_verified": false}`:   false,
		`{"email_verified": "true"}`:  true,
		`{"email_verified": "false"}`: false,
		`{"email_verified": "1"}`:     true,
		`{"email_verified": "0"}`:     false,
		`{}`:                          false,
	}
	for body, want := range cases {
		t.Run(body, func(t *testing.T) {
			var cl claims
			require.NoError(t, json.Unmarshal([]byte(body), &cl))
			assert.Equal(t, want, bool(cl.EmailVerified))
		})
	}
}

func TestGroupsClaimDecoding(t *testing.T) {
	// The groups claim is decoded for every provider, so no shape of it may
	// break the whole claims parse.
	cases := map[string]stringList{
		`{"groups": ["a", "b"]}`: {
			"a",
			"b",
		},
		`{"groups": "a"}`:                {"a"},
		`{"groups": ["a", 1, {"b": 2}]}`: {"a"},
		`{"groups": {"a": "b"}}`:         nil,
		`{"groups": null}`:               nil,
		`{}`:                             nil,
	}
	for body, want := range cases {
		t.Run(body, func(t *testing.T) {
			var cl claims
			require.NoError(t, json.Unmarshal([]byte(body), &cl))
			assert.Equal(t, want, cl.Groups)
		})
	}
}

func TestOIDCRequestsUseConfiguredProxy(t *testing.T) {
	defer CleanupSavedOpenIDProviders()

	server := newMockOIDCServerWithAuthMethods([]string{authMethodPost}, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	})
	defer server.Close()

	var mu sync.Mutex
	var proxiedPaths []string
	forward := &httputil.ReverseProxy{Rewrite: func(*httputil.ProxyRequest) {}}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		proxiedPaths = append(proxiedPaths, r.URL.Path)
		mu.Unlock()
		forward.ServeHTTP(w, r)
	}))
	defer proxy.Close()

	config.OutgoingRequestsProxyURL.Set(proxy.URL)
	previousClient := httpClient
	httpClient = sync.OnceValue(utils.NewUnguardedHTTPClient)
	t.Cleanup(func() {
		config.OutgoingRequestsProxyURL.Set("")
		httpClient = previousClient
	})

	config.AuthOpenIDEnabled.Set(true)
	config.AuthOpenIDProviders.Set(map[string]interface{}{
		"provider1": map[string]interface{}{
			"name":         "Provider One",
			"authurl":      server.URL,
			"clientid":     "client1",
			"clientsecret": "secret1",
		},
	})
	_ = keyvalue.Del("openid_providers")
	_ = keyvalue.Del("openid_provider_provider1")

	_, _, _, _, err := exchangeOidcTokens(context.Background(), &Callback{Code: "code"}, "provider1")
	var detailedErr *models.ErrOpenIDBadRequestWithDetails
	require.ErrorAs(t, err, &detailedErr)

	mu.Lock()
	defer mu.Unlock()
	assert.Contains(t, proxiedPaths, "/.well-known/openid-configuration")
	assert.Contains(t, proxiedPaths, "/token")
}

// go-oidc fetches the JWKS with the client captured by oidc.NewProvider, not the Verify context.
func TestOIDCIDTokenVerificationUsesConfiguredProxy(t *testing.T) {
	idp := newMockIDP(t)

	var mu sync.Mutex
	var proxiedPaths []string
	forward := &httputil.ReverseProxy{Rewrite: func(*httputil.ProxyRequest) {}}
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		proxiedPaths = append(proxiedPaths, r.URL.Path)
		mu.Unlock()
		forward.ServeHTTP(w, r)
	}))
	defer proxy.Close()

	config.OutgoingRequestsProxyURL.Set(proxy.URL)
	previousClient := httpClient
	httpClient = sync.OnceValue(utils.NewUnguardedHTTPClient)
	t.Cleanup(func() {
		config.OutgoingRequestsProxyURL.Set("")
		httpClient = previousClient
	})

	idp.configure(t)

	_, _, idToken, _, err := exchangeOidcTokens(context.Background(), &Callback{Code: "code"}, mockIDPProviderKey)
	require.NoError(t, err)
	assert.Equal(t, "user1", idToken.Subject)

	mu.Lock()
	defer mu.Unlock()
	assert.Contains(t, proxiedPaths, "/jwks")
}

// The memory keyvalue store shallow-copies Provider, so Oauth2Config is shared across requests.
func TestExchangeOidcTokensDoesNotMutateCachedRedirectURL(t *testing.T) {
	defer CleanupSavedOpenIDProviders()

	var receivedRedirectURI string
	server := newMockOIDCServerWithAuthMethods([]string{authMethodPost}, func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		receivedRedirectURI = r.PostForm.Get("redirect_uri")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	})
	defer server.Close()

	config.AuthOpenIDEnabled.Set(true)
	config.AuthOpenIDProviders.Set(map[string]interface{}{
		"provider1": map[string]interface{}{
			"name":         "Provider One",
			"authurl":      server.URL,
			"clientid":     "client1",
			"clientsecret": "secret1",
		},
	})
	_ = keyvalue.Del("openid_providers")
	_ = keyvalue.Del("openid_provider_provider1")

	_, _, _, _, err := exchangeOidcTokens(context.Background(), &Callback{Code: "code", RedirectURL: "https://example.com/callback"}, "provider1")
	require.Error(t, err)
	assert.Equal(t, "https://example.com/callback", receivedRedirectURI)

	cached, err := getCachedProvider("provider1")
	require.NoError(t, err)
	assert.Empty(t, cached.Oauth2Config.RedirectURL)
}

func TestExactOpenIDSubject(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	login := func(sub, username string) *user.User {
		u, _, err := getOrCreateUser(s, &claims{PreferredUsername: username, Email: username + "@example.com"}, &Provider{}, &oidc.IDToken{Issuer: "https://identity.example", Subject: sub})
		require.NoError(t, err)
		return u
	}
	first := login("Alice", "upper")
	second := login("alice", "lower")
	require.NotEqual(t, first.ID, second.ID)
	require.Equal(t, second.ID, login("alice", "lower").ID)
	unchanged, err := user.GetUserWithEmail(s, &user.User{ID: first.ID})
	require.NoError(t, err)
	require.Equal(t, "upper@example.com", unchanged.Email)
}

func TestCreateExternalUserBesideDisabledCaseVariant(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()
	disabled := &user.User{Username: "upper", Issuer: "https://identity.example", Subject: "Alice", Status: user.StatusDisabled}
	_, err := s.Insert(disabled)
	require.NoError(t, err)

	created, _, err := getOrCreateUser(s, &claims{PreferredUsername: "lower", Email: "lower@example.com"}, &Provider{}, &oidc.IDToken{Issuer: "https://identity.example", Subject: "alice"})
	require.NoError(t, err)
	require.NotEqual(t, disabled.ID, created.ID)
	require.Equal(t, "alice", created.Subject)
}
