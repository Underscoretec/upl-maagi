package events

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.opentelemetry.io/otel/trace"

	"maagi/internal/shared/domain"
)

// NATSEventBus implements the EventBus interface using NATS JetStream
type NATSEventBus struct {
	conn             *nats.Conn
	js               jetstream.JetStream
	handlers         map[string][]domain.EventHandler
	mu               sync.RWMutex
	streams          map[string]jetstream.Stream
	streamsMu        sync.RWMutex
	logger           domain.Logger
	config           NATSConfig
	eventRegistry    *EventRegistry             // Event type registry for dynamic event management
	configLoader     *StreamConfigLoader        // Configuration loader for external stream config
	metrics          *NATSEventMetrics          // Prometheus metrics for event operations
	tracer           *EventTracer               // Distributed tracing for event operations
	metricsCollector *JetStreamMetricsCollector // Periodic stream/registry gauge updater
}

// NATSConfig holds configuration for NATS EventBus
type NATSConfig struct {
	URL                   string
	MaxReconnectAttempts  int
	ReconnectWaitTime     time.Duration
	ConnectionTimeout     time.Duration
	StreamRetentionPolicy jetstream.RetentionPolicy
	StreamMaxMessages     int64
	StreamMaxBytes        int64
	StreamMaxAge          time.Duration
	StreamReplicas        int
}

// DefaultNATSConfig returns a default NATS configuration
func DefaultNATSConfig() NATSConfig {
	return NATSConfig{
		URL:                   "nats://localhost:4222",
		MaxReconnectAttempts:  -1, // Reconnect indefinitely
		ReconnectWaitTime:     2 * time.Second,
		ConnectionTimeout:     10 * time.Second,
		StreamRetentionPolicy: jetstream.InterestPolicy,
		StreamMaxMessages:     100000,            // Reduced from 1M to 100K messages per stream
		StreamMaxBytes:        100 * 1024 * 1024, // Reduced from 1GB to 100MB per stream
		StreamMaxAge:          24 * time.Hour,
		StreamReplicas:        1,
	}
}

// NewNATSEventBus creates a new NATS-based event bus
func NewNATSEventBus(config NATSConfig, logger domain.Logger) (*NATSEventBus, error) {
	// Initialize metrics
	metrics := GetGlobalEventMetrics()

	opts := []nats.Option{
		nats.MaxReconnects(config.MaxReconnectAttempts),
		nats.ReconnectWait(config.ReconnectWaitTime),
		nats.Timeout(config.ConnectionTimeout),
		nats.DisconnectErrHandler(func(conn *nats.Conn, err error) {
			if logger != nil {
				errMsg := "unknown error"
				if err != nil {
					errMsg = err.Error()
				}
				logger.Warn("NATS disconnected", domain.Field{Key: "error", Value: errMsg})
			}
			// Record connection error in metrics
			if metrics != nil {
				errorType := "unknown"
				if err != nil {
					errorType = "disconnect"
				}
				metrics.RecordJetStreamConnectionError(errorType)
				metrics.SetJetStreamConnected(false)
			}
		}),
		nats.ReconnectHandler(func(conn *nats.Conn) {
			if logger != nil {
				url := "unknown"
				if conn != nil {
					url = conn.ConnectedUrl()
				}
				logger.Info("NATS reconnected", domain.Field{Key: "url", Value: url})
			}
			// Record reconnection in metrics
			if metrics != nil {
				metrics.RecordJetStreamReconnect()
				metrics.SetJetStreamConnected(true)
			}
		}),
		nats.ClosedHandler(func(conn *nats.Conn) {
			if logger != nil {
				logger.Info("NATS connection closed")
			}
			// Update connection status in metrics
			if metrics != nil {
				metrics.SetJetStreamConnected(false)
			}
		}),
	}

	conn, err := nats.Connect(config.URL, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	js, err := jetstream.New(conn)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	// Initialize tracer (disabled by default)
	tracer := NewEventTracer(DefaultTracingConfig())

	eventBus := &NATSEventBus{
		conn:          conn,
		js:            js,
		handlers:      make(map[string][]domain.EventHandler),
		streams:       make(map[string]jetstream.Stream),
		logger:        logger,
		config:        config,
		eventRegistry: NewEventRegistry(logger),                                           // Initialize event registry
		configLoader:  NewStreamConfigLoader("configs/events/event_streams.json", logger), // Initialize config loader
		metrics:       metrics,                                                            // Add metrics instance
		tracer:        tracer,                                                             // Add tracer instance
	}

	// Set initial connection status
	if metrics != nil {
		metrics.SetJetStreamConnected(true)
	}

	// Wait for JetStream to be ready before setting up streams
	if err := eventBus.waitForJetStreamReady(30 * time.Second); err != nil {
		eventBus.Close()
		return nil, fmt.Errorf("JetStream not ready: %w", err)
	}

	// Try to setup streams from configuration file first with retries
	var lastErr error
	maxRetries := 5
	retryDelay := 2 * time.Second

	for i := 0; i < maxRetries; i++ {
		if err := eventBus.setupStreamsFromConfig(); err != nil {
			lastErr = err
			if logger != nil {
				logger.Warn(fmt.Sprintf("Failed to setup streams from config (attempt %d/%d)", i+1, maxRetries),
					domain.Field{Key: "error", Value: err.Error()})
			}

			// If not the last attempt, wait before retrying
			if i < maxRetries-1 {
				time.Sleep(retryDelay)
				continue
			}

			// Last attempt failed, try hardcoded streams
			if logger != nil {
				logger.Warn("Failed to setup streams from config after retries, using hardcoded defaults",
					domain.Field{Key: "error", Value: lastErr.Error()})
			}

			for j := 0; j < maxRetries; j++ {
				if err := eventBus.setupDefaultStreams(); err != nil {
					lastErr = err
					if logger != nil {
						logger.Warn(fmt.Sprintf("Failed to setup default streams (attempt %d/%d)", j+1, maxRetries),
							domain.Field{Key: "error", Value: err.Error()})
					}
					if j < maxRetries-1 {
						time.Sleep(retryDelay)
						continue
					}
					eventBus.Close()
					return nil, fmt.Errorf("failed to setup streams after %d retries: %w", maxRetries, err)
				}
				break // Success
			}
			break
		}
		break // Success
	}

	// Start the periodic JetStream metrics collector so the Grafana NATS panels
	// (Stream Message Count, Active Consumers per Stream, etc.) get fresh data.
	// Without this, the gauges those panels read are never updated and the panels
	// render as "No data".
	collector := NewJetStreamMetricsCollector(eventBus, DefaultMetricsCollectorConfig(), logger)
	if err := collector.Start(); err != nil && logger != nil {
		logger.Warn("Failed to start JetStream metrics collector",
			domain.Field{Key: "error", Value: err.Error()})
	}
	eventBus.metricsCollector = collector

	return eventBus, nil
}

// waitForJetStreamReady waits for JetStream to be available and ready
func (bus *NATSEventBus) waitForJetStreamReady(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	retryInterval := 500 * time.Millisecond

	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

		// Try to get account info as a health check
		_, err := bus.js.AccountInfo(ctx)
		cancel()

		if err == nil {
			if bus.logger != nil {
				bus.logger.Info("JetStream is ready")
			}
			return nil
		}

		if bus.logger != nil {
			bus.logger.Debug("Waiting for JetStream to be ready",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "retry_in", Value: retryInterval.String()})
		}

		time.Sleep(retryInterval)
		// Exponential backoff, but cap at 3 seconds
		if retryInterval < 3*time.Second {
			retryInterval = retryInterval * 2
		}
	}

	return fmt.Errorf("JetStream not ready after %v timeout", timeout)
}

// Publish publishes a domain event to NATS JetStream
func (bus *NATSEventBus) Publish(ctx context.Context, event domain.DomainEvent) error {
	// Record start time for metrics
	startTime := time.Now()

	if event == nil {
		return fmt.Errorf("event cannot be nil")
	}

	eventType := event.GetEventType()
	var category string
	var streamName string

	// Start distributed trace span for publishing
	var span trace.Span
	if bus.tracer.IsEnabled() {
		ctx, span = bus.tracer.StartPublishSpan(ctx, event)
		defer bus.tracer.End(span)
	}

	// Check if event type is registered in the event registry
	if bus.eventRegistry != nil {
		if eventDef, err := bus.eventRegistry.GetEventType(eventType); err != nil {
			// Event not registered - log warning but continue for backward compatibility
			if bus.logger != nil {
				bus.logger.Warn("Publishing unregistered event type",
					domain.Field{Key: "event_type", Value: eventType},
					domain.Field{Key: "event_id", Value: event.GetEventID().String()})
			}
			category = "unknown"
			streamName = "unknown"
		} else {
			// Event is registered - log debug
			if bus.logger != nil {
				bus.logger.Debug("Publishing registered event type",
					domain.Field{Key: "event_type", Value: eventType},
					domain.Field{Key: "event_id", Value: event.GetEventID().String()})
			}
			category = eventDef.Category
			streamName = eventDef.StreamName
		}
	} else {
		category = "unknown"
		streamName = "unknown"
	}

	subject := bus.getEventSubject(event)

	// Add stream attributes to trace span
	if bus.tracer.IsEnabled() {
		bus.tracer.AddStreamAttributes(span, streamName, subject)
	}

	// Inject trace context into event envelope
	var traceContext map[string]string
	if bus.tracer.IsEnabled() {
		traceContext = bus.tracer.InjectIntoMetadata(ctx)
	}

	// Prepare the event payload
	eventPayload := EventEnvelope{
		EventID:       event.GetEventID(),
		EventType:     event.GetEventType(),
		AggregateID:   event.GetAggregateID(),
		AggregateType: event.GetAggregateType(),
		OccurredAt:    event.GetOccurredAt(),
		UserID:        event.GetUserID(),
		TenantID:      event.GetTenantID(),
		Payload:       event.GetPayload(),
		Version:       "1.0",
		TraceContext:  traceContext,
	}

	data, err := json.Marshal(eventPayload)
	if err != nil {
		// Record error in trace and metrics
		if bus.tracer.IsEnabled() {
			bus.tracer.RecordError(span, err, "Failed to marshal event")
		}
		if bus.metrics != nil {
			bus.metrics.RecordEventPublishError(eventType, "marshal_error")
		}
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Publish to JetStream with acknowledgment (for persistence). The event id is
	// the message id, so the stream stores each event once: it drops the Core NATS
	// copy below (a stream also captures plain publishes on its subjects) and a
	// re-publish of the same outbox row within the stream's duplicate window.
	msgID := event.GetEventID().String()
	pubAck, err := bus.js.Publish(ctx, subject, data, jetstream.WithMsgID(msgID))
	if err != nil {
		if bus.logger != nil {
			bus.logger.Error("Failed to publish event to JetStream",
				domain.Field{Key: "event_type", Value: event.GetEventType()},
				domain.Field{Key: "event_id", Value: event.GetEventID().String()},
				domain.Field{Key: "subject", Value: subject},
				domain.Field{Key: "error", Value: err.Error()})
		}
		// Record error in trace and metrics
		if bus.tracer.IsEnabled() {
			bus.tracer.RecordError(span, err, "Failed to publish to JetStream")
		}
		if bus.metrics != nil {
			bus.metrics.RecordEventPublishError(eventType, "jetstream_publish_error")
		}
		return fmt.Errorf("failed to publish event to JetStream: %w", err)
	}

	// Publish to Core NATS for WebSocket hub delivery.
	// The WebSocket hub subscribes to Core NATS subjects (not JetStream consumers).
	// JetStream js.Publish() does not reliably deliver to Core NATS subscribers
	// when streams have subject filtering, so we publish explicitly.
	// JetStream consumers are unaffected — they consume from the stream, not Core NATS.
	// Same message id: Core NATS subscribers receive it, the stream discards it as
	// a duplicate (without it, every event was stored and handled twice).
	coreMsg := &nats.Msg{Subject: subject, Data: data, Header: nats.Header{}}
	coreMsg.Header.Set(jetstream.MsgIDHeader, msgID)
	if err := bus.conn.PublishMsg(coreMsg); err != nil {
		if bus.logger != nil {
			bus.logger.Warn("Failed to publish event to Core NATS (WebSocket delivery may be affected)",
				domain.Field{Key: "subject", Value: subject},
				domain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Record success metrics
	duration := time.Since(startTime)
	if bus.metrics != nil {
		bus.metrics.RecordEventPublished(eventType, category, streamName, "success", duration, len(data))
	}

	if bus.logger != nil {
		bus.logger.Info("Event published successfully",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "event_id", Value: event.GetEventID().String()},
			domain.Field{Key: "subject", Value: subject},
			domain.Field{Key: "stream", Value: pubAck.Stream},
			domain.Field{Key: "sequence", Value: pubAck.Sequence})
	}

	return nil
}

// getEventSubject converts an event type to NATS subject format
func (bus *NATSEventBus) getEventSubject(event domain.DomainEvent) string {
	return bus.normalizeEventType(event.GetEventType())
}

// normalizeEventType converts event type to NATS subject format.
func (bus *NATSEventBus) normalizeEventType(eventType string) string {
	return EventSubject(eventType)
}

// EventSubject is the NATS subject an event type publishes on: a dot before each
// capital after the first character, then lowercase, so "PropertyRegistered" is
// "property.registered" and dotted types ("invoice.created") are unchanged.
// Subjects are case-sensitive and the stream subjects are lowercase, so without
// the lowercasing a CamelCase type matched no stream.
func EventSubject(eventType string) string {
	var b strings.Builder
	for i, char := range eventType {
		if i > 0 && char >= 'A' && char <= 'Z' {
			b.WriteByte('.')
		}
		b.WriteRune(char)
	}
	return strings.ToLower(b.String())
}

// getStreamForEventType determines which stream a subscriber's consumer lives on:
// the stream whose subjects take the event's subject, which is where JetStream
// stores it when it is published. The name-based guess below only covers a
// subject no stream takes. Without this, a type whose name matches none of the
// guesses (disbursement.paid) got its consumer on the default stream and never
// received an event.
func (bus *NATSEventBus) getStreamForEventType(eventType string) string {
	subject := bus.normalizeEventType(eventType)
	bus.streamsMu.RLock()
	names := make([]string, 0, len(bus.streams))
	for name := range bus.streams {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		st := bus.streams[name]
		if st == nil {
			continue
		}
		for _, pattern := range st.CachedInfo().Config.Subjects {
			if SubjectMatches(pattern, subject) {
				bus.streamsMu.RUnlock()
				return name
			}
		}
	}
	bus.streamsMu.RUnlock()
	return streamForEventTypeName(eventType)
}

// SubjectMatches reports whether a NATS subject pattern ("owner_advance.*",
// "schedule.*.triggered", "financial.>") takes the subject.
func SubjectMatches(pattern, subject string) bool {
	p, s := strings.Split(pattern, "."), strings.Split(subject, ".")
	for i, tok := range p {
		if tok == ">" {
			return len(s) > i
		}
		if i >= len(s) || (tok != "*" && tok != s[i]) {
			return false
		}
	}
	return len(p) == len(s)
}

// streamForEventTypeName guesses a stream from the event type's name.
func streamForEventTypeName(eventType string) string {
	switch {
	case contains(eventType, "messaging.", "announcement.", "message."):
		return "messaging-events"
	case contains(eventType, "activation_code."):
		return "activation-events"
	case contains(eventType, "owner."):
		return "owner-events"
	case contains(eventType, "kpi.", "kpi"):
		return "kpi-events"
	case contains(eventType, "import.", "import"):
		return "import-events"
	case contains(eventType, "tenant.", "tenant"):
		return "tenant-events"
	case contains(eventType, "shared."):
		return "shared-events"
	case contains(eventType, "maintenance."):
		return "maintenance-events"
	case contains(eventType, "rental.", "prospect.", "application.", "vetting.", "renter.", "bulk_import.", "document.", "lease."):
		return "rental-events"
	case contains(eventType, "property", "Property"):
		return "property-events"
	case contains(eventType, "listing", "Listing"):
		return "listing-events"
	case contains(eventType, "user", "User"):
		return "user-events"
	case contains(eventType, "role", "Role", "policy", "Policy", "authorization."):
		return "auth-events"
	case contains(eventType, "invoice", "Invoice", "payment", "Payment", "transaction", "Transaction", "commission", "Commission", "revenue", "Revenue", "financial", "Financial"):
		return "financial-events"
	default:
		return "property-events" // Default stream
	}
}

// contains checks if a string contains any of the given substrings
func contains(s string, substrings ...string) bool {
	for _, substr := range substrings {
		if len(s) >= len(substr) {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
		}
	}
	return false
}

// GetConnection returns the underlying NATS connection for advanced usage
func (bus *NATSEventBus) GetConnection() *nats.Conn {
	return bus.conn
}

// Close closes the NATS connection and cleans up resources
func (bus *NATSEventBus) Close() error {
	if bus.conn != nil && !bus.conn.IsClosed() {
		bus.conn.Close()
		if bus.logger != nil {
			bus.logger.Info("NATS EventBus closed")
		}
	}
	return nil
}

// GetEventRegistry returns the event registry for runtime event type management
func (bus *NATSEventBus) GetEventRegistry() *EventRegistry {
	return bus.eventRegistry
}

// GetMetrics returns the metrics instance for Prometheus integration
func (bus *NATSEventBus) GetMetrics() *NATSEventMetrics {
	return bus.metrics
}

// UpdateStreamMetrics updates Prometheus metrics with current stream statistics
func (bus *NATSEventBus) UpdateStreamMetrics(ctx context.Context) error {
	if bus.metrics == nil {
		return nil
	}

	bus.streamsMu.RLock()
	streamCount := len(bus.streams)

	// Update total stream count
	bus.metrics.SetStreamsActive(streamCount)

	// Update individual stream metrics
	for streamName, stream := range bus.streams {
		info, err := stream.Info(ctx)
		if err != nil {
			if bus.logger != nil {
				bus.logger.Warn("Failed to get stream info for metrics",
					domain.Field{Key: "stream", Value: streamName},
					domain.Field{Key: "error", Value: err.Error()})
			}
			continue
		}

		// Update stream-specific metrics
		var oldestMsgAge time.Duration
		if info.State.FirstTime.Unix() > 0 {
			oldestMsgAge = time.Since(info.State.FirstTime)
		}

		bus.metrics.UpdateStreamMetrics(
			streamName,
			info.State.Msgs,
			uint64(info.State.Consumers),
			info.State.Bytes,
			oldestMsgAge,
		)
	}
	bus.streamsMu.RUnlock()

	return nil
}

// EventEnvelope represents the structure of events in NATS messages
type EventEnvelope struct {
	EventID       domain.ID         `json:"event_id"`
	EventType     string            `json:"event_type"`
	AggregateID   domain.ID         `json:"aggregate_id"`
	AggregateType string            `json:"aggregate_type"`
	OccurredAt    time.Time         `json:"occurred_at"`
	UserID        domain.ID         `json:"user_id"`
	TenantID      domain.ID         `json:"tenant_id"`
	Payload       interface{}       `json:"payload"`
	Version       string            `json:"version"`
	TraceContext  map[string]string `json:"trace_context,omitempty"` // Distributed tracing context
}

// DomainEventImpl is a simple implementation of DomainEvent for deserialization
type DomainEventImpl struct {
	EventID       domain.ID   `json:"event_id"`
	EventType     string      `json:"event_type"`
	AggregateID   domain.ID   `json:"aggregate_id"`
	AggregateType string      `json:"aggregate_type"`
	OccurredAt    time.Time   `json:"occurred_at"`
	UserID        domain.ID   `json:"user_id"`
	TenantID      domain.ID   `json:"tenant_id"`
	Payload       interface{} `json:"payload"`
}

func (e *DomainEventImpl) GetEventID() domain.ID     { return e.EventID }
func (e *DomainEventImpl) GetEventType() string      { return e.EventType }
func (e *DomainEventImpl) GetAggregateID() domain.ID { return e.AggregateID }
func (e *DomainEventImpl) GetAggregateType() string  { return e.AggregateType }
func (e *DomainEventImpl) GetOccurredAt() time.Time  { return e.OccurredAt }
func (e *DomainEventImpl) GetUserID() domain.ID      { return e.UserID }
func (e *DomainEventImpl) GetTenantID() domain.ID    { return e.TenantID }
func (e *DomainEventImpl) GetPayload() interface{}   { return e.Payload }
