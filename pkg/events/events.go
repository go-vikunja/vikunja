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
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/getsentry/sentry-go"
	"github.com/prometheus/client_golang/prometheus"

	"code.vikunja.io/api/pkg/config"
	"code.vikunja.io/api/pkg/errorreport"
	"code.vikunja.io/api/pkg/log"
	vmetrics "code.vikunja.io/api/pkg/metrics"
	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/metrics"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
)

var pubsub *gochannel.GoChannel

type handlerTracker struct {
	idle    *sync.Cond
	pending int
}

var activeHandlers = handlerTracker{idle: sync.NewCond(&sync.Mutex{})}

func (h *handlerTracker) start() {
	h.idle.L.Lock()
	h.pending++
	h.idle.L.Unlock()
}

func (h *handlerTracker) finish() {
	h.idle.L.Lock()
	defer h.idle.L.Unlock()
	h.pending--
	if h.pending == 0 {
		h.idle.Broadcast()
	}
}

// WaitForPendingHandlers drains in-flight handlers before test fixtures are reset.
func WaitForPendingHandlers() {
	activeHandlers.idle.L.Lock()
	defer activeHandlers.idle.L.Unlock()
	// A redelivery may start while a drain waiter is waking up.
	for activeHandlers.pending > 0 {
		activeHandlers.idle.Wait()
	}
}

// Event represents the event interface used by all events
type Event interface {
	Name() string
}

// MetadataSkipErrorReporting marks a message whose failure is a user
// configuration problem (an unreachable webhook target, say) rather than a bug,
// so parking it in the poison queue must not page us. The poison middleware
// republishes the same message, so metadata a handler sets survives.
const MetadataSkipErrorReporting = "skip_error_reporting"

type messageHandleFailedError struct {
	Metadata message.Metadata
}

func shouldReportPoisonedMessage(meta message.Metadata) bool {
	return meta.Get(MetadataSkipErrorReporting) != "true"
}

func (m *messageHandleFailedError) Error() string {
	return fmt.Sprintf("Failed to handle message: %v", m.Metadata)
}

// InitEvents sets up everything needed to work with events
func InitEvents() (err error) {
	logger := log.NewWatermillLogger(config.LogEnabled.GetBool(), config.LogEvents.GetString(), config.LogEventsLevel.GetString(), config.LogFormat.GetString())

	router, err := message.NewRouter(
		message.RouterConfig{},
		logger,
	)
	if err != nil {
		return err
	}

	registry := vmetrics.GetRegistry()
	metricsBuilder := metrics.NewPrometheusMetricsBuilder(registry, "", "")
	metricsBuilder.AddPrometheusRouterMetrics(router)

	pubsub = gochannel.NewGoChannel(
		gochannel.Config{
			OutputChannelBuffer: 1024,
		},
		logger,
	)

	poison, err := middleware.PoisonQueue(pubsub, "poison")
	if err != nil {
		return err
	}
	router.AddConsumerHandler("poison.logger", "poison", pubsub, func(msg *message.Message) error {
		meta := ""
		for s, m := range msg.Metadata {
			meta += s + "=" + m + ", "
		}
		// The payload is deliberately not logged: events can carry credentials and user data.
		log.Errorf("Error while handling message %s, %s", msg.UUID, meta)

		if config.SentryEnabled.GetBool() && shouldReportPoisonedMessage(msg.Metadata) {
			failure := &messageHandleFailedError{Metadata: msg.Metadata}
			sentry.WithScope(func(scope *sentry.Scope) {
				// The wrapper error itself says nothing about the failure, so group by the handler
				// that choked and why.
				errorreport.ApplyFingerprint(scope, failure,
					"message_handle_failed",
					msg.Metadata.Get(middleware.PoisonedHandlerKey),
					errorreport.Normalize(msg.Metadata.Get(middleware.ReasonForPoisonedKey)),
				)
				sentry.CaptureException(failure)
			})
		}
		return nil
	})

	// Include retries in the drain.
	handlerTracker := func(h message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			activeHandlers.start()
			defer activeHandlers.finish()
			return h(msg)
		}
	}

	router.AddMiddleware(
		handlerTracker,
		poison,
		middleware.Retry{
			MaxRetries:          5,
			InitialInterval:     time.Millisecond * 100,
			MaxInterval:         time.Hour,
			Multiplier:          2,
			MaxElapsedTime:      0,
			RandomizationFactor: 1,
			Logger:              logger,
		}.Middleware,
		middleware.Recoverer,
	)

	registerHandlers(router, registry)

	return router.Run(context.Background())
}

// InitEventsForTesting sets up the event system like InitEvents but accepts a
// context so the watermill router can be shut down cleanly in tests.
// It starts the router in a background goroutine and returns a channel that is
// closed once the router is ready to accept messages.
func InitEventsForTesting(ctx context.Context) (<-chan struct{}, error) {
	logger := log.NewWatermillLogger(config.LogEnabled.GetBool(), config.LogEvents.GetString(), config.LogEventsLevel.GetString(), config.LogFormat.GetString())

	router, err := message.NewRouter(
		message.RouterConfig{},
		logger,
	)
	if err != nil {
		return nil, err
	}

	pubsub = gochannel.NewGoChannel(
		gochannel.Config{
			OutputChannelBuffer: 1024,
		},
		logger,
	)

	// No prometheus metrics in tests — avoids duplicate registration panics
	// No poison queue — keep test output clean, let errors surface directly

	handlerTracker := func(h message.HandlerFunc) message.HandlerFunc {
		return func(msg *message.Message) ([]*message.Message, error) {
			activeHandlers.start()
			defer activeHandlers.finish()
			return h(msg)
		}
	}

	router.AddMiddleware(
		handlerTracker,
		middleware.Retry{
			MaxRetries:      3,
			InitialInterval: time.Millisecond * 50,
			MaxInterval:     time.Second,
			Multiplier:      2,
			Logger:          logger,
		}.Middleware,
		middleware.Recoverer,
	)

	registerHandlers(router, nil)

	ready := router.Running()
	go func() {
		if err := router.Run(ctx); err != nil {
			log.Errorf("Event system error: %s", err)
		}
	}()
	return ready, nil
}

func registerHandlers(router *message.Router, registry prometheus.Registerer) {
	// Inside Retry so backoff never holds a slot. All topics share the same limit.
	if limit := handlerLimit(config.DatabaseType.GetString(), config.DatabaseMaxOpenConnections.GetInt()); limit > 0 {
		router.AddMiddleware(limitHandlers(limit, registry))
	}

	for topic, funcs := range listeners {
		for _, handler := range funcs {
			router.AddConsumerHandler(topic+"."+handler.Name(), topic, pubsub, handler.Handle)
		}
	}
}

// Dispatch dispatches an event
func Dispatch(event Event) error {
	return DispatchWithContext(context.Background(), event)
}

// DispatchWithContext dispatches an event and copies request metadata from the
// context (see WithRequestMeta) onto the message metadata, so listeners can
// attribute the event to the originating HTTP request.
func DispatchWithContext(ctx context.Context, event Event) error {
	if isUnderTest {
		dispatchedTestEvents = append(dispatchedTestEvents, event)
		return nil
	}

	if pubsub == nil {
		return fmt.Errorf("event system not initialized: call InitEvents or InitEventsForTesting before dispatching")
	}

	content, err := json.Marshal(event)
	if err != nil {
		return err
	}

	msg := message.NewMessage(watermill.NewUUID(), content)
	if meta := RequestMetaFromContext(ctx); meta != nil {
		if meta.IP != "" {
			msg.Metadata.Set(MetadataKeyIP, meta.IP)
		}
		if meta.UserAgent != "" {
			msg.Metadata.Set(MetadataKeyUserAgent, meta.UserAgent)
		}
		if meta.RequestID != "" {
			msg.Metadata.Set(MetadataKeyRequestID, meta.RequestID)
		}
	}
	return pubsub.Publish(event.Name(), msg)
}

type pendingEventQueue struct {
	mu        sync.Mutex
	events    []Event
	callbacks []func() error
}

var pendingEvents sync.Map // map[any]*pendingEventQueue

func pendingQueue(key any) *pendingEventQueue {
	val, _ := pendingEvents.LoadOrStore(key, &pendingEventQueue{})
	return val.(*pendingEventQueue)
}

// DispatchOnCommit stores an event to be dispatched later, after a transaction commits.
// The key should be the *xorm.Session pointer associated with the transaction.
// Call DispatchPending(key) after s.Commit() to actually dispatch the events.
// Call CleanupPending(key) on rollback to discard them.
func DispatchOnCommit(key any, event Event) {
	queue := pendingQueue(key)
	queue.mu.Lock()
	queue.events = append(queue.events, event)
	queue.mu.Unlock()
}

// OnCommit registers fn to run synchronously in DispatchPending(key), before the pending
// events are published. CleanupPending(key) discards it. Errors are logged.
func OnCommit(key any, fn func() error) {
	queue := pendingQueue(key)
	queue.mu.Lock()
	queue.callbacks = append(queue.callbacks, fn)
	queue.mu.Unlock()
}

// DispatchPending runs the OnCommit callbacks and dispatches all events accumulated for the
// given key, then removes them.
// Call this after s.Commit(). Safe to call even if nothing was registered.
// Request metadata on the context (see WithRequestMeta) is copied onto each message.
// Failures are logged; remaining callbacks and events still run.
func DispatchPending(ctx context.Context, key any) {
	val, ok := pendingEvents.LoadAndDelete(key)
	if !ok {
		return
	}
	queue := val.(*pendingEventQueue)
	// No need to lock here since we've already removed it from the map
	// and this key won't receive new events
	for _, fn := range queue.callbacks {
		if err := fn(); err != nil {
			log.Errorf("Failed to run on-commit callback: %v", err)
		}
	}
	for _, event := range queue.events {
		if err := DispatchWithContext(ctx, event); err != nil {
			log.Errorf("Failed to dispatch event %s: %v", event.Name(), err)
		}
	}
}

// CleanupPending discards all pending events and callbacks for the given key without
// running them. Call this when a transaction is rolled back.
func CleanupPending(key any) {
	pendingEvents.Delete(key)
}
