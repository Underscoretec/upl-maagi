package communication

import (
	"fmt"
	"sync"
	"sync/atomic"
)

// RoundRobinLoadBalancer implements round-robin load balancing
type RoundRobinLoadBalancer struct {
	counters map[string]*int64
	mu       sync.RWMutex
}

// NewRoundRobinLoadBalancer creates a new round-robin load balancer
func NewRoundRobinLoadBalancer() *RoundRobinLoadBalancer {
	return &RoundRobinLoadBalancer{
		counters: make(map[string]*int64),
	}
}

// SelectService selects a service using round-robin algorithm
func (lb *RoundRobinLoadBalancer) SelectService(serviceName string, availableServices []*ServiceClient) (*ServiceClient, error) {
	if len(availableServices) == 0 {
		return nil, fmt.Errorf("no available services for %s", serviceName)
	}

	if len(availableServices) == 1 {
		return availableServices[0], nil
	}

	// Get or create counter for this service
	lb.mu.RLock()
	counter, exists := lb.counters[serviceName]
	lb.mu.RUnlock()

	if !exists {
		lb.mu.Lock()
		counter, exists = lb.counters[serviceName]
		if !exists {
			counter = new(int64)
			lb.counters[serviceName] = counter
		}
		lb.mu.Unlock()
	}

	// Get next service using round-robin
	index := atomic.AddInt64(counter, 1) % int64(len(availableServices))
	return availableServices[index], nil
}

// WeightedRoundRobinLoadBalancer implements weighted round-robin load balancing
type WeightedRoundRobinLoadBalancer struct {
	weights  map[string]map[string]int // service -> instance -> weight
	counters map[string]*int64
	mu       sync.RWMutex
}

// NewWeightedRoundRobinLoadBalancer creates a new weighted round-robin load balancer
func NewWeightedRoundRobinLoadBalancer() *WeightedRoundRobinLoadBalancer {
	return &WeightedRoundRobinLoadBalancer{
		weights:  make(map[string]map[string]int),
		counters: make(map[string]*int64),
	}
}

// SetWeight sets the weight for a service instance
func (lb *WeightedRoundRobinLoadBalancer) SetWeight(serviceName, instanceAddress string, weight int) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if lb.weights[serviceName] == nil {
		lb.weights[serviceName] = make(map[string]int)
	}
	lb.weights[serviceName][instanceAddress] = weight
}

// SelectService selects a service using weighted round-robin algorithm
func (lb *WeightedRoundRobinLoadBalancer) SelectService(serviceName string, availableServices []*ServiceClient) (*ServiceClient, error) {
	if len(availableServices) == 0 {
		return nil, fmt.Errorf("no available services for %s", serviceName)
	}

	if len(availableServices) == 1 {
		return availableServices[0], nil
	}

	lb.mu.RLock()
	serviceWeights, hasWeights := lb.weights[serviceName]
	lb.mu.RUnlock()

	if !hasWeights {
		// Fall back to simple round-robin if no weights configured
		return (&RoundRobinLoadBalancer{}).SelectService(serviceName, availableServices)
	}

	// Build weighted list
	var weightedServices []*ServiceClient
	for _, service := range availableServices {
		weight, exists := serviceWeights[service.Address]
		if !exists {
			weight = 1 // Default weight
		}
		
		// Add service 'weight' number of times to the list
		for i := 0; i < weight; i++ {
			weightedServices = append(weightedServices, service)
		}
	}

	if len(weightedServices) == 0 {
		return availableServices[0], nil
	}

	// Get or create counter
	lb.mu.RLock()
	counter, exists := lb.counters[serviceName]
	lb.mu.RUnlock()

	if !exists {
		lb.mu.Lock()
		counter, exists = lb.counters[serviceName]
		if !exists {
			counter = new(int64)
			lb.counters[serviceName] = counter
		}
		lb.mu.Unlock()
	}

	// Select using round-robin on weighted list
	index := atomic.AddInt64(counter, 1) % int64(len(weightedServices))
	return weightedServices[index], nil
}

// LeastConnectionsLoadBalancer implements least connections load balancing
type LeastConnectionsLoadBalancer struct{}

// NewLeastConnectionsLoadBalancer creates a new least connections load balancer
func NewLeastConnectionsLoadBalancer() *LeastConnectionsLoadBalancer {
	return &LeastConnectionsLoadBalancer{}
}

// SelectService selects the service with the least active connections
func (lb *LeastConnectionsLoadBalancer) SelectService(serviceName string, availableServices []*ServiceClient) (*ServiceClient, error) {
	if len(availableServices) == 0 {
		return nil, fmt.Errorf("no available services for %s", serviceName)
	}

	if len(availableServices) == 1 {
		return availableServices[0], nil
	}

	// Find service with least error rate as proxy for least connections
	var bestService *ServiceClient
	bestErrorRate := float64(1.0) // Start with maximum error rate

	for _, service := range availableServices {
		// Skip unhealthy services
		if service.HealthStatus == ServiceUnhealthy {
			continue
		}

		errorRate := float64(0)
		if service.CallCount > 0 {
			errorRate = float64(service.ErrorCount) / float64(service.CallCount)
		}

		// Prefer service with lower error rate
		if bestService == nil || errorRate < bestErrorRate {
			bestService = service
			bestErrorRate = errorRate
		}
	}

	if bestService == nil {
		// All services are unhealthy, return the first one
		return availableServices[0], nil
	}

	return bestService, nil
}

// LatencyBasedLoadBalancer selects services based on average latency
type LatencyBasedLoadBalancer struct{}

// NewLatencyBasedLoadBalancer creates a new latency-based load balancer
func NewLatencyBasedLoadBalancer() *LatencyBasedLoadBalancer {
	return &LatencyBasedLoadBalancer{}
}

// SelectService selects the service with the lowest average latency
func (lb *LatencyBasedLoadBalancer) SelectService(serviceName string, availableServices []*ServiceClient) (*ServiceClient, error) {
	if len(availableServices) == 0 {
		return nil, fmt.Errorf("no available services for %s", serviceName)
	}

	if len(availableServices) == 1 {
		return availableServices[0], nil
	}

	// Find service with lowest average latency
	var bestService *ServiceClient

	for _, service := range availableServices {
		// Skip unhealthy services
		if service.HealthStatus == ServiceUnhealthy {
			continue
		}

		// Skip services with no call history
		if service.CallCount == 0 {
			continue
		}

		// Prefer service with lower average latency
		if bestService == nil || service.AvgLatency < bestService.AvgLatency {
			bestService = service
		}
	}

	if bestService == nil {
		// No service has call history, use first available
		for _, service := range availableServices {
			if service.HealthStatus != ServiceUnhealthy {
				return service, nil
			}
		}
		// All services unhealthy, return first one
		return availableServices[0], nil
	}

	return bestService, nil
}