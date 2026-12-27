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

package events

import (
	"errors"
	"testing"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

type transactionTestRow struct {
	ID int64 `xorm:"autoincr not null unique pk"`
}

func TestTransaction(t *testing.T) {
	config.InitDefaultConfig()
	engine, err := db.CreateTestEngine()
	require.NoError(t, err)
	require.NoError(t, engine.Sync(&transactionTestRow{}))
	t.Cleanup(func() { _ = engine.DropTables(&transactionTestRow{}) })

	countRows := func() int64 {
		rows, err := engine.Count(&transactionTestRow{})
		require.NoError(t, err)
		return rows
	}

	var session *xorm.Session
	write := func(s *xorm.Session) {
		session = s
		_, err := s.Insert(&transactionTestRow{})
		require.NoError(t, err)
		DispatchOnCommit(s, &testEvent{})
	}
	assertDropped := func(t *testing.T) {
		assert.Zero(t, countRows())
		// Dispatches what is still queued.
		DispatchPending(t.Context(), session)
		assert.Zero(t, CountDispatchedEvents("test.event"))
	}

	t.Run("error drops writes and events", func(t *testing.T) {
		Fake()
		errFailed := errors.New("failed")
		err := Transaction(t.Context(), func(s *xorm.Session) error {
			write(s)
			return errFailed
		})
		require.ErrorIs(t, err, errFailed)
		assertDropped(t)
	})
	t.Run("panic drops writes and events", func(t *testing.T) {
		Fake()
		assert.PanicsWithValue(t, "boom", func() {
			_ = Transaction(t.Context(), func(s *xorm.Session) error {
				write(s)
				panic("boom")
			})
		})
		assertDropped(t)
	})
	t.Run("success commits, then dispatches", func(t *testing.T) {
		Fake()
		var rowsAtDispatch int64
		err := Transaction(t.Context(), func(s *xorm.Session) error {
			write(s)
			OnCommit(s, func() error {
				rowsAtDispatch = countRows()
				return nil
			})
			return nil
		})
		require.NoError(t, err)
		assert.EqualValues(t, 1, rowsAtDispatch)
		assert.Equal(t, 1, CountDispatchedEvents("test.event"))
	})
}
