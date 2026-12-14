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
	"database/sql"
	"testing"
	"time"

	"code.vikunja.io/api/pkg/config"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"xorm.io/xorm"
)

func TestPoolTransactionLifecycle(t *testing.T) {
	config.InitDefaultConfig()
	_, err := CreateTestEngine()
	require.NoError(t, err)

	read := NewReadSession()
	defer read.Close()
	require.NoError(t, read.Ping())
	require.Zero(t, primaryPool.oldestSeconds())

	for _, finish := range []func(*xorm.Session) error{
		(*xorm.Session).Commit,
		(*xorm.Session).Rollback,
		(*xorm.Session).Close,
	} {
		s := NewSession()
		defer s.Close()
		SetSessionContext(t.Context(), s)
		require.Contains(t, primaryPool.callers(), "db.TestPoolTransactionLifecycle (pool_test.go:")
		require.NoError(t, finish(s))
		require.Zero(t, primaryPool.oldestSeconds())
	}

	write, err := NewWriteSession()
	require.NoError(t, err)
	defer write.Close()
	monitor := &primaryPool
	if writeEngine != x {
		monitor = &sqliteWriterPool
		assert.Zero(t, primaryPool.oldestSeconds())
	}
	assert.Contains(t, monitor.callers(), "db.TestPoolTransactionLifecycle (pool_test.go:")
	require.NoError(t, write.Close())
	assert.Zero(t, monitor.oldestSeconds())
}

func TestPoolTransactionGroups(t *testing.T) {
	config.InitDefaultConfig()
	_, err := CreateTestEngine()
	require.NoError(t, err)

	for range 2 {
		s := NewSession()
		defer s.Close()
	}
	other := NewSession()
	defer other.Close()
	assert.Regexp(t, `pool_test.go:\d+\) count=2 oldest=`, primaryPool.callers())
	assert.Regexp(t, `pool_test.go:\d+\) count=1 oldest=`, primaryPool.callers())
}

func TestPoolWatchdog(t *testing.T) {
	pool := connectionPool{monitor: &poolMonitor{}}
	now := time.Now()
	full := sql.DBStats{
		MaxOpenConnections: 50,
		InUse:              50,
	}
	pool.check(now, full)
	pool.check(now.Add(5*time.Second), full)
	require.Zero(t, pool.monitor.exhaustions.Load())

	now = now.Add(10 * time.Second)
	pool.check(now, full)
	require.Equal(t, uint64(1), pool.monitor.exhaustions.Load())
	require.Equal(t, now, pool.lastWarning)
	pool.check(now.Add(5*time.Second), full)
	require.Equal(t, now, pool.lastWarning)
	pool.check(now.Add(time.Minute), full)
	require.Equal(t, now.Add(time.Minute), pool.lastWarning)
	require.Equal(t, uint64(1), pool.monitor.exhaustions.Load())

	now = now.Add(2 * time.Minute)
	pool.check(now, sql.DBStats{
		MaxOpenConnections: 50,
		WaitCount:          7,
	})
	require.True(t, pool.lastWarning.IsZero())
	require.Equal(t, int64(7), pool.waitCountBeforeFull)
	pool.check(now.Add(5*time.Second), sql.DBStats{
		MaxOpenConnections: 50,
		InUse:              50,
		WaitCount:          12,
	})
	require.Equal(t, int64(7), pool.waitCountBeforeFull)
	pool.check(now.Add(10*time.Second), sql.DBStats{InUse: 60})
	require.True(t, pool.fullSince.IsZero())
	pool.check(now.Add(15*time.Second), full)
	require.Equal(t, uint64(1), pool.monitor.exhaustions.Load())
	pool.check(now.Add(28*time.Second), full)
	require.Equal(t, uint64(2), pool.monitor.exhaustions.Load())
}

func TestPoolMetrics(t *testing.T) {
	config.InitDefaultConfig()
	_, err := CreateTestEngine()
	require.NoError(t, err)

	registry := prometheus.NewRegistry()
	RegisterConnectionPoolMetrics(registry)
	s := NewSession()
	defer s.Close()
	families, err := registry.Gather()
	require.NoError(t, err)
	values := make(map[string]float64)
	for _, family := range families {
		for _, metric := range family.GetMetric() {
			if metric.GetLabel()[0].GetValue() == string(Type()) {
				values[family.GetName()] = metric.GetGauge().GetValue() + metric.GetCounter().GetValue()
			}
		}
	}
	assert.Positive(t, values["vikunja_db_oldest_transaction_seconds"])
	assert.Contains(t, values, "vikunja_db_pool_exhaustions_total")
	assert.Contains(t, values, "go_sql_in_use_connections")
}
