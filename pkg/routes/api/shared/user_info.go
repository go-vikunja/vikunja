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

// Package shared holds helpers used by both the v1 and v2 route packages. It
// sits above the auth/user modules in the import graph, so it can combine them
// without creating a cycle.
package shared

import (
	"time"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth/openid"
	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"
)

// UserInfo is the GET /user response: the public user fields plus computed account facts.
type UserInfo struct {
	user.User
	Settings            *models.UserGeneralSettings `json:"settings" readOnly:"true" doc:"The current user's settings."`
	DeletionScheduledAt time.Time                   `json:"deletion_scheduled_at" readOnly:"true" doc:"When the account is scheduled for deletion, if a deletion was requested."`
	IsLocalUser         bool                        `json:"is_local_user" readOnly:"true" doc:"True if the user authenticates locally (not via LDAP or OpenID)."`
	AuthProvider        string                      `json:"auth_provider" readOnly:"true" doc:"The name of the source the user authenticated with: 'local', 'ldap', or the configured OpenID provider name."`
	IsAdmin             bool                        `json:"is_admin" readOnly:"true" doc:"True if the user is an instance administrator."`
	PendingEmail        string                      `json:"pending_email,omitempty" readOnly:"true" doc:"A new email address waiting for confirmation, if the user requested a change. Empty otherwise."`
}

func LoadUserInfo(a web.Auth) (*UserInfo, error) {
	s := db.NewSession()
	defer s.Close()

	u, err := models.GetUserOrLinkShareUserWithEmail(s, a)
	if err != nil {
		return nil, err
	}

	authProvider, err := getAuthProviderName(u)
	if err != nil {
		return nil, err
	}

	return &UserInfo{
		User:                *u,
		Settings:            models.NewUserGeneralSettings(u),
		DeletionScheduledAt: u.DeletionScheduledAt,
		IsLocalUser:         u.IsLocalUser(),
		AuthProvider:        authProvider,
		IsAdmin:             u.IsAdmin,
		PendingEmail:        u.PendingEmail,
	}, nil
}

// getAuthProviderName resolves the human-readable name of the source a user
// authenticated with: "local"/"ldap" for those issuers, otherwise the
// configured OpenID provider whose issuer URL matches the user's. Returns ""
// when no provider matches.
func getAuthProviderName(u *user.User) (string, error) {
	switch u.Issuer {
	case user.IssuerLocal:
		return "local", nil
	case user.IssuerLDAP:
		return "ldap", nil
	}

	providers, err := openid.GetAllProviders()
	if err != nil {
		return "", err
	}
	for _, provider := range providers {
		issuerURL, err := provider.Issuer()
		if err != nil {
			return "", err
		}
		if issuerURL == u.Issuer {
			return provider.Name, nil
		}
	}

	return "", nil
}
