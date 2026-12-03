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
	"encoding/json"
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMaxGuestsAllows(t *testing.T) {
	var unlimited MaxGuests
	assert.True(t, unlimited.Allows(1_000_000))

	capped := MaxGuests{Capped: true, Cap: 3}
	assert.True(t, capped.Allows(3))
	assert.False(t, capped.Allows(4))

	none := MaxGuests{Capped: true, Cap: 0}
	assert.True(t, none.Allows(0))
	assert.False(t, none.Allows(1))
}

func TestMaxGuestsJSON(t *testing.T) {
	for raw, want := range map[string]MaxGuests{
		`{"max_guests":null}`: {},
		`{}`:                  {},
		`{"max_guests":5}`:    {Capped: true, Cap: 5},
		`{"max_guests":0}`:    {Capped: true, Cap: 0},
	} {
		resp, err := parseResponse(raw)
		require.NoError(t, err, raw)
		assert.Equal(t, want, resp.MaxGuests, raw)

		// cached response round trip
		again, err := serializeResponse(resp)
		require.NoError(t, err)
		resp, err = parseResponse(again)
		require.NoError(t, err)
		assert.Equal(t, want, resp.MaxGuests, raw)
	}
}

func TestMaxGuestsSurvivesState(t *testing.T) {
	t.Cleanup(ResetForTests)
	applyResponse(&Response{
		Valid:     true,
		Features:  []Feature{FeatureGuests},
		MaxGuests: MaxGuests{Capped: true, Cap: 7},
	})
	assert.Equal(t, MaxGuests{Capped: true, Cap: 7}, loadState().MaxGuests)

	raw, err := json.Marshal(loadState())
	require.NoError(t, err)
	var st state
	require.NoError(t, json.Unmarshal(raw, &st))
	assert.Equal(t, MaxGuests{Capped: true, Cap: 7}, st.MaxGuests)
}

func seedUsers(t *testing.T, users ...*user.User) {
	t.Helper()
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	require.NoError(t, x.Sync2(&user.User{}))
	_, err = x.Where("1=1").Delete(&user.User{})
	require.NoError(t, err)
	_, err = x.Insert(users)
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := x.Where("1=1").Delete(&user.User{})
		require.NoError(t, err)
	})
}

func seededUsers() []*user.User {
	return []*user.User{
		{Username: "regular", Status: user.StatusActive},
		{Username: "regular-pending", Status: user.StatusEmailConfirmationRequired},
		{Username: "guest", Status: user.StatusActive, IsGuest: true},
		{Username: "guest-pending", Status: user.StatusEmailConfirmationRequired, IsGuest: true},
		{Username: "guest-disabled", Status: user.StatusDisabled, IsGuest: true},
	}
}

func TestGuestSlotAvailable(t *testing.T) {
	seedUsers(t, seededUsers()...)
	s := db.NewSession()
	defer s.Close()

	count, err := GuestCount(s)
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)

	tests := []struct {
		name string
		resp Response
		want bool
	}{
		{"unlimited", Response{Valid: true, Features: []Feature{FeatureGuests}}, true},
		{"cap leaves a slot", Response{Valid: true, Features: []Feature{FeatureGuests}, MaxGuests: MaxGuests{Capped: true, Cap: 3}}, true},
		{"cap reached", Response{Valid: true, Features: []Feature{FeatureGuests}, MaxGuests: MaxGuests{Capped: true, Cap: 2}}, false},
		{"cap below count", Response{Valid: true, Features: []Feature{FeatureGuests}, MaxGuests: MaxGuests{Capped: true, Cap: 1}}, false},
		{"zero cap", Response{Valid: true, Features: []Feature{FeatureGuests}, MaxGuests: MaxGuests{Capped: true, Cap: 0}}, false},
		{"missing key without the feature", Response{Valid: true, Features: []Feature{FeatureAdminPanel}}, false},
		{"cap without the feature", Response{Valid: true, MaxGuests: MaxGuests{Capped: true, Cap: 100}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Cleanup(ResetForTests)
			applyResponse(&tt.resp)
			ok, err := GuestSlotAvailable(s)
			require.NoError(t, err)
			assert.Equal(t, tt.want, ok)
		})
	}

	t.Run("free mode", func(t *testing.T) {
		ResetForTests()
		ok, err := GuestSlotAvailable(s)
		require.NoError(t, err)
		assert.False(t, ok)
	})
}

func TestUserCountsSeparateGuests(t *testing.T) {
	seedUsers(t, seededUsers()...)

	counts, err := getUserCounts()
	require.NoError(t, err)
	assert.Equal(t, UserCounts{
		Active:                   1,
		Disabled:                 1,
		EmailConfirmationPending: 1,
		Guests:                   2,
	}, counts)
}

func TestMaxUsersReachedIgnoresGuests(t *testing.T) {
	seedUsers(t, seededUsers()...)
	t.Cleanup(ResetForTests)
	applyResponse(&Response{Valid: true, MaxUsers: 1})
	assert.True(t, MaxUsersReached())

	applyResponse(&Response{Valid: true, MaxUsers: 2})
	assert.False(t, MaxUsersReached())
}
