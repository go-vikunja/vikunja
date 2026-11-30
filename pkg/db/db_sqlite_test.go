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

package db

import (
	"path/filepath"
	"testing"

	"code.vikunja.io/api/pkg/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestInitSqliteEngine_CommitsAreDurable checks that a file-backed SQLite
// database syncs the WAL on every commit. With journal_mode=WAL and
// synchronous=NORMAL a committed transaction can roll back after a power loss.
func TestInitSqliteEngine_CommitsAreDurable(t *testing.T) {
	t.Cleanup(config.ResetForTests)
	config.DatabasePath.Set(filepath.Join(t.TempDir(), "vikunja.db"))

	engine, err := initSqliteEngine()
	require.NoError(t, err)
	t.Cleanup(func() { _ = engine.Close() })

	var journalMode string
	require.NoError(t, engine.DB().QueryRow("PRAGMA journal_mode").Scan(&journalMode))
	assert.Equal(t, "wal", journalMode)

	var synchronous int
	require.NoError(t, engine.DB().QueryRow("PRAGMA synchronous").Scan(&synchronous))
	// 2 = FULL, 1 = NORMAL
	assert.Equal(t, 2, synchronous, "PRAGMA synchronous")
}
