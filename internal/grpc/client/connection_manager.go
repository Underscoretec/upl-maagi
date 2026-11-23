package client

import (
	"context"
	"fmt"
	"sync"
	"time"

	"maagi/internal/shared/config"
	"maagi/internal/shared/domain"

	"google.golang.org/grpc"
	"google.golang.org/grpc/connectivity"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding/gzip"
	"google.golang.org/grpc/keepalive"
	
	grpc_middleware "github.com/grpc-ecosystem/go-grpc-middleware"
	grpc_retry "github.com/grpc-ecosystem/go-grpc-middleware/retry"
)

// ConnectionConfig holds configuration for gRPC connections
type ConnectionConfig struct {
	Address             string
	MaxRetries          int
	BackoffDuration     time.Duration
	ConnTimeout         time.Duration
	MaxMessageSize      int
	KeepaliveTime       time.Duration
	KeepaliveTimeout    time.Duration
	EnableHealthCheck   bool
	HealthCheckInterval time.Duration
	EnableCompression   bool
	CompressionType     string
	MaxConnectionAge    time.Duration
	MaxConnectionIdle   time.Duration
	ConnectionPoolSize  int
}

// DefaultConnectionConfig returns a default connection configuration
func DefaultConnectionConfig(address string) ConnectionConfig {
	return ConnectionConfig{
		Address:             address,
		MaxRetries:          3,
		BackoffDuration:     100 * time.Millisecond,
		ConnTimeout:         30 * time.Second,
		MaxMessageSize:      4 * 1024 * 1024, // 4MB
		KeepaliveTime:       time.Minute,
		KeepaliveTimeout:    20 * time.Second,
		EnableHealthCheck:   true,
		HealthCheckInterval: 30 * time.Second,
		EnableCompression:   true,
		CompressionType:     gzip.Name,
		MaxConnectionAge:    30 * time.Minute,
		MaxConnectionIdle:   5 * time.Minute,
		ConnectionPoolSize:  5,
	}
}

// GRPCConnectionManager manages gRPC client connections with pooling and health monitoring
type GRPCConnectionManager struct {
	mu                sync.RWMutex
	connections       map[string]*managedConnection
	config            map[string]ConnectionConfig
	logger            domain.Logger
	featureFlags      *config.FeatureFlags
	ctx               context.Context
	cancel            context.CancelFunc
	healthCheckTicker *time.Ticker
}

// managedConnection wraps a gRPC connection with metadata
type managedConnection struct {
	conn         *grpc.ClientConn
	config       ConnectionConfig
	lastHealthy  time.Time
	failureCount int
	createdAt    time.Time
	lastUsed     time.Time
	mu           sync.RWMutex
}

// connectionPool manages a pool of connections for a single service
type connectionPool struct {
	connections []*managedConnection
	config      ConnectionConfig
	serviceName string
	currentIdx  int
	mu          sync.RWMutex
}

// NewGRPCConnectionManager creates a new connection manager
func NewGRPCConnectionManager(logger domain.Logger, featureFlags *config.FeatureFlags) *GRPCConnectionManager {
	ctx, cancel := context.WithCancel(context.Background())
	
	manager := &GRPCConnectionManager{
		connections:  make(map[string]*managedConnection),
		config:       make(map[string]ConnectionConfig),
		logger:       logger,
		featureFlags: featureFlags,
		ctx:          ctx,
		cancel:       cancel,
	}
	
	// Start health check routine
	manager.startHealthCheckRoutine()
	
	return manager
}

// RegisterService registers a service with connection configuration
func (m *GRPCConnectionManager) RegisterService(serviceName string, config ConnectionConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.config[serviceName] = config
	
	m.logger.Info("gRPC service registered",
		domain.Field{Key: "service", Value: serviceName},
		domain.Field{Key: "address", Value: config.Address},
	)
	
	return nil
}

// GetConnection returns a healthy connection for the specified service
func (m *GRPCConnectionManager) GetConnection(serviceName string) (*grpc.ClientConn, error) {
	m.mu.RLock()
	managed, exists := m.connections[serviceName]
	serviceConfig, configExists := m.config[serviceName]
	m.mu.RUnlock()
	
	if !configExists {
		return nil, fmt.Errorf("service %s not registered", serviceName)
	}
	
	// Check if connection exists and is healthy
	if exists && managed != nil {
		managed.mu.RLock()
		conn := managed.conn
		_ = managed.lastHealthy
		managed.mu.RUnlock()
		
		if conn != nil && m.isConnectionHealthy(conn) {
			now := time.Now()
			managed.mu.Lock()
			managed.lastHealthy = now
			managed.lastUsed = now
			managed.failureCount = 0
			managed.mu.Unlock()
			return conn, nil
		}
	}
	
	// Create new connection
	return m.createConnection(serviceName, serviceConfig)
}

// createConnection creates a new gRPC connection
func (m *GRPCConnectionManager) createConnection(serviceName string, config ConnectionConfig) (*grpc.ClientConn, error) {
	m.logger.Info("Creating new gRPC connection",
		domain.Field{Key: "service", Value: serviceName},
		domain.Field{Key: "address", Value: config.Address},
	)
	
	// Build connection options
	opts := m.buildConnectionOptions(config)
	
	// Create connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), config.ConnTimeout)
	defer cancel()
	
	conn, err := grpc.DialContext(ctx, config.Address, opts...)
	if err != nil {
		m.logger.Error("Failed to create gRPC connection",
			domain.Field{Key: "service", Value: serviceName},
			domain.Field{Key: "address", Value: config.Address},
			domain.Field{Key: "error", Value: err.Error()},
		)
		return nil, fmt.Errorf("failed to connect to %s at %s: %w", serviceName, config.Address, err)
	}
	
	// Store the connection
	now := time.Now()
	m.mu.Lock()
	m.connections[serviceName] = &managedConnection{
		conn:         conn,
		config:       config,
		lastHealthy:  now,
		failureCount: 0,
		createdAt:    now,
		lastUsed:     now,
	}
	m.mu.Unlock()
	
	m.logger.Info("gRPC connection established",
		domain.Field{Key: "service", Value: serviceName},
		domain.Field{Key: "address", Value: config.Address},
	)
	
	return conn, nil
}

// buildConnectionOptions builds gRPC dial options
func (m *GRPCConnectionManager) buildConnectionOptions(config ConnectionConfig) []grpc.DialOption {
	// Base dial options
	callOpts := []grpc.CallOption{
		grpc.MaxCallRecvMsgSize(config.MaxMessageSize),
		grpc.MaxCallSendMsgSize(config.MaxMessageSize),
	}

	// Add compression if enabled
	if config.EnableCompression {
		callOpts = append(callOpts, grpc.UseCompressor(config.CompressionType))
	}

	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(callOpts...),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                config.KeepaliveTime,
			Timeout:             config.KeepaliveTimeout,
			PermitWithoutStream: true,
		}),
	}
	
	// Add interceptors
	unaryInterceptors := []grpc.UnaryClientInterceptor{
		grpc_retry.UnaryClientInterceptor(
			grpc_retry.WithMax(uint(config.MaxRetries)),
			grpc_retry.WithBackoff(grpc_retry.BackoffExponential(config.BackoffDuration)),
		),
		m.loggingUnaryInterceptor(),
	}
	
	streamInterceptors := []grpc.StreamClientInterceptor{
		m.loggingStreamInterceptor(),
	}
	
	opts = append(opts,
		grpc.WithUnaryInterceptor(grpc_middleware.ChainUnaryClient(unaryInterceptors...)),
		grpc.WithStreamInterceptor(grpc_middleware.ChainStreamClient(streamInterceptors...)),
	)
	
	return opts
}

// loggingUnaryInterceptor creates a logging interceptor for unary calls
func (m *GRPCConnectionManager) loggingUnaryInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()
		err := invoker(ctx, method, req, reply, cc, opts...)
		duration := time.Since(start)
		
		if err != nil {
			m.logger.Error("gRPC unary call failed",
				domain.Field{Key: "method", Value: method},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			m.logger.Debug("gRPC unary call completed",
				domain.Field{Key: "method", Value: method},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			)
		}
		
		return err
	}
}

// loggingStreamInterceptor creates a logging interceptor for stream calls
func (m *GRPCConnectionManager) loggingStreamInterceptor() grpc.StreamClientInterceptor {
	return func(ctx context.Context, desc *grpc.StreamDesc, cc *grpc.ClientConn, method string, streamer grpc.Streamer, opts ...grpc.CallOption) (grpc.ClientStream, error) {
		start := time.Now()
		stream, err := streamer(ctx, desc, cc, method, opts...)
		duration := time.Since(start)
		
		if err != nil {
			m.logger.Error("gRPC stream call failed",
				domain.Field{Key: "method", Value: method},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
				domain.Field{Key: "error", Value: err.Error()},
			)
		} else {
			m.logger.Debug("gRPC stream established",
				domain.Field{Key: "method", Value: method},
				domain.Field{Key: "duration_ms", Value: duration.Milliseconds()},
			)
		}
		
		return stream, err
	}
}

// isConnectionHealthy checks if a connection is healthy
func (m *GRPCConnectionManager) isConnectionHealthy(conn *grpc.ClientConn) bool {
	if conn == nil {
		return false
	}
	
	state := conn.GetState()
	return state == connectivity.Ready || state == connectivity.Idle
}

// startHealthCheckRoutine starts the background health check routine
func (m *GRPCConnectionManager) startHealthCheckRoutine() {
	m.healthCheckTicker = time.NewTicker(30 * time.Second)
	
	go func() {
		defer m.healthCheckTicker.Stop()
		
		for {
			select {
			case <-m.ctx.Done():
				return
			case <-m.healthCheckTicker.C:
				m.performHealthChecks()
			}
		}
	}()
}

// performHealthChecks checks the health of all connections
func (m *GRPCConnectionManager) performHealthChecks() {
	m.mu.RLock()
	connections := make(map[string]*managedConnection)
	for name, conn := range m.connections {
		connections[name] = conn
	}
	m.mu.RUnlock()
	
	for serviceName, managed := range connections {
		if managed == nil {
			continue
		}
		
		managed.mu.RLock()
		conn := managed.conn
		config := managed.config
		managed.mu.RUnlock()
		
		if !config.EnableHealthCheck {
			continue
		}
		
		healthy := m.isConnectionHealthy(conn)
		
		managed.mu.Lock()
		if healthy {
			managed.lastHealthy = time.Now()
			managed.failureCount = 0
		} else {
			managed.failureCount++
		}
		
		failureCount := managed.failureCount
		managed.mu.Unlock()
		
		if !healthy {
			m.logger.Warn("gRPC connection unhealthy",
				domain.Field{Key: "service", Value: serviceName},
				domain.Field{Key: "failure_count", Value: failureCount},
			)
			
			// Remove connection if it's been failing too long
			if failureCount >= 5 {
				m.removeConnection(serviceName)
			}
		}
	}
}

// removeConnection removes a connection from the pool
func (m *GRPCConnectionManager) removeConnection(serviceName string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if managed, exists := m.connections[serviceName]; exists && managed != nil {
		if managed.conn != nil {
			managed.conn.Close()
		}
		delete(m.connections, serviceName)
		
		m.logger.Info("Removed unhealthy gRPC connection",
			domain.Field{Key: "service", Value: serviceName},
		)
	}
}

// GetConnectionStats returns statistics about connections
func (m *GRPCConnectionManager) GetConnectionStats() map[string]ConnectionStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	stats := make(map[string]ConnectionStats)
	
	for serviceName, managed := range m.connections {
		if managed == nil {
			continue
		}
		
		managed.mu.RLock()
		state := connectivity.Shutdown
		if managed.conn != nil {
			state = managed.conn.GetState()
		}
		
		stats[serviceName] = ConnectionStats{
			ServiceName:  serviceName,
			State:        state.String(),
			LastHealthy:  managed.lastHealthy,
			FailureCount: managed.failureCount,
			Address:      managed.config.Address,
		}
		managed.mu.RUnlock()
	}
	
	return stats
}

// ConnectionStats holds statistics for a connection
type ConnectionStats struct {
	ServiceName  string    `json:"service_name"`
	State        string    `json:"state"`
	LastHealthy  time.Time `json:"last_healthy"`
	FailureCount int       `json:"failure_count"`
	Address      string    `json:"address"`
}

// Close closes all connections and stops the health check routine
func (m *GRPCConnectionManager) Close() error {
	m.cancel()
	
	m.mu.Lock()
	defer m.mu.Unlock()
	
	var errors []error
	for serviceName, managed := range m.connections {
		if managed != nil && managed.conn != nil {
			if err := managed.conn.Close(); err != nil {
				errors = append(errors, fmt.Errorf("failed to close %s: %w", serviceName, err))
			}
		}
	}
	
	m.connections = make(map[string]*managedConnection)
	
	if len(errors) > 0 {
		return fmt.Errorf("errors closing connections: %v", errors)
	}
	
	m.logger.Info("gRPC connection manager closed")
	return nil
}

// ServiceRegistry holds all gRPC service clients
type ServiceRegistry struct {
	connectionManager *GRPCConnectionManager
	authClient        *GRPCAuthServiceClient
	financialClient   *GRPCPaymentServiceClient
	healthClient      *GRPCHealthServiceClient
	logger            domain.Logger
	featureFlags      *config.FeatureFlags
}

// NewServiceRegistry creates a new service registry
func NewServiceRegistry(logger domain.Logger, featureFlags *config.FeatureFlags) *ServiceRegistry {
	connectionManager := NewGRPCConnectionManager(logger, featureFlags)
	
	return &ServiceRegistry{
		connectionManager: connectionManager,
		logger:            logger,
		featureFlags:      featureFlags,
	}
}

// InitializeServices initializes all gRPC services
func (r *ServiceRegistry) InitializeServices() error {
	// Get gRPC server address from config
	grpcAddress := r.featureFlags.GRPCServerAddress

	// Register services
	authConfig := DefaultConnectionConfig(grpcAddress)
	if err := r.connectionManager.RegisterService("auth", authConfig); err != nil {
		return fmt.Errorf("failed to register auth service: %w", err)
	}

	financialConfig := DefaultConnectionConfig(grpcAddress)
	if err := r.connectionManager.RegisterService("financial", financialConfig); err != nil {
		return fmt.Errorf("failed to register financial service: %w", err)
	}

	healthConfig := DefaultConnectionConfig(grpcAddress)
	if err := r.connectionManager.RegisterService("health", healthConfig); err != nil {
		return fmt.Errorf("failed to register health service: %w", err)
	}

	// Initialize clients
	var err error
	r.authClient, err = NewGRPCAuthServiceClient(grpcAddress, r.logger, r.featureFlags)
	if err != nil {
		return fmt.Errorf("failed to create auth client: %w", err)
	}

	r.financialClient, err = NewGRPCPaymentServiceClient(grpcAddress, r.logger)
	if err != nil {
		return fmt.Errorf("failed to create financial client: %w", err)
	}

	r.healthClient, err = NewHealthClient(grpcAddress, r.logger, r.featureFlags)
	if err != nil {
		return fmt.Errorf("failed to create health client: %w", err)
	}

	r.logger.Info("gRPC services initialized",
		domain.Field{Key: "services", Value: "auth, financial, health"},
		domain.Field{Key: "address", Value: grpcAddress},
	)

	return nil
}

// GetAuthClient returns the Auth gRPC client
func (r *ServiceRegistry) GetAuthClient() *GRPCAuthServiceClient {
	return r.authClient
}

// GetFinancialClient returns the Financial gRPC client
func (r *ServiceRegistry) GetFinancialClient() *GRPCPaymentServiceClient {
	return r.financialClient
}

// GetHealthClient returns the Health gRPC client
func (r *ServiceRegistry) GetHealthClient() *GRPCHealthServiceClient {
	return r.healthClient
}

// GetConnectionManager returns the connection manager
func (r *ServiceRegistry) GetConnectionManager() *GRPCConnectionManager {
	return r.connectionManager
}

// GetConnectionStats returns connection statistics
func (r *ServiceRegistry) GetConnectionStats() map[string]ConnectionStats {
	return r.connectionManager.GetConnectionStats()
}

// HealthCheck performs health checks on all services
func (r *ServiceRegistry) HealthCheck() map[string]error {
	results := make(map[string]error)

	if r.authClient != nil {
		results["auth"] = r.authClient.HealthCheck()
	}

	if r.financialClient != nil {
		results["financial"] = r.financialClient.HealthCheck()
	}

	if r.healthClient != nil {
		results["health"] = r.healthClient.HealthCheck()
	}

	return results
}

// Close closes all clients and the connection manager
func (r *ServiceRegistry) Close() error {
	var errors []error

	if r.authClient != nil {
		if err := r.authClient.Close(); err != nil {
			errors = append(errors, fmt.Errorf("auth client close error: %w", err))
		}
	}

	if r.financialClient != nil {
		if err := r.financialClient.Close(); err != nil {
			errors = append(errors, fmt.Errorf("financial client close error: %w", err))
		}
	}

	if r.healthClient != nil {
		if err := r.healthClient.Close(); err != nil {
			errors = append(errors, fmt.Errorf("health client close error: %w", err))
		}
	}

	if r.connectionManager != nil {
		if err := r.connectionManager.Close(); err != nil {
			errors = append(errors, fmt.Errorf("connection manager close error: %w", err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors closing service registry: %v", errors)
	}

	return nil
}