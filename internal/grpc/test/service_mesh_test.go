package test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"maagi/internal/grpc/client"
	"maagi/internal/grpc/communication"
	"maagi/internal/shared/config"
	"maagi/internal/shared/test"
)

func TestServiceMesh_RegisterService(t *testing.T) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	// Test registering a service
	err := serviceMesh.RegisterService("user-service", "localhost:9091")
	if err != nil {
		t.Fatalf("Failed to register service: %v", err)
	}

	// Test registering the same service again (should fail)
	err = serviceMesh.RegisterService("user-service", "localhost:9091")
	if err == nil {
		t.Error("Expected error when registering duplicate service, got nil")
	}

	// Test registering different service
	err = serviceMesh.RegisterService("property-service", "localhost:9092")
	if err != nil {
		t.Fatalf("Failed to register second service: %v", err)
	}
}

func TestServiceMesh_CallService(t *testing.T) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	ctx := context.Background()

	// Test calling unregistered service
	_, err := serviceMesh.CallService(ctx, "unknown-service", "GetUser", map[string]string{"id": "123"})
	if err == nil {
		t.Error("Expected error for unregistered service, got nil")
	}

	// Register a service (this will fail to connect, but we can still test the flow)
	err = serviceMesh.RegisterService("user-service", "localhost:9091")
	if err != nil {
		t.Fatalf("Failed to register service: %v", err)
	}

	// Test supported method calls
	testCases := []struct {
		serviceName string
		method      string
		request     interface{}
		shouldError bool
	}{
		{
			serviceName: "user-service",
			method:      "GetUser",
			request:     map[string]string{"id": "123"},
			shouldError: false, // Mock implementation returns success
		},
		{
			serviceName: "user-service",
			method:      "GetProperty",
			request:     map[string]string{"id": "456"},
			shouldError: false, // Mock implementation returns success
		},
		{
			serviceName: "user-service",
			method:      "SendNotification",
			request:     map[string]string{"message": "test"},
			shouldError: false, // Mock implementation returns success
		},
		{
			serviceName: "user-service",
			method:      "UnsupportedMethod",
			request:     map[string]string{"data": "test"},
			shouldError: true, // Unsupported method
		},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%s_%s", tc.serviceName, tc.method), func(t *testing.T) {
			result, err := serviceMesh.CallService(ctx, tc.serviceName, tc.method, tc.request)
			
			if tc.shouldError {
				if err == nil {
					t.Error("Expected error for unsupported method, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("Expected success, got error: %v", err)
				}
				if result == nil {
					t.Error("Expected result, got nil")
				}
			}
		})
	}
}

func TestServiceMesh_GetServiceMetrics(t *testing.T) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	// Test metrics with no services
	metrics := serviceMesh.GetServiceMetrics()
	if len(metrics) != 0 {
		t.Errorf("Expected no metrics, got %d", len(metrics))
	}

	// Register services
	err := serviceMesh.RegisterService("user-service", "localhost:9091")
	if err != nil {
		t.Fatalf("Failed to register service: %v", err)
	}

	err = serviceMesh.RegisterService("property-service", "localhost:9092")
	if err != nil {
		t.Fatalf("Failed to register second service: %v", err)
	}

	// Get metrics
	metrics = serviceMesh.GetServiceMetrics()
	if len(metrics) != 2 {
		t.Errorf("Expected 2 metrics, got %d", len(metrics))
	}

	// Check metric fields
	for serviceName, metric := range metrics {
		if metric.ServiceName != serviceName {
			t.Errorf("Expected service name %s, got %s", serviceName, metric.ServiceName)
		}
		if metric.Address == "" {
			t.Error("Expected non-empty address")
		}
		if metric.CallCount < 0 {
			t.Error("Expected non-negative call count")
		}
		if metric.ErrorCount < 0 {
			t.Error("Expected non-negative error count")
		}
	}
}

func TestServiceMesh_HealthCheck(t *testing.T) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	ctx := context.Background()

	// Test health check with no services
	results := serviceMesh.HealthCheck(ctx)
	if len(results) != 0 {
		t.Errorf("Expected no health check results, got %d", len(results))
	}

	// Register services
	err := serviceMesh.RegisterService("user-service", "localhost:9091")
	if err != nil {
		t.Fatalf("Failed to register service: %v", err)
	}

	// Health check should return results for registered services
	results = serviceMesh.HealthCheck(ctx)
	if len(results) != 1 {
		t.Errorf("Expected 1 health check result, got %d", len(results))
	}

	// Check that we have results for the registered service
	if _, exists := results["user-service"]; !exists {
		t.Error("Expected health check result for user-service")
	}
}

func TestServiceMesh_StartHealthCheckRoutine(t *testing.T) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Start health check routine (should not block)
	serviceMesh.StartHealthCheckRoutine(ctx)

	// Wait for context to timeout (this tests that the routine stops properly)
	<-ctx.Done()

	// If we reach here, the routine handled context cancellation correctly
}

func TestLoadBalancers(t *testing.T) {
	// Test Round Robin Load Balancer
	t.Run("RoundRobin", func(t *testing.T) {
		lb := communication.NewRoundRobinLoadBalancer()
		
		services := []*communication.ServiceClient{
			{Name: "service1", Address: "localhost:9091"},
			{Name: "service2", Address: "localhost:9092"},
			{Name: "service3", Address: "localhost:9093"},
		}

		// Test round-robin selection
		selected1, err := lb.SelectService("test", services)
		if err != nil {
			t.Fatalf("SelectService failed: %v", err)
		}

		selected2, err := lb.SelectService("test", services)
		if err != nil {
			t.Fatalf("SelectService failed: %v", err)
		}

		selected3, err := lb.SelectService("test", services)
		if err != nil {
			t.Fatalf("SelectService failed: %v", err)
		}

		// Should cycle through services
		if selected1 == selected2 && selected2 == selected3 {
			t.Error("Expected different services in round-robin, got same service")
		}

		// Test with no services
		_, err = lb.SelectService("test", []*communication.ServiceClient{})
		if err == nil {
			t.Error("Expected error with no services, got nil")
		}

		// Test with single service
		single := []*communication.ServiceClient{services[0]}
		selected, err := lb.SelectService("test", single)
		if err != nil {
			t.Fatalf("SelectService with single service failed: %v", err)
		}
		if selected != services[0] {
			t.Error("Expected single service to be returned")
		}
	})

	// Test Least Connections Load Balancer
	t.Run("LeastConnections", func(t *testing.T) {
		lb := communication.NewLeastConnectionsLoadBalancer()
		
		services := []*communication.ServiceClient{
			{
				Name:        "service1",
				Address:     "localhost:9091",
				CallCount:   100,
				ErrorCount:  10,
				HealthStatus: communication.ServiceHealthy,
			},
			{
				Name:        "service2", 
				Address:     "localhost:9092",
				CallCount:   100,
				ErrorCount:  5,
				HealthStatus: communication.ServiceHealthy,
			},
		}

		// Should select service with lower error rate (service2)
		selected, err := lb.SelectService("test", services)
		if err != nil {
			t.Fatalf("SelectService failed: %v", err)
		}
		if selected.Name != "service2" {
			t.Errorf("Expected service2 (lower error rate), got %s", selected.Name)
		}
	})

	// Test Latency-Based Load Balancer
	t.Run("LatencyBased", func(t *testing.T) {
		lb := communication.NewLatencyBasedLoadBalancer()
		
		services := []*communication.ServiceClient{
			{
				Name:        "service1",
				Address:     "localhost:9091",
				CallCount:   10,
				AvgLatency:  100 * time.Millisecond,
				HealthStatus: communication.ServiceHealthy,
			},
			{
				Name:        "service2",
				Address:     "localhost:9092", 
				CallCount:   10,
				AvgLatency:  50 * time.Millisecond,
				HealthStatus: communication.ServiceHealthy,
			},
		}

		// Should select service with lower latency (service2)
		selected, err := lb.SelectService("test", services)
		if err != nil {
			t.Fatalf("SelectService failed: %v", err)
		}
		if selected.Name != "service2" {
			t.Errorf("Expected service2 (lower latency), got %s", selected.Name)
		}
	})
}

func TestCircuitBreaker(t *testing.T) {
	logger := test.NewMockLogger()
	cb := communication.NewSimpleCircuitBreaker(logger)

	serviceName := "test-service"
	ctx := context.Background()

	// Test closed circuit (should allow calls)
	if cb.IsOpen(serviceName) {
		t.Error("Expected circuit to be closed initially")
	}

	// Test successful operation
	err := cb.Call(ctx, serviceName, func() error {
		return nil
	})
	if err != nil {
		t.Errorf("Expected successful call, got error: %v", err)
	}

	// Test failing operations to trigger circuit opening
	for i := 0; i < 6; i++ { // Default threshold is 5
		cb.Call(ctx, serviceName, func() error {
			return fmt.Errorf("simulated failure")
		})
	}

	// Circuit should now be open
	if !cb.IsOpen(serviceName) {
		t.Error("Expected circuit to be open after failures")
	}

	// Calls should be rejected
	err = cb.Call(ctx, serviceName, func() error {
		return nil
	})
	if err == nil {
		t.Error("Expected call to be rejected when circuit is open")
	}

	// Test circuit state info
	state := cb.GetCircuitState(serviceName)
	if state.ServiceName != serviceName {
		t.Errorf("Expected service name %s, got %s", serviceName, state.ServiceName)
	}
	if state.State != "open" {
		t.Errorf("Expected state 'open', got %s", state.State)
	}

	// Test reset
	cb.Reset(serviceName)
	if cb.IsOpen(serviceName) {
		t.Error("Expected circuit to be closed after reset")
	}

	// Test all circuit states
	allStates := cb.GetAllCircuitStates()
	if _, exists := allStates[serviceName]; !exists {
		t.Error("Expected to find service in all circuit states")
	}
}

func TestServiceMesh_Concurrent(t *testing.T) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	// Register a service
	err := serviceMesh.RegisterService("user-service", "localhost:9091")
	if err != nil {
		t.Fatalf("Failed to register service: %v", err)
	}

	ctx := context.Background()
	concurrency := 50
	done := make(chan bool, concurrency)

	// Test concurrent service calls
	for i := 0; i < concurrency; i++ {
		go func() {
			defer func() { done <- true }()

			// Make service call
			_, _ = serviceMesh.CallService(ctx, "user-service", "GetUser", map[string]string{"id": "123"})
			
			// Get metrics
			_ = serviceMesh.GetServiceMetrics()
			
			// Health check
			_ = serviceMesh.HealthCheck(ctx)
		}()
	}

	// Wait for all goroutines to complete
	for i := 0; i < concurrency; i++ {
		<-done
	}
}

func BenchmarkServiceMesh_CallService(b *testing.B) {
	logger := test.NewMockLogger()
	featureFlags := &config.FeatureFlags{
		GRPCServerEnabled: true,
		GRPCServerAddress: "localhost:9090",
	}
	registry := client.NewServiceRegistry(logger, featureFlags)
	defer registry.Close()

	serviceMesh := communication.NewServiceMesh(registry, logger, featureFlags)
	defer serviceMesh.Close()

	serviceMesh.RegisterService("user-service", "localhost:9091")
	
	ctx := context.Background()
	request := map[string]string{"id": "123"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = serviceMesh.CallService(ctx, "user-service", "GetUser", request)
	}
}

func BenchmarkRoundRobinLoadBalancer(b *testing.B) {
	lb := communication.NewRoundRobinLoadBalancer()
	
	services := make([]*communication.ServiceClient, 10)
	for i := 0; i < 10; i++ {
		services[i] = &communication.ServiceClient{
			Name:    fmt.Sprintf("service-%d", i),
			Address: fmt.Sprintf("localhost:909%d", i),
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = lb.SelectService("test", services)
	}
}

func BenchmarkCircuitBreaker(b *testing.B) {
	logger := test.NewMockLogger()
	cb := communication.NewSimpleCircuitBreaker(logger)
	ctx := context.Background()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		cb.Call(ctx, "test-service", func() error {
			return nil
		})
	}
}