package application

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// RealtimeNotifier defines the interface for sending real-time notifications
// This interface works with the WebSocket hub's Message type
type RealtimeNotifier interface {
	BroadcastToTenant(tenantID domain.ID, message interface{})
	BroadcastToUser(tenantID, userID domain.ID, message interface{})
}

// InboxStore defines the interface for idempotent event processing.
// Implemented by inbox.Store.
type InboxStore interface {
	ProcessIdempotent(
		ctx context.Context,
		tenantID, messageID, handlerName, eventType string,
		payload json.RawMessage,
		handler func(ctx context.Context) error,
	) error
}

// backgroundRLSRunner runs a function inside a background RLS context scoped to a
// tenant. The concrete impl (repositories.BackgroundRLSRunner) owns the
// persistence driver, keeping this handler driver-free. Nil disables RLS-scoped
// background processing (fallback path).
type backgroundRLSRunner interface {
	RunInBackgroundRLS(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error
}

// ImportJobEventHandler handles import job domain events
type ImportJobEventHandler struct {
	orchestrator     *services.ImportOrchestrator
	realtimeNotifier RealtimeNotifier
	inboxStore       InboxStore
	logger           domain.Logger
	rlsRunner        backgroundRLSRunner // RLS-scoped runner for background operations
}

// NewImportJobEventHandler creates a new event handler
func NewImportJobEventHandler(
	orchestrator *services.ImportOrchestrator,
	realtimeNotifier RealtimeNotifier,
	inboxStore InboxStore,
	logger domain.Logger,
) *ImportJobEventHandler {
	return &ImportJobEventHandler{
		orchestrator:     orchestrator,
		realtimeNotifier: realtimeNotifier,
		inboxStore:       inboxStore,
		logger:           logger,
	}
}

// SetRLSRunner sets the RLS-scoped background runner for async operations.
// This enables proper tenant isolation for async import job processing.
func (h *ImportJobEventHandler) SetRLSRunner(runner backgroundRLSRunner) {
	h.rlsRunner = runner
}

// EventEnvelope wraps domain events in NATS messages
type EventEnvelope struct {
	EventID       domain.ID              `json:"event_id"`
	EventType     string                 `json:"event_type"`
	AggregateID   domain.ID              `json:"aggregate_id"`
	AggregateType string                 `json:"aggregate_type"`
	OccurredAt    time.Time              `json:"occurred_at"`
	UserID        domain.ID              `json:"user_id"`
	TenantID      domain.ID              `json:"tenant_id"`
	Payload       map[string]interface{} `json:"payload"`
	Version       string                 `json:"version"`
}

// HandleJobCreatedEvent handles the ImportJobCreatedEvent
// This triggers automatic async processing of the import job
func (h *ImportJobEventHandler) HandleJobCreatedEvent(ctx context.Context, eventData []byte) error {
	// First unwrap the event envelope
	var envelope EventEnvelope
	if err := json.Unmarshal(eventData, &envelope); err != nil {
		return fmt.Errorf("failed to unmarshal event envelope: %w", err)
	}

	// Then marshal and unmarshal the payload into the specific event type
	payloadBytes, err := json.Marshal(envelope.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	var event importDomain.ImportJobCreatedEvent
	if err := json.Unmarshal(payloadBytes, &event); err != nil {
		return fmt.Errorf("failed to unmarshal job created event: %w", err)
	}

	messageID := envelope.EventID.String()
	handlerName := "ImportJobEventHandler.HandleJobCreatedEvent"

	// Use inbox pattern for idempotent processing
	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.EventName(),
		payloadBytes,
		func(ctx context.Context) error {
			h.logger.Info("📥 Received ImportJobCreatedEvent",
				domain.Field{Key: "job_id", Value: event.JobID.String()},
				domain.Field{Key: "entity_type", Value: string(event.EntityType)},
				domain.Field{Key: "tenant_id", Value: event.TenantID.String()},
				domain.Field{Key: "total_rows", Value: event.TotalRows})

			// Skip processing if this is validate-only mode
			if event.ValidateOnly {
				h.logger.Info("⏭️  Skipping automatic processing for validate-only job",
					domain.Field{Key: "job_id", Value: event.JobID.String()})
				return nil
			}

			// Process the job in background goroutine with proper RLS context
			// NOTE: This runs asynchronously after the event is received
			// Extract tenant info for background RLS context
			tenantID := event.TenantID.String()
			jobID := event.JobID
			fileID := event.FileID
			tenantIDDomain := event.TenantID

			go func() {
				h.logger.Info("🚀 Starting automatic processing for job",
					domain.Field{Key: "job_id", Value: jobID.String()},
					domain.Field{Key: "tenant_id", Value: tenantID},
					domain.Field{Key: "file_id", Value: fileID.String()})

				startTime := time.Now()

				// Use RLS context for background database operations
				var processErr error
				if h.rlsRunner != nil {
					// Create background context with timeout
					bgCtx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
					defer cancel()

					// Run with proper RLS tenant isolation
					processErr = h.rlsRunner.RunInBackgroundRLS(bgCtx, tenantID,
						func(rlsCtx context.Context) error {
							return h.orchestrator.ProcessImportJob(rlsCtx, jobID, tenantIDDomain, fileID)
						})
				} else {
					// Fallback without RLS (may fail with RLS policies)
					bgCtx := context.Background()
					processErr = h.orchestrator.ProcessImportJob(bgCtx, jobID, tenantIDDomain, fileID)
				}

				if processErr != nil {
					h.logger.Error("❌ Failed to process import job",
						domain.Field{Key: "job_id", Value: jobID.String()},
						domain.Field{Key: "error", Value: processErr.Error()},
						domain.Field{Key: "duration", Value: time.Since(startTime).String()})

					// Send error notification
					h.sendErrorNotification(tenantIDDomain, jobID, processErr)
				} else {
					h.logger.Info("✅ Successfully processed import job",
						domain.Field{Key: "job_id", Value: jobID.String()},
						domain.Field{Key: "duration", Value: time.Since(startTime).String()})
				}
			}()

			return nil
		},
	)
}

// HandleJobStatusChangedEvent handles status change events
// Sends real-time notifications to the frontend via WebSocket
func (h *ImportJobEventHandler) HandleJobStatusChangedEvent(ctx context.Context, eventData []byte) error {
	// First unwrap the event envelope
	var envelope EventEnvelope
	if err := json.Unmarshal(eventData, &envelope); err != nil {
		return fmt.Errorf("failed to unmarshal event envelope: %w", err)
	}

	// Then marshal and unmarshal the payload into the specific event type
	payloadBytes, err := json.Marshal(envelope.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	var event importDomain.ImportJobStatusChangedEvent
	if err := json.Unmarshal(payloadBytes, &event); err != nil {
		return fmt.Errorf("failed to unmarshal status changed event: %w", err)
	}

	messageID := envelope.EventID.String()
	handlerName := "ImportJobEventHandler.HandleJobStatusChangedEvent"

	// Use inbox pattern for idempotent processing
	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.EventName(),
		payloadBytes,
		func(ctx context.Context) error {
			h.logger.Info("📊 Job status changed",
				domain.Field{Key: "job_id", Value: event.JobID.String()},
				domain.Field{Key: "old_status", Value: string(event.OldStatus)},
				domain.Field{Key: "new_status", Value: string(event.NewStatus)},
				domain.Field{Key: "progress", Value: fmt.Sprintf("%.1f%%", event.ProgressPercent)})

			// Send real-time notification to frontend via WebSocket
			if h.realtimeNotifier != nil {
				// Create WebSocket message
				message := map[string]interface{}{
					"id":        domain.NewID().String(),
					"type":      "event",
					"topic":     "import.job.status_changed",
					"timestamp": time.Now().Unix(),
					"data": map[string]interface{}{
						"job_id":           event.JobID.String(),
						"entity_type":      string(event.EntityType), // ✅ Frontend can filter by entity type
						"old_status":       string(event.OldStatus),
						"new_status":       string(event.NewStatus),
						"message":          event.Message,
						"tenant_id":        event.TenantID.String(),
						"total_rows":       event.TotalRows,
						"processed_rows":   event.ProcessedRows,
						"success_count":    event.SuccessCount,
						"failed_count":     event.FailedCount,
						"progress_percent": event.ProgressPercent,
					},
					"metadata": map[string]interface{}{
						"source":      "import",
						"priority":    getPriority(event.NewStatus),
						"entity_type": string(event.EntityType), // ✅ Also in metadata for quick access
					},
				}

				// Broadcast to the tenant (all users of the tenant can see import status)
				h.realtimeNotifier.BroadcastToTenant(event.TenantID, message)

				h.logger.Info("🔔 Real-time notification sent to tenant",
					domain.Field{Key: "tenant_id", Value: event.TenantID.String()},
					domain.Field{Key: "job_id", Value: event.JobID.String()},
					domain.Field{Key: "status", Value: string(event.NewStatus)})
			}

			return nil
		},
	)
}

// HandleJobCompletedEvent handles job completion events
// Sends final notification with summary statistics
func (h *ImportJobEventHandler) HandleJobCompletedEvent(ctx context.Context, eventData []byte) error {
	// First unwrap the event envelope
	var envelope EventEnvelope
	if err := json.Unmarshal(eventData, &envelope); err != nil {
		return fmt.Errorf("failed to unmarshal event envelope: %w", err)
	}

	// Then marshal and unmarshal the payload into the specific event type
	payloadBytes, err := json.Marshal(envelope.Payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	var event importDomain.ImportJobCompletedEvent
	if err := json.Unmarshal(payloadBytes, &event); err != nil {
		return fmt.Errorf("failed to unmarshal job completed event: %w", err)
	}

	messageID := envelope.EventID.String()
	handlerName := "ImportJobEventHandler.HandleJobCompletedEvent"

	// Use inbox pattern for idempotent processing
	return h.inboxStore.ProcessIdempotent(
		ctx,
		event.TenantID.String(),
		messageID,
		handlerName,
		event.EventName(),
		payloadBytes,
		func(ctx context.Context) error {
			h.logger.Info("🏁 Job completed",
				domain.Field{Key: "job_id", Value: event.JobID.String()},
				domain.Field{Key: "status", Value: string(event.Status)},
				domain.Field{Key: "total_rows", Value: event.TotalRows},
				domain.Field{Key: "success_count", Value: event.SuccessCount},
				domain.Field{Key: "failed_count", Value: event.FailedCount},
				domain.Field{Key: "skipped_count", Value: event.SkippedCount},
				domain.Field{Key: "duration_ms", Value: event.Duration})

			// Send completion notification
			if h.realtimeNotifier != nil {
				message := map[string]interface{}{
					"id":        domain.NewID().String(),
					"type":      "event",
					"topic":     "import.job.completed",
					"timestamp": time.Now().Unix(),
					"data": map[string]interface{}{
						"job_id":        event.JobID.String(),
						"entity_type":   string(event.EntityType),
						"status":        string(event.Status),
						"tenant_id":     event.TenantID.String(),
						"total_rows":    event.TotalRows,
						"success_count": event.SuccessCount,
						"failed_count":  event.FailedCount,
						"skipped_count": event.SkippedCount,
						"duration_ms":   event.Duration,
						"error_message": event.ErrorMessage,
					},
					"metadata": map[string]interface{}{
						"source":   "import",
						"priority": getPriority(event.Status),
					},
				}

				h.realtimeNotifier.BroadcastToTenant(event.TenantID, message)

				h.logger.Info("🔔 Completion notification sent to tenant",
					domain.Field{Key: "tenant_id", Value: event.TenantID.String()},
					domain.Field{Key: "job_id", Value: event.JobID.String()})
			}

			return nil
		},
	)
}

// HandleRecordProcessedEvent handles individual record processing events (optional, high-volume)
// This can be used for detailed tracking but may generate many events
func (h *ImportJobEventHandler) HandleRecordProcessedEvent(ctx context.Context, eventData []byte) error {
	// This event may be emitted either as a raw payload (legacy) or wrapped in an EventEnvelope.
	// Prefer envelope when present for consistency with other import events.
	var topLevel map[string]interface{}
	if err := json.Unmarshal(eventData, &topLevel); err != nil {
		return fmt.Errorf("failed to unmarshal record processed event: %w", err)
	}

	var event importDomain.ImportRecordProcessedEvent
	if payload, ok := topLevel["payload"]; ok {
		// Envelope path
		var envelope EventEnvelope
		if err := json.Unmarshal(eventData, &envelope); err != nil {
			return fmt.Errorf("failed to unmarshal event envelope: %w", err)
		}

		payloadBytes, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal envelope payload: %w", err)
		}
		if err := json.Unmarshal(payloadBytes, &event); err != nil {
			return fmt.Errorf("failed to unmarshal record processed payload: %w", err)
		}
	} else {
		// Legacy raw payload path
		if err := json.Unmarshal(eventData, &event); err != nil {
			return fmt.Errorf("failed to unmarshal record processed event: %w", err)
		}
	}

	// For high-volume imports, we may only log errors or specific actions
	if event.Action == importDomain.ImportActionFailed {
		h.logger.Warn("Record processing failed",
			domain.Field{Key: "job_id", Value: event.JobID.String()},
			domain.Field{Key: "row_number", Value: event.RowNumber},
			domain.Field{Key: "error_count", Value: event.ErrorCount})
	}

	// We typically don't send WebSocket notifications for every record
	// to avoid overwhelming the frontend. Progress updates are sent in batches
	// via HandleJobStatusChangedEvent

	return nil
}

// Helper methods

func (h *ImportJobEventHandler) sendErrorNotification(tenantID, jobID domain.ID, err error) {
	if h.realtimeNotifier == nil {
		return
	}

	message := map[string]interface{}{
		"id":        domain.NewID().String(),
		"type":      "error",
		"topic":     "import.job.failed",
		"timestamp": time.Now().Unix(),
		"data": map[string]interface{}{
			"job_id":        jobID.String(),
			"tenant_id":     tenantID.String(),
			"error_message": err.Error(),
		},
		"metadata": map[string]interface{}{
			"source":   "import",
			"priority": "high",
		},
	}

	h.realtimeNotifier.BroadcastToTenant(tenantID, message)
}

// getPriority determines the priority of the notification based on job status
func getPriority(status importDomain.ImportStatus) string {
	switch status {
	case importDomain.ImportStatusFailed:
		return "high"
	case importDomain.ImportStatusCompleted:
		return "medium"
	case importDomain.ImportStatusProcessing:
		return "low"
	default:
		return "low"
	}
}

// SubscribeToEvents subscribes the handler to relevant NATS subjects
// This should be called during application startup
func (h *ImportJobEventHandler) SubscribeToEvents(eventBus interface{}) error {
	// This is a placeholder for NATS subscription logic
	// In the actual implementation, this would:
	// 1. Subscribe to "import.job.created" subject
	// 2. Subscribe to "import.job.status_changed" subject
	// 3. Subscribe to "import.job.completed" subject
	// 4. Set up durable consumers with proper acknowledgment

	log.Println("ImportJobEventHandler subscribed to events")
	return nil
}
