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
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeTaskReferenceURL(t *testing.T) {
	for _, tc := range []struct {
		in, want string
	}{
		{"https://github.com/a/b/pull/1", "https://github.com/a/b/pull/1"},
		{"  HTTPS://GitHub.COM/A/B/pull/1  ", "https://github.com/A/B/pull/1"},
		{"https://example.com:443/x", "https://example.com/x"},
		{"http://example.com:80/x", "http://example.com/x"},
		{"http://example.com:443/x", "http://example.com:443/x"},
		{"https://example.com:8443", "https://example.com:8443"},
		{"https://Example.com?Q=A#Frag", "https://example.com?Q=A#Frag"},
		{"https://example.com/a%2Fb/C?x=%20y#Top", "https://example.com/a%2Fb/C?x=%20y#Top"},
		{"https://[2001:DB8::1]:443/x", "https://[2001:db8::1]/x"},
	} {
		got, err := normalizeTaskReferenceURL(tc.in)
		require.NoError(t, err, tc.in)
		assert.Equal(t, tc.want, got, tc.in)
	}
}

func TestTaskReference_ReadAll(t *testing.T) {
	db.LoadAndAssertFixtures(t)
	s := db.NewSession()
	defer s.Close()

	result, count, total, err := (&TaskReference{TaskID: 1}).ReadAll(s, &user.User{ID: 1}, "", 0, 50)
	require.NoError(t, err)
	refs, ok := result.([]*TaskReference)
	require.True(t, ok)
	assert.Equal(t, 2, count)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, int64(1), refs[0].ID)
	assert.Equal(t, int64(2), refs[1].ID)
	require.NotNil(t, refs[0].Status)
	assert.Equal(t, "open", refs[0].Status.Label)
	assert.Equal(t, TaskReferenceStatusToneInfo, refs[0].Status.Tone)
	assert.Nil(t, refs[1].Status)
	require.NotNil(t, refs[0].CreatedBy)
	assert.Equal(t, "user1", refs[0].CreatedBy.Username)

	_, _, _, err = (&TaskReference{TaskID: 14}).ReadAll(s, &user.User{ID: 1}, "", 0, 50)
	require.Error(t, err)
	assert.True(t, IsErrGenericForbidden(err))
}

func TestTaskReference_ReadOne(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ref := &TaskReference{ID: 1, TaskID: 1}
		require.NoError(t, ref.ReadOne(s, &user.User{ID: 1}))
		assert.Equal(t, "Add task references", ref.Title)
	})
	t.Run("reference of another task", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		ref := &TaskReference{ID: 3, TaskID: 1}
		err := ref.ReadOne(s, &user.User{ID: 1})
		require.Error(t, err)
		assert.True(t, IsErrTaskReferenceDoesNotExist(err))
	})
}
