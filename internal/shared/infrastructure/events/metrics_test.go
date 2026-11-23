package events

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createTestMetrics creates a new metrics instance with a fresh registry for testing
func createTestMetrics() *NATSEventMetrics {
	// Create a fresh registry for this test
	testRegistry := prometheus.NewRegistry()

	// Manually create metrics using the test registry (similar to NewNATSEventMetrics but with test registry)
	return &NATSEventMetrics{
		EventsPublishedTotal: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "published_total",
				Help:      "Total number of NATS events published",
			},
			[]string{"event_type", "category", "stream", "status"},
		),
		EventPublishDuration: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "publish_duration_seconds",
				Help:      "Duration of NATS event publishing in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
			},
			[]string{"event_type", "category", "stream"},
		),
		EventPublishErrors: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "publish_errors_total",
				Help:      "Total number of NATS event publishing errors",
			},
			[]string{"event_type", "error_type"},
		),
		EventPublishSize: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "publish_size_bytes",
				Help:      "Size of published events in bytes",
				Buckets:   []float64{100, 500, 1024, 5120, 10240, 51200, 102400},
			},
			[]string{"event_type", "category"},
		),
		EventsConsumedTotal: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "consumed_total",
				Help:      "Total number of NATS events consumed",
			},
			[]string{"event_type", "consumer_group", "status"},
		),
		EventConsumptionDuration: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "consumption_duration_seconds",
				Help:      "Duration of NATS event consumption in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 5},
			},
			[]string{"event_type", "consumer_group"},
		),
		EventConsumptionErrors: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "consumption_errors_total",
				Help:      "Total number of NATS event consumption errors",
			},
			[]string{"event_type", "consumer_group", "error_type"},
		),
		EventConsumptionLag: promauto.With(testRegistry).NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "consumption_lag_seconds",
				Help:      "Lag between event publishing and consumption in seconds",
			},
			[]string{"event_type", "consumer_group"},
		),
		StreamsActive: promauto.With(testRegistry).NewGauge(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "streams",
				Name:      "active_total",
				Help:      "Number of active NATS JetStream streams",
			},
		),
		StreamMessagesTotal: promauto.With(testRegistry).NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "streams",
				Name:      "messages_total",
				Help:      "Total number of messages in stream",
			},
			[]string{"stream_name"},
		),
		StreamConsumersActive: promauto.With(testRegistry).NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "streams",
				Name:      "consumers_active",
				Help:      "Number of active consumers for stream",
			},
			[]string{"stream_name"},
		),
		StreamBytesTotal: promauto.With(testRegistry).NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "streams",
				Name:      "bytes_total",
				Help:      "Total bytes stored in stream",
			},
			[]string{"stream_name"},
		),
		StreamMessagesAge: promauto.With(testRegistry).NewGaugeVec(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "streams",
				Name:      "messages_age_seconds",
				Help:      "Age of oldest message in stream in seconds",
			},
			[]string{"stream_name"},
		),
		EventTypesRegistered: promauto.With(testRegistry).NewGauge(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "registry",
				Name:      "event_types_registered_total",
				Help:      "Total number of registered event types",
			},
		),
		EventCategoriesTotal: promauto.With(testRegistry).NewGauge(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "registry",
				Name:      "event_categories_total",
				Help:      "Total number of event categories",
			},
		),
		RegistryOperationsTotal: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "registry",
				Name:      "operations_total",
				Help:      "Total number of registry operations",
			},
			[]string{"operation", "status"},
		),
		JetStreamConnected: promauto.With(testRegistry).NewGauge(
			prometheus.GaugeOpts{
				Namespace: "nats",
				Subsystem: "jetstream",
				Name:      "connected",
				Help:      "Whether JetStream is currently connected (1) or not (0)",
			},
		),
		JetStreamConnectionErrors: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "jetstream",
				Name:      "connection_errors_total",
				Help:      "Total number of JetStream connection errors",
			},
			[]string{"error_type"},
		),
		JetStreamReconnects: promauto.With(testRegistry).NewCounter(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "jetstream",
				Name:      "reconnects_total",
				Help:      "Total number of JetStream reconnections",
			},
		),
		InboxMessagesTotal: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "inbox",
				Name:      "messages_total",
				Help:      "Total number of inbox messages processed",
			},
			[]string{"event_type", "status"},
		),
		InboxProcessingDuration: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "inbox",
				Name:      "processing_duration_seconds",
				Help:      "Duration of inbox message processing in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 5, 10},
			},
			[]string{"event_type"},
		),
		OutboxMessagesTotal: promauto.With(testRegistry).NewCounterVec(
			prometheus.CounterOpts{
				Namespace: "nats",
				Subsystem: "outbox",
				Name:      "messages_total",
				Help:      "Total number of outbox messages processed",
			},
			[]string{"event_type", "status"},
		),
		OutboxProcessingDuration: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "outbox",
				Name:      "processing_duration_seconds",
				Help:      "Duration of outbox message processing in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 5, 10},
			},
			[]string{"event_type"},
		),
		EventBatchSize: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "batch_size",
				Help:      "Size of event batches",
				Buckets:   []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000},
			},
			[]string{"operation"},
		),
		AckLatency: promauto.With(testRegistry).NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: "nats",
				Subsystem: "events",
				Name:      "ack_latency_seconds",
				Help:      "Latency between event publish and acknowledgment in seconds",
				Buckets:   []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1},
			},
			[]string{"event_type", "stream"},
		),
	}
}

func TestNewNATSEventMetrics(t *testing.T) {
	metrics := createTestMetrics()

	assert.NotNil(t, metrics)
	assert.NotNil(t, metrics.EventsPublishedTotal)
	assert.NotNil(t, metrics.EventPublishDuration)
	assert.NotNil(t, metrics.EventPublishErrors)
	assert.NotNil(t, metrics.EventPublishSize)
	assert.NotNil(t, metrics.EventsConsumedTotal)
	assert.NotNil(t, metrics.EventConsumptionDuration)
	assert.NotNil(t, metrics.EventConsumptionErrors)
	assert.NotNil(t, metrics.EventConsumptionLag)
	assert.NotNil(t, metrics.StreamsActive)
	assert.NotNil(t, metrics.StreamMessagesTotal)
	assert.NotNil(t, metrics.StreamConsumersActive)
	assert.NotNil(t, metrics.StreamBytesTotal)
	assert.NotNil(t, metrics.StreamMessagesAge)
	assert.NotNil(t, metrics.EventTypesRegistered)
	assert.NotNil(t, metrics.EventCategoriesTotal)
	assert.NotNil(t, metrics.RegistryOperationsTotal)
	assert.NotNil(t, metrics.JetStreamConnected)
	assert.NotNil(t, metrics.JetStreamConnectionErrors)
	assert.NotNil(t, metrics.JetStreamReconnects)
	assert.NotNil(t, metrics.InboxMessagesTotal)
	assert.NotNil(t, metrics.InboxProcessingDuration)
	assert.NotNil(t, metrics.OutboxMessagesTotal)
	assert.NotNil(t, metrics.OutboxProcessingDuration)
	assert.NotNil(t, metrics.EventBatchSize)
	assert.NotNil(t, metrics.AckLatency)
}

func TestGetGlobalEventMetrics(t *testing.T) {
	metrics1 := GetGlobalEventMetrics()
	metrics2 := GetGlobalEventMetrics()

	assert.NotNil(t, metrics1)
	assert.NotNil(t, metrics2)
	// Should return the same instance (singleton pattern)
	assert.Equal(t, metrics1, metrics2)
}

func TestRecordEventPublished(t *testing.T) {
	metrics := createTestMetrics()

	// Record an event
	metrics.RecordEventPublished("user.created", "user", "user-events", "success", 10*time.Millisecond, 1024)

	// Verify counter increased
	count := testutil.CollectAndCount(metrics.EventsPublishedTotal)
	assert.Equal(t, 1, count)

	// Verify we can get the metric value
	value := testutil.ToFloat64(metrics.EventsPublishedTotal.WithLabelValues("user.created", "user", "user-events", "success"))
	assert.Equal(t, 1.0, value)
}

func TestRecordEventPublishError(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordEventPublishError("user.created", "timeout")

	count := testutil.CollectAndCount(metrics.EventPublishErrors)
	assert.Equal(t, 1, count)

	value := testutil.ToFloat64(metrics.EventPublishErrors.WithLabelValues("user.created", "timeout"))
	assert.Equal(t, 1.0, value)
}

func TestRecordEventConsumed(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordEventConsumed("user.created", "user-consumer", "success", 15*time.Millisecond)

	count := testutil.CollectAndCount(metrics.EventsConsumedTotal)
	assert.Equal(t, 1, count)

	value := testutil.ToFloat64(metrics.EventsConsumedTotal.WithLabelValues("user.created", "user-consumer", "success"))
	assert.Equal(t, 1.0, value)
}

func TestRecordEventConsumptionError(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordEventConsumptionError("user.created", "user-consumer", "validation_error")

	count := testutil.CollectAndCount(metrics.EventConsumptionErrors)
	assert.Equal(t, 1, count)

	value := testutil.ToFloat64(metrics.EventConsumptionErrors.WithLabelValues("user.created", "user-consumer", "validation_error"))
	assert.Equal(t, 1.0, value)
}

func TestRecordEventConsumptionLag(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordEventConsumptionLag("user.created", "user-consumer", 5.5)

	value := testutil.ToFloat64(metrics.EventConsumptionLag.WithLabelValues("user.created", "user-consumer"))
	assert.Equal(t, 5.5, value)
}

func TestUpdateStreamMetrics(t *testing.T) {
	metrics := createTestMetrics()

	streamName := "user-events"
	messages := uint64(1000)
	consumers := uint64(3)
	bytes := uint64(1024000)
	oldestMsgAge := 30 * time.Second

	metrics.UpdateStreamMetrics(streamName, messages, consumers, bytes, oldestMsgAge)

	msgCount := testutil.ToFloat64(metrics.StreamMessagesTotal.WithLabelValues(streamName))
	assert.Equal(t, 1000.0, msgCount)

	consumerCount := testutil.ToFloat64(metrics.StreamConsumersActive.WithLabelValues(streamName))
	assert.Equal(t, 3.0, consumerCount)

	byteCount := testutil.ToFloat64(metrics.StreamBytesTotal.WithLabelValues(streamName))
	assert.Equal(t, 1024000.0, byteCount)

	ageSeconds := testutil.ToFloat64(metrics.StreamMessagesAge.WithLabelValues(streamName))
	assert.Equal(t, 30.0, ageSeconds)
}

func TestSetStreamsActive(t *testing.T) {
	metrics := createTestMetrics()

	metrics.SetStreamsActive(5)

	value := testutil.ToFloat64(metrics.StreamsActive)
	assert.Equal(t, 5.0, value)
}

func TestUpdateRegistryMetrics(t *testing.T) {
	metrics := createTestMetrics()

	metrics.UpdateRegistryMetrics(113, 10)

	eventTypes := testutil.ToFloat64(metrics.EventTypesRegistered)
	assert.Equal(t, 113.0, eventTypes)

	categories := testutil.ToFloat64(metrics.EventCategoriesTotal)
	assert.Equal(t, 10.0, categories)
}

func TestRecordRegistryOperation(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordRegistryOperation("register", "success")
	metrics.RecordRegistryOperation("register", "success")
	metrics.RecordRegistryOperation("get", "success")

	registerCount := testutil.ToFloat64(metrics.RegistryOperationsTotal.WithLabelValues("register", "success"))
	assert.Equal(t, 2.0, registerCount)

	getCount := testutil.ToFloat64(metrics.RegistryOperationsTotal.WithLabelValues("get", "success"))
	assert.Equal(t, 1.0, getCount)
}

func TestSetJetStreamConnected(t *testing.T) {
	metrics := createTestMetrics()

	// Test connected
	metrics.SetJetStreamConnected(true)
	value := testutil.ToFloat64(metrics.JetStreamConnected)
	assert.Equal(t, 1.0, value)

	// Test disconnected
	metrics.SetJetStreamConnected(false)
	value = testutil.ToFloat64(metrics.JetStreamConnected)
	assert.Equal(t, 0.0, value)
}

func TestRecordJetStreamConnectionError(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordJetStreamConnectionError("timeout")
	metrics.RecordJetStreamConnectionError("timeout")
	metrics.RecordJetStreamConnectionError("connection_refused")

	timeoutCount := testutil.ToFloat64(metrics.JetStreamConnectionErrors.WithLabelValues("timeout"))
	assert.Equal(t, 2.0, timeoutCount)

	refusedCount := testutil.ToFloat64(metrics.JetStreamConnectionErrors.WithLabelValues("connection_refused"))
	assert.Equal(t, 1.0, refusedCount)
}

func TestRecordJetStreamReconnect(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordJetStreamReconnect()
	metrics.RecordJetStreamReconnect()
	metrics.RecordJetStreamReconnect()

	value := testutil.ToFloat64(metrics.JetStreamReconnects)
	assert.Equal(t, 3.0, value)
}

func TestRecordInboxMessage(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordInboxMessage("user.created", "success", 50*time.Millisecond)

	count := testutil.CollectAndCount(metrics.InboxMessagesTotal)
	assert.Equal(t, 1, count)

	value := testutil.ToFloat64(metrics.InboxMessagesTotal.WithLabelValues("user.created", "success"))
	assert.Equal(t, 1.0, value)
}

func TestRecordOutboxMessage(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordOutboxMessage("user.created", "success", 25*time.Millisecond)

	count := testutil.CollectAndCount(metrics.OutboxMessagesTotal)
	assert.Equal(t, 1, count)

	value := testutil.ToFloat64(metrics.OutboxMessagesTotal.WithLabelValues("user.created", "success"))
	assert.Equal(t, 1.0, value)
}

func TestRecordEventBatchSize(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordEventBatchSize("publish", 10)
	metrics.RecordEventBatchSize("publish", 25)

	count := testutil.CollectAndCount(metrics.EventBatchSize)
	assert.Equal(t, 1, count) // One metric family
}

func TestRecordAckLatency(t *testing.T) {
	metrics := createTestMetrics()

	metrics.RecordAckLatency("user.created", "user-events", 5*time.Millisecond)

	count := testutil.CollectAndCount(metrics.AckLatency)
	assert.Equal(t, 1, count)
}

func TestGetRegistry(t *testing.T) {
	metrics := createTestMetrics()

	registry := metrics.GetRegistry()
	assert.NotNil(t, registry)

	// Verify it's the same registry used internally
	registry2 := getEventMetricsRegistry()
	assert.Equal(t, registry, registry2)
}

func TestGetMetricsStats(t *testing.T) {
	metrics := createTestMetrics()

	stats := metrics.GetMetricsStats()
	assert.NotNil(t, stats)

	// Verify expected fields
	enabled, ok := stats["enabled"].(bool)
	assert.True(t, ok)
	assert.True(t, enabled)

	metricsCount, ok := stats["metrics_count"].(int)
	assert.True(t, ok)
	assert.Greater(t, metricsCount, 0)

	registry, ok := stats["registry"].(string)
	assert.True(t, ok)
	assert.Equal(t, "custom", registry)
}

func TestNilSafetyRecordEventPublished(t *testing.T) {
	// Create metrics instance with nil values
	metrics := &NATSEventMetrics{}

	// Should not panic
	require.NotPanics(t, func() {
		metrics.RecordEventPublished("test.event", "test", "test-stream", "success", 10*time.Millisecond, 1024)
	})
}

func TestNilSafetyAllMethods(t *testing.T) {
	// Create metrics instance with nil values
	metrics := &NATSEventMetrics{}

	// Test all methods for nil safety
	require.NotPanics(t, func() {
		metrics.RecordEventPublished("test", "test", "test", "success", time.Millisecond, 100)
		metrics.RecordEventPublishError("test", "error")
		metrics.RecordEventConsumed("test", "consumer", "success", time.Millisecond)
		metrics.RecordEventConsumptionError("test", "consumer", "error")
		metrics.RecordEventConsumptionLag("test", "consumer", 1.0)
		metrics.UpdateStreamMetrics("stream", 1, 1, 1, time.Second)
		metrics.SetStreamsActive(1)
		metrics.UpdateRegistryMetrics(1, 1)
		metrics.RecordRegistryOperation("op", "status")
		metrics.SetJetStreamConnected(true)
		metrics.RecordJetStreamConnectionError("error")
		metrics.RecordJetStreamReconnect()
		metrics.RecordInboxMessage("test", "success", time.Millisecond)
		metrics.RecordOutboxMessage("test", "success", time.Millisecond)
		metrics.RecordEventBatchSize("op", 10)
		metrics.RecordAckLatency("test", "stream", time.Millisecond)
	})
}

func TestMultipleEventPublishing(t *testing.T) {
	metrics := createTestMetrics()

	// Publish multiple events
	for i := 0; i < 10; i++ {
		metrics.RecordEventPublished("user.created", "user", "user-events", "success", 10*time.Millisecond, 1024)
	}

	value := testutil.ToFloat64(metrics.EventsPublishedTotal.WithLabelValues("user.created", "user", "user-events", "success"))
	assert.Equal(t, 10.0, value)
}

func TestMultipleEventTypes(t *testing.T) {
	metrics := createTestMetrics()

	// Publish different event types
	metrics.RecordEventPublished("user.created", "user", "user-events", "success", 10*time.Millisecond, 1024)
	metrics.RecordEventPublished("user.updated", "user", "user-events", "success", 10*time.Millisecond, 1024)
	metrics.RecordEventPublished("user.deleted", "user", "user-events", "success", 10*time.Millisecond, 1024)

	// Each should have count of 1
	createdCount := testutil.ToFloat64(metrics.EventsPublishedTotal.WithLabelValues("user.created", "user", "user-events", "success"))
	assert.Equal(t, 1.0, createdCount)

	updatedCount := testutil.ToFloat64(metrics.EventsPublishedTotal.WithLabelValues("user.updated", "user", "user-events", "success"))
	assert.Equal(t, 1.0, updatedCount)

	deletedCount := testutil.ToFloat64(metrics.EventsPublishedTotal.WithLabelValues("user.deleted", "user", "user-events", "success"))
	assert.Equal(t, 1.0, deletedCount)
}

func TestHistogramBuckets(t *testing.T) {
	metrics := createTestMetrics()

	// Record various durations to test histogram bucketing
	durations := []time.Duration{
		1 * time.Millisecond,
		5 * time.Millisecond,
		10 * time.Millisecond,
		50 * time.Millisecond,
		100 * time.Millisecond,
		500 * time.Millisecond,
		1 * time.Second,
	}

	for _, duration := range durations {
		metrics.RecordEventPublished("test.event", "test", "test-stream", "success", duration, 1024)
	}

	// Verify histogram has observations
	count := testutil.CollectAndCount(metrics.EventPublishDuration)
	assert.Equal(t, 1, count) // One metric family with multiple buckets
}

func TestCustomRegistry(t *testing.T) {
	metrics := createTestMetrics()
	registry := metrics.GetRegistry()

	// Verify registry is not the default Prometheus registry
	assert.NotEqual(t, prometheus.DefaultRegisterer, registry)

	// Verify we can gather metrics from the custom registry
	families, err := registry.Gather()
	require.NoError(t, err)
	assert.Greater(t, len(families), 0)
}

func TestMetricNaming(t *testing.T) {
	metrics := createTestMetrics()
	registry := metrics.GetRegistry()

	families, err := registry.Gather()
	require.NoError(t, err)

	// Verify metric names follow naming convention
	expectedPrefix := "nats_"
	for _, family := range families {
		assert.Contains(t, *family.Name, expectedPrefix,
			"Metric name should start with nats_ prefix")
	}
}

func TestConcurrentMetricRecording(t *testing.T) {
	metrics := createTestMetrics()

	// Test concurrent metric recording
	done := make(chan bool)
	goroutines := 10
	iterations := 100

	for g := 0; g < goroutines; g++ {
		go func() {
			for i := 0; i < iterations; i++ {
				metrics.RecordEventPublished("test.concurrent", "test", "test-stream", "success", time.Millisecond, 1024)
			}
			done <- true
		}()
	}

	// Wait for all goroutines to finish
	for g := 0; g < goroutines; g++ {
		<-done
	}

	// Verify total count
	totalExpected := float64(goroutines * iterations)
	actual := testutil.ToFloat64(metrics.EventsPublishedTotal.WithLabelValues("test.concurrent", "test", "test-stream", "success"))
	assert.Equal(t, totalExpected, actual)
}
