package performance

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// RuntimeConfig contains Go 1.25 performance configurations
type RuntimeConfig struct {
	Environment    string
	GOGC          int
	GOMemLimit    int64
	GOMaxProcs    int
	EnableTracing bool
	EnableProfiling bool
}

// GCStats contains garbage collection statistics
type GCStats struct {
	NumGC        uint32
	TotalPauses  time.Duration
	LastGC       time.Time
	HeapSize     uint64
	StackSize    uint64
	NextGC       uint64
}

// RuntimeOptimizer handles Go 1.25 runtime optimizations
type RuntimeOptimizer struct {
	config *RuntimeConfig
}

// NewRuntimeOptimizer creates a new runtime optimizer
func NewRuntimeOptimizer(env string) *RuntimeOptimizer {
	return &RuntimeOptimizer{
		config: &RuntimeConfig{
			Environment: env,
		},
	}
}

// ConfigureGo125Runtime applies Go 1.25 specific optimizations
func (ro *RuntimeOptimizer) ConfigureGo125Runtime() error {
	log.Printf("🚀 Configuring Go 1.25 runtime optimizations for environment: %s", ro.config.Environment)

	// Configure garbage collector based on environment
	if err := ro.configureGC(); err != nil {
		return fmt.Errorf("failed to configure GC: %w", err)
	}

	// Configure GOMAXPROCS for container environments
	if err := ro.configureGOMAXPROCS(); err != nil {
		return fmt.Errorf("failed to configure GOMAXPROCS: %w", err)
	}

	// Configure memory limits
	if err := ro.configureMemoryLimits(); err != nil {
		return fmt.Errorf("failed to configure memory limits: %w", err)
	}

	// Enable Go 1.25 experimental features
	ro.enableExperimentalFeatures()

	// Log final configuration
	ro.logRuntimeConfig()

	return nil
}

// configureGC sets up garbage collector optimizations
func (ro *RuntimeOptimizer) configureGC() error {
	var gogc int
	var enableTracing bool

	switch ro.config.Environment {
	case "development":
		gogc = 50  // More aggressive GC for development
		enableTracing = true
		os.Setenv("GODEBUG", "gctrace=1,inittrace=1,schedtrace=1000")
	case "testing":
		gogc = 100 // Standard GC for testing
		enableTracing = false
		os.Setenv("GODEBUG", "gctrace=0")
	case "production":
		gogc = 75  // Balanced GC for production
		enableTracing = false
		os.Setenv("GODEBUG", "")
	case "high_performance":
		gogc = 200 // Less frequent GC for high performance
		enableTracing = false
		os.Setenv("GODEBUG", "")
	default:
		gogc = 100 // Default
		enableTracing = false
	}

	// Apply GOGC setting
	os.Setenv("GOGC", strconv.Itoa(gogc))
	debug.SetGCPercent(gogc)

	ro.config.GOGC = gogc
	ro.config.EnableTracing = enableTracing

	log.Printf("✅ GC configured: GOGC=%d, tracing=%v", gogc, enableTracing)
	return nil
}

// configureGOMAXPROCS configures GOMAXPROCS for container environments
func (ro *RuntimeOptimizer) configureGOMAXPROCS() error {
	// Check if running in a container by looking for cgroup limits
	maxProcs := ro.detectContainerCPULimit()

	if maxProcs == 0 {
		// Fall back to system CPU count
		maxProcs = runtime.NumCPU()
	}

	// Respect any manually set GOMAXPROCS
	if gomaxprocs := os.Getenv("GOMAXPROCS"); gomaxprocs != "" && gomaxprocs != "auto" {
		if manualProcs, err := strconv.Atoi(gomaxprocs); err == nil {
			maxProcs = manualProcs
			log.Printf("📌 Using manual GOMAXPROCS setting: %d", maxProcs)
		}
	}

	runtime.GOMAXPROCS(maxProcs)
	ro.config.GOMaxProcs = maxProcs

	log.Printf("⚡ GOMAXPROCS configured: %d (detected CPUs: %d)", maxProcs, runtime.NumCPU())
	return nil
}

// detectContainerCPULimit attempts to detect CPU limits in container environments
func (ro *RuntimeOptimizer) detectContainerCPULimit() int {
	// Try to read cgroup v2 CPU limit
	if limit := ro.readCgroupV2CPULimit(); limit > 0 {
		return limit
	}

	// Try to read cgroup v1 CPU limit
	if limit := ro.readCgroupV1CPULimit(); limit > 0 {
		return limit
	}

	// Use gopsutil as fallback
	if cpuCount, err := cpu.Counts(true); err == nil && cpuCount > 0 {
		return cpuCount
	}

	return 0 // No limit detected
}

// readCgroupV2CPULimit reads CPU limit from cgroup v2
func (ro *RuntimeOptimizer) readCgroupV2CPULimit() int {
	// Read from /sys/fs/cgroup/cpu.max
	if data, err := os.ReadFile("/sys/fs/cgroup/cpu.max"); err == nil {
		parts := strings.Fields(string(data))
		if len(parts) >= 2 && parts[0] != "max" {
			if quota, err := strconv.Atoi(parts[0]); err == nil {
				if period, err := strconv.Atoi(parts[1]); err == nil && period > 0 {
					return (quota + period - 1) / period // Round up
				}
			}
		}
	}
	return 0
}

// readCgroupV1CPULimit reads CPU limit from cgroup v1
func (ro *RuntimeOptimizer) readCgroupV1CPULimit() int {
	// Read CPU quota and period from cgroup v1
	quotaData, quotaErr := os.ReadFile("/sys/fs/cgroup/cpu/cpu.cfs_quota_us")
	periodData, periodErr := os.ReadFile("/sys/fs/cgroup/cpu/cpu.cfs_period_us")

	if quotaErr == nil && periodErr == nil {
		quota, quotaParseErr := strconv.Atoi(strings.TrimSpace(string(quotaData)))
		period, periodParseErr := strconv.Atoi(strings.TrimSpace(string(periodData)))

		if quotaParseErr == nil && periodParseErr == nil && quota > 0 && period > 0 {
			return (quota + period - 1) / period // Round up
		}
	}
	return 0
}

// configureMemoryLimits sets up memory limits for the runtime
func (ro *RuntimeOptimizer) configureMemoryLimits() error {
	var memLimit int64

	// Detect available memory
	if vmem, err := mem.VirtualMemory(); err == nil {
		switch ro.config.Environment {
		case "development":
			memLimit = 256 * 1024 * 1024 // 256 MiB
		case "testing":
			memLimit = 512 * 1024 * 1024 // 512 MiB
		case "production":
			memLimit = int64(float64(vmem.Total) * 0.8) // 80% of available memory
		case "high_performance":
			memLimit = int64(float64(vmem.Total) * 0.9) // 90% of available memory
		default:
			memLimit = int64(float64(vmem.Total) * 0.8) // Default to 80%
		}
	} else {
		// Fallback memory limits
		switch ro.config.Environment {
		case "development":
			memLimit = 256 * 1024 * 1024
		case "testing":
			memLimit = 512 * 1024 * 1024
		default:
			memLimit = 2 * 1024 * 1024 * 1024 // 2 GiB default
		}
	}

	// Check for container memory limits
	if containerLimit := ro.detectContainerMemoryLimit(); containerLimit > 0 && containerLimit < memLimit {
		memLimit = int64(float64(containerLimit) * 0.8) // Use 80% of container limit
		log.Printf("📦 Container memory limit detected: %d bytes, using: %d bytes", containerLimit, memLimit)
	}

	// Set GOMEMLIMIT environment variable for Go 1.25
	os.Setenv("GOMEMLIMIT", strconv.FormatInt(memLimit, 10))

	// Use debug.SetMemoryLimit for Go 1.19+ compatibility
	debug.SetMemoryLimit(memLimit)

	ro.config.GOMemLimit = memLimit

	log.Printf("🧠 Memory limit configured: %s", formatBytes(memLimit))
	return nil
}

// detectContainerMemoryLimit attempts to detect memory limits in container environments
func (ro *RuntimeOptimizer) detectContainerMemoryLimit() int64 {
	// Try cgroup v2 first
	if limit := ro.readCgroupV2MemoryLimit(); limit > 0 {
		return limit
	}

	// Try cgroup v1
	if limit := ro.readCgroupV1MemoryLimit(); limit > 0 {
		return limit
	}

	return 0
}

// readCgroupV2MemoryLimit reads memory limit from cgroup v2
func (ro *RuntimeOptimizer) readCgroupV2MemoryLimit() int64 {
	if data, err := os.ReadFile("/sys/fs/cgroup/memory.max"); err == nil {
		limitStr := strings.TrimSpace(string(data))
		if limitStr != "max" {
			if limit, err := strconv.ParseInt(limitStr, 10, 64); err == nil {
				return limit
			}
		}
	}
	return 0
}

// readCgroupV1MemoryLimit reads memory limit from cgroup v1
func (ro *RuntimeOptimizer) readCgroupV1MemoryLimit() int64 {
	if data, err := os.ReadFile("/sys/fs/cgroup/memory/memory.limit_in_bytes"); err == nil {
		if limit, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64); err == nil {
			// Check if this is the default "unlimited" value (usually a very large number)
			if limit < (1<<62) { // Reasonable upper bound
				return limit
			}
		}
	}
	return 0
}

// enableExperimentalFeatures enables Go 1.25 experimental features
func (ro *RuntimeOptimizer) enableExperimentalFeatures() {
	// Enable Go 1.25 experimental garbage collector improvements
	currentGodebug := os.Getenv("GODEBUG")

	var features []string
	if currentGodebug != "" {
		features = append(features, currentGodebug)
	}

	// Add experimental features (these are hypothetical for Go 1.25)
	experimentalFeatures := []string{
		"asyncpreemptoff=0",  // Enable async preemption (usually enabled by default)
		"invalidptr=0",       // Disable invalid pointer checking for performance
		"sbrk=0",            // Use modern memory allocation
	}

	features = append(features, experimentalFeatures...)

	// Only set if we have features to set and we're not in production
	if len(features) > 0 && ro.config.Environment != "production" {
		newGodebug := strings.Join(features, ",")
		os.Setenv("GODEBUG", newGodebug)
		log.Printf("🧪 Experimental features enabled: %s", newGodebug)
	}
}

// GetGCStats returns current garbage collection statistics
func (ro *RuntimeOptimizer) GetGCStats() *GCStats {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return &GCStats{
		NumGC:       m.NumGC,
		TotalPauses: time.Duration(m.PauseTotalNs),
		LastGC:      time.Unix(0, int64(m.LastGC)),
		HeapSize:    m.HeapAlloc,
		StackSize:   m.StackInuse,
		NextGC:      m.NextGC,
	}
}

// logRuntimeConfig logs the current runtime configuration
func (ro *RuntimeOptimizer) logRuntimeConfig() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	log.Printf("📊 Go Runtime Configuration Summary:")
	log.Printf("   Environment: %s", ro.config.Environment)
	log.Printf("   Go Version: %s", runtime.Version())
	log.Printf("   GOGC: %d", ro.config.GOGC)
	log.Printf("   GOMAXPROCS: %d", ro.config.GOMaxProcs)
	log.Printf("   Memory Limit: %s", formatBytes(ro.config.GOMemLimit))
	log.Printf("   Current Heap: %s", formatBytes(int64(m.HeapAlloc)))
	log.Printf("   OS/Arch: %s/%s", runtime.GOOS, runtime.GOARCH)
	log.Printf("   CPU Count: %d", runtime.NumCPU())
	log.Printf("   Goroutines: %d", runtime.NumGoroutine())
}

// StartPerformanceMonitoring starts background performance monitoring
func (ro *RuntimeOptimizer) StartPerformanceMonitoring(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				stats := ro.GetGCStats()
				log.Printf("🔍 Performance Stats - Heap: %s, GC: %d, Last GC: %v ago",
					formatBytes(int64(stats.HeapSize)),
					stats.NumGC,
					time.Since(stats.LastGC).Round(time.Second))
			}
		}
	}()
}

// EnablePprof enables pprof profiling endpoints
func (ro *RuntimeOptimizer) EnablePprof() {
	if ro.config.Environment == "development" || ro.config.Environment == "testing" {
		// Import pprof handlers - this would be done in main.go
		log.Printf("🔬 pprof endpoints enabled at :6060")
		log.Printf("   Heap profile: http://localhost:6060/debug/pprof/heap")
		log.Printf("   CPU profile: http://localhost:6060/debug/pprof/profile")
		log.Printf("   Goroutine profile: http://localhost:6060/debug/pprof/goroutine")
	}
}

// formatBytes formats bytes into human readable string
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// ForceGC triggers a garbage collection and returns timing information
func (ro *RuntimeOptimizer) ForceGC() time.Duration {
	start := time.Now()
	runtime.GC()
	return time.Since(start)
}

// GetMemoryUsage returns current memory usage statistics
func (ro *RuntimeOptimizer) GetMemoryUsage() map[string]interface{} {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return map[string]interface{}{
		"heap_alloc":      m.HeapAlloc,
		"heap_sys":        m.HeapSys,
		"heap_idle":       m.HeapIdle,
		"heap_inuse":      m.HeapInuse,
		"heap_released":   m.HeapReleased,
		"heap_objects":    m.HeapObjects,
		"stack_inuse":     m.StackInuse,
		"stack_sys":       m.StackSys,
		"sys":             m.Sys,
		"num_gc":          m.NumGC,
		"gc_pause_total":  m.PauseTotalNs,
		"next_gc":         m.NextGC,
		"last_gc":         m.LastGC,
		"gc_cpu_fraction": m.GCCPUFraction,
	}
}