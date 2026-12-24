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
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"code.vikunja.io/api/pkg/log"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

var (
	primaryPool      = poolMonitor{active: make(map[*sessionCache]time.Time)}
	sqliteWriterPool = poolMonitor{active: make(map[*sessionCache]time.Time)}
)

type poolMonitor struct {
	mu          sync.Mutex
	active      map[*sessionCache]time.Time
	exhaustions atomic.Uint64
}

func (m *poolMonitor) begin(cache *sessionCache) {
	m.mu.Lock()
	m.active[cache] = time.Now()
	m.mu.Unlock()
}

func (m *poolMonitor) end(cache *sessionCache) {
	m.mu.Lock()
	delete(m.active, cache)
	m.mu.Unlock()
}

func (m *poolMonitor) oldestSeconds() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	var oldest time.Time
	for _, start := range m.active {
		if oldest.IsZero() || start.Before(oldest) {
			oldest = start
		}
	}
	if oldest.IsZero() {
		return 0
	}
	return time.Since(oldest).Seconds()
}

func callerName(pcs []uintptr) string {
	frames := runtime.CallersFrames(pcs)
	frame, _ := frames.Next()
	// Name who called the helper, not the helper.
	if frame.Function == "code.vikunja.io/api/pkg/events.Transaction" {
		frame, _ = frames.Next()
	}
	name := strings.TrimPrefix(frame.Function, "code.vikunja.io/api/pkg/")
	return fmt.Sprintf("%s (%s:%d)", name, filepath.Base(frame.File), frame.Line)
}

func (m *poolMonitor) callers() string {
	type group struct {
		count  int
		oldest time.Time
	}
	groups := make(map[string]group)
	m.mu.Lock()
	for cache, start := range m.active {
		caller := callerName(cache.caller[:])
		g := groups[caller]
		if g.count == 0 || start.Before(g.oldest) {
			g.oldest = start
		}
		g.count++
		groups[caller] = g
	}
	m.mu.Unlock()

	if len(groups) == 0 {
		return "none"
	}
	lines := make([]string, 0, len(groups))
	for caller, g := range groups {
		lines = append(lines, fmt.Sprintf("%s count=%d oldest=%s",
			caller, g.count, time.Since(g.oldest).Round(time.Millisecond)))
	}
	slices.Sort(lines)
	return strings.Join(lines, ", ")
}

type connectionPool struct {
	name    string
	db      *sql.DB
	monitor *poolMonitor

	fullSince           time.Time
	lastWarning         time.Time
	waitCountBeforeFull int64
}

func connectionPools() []connectionPool {
	pools := []connectionPool{{
		name:    string(Type()),
		db:      x.DB().DB,
		monitor: &primaryPool,
	}}
	if writeEngine != x {
		pools = append(pools, connectionPool{
			name:    string(Type()) + "_writer",
			db:      writeEngine.DB().DB,
			monitor: &sqliteWriterPool,
		})
	}
	return pools
}

// RegisterConnectionPoolMetrics exposes stats for each connection pool.
func RegisterConnectionPoolMetrics(registry *prometheus.Registry) {
	if x == nil {
		log.Warningf("Database not initialized, skipping connection pool metrics")
		return
	}
	for _, pool := range connectionPools() {
		labels := prometheus.Labels{"db_name": pool.name}
		metrics := []prometheus.Collector{
			collectors.NewDBStatsCollector(pool.db, pool.name),
			prometheus.NewGaugeFunc(prometheus.GaugeOpts{
				Name:        "vikunja_db_oldest_transaction_seconds",
				Help:        "Age of the oldest active Vikunja transaction in seconds.",
				ConstLabels: labels,
			}, pool.monitor.oldestSeconds),
			prometheus.NewCounterFunc(prometheus.CounterOpts{
				Name:        "vikunja_db_pool_exhaustions_total",
				Help:        "Number of sustained database connection pool exhaustions.",
				ConstLabels: labels,
			}, func() float64 { return float64(pool.monitor.exhaustions.Load()) }),
		}
		for _, metric := range metrics {
			if err := registry.Register(metric); err != nil {
				log.Criticalf("Could not register db stats metrics: %s", err)
			}
		}
	}
}

func (p *connectionPool) check(now time.Time, stats sql.DBStats) {
	if stats.MaxOpenConnections == 0 || stats.InUse < stats.MaxOpenConnections {
		if !p.lastWarning.IsZero() {
			log.Infof("Database connection pool recovered: db=%s in_use=%d idle=%d", p.name, stats.InUse, stats.Idle)
		}
		p.fullSince = time.Time{}
		p.waitCountBeforeFull = stats.WaitCount
		p.lastWarning = time.Time{}
		return
	}
	if p.fullSince.IsZero() {
		p.fullSince = now
	}
	if now.Sub(p.fullSince) < 10*time.Second || now.Sub(p.lastWarning) < time.Minute {
		return
	}
	if p.lastWarning.IsZero() {
		p.monitor.exhaustions.Add(1)
	}
	p.lastWarning = now
	log.Warningf("Database connection pool exhausted: db=%s max=%d in_use=%d idle=%d waits_since_full=%d transactions=%s",
		p.name, stats.MaxOpenConnections, stats.InUse, stats.Idle, stats.WaitCount-p.waitCountBeforeFull, p.monitor.callers())
}

// WatchConnectionPools reports sustained exhaustion even when the metrics endpoint is unavailable.
func WatchConnectionPools(ctx context.Context) {
	// Commands such as version never initialize the database.
	select {
	case <-ctx.Done():
		return
	case <-engineReady:
	}

	pools := connectionPools()
	const interval = 5 * time.Second
	start := time.Now()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case tick := <-ticker.C:
			// Ticker timestamps can fall a few nanoseconds short of the warning threshold.
			now := start.Add(tick.Sub(start).Round(interval))
			for i := range pools {
				pools[i].check(now, pools[i].db.Stats())
			}
		}
	}
}
