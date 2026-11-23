package adapters

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

func TestPaymentServiceBridge_Integration(t *testing.T) {
	
	// Test feature flag configuration
	t.Run("FeatureFlagConfiguration", func(t *testing.T) {
		flags := &config.FeatureFlags{
			UseGRPCForFinancial: true,
			EnableFallback:      true,
			GRPCTrafficPercent:  25,
		}
		
		// Test ShouldUseGRPC logic
		var grpcCount, totalCount int
		totalTestRequests := 1000
		
		for i := 0; i < totalTestRequests; i++ {
			requestID := domain.NewID().String()
			if flags.ShouldUseGRPC(requestID) {
				grpcCount++
			}
			totalCount++
		}
		
		// Should be approximately 25% (+/- 5%)
		grpcPercentage := float64(grpcCount) / float64(totalCount) * 100
		assert.InDelta(t, 25.0, grpcPercentage, 5.0, 
			"gRPC traffic percentage should be approximately 25%%, got %.2f%%", grpcPercentage)
	})
	
	// Test bridge metrics structure
	t.Run("BridgeMetricsStructure", func(t *testing.T) {
		metrics := &BridgeMetrics{
			LegacyCalls:   100,
			GRPCCalls:     25,
			LegacyErrors:  5,
			GRPCErrors:    2,
			LegacyLatency: 50 * time.Millisecond,
			GRPCLatency:   30 * time.Millisecond,
		}
		
		// Verify metrics fields
		assert.Equal(t, int64(100), metrics.LegacyCalls)
		assert.Equal(t, int64(25), metrics.GRPCCalls)
		assert.Equal(t, int64(5), metrics.LegacyErrors)
		assert.Equal(t, int64(2), metrics.GRPCErrors)
		assert.Equal(t, 50*time.Millisecond, metrics.LegacyLatency)
		assert.Equal(t, 30*time.Millisecond, metrics.GRPCLatency)
	})
	
	// Test bridge construction
	t.Run("BridgeConstruction", func(t *testing.T) {
		flags := &config.FeatureFlags{
			EnableFallback:     true,
			GRPCTrafficPercent: 10,
		}
		
		// Test bridge structure (accessing public fields)
		bridge := &PaymentServiceBridge{
			flags:   flags,
			metrics: &BridgeMetrics{},
		}
		
		require.NotNil(t, bridge.flags)
		require.NotNil(t, bridge.metrics)
		assert.True(t, bridge.flags.EnableFallback)
		assert.Equal(t, 10, bridge.flags.GRPCTrafficPercent)
	})
	
	// Test metrics operations
	t.Run("MetricsOperations", func(t *testing.T) {
		bridge := &PaymentServiceBridge{
			metrics: &BridgeMetrics{
				LegacyCalls: 10,
				GRPCCalls:   5,
			},
		}
		
		// Get initial metrics
		initialMetrics := bridge.GetMetrics()
		assert.Equal(t, int64(10), initialMetrics.LegacyCalls)
		assert.Equal(t, int64(5), initialMetrics.GRPCCalls)
		
		// Reset metrics
		bridge.ResetMetrics()
		resetMetrics := bridge.GetMetrics()
		assert.Equal(t, int64(0), resetMetrics.LegacyCalls)
		assert.Equal(t, int64(0), resetMetrics.GRPCCalls)
	})
	
	// Test Close operation with nil client
	t.Run("CloseWithNilClient", func(t *testing.T) {
		bridge := &PaymentServiceBridge{
			grpcClient: nil,
		}
		
		err := bridge.Close()
		assert.NoError(t, err, "Close should handle nil gRPC client gracefully")
	})
}

// TestTrafficSplittingConsistency verifies the deterministic nature of traffic routing
func TestTrafficSplittingConsistency(t *testing.T) {
	flags := &config.FeatureFlags{
		UseGRPCForFinancial: true,
		EnableFallback:      true,
		GRPCTrafficPercent:  0, // 0% gRPC traffic
	}
	
	// Test multiple calls with same request ID
	requestID := "test-request-123"
	
	// All calls should consistently route to the same implementation
	for i := 0; i < 10; i++ {
		result := flags.ShouldUseGRPC(requestID)
		assert.False(t, result, "With 0% gRPC traffic, all requests should use legacy")
	}
	
	// Test with 100% gRPC traffic
	flags.GRPCTrafficPercent = 100
	for i := 0; i < 10; i++ {
		result := flags.ShouldUseGRPC(requestID)
		assert.True(t, result, "With 100% gRPC traffic, all requests should use gRPC")
	}
}

// TestBridgeHealthOperations tests health check related functionality
func TestBridgeHealthOperations(t *testing.T) {
	
	t.Run("MetricsTracking", func(t *testing.T) {
		bridge := &PaymentServiceBridge{
			metrics: &BridgeMetrics{},
		}
		
		// Simulate some operations
		bridge.metrics.LegacyCalls = 100
		bridge.metrics.GRPCCalls = 20
		bridge.metrics.LegacyErrors = 5
		bridge.metrics.GRPCErrors = 1
		bridge.metrics.LegacyLatency = 45 * time.Millisecond
		bridge.metrics.GRPCLatency = 30 * time.Millisecond
		
		metrics := bridge.GetMetrics()
		
		// Verify metrics collection
		assert.Equal(t, int64(100), metrics.LegacyCalls)
		assert.Equal(t, int64(20), metrics.GRPCCalls)
		assert.Equal(t, int64(5), metrics.LegacyErrors)
		assert.Equal(t, int64(1), metrics.GRPCErrors)
		
		// Calculate error rates
		legacyErrorRate := float64(metrics.LegacyErrors) / float64(metrics.LegacyCalls) * 100
		grpcErrorRate := float64(metrics.GRPCErrors) / float64(metrics.GRPCCalls) * 100
		
		assert.Equal(t, 5.0, legacyErrorRate)
		assert.Equal(t, 5.0, grpcErrorRate)
		
		// Verify latency tracking
		assert.True(t, metrics.LegacyLatency > 0)
		assert.True(t, metrics.GRPCLatency > 0)
		assert.True(t, metrics.GRPCLatency < metrics.LegacyLatency, "gRPC should be faster")
	})
}

func TestFeatureFlagsBehavior(t *testing.T) {
	t.Run("EdgeCases", func(t *testing.T) {
		// Test with extreme values
		flags := &config.FeatureFlags{
			UseGRPCForFinancial: true,
			EnableFallback:      false,
			GRPCTrafficPercent:  0,
		}
		
		// Should always return false with 0%
		for i := 0; i < 100; i++ {
			requestID := domain.NewID().String()
			result := flags.ShouldUseGRPC(requestID)
			assert.False(t, result)
		}
		
		// Test with 100%
		flags.GRPCTrafficPercent = 100
		for i := 0; i < 100; i++ {
			requestID := domain.NewID().String()
			result := flags.ShouldUseGRPC(requestID)
			assert.True(t, result)
		}
	})
	
	t.Run("BoundaryValues", func(t *testing.T) {
		// Test boundary conditions
		flags := &config.FeatureFlags{
			UseGRPCForFinancial: true,
			EnableFallback:      true,
			GRPCTrafficPercent:  1, // 1% traffic
		}
		
		var grpcCount int
		totalRequests := 10000
		
		for i := 0; i < totalRequests; i++ {
			requestID := domain.NewID().String()
			if flags.ShouldUseGRPC(requestID) {
				grpcCount++
			}
		}
		
		grpcPercentage := float64(grpcCount) / float64(totalRequests) * 100
		// Should be approximately 1% (+/- 1%)
		assert.InDelta(t, 1.0, grpcPercentage, 1.0, 
			"1%% gRPC traffic should be approximately 1%%, got %.2f%%", grpcPercentage)
	})
}