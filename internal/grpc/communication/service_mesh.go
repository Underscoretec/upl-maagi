package communication

import (
	"context"
	"fmt"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"maagi/internal/grpc/client"
	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"
)

// ServiceMesh manages inter-module gRPC communication
type ServiceMesh struct {
	mu           sync.RWMutex
	services     map[string]*ServiceClient
	registry     *client.ServiceRegistry
	logger       domain.Logger
	featureFlags *config.FeatureFlags
	
	// Service discovery and load balancing
	loadBalancer LoadBalancer
	circuitBreaker CircuitBreaker
}

// ServiceClient represents a client for a specific service
type ServiceClient struct {
	Name         string
	Address      string
	Connection   *grpc.ClientConn
	HealthStatus ServiceHealthStatus
	LastHealthy  time.Time
	CallCount    int64
	ErrorCount   int64
	AvgLatency   time.Duration
}

// ServiceHealthStatus represents the health status of a service
type ServiceHealthStatus int

const (
	ServiceHealthy ServiceHealthStatus = iota
	ServiceDegraded
	ServiceUnhealthy
	ServiceUnknown
)

// LoadBalancer interface for different load balancing strategies
type LoadBalancer interface {
	SelectService(serviceName string, availableServices []*ServiceClient) (*ServiceClient, error)
}

// CircuitBreaker interface for circuit breaker pattern
type CircuitBreaker interface {
	Call(ctx context.Context, serviceName string, operation func() error) error
	IsOpen(serviceName string) bool
	Reset(serviceName string)
}

// NewServiceMesh creates a new service mesh manager
func NewServiceMesh(registry *client.ServiceRegistry, logger domain.Logger, featureFlags *config.FeatureFlags) *ServiceMesh {
	return &ServiceMesh{
		services:       make(map[string]*ServiceClient),
		registry:       registry,
		logger:         logger,
		featureFlags:   featureFlags,
		loadBalancer:   NewRoundRobinLoadBalancer(),
		circuitBreaker: NewSimpleCircuitBreaker(logger),
	}
}

// RegisterService registers a service in the mesh
func (sm *ServiceMesh) RegisterService(name, address string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// Check if service is already registered
	if _, exists := sm.services[name]; exists {
		return fmt.Errorf("service %s is already registered", name)
	}

	// Create connection through connection manager
	connManager := sm.registry.GetConnectionManager()
	config := client.DefaultConnectionConfig(address)
	
	err := connManager.RegisterService(name, config)
	if err != nil {
		return fmt.Errorf("failed to register service in connection manager: %w", err)
	}

	conn, err := connManager.GetConnection(name)
	if err != nil {
		return fmt.Errorf("failed to get connection for service %s: %w", name, err)
	}

	// Create service client
	serviceClient := &ServiceClient{
		Name:         name,
		Address:      address,
		Connection:   conn,
		HealthStatus: ServiceUnknown,
		LastHealthy:  time.Now(),
	}

	sm.services[name] = serviceClient

	sm.logger.Info("Service registered in mesh",
		domain.Field{Key: "service", Value: name},
		domain.Field{Key: "address", Value: address},
	)

	return nil
}

// CallService makes a gRPC call to another service with service-to-service patterns
func (sm *ServiceMesh) CallService(ctx context.Context, serviceName, method string, request interface{}) (interface{}, error) {
	// Get service client
	serviceClient, err := sm.getHealthyService(serviceName)
	if err != nil {
		return nil, fmt.Errorf("failed to get healthy service %s: %w", serviceName, err)
	}

	// Add service-to-service metadata
	ctx = sm.addServiceMetadata(ctx, serviceName)

	// Execute call with circuit breaker
	var result interface{}
	err = sm.circuitBreaker.Call(ctx, serviceName, func() error {
		start := time.Now()
		
		// Make the actual gRPC call
		callResult, callErr := sm.executeServiceCall(ctx, serviceClient, method, request)
		
		// Update metrics
		latency := time.Since(start)
		sm.updateServiceMetrics(serviceClient, callErr, latency)
		
		if callErr != nil {
			return callErr
		}
		
		result = callResult
		return nil
	})

	if err != nil {
		sm.logger.Error("Service call failed",
			domain.Field{Key: "service", Value: serviceName},
			domain.Field{Key: "method", Value: method},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, err
	}

	return result, nil
}

// getHealthyService returns a healthy service client
func (sm *ServiceMesh) getHealthyService(serviceName string) (*ServiceClient, error) {
	sm.mu.RLock()
	serviceClient, exists := sm.services[serviceName]
	sm.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("service %s not registered", serviceName)
	}

	// Check circuit breaker
	if sm.circuitBreaker.IsOpen(serviceName) {
		return nil, fmt.Errorf("circuit breaker is open for service %s", serviceName)
	}

	// Check service health
	if serviceClient.HealthStatus == ServiceUnhealthy {
		return nil, fmt.Errorf("service %s is unhealthy", serviceName)
	}

	return serviceClient, nil
}

// addServiceMetadata adds service-to-service authentication metadata
func (sm *ServiceMesh) addServiceMetadata(ctx context.Context, targetService string) context.Context {
	// Generate service token (in production this would be a proper JWT or mTLS cert)
	serviceToken := sm.generateServiceToken()
	
	// Add service metadata
	md := metadata.New(map[string]string{
		"x-service-id":    "maagi-backend", // Current service ID
		"x-service-token": serviceToken,
		"x-target-service": targetService,
		"x-call-timestamp": fmt.Sprintf("%d", time.Now().Unix()),
	})

	return metadata.NewOutgoingContext(ctx, md)
}

// generateServiceToken generates a service-to-service authentication token
func (sm *ServiceMesh) generateServiceToken() string {
	// This is a simplified implementation
	// In production, this would generate a proper JWT with service claims
	return fmt.Sprintf("service-token-%d", time.Now().Unix())
}

// executeServiceCall executes the actual gRPC call
func (sm *ServiceMesh) executeServiceCall(ctx context.Context, serviceClient *ServiceClient, method string, request interface{}) (interface{}, error) {
	// This is a simplified implementation
	// In a real implementation, this would use reflection or code generation
	// to dynamically invoke the appropriate gRPC method
	
	switch method {
	case "GetUser":
		// Example: call user service
		return sm.callUserService(ctx, serviceClient.Connection, request)
	case "GetProperty":
		// Example: call property service
		return sm.callPropertyService(ctx, serviceClient.Connection, request)
	case "SendNotification":
		// Example: call notification service
		return sm.callNotificationService(ctx, serviceClient.Connection, request)
	default:
		return nil, fmt.Errorf("unsupported method: %s", method)
	}
}

// callUserService calls the user service
func (sm *ServiceMesh) callUserService(ctx context.Context, conn *grpc.ClientConn, request interface{}) (interface{}, error) {
	// This would be the actual user service call
	// For now, return a mock response
	sm.logger.Debug("Calling user service", domain.Field{Key: "request", Value: fmt.Sprintf("%+v", request)})
	return map[string]interface{}{
		"user_id": "mock-user-id",
		"email":   "mock@example.com",
	}, nil
}

// callPropertyService calls the property service
func (sm *ServiceMesh) callPropertyService(ctx context.Context, conn *grpc.ClientConn, request interface{}) (interface{}, error) {
	// This would be the actual property service call
	sm.logger.Debug("Calling property service", domain.Field{Key: "request", Value: fmt.Sprintf("%+v", request)})
	return map[string]interface{}{
		"property_id": "mock-property-id",
		"title":       "Mock Property",
	}, nil
}

// callNotificationService calls the notification service
func (sm *ServiceMesh) callNotificationService(ctx context.Context, conn *grpc.ClientConn, request interface{}) (interface{}, error) {
	// This would be the actual notification service call
	sm.logger.Debug("Calling notification service", domain.Field{Key: "request", Value: fmt.Sprintf("%+v", request)})
	return map[string]interface{}{
		"notification_id": "mock-notification-id",
		"status":          "sent",
	}, nil
}

// updateServiceMetrics updates metrics for a service
func (sm *ServiceMesh) updateServiceMetrics(serviceClient *ServiceClient, err error, latency time.Duration) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	serviceClient.CallCount++
	
	if err != nil {
		serviceClient.ErrorCount++
		serviceClient.HealthStatus = ServiceDegraded
	} else {
		serviceClient.LastHealthy = time.Now()
		serviceClient.HealthStatus = ServiceHealthy
	}

	// Update average latency (simple rolling average)
	if serviceClient.CallCount == 1 {
		serviceClient.AvgLatency = latency
	} else {
		serviceClient.AvgLatency = (serviceClient.AvgLatency + latency) / 2
	}
}

// GetServiceMetrics returns metrics for all services
func (sm *ServiceMesh) GetServiceMetrics() map[string]ServiceMetrics {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	metrics := make(map[string]ServiceMetrics)
	for name, client := range sm.services {
		metrics[name] = ServiceMetrics{
			ServiceName:   name,
			Address:       client.Address,
			HealthStatus:  client.HealthStatus.String(),
			CallCount:     client.CallCount,
			ErrorCount:    client.ErrorCount,
			ErrorRate:     float64(client.ErrorCount) / float64(client.CallCount),
			AvgLatency:    client.AvgLatency,
			LastHealthy:   client.LastHealthy,
		}
	}

	return metrics
}

// ServiceMetrics holds metrics for a service
type ServiceMetrics struct {
	ServiceName   string            `json:"service_name"`
	Address       string            `json:"address"`
	HealthStatus  string            `json:"health_status"`
	CallCount     int64             `json:"call_count"`
	ErrorCount    int64             `json:"error_count"`
	ErrorRate     float64           `json:"error_rate"`
	AvgLatency    time.Duration     `json:"avg_latency"`
	LastHealthy   time.Time         `json:"last_healthy"`
}

// String returns string representation of service health status
func (s ServiceHealthStatus) String() string {
	switch s {
	case ServiceHealthy:
		return "healthy"
	case ServiceDegraded:
		return "degraded"
	case ServiceUnhealthy:
		return "unhealthy"
	default:
		return "unknown"
	}
}

// HealthCheck performs health checks on all registered services
func (sm *ServiceMesh) HealthCheck(ctx context.Context) map[string]error {
	sm.mu.RLock()
	services := make(map[string]*ServiceClient)
	for name, client := range sm.services {
		services[name] = client
	}
	sm.mu.RUnlock()

	results := make(map[string]error)
	for name, client := range services {
		// Perform health check
		err := sm.performServiceHealthCheck(ctx, client)
		results[name] = err

		// Update health status
		sm.mu.Lock()
		if err != nil {
			client.HealthStatus = ServiceUnhealthy
		} else {
			client.HealthStatus = ServiceHealthy
			client.LastHealthy = time.Now()
		}
		sm.mu.Unlock()
	}

	return results
}

// performServiceHealthCheck performs health check for a single service
func (sm *ServiceMesh) performServiceHealthCheck(ctx context.Context, client *ServiceClient) error {
	// Use gRPC health checking protocol if available
	// For now, just check connection state
	if client.Connection == nil {
		return fmt.Errorf("no connection available")
	}

	state := client.Connection.GetState()
	if state.String() != "READY" && state.String() != "IDLE" {
		return fmt.Errorf("connection not ready: %s", state.String())
	}

	return nil
}

// StartHealthCheckRoutine starts background health check routine
func (sm *ServiceMesh) StartHealthCheckRoutine(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				results := sm.HealthCheck(ctx)
				
				// Log unhealthy services
				for serviceName, err := range results {
					if err != nil {
						sm.logger.Warn("Service health check failed",
							domain.Field{Key: "service", Value: serviceName},
							domain.Field{Key: "error", Value: err.Error()},
						)
					}
				}
			}
		}
	}()
}

// Close closes all service connections
func (sm *ServiceMesh) Close() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	var errors []error
	for name, client := range sm.services {
		if client.Connection != nil {
			if err := client.Connection.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close %s: %w", name, err))
			}
		}
	}

	sm.services = make(map[string]*ServiceClient)

	if len(errors) > 0 {
		return fmt.Errorf("errors closing services: %v", errors)
	}

	sm.logger.Info("Service mesh closed")
	return nil
}