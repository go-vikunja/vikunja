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

package health

import (
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/require"
)

func TestHealthCheckWithOneAvailableConnection(t *testing.T) {
	config.InitDefaultConfig()
	engine, err := db.CreateTestEngine()
	require.NoError(t, err)
	redis := config.RedisEnabled.GetBool()
	t.Cleanup(func() { config.RedisEnabled.Set(redis) })
	config.RedisEnabled.Set(false)

	// A shared test database holds a connection for its advisory lock.
	pool := engine.DB().DB
	stats := pool.Stats()
	pool.SetMaxOpenConns(stats.InUse + 1)
	t.Cleanup(func() { pool.SetMaxOpenConns(stats.MaxOpenConnections) })

	done := make(chan error, 1)
	go func() { done <- Check() }()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("health check blocked with a free connection")
	}
}
