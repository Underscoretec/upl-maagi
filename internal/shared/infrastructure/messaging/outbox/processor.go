package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/events"
)

// ProcessorConfig configures the outbox processor behavior
type ProcessorConfig struct {
	// PollInterval is how often to check for unpublished events
	// Only used when UseListenNotify is false, or as fallback when LISTEN fails
	PollInterval time.Duration

	// UseListenNotify enables PostgreSQL LISTEN/NOTIFY for push-based event processing
	// When enabled, eliminates polling overhead and achieves <100ms latency
	// Falls back to polling if LISTEN connection fails
	UseListenNotify bool

	// FallbackPollInterval is the safety net polling interval when LISTEN/NOTIFY is enabled
	// Recommended: 30 seconds (catches any missed notifications)
	FallbackPollInterval time.Duration

	// BatchSize is the maximum number of events to process in one batch
	BatchSize int

	// MaxRetries is the maximum number of publishing attempts before giving up
	MaxRetries int

	// RetryDelay is the delay between retry attempts
	RetryDelay time.Duration

	// CleanupEnabled enables automatic cleanup of published events
	CleanupEnabled bool

	// CleanupInterval is how often to run cleanup
	CleanupInterval time.Duration

	// CleanupRetention is how long to keep published events before cleanup
	CleanupRetention time.Duration

	// DeadLetterRetention is how long to keep dead-letter (and discarded) events
	// before they are purged by CleanupDeadLetterEvents. Default: 30 days prod / 7 days dev.
	DeadLetterRetention time.Duration
}

// DefaultProcessorConfig returns reasonable default configuration
// LISTEN/NOTIFY is now enabled with proper PostgreSQL triggers for push-based processing
// See migration: 20251126000001_add_outbox_notify_trigger.sql
func DefaultProcessorConfig() ProcessorConfig {
	return ProcessorConfig{
		PollInterval:         5 * time.Second,      // Used as fallback when LISTEN/NOTIFY enabled
		UseListenNotify:      true,                 // Enabled - uses PostgreSQL trigger for push notifications
		FallbackPollInterval: 30 * time.Second,     // Safety net polling when LISTEN/NOTIFY enabled
		BatchSize:            100,
		MaxRetries:           3,
		RetryDelay:           5 * time.Second,
		CleanupEnabled:       true,
		CleanupInterval:      1 * time.Hour,
		CleanupRetention:     7 * 24 * time.Hour,   // 7 days for published events
		DeadLetterRetention:  7 * 24 * time.Hour,   // 7 days for dead-letter events (dev)
	}
}

// ProductionProcessorConfig returns optimized configuration for production
// LISTEN/NOTIFY is enabled with PostgreSQL triggers for push-based processing
// See migration: 20251126000001_add_outbox_notify_trigger.sql
func ProductionProcessorConfig() ProcessorConfig {
	return ProcessorConfig{
		PollInterval:         5 * time.Second,      // Used as fallback when LISTEN/NOTIFY enabled
		UseListenNotify:      true,                 // Enabled - uses PostgreSQL trigger for push notifications
		FallbackPollInterval: 60 * time.Second,     // Longer safety net for production (1 minute)
		BatchSize:            100,
		MaxRetries:           5,                    // More retries for production
		RetryDelay:           10 * time.Second,
		CleanupEnabled:       true,
		CleanupInterval:      6 * time.Hour,        // Less frequent cleanup
		CleanupRetention:     30 * 24 * time.Hour,  // 30 days for published events
		DeadLetterRetention:  30 * 24 * time.Hour,  // 30 days for dead-letter events (prod)
	}
}

// OutboxProcessor polls the outbox table and publishes events to the event bus
type OutboxProcessor struct {
	store       *OutboxStore
	eventBus    domain.EventBus
	config      ProcessorConfig
	logger      domain.Logger
	stopChan    chan struct{}
	stoppedChan chan struct{}
}

// NewOutboxProcessor creates a new outbox processor
func NewOutboxProcessor(
	store *OutboxStore,
	eventBus domain.EventBus,
	config ProcessorConfig,
	logger domain.Logger,
) *OutboxProcessor {
	return &OutboxProcessor{
		store:       store,
		eventBus:    eventBus,
		config:      config,
		logger:      logger,
		stopChan:    make(chan struct{}),
		stoppedChan: make(chan struct{}),
	}
}

// Start begins processing events from the outbox
func (p *OutboxProcessor) Start(ctx context.Context) {
	p.logger.Info("Outbox processor starting...")

	go p.processLoop(ctx)

	if p.config.CleanupEnabled {
		go p.cleanupLoop(ctx)
		go p.deadLetterGaugeLoop(ctx)
	}

	// Determine which poll interval is actually being used
	pollInterval := p.config.PollInterval
	if p.config.UseListenNotify {
		pollInterval = p.config.FallbackPollInterval
	}

	p.logger.Info(fmt.Sprintf("Outbox processor started (poll interval: %v, batch size: %d)",
		pollInterval, p.config.BatchSize))
}

// Stop gracefully stops the outbox processor
func (p *OutboxProcessor) Stop(ctx context.Context) error {
	p.logger.Info("Stopping outbox processor...")

	close(p.stopChan)

	// Wait for processor to stop with timeout
	select {
	case <-p.stoppedChan:
		p.logger.Info("Outbox processor stopped")
		return nil
	case <-ctx.Done():
		return fmt.Errorf("timeout waiting for outbox processor to stop: %w", ctx.Err())
	}
}

// processLoop continuously polls and publishes events
func (p *OutboxProcessor) processLoop(ctx context.Context) {
	defer close(p.stoppedChan)

	// Use FallbackPollInterval when LISTEN/NOTIFY is enabled, otherwise use PollInterval
	pollInterval := p.config.PollInterval
	if p.config.UseListenNotify {
		pollInterval = p.config.FallbackPollInterval
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopChan:
			p.logger.Info("Outbox processor received stop signal")
			return
		case <-ctx.Done():
			p.logger.Info("Outbox processor context cancelled")
			return
		case <-ticker.C:
			if err := p.processBatch(ctx); err != nil {
				p.logger.Error(fmt.Sprintf("Error processing outbox batch: %v", err))
			}
		}
	}
}

// cleanupLoop periodically cleans up old published and dead-letter events
func (p *OutboxProcessor) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(p.config.CleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.runCleanup(ctx)
		}
	}
}

// deadLetterGaugeLoop updates the outbox_dead_letter_count Prometheus gauge every 30s.
func (p *OutboxProcessor) deadLetterGaugeLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-p.stopChan:
			return
		case <-ctx.Done():
			return
		case <-ticker.C:
			count, err := p.store.CountByStatus(ctx, "dead_letter")
			if err != nil {
				p.logger.Error(fmt.Sprintf("Failed to count dead-letter events for gauge: %v", err))
				continue
			}
			m := events.GetGlobalEventMetrics()
			if m != nil {
				m.SetOutboxDeadLetterCount(float64(count))
			}
		}
	}
}

// processBatch processes a batch of unpublished events using row-level locking
// to prevent race conditions when multiple processors run concurrently
func (p *OutboxProcessor) processBatch(ctx context.Context) error {
	// Use ProcessEventsWithLock for atomic fetch-process-mark cycle
	// This prevents duplicate processing when listener + processor run concurrently
	processed, errors, err := p.store.ProcessEventsWithLock(
		ctx,
		p.config.BatchSize,
		p.config.MaxRetries,
		func(ctx context.Context, event *OutboxEvent) error {
			return p.processEvent(ctx, event)
		},
	)

	if err != nil {
		return fmt.Errorf("failed to process events batch: %w", err)
	}

	if processed > 0 {
		p.logger.Debug(fmt.Sprintf("Successfully published %d events", processed))
	}

	if errors > 0 {
		p.logger.Warn(fmt.Sprintf("Failed to publish %d events", errors))
	}

	return nil
}

// processEvent publishes a single event to the event bus
func (p *OutboxProcessor) processEvent(ctx context.Context, event *OutboxEvent) error {
	// Note: Events exceeding max retries are now filtered out at query time
	// in GetUnpublishedEventsWithMaxRetries, so no check needed here

	start := time.Now()
	metrics := events.GetGlobalEventMetrics()
	recordOutcome := func(status string) {
		if metrics != nil {
			metrics.RecordOutboxMessage(event.EventType, status, time.Since(start))
		}
	}

	// Deserialize the event payload into a generic map
	var payloadData map[string]interface{}
	if err := json.Unmarshal(event.Payload, &payloadData); err != nil {
		recordOutcome("failed_unmarshal")
		return fmt.Errorf("failed to unmarshal event payload: %w", err)
	}

	// Parse IDs
	aggregateID, err := domain.ParseID(event.AggregateID)
	if err != nil {
		recordOutcome("failed_parse_aggregate_id")
		return fmt.Errorf("failed to parse aggregate ID: %w", err)
	}

	tenantID, err := domain.ParseID(event.TenantID)
	if err != nil {
		recordOutcome("failed_parse_tenant_id")
		return fmt.Errorf("failed to parse tenant ID: %w", err)
	}

	// Use outbox event ID as the domain event ID for idempotency
	// This ensures that the same outbox event always produces the same EventID
	// which is critical for the inbox pattern to correctly detect duplicates
	eventID, err := domain.ParseID(event.ID)
	if err != nil {
		recordOutcome("failed_parse_event_id")
		return fmt.Errorf("failed to parse outbox event ID: %w", err)
	}

	// Reconstruct the domain event
	domainEvent := &events.DomainEventImpl{
		EventID:       eventID,
		EventType:     event.EventType,
		AggregateID:   aggregateID,
		AggregateType: event.AggregateType,
		TenantID:      tenantID,
		UserID:        domain.ID{}, // Will be in payload if needed
		Payload:       payloadData,
		OccurredAt:    event.CreatedAt,
	}

	// DEBUG: Log the outbox event ID being used for publishing
	p.logger.Info(fmt.Sprintf("Outbox processor publishing event with EventID=%s (outbox_id=%s, event_type=%s)",
		eventID.String(), event.ID, event.EventType))

	// Publish to event bus
	if err := p.eventBus.Publish(ctx, domainEvent); err != nil {
		recordOutcome("failed_publish")
		return fmt.Errorf("failed to publish event to event bus: %w", err)
	}

	recordOutcome("published")

	// NOTE: Do NOT call MarkAsPublished here - ProcessEventsWithLock handles marking
	// within its transaction to ensure atomicity. Calling it here would be:
	// 1. Redundant (ProcessEventsWithLock marks it at lines 264-268)
	// 2. Outside the transaction (uses s.db directly, not the tx)
	// The actual marking happens in ProcessEventsWithLock after this function returns nil

	return nil
}

// runCleanup removes old published events, promotes retry-exhausted events to
// dead_letter, and purges dead-letter events past their retention window.
func (p *OutboxProcessor) runCleanup(ctx context.Context) {
	p.logger.Info("Running outbox cleanup...")

	// 1. Promote retry-exhausted pending events to dead_letter (replaces silent delete)
	promoted, err := p.store.PromoteToDeadLetter(ctx, p.config.MaxRetries)
	if err != nil {
		p.logger.Error(fmt.Sprintf("Outbox dead-letter promotion failed: %v", err))
	} else if promoted > 0 {
		p.logger.Warn(fmt.Sprintf("Outbox dead-letter: promoted %d events to dead-letter status", promoted))

		// Increment Prometheus counter for each promoted event type.
		// We do a best-effort query here — if it fails we've already logged the count.
		m := events.GetGlobalEventMetrics()
		if m != nil {
			m.RecordOutboxMessage("unknown", "dead_letter", 0)
			// Record individual increments as a batch (exact event_type breakdown
			// would require a GROUP BY query; this coarser count is sufficient
			// for the alert threshold and the bar chart uses the gauge for fine detail).
			for i := int64(0); i < promoted; i++ {
				m.RecordOutboxMessage("batch_promoted", "dead_letter", 0)
			}
		}
	}

	// 2. Delete successfully published events past retention (unchanged)
	publishedDeleted, err := p.store.CleanupPublishedEvents(ctx, p.config.CleanupRetention)
	if err != nil {
		p.logger.Error(fmt.Sprintf("Outbox cleanup (published) failed: %v", err))
	}

	// 3. Delete dead-letter / discarded events past the dead-letter retention window.
	//    Default 30d prod / 7d dev. Operators should triage before this fires.
	dlqDeleted, err := p.store.CleanupDeadLetterEvents(ctx, p.config.DeadLetterRetention)
	if err != nil {
		p.logger.Error(fmt.Sprintf("Outbox cleanup (dead-letter) failed: %v", err))
	}

	if publishedDeleted+dlqDeleted > 0 {
		p.logger.Info(fmt.Sprintf("Outbox cleanup complete: %d published, %d dead-letter purged",
			publishedDeleted, dlqDeleted))
	} else {
		p.logger.Debug("Outbox cleanup complete: no events to delete")
	}
}

// GetMetrics returns current outbox metrics
func (p *OutboxProcessor) GetMetrics(ctx context.Context) (OutboxMetrics, error) {
	unpublished, err := p.store.CountUnpublished(ctx)
	if err != nil {
		return OutboxMetrics{}, err
	}

	failed, err := p.store.CountFailed(ctx, p.config.MaxRetries)
	if err != nil {
		return OutboxMetrics{}, err
	}

	return OutboxMetrics{
		UnpublishedCount: unpublished,
		FailedCount:      failed,
	}, nil
}

// OutboxMetrics contains outbox processor metrics
type OutboxMetrics struct {
	UnpublishedCount int64
	FailedCount      int64
}
