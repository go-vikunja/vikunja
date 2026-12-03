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
	"bytes"
	"encoding/json"
	"time"

	"code.vikunja.io/api/pkg/user"

	"github.com/danielgtaylor/huma/v2"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// MaxGuests is the guest cap from the license. The zero value is unlimited,
// which is also what a missing or null max_guests key decodes to.
type MaxGuests struct {
	Capped bool
	Cap    int64
}

// Allows reports whether count guests fit under the cap.
func (m MaxGuests) Allows(count int64) bool {
	return !m.Capped || count <= m.Cap
}

func (m MaxGuests) MarshalJSON() ([]byte, error) {
	if !m.Capped {
		return []byte("null"), nil
	}
	return json.Marshal(m.Cap)
}

func (m *MaxGuests) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*m = MaxGuests{}
		return nil
	}
	var n int64
	if err := json.Unmarshal(data, &n); err != nil {
		return err
	}
	*m = MaxGuests{Capped: true, Cap: n}
	return nil
}

// GuestCount counts guests which hold a guest slot: accepted and pending, not disabled.
func GuestCount(s *xorm.Session) (int64, error) {
	return s.Table("users").
		Where(builder.Eq{"is_guest": true}.And(builder.Neq{"status": user.StatusDisabled})).
		Count()
}

// GuestSlotAvailable reports whether one more guest may exist. Call it in the
// transaction of the write. A missing max_guests decodes as unlimited, so the
// feature is required as well.
func GuestSlotAvailable(s *xorm.Session) (bool, error) {
	st := loadState()
	if !st.Licensed || !st.Features[FeatureGuests] {
		return false, nil
	}
	count, err := GuestCount(s)
	if err != nil {
		return false, err
	}
	return st.MaxGuests.Allows(count + 1), nil
}

// GuestsWithinCap reports whether the license allows the guests which exist now.
// Resending an invite needs it: the guest already holds its slot.
func GuestsWithinCap(s *xorm.Session) (bool, error) {
	st := loadState()
	if !st.Licensed || !st.Features[FeatureGuests] {
		return false, nil
	}
	count, err := GuestCount(s)
	if err != nil {
		return false, err
	}
	return st.MaxGuests.Allows(count), nil
}

// SetGuestsForTests licenses guest_users with the given cap. Pair with ResetForTests.
func SetGuestsForTests(maxGuests MaxGuests) {
	applyResponse(&Response{
		Valid:     true,
		Features:  []Feature{FeatureGuests},
		MaxGuests: maxGuests,
		ExpiresAt: time.Now().Add(365 * 24 * time.Hour),
	})
}

// CurrentMaxGuests returns the effective cap. Without the license or the feature no guest may be added, which reads as a cap of 0.
func CurrentMaxGuests() MaxGuests {
	st := loadState()
	if !st.Licensed || !st.Features[FeatureGuests] {
		return MaxGuests{Capped: true}
	}
	return st.MaxGuests
}

// Schema documents the wire form: an integer, or null for unlimited.
func (MaxGuests) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeInteger, Nullable: true, Minimum: new(float64)}
}
