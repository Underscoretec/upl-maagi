package events

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"maagi/internal/shared/domain"
)

// JetStreamMetricsCollector periodically collects JetStream health metrics
type JetStreamMetricsCollector struct {
	eventBus          *NATSEventBus
	logger            domain.Logger
	collectionInterval time.Duration
	stopCh            chan struct{}
	wg                sync.WaitGroup
	running           bool
	mu                sync.RWMutex
}

// MetricsCollectorConfig holds configuration for the metrics collector
type MetricsCollectorConfig struct {
	CollectionInterval time.Duration
	Enabled            bool
}

// DefaultMetricsCollectorConfig returns default configuration
func DefaultMetricsCollectorConfig() MetricsCollectorConfig {
	return MetricsCollectorConfig{
		CollectionInterval: 30 * time.Second, // Collect metrics every 30 seconds
		Enabled:            true,
	}
}

// NewJetStreamMetricsCollector creates a new metrics collector
func NewJetStreamMetricsCollector(eventBus *NATSEventBus, config MetricsCollectorConfig, logger domain.Logger) *JetStreamMetricsCollector {
	return &JetStreamMetricsCollector{
		eventBus:           eventBus,
		logger:             logger,
		collectionInterval: config.CollectionInterval,
		stopCh:             make(chan struct{}),
	}
}

// Start begins collecting metrics in the background
func (c *JetStreamMetricsCollector) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return fmt.Errorf("metrics collector is already running")
	}

	c.running = true
	c.wg.Add(1)

	go c.collectLoop()

	if c.logger != nil {
		c.logger.Info("JetStream metrics collector started",
			domain.Field{Key: "interval", Value: c.collectionInterval.String()})
	}

	return nil
}

// Stop stops the metrics collector
func (c *JetStreamMetricsCollector) Stop() error {
	c.mu.Lock()
	if !c.running {
		c.mu.Unlock()
		return fmt.Errorf("metrics collector is not running")
	}
	c.running = false
	c.mu.Unlock()

	close(c.stopCh)
	c.wg.Wait()

	if c.logger != nil {
		c.logger.Info("JetStream metrics collector stopped")
	}

	return nil
}

// IsRunning returns whether the collector is currently running
func (c *JetStreamMetricsCollector) IsRunning() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.running
}

// collectLoop runs the collection loop
func (c *JetStreamMetricsCollector) collectLoop() {
	defer c.wg.Done()

	// Collect immediately on start
	c.collectMetrics()

	ticker := time.NewTicker(c.collectionInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.collectMetrics()
		case <-c.stopCh:
			return
		}
	}
}

// collectMetrics collects current JetStream metrics
func (c *JetStreamMetricsCollector) collectMetrics() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Update stream metrics
	if err := c.eventBus.UpdateStreamMetrics(ctx); err != nil {
		if c.logger != nil {
			c.logger.Error("Failed to update stream metrics",
				domain.Field{Key: "error", Value: err.Error()})
		}
		return
	}

	// Update registry metrics
	if c.eventBus.eventRegistry != nil && c.eventBus.metrics != nil {
		stats := c.eventBus.eventRegistry.GetStats()
		totalEventTypes, _ := stats["total_event_types"].(int)
		eventsByCategory, _ := stats["events_by_category"].(map[string]int)
		c.eventBus.metrics.UpdateRegistryMetrics(totalEventTypes, len(eventsByCategory))
	}

	// Collect additional stream health information
	c.collectStreamHealth(ctx)

	if c.logger != nil {
		c.logger.Debug("JetStream metrics collected successfully")
	}
}

// collectStreamHealth collects detailed stream health information
func (c *JetStreamMetricsCollector) collectStreamHealth(ctx context.Context) {
	if c.eventBus.metrics == nil {
		return
	}

	c.eventBus.streamsMu.RLock()
	defer c.eventBus.streamsMu.RUnlock()

	for streamName, stream := range c.eventBus.streams {
		info, err := stream.Info(ctx)
		if err != nil {
			if c.logger != nil {
				c.logger.Warn("Failed to get stream info for health check",
					domain.Field{Key: "stream", Value: streamName},
					domain.Field{Key: "error", Value: err.Error()})
			}
			continue
		}

		// Log detailed health information at debug level
		if c.logger != nil {
			c.logger.Debug("Stream health status",
				domain.Field{Key: "stream", Value: streamName},
				domain.Field{Key: "messages", Value: info.State.Msgs},
				domain.Field{Key: "bytes", Value: info.State.Bytes},
				domain.Field{Key: "consumers", Value: info.State.Consumers},
				domain.Field{Key: "first_seq", Value: info.State.FirstSeq},
				domain.Field{Key: "last_seq", Value: info.State.LastSeq})
		}

		// Check for potential issues
		c.checkStreamHealth(streamName, info)
	}
}

// checkStreamHealth checks for potential issues with a stream
func (c *JetStreamMetricsCollector) checkStreamHealth(streamName string, info *jetstream.StreamInfo) {
	if c.logger == nil {
		return
	}

	// Check if stream is approaching message limit
	if info.Config.MaxMsgs > 0 {
		usagePercent := float64(info.State.Msgs) / float64(info.Config.MaxMsgs) * 100
		if usagePercent > 90 {
			c.logger.Warn("Stream approaching message limit",
				domain.Field{Key: "stream", Value: streamName},
				domain.Field{Key: "usage_percent", Value: fmt.Sprintf("%.2f%%", usagePercent)},
				domain.Field{Key: "current_messages", Value: info.State.Msgs},
				domain.Field{Key: "max_messages", Value: info.Config.MaxMsgs})
		}
	}

	// Check if stream is approaching byte limit
	if info.Config.MaxBytes > 0 {
		byteUsagePercent := float64(info.State.Bytes) / float64(info.Config.MaxBytes) * 100
		if byteUsagePercent > 90 {
			c.logger.Warn("Stream approaching byte limit",
				domain.Field{Key: "stream", Value: streamName},
				domain.Field{Key: "usage_percent", Value: fmt.Sprintf("%.2f%%", byteUsagePercent)},
				domain.Field{Key: "current_bytes", Value: info.State.Bytes},
				domain.Field{Key: "max_bytes", Value: info.Config.MaxBytes})
		}
	}

	// Check if stream has no consumers (potential issue)
	if info.State.Consumers == 0 && info.State.Msgs > 100 {
		c.logger.Warn("Stream has messages but no active consumers",
			domain.Field{Key: "stream", Value: streamName},
			domain.Field{Key: "messages", Value: info.State.Msgs})
	}

	// Check if oldest message is very old (potential backlog)
	if !info.State.FirstTime.IsZero() {
		age := time.Since(info.State.FirstTime)
		if age > 24*time.Hour {
			c.logger.Warn("Stream has old messages (potential backlog)",
				domain.Field{Key: "stream", Value: streamName},
				domain.Field{Key: "oldest_message_age", Value: age.String()},
				domain.Field{Key: "messages", Value: info.State.Msgs})
		}
	}
}

// CollectOnce performs a one-time metrics collection (useful for testing)
func (c *JetStreamMetricsCollector) CollectOnce() error {
	c.collectMetrics()
	return nil
}

// GetCollectionInterval returns the current collection interval
func (c *JetStreamMetricsCollector) GetCollectionInterval() time.Duration {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.collectionInterval
}

// SetCollectionInterval updates the collection interval
func (c *JetStreamMetricsCollector) SetCollectionInterval(interval time.Duration) error {
	if interval < time.Second {
		return fmt.Errorf("collection interval must be at least 1 second")
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	wasRunning := c.running
	oldInterval := c.collectionInterval

	c.collectionInterval = interval

	if c.logger != nil {
		c.logger.Info("Metrics collection interval updated",
			domain.Field{Key: "old_interval", Value: oldInterval.String()},
			domain.Field{Key: "new_interval", Value: interval.String()},
			domain.Field{Key: "running", Value: wasRunning})
	}

	return nil
}
