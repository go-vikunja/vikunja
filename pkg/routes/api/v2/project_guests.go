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

package apiv2

import (
	"context"
	"net/http"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth"
	"code.vikunja.io/api/pkg/modules/humabridge"

	"github.com/danielgtaylor/huma/v2"
)

type guestAcceptBody struct {
	Token    string `json:"token" minLength:"1" doc:"The invite token from the invite link."`
	Name     string `json:"name" minLength:"1" maxLength:"250" doc:"The guest's full name."`
	Password string `json:"password" minLength:"8" maxLength:"72" doc:"The password the guest will log in with."`
}

func init() { AddRouteRegistrar(RegisterGuestInviteRoutes) }

// guestsGate 404s when guest_users is unlicensed. It is middleware because license state changes at runtime.
func guestsGate(api huma.API) func(huma.Context, func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if !license.IsFeatureEnabled(license.FeatureGuests) {
			_ = huma.WriteErr(api, ctx, http.StatusNotFound, "Not Found")
			return
		}
		next(ctx)
	}
}

func RegisterGuestInviteRoutes(api huma.API) {
	tags := []string{"sharing"}

	invite := huma.Operation{
		OperationID: "project-guests-invite",
		Summary:     "Invite a guest to a project",
		Description: "Instance admins who are also admins of the project only. Needs the guest_users license, local auth and the mailer. " +
			"Creates a pending guest bound to the project and mails the invite, or reactivates a disabled guest of the last 30 days. " +
			"Refused with 409 if the email belongs to a regular account or to a guest of another project. Rate limited to 20 invites and resends per hour per user.",
		Method: http.MethodPost, Path: "/projects/{project}/guests", Tags: tags,
		Middlewares: huma.Middlewares{guestsGate(api)},
	}
	Register(api, invite, guestsInvite)

	resend := huma.Operation{
		OperationID: "project-guests-resend",
		Summary:     "Resend a guest's invite",
		Description: "Same requirements as the invite. Issues a fresh invite token, invalidates the old one and restarts the 30 day clock after which a guest who never accepts is deleted. The guest is named by username.",
		Method:      http.MethodPost, Path: "/projects/{project}/guests/{user}/invite", DefaultStatus: http.StatusOK, Tags: tags,
		Middlewares: huma.Middlewares{guestsGate(api)},
	}
	Register(api, resend, guestsResend)

	if config.AuthLocalEnabled.GetBool() {
		Register(api, huma.Operation{
			OperationID:   "guest-invites-accept",
			Summary:       "Accept a guest invite",
			Description:   "Available without authentication. Sets the guest's name and password, activates the account and logs the guest in like the login endpoint does. An invalid or expired token is refused with error code 1044.",
			Method:        http.MethodPost,
			Path:          "/guest-invites/accept",
			DefaultStatus: http.StatusOK,
			Tags:          []string{"auth"},
			Security:      publicSecurity,
		}, guestInvitesAccept)
	}
}

func guestsInvite(ctx context.Context, in *struct {
	ProjectID int64 `path:"project" doc:"The project the guest is bound to."`
	Body      models.GuestInvite
}) (*singleBody[models.UserWithPermission], error) {
	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, translateDomainError(err)
	}
	s := db.NewSession()
	defer s.Close()
	defer events.CleanupPending(s)
	out, err := models.InviteGuest(s, doer, in.ProjectID, &in.Body)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	return &singleBody[models.UserWithPermission]{Body: out}, nil
}

func guestsResend(ctx context.Context, in *struct {
	ProjectID int64  `path:"project" doc:"The project the guest is bound to."`
	Username  string `path:"user" doc:"The guest's username."`
}) (*singleBody[models.UserWithPermission], error) {
	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, translateDomainError(err)
	}
	s := db.NewSession()
	defer s.Close()
	defer events.CleanupPending(s)
	out, err := models.ResendGuestInvite(s, doer, in.ProjectID, in.Username)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	return &singleBody[models.UserWithPermission]{Body: out}, nil
}

func guestInvitesAccept(ctx context.Context, in *struct{ Body guestAcceptBody }) (*authTokenBody, error) {
	s := db.NewSession()
	defer s.Close()
	defer events.CleanupPending(s)
	guest, err := models.AcceptGuestInvite(s, in.Body.Token, in.Body.Name, in.Body.Password)
	if err != nil {
		_ = s.Rollback()
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)

	deviceInfo, ipAddress := requestClientInfo(ctx)
	token, err := auth.IssueUserToken(ctx, guest, deviceInfo, ipAddress, false, nil)
	if err != nil {
		return nil, translateDomainError(err)
	}
	if ec := humabridge.EchoContextFrom(ctx); ec != nil {
		auth.WriteUserAuthCookies(ec, token)
	}
	out := &authTokenBody{CacheControl: "no-store"}
	out.Body.Token = token.AccessToken
	return out, nil
}
