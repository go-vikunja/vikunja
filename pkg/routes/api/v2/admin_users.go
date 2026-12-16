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
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/auth/openid"
	"code.vikunja.io/api/pkg/routes/api/shared"
	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"
	"xorm.io/xorm"
)

type adminOverviewBody struct {
	Body *models.Overview
}

type adminUserBody struct {
	Body *shared.AdminUser
}

type adminUserListBody struct {
	Body Paginated[*shared.AdminUser]
}

// adminIsAdminPatchBody uses a pointer so an omitted is_admin leaves the flag unchanged
// instead of silently demoting.
type adminIsAdminPatchBody struct {
	IsAdmin *bool `json:"is_admin" doc:"New admin flag. Omitting it leaves the current value unchanged."`
}

// adminStatusPatchBody uses a pointer so an omitted status leaves the account unchanged
// instead of silently reactivating.
type adminStatusPatchBody struct {
	Status *user.Status `json:"status" doc:"New account status (0=active, 1=email-confirmation required, 2=disabled, 3=locked). Omitting it leaves the current value unchanged."`
}

type adminSetPasswordBody struct {
	NewPassword string `json:"new_password" valid:"bcrypt_password" minLength:"8" maxLength:"72" doc:"The new password. Max 72 bytes (a bcrypt limit), which may be fewer than 72 characters."`
}

type adminUserSettingsBody struct {
	models.UserGeneralSettings
	User *adminSettingsUser `json:"user" valid:"-" readOnly:"true" doc:"The user these settings belong to."`
}

type adminSettingsUser struct {
	ID           int64  `json:"id" readOnly:"true" doc:"The numeric ID of the user."`
	Username     string `json:"username" readOnly:"true" doc:"The user's username."`
	AuthProvider string `json:"auth_provider,omitempty" readOnly:"true" doc:"Resolved auth provider name (e.g. 'LDAP' or an OIDC provider), empty for local accounts."`
}

// adminDoerFromCtx resolves the acting admin for audit attribution. The admin
// gate guarantees the principal is a user, so anything else is a hard error.
func adminDoerFromCtx(ctx context.Context) (*user.User, error) {
	a, err := authFromCtx(ctx)
	if err != nil {
		return nil, err
	}
	return user.GetFromAuth(a)
}

// Permissions are enforced by the gateV2AdminRoutes path middleware, not per-handler.
func RegisterAdminUserRoutes(api huma.API) {
	tags := []string{"admin"}

	Register(api, huma.Operation{
		OperationID: "admin-overview",
		Summary:     "Admin overview",
		Description: "Returns per-instance counts (users, projects, tasks, teams, shares) plus the current license snapshot. Restricted to instance admins on a licensed instance; unlicensed or non-admin callers get a 404, making the endpoint indistinguishable from one that is not registered.",
		Method:      http.MethodGet,
		Path:        "/admin/overview",
		Tags:        tags,
	}, adminOverview)

	Register(api, huma.Operation{
		OperationID: "admin-users-list",
		Summary:     "List users (admin)",
		Description: "Returns every user on the instance, paginated, with q matched against username and email. Exposes fields hidden from the normal user API (is_admin, status, auth provider) and, for guests, the pending state and bound project. Set guests=true to list only guests. Each call is recorded in the audit log, since the response contains every user's email address. Restricted to instance admins on a licensed instance; unlicensed or non-admin callers get a 404, making the endpoint indistinguishable from one that is not registered.",
		Method:      http.MethodGet,
		Path:        "/admin/users",
		Tags:        tags,
	}, adminUsersList)

	Register(api, huma.Operation{
		OperationID: "admin-users-create",
		Summary:     "Create a user (admin)",
		Description: "Creates a local user account, bypassing the public-registration toggle. Honours the admin-only is_admin and skip_email_confirm fields. Restricted to instance admins on a licensed instance.",
		Method:      http.MethodPost,
		Path:        "/admin/users",
		Tags:        tags,
	}, adminUsersCreate)

	Register(api, huma.Operation{
		OperationID: "admin-users-patch-admin",
		Summary:     "Promote or demote a user (admin)",
		Description: "Sets a user's instance-admin flag. The body field is a pointer: omitting is_admin leaves the flag unchanged. Demoting the last remaining admin is refused with 400.",
		Method:      http.MethodPatch,
		Path:        "/admin/users/{id}/admin",
		Tags:        tags,
	}, adminUsersPatchAdmin)

	Register(api, huma.Operation{
		OperationID: "admin-users-patch-status",
		Summary:     "Set a user's status (admin)",
		Description: "Changes a user's account status without requiring them to log in. The body field is a pointer: omitting status leaves it unchanged. Moving the last remaining admin out of Active is refused with 400.",
		Method:      http.MethodPatch,
		Path:        "/admin/users/{id}/status",
		Tags:        tags,
	}, adminUsersPatchStatus)

	Register(api, huma.Operation{
		OperationID:   "admin-users-promote-guest",
		Summary:       "Promote a guest to a regular user (admin)",
		Description:   "Turns a guest who accepted the invite and still has a project into a regular user, keeping the project share. Sends no mail, creates no personal project and ignores the user limit. Nothing is revoked: the user gets full access with the next token refresh. Pending or unbound guests, and users who are not guests, are refused with 409.",
		Method:        http.MethodPost,
		Path:          "/admin/users/{id}/promote",
		DefaultStatus: http.StatusOK,
		Tags:          tags,
	}, adminUsersPromoteGuest)

	Register(api, huma.Operation{
		OperationID: "admin-users-set-password",
		Summary:     "Set a user's password (admin)",
		Description: "Sets a new password for a local account without requiring the current one, then invalidates all of the user's sessions. Accounts managed by a third-party authentication provider are refused with 412.",
		Method:      http.MethodPatch,
		Path:        "/admin/users/{id}/password",
		Tags:        tags,
	}, adminUsersSetPassword)

	Register(api, huma.Operation{
		OperationID:   "admin-users-password-reset-email",
		Summary:       "Send a password-reset email (admin)",
		Description:   "Triggers the self-service password-reset email for a local account. Refused with 412 when no mailer is configured or when the account is managed by a third-party authentication provider.",
		Method:        http.MethodPost,
		Path:          "/admin/users/{id}/password-reset-email",
		DefaultStatus: http.StatusOK,
		Tags:          tags,
	}, adminUsersPasswordResetEmail)

	Register(api, huma.Operation{
		OperationID: "admin-users-settings-read",
		Summary:     "Get a user's general settings (admin)",
		Description: "Returns the same settings the user edits on PUT /user/settings/general, plus the user they belong to.",
		Method:      http.MethodGet,
		Path:        "/admin/users/{id}/settings/general",
		Tags:        tags,
	}, adminUsersSettingsRead)

	Register(api, huma.Operation{
		OperationID: "admin-users-settings-update",
		Summary:     "Update a user's general settings (admin)",
		Description: "Replaces a user's general settings with the same rules as the self-service endpoint; the default project must be one the target user can write to. Use PATCH to change only some of them; it merges into frontend_settings key by key.",
		Method:      http.MethodPut,
		Path:        "/admin/users/{id}/settings/general",
		Tags:        tags,
	}, adminUsersSettingsUpdate)

	Register(api, huma.Operation{
		OperationID: "admin-users-delete",
		Summary:     "Delete a user (admin)",
		Description: "Deletes a user. With mode=now the user is removed immediately. With mode=scheduled (the default) the user is scheduled for deletion through the email-confirmation self-deletion flow. Deleting the last remaining admin is refused with 400. Guests can only be deleted with mode=now; mode=scheduled is refused with 403 and error code 1045.",
		Method:      http.MethodDelete,
		Path:        "/admin/users/{id}",
		Tags:        tags,
	}, adminUsersDelete)
}

func init() { AddRouteRegistrar(RegisterAdminUserRoutes) }

func adminOverview(_ context.Context, _ *struct{}) (*adminOverviewBody, error) {
	s := db.NewSession()
	defer s.Close()

	overview, err := models.BuildOverview(s)
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &adminOverviewBody{Body: overview}, nil
}

type adminUsersListInput struct {
	ListParams
	Guests bool `query:"guests" doc:"When true, only guests are returned."`
}

func adminUsersList(ctx context.Context, in *adminUsersListInput) (*adminUserListBody, error) {
	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	users, total, err := models.ListUsersAsAdmin(s, doer, in.Q, in.Guests, in.Page, in.PerPage)
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	guestProjects, err := models.GuestProjectsForUsers(s, users)
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)

	providers, err := openid.GetAllProviders() //nolint:contextcheck // GetAllProviders reads a cached map; it takes no context, like the v1 admin handlers.
	if err != nil {
		return nil, translateDomainError(err)
	}
	out := make([]*shared.AdminUser, 0, len(users))
	for _, u := range users {
		au := shared.NewAdminUser(u, providers) //nolint:contextcheck // OIDC provider init deliberately uses a background context — provider lifetime exceeds the request
		au.GuestProject = guestProjects[u.ID]
		out = append(out, au)
	}
	return &adminUserListBody{Body: NewPaginated(out, total, in.Page, in.PerPage)}, nil
}

func adminUsersCreate(ctx context.Context, in *struct{ Body models.CreateUserBody }) (*adminUserBody, error) {
	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	newUser, err := models.CreateUserAsAdmin(s, doer, &in.Body)
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	// CreateUserAsAdmin commits internally; the events RegisterUser queued on s
	// (user.created) still need to be dispatched here.
	events.DispatchPending(ctx, s)

	providers, err := openid.GetAllProviders() //nolint:contextcheck // GetAllProviders reads a cached map; it takes no context, like the v1 admin handlers.
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &adminUserBody{Body: shared.NewAdminUser(newUser, providers)}, nil //nolint:contextcheck // OIDC provider init deliberately uses a background context — provider lifetime exceeds the request
}

func adminUsersPatchAdmin(ctx context.Context, in *struct {
	ID   int64 `path:"id" doc:"The numeric ID of the user."`
	Body adminIsAdminPatchBody
}) (*adminUserBody, error) {
	if in.Body.IsAdmin == nil {
		return nil, translateDomainError(models.ErrInvalidData{Message: "is_admin is required"})
	}
	return adminCommitUser(ctx, func(s *xorm.Session, doer *user.User) (*user.User, error) { //nolint:contextcheck // see adminCommitUser.
		return models.SetUserAdminFlag(s, doer, in.ID, *in.Body.IsAdmin)
	})
}

func adminUsersPatchStatus(ctx context.Context, in *struct {
	ID   int64 `path:"id" doc:"The numeric ID of the user."`
	Body adminStatusPatchBody
}) (*adminUserBody, error) {
	if in.Body.Status == nil {
		return nil, translateDomainError(models.ErrInvalidData{Message: "status is required"})
	}
	newStatus := *in.Body.Status
	if newStatus < user.StatusActive || newStatus > user.StatusAccountLocked {
		return nil, translateDomainError(models.ErrInvalidData{Message: "invalid status"})
	}
	return adminCommitUser(ctx, func(s *xorm.Session, doer *user.User) (*user.User, error) { //nolint:contextcheck // see adminCommitUser.
		return models.SetUserStatusAsAdmin(s, doer, in.ID, newStatus)
	})
}

func adminUsersPromoteGuest(ctx context.Context, in *struct {
	ID int64 `path:"id" doc:"The numeric ID of the guest."`
}) (*adminUserBody, error) {
	return adminCommitUser(ctx, func(s *xorm.Session, doer *user.User) (*user.User, error) { //nolint:contextcheck // see adminCommitUser.
		return models.PromoteGuestAsAdmin(s, doer, in.ID)
	})
}

func adminUsersSetPassword(ctx context.Context, in *struct {
	ID   int64 `path:"id" doc:"The numeric ID of the user."`
	Body adminSetPasswordBody
}) (*adminUserBody, error) {
	return adminCommitUser(ctx, func(s *xorm.Session, doer *user.User) (*user.User, error) { //nolint:contextcheck // see adminCommitUser.
		return models.SetUserPasswordAsAdmin(s, doer, in.ID, in.Body.NewPassword)
	})
}

func adminUsersPasswordResetEmail(ctx context.Context, in *struct {
	ID int64 `path:"id" doc:"The numeric ID of the user."`
}) (*messageBody, error) {
	// Checked here, not in the model action: RequestUserPasswordResetToken
	// silently skips the email when the mailer is off, which would read as success.
	if !config.MailerEnabled.GetBool() {
		return nil, huma.Error412PreconditionFailed("No mailer is configured on this instance, so no password-reset email can be sent.")
	}

	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()
	if err := models.RequestPasswordResetAsAdmin(s, doer, in.ID); err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)

	out := &messageBody{}
	out.Body.Message = "A password-reset email was sent."
	return out, nil
}

func adminUsersSettingsRead(_ context.Context, in *struct {
	ID int64 `path:"id" doc:"The numeric ID of the user."`
}) (*singleBody[adminUserSettingsBody], error) {
	s := db.NewSession()
	defer s.Close()

	target, err := models.GetUserAsAdmin(s, in.ID)
	if err != nil {
		return nil, translateDomainError(err)
	}
	return newAdminUserSettingsBody(target) //nolint:contextcheck // OIDC provider init uses a background context, see newAdminUserSettingsBody
}

func adminUsersSettingsUpdate(ctx context.Context, in *struct {
	ID   int64 `path:"id" doc:"The numeric ID of the user."`
	Body adminUserSettingsBody
}) (*singleBody[adminUserSettingsBody], error) {
	target, err := adminCommitTarget(ctx, func(s *xorm.Session, doer *user.User) (*user.User, error) {
		return models.UpdateUserSettingsAsAdmin(s, doer, in.ID, &in.Body.UserGeneralSettings)
	})
	if err != nil {
		return nil, err
	}
	return newAdminUserSettingsBody(target) //nolint:contextcheck // OIDC provider init uses a background context, see newAdminUserSettingsBody
}

func newAdminUserSettingsBody(target *user.User) (*singleBody[adminUserSettingsBody], error) {
	providers, err := openid.GetAllProviders() //nolint:contextcheck // GetAllProviders reads a cached map; it takes no context, like the v1 admin handlers.
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &singleBody[adminUserSettingsBody]{Body: &adminUserSettingsBody{
		UserGeneralSettings: *models.NewUserGeneralSettings(target),
		User: &adminSettingsUser{
			ID:           target.ID,
			Username:     target.Username,
			AuthProvider: shared.ResolveAuthProvider(target, providers), //nolint:contextcheck // OIDC provider init deliberately uses a background context — provider lifetime exceeds the request
		},
	}}, nil
}

func adminUsersDelete(ctx context.Context, in *struct {
	ID   int64  `path:"id" doc:"The numeric ID of the user."`
	Mode string `query:"mode" doc:"'now' deletes immediately; 'scheduled' (the default) triggers the email-confirmation self-deletion flow."`
}) (*emptyBody, error) {
	mode := in.Mode
	if mode == "" {
		mode = "scheduled"
	}
	if mode != "now" && mode != "scheduled" {
		return nil, translateDomainError(models.ErrInvalidData{Message: "invalid mode, expected 'now' or 'scheduled'"})
	}

	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()
	if err := models.DeleteUserAsAdmin(s, doer, in.ID, mode); err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	return &emptyBody{}, nil
}

func adminCommitUser(ctx context.Context, action func(s *xorm.Session, doer *user.User) (*user.User, error)) (*adminUserBody, error) {
	target, err := adminCommitTarget(ctx, action)
	if err != nil {
		return nil, err
	}

	providers, err := openid.GetAllProviders() //nolint:contextcheck // GetAllProviders reads a cached map; it takes no context, like the v1 admin handlers.
	if err != nil {
		return nil, translateDomainError(err)
	}
	return &adminUserBody{Body: shared.NewAdminUser(target, providers)}, nil //nolint:contextcheck // OIDC provider init deliberately uses a background context — provider lifetime exceeds the request
}

// adminCommitTarget runs a user-returning admin action in its own transaction.
func adminCommitTarget(ctx context.Context, action func(s *xorm.Session, doer *user.User) (*user.User, error)) (*user.User, error) {
	doer, err := adminDoerFromCtx(ctx)
	if err != nil {
		return nil, err
	}

	s := db.NewSession()
	defer s.Close()

	target, err := action(s, doer)
	if err != nil {
		_ = s.Rollback()
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	if err := s.Commit(); err != nil {
		events.CleanupPending(s)
		return nil, translateDomainError(err)
	}
	events.DispatchPending(ctx, s)
	return target, nil
}
