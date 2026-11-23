package server

import (
	"fmt"
	"sync"
	"time"
)

// ServiceMetrics tracks metrics for the gRPC service
type ServiceMetrics struct {
	enabled bool
	mutex   sync.RWMutex

	// Request metrics
	requestCounts    map[string]int64
	successCounts    map[string]int64
	errorCounts      map[string]int64
	requestDurations map[string][]time.Duration

	// Bulk operation metrics
	bulkOperationCounts   map[string]int64
	bulkOperationDurations map[string][]time.Duration

	// Performance metrics
	averageResponseTimes map[string]time.Duration
	concurrentRequests   int64

	// Error tracking
	errorBreakdown map[string]map[string]int64

	// Timestamp tracking
	lastReset time.Time
}

// NewServiceMetrics creates a new metrics instance
func NewServiceMetrics(enabled bool) *ServiceMetrics {
	return &ServiceMetrics{
		enabled:               enabled,
		requestCounts:         make(map[string]int64),
		successCounts:         make(map[string]int64),
		errorCounts:           make(map[string]int64),
		requestDurations:      make(map[string][]time.Duration),
		bulkOperationCounts:   make(map[string]int64),
		bulkOperationDurations: make(map[string][]time.Duration),
		averageResponseTimes:  make(map[string]time.Duration),
		errorBreakdown:        make(map[string]map[string]int64),
		lastReset:             time.Now(),
	}
}

// IncrementRequestCount increments the request count for a method
func (sm *ServiceMetrics) IncrementRequestCount(method string) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.requestCounts[method]++
	sm.concurrentRequests++
}

// IncrementSuccessCount increments the success count for a method
func (sm *ServiceMetrics) IncrementSuccessCount(method string) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.successCounts[method]++
	sm.concurrentRequests--
}

// IncrementErrorCount increments the error count for a method
func (sm *ServiceMetrics) IncrementErrorCount(method string) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.errorCounts[method]++
	sm.concurrentRequests--
}

// RecordRequestDuration records the duration of a request
func (sm *ServiceMetrics) RecordRequestDuration(method string, duration time.Duration) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	if sm.requestDurations[method] == nil {
		sm.requestDurations[method] = make([]time.Duration, 0)
	}

	sm.requestDurations[method] = append(sm.requestDurations[method], duration)

	// Keep only last 1000 measurements for memory efficiency
	if len(sm.requestDurations[method]) > 1000 {
		sm.requestDurations[method] = sm.requestDurations[method][len(sm.requestDurations[method])-1000:]
	}

	// Update average response time
	sm.calculateAverageResponseTime(method)
}

// IncrementBulkOperationCount increments the bulk operation count
func (sm *ServiceMetrics) IncrementBulkOperationCount(operationType string) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.bulkOperationCounts[operationType]++
}

// RecordBulkOperationDuration records the duration of a bulk operation
func (sm *ServiceMetrics) RecordBulkOperationDuration(operationType string, duration time.Duration) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	if sm.bulkOperationDurations[operationType] == nil {
		sm.bulkOperationDurations[operationType] = make([]time.Duration, 0)
	}

	sm.bulkOperationDurations[operationType] = append(sm.bulkOperationDurations[operationType], duration)

	// Keep only last 100 measurements for bulk operations
	if len(sm.bulkOperationDurations[operationType]) > 100 {
		sm.bulkOperationDurations[operationType] = sm.bulkOperationDurations[operationType][len(sm.bulkOperationDurations[operationType])-100:]
	}
}

// RecordError records a specific error type for a method
func (sm *ServiceMetrics) RecordError(method, errorType string) {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	if sm.errorBreakdown[method] == nil {
		sm.errorBreakdown[method] = make(map[string]int64)
	}

	sm.errorBreakdown[method][errorType]++
}

// calculateAverageResponseTime calculates the average response time for a method
func (sm *ServiceMetrics) calculateAverageResponseTime(method string) {
	durations := sm.requestDurations[method]
	if len(durations) == 0 {
		return
	}

	var total time.Duration
	for _, d := range durations {
		total += d
	}

	sm.averageResponseTimes[method] = total / time.Duration(len(durations))
}

// GetMethodMetrics returns metrics for a specific method
func (sm *ServiceMetrics) GetMethodMetrics(method string) *MethodMetrics {
	if !sm.enabled {
		return &MethodMetrics{}
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	requestCount := sm.requestCounts[method]
	successCount := sm.successCounts[method]
	errorCount := sm.errorCounts[method]

	successRate := float64(0)
	if requestCount > 0 {
		successRate = float64(successCount) / float64(requestCount) * 100
	}

	return &MethodMetrics{
		Method:              method,
		RequestCount:        requestCount,
		SuccessCount:        successCount,
		ErrorCount:          errorCount,
		SuccessRate:         successRate,
		AverageResponseTime: sm.averageResponseTimes[method],
		ErrorBreakdown:      sm.errorBreakdown[method],
	}
}

// GetOverallMetrics returns overall service metrics
func (sm *ServiceMetrics) GetOverallMetrics() *OverallMetrics {
	if !sm.enabled {
		return &OverallMetrics{}
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	totalRequests := int64(0)
	totalSuccesses := int64(0)
	totalErrors := int64(0)

	for _, count := range sm.requestCounts {
		totalRequests += count
	}
	for _, count := range sm.successCounts {
		totalSuccesses += count
	}
	for _, count := range sm.errorCounts {
		totalErrors += count
	}

	successRate := float64(0)
	if totalRequests > 0 {
		successRate = float64(totalSuccesses) / float64(totalRequests) * 100
	}

	uptime := time.Since(sm.lastReset)

	return &OverallMetrics{
		TotalRequests:       totalRequests,
		TotalSuccesses:      totalSuccesses,
		TotalErrors:         totalErrors,
		OverallSuccessRate:  successRate,
		ConcurrentRequests:  sm.concurrentRequests,
		Uptime:              uptime,
		BulkOperationCounts: sm.bulkOperationCounts,
	}
}

// GetBulkOperationMetrics returns metrics for bulk operations
func (sm *ServiceMetrics) GetBulkOperationMetrics() map[string]*BulkOperationMetrics {
	if !sm.enabled {
		return make(map[string]*BulkOperationMetrics)
	}

	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	metrics := make(map[string]*BulkOperationMetrics)

	for operationType, count := range sm.bulkOperationCounts {
		durations := sm.bulkOperationDurations[operationType]
		averageDuration := time.Duration(0)

		if len(durations) > 0 {
			var total time.Duration
			for _, d := range durations {
				total += d
			}
			averageDuration = total / time.Duration(len(durations))
		}

		metrics[operationType] = &BulkOperationMetrics{
			OperationType:   operationType,
			TotalOperations: count,
			AverageDuration: averageDuration,
			RecentDurations: durations,
		}
	}

	return metrics
}

// Reset resets all metrics
func (sm *ServiceMetrics) Reset() {
	if !sm.enabled {
		return
	}

	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	sm.requestCounts = make(map[string]int64)
	sm.successCounts = make(map[string]int64)
	sm.errorCounts = make(map[string]int64)
	sm.requestDurations = make(map[string][]time.Duration)
	sm.bulkOperationCounts = make(map[string]int64)
	sm.bulkOperationDurations = make(map[string][]time.Duration)
	sm.averageResponseTimes = make(map[string]time.Duration)
	sm.errorBreakdown = make(map[string]map[string]int64)
	sm.concurrentRequests = 0
	sm.lastReset = time.Now()
}

// MethodMetrics represents metrics for a specific method
type MethodMetrics struct {
	Method              string
	RequestCount        int64
	SuccessCount        int64
	ErrorCount          int64
	SuccessRate         float64
	AverageResponseTime time.Duration
	ErrorBreakdown      map[string]int64
}

// OverallMetrics represents overall service metrics
type OverallMetrics struct {
	TotalRequests       int64
	TotalSuccesses      int64
	TotalErrors         int64
	OverallSuccessRate  float64
	ConcurrentRequests  int64
	Uptime              time.Duration
	BulkOperationCounts map[string]int64
}

// BulkOperationMetrics represents metrics for bulk operations
type BulkOperationMetrics struct {
	OperationType   string
	TotalOperations int64
	AverageDuration time.Duration
	RecentDurations []time.Duration
}

// PrometheusExporter provides Prometheus-compatible metrics export
type PrometheusExporter struct {
	metrics *ServiceMetrics
}

// NewPrometheusExporter creates a new Prometheus exporter
func NewPrometheusExporter(metrics *ServiceMetrics) *PrometheusExporter {
	return &PrometheusExporter{
		metrics: metrics,
	}
}

// ExportMetrics exports metrics in Prometheus format
func (pe *PrometheusExporter) ExportMetrics() string {
	if !pe.metrics.enabled {
		return ""
	}

	pe.metrics.mutex.RLock()
	defer pe.metrics.mutex.RUnlock()

	result := ""

	// Export request counts
	result += "# HELP renter_service_requests_total Total number of requests\n"
	result += "# TYPE renter_service_requests_total counter\n"
	for method, count := range pe.metrics.requestCounts {
		result += fmt.Sprintf("renter_service_requests_total{method=\"%s\"} %d\n", method, count)
	}

	// Export success counts
	result += "# HELP renter_service_successes_total Total number of successful requests\n"
	result += "# TYPE renter_service_successes_total counter\n"
	for method, count := range pe.metrics.successCounts {
		result += fmt.Sprintf("renter_service_successes_total{method=\"%s\"} %d\n", method, count)
	}

	// Export error counts
	result += "# HELP renter_service_errors_total Total number of failed requests\n"
	result += "# TYPE renter_service_errors_total counter\n"
	for method, count := range pe.metrics.errorCounts {
		result += fmt.Sprintf("renter_service_errors_total{method=\"%s\"} %d\n", method, count)
	}

	// Export average response times
	result += "# HELP renter_service_response_time_seconds Average response time in seconds\n"
	result += "# TYPE renter_service_response_time_seconds gauge\n"
	for method, duration := range pe.metrics.averageResponseTimes {
		result += fmt.Sprintf("renter_service_response_time_seconds{method=\"%s\"} %.6f\n", method, duration.Seconds())
	}

	// Export bulk operation counts
	result += "# HELP renter_service_bulk_operations_total Total number of bulk operations\n"
	result += "# TYPE renter_service_bulk_operations_total counter\n"
	for operationType, count := range pe.metrics.bulkOperationCounts {
		result += fmt.Sprintf("renter_service_bulk_operations_total{type=\"%s\"} %d\n", operationType, count)
	}

	// Export concurrent requests
	result += "# HELP renter_service_concurrent_requests Number of concurrent requests\n"
	result += "# TYPE renter_service_concurrent_requests gauge\n"
	result += fmt.Sprintf("renter_service_concurrent_requests %d\n", pe.metrics.concurrentRequests)

	return result
}

// HealthChecker provides health checking capabilities
type HealthChecker struct {
	metrics *ServiceMetrics
}

// NewHealthChecker creates a new health checker
func NewHealthChecker(metrics *ServiceMetrics) *HealthChecker {
	return &HealthChecker{
		metrics: metrics,
	}
}

// CheckHealth checks the health of the service
func (hc *HealthChecker) CheckHealth() *HealthStatus {
	if !hc.metrics.enabled {
		return &HealthStatus{
			Status:  "UP",
			Message: "Service is healthy (metrics disabled)",
		}
	}

	overall := hc.metrics.GetOverallMetrics()

	// Determine health based on success rate and concurrent requests
	status := "UP"
	message := "Service is healthy"

	if overall.OverallSuccessRate < 90.0 && overall.TotalRequests > 10 {
		status = "DEGRADED"
		message = fmt.Sprintf("Success rate is %.1f%%, below 90%% threshold", overall.OverallSuccessRate)
	}

	if overall.ConcurrentRequests > 100 {
		status = "DEGRADED"
		message = fmt.Sprintf("High concurrent requests: %d", overall.ConcurrentRequests)
	}

	return &HealthStatus{
		Status:             status,
		Message:            message,
		TotalRequests:      overall.TotalRequests,
		SuccessRate:        overall.OverallSuccessRate,
		ConcurrentRequests: overall.ConcurrentRequests,
		Uptime:             overall.Uptime,
	}
}

// HealthStatus represents the health status of the service
type HealthStatus struct {
	Status             string        `json:"status"`
	Message            string        `json:"message"`
	TotalRequests      int64         `json:"total_requests"`
	SuccessRate        float64       `json:"success_rate"`
	ConcurrentRequests int64         `json:"concurrent_requests"`
	Uptime             time.Duration `json:"uptime"`
}

// Fix the error in the method name
func (sm *ServiceMetrics) IncrementErrorError(method string) {
	sm.IncrementErrorCount(method)
}