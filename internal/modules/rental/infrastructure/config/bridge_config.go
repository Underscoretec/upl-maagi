package config

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"strconv"
	"time"
)

// BridgeConfig holds configuration for the payment service bridge
type BridgeConfig struct {
	// Traffic routing configuration
	GRPCTrafficPercent int  `json:"grpc_traffic_percent"` // 0-100
	UseGRPCForPayments bool `json:"use_grpc_for_payments"`
	
	// Fallback and resilience configuration  
	EnableFallback    bool `json:"enable_fallback"`
	MaxRetries        int  `json:"max_retries"`
	FallbackTimeout   time.Duration `json:"fallback_timeout"`
	
	// Circuit breaker configuration
	CircuitBreaker CircuitBreakerConfig `json:"circuit_breaker"`
	
	// gRPC client configuration
	GRPCServerAddress     string        `json:"grpc_server_address"`
	ConnectionTimeout     time.Duration `json:"connection_timeout"`
	RequestTimeout        time.Duration `json:"request_timeout"`
	
	// Monitoring configuration
	EnableMetrics bool `json:"enable_metrics"`
	MetricsPrefix string `json:"metrics_prefix"`
}

// CircuitBreakerConfig holds circuit breaker settings
type CircuitBreakerConfig struct {
	Enabled              bool          `json:"enabled"`
	MaxFailures          int           `json:"max_failures"`
	ResetTimeout         time.Duration `json:"reset_timeout"`
	FailureRateThreshold float64       `json:"failure_rate_threshold"`
	MinimumRequests      int           `json:"minimum_requests"`
}

// DefaultBridgeConfig returns a safe default configuration
func DefaultBridgeConfig() *BridgeConfig {
	return &BridgeConfig{
		// Conservative defaults - start with legacy
		GRPCTrafficPercent: 0,  // Start with 0% gRPC traffic
		UseGRPCForPayments: false,
		
		// Enable fallback for safety
		EnableFallback:  true,
		MaxRetries:      3,
		FallbackTimeout: time.Second * 5,
		
		// Circuit breaker settings
		CircuitBreaker: CircuitBreakerConfig{
			Enabled:              true,
			MaxFailures:          5,
			ResetTimeout:         time.Second * 30,
			FailureRateThreshold: 0.5, // 50% failure rate
			MinimumRequests:      10,
		},
		
		// gRPC client configuration
		GRPCServerAddress: "localhost:9090",
		ConnectionTimeout: time.Second * 5,
		RequestTimeout:    time.Second * 30,
		
		// Monitoring
		EnableMetrics: true,
		MetricsPrefix: "payment_bridge",
	}
}

// LoadBridgeConfigFromEnv loads configuration from environment variables
func LoadBridgeConfigFromEnv() *BridgeConfig {
	config := DefaultBridgeConfig()
	
	// Load traffic percentage from environment
	if val := os.Getenv("GRPC_TRAFFIC_PERCENT"); val != "" {
		if percent, err := strconv.Atoi(val); err == nil && percent >= 0 && percent <= 100 {
			config.GRPCTrafficPercent = percent
		}
	}
	
	// Load feature flag for using gRPC payments (overrides traffic percent logic)
	if val := os.Getenv("USE_GRPC_FOR_PAYMENTS"); val != "" {
		config.UseGRPCForPayments = val == "true"
	} else {
		// Default logic: enable gRPC if any traffic percentage is set
		config.UseGRPCForPayments = config.GRPCTrafficPercent > 0
	}
	
	// Load other environment variables
	if val := os.Getenv("ENABLE_GRPC_FALLBACK"); val != "" {
		config.EnableFallback = val == "true"
	}
	
	if val := os.Getenv("GRPC_SERVER_ADDRESS"); val != "" {
		config.GRPCServerAddress = val
	}
	
	if val := os.Getenv("GRPC_MAX_RETRIES"); val != "" {
		if retries, err := strconv.Atoi(val); err == nil && retries >= 0 {
			config.MaxRetries = retries
		}
	}
	
	// Circuit breaker configuration
	if val := os.Getenv("CIRCUIT_BREAKER_ENABLED"); val != "" {
		config.CircuitBreaker.Enabled = val == "true"
	}
	
	if val := os.Getenv("CIRCUIT_BREAKER_MAX_FAILURES"); val != "" {
		if failures, err := strconv.Atoi(val); err == nil && failures > 0 {
			config.CircuitBreaker.MaxFailures = failures
		}
	}
	
	if val := os.Getenv("CIRCUIT_BREAKER_RESET_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.CircuitBreaker.ResetTimeout = timeout
		}
	}
	
	if val := os.Getenv("CIRCUIT_BREAKER_FAILURE_RATE_THRESHOLD"); val != "" {
		if threshold, err := strconv.ParseFloat(val, 64); err == nil && threshold >= 0 && threshold <= 1 {
			config.CircuitBreaker.FailureRateThreshold = threshold
		}
	}
	
	if val := os.Getenv("CIRCUIT_BREAKER_MINIMUM_REQUESTS"); val != "" {
		if requests, err := strconv.Atoi(val); err == nil && requests > 0 {
			config.CircuitBreaker.MinimumRequests = requests
		}
	}
	
	// gRPC client timeouts
	if val := os.Getenv("GRPC_CONNECTION_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.ConnectionTimeout = timeout
		}
	}
	
	if val := os.Getenv("GRPC_REQUEST_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.RequestTimeout = timeout
		}
	}
	
	if val := os.Getenv("GRPC_FALLBACK_TIMEOUT"); val != "" {
		if timeout, err := time.ParseDuration(val); err == nil {
			config.FallbackTimeout = timeout
		}
	}
	
	// Monitoring configuration
	if val := os.Getenv("ENABLE_BRIDGE_METRICS"); val != "" {
		config.EnableMetrics = val == "true"
	}
	
	if val := os.Getenv("BRIDGE_METRICS_PREFIX"); val != "" {
		config.MetricsPrefix = val
	}
	
	return config
}

// ShouldUseGRPC determines if a request should use gRPC based on consistent hashing
func (c *BridgeConfig) ShouldUseGRPC(requestID string) bool {
	// If gRPC is disabled globally, always use legacy
	if !c.UseGRPCForPayments || c.GRPCTrafficPercent == 0 {
		return false
	}
	
	// If 100% traffic, always use gRPC
	if c.GRPCTrafficPercent >= 100 {
		return true
	}
	
	// Use consistent hashing for deterministic routing
	hash := sha256.Sum256([]byte(requestID))
	hashValue := binary.BigEndian.Uint64(hash[:8])
	threshold := uint64(float64(^uint64(0)) * (float64(c.GRPCTrafficPercent) / 100.0))
	
	return hashValue <= threshold
}

// IsValid validates the configuration
func (c *BridgeConfig) IsValid() error {
	if c.GRPCTrafficPercent < 0 || c.GRPCTrafficPercent > 100 {
		return fmt.Errorf("grpc_traffic_percent must be between 0 and 100, got %d", c.GRPCTrafficPercent)
	}
	
	if c.MaxRetries < 0 {
		return fmt.Errorf("max_retries must be non-negative, got %d", c.MaxRetries)
	}
	
	if c.GRPCServerAddress == "" {
		return fmt.Errorf("grpc_server_address cannot be empty")
	}
	
	if c.CircuitBreaker.MaxFailures <= 0 {
		return fmt.Errorf("circuit_breaker.max_failures must be positive, got %d", c.CircuitBreaker.MaxFailures)
	}
	
	if c.CircuitBreaker.FailureRateThreshold < 0 || c.CircuitBreaker.FailureRateThreshold > 1 {
		return fmt.Errorf("circuit_breaker.failure_rate_threshold must be between 0 and 1, got %f", c.CircuitBreaker.FailureRateThreshold)
	}
	
	return nil
}

// String returns a string representation of the configuration
func (c *BridgeConfig) String() string {
	return fmt.Sprintf("BridgeConfig{GRPCTraffic: %d%%, UseGRPC: %v, Fallback: %v, Server: %s}", 
		c.GRPCTrafficPercent, c.UseGRPCForPayments, c.EnableFallback, c.GRPCServerAddress)
}