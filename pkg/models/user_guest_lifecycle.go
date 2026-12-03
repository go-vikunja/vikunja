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
	"time"

	"code.vikunja.io/api/pkg/events"
	"code.vikunja.io/api/pkg/i18n"
	"code.vikunja.io/api/pkg/license"
	"code.vikunja.io/api/pkg/notifications"
	"code.vikunja.io/api/pkg/user"

	"xorm.io/xorm"
)

// guestUnbindLifetime is how long a disabled guest can still be reactivated.
const guestUnbindLifetime = 30 * 24 * time.Hour

// GuestUnboundNotification tells a guest it lost access. It reaches the guest although the account is disabled by then.
type GuestUnboundNotification struct {
	ProjectTitle string
}

func (n *GuestUnboundNotification) DeliveredToDisabledGuest() {}

func (n *GuestUnboundNotification) ToMail(lang string) *notifications.Mail {
	return notifications.NewMail().
		Subject(i18n.T(lang, "notifications.guest_unbound.subject", n.ProjectTitle)).
		Line(i18n.T(lang, "notifications.guest_unbound.message", notifications.EscapeMarkdown(n.ProjectTitle))).
		Line(i18n.T(lang, "notifications.guest_unbound.reactivation")).
		Line(i18n.T(lang, "notifications.common.have_nice_day"))
}

func (n *GuestUnboundNotification) ToDB() interface{} { return nil }

func (n *GuestUnboundNotification) Name() string { return "guest.unbound" }

// unbindGuest disables the guest and schedules its deletion. The caller removes the share.
// API and CalDAV tokens stay, so they work again after a reactivation.
func unbindGuest(s *xorm.Session, doer *user.User, guestID int64, project *Project) error {
	guest, err := GetUserAsAdmin(s, guestID)
	if err != nil {
		return err
	}
	if !guest.IsGuest {
		return nil
	}

	wasPending := guest.IsPendingGuest()
	deletion := time.Now().Add(guestUnbindLifetime)
	// An earlier deletion, e.g. one the guest requested, wins.
	if !guest.DeletionScheduledAt.IsZero() && guest.DeletionScheduledAt.Before(deletion) {
		deletion = guest.DeletionScheduledAt
	}
	guest.Status = user.StatusDisabled
	guest.DeletionScheduledAt = deletion
	if _, err := s.ID(guest.ID).Cols("status", "deletion_scheduled_at").Update(guest); err != nil {
		return err
	}
	if err := DeleteAllUserSessions(s, guest.ID); err != nil {
		return err
	}

	// A guest who never accepted has no confirmed address to write to.
	if !wasPending {
		n := &GuestUnboundNotification{ProjectTitle: project.Title}
		recipient := *guest
		events.OnCommit(s, func() error { return notifications.Notify(&recipient, n) })
	}
	events.DispatchOnCommit(s, &GuestUnboundEvent{Doer: doer, Guest: guest, ProjectID: project.ID})
	return nil
}

// unbindGuestsOfProject unbinds every guest shared into the project. Call it before the shares are deleted.
func unbindGuestsOfProject(s *xorm.Session, doer *user.User, project *Project) error {
	guestIDs := []int64{}
	err := s.Table("users_projects").
		Join("INNER", "users", "users.id = users_projects.user_id").
		Where("users_projects.project_id = ? AND users.is_guest = ?", project.ID, true).
		Cols("users_projects.user_id").
		Find(&guestIDs)
	if err != nil {
		return err
	}
	if len(guestIDs) == 0 {
		return nil
	}
	// Callers may pass a bare project; the mail needs the title, and the project may be in the trash.
	full := &Project{}
	if _, err := s.Unscoped().ID(project.ID).Get(full); err != nil {
		return err
	}
	for _, id := range guestIDs {
		if err := unbindGuest(s, doer, id, full); err != nil {
			return err
		}
	}
	return nil
}

func guestShare(s *xorm.Session, guestID int64) (*ProjectUser, bool, error) {
	binding := &ProjectUser{}
	has, err := s.Where("user_id = ?", guestID).Get(binding)
	return binding, has, err
}

// PromoteGuestAsAdmin turns an accepted, bound guest into a regular user and keeps its share.
// It ignores max_users, sends no mail and revokes nothing: sessions get full access at their next refresh.
// It does not commit; the caller owns the transaction.
func PromoteGuestAsAdmin(s *xorm.Session, doer *user.User, id int64) (*user.User, error) {
	target, err := GetUserAsAdmin(s, id)
	if err != nil {
		return nil, err
	}
	if !target.IsGuest || target.Status != user.StatusActive {
		return nil, ErrGuestCannotBePromoted{UserID: id}
	}
	binding, bound, err := guestShare(s, id)
	if err != nil {
		return nil, err
	}
	if !bound {
		return nil, ErrGuestCannotBePromoted{UserID: id}
	}

	target.IsGuest = false
	if _, err := s.ID(id).Cols("is_guest").Update(target); err != nil {
		return nil, err
	}
	if err := user.InvalidateSessionAuthCacheOnCommit(s, id); err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &GuestPromotedEvent{Doer: doer, Guest: target, ProjectID: binding.ProjectID})
	return target, nil
}

// checkGuestReenable refuses re-enabling a guest who has no project or no free guest slot.
func checkGuestReenable(s *xorm.Session, guest *user.User) error {
	_, bound, err := guestShare(s, guest.ID)
	if err != nil {
		return err
	}
	if !bound {
		return ErrGuestReenableUnbound{UserID: guest.ID}
	}
	ok, err := license.GuestSlotAvailable(s)
	if err != nil {
		return err
	}
	if !ok {
		return ErrGuestReenableNoSlot{UserID: guest.ID}
	}
	return nil
}
