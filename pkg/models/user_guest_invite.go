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
	"strconv"
	"strings"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/i18n"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	petname "github.com/dustinkirkland/golang-petname"
	"xorm.io/xorm"
)

// GuestInvite is the request to invite a guest to one project.
type GuestInvite struct {
	Email      string     `json:"email" valid:"email,length(1|250)" format:"email" maxLength:"250" doc:"The email address the invite is sent to."`
	Permission Permission `json:"permission" minimum:"0" maximum:"1" doc:"The guest's permission on the project. 0 = Read only, 1 = Read & Write. Never admin."`
	Username   string     `json:"username,omitempty" maxLength:"250" doc:"The guest's username. Generated when omitted. The guest cannot change it later."`
}

// GuestInviteNotification is the invite mail. A pending guest may receive it.
type GuestInviteNotification struct {
	Inviter *user.User
	Project *Project
	Token   string
}

func (n *GuestInviteNotification) DeliveredToPendingGuest() {}

func (n *GuestInviteNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		Subject(i18n.T(lang, "notifications.guest_invite.subject", n.Inviter.GetName(), n.Project.Title)).
		Line(i18n.T(lang, "notifications.guest_invite.invitation", notifications.EscapeMarkdown(n.Inviter.GetName()), notifications.EscapeMarkdown(n.Project.Title))).
		Line(i18n.T(lang, "notifications.guest_invite.instructions")).
		Action(i18n.T(lang, "notifications.common.actions.accept_invitation"), config.ServicePublicURL.GetString()+"#guestInvite="+n.Token).
		Line(i18n.T(lang, "notifications.guest_invite.valid_duration")).
		Line(i18n.T(lang, "notifications.common.have_nice_day"))
}

func (n *GuestInviteNotification) ToDB() interface{} { return nil }

func (n *GuestInviteNotification) Name() string { return "guest.invite" }

// GuestReactivatedNotification tells a returning guest it has access again.
type GuestReactivatedNotification struct {
	Inviter *user.User
	Project *Project
}

func (n *GuestReactivatedNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		Subject(i18n.T(lang, "notifications.guest_reactivated.subject", n.Project.Title)).
		Line(i18n.T(lang, "notifications.guest_reactivated.message", notifications.EscapeMarkdown(n.Inviter.GetName()), notifications.EscapeMarkdown(n.Project.Title))).
		Action(i18n.T(lang, "notifications.common.actions.open_project"), config.ServicePublicURL.GetString()+"projects/"+strconv.FormatInt(n.Project.ID, 10))
}

func (n *GuestReactivatedNotification) ToDB() interface{} { return nil }

func (n *GuestReactivatedNotification) Name() string { return "guest.reactivated" }

// guestInviter checks everything an invite or resend needs besides the guest itself.
// It returns the freshly loaded inviter, whose language the mail is sent in.
func guestInviter(s *xorm.Session, doer *user.User, projectID int64) (*user.User, error) {
	can, err := (&Project{ID: projectID}).IsAdmin(s, doer)
	if err != nil {
		return nil, err
	}
	if !can {
		return nil, ErrGenericForbidden{}
	}
	inviter, err := user.GetUserByID(s, doer.ID)
	if err != nil {
		return nil, err
	}
	if !inviter.IsAdmin {
		return nil, ErrNotInstanceAdmin{}
	}
	if !config.AuthLocalEnabled.GetBool() {
		return nil, ErrGuestsRequireLocalAuth{}
	}
	if !config.MailerEnabled.GetBool() {
		return nil, ErrGuestsRequireMailer{}
	}
	return inviter, nil
}

func requireGuestSlot(s *xorm.Session) error {
	ok, err := license.GuestSlotAvailable(s)
	if err != nil {
		return err
	}
	if !ok {
		return ErrGuestCapReached{}
	}
	return nil
}

func guestResult(guest *user.User, email string, permission Permission) *UserWithPermission {
	out := *guest
	out.Email = email
	return &UserWithPermission{User: out, Permission: permission, Pending: guest.IsPendingGuest()}
}

// InviteGuest creates, or reactivates, the guest for the email and binds it to the project.
func InviteGuest(s *xorm.Session, doer *user.User, projectID int64, in *GuestInvite) (*UserWithPermission, error) {
	inviter, err := guestInviter(s, doer, projectID)
	if err != nil {
		return nil, err
	}
	if in.Permission == PermissionAdmin {
		return nil, ErrGuestCannotBeProjectAdmin{ProjectID: projectID}
	}
	if err := in.Permission.isValid(); err != nil {
		return nil, err
	}
	email := strings.TrimSpace(in.Email)
	if email == "" {
		return nil, InvalidFieldErrorWithMessage([]string{"email"}, "Email must not be empty.")
	}
	project, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		return nil, err
	}

	var accounts []*user.User
	if err := s.Where("email = ?", email).Find(&accounts); err != nil {
		return nil, err
	}
	var guest *user.User
	for _, a := range accounts {
		if !a.IsGuest {
			// A regular account wins over a guest sharing the email.
			return nil, ErrGuestEmailBelongsToUser{}
		}
		guest = a
	}

	switch {
	case guest == nil:
		return inviteNewGuest(s, inviter, project, in, email)
	case guest.Status == user.StatusDisabled && !guest.DeletionScheduledAt.IsZero():
		bound, err := guestIsBoundToProjectTree(s, guest.ID, projectID)
		if err != nil {
			return nil, err
		}
		if bound != boundNowhere {
			return nil, bound.err(guest.ID, projectID)
		}
		return reactivateGuest(s, inviter, project, guest, in.Permission, email)
	default:
		bound, err := guestIsBoundToProjectTree(s, guest.ID, projectID)
		if err != nil {
			return nil, err
		}
		return nil, bound.err(guest.ID, projectID)
	}
}

type guestBinding int

const (
	boundNowhere guestBinding = iota
	boundHere
	boundElsewhere
)

func (b guestBinding) err(userID, projectID int64) error {
	if b == boundHere {
		return ErrUserAlreadyHasAccess{UserID: userID, ProjectID: projectID}
	}
	return ErrGuestBoundElsewhere{UserID: userID, ProjectID: projectID}
}

// guestIsBoundToProjectTree reports whether the guest's single share is on the project or one of its ancestors.
func guestIsBoundToProjectTree(s *xorm.Session, guestID, projectID int64) (guestBinding, error) {
	binding := &ProjectUser{}
	has, err := s.Where("user_id = ?", guestID).Get(binding)
	if err != nil {
		return boundNowhere, err
	}
	if !has {
		return boundNowhere, nil
	}
	chain, err := GetAllParentProjects(s, projectID)
	if err != nil {
		return boundNowhere, err
	}
	if _, onTree := chain[binding.ProjectID]; onTree {
		return boundHere, nil
	}
	return boundElsewhere, nil
}

func inviteNewGuest(s *xorm.Session, inviter *user.User, project *Project, in *GuestInvite, email string) (*UserWithPermission, error) {
	username := strings.TrimSpace(in.Username)
	if username != "" {
		if err := user.ValidateNewUsername(s, username); err != nil {
			return nil, err
		}
	} else {
		for {
			username = petname.Generate(3, "-")
			err := user.ValidateNewUsername(s, username)
			if err == nil {
				break
			}
			if !user.IsErrUsernameExists(err) {
				return nil, err
			}
		}
	}
	if err := requireGuestSlot(s); err != nil {
		return nil, err
	}

	guest, err := user.CreateGuest(s, &user.User{
		Username:         username,
		Email:            email,
		DefaultProjectID: project.ID,
		Language:         inviter.Language,
	})
	if err != nil {
		return nil, err
	}
	if err := bindGuest(s, guest.ID, project, in.Permission); err != nil {
		return nil, err
	}
	if err := sendGuestInvite(s, inviter, guest, project, email); err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &GuestInvitedEvent{Doer: inviter, Guest: guest, ProjectID: project.ID})
	return guestResult(guest, email, in.Permission), nil
}

func reactivateGuest(s *xorm.Session, inviter *user.User, project *Project, guest *user.User, permission Permission, email string) (*UserWithPermission, error) {
	if err := requireGuestSlot(s); err != nil {
		return nil, err
	}
	if err := bindGuest(s, guest.ID, project, permission); err != nil {
		return nil, err
	}

	guest.DefaultProjectID = project.ID
	cols := []string{"default_project_id"}
	if guest.Password != "" {
		guest.Status = user.StatusActive
		guest.DeletionScheduledAt = time.Time{}
		guest.DeletionLastReminderSent = time.Time{}
		cols = append(cols, "status", "deletion_scheduled_at", "deletion_last_reminder_sent")
	}
	if _, err := s.Where("id = ?", guest.ID).Cols(cols...).Update(guest); err != nil {
		return nil, err
	}
	if err := user.InvalidateSessionAuthCacheOnCommit(s, guest.ID); err != nil {
		return nil, err
	}

	if guest.Password != "" {
		recipient := *guest
		recipient.Email = email
		n := &GuestReactivatedNotification{Inviter: inviter, Project: project}
		events.OnCommit(s, func() error { return notifications.Notify(&recipient, n) })
	} else if err := sendGuestInvite(s, inviter, guest, project, email); err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &GuestReactivatedEvent{Doer: inviter, Guest: guest, ProjectID: project.ID})
	return guestResult(guest, email, permission), nil
}

// bindGuest inserts the guest's single share. ProjectUser.Create refuses guests on purpose.
func bindGuest(s *xorm.Session, guestID int64, project *Project, permission Permission) error {
	if _, err := s.Insert(&ProjectUser{UserID: guestID, ProjectID: project.ID, Permission: permission}); err != nil {
		return err
	}
	return updateProjectLastUpdated(s, project)
}

// sendGuestInvite replaces the invite token and queues the mail for after the commit.
func sendGuestInvite(s *xorm.Session, inviter, guest *user.User, project *Project, email string) error {
	token, err := user.IssueGuestInvite(s, guest)
	if err != nil {
		return err
	}
	recipient := *guest
	recipient.Email = email
	recipient.Language = inviter.Language
	n := &GuestInviteNotification{Inviter: inviter, Project: project, Token: token.ClearTextToken}
	events.OnCommit(s, func() error { return notifications.Notify(&recipient, n) })
	return nil
}

// ResendGuestInvite replaces the invite of a guest who has not accepted yet and restarts its 30 day clock.
func ResendGuestInvite(s *xorm.Session, doer *user.User, projectID int64, username string) (*UserWithPermission, error) {
	inviter, err := guestInviter(s, doer, projectID)
	if err != nil {
		return nil, err
	}
	within, err := license.GuestsWithinCap(s)
	if err != nil {
		return nil, err
	}
	if !within {
		return nil, ErrGuestCapReached{}
	}
	project, err := GetProjectSimpleByID(s, projectID)
	if err != nil {
		return nil, err
	}

	guest, err := user.GetUserByUsername(s, username)
	if err != nil {
		return nil, err
	}
	binding := &ProjectUser{}
	has, err := s.Where("user_id = ? AND project_id = ?", guest.ID, projectID).Get(binding)
	if err != nil {
		return nil, err
	}
	if !guest.IsGuest || !has {
		return nil, ErrUserDoesNotHaveAccessToProject{ProjectID: projectID, UserID: guest.ID}
	}
	if !guest.IsPendingGuest() {
		return nil, ErrUserAlreadyHasAccess{UserID: guest.ID, ProjectID: projectID}
	}

	email, err := guestEmail(s, guest.ID)
	if err != nil {
		return nil, err
	}
	if err := sendGuestInvite(s, inviter, guest, project, email); err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &GuestInviteResentEvent{Doer: inviter, Guest: guest, ProjectID: projectID})
	return guestResult(guest, email, binding.Permission), nil
}

func guestEmail(s *xorm.Session, guestID int64) (string, error) {
	u := &user.User{}
	if _, err := s.ID(guestID).Cols("email").Get(u); err != nil {
		return "", err
	}
	return u.Email, nil
}

// AcceptGuestInvite activates the guest the token belongs to.
func AcceptGuestInvite(s *xorm.Session, token, name, password string) (*user.User, error) {
	guest, err := user.AcceptGuestInvite(s, token, name, password)
	if err != nil {
		return nil, err
	}
	binding := &ProjectUser{}
	if _, err := s.Where("user_id = ?", guest.ID).Get(binding); err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &GuestInviteAcceptedEvent{Guest: guest, ProjectID: binding.ProjectID})
	return guest, nil
}
