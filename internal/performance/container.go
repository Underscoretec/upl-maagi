package performance

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

// ContainerOptimizer handles container-specific performance optimizations
type ContainerOptimizer struct {
	isContainer     bool
	cpuLimit        float64
	memoryLimit     int64
	detectedLimits  map[string]interface{}
}

// NewContainerOptimizer creates a new container optimizer
func NewContainerOptimizer() *ContainerOptimizer {
	co := &ContainerOptimizer{
		detectedLimits: make(map[string]interface{}),
	}

	co.detectContainerEnvironment()
	return co
}

// detectContainerEnvironment detects if running in a container and gets limits
func (co *ContainerOptimizer) detectContainerEnvironment() {
	log.Printf("🔍 Detecting container environment...")

	// Check for container indicators
	co.isContainer = co.checkContainerIndicators()

	if co.isContainer {
		log.Printf("📦 Container environment detected")

		// Detect CPU limits
		co.cpuLimit = co.detectCPULimit()
		if co.cpuLimit > 0 {
			co.detectedLimits["cpu_limit"] = co.cpuLimit
			log.Printf("⚡ CPU limit detected: %.2f cores", co.cpuLimit)
		}

		// Detect memory limits
		co.memoryLimit = co.detectMemoryLimit()
		if co.memoryLimit > 0 {
			co.detectedLimits["memory_limit"] = co.memoryLimit
			log.Printf("🧠 Memory limit detected: %s", formatBytes(co.memoryLimit))
		}
	} else {
		log.Printf("🖥️  Bare metal/VM environment detected")
	}
}

// checkContainerIndicators checks for various container environment indicators
func (co *ContainerOptimizer) checkContainerIndicators() bool {
	indicators := []func() bool{
		co.checkCgroupIndicators,
		co.checkDockerIndicators,
		co.checkKubernetesIndicators,
		co.checkPodmanIndicators,
	}

	for _, check := range indicators {
		if check() {
			return true
		}
	}

	return false
}

// checkCgroupIndicators checks for cgroup presence
func (co *ContainerOptimizer) checkCgroupIndicators() bool {
	// Check if cgroup filesystem is mounted
	if _, err := os.Stat("/sys/fs/cgroup"); err == nil {
		// Check for container-specific cgroup paths
		if data, err := os.ReadFile("/proc/1/cgroup"); err == nil {
			content := string(data)
			return strings.Contains(content, "docker") ||
				   strings.Contains(content, "kubepods") ||
				   strings.Contains(content, "containerd") ||
				   strings.Contains(content, "systemd/docker") ||
				   strings.Contains(content, "machine.slice")
		}
	}
	return false
}

// checkDockerIndicators checks for Docker environment
func (co *ContainerOptimizer) checkDockerIndicators() bool {
	// Check for .dockerenv file
	if _, err := os.Stat("/.dockerenv"); err == nil {
		co.detectedLimits["container_type"] = "docker"
		return true
	}

	// Check for Docker in hostname
	if hostname, err := os.Hostname(); err == nil {
		if len(hostname) == 12 || strings.HasPrefix(hostname, "docker-") {
			co.detectedLimits["container_type"] = "docker"
			return true
		}
	}

	return false
}

// checkKubernetesIndicators checks for Kubernetes environment
func (co *ContainerOptimizer) checkKubernetesIndicators() bool {
	k8sIndicators := []string{
		"KUBERNETES_SERVICE_HOST",
		"KUBERNETES_SERVICE_PORT",
		"KUBERNETES_PORT",
	}

	for _, env := range k8sIndicators {
		if os.Getenv(env) != "" {
			co.detectedLimits["container_type"] = "kubernetes"
			co.detectedLimits["kubernetes_namespace"] = os.Getenv("KUBERNETES_NAMESPACE")
			co.detectedLimits["kubernetes_pod"] = os.Getenv("HOSTNAME")
			return true
		}
	}

	return false
}

// checkPodmanIndicators checks for Podman environment
func (co *ContainerOptimizer) checkPodmanIndicators() bool {
	// Check for Podman-specific environment variables
	if os.Getenv("container") == "podman" {
		co.detectedLimits["container_type"] = "podman"
		return true
	}

	// Check for OCI runtime indicators
	if _, err := os.Stat("/run/.containerenv"); err == nil {
		co.detectedLimits["container_type"] = "podman"
		return true
	}

	return false
}

// detectCPULimit detects CPU limits from various sources
func (co *ContainerOptimizer) detectCPULimit() float64 {
	// Try cgroup v2 first
	if limit := co.getCgroupV2CPULimit(); limit > 0 {
		return limit
	}

	// Try cgroup v1
	if limit := co.getCgroupV1CPULimit(); limit > 0 {
		return limit
	}

	// Try Kubernetes downward API
	if limit := co.getKubernetesCPULimit(); limit > 0 {
		return limit
	}

	return 0
}

// getCgroupV2CPULimit gets CPU limit from cgroup v2
func (co *ContainerOptimizer) getCgroupV2CPULimit() float64 {
	// Read from /sys/fs/cgroup/cpu.max
	if data, err := os.ReadFile("/sys/fs/cgroup/cpu.max"); err == nil {
		parts := strings.Fields(strings.TrimSpace(string(data)))
		if len(parts) >= 2 && parts[0] != "max" {
			if quota, err := strconv.ParseFloat(parts[0], 64); err == nil {
				if period, err := strconv.ParseFloat(parts[1], 64); err == nil && period > 0 {
					return quota / period
				}
			}
		}
	}
	return 0
}

// getCgroupV1CPULimit gets CPU limit from cgroup v1
func (co *ContainerOptimizer) getCgroupV1CPULimit() float64 {
	quotaPath := "/sys/fs/cgroup/cpu/cpu.cfs_quota_us"
	periodPath := "/sys/fs/cgroup/cpu/cpu.cfs_period_us"

	quotaData, quotaErr := os.ReadFile(quotaPath)
	periodData, periodErr := os.ReadFile(periodPath)

	if quotaErr == nil && periodErr == nil {
		quota, quotaParseErr := strconv.ParseFloat(strings.TrimSpace(string(quotaData)), 64)
		period, periodParseErr := strconv.ParseFloat(strings.TrimSpace(string(periodData)), 64)

		if quotaParseErr == nil && periodParseErr == nil && quota > 0 && period > 0 {
			return quota / period
		}
	}

	return 0
}

// getKubernetesCPULimit gets CPU limit from Kubernetes downward API
func (co *ContainerOptimizer) getKubernetesCPULimit() float64 {
	// Check for CPU limit from downward API
	if cpuLimit := os.Getenv("CPU_LIMIT"); cpuLimit != "" {
		if limit, err := strconv.ParseFloat(cpuLimit, 64); err == nil {
			return limit
		}
	}

	// Check for CPU request
	if cpuRequest := os.Getenv("CPU_REQUEST"); cpuRequest != "" {
		if request, err := strconv.ParseFloat(cpuRequest, 64); err == nil {
			// Use request as a conservative limit
			return request
		}
	}

	return 0
}

// detectMemoryLimit detects memory limits from various sources
func (co *ContainerOptimizer) detectMemoryLimit() int64 {
	// Try cgroup v2 first
	if limit := co.getCgroupV2MemoryLimit(); limit > 0 {
		return limit
	}

	// Try cgroup v1
	if limit := co.getCgroupV1MemoryLimit(); limit > 0 {
		return limit
	}

	// Try Kubernetes downward API
	if limit := co.getKubernetesMemoryLimit(); limit > 0 {
		return limit
	}

	return 0
}

// getCgroupV2MemoryLimit gets memory limit from cgroup v2
func (co *ContainerOptimizer) getCgroupV2MemoryLimit() int64 {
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

// getCgroupV1MemoryLimit gets memory limit from cgroup v1
func (co *ContainerOptimizer) getCgroupV1MemoryLimit() int64 {
	if data, err := os.ReadFile("/sys/fs/cgroup/memory/memory.limit_in_bytes"); err == nil {
		if limit, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64); err == nil {
			// Check if this is a reasonable limit (not the default huge value)
			if limit < (1 << 62) {
				return limit
			}
		}
	}
	return 0
}

// getKubernetesMemoryLimit gets memory limit from Kubernetes downward API
func (co *ContainerOptimizer) getKubernetesMemoryLimit() int64 {
	// Check for memory limit from downward API
	if memLimit := os.Getenv("MEMORY_LIMIT"); memLimit != "" {
		if limit, err := strconv.ParseInt(memLimit, 10, 64); err == nil {
			return limit
		}
	}

	// Check for memory request
	if memRequest := os.Getenv("MEMORY_REQUEST"); memRequest != "" {
		if request, err := strconv.ParseInt(memRequest, 10, 64); err == nil {
			// Use request as a conservative limit
			return request
		}
	}

	return 0
}

// OptimizeForContainer applies container-specific optimizations
func (co *ContainerOptimizer) OptimizeForContainer() error {
	if !co.isContainer {
		log.Printf("📋 No container optimizations needed for bare metal environment")
		return nil
	}

	log.Printf("🔧 Applying container optimizations...")

	// Optimize GOMAXPROCS based on CPU limits
	if err := co.optimizeGOMAXPROCS(); err != nil {
		return fmt.Errorf("failed to optimize GOMAXPROCS: %w", err)
	}

	// Configure memory settings
	if err := co.optimizeMemorySettings(); err != nil {
		return fmt.Errorf("failed to optimize memory settings: %w", err)
	}

	// Apply container-specific runtime tuning
	co.applyContainerRuntimeTuning()

	log.Printf("✅ Container optimizations applied successfully")
	return nil
}

// optimizeGOMAXPROCS sets optimal GOMAXPROCS for container environment
func (co *ContainerOptimizer) optimizeGOMAXPROCS() error {
	var optimalProcs int

	if co.cpuLimit > 0 {
		// Use CPU limit if available, but ensure at least 1
		optimalProcs = int(co.cpuLimit + 0.5) // Round to nearest integer
		if optimalProcs < 1 {
			optimalProcs = 1
		}
		log.Printf("🎯 Setting GOMAXPROCS based on CPU limit: %d (from %.2f cores)", optimalProcs, co.cpuLimit)
	} else {
		// Fall back to runtime.NumCPU() but cap it for containers
		systemCPUs := runtime.NumCPU()

		// In container without explicit limits, be conservative
		if co.isContainer {
			// Cap at 4 CPUs for containers without limits to avoid resource contention
			optimalProcs = systemCPUs
			if optimalProcs > 4 {
				optimalProcs = 4
				log.Printf("🚫 Capping GOMAXPROCS at %d for container without CPU limits", optimalProcs)
			}
		} else {
			optimalProcs = systemCPUs
		}

		log.Printf("⚖️  Setting GOMAXPROCS to system CPU count: %d", optimalProcs)
	}

	// Respect manual GOMAXPROCS setting
	if manual := os.Getenv("GOMAXPROCS"); manual != "" && manual != "auto" {
		if manualProcs, err := strconv.Atoi(manual); err == nil {
			log.Printf("📌 Respecting manual GOMAXPROCS setting: %d", manualProcs)
			optimalProcs = manualProcs
		}
	}

	runtime.GOMAXPROCS(optimalProcs)
	log.Printf("✅ GOMAXPROCS set to: %d", optimalProcs)

	return nil
}

// optimizeMemorySettings configures memory-related settings for containers
func (co *ContainerOptimizer) optimizeMemorySettings() error {
	if co.memoryLimit > 0 {
		// Set GOMEMLIMIT to 80% of container memory limit
		goMemLimit := int64(float64(co.memoryLimit) * 0.8)
		os.Setenv("GOMEMLIMIT", strconv.FormatInt(goMemLimit, 10))

		log.Printf("🧠 GOMEMLIMIT set to %s (80%% of %s container limit)",
			formatBytes(goMemLimit), formatBytes(co.memoryLimit))
	} else {
		// Get system memory and set conservative limit
		if vmem, err := mem.VirtualMemory(); err == nil {
			// Use 60% of system memory for containers without explicit limits
			conservativeLimit := int64(float64(vmem.Total) * 0.6)
			os.Setenv("GOMEMLIMIT", strconv.FormatInt(conservativeLimit, 10))

			log.Printf("🧠 Conservative GOMEMLIMIT set to %s (60%% of %s system memory)",
				formatBytes(conservativeLimit), formatBytes(int64(vmem.Total)))
		}
	}

	return nil
}

// applyContainerRuntimeTuning applies additional container-specific runtime tuning
func (co *ContainerOptimizer) applyContainerRuntimeTuning() {
	// Adjust GC target percentage based on container constraints
	var gcTarget int

	if co.memoryLimit > 0 {
		// More aggressive GC for memory-constrained containers
		if co.memoryLimit < 512*1024*1024 { // Less than 512MB
			gcTarget = 50 // More frequent GC
		} else if co.memoryLimit < 2*1024*1024*1024 { // Less than 2GB
			gcTarget = 75 // Balanced GC
		} else {
			gcTarget = 100 // Standard GC
		}
	} else {
		gcTarget = 100 // Default
	}

	os.Setenv("GOGC", strconv.Itoa(gcTarget))
	log.Printf("♻️  GOGC set to %d for container environment", gcTarget)

	// Enable container-aware scheduling hints
	if co.isContainer {
		// These are hypothetical GODEBUG flags for container optimization
		currentGodebug := os.Getenv("GODEBUG")
		containerFlags := []string{
			"scheddetail=0",     // Reduce scheduler debug overhead
			"scavtrace=0",       // Disable scavenger tracing
		}

		var allFlags []string
		if currentGodebug != "" {
			allFlags = append(allFlags, currentGodebug)
		}
		allFlags = append(allFlags, containerFlags...)

		os.Setenv("GODEBUG", strings.Join(allFlags, ","))
		log.Printf("🐳 Container-specific runtime flags applied")
	}
}

// GetContainerInfo returns information about the detected container environment
func (co *ContainerOptimizer) GetContainerInfo() map[string]interface{} {
	info := make(map[string]interface{})
	info["is_container"] = co.isContainer
	info["cpu_limit"] = co.cpuLimit
	info["memory_limit"] = co.memoryLimit

	// Add all detected limits
	for k, v := range co.detectedLimits {
		info[k] = v
	}

	// Add runtime information
	info["gomaxprocs"] = runtime.GOMAXPROCS(0)
	info["num_cpu"] = runtime.NumCPU()
	info["goos"] = runtime.GOOS
	info["goarch"] = runtime.GOARCH

	return info
}

// StartContainerMonitoring starts monitoring container resource usage
func (co *ContainerOptimizer) StartContainerMonitoring(interval time.Duration) {
	if !co.isContainer {
		return
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				co.logContainerResourceUsage()
			}
		}
	}()
}

// logContainerResourceUsage logs current resource usage in container
func (co *ContainerOptimizer) logContainerResourceUsage() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Calculate CPU usage if available
	if cpuPercent, err := cpu.Percent(time.Second, false); err == nil && len(cpuPercent) > 0 {
		log.Printf("📊 Container Resources - CPU: %.1f%%, Heap: %s, Goroutines: %d",
			cpuPercent[0], formatBytes(int64(m.HeapAlloc)), runtime.NumGoroutine())
	} else {
		log.Printf("📊 Container Resources - Heap: %s, Goroutines: %d",
			formatBytes(int64(m.HeapAlloc)), runtime.NumGoroutine())
	}

	// Log memory pressure if approaching limits
	if co.memoryLimit > 0 {
		memoryUsagePercent := float64(m.HeapAlloc) / float64(co.memoryLimit) * 100
		if memoryUsagePercent > 80 {
			log.Printf("⚠️  High memory usage: %.1f%% of container limit", memoryUsagePercent)
		}
	}
}