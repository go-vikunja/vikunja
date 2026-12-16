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

package license

import (
	"time"

	"code.vikunja.io/api/pkg/user"

	"xorm.io/builder"
	"xorm.io/xorm"
)

func GuestCount(s *xorm.Session) (int64, error) {
	return s.Table("users").
		Where(builder.Eq{"is_guest": true}.And(builder.Neq{"status": user.StatusDisabled})).
		Count()
}

// GuestSlotAvailable must run in the transaction of the write.
func GuestSlotAvailable(s *xorm.Session) (bool, error) {
	return guestsFit(s, 1)
}

// GuestsWithinCap is for resends, which need no free slot: the guest already holds one.
func GuestsWithinCap(s *xorm.Session) (bool, error) {
	return guestsFit(s, 0)
}

func guestsFit(s *xorm.Session, extra int64) (bool, error) {
	st := loadState()
	// A missing max_guests decodes as unlimited, so the feature is required too.
	if !st.Licensed || !st.Features[FeatureGuests] {
		return false, nil
	}
	count, err := GuestCount(s)
	if err != nil {
		return false, err
	}
	return st.MaxGuests == nil || count+extra <= *st.MaxGuests, nil
}

func SetGuestsForTests(maxGuests *int64) {
	applyResponse(&Response{
		Valid:     true,
		Features:  []Feature{FeatureGuests},
		MaxGuests: maxGuests,
		ExpiresAt: time.Now().Add(365 * 24 * time.Hour),
	})
}

// CurrentMaxGuests reads no license or feature as a cap of 0.
func CurrentMaxGuests() *int64 {
	st := loadState()
	if !st.Licensed || !st.Features[FeatureGuests] {
		return new(int64)
	}
	return st.MaxGuests
}
