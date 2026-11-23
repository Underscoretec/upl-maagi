package monitoring

import (
	"fmt"
	"sync"
	"time"

	"maagi/internal/shared/domain"
)

// PerformanceMetrics tracks detailed performance data
type PerformanceMetrics struct {
	// Request counts
	TotalRequests     int64 `json:"total_requests"`
	SuccessfulRequests int64 `json:"successful_requests"`
	FailedRequests    int64 `json:"failed_requests"`
	
	// Latency metrics
	AverageLatency    time.Duration `json:"average_latency"`
	MinLatency        time.Duration `json:"min_latency"`
	MaxLatency        time.Duration `json:"max_latency"`
	P50Latency        time.Duration `json:"p50_latency"`
	P95Latency        time.Duration `json:"p95_latency"`
	P99Latency        time.Duration `json:"p99_latency"`
	
	// Throughput metrics
	RequestsPerSecond float64 `json:"requests_per_second"`
	
	// Error metrics
	ErrorRate         float64 `json:"error_rate"`
	
	// Timestamp
	LastUpdated       time.Time `json:"last_updated"`
	
	// Internal tracking
	latencyHistory    []time.Duration
	mutex             sync.RWMutex
	startTime         time.Time
}

// PerformanceMonitor provides comprehensive performance monitoring
type PerformanceMonitor struct {
	legacyMetrics *PerformanceMetrics
	grpcMetrics   *PerformanceMetrics
	logger        domain.Logger
	alertThresholds *AlertThresholds
}

// AlertThresholds defines when to trigger alerts
type AlertThresholds struct {
	MaxLatency        time.Duration
	MaxErrorRate      float64
	MinThroughput     float64
	LatencyIncrease   float64 // Percentage increase that triggers alert
}

// NewPerformanceMonitor creates a new performance monitor
func NewPerformanceMonitor(logger domain.Logger) *PerformanceMonitor {
	return &PerformanceMonitor{
		legacyMetrics: &PerformanceMetrics{
			startTime:      time.Now(),
			latencyHistory: make([]time.Duration, 0, 1000),
			MinLatency:     time.Duration(^uint64(0) >> 1), // Max duration
		},
		grpcMetrics: &PerformanceMetrics{
			startTime:      time.Now(),
			latencyHistory: make([]time.Duration, 0, 1000),
			MinLatency:     time.Duration(^uint64(0) >> 1), // Max duration
		},
		logger: logger,
		alertThresholds: &AlertThresholds{
			MaxLatency:      2 * time.Second,
			MaxErrorRate:    0.05, // 5%
			MinThroughput:   100,  // requests per second
			LatencyIncrease: 50,   // 50% increase
		},
	}
}

// RecordRequest records a request and its outcome
func (pm *PerformanceMonitor) RecordRequest(isGRPC bool, latency time.Duration, success bool) {
	var metrics *PerformanceMetrics
	var implType string
	
	if isGRPC {
		metrics = pm.grpcMetrics
		implType = "grpc"
	} else {
		metrics = pm.legacyMetrics
		implType = "legacy"
	}
	
	metrics.mutex.Lock()
	defer metrics.mutex.Unlock()
	
	// Update request counts
	metrics.TotalRequests++
	if success {
		metrics.SuccessfulRequests++
	} else {
		metrics.FailedRequests++
	}
	
	// Update latency metrics
	metrics.latencyHistory = append(metrics.latencyHistory, latency)
	if len(metrics.latencyHistory) > 1000 {
		// Keep only last 1000 measurements for memory efficiency
		metrics.latencyHistory = metrics.latencyHistory[1:]
	}
	
	if latency < metrics.MinLatency {
		metrics.MinLatency = latency
	}
	if latency > metrics.MaxLatency {
		metrics.MaxLatency = latency
	}
	
	// Calculate average latency
	if len(metrics.latencyHistory) > 0 {
		var total time.Duration
		for _, l := range metrics.latencyHistory {
			total += l
		}
		metrics.AverageLatency = total / time.Duration(len(metrics.latencyHistory))
	}
	
	// Calculate percentiles
	if len(metrics.latencyHistory) >= 10 {
		sortedLatencies := make([]time.Duration, len(metrics.latencyHistory))
		copy(sortedLatencies, metrics.latencyHistory)
		
		// Simple sort for percentile calculation
		for i := 0; i < len(sortedLatencies); i++ {
			for j := i + 1; j < len(sortedLatencies); j++ {
				if sortedLatencies[i] > sortedLatencies[j] {
					sortedLatencies[i], sortedLatencies[j] = sortedLatencies[j], sortedLatencies[i]
				}
			}
		}
		
		metrics.P50Latency = sortedLatencies[len(sortedLatencies)*50/100]
		metrics.P95Latency = sortedLatencies[len(sortedLatencies)*95/100]
		metrics.P99Latency = sortedLatencies[len(sortedLatencies)*99/100]
	}
	
	// Calculate error rate
	if metrics.TotalRequests > 0 {
		metrics.ErrorRate = float64(metrics.FailedRequests) / float64(metrics.TotalRequests)
	}
	
	// Calculate throughput
	duration := time.Since(metrics.startTime).Seconds()
	if duration > 0 {
		metrics.RequestsPerSecond = float64(metrics.TotalRequests) / duration
	}
	
	metrics.LastUpdated = time.Now()
	
	// Check for alerts
	pm.checkAlerts(implType, metrics)
	
	// Log detailed metrics periodically
	if metrics.TotalRequests%100 == 0 {
		pm.logger.Info(fmt.Sprintf("Performance metrics update - %s", implType),
			domain.Field{Key: "total_requests", Value: metrics.TotalRequests},
			domain.Field{Key: "error_rate", Value: fmt.Sprintf("%.2f%%", metrics.ErrorRate*100)},
			domain.Field{Key: "avg_latency", Value: metrics.AverageLatency.String()},
			domain.Field{Key: "rps", Value: fmt.Sprintf("%.2f", metrics.RequestsPerSecond)},
		)
	}
}

// GetMetrics returns current metrics for both implementations
func (pm *PerformanceMonitor) GetMetrics() (legacy, grpc *PerformanceMetrics) {
	pm.legacyMetrics.mutex.RLock()
	pm.grpcMetrics.mutex.RLock()
	defer pm.legacyMetrics.mutex.RUnlock()
	defer pm.grpcMetrics.mutex.RUnlock()
	
	// Create copies to avoid race conditions
	legacyCopy := *pm.legacyMetrics
	grpcCopy := *pm.grpcMetrics
	
	// Clear sensitive internal data from copies
	legacyCopy.latencyHistory = nil
	grpcCopy.latencyHistory = nil
	
	return &legacyCopy, &grpcCopy
}

// GetComparison provides a detailed comparison between implementations
func (pm *PerformanceMonitor) GetComparison() *PerformanceComparison {
	legacy, grpc := pm.GetMetrics()
	
	comparison := &PerformanceComparison{
		Legacy: legacy,
		GRPC:   grpc,
	}
	
	// Calculate improvement metrics
	if legacy.AverageLatency > 0 && grpc.AverageLatency > 0 {
		latencyImprovement := float64(legacy.AverageLatency-grpc.AverageLatency) / float64(legacy.AverageLatency) * 100
		comparison.LatencyImprovement = latencyImprovement
	}
	
	if legacy.RequestsPerSecond > 0 {
		throughputImprovement := (grpc.RequestsPerSecond - legacy.RequestsPerSecond) / legacy.RequestsPerSecond * 100
		comparison.ThroughputImprovement = throughputImprovement
	}
	
	if legacy.ErrorRate > 0 {
		errorRateImprovement := (legacy.ErrorRate - grpc.ErrorRate) / legacy.ErrorRate * 100
		comparison.ErrorRateImprovement = errorRateImprovement
	}
	
	// Determine overall recommendation
	if grpc.ErrorRate < legacy.ErrorRate && grpc.AverageLatency < legacy.AverageLatency {
		comparison.Recommendation = "gRPC shows better performance - safe to increase traffic"
	} else if grpc.ErrorRate > legacy.ErrorRate*1.5 || grpc.AverageLatency > time.Duration(float64(legacy.AverageLatency)*1.5) {
		comparison.Recommendation = "gRPC showing degraded performance - investigate before increasing traffic"
	} else {
		comparison.Recommendation = "Performance comparable - monitor closely while increasing traffic"
	}
	
	comparison.Timestamp = time.Now()
	return comparison
}

// PerformanceComparison provides detailed analysis between implementations
type PerformanceComparison struct {
	Legacy                *PerformanceMetrics `json:"legacy"`
	GRPC                  *PerformanceMetrics `json:"grpc"`
	LatencyImprovement    float64             `json:"latency_improvement_percent"`
	ThroughputImprovement float64             `json:"throughput_improvement_percent"`
	ErrorRateImprovement  float64             `json:"error_rate_improvement_percent"`
	Recommendation        string              `json:"recommendation"`
	Timestamp             time.Time           `json:"timestamp"`
}

// checkAlerts checks if any metrics exceed thresholds
func (pm *PerformanceMonitor) checkAlerts(implType string, metrics *PerformanceMetrics) {
	if metrics.AverageLatency > pm.alertThresholds.MaxLatency {
		pm.logger.Warn(fmt.Sprintf("High latency alert - %s", implType),
			domain.Field{Key: "current_latency", Value: metrics.AverageLatency.String()},
			domain.Field{Key: "threshold", Value: pm.alertThresholds.MaxLatency.String()},
		)
	}
	
	if metrics.ErrorRate > pm.alertThresholds.MaxErrorRate {
		pm.logger.Warn(fmt.Sprintf("High error rate alert - %s", implType),
			domain.Field{Key: "current_error_rate", Value: fmt.Sprintf("%.2f%%", metrics.ErrorRate*100)},
			domain.Field{Key: "threshold", Value: fmt.Sprintf("%.2f%%", pm.alertThresholds.MaxErrorRate*100)},
		)
	}
	
	if metrics.RequestsPerSecond < pm.alertThresholds.MinThroughput && metrics.TotalRequests > 100 {
		pm.logger.Warn(fmt.Sprintf("Low throughput alert - %s", implType),
			domain.Field{Key: "current_rps", Value: fmt.Sprintf("%.2f", metrics.RequestsPerSecond)},
			domain.Field{Key: "threshold", Value: fmt.Sprintf("%.2f", pm.alertThresholds.MinThroughput)},
		)
	}
}

// Reset clears all metrics (useful for testing or new monitoring periods)
func (pm *PerformanceMonitor) Reset() {
	pm.legacyMetrics.mutex.Lock()
	pm.grpcMetrics.mutex.Lock()
	defer pm.legacyMetrics.mutex.Unlock()
	defer pm.grpcMetrics.mutex.Unlock()
	
	pm.legacyMetrics = &PerformanceMetrics{
		startTime:      time.Now(),
		latencyHistory: make([]time.Duration, 0, 1000),
		MinLatency:     time.Duration(^uint64(0) >> 1),
	}
	
	pm.grpcMetrics = &PerformanceMetrics{
		startTime:      time.Now(),
		latencyHistory: make([]time.Duration, 0, 1000),
		MinLatency:     time.Duration(^uint64(0) >> 1),
	}
	
	pm.logger.Info("Performance metrics reset")
}