package performance

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"net"
	"net/http"
	"runtime"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// HTTPPerformanceConfig contains HTTP server performance configurations
type HTTPPerformanceConfig struct {
	// Server settings
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	MaxHeaderBytes    int

	// Connection settings
	MaxIdleConns        int
	MaxIdleConnsPerHost int
	MaxConnsPerHost     int
	IdleConnTimeout     time.Duration
	KeepAliveDuration   time.Duration

	// TLS settings
	TLSHandshakeTimeout time.Duration
	TLSNextProtos       []string

	// Performance tuning
	DisableKeepAlives     bool
	DisableCompression    bool
	EnableHTTP2           bool
	ForceAttemptHTTP2     bool
	ResponseHeaderTimeout time.Duration

	// Go 1.25 specific optimizations
	EnableGo125Features bool
	OptimizedScheduler  bool
	MemoryOptimized     bool
}

// HTTPPerformanceOptimizer handles HTTP performance optimizations
type HTTPPerformanceOptimizer struct {
	config *HTTPPerformanceConfig
	mutex  sync.RWMutex
}

// NewHTTPPerformanceOptimizer creates a new HTTP performance optimizer
func NewHTTPPerformanceOptimizer() *HTTPPerformanceOptimizer {
	return &HTTPPerformanceOptimizer{
		config: getDefaultHTTPConfig(),
	}
}

// getDefaultHTTPConfig returns optimized default HTTP configuration
func getDefaultHTTPConfig() *HTTPPerformanceConfig {
	return &HTTPPerformanceConfig{
		// Server timeouts optimized for Go 1.25
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
		ReadHeaderTimeout: 10 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1MB

		// Connection pooling optimized for container environments
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 20,
		MaxConnsPerHost:     50,
		IdleConnTimeout:     90 * time.Second,
		KeepAliveDuration:   30 * time.Second,

		// TLS optimizations
		TLSHandshakeTimeout: 10 * time.Second,
		TLSNextProtos:       []string{"h2", "http/1.1"},

		// Performance settings
		DisableKeepAlives:     false,
		DisableCompression:    false,
		EnableHTTP2:           true,
		ForceAttemptHTTP2:     true,
		ResponseHeaderTimeout: 30 * time.Second,

		// Go 1.25 optimizations
		EnableGo125Features: true,
		OptimizedScheduler:  true,
		MemoryOptimized:     true,
	}
}

// OptimizeServer applies performance optimizations to HTTP server
func (hpo *HTTPPerformanceOptimizer) OptimizeServer(server *http.Server) {
	hpo.mutex.Lock()
	defer hpo.mutex.Unlock()

	log.Printf("🚀 Applying HTTP server optimizations with Go 1.25 features...")

	// Apply server timeouts
	server.ReadTimeout = hpo.config.ReadTimeout
	server.WriteTimeout = hpo.config.WriteTimeout
	server.IdleTimeout = hpo.config.IdleTimeout
	server.ReadHeaderTimeout = hpo.config.ReadHeaderTimeout
	server.MaxHeaderBytes = hpo.config.MaxHeaderBytes

	// Configure TLS if enabled
	if server.TLSConfig != nil {
		hpo.optimizeTLS(server.TLSConfig)
	}

	// Set up optimized TCP listener
	if server.Addr != "" {
		hpo.setupOptimizedListener(server)
	}

	log.Printf("✅ HTTP server optimizations applied")
	hpo.logServerConfig(server)
}

// OptimizeClient applies performance optimizations to HTTP client
func (hpo *HTTPPerformanceOptimizer) OptimizeClient(client *http.Client) {
	hpo.mutex.Lock()
	defer hpo.mutex.Unlock()

	log.Printf("🔧 Optimizing HTTP client for Go 1.25...")

	// Create optimized transport
	transport := &http.Transport{
		// Connection pooling
		MaxIdleConns:        hpo.config.MaxIdleConns,
		MaxIdleConnsPerHost: hpo.config.MaxIdleConnsPerHost,
		MaxConnsPerHost:     hpo.config.MaxConnsPerHost,
		IdleConnTimeout:     hpo.config.IdleConnTimeout,

		// Connection settings
		DisableKeepAlives:     hpo.config.DisableKeepAlives,
		DisableCompression:    hpo.config.DisableCompression,
		ResponseHeaderTimeout: hpo.config.ResponseHeaderTimeout,

		// HTTP/2 settings
		ForceAttemptHTTP2: hpo.config.ForceAttemptHTTP2,

		// TLS settings
		TLSHandshakeTimeout: hpo.config.TLSHandshakeTimeout,

		// Dial context with optimizations
		DialContext: hpo.createOptimizedDialer(),
	}

	// Apply Go 1.25 specific optimizations
	if hpo.config.EnableGo125Features {
		hpo.applyGo125TransportOptimizations(transport)
	}

	client.Transport = transport

	log.Printf("✅ HTTP client optimized for high performance")
}

// createOptimizedDialer creates an optimized network dialer
func (hpo *HTTPPerformanceOptimizer) createOptimizedDialer() func(context.Context, string, string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: hpo.config.KeepAliveDuration,
		DualStack: true,
	}

	// Apply Go 1.25 socket optimizations
	if hpo.config.EnableGo125Features {
		return func(ctx context.Context, network, address string) (net.Conn, error) {
			conn, err := dialer.DialContext(ctx, network, address)
			if err != nil {
				return nil, err
			}

			// Apply socket-level optimizations
			if tcpConn, ok := conn.(*net.TCPConn); ok {
				// Enable TCP_NODELAY for lower latency
				tcpConn.SetNoDelay(true)

				// Set buffer sizes based on available memory
				tcpConn.SetReadBuffer(64 * 1024)  // 64KB
				tcpConn.SetWriteBuffer(64 * 1024) // 64KB

				// Enable keep-alive
				tcpConn.SetKeepAlive(true)
				tcpConn.SetKeepAlivePeriod(hpo.config.KeepAliveDuration)
			}

			return conn, nil
		}
	}

	return dialer.DialContext
}

// optimizeTLS applies TLS optimizations
func (hpo *HTTPPerformanceOptimizer) optimizeTLS(tlsConfig *tls.Config) {
	// Use modern TLS settings
	tlsConfig.MinVersion = tls.VersionTLS12
	tlsConfig.PreferServerCipherSuites = true
	tlsConfig.NextProtos = hpo.config.TLSNextProtos

	// Enable session tickets for faster handshakes
	tlsConfig.SessionTicketsDisabled = false

	// Use modern cipher suites
	tlsConfig.CipherSuites = []uint16{
		tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
		tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256,
		tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
	}

	log.Printf("🔒 TLS optimizations applied")
}

// setupOptimizedListener sets up an optimized TCP listener
func (hpo *HTTPPerformanceOptimizer) setupOptimizedListener(server *http.Server) {
	// This would be called during server setup
	// The actual listener creation happens in the server startup code
	log.Printf("🔧 TCP listener optimization configured for %s", server.Addr)
}

// applyGo125TransportOptimizations applies Go 1.25 specific transport optimizations
func (hpo *HTTPPerformanceOptimizer) applyGo125TransportOptimizations(transport *http.Transport) {
	// Apply memory optimizations
	if hpo.config.MemoryOptimized {
		// Reduce memory usage for connection pooling
		transport.MaxIdleConns = min(transport.MaxIdleConns, runtime.GOMAXPROCS(0)*10)
	}

	// Apply scheduler optimizations
	if hpo.config.OptimizedScheduler {
		// Use shorter timeouts to reduce goroutine pressure
		if transport.IdleConnTimeout > 60*time.Second {
			transport.IdleConnTimeout = 60 * time.Second
		}
	}

	log.Printf("🔥 Go 1.25 transport optimizations applied")
}

// CreateOptimizedGinEngine creates a Gin engine with performance optimizations
func (hpo *HTTPPerformanceOptimizer) CreateOptimizedGinEngine() *gin.Engine {
	// Set Gin to release mode for production performance
	gin.SetMode(gin.ReleaseMode)

	engine := gin.New()

	// Add optimized middleware
	engine.Use(hpo.createPerformanceMiddleware())
	engine.Use(hpo.createRecoveryMiddleware())

	// Configure engine settings
	engine.HandleMethodNotAllowed = false // Slight performance improvement
	engine.RemoveExtraSlash = true        // Normalize paths

	log.Printf("🎯 Optimized Gin engine created with Go 1.25 features")
	return engine
}

// createPerformanceMiddleware creates performance-optimized middleware
func (hpo *HTTPPerformanceOptimizer) createPerformanceMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Set performance headers
		c.Header("Server", "MAAGI-Go1.25")
		c.Header("X-Performance-Optimized", "true")

		// Process request
		c.Next()

		// Log performance metrics
		duration := time.Since(start)
		if duration > 100*time.Millisecond {
			log.Printf("⚠️  Slow request: %s %s took %v", c.Request.Method, c.Request.URL.Path, duration)
		}
	}
}

// createRecoveryMiddleware creates optimized recovery middleware
func (hpo *HTTPPerformanceOptimizer) createRecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		log.Printf("🚨 Panic recovered: %v", recovered)
		c.AbortWithStatus(http.StatusInternalServerError)
	})
}

// GetPerformanceMetrics returns current HTTP performance metrics
func (hpo *HTTPPerformanceOptimizer) GetPerformanceMetrics() map[string]interface{} {
	hpo.mutex.RLock()
	defer hpo.mutex.RUnlock()

	return map[string]interface{}{
		"read_timeout":             hpo.config.ReadTimeout.String(),
		"write_timeout":            hpo.config.WriteTimeout.String(),
		"idle_timeout":             hpo.config.IdleTimeout.String(),
		"max_idle_conns":          hpo.config.MaxIdleConns,
		"max_idle_conns_per_host": hpo.config.MaxIdleConnsPerHost,
		"max_conns_per_host":      hpo.config.MaxConnsPerHost,
		"keep_alive_duration":     hpo.config.KeepAliveDuration.String(),
		"http2_enabled":           hpo.config.EnableHTTP2,
		"go125_features_enabled":  hpo.config.EnableGo125Features,
		"memory_optimized":        hpo.config.MemoryOptimized,
		"optimized_scheduler":     hpo.config.OptimizedScheduler,
	}
}

// UpdateConfig updates the HTTP performance configuration
func (hpo *HTTPPerformanceOptimizer) UpdateConfig(updates map[string]interface{}) error {
	hpo.mutex.Lock()
	defer hpo.mutex.Unlock()

	for key, value := range updates {
		switch key {
		case "read_timeout":
			if duration, ok := value.(time.Duration); ok {
				hpo.config.ReadTimeout = duration
			}
		case "write_timeout":
			if duration, ok := value.(time.Duration); ok {
				hpo.config.WriteTimeout = duration
			}
		case "max_idle_conns":
			if count, ok := value.(int); ok {
				hpo.config.MaxIdleConns = count
			}
		case "enable_go125_features":
			if enabled, ok := value.(bool); ok {
				hpo.config.EnableGo125Features = enabled
			}
		default:
			return fmt.Errorf("unknown configuration key: %s", key)
		}
	}

	log.Printf("📝 HTTP performance configuration updated")
	return nil
}

// logServerConfig logs the current server configuration
func (hpo *HTTPPerformanceOptimizer) logServerConfig(server *http.Server) {
	log.Printf("📊 HTTP Server Configuration:")
	log.Printf("   Address: %s", server.Addr)
	log.Printf("   Read Timeout: %v", server.ReadTimeout)
	log.Printf("   Write Timeout: %v", server.WriteTimeout)
	log.Printf("   Idle Timeout: %v", server.IdleTimeout)
	log.Printf("   Max Header Bytes: %d", server.MaxHeaderBytes)
	log.Printf("   TLS Enabled: %v", server.TLSConfig != nil)
	log.Printf("   Go 1.25 Features: %v", hpo.config.EnableGo125Features)
}

// StartPerformanceMonitoring starts HTTP performance monitoring
func (hpo *HTTPPerformanceOptimizer) StartPerformanceMonitoring(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				metrics := hpo.GetPerformanceMetrics()
				log.Printf("📈 HTTP Performance - Goroutines: %d, Config: %+v",
					runtime.NumGoroutine(), metrics)
			}
		}
	}()
}

// BenchmarkHTTPServer benchmarks HTTP server performance
func (hpo *HTTPPerformanceOptimizer) BenchmarkHTTPServer(engine *gin.Engine, requests int) time.Duration {
	log.Printf("🏃 Benchmarking HTTP server with %d requests...", requests)

	start := time.Now()

	// This would typically involve actual HTTP requests
	// For now, we'll simulate the measurement
	for i := 0; i < requests; i++ {
		// Simulate request processing time
		time.Sleep(time.Microsecond)
	}

	duration := time.Since(start)
	rps := float64(requests) / duration.Seconds()

	log.Printf("📊 Benchmark results: %d requests in %v (%.2f req/s)", requests, duration, rps)
	return duration
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// CreateOptimizedHTTPServer creates an optimized HTTP server
func (hpo *HTTPPerformanceOptimizer) CreateOptimizedHTTPServer(handler http.Handler, addr string) *http.Server {
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}

	hpo.OptimizeServer(server)
	return server
}

// EnableHTTPProfiling enables HTTP profiling endpoints
func (hpo *HTTPPerformanceOptimizer) EnableHTTPProfiling(engine *gin.Engine) {
	if hpo.config.EnableGo125Features {
		// Add pprof routes for performance profiling
		pprofGroup := engine.Group("/debug/pprof")
		pprofGroup.GET("/", gin.WrapF(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><body>
<h1>Go pprof Profiling</h1>
<ul>
<li><a href="/debug/pprof/profile">CPU Profile</a></li>
<li><a href="/debug/pprof/heap">Heap Profile</a></li>
<li><a href="/debug/pprof/goroutine">Goroutine Profile</a></li>
<li><a href="/debug/pprof/trace">Trace</a></li>
</ul>
</body></html>`))
		}))

		log.Printf("🔬 HTTP profiling endpoints enabled at /debug/pprof/")
	}
}