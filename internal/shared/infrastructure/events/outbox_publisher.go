package events

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// OutboxPublisher publishes domain events using the outbox pattern
// Events are first persisted to the event_outbox table, then published to NATS
// This ensures reliable event delivery even if NATS is temporarily unavailable
type OutboxPublisher struct {
	outboxRepo OutboxRepository
	natsClient NATSPublisher
	logger     domain.Logger
	batchSize  int
	pollInterval time.Duration
}

// OutboxRepository defines the interface for outbox persistence
type OutboxRepository interface {
	Create(ctx context.Context, event *OutboxEvent) error
	FindPending(ctx context.Context, limit int) ([]*OutboxEvent, error)
	MarkAsPublished(ctx context.Context, eventID domain.ID) error
	MarkAsFailed(ctx context.Context, eventID domain.ID, errorMessage string, retryCount int) error
	DeleteOlderThan(ctx context.Context, beforeDate time.Time) (int64, error)
}

// NATSPublisher defines the interface for NATS event publishing
type NATSPublisher interface {
	Publish(ctx context.Context, stream string, subject string, data []byte) error
	PublishWithHeaders(ctx context.Context, stream string, subject string, data []byte, headers map[string]string) error
}

// OutboxEvent represents an event in the outbox table
type OutboxEvent struct {
	ID            domain.ID
	AggregateType string
	AggregateID   domain.ID
	EventType     string
	EventData     []byte
	StreamName    string
	Subject       string
	Headers       map[string]string
	Status        OutboxStatus
	RetryCount    int
	ErrorMessage  string
	CreatedAt     domain.Timestamp
	PublishedAt   *domain.Timestamp
	FailedAt      *domain.Timestamp
}

// OutboxStatus represents the status of an outbox event
type OutboxStatus string

const (
	OutboxStatusPending   OutboxStatus = "pending"
	OutboxStatusPublished OutboxStatus = "published"
	OutboxStatusFailed    OutboxStatus = "failed"
)

// NewOutboxPublisher creates a new outbox publisher
func NewOutboxPublisher(
	outboxRepo OutboxRepository,
	natsClient NATSPublisher,
	logger domain.Logger,
) *OutboxPublisher {
	return &OutboxPublisher{
		outboxRepo:   outboxRepo,
		natsClient:   natsClient,
		logger:       logger,
		batchSize:    100,
		pollInterval: 5 * time.Second,
	}
}

// SetBatchSize sets the batch size for processing events
func (p *OutboxPublisher) SetBatchSize(size int) {
	if size > 0 && size <= 1000 {
		p.batchSize = size
	}
}

// SetPollInterval sets the polling interval for checking pending events
func (p *OutboxPublisher) SetPollInterval(interval time.Duration) {
	if interval >= 1*time.Second && interval <= 60*time.Second {
		p.pollInterval = interval
	}
}

// PublishEvent persists an event to the outbox
// The event will be published to NATS by the background worker
func (p *OutboxPublisher) PublishEvent(ctx context.Context, event interface{}, streamName, subject string) error {
	// Serialize event data
	eventData, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Extract aggregate information
	aggregateType, aggregateID := p.extractAggregateInfo(event)

	// Extract event type
	eventType := p.extractEventType(event)

	// Create outbox event
	outboxEvent := &OutboxEvent{
		ID:            domain.NewID(),
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		EventType:     eventType,
		EventData:     eventData,
		StreamName:    streamName,
		Subject:       subject,
		Status:        OutboxStatusPending,
		RetryCount:    0,
		CreatedAt:     domain.NewTimestamp(),
	}

	// Persist to outbox
	if err := p.outboxRepo.Create(ctx, outboxEvent); err != nil {
		if p.logger != nil {
			p.logger.Error("Failed to persist event to outbox",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "event_type", Value: eventType},
				domain.Field{Key: "stream", Value: streamName})
		}
		return fmt.Errorf("failed to persist event to outbox: %w", err)
	}

	if p.logger != nil {
		p.logger.Debug("Event persisted to outbox",
			domain.Field{Key: "event_id", Value: outboxEvent.ID},
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "stream", Value: streamName})
	}

	return nil
}

// StartBackgroundWorker starts the background worker that polls for pending events
// This should be called once at application startup
func (p *OutboxPublisher) StartBackgroundWorker(ctx context.Context) error {
	if p.logger != nil {
		p.logger.Info("Starting outbox publisher background worker",
			domain.Field{Key: "batch_size", Value: p.batchSize},
			domain.Field{Key: "poll_interval", Value: p.pollInterval.String()})
	}

	ticker := time.NewTicker(p.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if p.logger != nil {
				p.logger.Info("Stopping outbox publisher background worker")
			}
			return ctx.Err()

		case <-ticker.C:
			if err := p.processOutbox(ctx); err != nil {
				if p.logger != nil {
					p.logger.Error("Error processing outbox",
						domain.Field{Key: "error", Value: err.Error()})
				}
			}
		}
	}
}

// processOutbox fetches and publishes pending events
func (p *OutboxPublisher) processOutbox(ctx context.Context) error {
	// Fetch pending events
	events, err := p.outboxRepo.FindPending(ctx, p.batchSize)
	if err != nil {
		return fmt.Errorf("failed to fetch pending events: %w", err)
	}

	if len(events) == 0 {
		return nil
	}

	if p.logger != nil {
		p.logger.Debug("Processing outbox events",
			domain.Field{Key: "count", Value: len(events)})
	}

	// Process each event
	successCount := 0
	failureCount := 0

	for _, event := range events {
		if err := p.publishOutboxEvent(ctx, event); err != nil {
			failureCount++

			// Mark as failed with retry logic
			retryCount := event.RetryCount + 1
			maxRetries := 5

			if retryCount >= maxRetries {
				// Mark as permanently failed
				if markErr := p.outboxRepo.MarkAsFailed(ctx, event.ID, err.Error(), retryCount); markErr != nil {
					if p.logger != nil {
						p.logger.Error("Failed to mark event as failed",
							domain.Field{Key: "error", Value: markErr.Error()},
							domain.Field{Key: "event_id", Value: event.ID})
					}
				}

				if p.logger != nil {
					p.logger.Error("Event permanently failed after max retries",
						domain.Field{Key: "event_id", Value: event.ID},
						domain.Field{Key: "event_type", Value: event.EventType},
						domain.Field{Key: "retries", Value: retryCount},
						domain.Field{Key: "error", Value: err.Error()})
				}
			} else {
				// Mark for retry
				if markErr := p.outboxRepo.MarkAsFailed(ctx, event.ID, err.Error(), retryCount); markErr != nil {
					if p.logger != nil {
						p.logger.Error("Failed to update retry count",
							domain.Field{Key: "error", Value: markErr.Error()},
							domain.Field{Key: "event_id", Value: event.ID})
					}
				}

				if p.logger != nil {
					p.logger.Warn("Event publication failed, will retry",
						domain.Field{Key: "event_id", Value: event.ID},
						domain.Field{Key: "event_type", Value: event.EventType},
						domain.Field{Key: "retry_count", Value: retryCount},
						domain.Field{Key: "error", Value: err.Error()})
				}
			}
		} else {
			successCount++

			// Mark as published
			if markErr := p.outboxRepo.MarkAsPublished(ctx, event.ID); markErr != nil {
				if p.logger != nil {
					p.logger.Error("Failed to mark event as published",
						domain.Field{Key: "error", Value: markErr.Error()},
						domain.Field{Key: "event_id", Value: event.ID})
				}
			}
		}
	}

	if p.logger != nil {
		p.logger.Info("Outbox processing completed",
			domain.Field{Key: "total", Value: len(events)},
			domain.Field{Key: "successful", Value: successCount},
			domain.Field{Key: "failed", Value: failureCount})
	}

	return nil
}

// publishOutboxEvent publishes a single outbox event to NATS
func (p *OutboxPublisher) publishOutboxEvent(ctx context.Context, event *OutboxEvent) error {
	// Publish to NATS
	if len(event.Headers) > 0 {
		err := p.natsClient.PublishWithHeaders(ctx, event.StreamName, event.Subject, event.EventData, event.Headers)
		if err != nil {
			return fmt.Errorf("failed to publish event with headers: %w", err)
		}
	} else {
		err := p.natsClient.Publish(ctx, event.StreamName, event.Subject, event.EventData)
		if err != nil {
			return fmt.Errorf("failed to publish event: %w", err)
		}
	}

	if p.logger != nil {
		p.logger.Debug("Event published to NATS",
			domain.Field{Key: "event_id", Value: event.ID},
			domain.Field{Key: "event_type", Value: event.EventType},
			domain.Field{Key: "stream", Value: event.StreamName},
			domain.Field{Key: "subject", Value: event.Subject})
	}

	return nil
}

// CleanupOldEvents deletes old published/failed events from the outbox
// Should be called periodically to prevent outbox table growth
func (p *OutboxPublisher) CleanupOldEvents(ctx context.Context, retentionDays int) (int64, error) {
	if retentionDays <= 0 {
		return 0, fmt.Errorf("retention days must be positive")
	}

	beforeDate := time.Now().AddDate(0, 0, -retentionDays)
	deletedCount, err := p.outboxRepo.DeleteOlderThan(ctx, beforeDate)
	if err != nil {
		return 0, fmt.Errorf("failed to cleanup old events: %w", err)
	}

	if p.logger != nil {
		p.logger.Info("Old outbox events cleaned up",
			domain.Field{Key: "deleted_count", Value: deletedCount},
			domain.Field{Key: "retention_days", Value: retentionDays})
	}

	return deletedCount, nil
}

// Helper methods

func (p *OutboxPublisher) extractAggregateInfo(event interface{}) (string, domain.ID) {
	// Use type assertion to extract aggregate information
	// This can be enhanced based on your event structure conventions

	switch e := event.(type) {
	case interface{ GetScheduleID() domain.ID }:
		return "Schedule", e.GetScheduleID()
	case interface{ GetExecutionID() domain.ID }:
		return "Execution", e.GetExecutionID()
	default:
		return "Unknown", domain.ID{}
	}
}

func (p *OutboxPublisher) extractEventType(event interface{}) string {
	// Use type reflection to get event type name
	// This can be enhanced to use a more sophisticated naming convention

	switch event.(type) {
	default:
		return fmt.Sprintf("%T", event)
	}
}
