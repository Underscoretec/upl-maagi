package performance

import (
	"context"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// BenchmarkRuntimeOptimizer tests the performance of runtime optimization
func BenchmarkRuntimeOptimizer(b *testing.B) {
	optimizer := NewRuntimeOptimizer("testing")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := optimizer.ConfigureGo125Runtime()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkContainerOptimizer tests container optimization performance
func BenchmarkContainerOptimizer(b *testing.B) {
	optimizer := NewContainerOptimizer()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := optimizer.OptimizeForContainer()
		if err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkGCStats tests garbage collection statistics gathering
func BenchmarkGCStats(b *testing.B) {
	optimizer := NewRuntimeOptimizer("testing")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		stats := optimizer.GetGCStats()
		if stats == nil {
			b.Fatal("stats should not be nil")
		}
	}
}

// BenchmarkMemoryUsage tests memory usage statistics gathering
func BenchmarkMemoryUsage(b *testing.B) {
	optimizer := NewRuntimeOptimizer("testing")

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		usage := optimizer.GetMemoryUsage()
		if len(usage) == 0 {
			b.Fatal("usage should not be empty")
		}
	}
}

// BenchmarkContainerInfo tests container information gathering
func BenchmarkContainerInfo(b *testing.B) {
	optimizer := NewContainerOptimizer()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		info := optimizer.GetContainerInfo()
		if len(info) == 0 {
			b.Fatal("info should not be empty")
		}
	}
}

// BenchmarkConcurrentOptimization tests concurrent runtime optimization
func BenchmarkConcurrentOptimization(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			optimizer := NewRuntimeOptimizer("testing")
			err := optimizer.ConfigureGo125Runtime()
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}

// BenchmarkForceGC tests garbage collection forcing performance
func BenchmarkForceGC(b *testing.B) {
	optimizer := NewRuntimeOptimizer("testing")

	// Allocate some memory to make GC meaningful
	data := make([][]byte, 1000)
	for i := range data {
		data[i] = make([]byte, 1024)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		duration := optimizer.ForceGC()
		if duration < 0 {
			b.Fatal("GC duration should be positive")
		}
	}
}

// BenchmarkMemoryAllocation tests memory allocation patterns
func BenchmarkMemoryAllocation(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		// Test various allocation patterns
		data := make([]byte, 1024)
		_ = data
	}
}

// BenchmarkMemoryAllocationLarge tests large memory allocation
func BenchmarkMemoryAllocationLarge(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		data := make([]byte, 1024*1024) // 1MB
		_ = data
	}
}

// BenchmarkGoroutineCreation tests goroutine creation performance
func BenchmarkGoroutineCreation(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Minimal work
			_ = runtime.NumGoroutine()
		}()
		wg.Wait()
	}
}

// BenchmarkChannelCommunication tests channel performance
func BenchmarkChannelCommunication(b *testing.B) {
	ch := make(chan int, 1)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		ch <- i
		<-ch
	}
}

// BenchmarkContextCreation tests context creation performance
func BenchmarkContextCreation(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		cancel()
		_ = ctx
	}
}

// BenchmarkContextWithValue tests context with value performance
func BenchmarkContextWithValue(b *testing.B) {
	ctx := context.Background()

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		newCtx := context.WithValue(ctx, "key", "value")
		_ = newCtx
	}
}

// BenchmarkMapOperations tests map performance
func BenchmarkMapOperations(b *testing.B) {
	m := make(map[string]interface{})

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		key := "key"
		m[key] = i
		_ = m[key]
		delete(m, key)
	}
}

// BenchmarkSliceOperations tests slice performance
func BenchmarkSliceOperations(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		slice := make([]int, 0, 100)
		for j := 0; j < 100; j++ {
			slice = append(slice, j)
		}
	}
}

// BenchmarkStringConcatenation tests string concatenation performance
func BenchmarkStringConcatenation(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		result := ""
		for j := 0; j < 10; j++ {
			result += "test"
		}
		_ = result
	}
}

// BenchmarkStringBuilder tests string builder performance
func BenchmarkStringBuilder(b *testing.B) {
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		var builder strings.Builder
		for j := 0; j < 10; j++ {
			builder.WriteString("test")
		}
		_ = builder.String()
	}
}

// TestPerformanceRegression is a comprehensive performance test
func TestPerformanceRegression(t *testing.T) {
	// This test helps detect performance regressions
	optimizer := NewRuntimeOptimizer("testing")

	start := time.Now()
	err := optimizer.ConfigureGo125Runtime()
	duration := time.Since(start)

	if err != nil {
		t.Fatalf("Configuration failed: %v", err)
	}

	// Configuration should complete in under 100ms
	if duration > 100*time.Millisecond {
		t.Errorf("Configuration took too long: %v", duration)
	}

	t.Logf("Runtime configuration completed in %v", duration)
}

// TestMemoryUsageRegression tests memory usage patterns
func TestMemoryUsageRegression(t *testing.T) {
	var m1, m2 runtime.MemStats

	runtime.ReadMemStats(&m1)

	// Perform some operations
	optimizer := NewRuntimeOptimizer("testing")
	_ = optimizer.ConfigureGo125Runtime()
	_ = optimizer.GetGCStats()
	_ = optimizer.GetMemoryUsage()

	runtime.GC()
	runtime.ReadMemStats(&m2)

	// Check that we're not leaking memory significantly
	heapGrowth := m2.HeapAlloc - m1.HeapAlloc
	if heapGrowth > 1024*1024 { // 1MB threshold
		t.Errorf("Potential memory leak detected: heap grew by %d bytes", heapGrowth)
	}

	t.Logf("Heap growth: %d bytes", heapGrowth)
}