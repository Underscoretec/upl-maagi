package events

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// NATSEventMetrics holds all NATS event-related Prometheus metrics
type NATSEventMetrics struct {
	// Event publishing metrics
	EventsPublishedTotal   *prometheus.CounterVec
	EventPublishDuration   *prometheus.HistogramVec
	EventPublishErrors     *prometheus.CounterVec
	EventPublishSize       *prometheus.HistogramVec

	// Event consumption metrics
	EventsConsumedTotal       *prometheus.CounterVec
	EventConsumptionDuration  *prometheus.HistogramVec
	EventConsumptionErrors    *prometheus.CounterVec
	EventConsumptionLag       *prometheus.GaugeVec

	// Stream health metrics
	StreamsActive             prometheus.Gauge
	StreamMessagesTotal       *prometheus.GaugeVec
	StreamConsumersActive     *prometheus.GaugeVec
	StreamBytesTotal          *prometheus.GaugeVec
	StreamMessagesAge         *prometheus.GaugeVec

	// Registry metrics
	EventTypesRegistered      prometheus.Gauge
	EventCategoriesTotal      prometheus.Gauge
	RegistryOperationsTotal   *prometheus.CounterVec

	// JetStream connection metrics
	JetStreamConnected        prometheus.Gauge
	JetStreamConnectionErrors *prometheus.CounterVec
	JetStreamReconnects       prometheus.Counter

	// Inbox/Outbox pattern metrics
	InboxMessagesTotal        *prometheus.CounterVec
	InboxProcessingDuration   *prometheus.HistogramVec
	OutboxMessagesTotal       *prometheus.CounterVec
	OutboxProcessingDuration  *prometheus.HistogramVec

	// DLQ gauge — polled every 30s by the outbox processor's deadLetterGaugeLoop.
	// Alert threshold: outbox_dead_letter_count > 0 for 5 minutes.
	OutboxDeadLetterCount prometheus.Gauge

	// Performance metrics
	EventBatchSize            *prometheus.HistogramVec
	AckLatency                *prometheus.HistogramVec
}

// Custom registry for event metrics
var (
	eventMetricsRegistry *prometheus.Registry
	eventRegistryOnce    sync.Once
	globalEventMetrics   *NATSEventMetrics
	eventMetricsOnce     sync.Once
)

// getEventMetricsRegistry returns a singleton custom registry for event metrics
func getEventMetricsRegistry() *prometheus.Registry {
	eventRegistryOnce.Do(func() {
		eventMetricsRegistry = prometheus.NewRegistry()
	})
	return eventMetricsRegistry
}

// NewNATSEventMetrics creates and registers all NATS event Prometheus metrics
func NewNATSEventMetrics() *NATSEventMetrics {
	registry := getEventMetricsRegistry()

	// Event publishing metrics
	eventsPublishedTotal := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "published_total",
			Help:      "Total number of NATS events published",
		},
		[]string{"event_type", "category", "stream", "status"},
	)

	eventPublishDuration := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "publish_duration_seconds",
			Help:      "Duration of NATS event publishing in seconds",
			Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
		},
		[]string{"event_type", "category", "stream"},
	)

	eventPublishErrors := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "publish_errors_total",
			Help:      "Total number of NATS event publishing errors",
		},
		[]string{"event_type", "error_type"},
	)

	eventPublishSize := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "publish_size_bytes",
			Help:      "Size of published events in bytes",
			Buckets:   []float64{100, 500, 1024, 5120, 10240, 51200, 102400},
		},
		[]string{"event_type", "category"},
	)

	// Event consumption metrics
	eventsConsumedTotal := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "consumed_total",
			Help:      "Total number of NATS events consumed",
		},
		[]string{"event_type", "consumer_group", "status"},
	)

	eventConsumptionDuration := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "consumption_duration_seconds",
			Help:      "Duration of NATS event consumption in seconds",
			Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 5},
		},
		[]string{"event_type", "consumer_group"},
	)

	eventConsumptionErrors := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "consumption_errors_total",
			Help:      "Total number of NATS event consumption errors",
		},
		[]string{"event_type", "consumer_group", "error_type"},
	)

	eventConsumptionLag := promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "consumption_lag_seconds",
			Help:      "Lag between event publishing and consumption in seconds",
		},
		[]string{"event_type", "consumer_group"},
	)

	// Stream health metrics
	streamsActive := promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "streams",
			Name:      "active_total",
			Help:      "Number of active NATS JetStream streams",
		},
	)

	streamMessagesTotal := promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "streams",
			Name:      "messages_total",
			Help:      "Total number of messages in stream",
		},
		[]string{"stream_name"},
	)

	streamConsumersActive := promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "streams",
			Name:      "consumers_active",
			Help:      "Number of active consumers for stream",
		},
		[]string{"stream_name"},
	)

	streamBytesTotal := promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "streams",
			Name:      "bytes_total",
			Help:      "Total bytes stored in stream",
		},
		[]string{"stream_name"},
	)

	streamMessagesAge := promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "streams",
			Name:      "messages_age_seconds",
			Help:      "Age of oldest message in stream in seconds",
		},
		[]string{"stream_name"},
	)

	// Registry metrics
	eventTypesRegistered := promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "registry",
			Name:      "event_types_registered_total",
			Help:      "Total number of registered event types",
		},
	)

	eventCategoriesTotal := promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "registry",
			Name:      "event_categories_total",
			Help:      "Total number of event categories",
		},
	)

	registryOperationsTotal := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "registry",
			Name:      "operations_total",
			Help:      "Total number of registry operations",
		},
		[]string{"operation", "status"},
	)

	// JetStream connection metrics
	jetStreamConnected := promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "jetstream",
			Name:      "connected",
			Help:      "Whether JetStream is currently connected (1) or not (0)",
		},
	)

	jetStreamConnectionErrors := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "jetstream",
			Name:      "connection_errors_total",
			Help:      "Total number of JetStream connection errors",
		},
		[]string{"error_type"},
	)

	jetStreamReconnects := promauto.With(registry).NewCounter(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "jetstream",
			Name:      "reconnects_total",
			Help:      "Total number of JetStream reconnections",
		},
	)

	// Inbox/Outbox pattern metrics
	inboxMessagesTotal := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "inbox",
			Name:      "messages_total",
			Help:      "Total number of inbox messages processed",
		},
		[]string{"event_type", "status"},
	)

	inboxProcessingDuration := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "inbox",
			Name:      "processing_duration_seconds",
			Help:      "Duration of inbox message processing in seconds",
			Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 5, 10},
		},
		[]string{"event_type"},
	)

	outboxMessagesTotal := promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "nats",
			Subsystem: "outbox",
			Name:      "messages_total",
			Help:      "Total number of outbox messages processed",
		},
		[]string{"event_type", "status"},
	)

	outboxProcessingDuration := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "outbox",
			Name:      "processing_duration_seconds",
			Help:      "Duration of outbox message processing in seconds",
			Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 5, 10},
		},
		[]string{"event_type"},
	)

	// DLQ gauge — updated every 30s by the outbox processor's deadLetterGaugeLoop.
	// Namespace follows the nats_ convention used by all metrics in this registry.
	outboxDeadLetterCount := promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: "nats",
			Subsystem: "outbox",
			Name:      "dead_letter_count",
			Help:      "Current number of outbox events in dead_letter status. Alert if > 0 for 5 minutes.",
		},
	)

	// Performance metrics
	eventBatchSize := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "batch_size",
			Help:      "Size of event batches",
			Buckets:   []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000},
		},
		[]string{"operation"},
	)

	ackLatency := promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "nats",
			Subsystem: "events",
			Name:      "ack_latency_seconds",
			Help:      "Latency between event publish and acknowledgment in seconds",
			Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
		},
		[]string{"event_type", "stream"},
	)

	return &NATSEventMetrics{
		EventsPublishedTotal:      eventsPublishedTotal,
		EventPublishDuration:      eventPublishDuration,
		EventPublishErrors:        eventPublishErrors,
		EventPublishSize:          eventPublishSize,
		EventsConsumedTotal:       eventsConsumedTotal,
		EventConsumptionDuration:  eventConsumptionDuration,
		EventConsumptionErrors:    eventConsumptionErrors,
		EventConsumptionLag:       eventConsumptionLag,
		StreamsActive:             streamsActive,
		StreamMessagesTotal:       streamMessagesTotal,
		StreamConsumersActive:     streamConsumersActive,
		StreamBytesTotal:          streamBytesTotal,
		StreamMessagesAge:         streamMessagesAge,
		EventTypesRegistered:      eventTypesRegistered,
		EventCategoriesTotal:      eventCategoriesTotal,
		RegistryOperationsTotal:   registryOperationsTotal,
		JetStreamConnected:        jetStreamConnected,
		JetStreamConnectionErrors: jetStreamConnectionErrors,
		JetStreamReconnects:       jetStreamReconnects,
		InboxMessagesTotal:        inboxMessagesTotal,
		InboxProcessingDuration:   inboxProcessingDuration,
		OutboxMessagesTotal:       outboxMessagesTotal,
		OutboxProcessingDuration:  outboxProcessingDuration,
		OutboxDeadLetterCount:     outboxDeadLetterCount,
		EventBatchSize:            eventBatchSize,
		AckLatency:                ackLatency,
	}
}

// GetGlobalEventMetrics returns the global event metrics instance
func GetGlobalEventMetrics() *NATSEventMetrics {
	eventMetricsOnce.Do(func() {
		globalEventMetrics = NewNATSEventMetrics()
	})
	return globalEventMetrics
}

// Helper methods for recording metrics with nil-safety

// RecordEventPublished records a published event with timing
func (m *NATSEventMetrics) RecordEventPublished(eventType, category, stream, status string, duration time.Duration, sizeBytes int) {
	if m.EventsPublishedTotal != nil {
		m.EventsPublishedTotal.WithLabelValues(eventType, category, stream, status).Inc()
	}
	if m.EventPublishDuration != nil {
		m.EventPublishDuration.WithLabelValues(eventType, category, stream).Observe(duration.Seconds())
	}
	if m.EventPublishSize != nil && sizeBytes > 0 {
		m.EventPublishSize.WithLabelValues(eventType, category).Observe(float64(sizeBytes))
	}
}

// RecordEventPublishError records an event publishing error
func (m *NATSEventMetrics) RecordEventPublishError(eventType, errorType string) {
	if m.EventPublishErrors != nil {
		m.EventPublishErrors.WithLabelValues(eventType, errorType).Inc()
	}
}

// RecordEventConsumed records a consumed event with timing
func (m *NATSEventMetrics) RecordEventConsumed(eventType, consumerGroup, status string, duration time.Duration) {
	if m.EventsConsumedTotal != nil {
		m.EventsConsumedTotal.WithLabelValues(eventType, consumerGroup, status).Inc()
	}
	if m.EventConsumptionDuration != nil {
		m.EventConsumptionDuration.WithLabelValues(eventType, consumerGroup).Observe(duration.Seconds())
	}
}

// RecordEventConsumptionError records an event consumption error
func (m *NATSEventMetrics) RecordEventConsumptionError(eventType, consumerGroup, errorType string) {
	if m.EventConsumptionErrors != nil {
		m.EventConsumptionErrors.WithLabelValues(eventType, consumerGroup, errorType).Inc()
	}
}

// RecordEventConsumptionLag records the lag between publishing and consumption
func (m *NATSEventMetrics) RecordEventConsumptionLag(eventType, consumerGroup string, lagSeconds float64) {
	if m.EventConsumptionLag != nil {
		m.EventConsumptionLag.WithLabelValues(eventType, consumerGroup).Set(lagSeconds)
	}
}

// UpdateStreamMetrics updates stream health metrics
func (m *NATSEventMetrics) UpdateStreamMetrics(streamName string, messages, consumers, bytes uint64, oldestMsgAge time.Duration) {
	if m.StreamMessagesTotal != nil {
		m.StreamMessagesTotal.WithLabelValues(streamName).Set(float64(messages))
	}
	if m.StreamConsumersActive != nil {
		m.StreamConsumersActive.WithLabelValues(streamName).Set(float64(consumers))
	}
	if m.StreamBytesTotal != nil {
		m.StreamBytesTotal.WithLabelValues(streamName).Set(float64(bytes))
	}
	if m.StreamMessagesAge != nil {
		m.StreamMessagesAge.WithLabelValues(streamName).Set(oldestMsgAge.Seconds())
	}
}

// SetStreamsActive sets the total number of active streams
func (m *NATSEventMetrics) SetStreamsActive(count int) {
	if m.StreamsActive != nil {
		m.StreamsActive.Set(float64(count))
	}
}

// UpdateRegistryMetrics updates event registry metrics
func (m *NATSEventMetrics) UpdateRegistryMetrics(eventTypesCount, categoriesCount int) {
	if m.EventTypesRegistered != nil {
		m.EventTypesRegistered.Set(float64(eventTypesCount))
	}
	if m.EventCategoriesTotal != nil {
		m.EventCategoriesTotal.Set(float64(categoriesCount))
	}
}

// RecordRegistryOperation records a registry operation
func (m *NATSEventMetrics) RecordRegistryOperation(operation, status string) {
	if m.RegistryOperationsTotal != nil {
		m.RegistryOperationsTotal.WithLabelValues(operation, status).Inc()
	}
}

// SetJetStreamConnected sets the JetStream connection status
func (m *NATSEventMetrics) SetJetStreamConnected(connected bool) {
	if m.JetStreamConnected != nil {
		value := 0.0
		if connected {
			value = 1.0
		}
		m.JetStreamConnected.Set(value)
	}
}

// RecordJetStreamConnectionError records a JetStream connection error
func (m *NATSEventMetrics) RecordJetStreamConnectionError(errorType string) {
	if m.JetStreamConnectionErrors != nil {
		m.JetStreamConnectionErrors.WithLabelValues(errorType).Inc()
	}
}

// RecordJetStreamReconnect records a JetStream reconnection
func (m *NATSEventMetrics) RecordJetStreamReconnect() {
	if m.JetStreamReconnects != nil {
		m.JetStreamReconnects.Inc()
	}
}

// RecordInboxMessage records an inbox message with processing duration
func (m *NATSEventMetrics) RecordInboxMessage(eventType, status string, duration time.Duration) {
	if m.InboxMessagesTotal != nil {
		m.InboxMessagesTotal.WithLabelValues(eventType, status).Inc()
	}
	if m.InboxProcessingDuration != nil {
		m.InboxProcessingDuration.WithLabelValues(eventType).Observe(duration.Seconds())
	}
}

// RecordOutboxMessage records an outbox message with processing duration
func (m *NATSEventMetrics) RecordOutboxMessage(eventType, status string, duration time.Duration) {
	if m.OutboxMessagesTotal != nil {
		m.OutboxMessagesTotal.WithLabelValues(eventType, status).Inc()
	}
	if m.OutboxProcessingDuration != nil {
		m.OutboxProcessingDuration.WithLabelValues(eventType).Observe(duration.Seconds())
	}
}

// RecordEventBatchSize records the size of an event batch
func (m *NATSEventMetrics) RecordEventBatchSize(operation string, size int) {
	if m.EventBatchSize != nil {
		m.EventBatchSize.WithLabelValues(operation).Observe(float64(size))
	}
}

// RecordAckLatency records the latency between publish and acknowledgment
func (m *NATSEventMetrics) RecordAckLatency(eventType, stream string, latency time.Duration) {
	if m.AckLatency != nil {
		m.AckLatency.WithLabelValues(eventType, stream).Observe(latency.Seconds())
	}
}

// SetOutboxDeadLetterCount updates the outbox_dead_letter_count gauge.
// Called every 30s by the outbox processor's deadLetterGaugeLoop.
func (m *NATSEventMetrics) SetOutboxDeadLetterCount(count float64) {
	if m.OutboxDeadLetterCount != nil {
		m.OutboxDeadLetterCount.Set(count)
	}
}

// GetRegistry returns the custom Prometheus registry for event metrics
func (m *NATSEventMetrics) GetRegistry() *prometheus.Registry {
	return getEventMetricsRegistry()
}

// GetMetricsStats returns statistics about the metrics system
func (m *NATSEventMetrics) GetMetricsStats() map[string]interface{} {
	families, err := getEventMetricsRegistry().Gather()
	if err != nil {
		return map[string]interface{}{
			"enabled":       true,
			"metrics_count": 0,
			"error":         err.Error(),
		}
	}

	return map[string]interface{}{
		"enabled":       true,
		"metrics_count": len(families),
		"registry":      "custom",
	}
}
