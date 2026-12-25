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
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

func handlerLimit(database string, maxOpen int) int {
	if maxOpen <= 0 || (database != "mysql" && database != "postgres") {
		return 0
	}

	// Leave room for requests and cron jobs during import bursts.
	return max(1, maxOpen*3/10)
}

func limitHandlers(limit int, registry prometheus.Registerer) message.HandlerMiddleware {
	slots := make(chan struct{}, limit)
	metrics := promauto.With(registry)
	metrics.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "vikunja_event_handlers_limit",
		Help: "Maximum number of concurrent event handler attempts.",
	}, func() float64 { return float64(cap(slots)) })
	metrics.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "vikunja_event_handlers_active",
		Help: "Event handler attempts currently running.",
	}, func() float64 { return float64(len(slots)) })
	waiting := metrics.NewGauge(prometheus.GaugeOpts{
		Name: "vikunja_event_handlers_waiting",
		Help: "Event handler attempts waiting for a slot.",
	})
	waitTime := metrics.NewHistogram(prometheus.HistogramOpts{
		Name:    "vikunja_event_handler_wait_seconds",
		Help:    "Time queued for a slot by event handler attempts that had to wait.",
		Buckets: []float64{0.001, 0.01, 0.05, 0.1, 0.5, 1, 2, 5, 10, 30, 60, 120, 300},
	})

	return func(next message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			select {
			case slots <- struct{}{}:
			default:
				start := time.Now()
				waiting.Inc()
				select {
				case slots <- struct{}{}:
					waiting.Dec()
					waitTime.Observe(time.Since(start).Seconds())
				case <-msg.Context().Done():
					waiting.Dec()
					return nil, msg.Context().Err()
				}
			}
			defer func() { <-slots }()
			return next(msg)
		}
	}
}
