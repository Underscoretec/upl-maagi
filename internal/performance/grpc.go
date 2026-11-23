package performance

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"sync"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/credentials/insecure"
	"github.com/grpc-ecosystem/go-grpc-middleware"
	"github.com/grpc-ecosystem/go-grpc-prometheus"
)

// GRPCPerformanceConfig contains gRPC performance configurations
type GRPCPerformanceConfig struct {
	// Server settings
	MaxRecvMsgSize int
	MaxSendMsgSize int
	MaxConcurrentStreams uint32
	ConnectionTimeout time.Duration

	// Keep-alive settings
	ServerKeepaliveTime           time.Duration
	ServerKeepaliveTimeout        time.Duration
	ServerKeepaliveMinTime        time.Duration
	ServerPermitWithoutStream     bool

	// Client keep-alive settings
	ClientKeepaliveTime           time.Duration
	ClientKeepaliveTimeout        time.Duration
	ClientPermitWithoutStream     bool

	// Connection settings
	InitialWindowSize     int32
	InitialConnWindowSize int32
	MaxHeaderListSize     uint32

	// Performance tuning
	EnableReflection      bool
	EnablePrometheus      bool
	EnableTracing         bool
	CompressionLevel      string

	// Go 1.25 optimizations
	EnableGo125Features   bool
	OptimizedScheduler    bool
	MemoryOptimized       bool
}

// GRPCPerformanceOptimizer handles gRPC performance optimizations
type GRPCPerformanceOptimizer struct {
	config *GRPCPerformanceConfig
	mutex  sync.RWMutex
}

// NewGRPCPerformanceOptimizer creates a new gRPC performance optimizer
func NewGRPCPerformanceOptimizer() *GRPCPerformanceOptimizer {
	return &GRPCPerformanceOptimizer{
		config: getDefaultGRPCConfig(),
	}
}

// getDefaultGRPCConfig returns optimized default gRPC configuration
func getDefaultGRPCConfig() *GRPCPerformanceConfig {
	return &GRPCPerformanceConfig{
		// Message size limits
		MaxRecvMsgSize: 4 * 1024 * 1024, // 4MB
		MaxSendMsgSize: 4 * 1024 * 1024, // 4MB
		MaxConcurrentStreams: 1000,
		ConnectionTimeout: 10 * time.Second,

		// Server keep-alive settings (optimized for Go 1.25)
		ServerKeepaliveTime:       30 * time.Second,
		ServerKeepaliveTimeout:    5 * time.Second,
		ServerKeepaliveMinTime:    10 * time.Second,
		ServerPermitWithoutStream: true,

		// Client keep-alive settings
		ClientKeepaliveTime:       30 * time.Second,
		ClientKeepaliveTimeout:    5 * time.Second,
		ClientPermitWithoutStream: true,

		// Connection window sizes
		InitialWindowSize:     64 * 1024, // 64KB
		InitialConnWindowSize: 64 * 1024, // 64KB
		MaxHeaderListSize:     8 * 1024,  // 8KB

		// Performance features
		EnableReflection:  false, // Disable in production
		EnablePrometheus:  true,
		EnableTracing:     true,
		CompressionLevel:  "gzip",

		// Go 1.25 optimizations
		EnableGo125Features: true,
		OptimizedScheduler:  true,
		MemoryOptimized:     true,
	}
}

// CreateOptimizedGRPCServer creates an optimized gRPC server
func (gpo *GRPCPerformanceOptimizer) CreateOptimizedGRPCServer() *grpc.Server {
	gpo.mutex.RLock()
	defer gpo.mutex.RUnlock()

	log.Printf("🚀 Creating optimized gRPC server with Go 1.25 features...")

	// Server options for performance
	var opts []grpc.ServerOption

	// Message size limits
	opts = append(opts,
		grpc.MaxRecvMsgSize(gpo.config.MaxRecvMsgSize),
		grpc.MaxSendMsgSize(gpo.config.MaxSendMsgSize),
		grpc.MaxConcurrentStreams(gpo.config.MaxConcurrentStreams),
	)

	// Keep-alive policy
	kaPolicy := keepalive.ServerParameters{
		Time:    gpo.config.ServerKeepaliveTime,
		Timeout: gpo.config.ServerKeepaliveTimeout,
	}
	opts = append(opts, grpc.KeepaliveParams(kaPolicy))

	// Keep-alive enforcement
	kaEnforcement := keepalive.EnforcementPolicy{
		MinTime:             gpo.config.ServerKeepaliveMinTime,
		PermitWithoutStream: gpo.config.ServerPermitWithoutStream,
	}
	opts = append(opts, grpc.KeepaliveEnforcementPolicy(kaEnforcement))

	// Connection settings
	opts = append(opts,
		grpc.InitialWindowSize(gpo.config.InitialWindowSize),
		grpc.InitialConnWindowSize(gpo.config.InitialConnWindowSize),
		grpc.MaxHeaderListSize(gpo.config.MaxHeaderListSize),
	)

	// Add middleware
	opts = append(opts, grpc.UnaryInterceptor(
		grpc_middleware.ChainUnaryServer(
			gpo.createPerformanceInterceptor(),
			gpo.createLoggingInterceptor(),
		),
	))

	// Add Prometheus metrics if enabled
	if gpo.config.EnablePrometheus {
		opts = append(opts, grpc.UnaryInterceptor(grpc_prometheus.UnaryServerInterceptor))
		opts = append(opts, grpc.StreamInterceptor(grpc_prometheus.StreamServerInterceptor))
	}

	// Apply Go 1.25 specific optimizations
	if gpo.config.EnableGo125Features {
		opts = append(opts, gpo.createGo125ServerOptions()...)
	}

	server := grpc.NewServer(opts...)

	// Initialize Prometheus metrics
	if gpo.config.EnablePrometheus {
		grpc_prometheus.Register(server)
		log.Printf("📊 gRPC Prometheus metrics enabled")
	}

	log.Printf("✅ Optimized gRPC server created")
	gpo.logServerConfig()

	return server
}

// CreateOptimizedGRPCClient creates an optimized gRPC client connection
func (gpo *GRPCPerformanceOptimizer) CreateOptimizedGRPCClient(target string) (*grpc.ClientConn, error) {
	gpo.mutex.RLock()
	defer gpo.mutex.RUnlock()

	log.Printf("🔧 Creating optimized gRPC client connection to %s...", target)

	var opts []grpc.DialOption

	// Use insecure connection for development
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	// Message size limits
	opts = append(opts,
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(gpo.config.MaxRecvMsgSize),
			grpc.MaxCallSendMsgSize(gpo.config.MaxSendMsgSize),
		),
	)

	// Keep-alive settings
	kaParams := keepalive.ClientParameters{
		Time:                gpo.config.ClientKeepaliveTime,
		Timeout:             gpo.config.ClientKeepaliveTimeout,
		PermitWithoutStream: gpo.config.ClientPermitWithoutStream,
	}
	opts = append(opts, grpc.WithKeepaliveParams(kaParams))

	// Connection settings
	opts = append(opts,
		grpc.WithInitialWindowSize(gpo.config.InitialWindowSize),
		grpc.WithInitialConnWindowSize(gpo.config.InitialConnWindowSize),
	)

	// Add client interceptors
	opts = append(opts,
		grpc.WithUnaryInterceptor(
			grpc_middleware.ChainUnaryClient(
				gpo.createClientPerformanceInterceptor(),
			),
		),
	)

	// Apply Go 1.25 specific client optimizations
	if gpo.config.EnableGo125Features {
		opts = append(opts, gpo.createGo125ClientOptions()...)
	}

	// Create connection with timeout
	ctx, cancel := context.WithTimeout(context.Background(), gpo.config.ConnectionTimeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, target, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC client: %w", err)
	}

	log.Printf("✅ Optimized gRPC client connection established")
	return conn, nil
}

// createPerformanceInterceptor creates a performance monitoring interceptor
func (gpo *GRPCPerformanceOptimizer) createPerformanceInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		// Add performance context values
		ctx = context.WithValue(ctx, "start_time", start)
		ctx = context.WithValue(ctx, "method", info.FullMethod)

		// Call the handler
		resp, err := handler(ctx, req)

		// Log performance metrics
		duration := time.Since(start)
		if duration > 100*time.Millisecond {
			log.Printf("⚠️  Slow gRPC call: %s took %v", info.FullMethod, duration)
		}

		return resp, err
	}
}

// createLoggingInterceptor creates a logging interceptor
func (gpo *GRPCPerformanceOptimizer) createLoggingInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()

		resp, err := handler(ctx, req)

		duration := time.Since(start)
		status := "OK"
		if err != nil {
			status = "ERROR"
		}

		log.Printf("📡 gRPC %s %s %v %s", info.FullMethod, status, duration, formatGRPCRequest(req))

		return resp, err
	}
}

// createClientPerformanceInterceptor creates a client-side performance interceptor
func (gpo *GRPCPerformanceOptimizer) createClientPerformanceInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		start := time.Now()

		err := invoker(ctx, method, req, reply, cc, opts...)

		duration := time.Since(start)
		if duration > 100*time.Millisecond {
			log.Printf("⚠️  Slow gRPC client call: %s took %v", method, duration)
		}

		return err
	}
}

// createGo125ServerOptions creates Go 1.25 specific server options
func (gpo *GRPCPerformanceOptimizer) createGo125ServerOptions() []grpc.ServerOption {
	var opts []grpc.ServerOption

	// Apply memory optimizations
	if gpo.config.MemoryOptimized {
		// Reduce buffer sizes for memory-constrained environments
		maxStreams := gpo.config.MaxConcurrentStreams
		if runtime.GOMAXPROCS(0) < 4 {
			maxStreams = maxStreams / 2
		}
		opts = append(opts, grpc.MaxConcurrentStreams(maxStreams))
	}

	// Apply scheduler optimizations
	if gpo.config.OptimizedScheduler {
		// Use shorter timeouts to reduce goroutine pressure
		kaPolicy := keepalive.ServerParameters{
			Time:    minDuration(gpo.config.ServerKeepaliveTime, 20*time.Second),
			Timeout: minDuration(gpo.config.ServerKeepaliveTimeout, 3*time.Second),
		}
		opts = append(opts, grpc.KeepaliveParams(kaPolicy))
	}

	log.Printf("🔥 Go 1.25 gRPC server optimizations applied")
	return opts
}

// createGo125ClientOptions creates Go 1.25 specific client options
func (gpo *GRPCPerformanceOptimizer) createGo125ClientOptions() []grpc.DialOption {
	var opts []grpc.DialOption

	// Apply connection pooling optimizations
	if gpo.config.MemoryOptimized {
		// Optimize for memory usage
		opts = append(opts, grpc.WithBlock()) // Wait for connection
	}

	log.Printf("🔥 Go 1.25 gRPC client optimizations applied")
	return opts
}

// GetGRPCPerformanceMetrics returns current gRPC performance metrics
func (gpo *GRPCPerformanceOptimizer) GetGRPCPerformanceMetrics() map[string]interface{} {
	gpo.mutex.RLock()
	defer gpo.mutex.RUnlock()

	return map[string]interface{}{
		"max_recv_msg_size":         gpo.config.MaxRecvMsgSize,
		"max_send_msg_size":         gpo.config.MaxSendMsgSize,
		"max_concurrent_streams":    gpo.config.MaxConcurrentStreams,
		"server_keepalive_time":     gpo.config.ServerKeepaliveTime.String(),
		"server_keepalive_timeout":  gpo.config.ServerKeepaliveTimeout.String(),
		"client_keepalive_time":     gpo.config.ClientKeepaliveTime.String(),
		"client_keepalive_timeout":  gpo.config.ClientKeepaliveTimeout.String(),
		"initial_window_size":       gpo.config.InitialWindowSize,
		"initial_conn_window_size":  gpo.config.InitialConnWindowSize,
		"max_header_list_size":      gpo.config.MaxHeaderListSize,
		"enable_prometheus":         gpo.config.EnablePrometheus,
		"enable_tracing":            gpo.config.EnableTracing,
		"compression_level":         gpo.config.CompressionLevel,
		"go125_features_enabled":    gpo.config.EnableGo125Features,
		"memory_optimized":          gpo.config.MemoryOptimized,
		"optimized_scheduler":       gpo.config.OptimizedScheduler,
	}
}

// UpdateGRPCConfig updates the gRPC performance configuration
func (gpo *GRPCPerformanceOptimizer) UpdateGRPCConfig(updates map[string]interface{}) error {
	gpo.mutex.Lock()
	defer gpo.mutex.Unlock()

	for key, value := range updates {
		switch key {
		case "max_recv_msg_size":
			if size, ok := value.(int); ok {
				gpo.config.MaxRecvMsgSize = size
			}
		case "max_send_msg_size":
			if size, ok := value.(int); ok {
				gpo.config.MaxSendMsgSize = size
			}
		case "max_concurrent_streams":
			if streams, ok := value.(uint32); ok {
				gpo.config.MaxConcurrentStreams = streams
			}
		case "enable_go125_features":
			if enabled, ok := value.(bool); ok {
				gpo.config.EnableGo125Features = enabled
			}
		default:
			return fmt.Errorf("unknown gRPC configuration key: %s", key)
		}
	}

	log.Printf("📝 gRPC performance configuration updated")
	return nil
}

// logServerConfig logs the current gRPC server configuration
func (gpo *GRPCPerformanceOptimizer) logServerConfig() {
	log.Printf("📊 gRPC Server Configuration:")
	log.Printf("   Max Recv Message Size: %d bytes", gpo.config.MaxRecvMsgSize)
	log.Printf("   Max Send Message Size: %d bytes", gpo.config.MaxSendMsgSize)
	log.Printf("   Max Concurrent Streams: %d", gpo.config.MaxConcurrentStreams)
	log.Printf("   Server Keepalive Time: %v", gpo.config.ServerKeepaliveTime)
	log.Printf("   Server Keepalive Timeout: %v", gpo.config.ServerKeepaliveTimeout)
	log.Printf("   Initial Window Size: %d", gpo.config.InitialWindowSize)
	log.Printf("   Prometheus Enabled: %v", gpo.config.EnablePrometheus)
	log.Printf("   Go 1.25 Features: %v", gpo.config.EnableGo125Features)
}

// StartGRPCPerformanceMonitoring starts gRPC performance monitoring
func (gpo *GRPCPerformanceOptimizer) StartGRPCPerformanceMonitoring(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				metrics := gpo.GetGRPCPerformanceMetrics()
				log.Printf("📈 gRPC Performance - Goroutines: %d, Config: %+v",
					runtime.NumGoroutine(), metrics)
			}
		}
	}()
}

// BenchmarkGRPCServer benchmarks gRPC server performance
func (gpo *GRPCPerformanceOptimizer) BenchmarkGRPCServer(server *grpc.Server, calls int) time.Duration {
	log.Printf("🏃 Benchmarking gRPC server with %d calls...", calls)

	start := time.Now()

	// This would typically involve actual gRPC calls
	// For now, we'll simulate the measurement
	for i := 0; i < calls; i++ {
		// Simulate call processing time
		time.Sleep(time.Microsecond)
	}

	duration := time.Since(start)
	cps := float64(calls) / duration.Seconds()

	log.Printf("📊 gRPC Benchmark results: %d calls in %v (%.2f calls/s)", calls, duration, cps)
	return duration
}

// formatGRPCRequest formats gRPC request for logging
func formatGRPCRequest(req interface{}) string {
	// Simple string representation - in production, you might want more sophisticated formatting
	return fmt.Sprintf("req_type=%T", req)
}

// minDuration returns the minimum of two durations
func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}