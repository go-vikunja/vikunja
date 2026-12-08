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

func TestTask_CanUpdate_MoveToProject(t *testing.T) {
	u := &user.User{ID: 1}

	t.Run("into a writable project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 10 is shared to user 1 with write access.
		can, err := (&Task{ID: 1, ProjectID: 10}).CanUpdate(s, u)
		require.NoError(t, err)
		assert.True(t, can)
	})
	t.Run("into a project without access", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		can, err := (&Task{ID: 1, ProjectID: 2}).CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrGenericForbidden(err))
		assert.False(t, can)
	})
	t.Run("into a read-only project", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()

		// Project 9 is shared to user 1 read-only.
		can, err := (&Task{ID: 1, ProjectID: 9}).CanUpdate(s, u)
		require.Error(t, err)
		assert.True(t, IsErrGenericForbidden(err))
		assert.False(t, can)
	})
}
