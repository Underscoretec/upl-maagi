package inbox

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// CleanupConfig holds configuration for the inbox cleanup service
type CleanupConfig struct {
	// RetentionPeriod is how long to keep processed events (default: 7 days)
	RetentionPeriod time.Duration

	// CleanupInterval is how often to run cleanup (default: 24 hours)
	CleanupInterval time.Duration

	// BatchSize is the number of events to delete per batch (default: 1000)
	BatchSize int

	// Enabled determines if cleanup is active (default: true)
	Enabled bool
}

// DefaultCleanupConfig returns a sensible default configuration
func DefaultCleanupConfig() CleanupConfig {
	return CleanupConfig{
		RetentionPeriod: 7 * 24 * time.Hour, // 7 days
		CleanupInterval: 24 * time.Hour,     // Daily
		BatchSize:       1000,
		Enabled:         true,
	}
}

// CleanupService manages periodic cleanup of processed inbox events
type CleanupService struct {
	store  Store
	config CleanupConfig
	logger *slog.Logger

	stopCh chan struct{}
	doneCh chan struct{}
}

// NewCleanupService creates a new inbox cleanup service
func NewCleanupService(store Store, config CleanupConfig, logger *slog.Logger) *CleanupService {
	if logger == nil {
		logger = slog.Default()
	}

	return &CleanupService{
		store:  store,
		config: config,
		logger: logger,
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
}

// Start begins the cleanup service background process
func (s *CleanupService) Start(ctx context.Context) {
	if !s.config.Enabled {
		s.logger.Info("inbox cleanup service is disabled")
		close(s.doneCh)
		return
	}

	s.logger.Info("starting inbox cleanup service",
		"retention_period", s.config.RetentionPeriod,
		"cleanup_interval", s.config.CleanupInterval,
		"batch_size", s.config.BatchSize,
	)

	go s.run(ctx)
}

// Stop gracefully stops the cleanup service
func (s *CleanupService) Stop() {
	s.logger.Info("stopping inbox cleanup service")
	close(s.stopCh)
	<-s.doneCh
	s.logger.Info("inbox cleanup service stopped")
}

// run is the main cleanup loop
func (s *CleanupService) run(ctx context.Context) {
	defer close(s.doneCh)

	// Run cleanup immediately on startup (after a short delay)
	initialDelay := 5 * time.Minute
	s.logger.Info("inbox cleanup will run after initial delay", "delay", initialDelay)

	timer := time.NewTimer(initialDelay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("inbox cleanup service context cancelled")
			return

		case <-s.stopCh:
			s.logger.Info("inbox cleanup service stop signal received")
			return

		case <-timer.C:
			// Run cleanup
			if err := s.runCleanup(ctx); err != nil {
				s.logger.Error("inbox cleanup failed", "error", err)
			}

			// Reset timer for next interval
			timer.Reset(s.config.CleanupInterval)
		}
	}
}

// runCleanup performs a single cleanup operation
func (s *CleanupService) runCleanup(ctx context.Context) error {
	startTime := time.Now()

	s.logger.Info("starting inbox cleanup",
		"retention_period", s.config.RetentionPeriod,
	)

	// Get count before cleanup for metrics
	totalBefore, err := s.store.CountProcessed(ctx)
	if err != nil {
		return fmt.Errorf("failed to count events before cleanup: %w", err)
	}

	// Get storage size before cleanup
	storageBefore, err := s.store.GetStorageSize(ctx)
	if err != nil {
		s.logger.Warn("failed to get storage size before cleanup", "error", err)
		storageBefore = 0
	}

	// Perform cleanup
	deletedCount, err := s.store.CleanupProcessedEvents(ctx, s.config.RetentionPeriod)
	if err != nil {
		return fmt.Errorf("cleanup operation failed: %w", err)
	}

	// Get count after cleanup
	totalAfter, err := s.store.CountProcessed(ctx)
	if err != nil {
		s.logger.Warn("failed to count events after cleanup", "error", err)
		totalAfter = totalBefore - deletedCount
	}

	// Get storage size after cleanup
	storageAfter, err := s.store.GetStorageSize(ctx)
	if err != nil {
		s.logger.Warn("failed to get storage size after cleanup", "error", err)
		storageAfter = 0
	}

	duration := time.Since(startTime)
	spaceReclaimed := storageBefore - storageAfter

	s.logger.Info("inbox cleanup completed",
		"deleted_count", deletedCount,
		"events_before", totalBefore,
		"events_after", totalAfter,
		"space_reclaimed_mb", float64(spaceReclaimed)/(1024*1024),
		"duration_seconds", duration.Seconds(),
	)

	// Log warning if cleanup took too long
	if duration > 5*time.Minute {
		s.logger.Warn("inbox cleanup took longer than expected",
			"duration_seconds", duration.Seconds(),
			"suggestion", "consider reducing batch size or retention period",
		)
	}

	// Log warning if large number of events deleted
	if deletedCount > 10000 {
		s.logger.Warn("inbox cleanup deleted large number of events",
			"deleted_count", deletedCount,
			"suggestion", "consider running cleanup more frequently",
		)
	}

	return nil
}

// RunNow forces an immediate cleanup run (useful for testing or manual triggers)
func (s *CleanupService) RunNow(ctx context.Context) error {
	s.logger.Info("manual inbox cleanup triggered")
	return s.runCleanup(ctx)
}

// GetStatus returns the current status of the cleanup service
func (s *CleanupService) GetStatus() map[string]interface{} {
	return map[string]interface{}{
		"enabled":          s.config.Enabled,
		"retention_period": s.config.RetentionPeriod.String(),
		"cleanup_interval": s.config.CleanupInterval.String(),
		"batch_size":       s.config.BatchSize,
	}
}
