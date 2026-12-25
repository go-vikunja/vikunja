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
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventHandlerLimit(t *testing.T) {
	assert.Equal(t, 15, handlerLimit("postgres", 50))
	assert.Equal(t, 30, handlerLimit("mysql", 100))
	assert.Equal(t, 2, handlerLimit("postgres", 9))
	assert.Equal(t, 1, handlerLimit("mysql", 3))
	assert.Zero(t, handlerLimit("postgres", 0))
	assert.Zero(t, handlerLimit("mysql", -1))
	assert.Zero(t, handlerLimit("sqlite", 100))
}

func TestEventHandlerConcurrency(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		registry := prometheus.NewRegistry()
		limit := limitHandlers(2, registry)
		release := make(chan struct{})
		first := limit(func(*message.Message) ([]*message.Message, error) {
			<-release
			return nil, context.DeadlineExceeded
		})
		ran := make(chan struct{}, 1)
		second := limit(func(*message.Message) ([]*message.Message, error) {
			ran <- struct{}{}
			return nil, nil
		})
		run := func(h message.HandlerFunc) {
			_, err := h(message.NewMessage("test", nil))
			assert.ErrorIs(t, err, context.DeadlineExceeded)
		}
		go run(first)
		go run(first)
		synctest.Wait()
		go func() {
			_, err := second(message.NewMessage("queued", nil))
			assert.NoError(t, err)
		}()
		synctest.Wait()
		assert.Empty(t, ran)
		checkMetrics := func(active, waiting float64, waits uint64) {
			t.Helper()
			metrics, err := registry.Gather()
			require.NoError(t, err)
			require.Len(t, metrics, 4)
			gauges := map[string]float64{}
			for _, metric := range metrics {
				if metric.GetName() == "vikunja_event_handler_wait_seconds" {
					histogram := metric.GetMetric()[0].GetHistogram()
					assert.Equal(t, waits, histogram.GetSampleCount())
					assert.InDelta(t, float64(waits), histogram.GetSampleSum(), 0.001)
					continue
				}
				gauges[metric.GetName()] = metric.GetMetric()[0].GetGauge().GetValue()
			}
			assert.Equal(t, map[string]float64{
				"vikunja_event_handlers_limit":   2,
				"vikunja_event_handlers_active":  active,
				"vikunja_event_handlers_waiting": waiting,
			}, gauges)
		}
		checkMetrics(2, 1, 0)
		time.Sleep(time.Second)
		close(release)
		synctest.Wait()
		assert.Len(t, ran, 1)
		checkMetrics(0, 0, 1)
	})
}

func TestEventHandlerConcurrencyCancellationAndPanic(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		limit := limitHandlers(1, nil)
		inner := limit(func(*message.Message) ([]*message.Message, error) {
			return nil, nil
		})
		outer := limit(func(*message.Message) ([]*message.Message, error) {
			ctx, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			msg := message.NewMessage("cancel", nil)
			msg.SetContext(ctx)
			_, err := inner(msg)
			require.ErrorIs(t, err, context.DeadlineExceeded)
			panic("failed attempt")
		})
		assert.PanicsWithValue(t, "failed attempt", func() {
			_, _ = outer(message.NewMessage("first", nil))
		})
		_, err := inner(message.NewMessage("retry", nil))
		assert.NoError(t, err)
	})
}
