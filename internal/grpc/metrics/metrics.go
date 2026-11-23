package metrics

import (
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// GRPCMetrics holds all gRPC-related Prometheus metrics
type GRPCMetrics struct {
	// Request metrics
	RequestsTotal   *prometheus.CounterVec
	RequestDuration *prometheus.HistogramVec
	
	// Error metrics
	ErrorsTotal *prometheus.CounterVec
	
	// Connection metrics
	ActiveConnections prometheus.Gauge
	ConnectionsTotal  *prometheus.CounterVec
	
	// Service-specific metrics
	AuthCalls     *prometheus.CounterVec
	PropertyCalls *prometheus.CounterVec
	
	// Bridge metrics
	BridgeRequests *prometheus.CounterVec
	FallbackTotal  *prometheus.CounterVec
	BridgeErrors   *prometheus.CounterVec
	
	// Performance metrics
	CircuitBreakerState *prometheus.GaugeVec
	QueueDepth          *prometheus.GaugeVec
	ResponseSizes       *prometheus.HistogramVec
	
	// Migration progress metrics
	MigrationProgress prometheus.Gauge
	LegacyVsGRPCRatio *prometheus.CounterVec
}

// Custom registry to avoid conflicts with default registry
var (
	customRegistry *prometheus.Registry
	registryOnce   sync.Once
)

// getCustomRegistry returns a singleton custom registry
func getCustomRegistry() *prometheus.Registry {
	registryOnce.Do(func() {
		customRegistry = prometheus.NewRegistry()
	})
	return customRegistry
}

// NewGRPCMetrics creates and registers all gRPC Prometheus metrics
func NewGRPCMetrics() *GRPCMetrics {
	registry := getCustomRegistry()

	// Request metrics
	requestsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests",
		},
		[]string{"service", "method", "status"},
	)

	requestDuration := prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_duration_seconds",
			Help:    "Duration of gRPC requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "status"},
	)

	// Error metrics
	errorsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_errors_total",
			Help: "Total number of gRPC errors",
		},
		[]string{"service", "method", "code"},
	)

	// Connection metrics
	activeConnections := prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "grpc_active_connections",
			Help: "Number of active gRPC connections",
		},
	)

	connectionsTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_connections_total",
			Help: "Total number of gRPC connections",
		},
		[]string{"status"},
	)

	// Service-specific metrics
	authCalls := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_auth_calls_total",
			Help: "Total number of auth service calls",
		},
		[]string{"operation", "implementation", "status"},
	)

	propertyCalls := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_property_calls_total",
			Help: "Total number of property service calls",
		},
		[]string{"operation", "implementation", "status"},
	)

	// Bridge metrics
	bridgeRequests := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_bridge_requests_total",
			Help: "Total number of bridge requests",
		},
		[]string{"implementation", "operation", "status"},
	)

	fallbackTotal := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_fallback_total",
			Help: "Total number of fallback operations",
		},
		[]string{"service", "method", "reason"},
	)

	bridgeErrors := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_bridge_errors_total",
			Help: "Total number of bridge errors",
		},
		[]string{"implementation", "operation", "reason"},
	)

	// Migration progress metrics
	migrationProgress := prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "grpc_migration_progress",
			Help: "Progress of gRPC migration (0-100)",
		},
	)

	legacyVsGRPCRatio := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_legacy_vs_grpc_ratio",
			Help: "Ratio of legacy vs gRPC calls",
		},
		[]string{"service", "type"}, // type: "legacy" or "grpc"
	)

	// Register all metrics safely
	metrics := []prometheus.Collector{
		requestsTotal,
		requestDuration,
		errorsTotal,
		activeConnections,
		connectionsTotal,
		authCalls,
		propertyCalls,
		bridgeRequests,
		fallbackTotal,
		bridgeErrors,
		migrationProgress,
		legacyVsGRPCRatio,
	}

	for _, metric := range metrics {
		if err := registry.Register(metric); err != nil {
			// If already registered, unregister and re-register
			if are, ok := err.(prometheus.AlreadyRegisteredError); ok {
				registry.Unregister(are.ExistingCollector)
				registry.Register(metric)
			}
		}
	}

	return &GRPCMetrics{
		RequestsTotal:       requestsTotal,
		RequestDuration:     requestDuration,
		ErrorsTotal:         errorsTotal,
		ActiveConnections:   activeConnections,
		ConnectionsTotal:    connectionsTotal,
		AuthCalls:           authCalls,
		PropertyCalls:       propertyCalls,
		BridgeRequests:      bridgeRequests,
		FallbackTotal:       fallbackTotal,
		BridgeErrors:        bridgeErrors,
		CircuitBreakerState: nil, // TODO: Add if needed
		QueueDepth:          nil, // TODO: Add if needed
		ResponseSizes:       nil, // TODO: Add if needed
		MigrationProgress:   migrationProgress,
		LegacyVsGRPCRatio:   legacyVsGRPCRatio,
	}
}

// Helper methods that handle nil metrics gracefully

func (m *GRPCMetrics) RecordRequest(service, method, status string, duration time.Duration) {
	if m.RequestsTotal != nil {
		m.RequestsTotal.WithLabelValues(service, method, status).Inc()
	}
	if m.RequestDuration != nil {
		m.RequestDuration.WithLabelValues(service, method, status).Observe(duration.Seconds())
	}
}

func (m *GRPCMetrics) RecordError(service, method, code string) {
	if m.ErrorsTotal != nil {
		m.ErrorsTotal.WithLabelValues(service, method, code).Inc()
	}
}

func (m *GRPCMetrics) RecordBridgeRequest(implementation, operation, status string, duration time.Duration) {
	if m.BridgeRequests != nil {
		m.BridgeRequests.WithLabelValues(implementation, operation, status).Inc()
	}
}

func (m *GRPCMetrics) RecordBridgeError(implementation, operation, reason string) {
	if m.BridgeErrors != nil {
		m.BridgeErrors.WithLabelValues(implementation, operation, reason).Inc()
	}
}

func (m *GRPCMetrics) RecordFallback(service, method, reason string) {
	if m.FallbackTotal != nil {
		m.FallbackTotal.WithLabelValues(service, method, reason).Inc()
	}
}

// Migration statistics
func (m *GRPCMetrics) GetMigrationStats() map[string]interface{} {
	return map[string]interface{}{
		"grpc_enabled":     true,
		"metrics_enabled":  true,
		"custom_registry":  customRegistry != nil,
		"metrics_count":    func() int {
			families, _ := getCustomRegistry().Gather()
			return len(families)
		}(),
	}
}

// Global metrics instance
var (
	globalMetrics *GRPCMetrics
	once          sync.Once
)

// GetGlobalMetrics returns the global metrics instance
func GetGlobalMetrics() *GRPCMetrics {
	once.Do(func() {
		globalMetrics = NewGRPCMetrics()
	})
	return globalMetrics
}

// RecordAuthCall records auth service call metrics
func (m *GRPCMetrics) RecordAuthCall(operation, implementation string, success bool, duration time.Duration) {
	status := "success"
	if !success {
		status = "error"
	}
	
	if m.AuthCalls != nil {
		m.AuthCalls.WithLabelValues(operation, implementation, status).Inc()
	}
	
	// Also record in general metrics
	m.RecordRequest("auth", operation, status, duration)
}

// RecordPropertyCall records property service call metrics
func (m *GRPCMetrics) RecordPropertyCall(operation, implementation string, success bool, duration time.Duration) {
	status := "success"
	if !success {
		status = "error"
	}
	
	if m.PropertyCalls != nil {
		m.PropertyCalls.WithLabelValues(operation, implementation, status).Inc()
	}
	
	// Also record in general metrics
	m.RecordRequest("property", operation, status, duration)
}

// RecordMessageSize records message size metrics
func (m *GRPCMetrics) RecordMessageSize(service, method, messageType string, size int) {
	// Disabled for now
}

// GetAuthServiceMetrics returns auth service specific metrics
func (m *GRPCMetrics) GetAuthServiceMetrics() map[string]interface{} {
	return map[string]interface{}{
		"auth_enabled": true,
		"metrics_enabled": true,
	}
}

// UpdateTrafficSplitRatio updates the traffic split ratio metrics
func (m *GRPCMetrics) UpdateTrafficSplitRatio(service string, grpcPercent float64) {
	if m.MigrationProgress != nil {
		m.MigrationProgress.Set(grpcPercent)
	}
}

// GetRegistry returns the custom Prometheus registry
func (m *GRPCMetrics) GetRegistry() *prometheus.Registry {
	return getCustomRegistry()
}

// SetMigrationProgress sets the current migration progress percentage
func (m *GRPCMetrics) SetMigrationProgress(percent float64) {
	if m.MigrationProgress != nil {
		m.MigrationProgress.Set(percent)
	}
}

// RecordLegacyCall records a legacy HTTP call for migration tracking
func (m *GRPCMetrics) RecordLegacyCall(service string) {
	if m.LegacyVsGRPCRatio != nil {
		m.LegacyVsGRPCRatio.WithLabelValues(service, "legacy").Inc()
	}
}

// RecordGRPCCall records a gRPC call for migration tracking  
func (m *GRPCMetrics) RecordGRPCCall(service string) {
	if m.LegacyVsGRPCRatio != nil {
		m.LegacyVsGRPCRatio.WithLabelValues(service, "grpc").Inc()
	}
}