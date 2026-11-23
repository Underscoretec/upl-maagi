package communication

import (
	"context"
	"fmt"
	"sync"
	"time"

	"maagi/internal/shared/domain"
)

// CircuitBreakerState represents the state of a circuit breaker
type CircuitBreakerState int

const (
	CircuitBreakerClosed CircuitBreakerState = iota
	CircuitBreakerOpen
	CircuitBreakerHalfOpen
)

// String returns string representation of circuit breaker state
func (s CircuitBreakerState) String() string {
	switch s {
	case CircuitBreakerClosed:
		return "closed"
	case CircuitBreakerOpen:
		return "open"
	case CircuitBreakerHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// SimpleCircuitBreaker implements a simple circuit breaker pattern
type SimpleCircuitBreaker struct {
	mu               sync.RWMutex
	circuits         map[string]*circuitBreakerState
	logger           domain.Logger
	
	// Configuration
	failureThreshold int
	successThreshold int
	timeout          time.Duration
}

// circuitBreakerState holds the state for a single service circuit
type circuitBreakerState struct {
	state            CircuitBreakerState
	failureCount     int
	successCount     int
	lastFailureTime  time.Time
	lastSuccessTime  time.Time
	nextAttemptTime  time.Time
}

// NewSimpleCircuitBreaker creates a new simple circuit breaker
func NewSimpleCircuitBreaker(logger domain.Logger) *SimpleCircuitBreaker {
	return &SimpleCircuitBreaker{
		circuits:         make(map[string]*circuitBreakerState),
		logger:           logger,
		failureThreshold: 5,
		successThreshold: 3,
		timeout:          60 * time.Second,
	}
}

// Call executes the operation with circuit breaker protection
func (cb *SimpleCircuitBreaker) Call(ctx context.Context, serviceName string, operation func() error) error {
	// Check if circuit is open
	if cb.IsOpen(serviceName) {
		return fmt.Errorf("circuit breaker is open for service %s", serviceName)
	}

	// Execute the operation
	err := operation()

	// Update circuit state based on result
	cb.recordResult(serviceName, err)

	return err
}

// IsOpen checks if the circuit breaker is open for a service
func (cb *SimpleCircuitBreaker) IsOpen(serviceName string) bool {
	cb.mu.RLock()
	circuit, exists := cb.circuits[serviceName]
	cb.mu.RUnlock()

	if !exists {
		return false // Circuit doesn't exist, so it's not open
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()

	switch circuit.state {
	case CircuitBreakerClosed:
		return false
		
	case CircuitBreakerOpen:
		// Check if timeout has passed
		if now.After(circuit.nextAttemptTime) {
			// Transition to half-open
			circuit.state = CircuitBreakerHalfOpen
			circuit.successCount = 0
			cb.logger.Info("Circuit breaker transitioned to half-open",
				domain.Field{Key: "service", Value: serviceName},
			)
			return false
		}
		return true
		
	case CircuitBreakerHalfOpen:
		return false
		
	default:
		return false
	}
}

// Reset resets the circuit breaker for a service
func (cb *SimpleCircuitBreaker) Reset(serviceName string) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	circuit, exists := cb.circuits[serviceName]
	if !exists {
		return
	}

	circuit.state = CircuitBreakerClosed
	circuit.failureCount = 0
	circuit.successCount = 0
	
	cb.logger.Info("Circuit breaker reset",
		domain.Field{Key: "service", Value: serviceName},
	)
}

// recordResult records the result of an operation and updates circuit state
func (cb *SimpleCircuitBreaker) recordResult(serviceName string, err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	// Get or create circuit state
	circuit, exists := cb.circuits[serviceName]
	if !exists {
		circuit = &circuitBreakerState{
			state: CircuitBreakerClosed,
		}
		cb.circuits[serviceName] = circuit
	}

	now := time.Now()

	if err != nil {
		// Record failure
		circuit.failureCount++
		circuit.lastFailureTime = now

		switch circuit.state {
		case CircuitBreakerClosed:
			if circuit.failureCount >= cb.failureThreshold {
				// Open the circuit
				cb.openCircuit(serviceName, circuit)
			}
			
		case CircuitBreakerHalfOpen:
			// Failure in half-open state, go back to open
			cb.openCircuit(serviceName, circuit)
		}
	} else {
		// Record success
		circuit.successCount++
		circuit.lastSuccessTime = now
		circuit.failureCount = 0 // Reset failure count on success

		switch circuit.state {
		case CircuitBreakerHalfOpen:
			if circuit.successCount >= cb.successThreshold {
				// Close the circuit
				cb.closeCircuit(serviceName, circuit)
			}
		}
	}
}

// openCircuit opens the circuit breaker
func (cb *SimpleCircuitBreaker) openCircuit(serviceName string, circuit *circuitBreakerState) {
	circuit.state = CircuitBreakerOpen
	circuit.nextAttemptTime = time.Now().Add(cb.timeout)
	
	cb.logger.Warn("Circuit breaker opened",
		domain.Field{Key: "service", Value: serviceName},
		domain.Field{Key: "failure_count", Value: circuit.failureCount},
		domain.Field{Key: "next_attempt", Value: circuit.nextAttemptTime.Format(time.RFC3339)},
	)
}

// closeCircuit closes the circuit breaker
func (cb *SimpleCircuitBreaker) closeCircuit(serviceName string, circuit *circuitBreakerState) {
	circuit.state = CircuitBreakerClosed
	circuit.failureCount = 0
	circuit.successCount = 0
	
	cb.logger.Info("Circuit breaker closed",
		domain.Field{Key: "service", Value: serviceName},
	)
}

// GetCircuitState returns the current state of a circuit
func (cb *SimpleCircuitBreaker) GetCircuitState(serviceName string) CircuitBreakerInfo {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	circuit, exists := cb.circuits[serviceName]
	if !exists {
		return CircuitBreakerInfo{
			ServiceName: serviceName,
			State:       "not_initialized",
		}
	}

	return CircuitBreakerInfo{
		ServiceName:      serviceName,
		State:            circuit.state.String(),
		FailureCount:     circuit.failureCount,
		SuccessCount:     circuit.successCount,
		LastFailureTime:  circuit.lastFailureTime,
		LastSuccessTime:  circuit.lastSuccessTime,
		NextAttemptTime:  circuit.nextAttemptTime,
	}
}

// GetAllCircuitStates returns the state of all circuits
func (cb *SimpleCircuitBreaker) GetAllCircuitStates() map[string]CircuitBreakerInfo {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	states := make(map[string]CircuitBreakerInfo)
	for serviceName, circuit := range cb.circuits {
		states[serviceName] = CircuitBreakerInfo{
			ServiceName:      serviceName,
			State:            circuit.state.String(),
			FailureCount:     circuit.failureCount,
			SuccessCount:     circuit.successCount,
			LastFailureTime:  circuit.lastFailureTime,
			LastSuccessTime:  circuit.lastSuccessTime,
			NextAttemptTime:  circuit.nextAttemptTime,
		}
	}

	return states
}

// CircuitBreakerInfo holds information about a circuit breaker
type CircuitBreakerInfo struct {
	ServiceName      string    `json:"service_name"`
	State            string    `json:"state"`
	FailureCount     int       `json:"failure_count"`
	SuccessCount     int       `json:"success_count"`
	LastFailureTime  time.Time `json:"last_failure_time"`
	LastSuccessTime  time.Time `json:"last_success_time"`
	NextAttemptTime  time.Time `json:"next_attempt_time"`
}

// AdaptiveCircuitBreaker implements an adaptive circuit breaker that adjusts thresholds
type AdaptiveCircuitBreaker struct {
	*SimpleCircuitBreaker
	
	// Adaptive parameters
	baseFailureThreshold int
	baseSuccessThreshold int
	adaptiveFactor       float64
	windowSize           time.Duration
}

// NewAdaptiveCircuitBreaker creates a new adaptive circuit breaker
func NewAdaptiveCircuitBreaker(logger domain.Logger) *AdaptiveCircuitBreaker {
	return &AdaptiveCircuitBreaker{
		SimpleCircuitBreaker: NewSimpleCircuitBreaker(logger),
		baseFailureThreshold: 5,
		baseSuccessThreshold: 3,
		adaptiveFactor:       0.1,
		windowSize:           5 * time.Minute,
	}
}

// Call executes the operation with adaptive circuit breaker protection
func (acb *AdaptiveCircuitBreaker) Call(ctx context.Context, serviceName string, operation func() error) error {
	// Adjust thresholds based on recent performance
	acb.adjustThresholds(serviceName)
	
	// Use parent implementation
	return acb.SimpleCircuitBreaker.Call(ctx, serviceName, operation)
}

// adjustThresholds adjusts failure and success thresholds based on service performance
func (acb *AdaptiveCircuitBreaker) adjustThresholds(serviceName string) {
	acb.mu.Lock()
	defer acb.mu.Unlock()

	circuit, exists := acb.circuits[serviceName]
	if !exists {
		return
	}

	now := time.Now()
	windowStart := now.Add(-acb.windowSize)

	// Calculate error rate in the recent window
	// This is a simplified implementation - in practice, you'd maintain a sliding window
	var errorRate float64
	if circuit.lastFailureTime.After(windowStart) && circuit.lastSuccessTime.After(windowStart) {
		totalCalls := circuit.failureCount + circuit.successCount
		if totalCalls > 0 {
			errorRate = float64(circuit.failureCount) / float64(totalCalls)
		}
	}

	// Adjust thresholds based on error rate
	if errorRate > 0.2 { // High error rate
		acb.failureThreshold = int(float64(acb.baseFailureThreshold) * (1 - acb.adaptiveFactor))
		acb.successThreshold = int(float64(acb.baseSuccessThreshold) * (1 + acb.adaptiveFactor))
	} else if errorRate < 0.05 { // Low error rate
		acb.failureThreshold = int(float64(acb.baseFailureThreshold) * (1 + acb.adaptiveFactor))
		acb.successThreshold = int(float64(acb.baseSuccessThreshold) * (1 - acb.adaptiveFactor))
	} else {
		// Normal error rate, use base thresholds
		acb.failureThreshold = acb.baseFailureThreshold
		acb.successThreshold = acb.baseSuccessThreshold
	}

	// Ensure thresholds don't go below minimum values
	if acb.failureThreshold < 2 {
		acb.failureThreshold = 2
	}
	if acb.successThreshold < 1 {
		acb.successThreshold = 1
	}
}