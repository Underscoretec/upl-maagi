package performance

import (
	"fmt"
	"log"
	"os"
	"time"
)

// Initialize sets up all Go 1.25 performance optimizations
func Initialize(environment string) error {
	log.Printf("🚀 Initializing Go 1.25 Performance Optimizations for %s environment", environment)

	// 1. Configure runtime optimizations
	runtimeOptimizer := NewRuntimeOptimizer(environment)
	if err := runtimeOptimizer.ConfigureGo125Runtime(); err != nil {
		return fmt.Errorf("failed to configure runtime: %w", err)
	}

	// 2. Apply container optimizations
	containerOptimizer := NewContainerOptimizer()
	if err := containerOptimizer.OptimizeForContainer(); err != nil {
		return fmt.Errorf("failed to optimize for container: %w", err)
	}

	// 3. Start performance monitoring (if enabled)
	if shouldEnableMonitoring(environment) {
		runtimeOptimizer.StartPerformanceMonitoring(30 * time.Second)
		containerOptimizer.StartContainerMonitoring(60 * time.Second)
		log.Printf("📊 Performance monitoring started")
	}

	// 4. Enable profiling for development
	if environment == "development" || environment == "testing" {
		runtimeOptimizer.EnablePprof()
	}

	log.Printf("✅ Go 1.25 Performance Optimizations initialized successfully")
	return nil
}

// InitializeHTTPServer creates and configures an optimized HTTP server
func InitializeHTTPServer() *HTTPPerformanceOptimizer {
	optimizer := NewHTTPPerformanceOptimizer()
	log.Printf("🌐 HTTP performance optimizer initialized")
	return optimizer
}

// InitializeGRPCServer creates and configures an optimized gRPC server
func InitializeGRPCServer() *GRPCPerformanceOptimizer {
	optimizer := NewGRPCPerformanceOptimizer()
	log.Printf("📡 gRPC performance optimizer initialized")
	return optimizer
}

// shouldEnableMonitoring determines if performance monitoring should be enabled
func shouldEnableMonitoring(environment string) bool {
	// Enable monitoring for development and testing
	if environment == "development" || environment == "testing" {
		return true
	}

	// Check for explicit monitoring flag
	if os.Getenv("ENABLE_PERFORMANCE_MONITORING") == "true" {
		return true
	}

	// Disable for production by default (can be enabled via environment variable)
	return false
}

// GetPerformanceSummary returns a summary of all performance configurations
func GetPerformanceSummary() map[string]interface{} {
	summary := make(map[string]interface{})

	// Runtime information
	runtimeOptimizer := NewRuntimeOptimizer("current")
	summary["runtime"] = runtimeOptimizer.GetMemoryUsage()

	// Container information
	containerOptimizer := NewContainerOptimizer()
	summary["container"] = containerOptimizer.GetContainerInfo()

	// HTTP configuration
	httpOptimizer := NewHTTPPerformanceOptimizer()
	summary["http"] = httpOptimizer.GetPerformanceMetrics()

	// gRPC configuration
	grpcOptimizer := NewGRPCPerformanceOptimizer()
	summary["grpc"] = grpcOptimizer.GetGRPCPerformanceMetrics()

	return summary
}