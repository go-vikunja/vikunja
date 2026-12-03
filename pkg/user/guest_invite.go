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

package user

import (
	"time"

	"code.vikunja.io/api/pkg/events"

	"xorm.io/xorm"
)

const (
	GuestInviteTokenLifetime = 7 * 24 * time.Hour
	GuestPendingLifetime     = 30 * 24 * time.Hour
)

type DeliveredToPendingGuest interface {
	DeliveredToPendingGuest()
}

func (u *User) IsPendingGuest() bool {
	return u.IsGuest && u.Status == StatusEmailConfirmationRequired
}

func ValidateNewUsername(s *xorm.Session, username string) error {
	if err := checkNewUsername(username); err != nil {
		return err
	}
	_, err := GetUserByUsername(s, username)
	if err == nil || IsErrUserStatusError(err) {
		return ErrUsernameExists{Username: username}
	}
	if !IsErrUserDoesNotExist(err) {
		return err
	}
	return nil
}

func CreateGuest(s *xorm.Session, guest *User) (*User, error) {
	guest.ID = 0
	guest.IsGuest = true
	guest.Issuer = IssuerLocal
	guest.Status = StatusEmailConfirmationRequired
	guest.Password = ""
	applyNewUserDefaults(guest)

	if _, err := s.Insert(guest); err != nil {
		return nil, err
	}
	created, err := GetUserByID(s, guest.ID)
	if err != nil {
		return nil, err
	}
	events.DispatchOnCommit(s, &CreatedEvent{User: created})
	return created, nil
}

// Also restarts the clock after which a pending guest is deleted.
func IssueGuestInvite(s *xorm.Session, guest *User) (*Token, error) {
	if err := removeTokens(s, guest, TokenGuestInvite); err != nil {
		return nil, err
	}
	token, err := generateToken(s, guest, TokenGuestInvite)
	if err != nil {
		return nil, err
	}
	guest.Status = StatusEmailConfirmationRequired
	guest.DeletionScheduledAt = time.Now().Add(GuestPendingLifetime)
	guest.DeletionLastReminderSent = time.Time{}
	_, err = s.Where("id = ?", guest.ID).
		Cols("status", "deletion_scheduled_at", "deletion_last_reminder_sent").
		Update(guest)
	if err != nil {
		return nil, err
	}
	return token, InvalidateSessionAuthCacheOnCommit(s, guest.ID)
}

func AcceptGuestInvite(s *xorm.Session, token, name, password string) (*User, error) {
	t, err := getToken(s, token, TokenGuestInvite)
	if err != nil {
		return nil, err
	}
	if t == nil || time.Since(t.Created) > GuestInviteTokenLifetime {
		return nil, ErrInvalidGuestInviteToken{}
	}

	guest, err := GetUserByID(s, t.UserID)
	if err != nil {
		if IsErrUserStatusError(err) || IsErrUserDoesNotExist(err) {
			return nil, ErrInvalidGuestInviteToken{}
		}
		return nil, err
	}
	if !guest.IsPendingGuest() {
		return nil, ErrInvalidGuestInviteToken{}
	}

	if password == "" {
		return nil, ErrNoUsernamePassword{}
	}
	guest.Password, err = HashPassword(password)
	if err != nil {
		return nil, err
	}
	guest.Name = name
	guest.Status = StatusActive
	guest.DeletionScheduledAt = time.Time{}
	guest.DeletionLastReminderSent = time.Time{}
	_, err = s.Where("id = ?", guest.ID).
		Cols("name", "password", "status", "deletion_scheduled_at", "deletion_last_reminder_sent").
		Update(guest)
	if err != nil {
		return nil, err
	}
	if err := removeTokens(s, guest, TokenGuestInvite); err != nil {
		return nil, err
	}
	if err := InvalidateSessionAuthCacheOnCommit(s, guest.ID); err != nil {
		return nil, err
	}
	return guest, nil
}
