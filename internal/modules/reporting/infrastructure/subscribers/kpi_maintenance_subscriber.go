package subscribers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	maintenanceDomain "maagi/internal/modules/maintenance/domain"
	reportingServices "maagi/internal/modules/reporting/application/services"
	"maagi/internal/shared/domain"

	"github.com/nats-io/nats.go"
)

// KPIMaintenanceSubscriber subscribes to maintenance work order events and updates KPIs
type KPIMaintenanceSubscriber struct {
	natsConn   *nats.Conn
	kpiTracker *reportingServices.KPITrackerService
	logger     domain.Logger
	subscriber *nats.Subscription
	isRunning  bool
}

// NewKPIMaintenanceSubscriber creates a new KPI maintenance event subscriber.
// The KPI tracker's pgx reader self-scopes tenant on the pool, so no GORM
// handle is needed for RLS.
func NewKPIMaintenanceSubscriber(
	natsConn *nats.Conn,
	kpiTracker *reportingServices.KPITrackerService,
	logger domain.Logger,
) *KPIMaintenanceSubscriber {
	return &KPIMaintenanceSubscriber{
		natsConn:   natsConn,
		kpiTracker: kpiTracker,
		logger:     logger,
		isRunning:  false,
	}
}

// Start starts the NATS subscriber
func (s *KPIMaintenanceSubscriber) Start(ctx context.Context) error {
	if s.isRunning {
		return fmt.Errorf("subscriber is already running")
	}

	s.logger.Info("Starting KPI maintenance event subscriber")

	// Subscribe to work order status changed events
	// This is the key event for tracking maintenance KPIs
	sub, err := s.natsConn.Subscribe(maintenanceDomain.EventTypeWorkOrderStatusChanged, s.handleWorkOrderStatusChangedMessage)
	if err != nil {
		return fmt.Errorf("failed to subscribe to %s: %w", maintenanceDomain.EventTypeWorkOrderStatusChanged, err)
	}

	// ALSO subscribe to maintenance request created events
	// This handles cases where work orders are NOT auto-created (approval required)
	// Without this, high-priority requests don't update KPI counts
	subMaintReq, err := s.natsConn.Subscribe(maintenanceDomain.EventTypeMaintenanceRequestCreated, s.handleMaintenanceRequestCreatedMessage)
	if err != nil {
		s.logger.Warn("Failed to subscribe to maintenance request created events",
			domain.Field{Key: "error", Value: err.Error()})
		// Continue with just work order subscription
	}

	s.subscriber = sub
	s.isRunning = true

	s.logger.Info("KPI maintenance event subscriber started",
		domain.Field{Key: "work_order_subject", Value: maintenanceDomain.EventTypeWorkOrderStatusChanged},
		domain.Field{Key: "maintenance_request_subject", Value: maintenanceDomain.EventTypeMaintenanceRequestCreated},
		domain.Field{Key: "subscription_id", Value: sub.Subject})

	// Store both subscriptions for cleanup
	if subMaintReq != nil {
		s.logger.Info("Also subscribed to maintenance request created events",
			domain.Field{Key: "subject", Value: subMaintReq.Subject})
	}

	return nil
}

// Stop stops the NATS subscriber
func (s *KPIMaintenanceSubscriber) Stop() error {
	if !s.isRunning {
		return fmt.Errorf("subscriber is not running")
	}

	s.logger.Info("Stopping KPI maintenance event subscriber")

	if s.subscriber != nil {
		if err := s.subscriber.Unsubscribe(); err != nil {
			s.logger.Error("Failed to unsubscribe from NATS",
				domain.Field{Key: "error", Value: err.Error()})
			return fmt.Errorf("failed to unsubscribe: %w", err)
		}
	}

	s.isRunning = false
	s.logger.Info("KPI maintenance event subscriber stopped")

	return nil
}

// handleWorkOrderStatusChangedMessage handles incoming work order status changed messages from NATS
func (s *KPIMaintenanceSubscriber) handleWorkOrderStatusChangedMessage(msg *nats.Msg) {
	startTime := time.Now()

	s.logger.Debug("Received work order status changed message from NATS",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "message_size", Value: len(msg.Data)})

	// Create context with timeout for processing
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Parse the message as an event envelope (matching the NATS event bus format)
	var eventEnvelope struct {
		EventID       string                 `json:"event_id"`
		EventType     string                 `json:"event_type"`
		AggregateID   string                 `json:"aggregate_id"`
		AggregateType string                 `json:"aggregate_type"`
		OccurredAt    time.Time              `json:"occurred_at"`
		UserID        string                 `json:"user_id"`
		TenantID      string                 `json:"tenant_id"`
		Payload       map[string]interface{} `json:"payload"`
		Version       string                 `json:"version"`
	}

	if err := json.Unmarshal(msg.Data, &eventEnvelope); err != nil {
		s.logger.Error("Failed to unmarshal event envelope",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "message_data", Value: string(msg.Data)})
		return
	}

	// Validate event type
	if eventEnvelope.EventType != maintenanceDomain.EventTypeWorkOrderStatusChanged {
		s.logger.Warn("Received unexpected event type",
			domain.Field{Key: "expected", Value: maintenanceDomain.EventTypeWorkOrderStatusChanged},
			domain.Field{Key: "received", Value: eventEnvelope.EventType})
		return
	}

	// Extract tenant ID
	tenantID, err := domain.ParseID(eventEnvelope.TenantID)
	if err != nil {
		s.logger.Error("Failed to parse tenant ID",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: eventEnvelope.TenantID})
		return
	}

	// Extract old and new status from payload
	payload := eventEnvelope.Payload
	oldStatusStr, _ := payload["old_status"].(string)
	newStatusStr, _ := payload["new_status"].(string)
	changeReason, _ := payload["change_reason"].(string)
	workOrderID, _ := payload["work_order_id"].(string)

	s.logger.Info("Processing work order status change for KPI tracking",
		domain.Field{Key: "work_order_id", Value: workOrderID},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "old_status", Value: oldStatusStr},
		domain.Field{Key: "new_status", Value: newStatusStr},
		domain.Field{Key: "change_reason", Value: changeReason})

	// Track maintenance count for old status (if not empty)
	// This updates the count for the status the work order is moving AWAY from
	if oldStatusStr != "" {
		// The KPI tracker's pgx reader self-scopes tenant (database.InTenantTx on the
		// pool), so no outer RLS context is needed.
		err := s.kpiTracker.TrackMaintenanceCount(ctx, tenantID, oldStatusStr, changeReason)
		if err != nil {
			s.logger.Error("Failed to track old status maintenance count",
				domain.Field{Key: "work_order_id", Value: workOrderID},
				domain.Field{Key: "status", Value: oldStatusStr},
				domain.Field{Key: "error", Value: err.Error()})
			// Continue processing - don't fail the whole operation
		}
	}

	// Track maintenance count for new status
	// This updates the count for the status the work order is moving TO
	// Tracker self-scopes tenant (see above).
	err = s.kpiTracker.TrackMaintenanceCount(ctx, tenantID, newStatusStr, changeReason)
	if err != nil {
		s.logger.Error("Failed to track new status maintenance count",
			domain.Field{Key: "work_order_id", Value: workOrderID},
			domain.Field{Key: "status", Value: newStatusStr},
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	processingTime := time.Since(startTime)
	s.logger.Info("Successfully processed work order status change for KPI tracking",
		domain.Field{Key: "work_order_id", Value: workOrderID},
		domain.Field{Key: "old_status", Value: oldStatusStr},
		domain.Field{Key: "new_status", Value: newStatusStr},
		domain.Field{Key: "processing_time_ms", Value: processingTime.Milliseconds()})
}

// handleMaintenanceRequestCreatedMessage handles incoming maintenance request created messages from NATS
// This ensures KPI tracking works even for requests that don't auto-create work orders (e.g., approval required)
func (s *KPIMaintenanceSubscriber) handleMaintenanceRequestCreatedMessage(msg *nats.Msg) {
	startTime := time.Now()

	s.logger.Debug("Received maintenance request created message from NATS",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "message_size", Value: len(msg.Data)})

	// Create context with timeout for processing
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Parse the message as an event envelope (matching the NATS event bus format)
	var eventEnvelope struct {
		EventID       string                 `json:"event_id"`
		EventType     string                 `json:"event_type"`
		AggregateID   string                 `json:"aggregate_id"`
		AggregateType string                 `json:"aggregate_type"`
		OccurredAt    time.Time              `json:"occurred_at"`
		UserID        string                 `json:"user_id"`
		TenantID      string                 `json:"tenant_id"`
		Payload       map[string]interface{} `json:"payload"`
		Version       string                 `json:"version"`
	}

	if err := json.Unmarshal(msg.Data, &eventEnvelope); err != nil {
		s.logger.Error("Failed to unmarshal maintenance request created event envelope",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "message_data", Value: string(msg.Data)})
		return
	}

	// Validate event type
	if eventEnvelope.EventType != maintenanceDomain.EventTypeMaintenanceRequestCreated {
		s.logger.Warn("Received unexpected event type in maintenance request handler",
			domain.Field{Key: "expected", Value: maintenanceDomain.EventTypeMaintenanceRequestCreated},
			domain.Field{Key: "received", Value: eventEnvelope.EventType})
		return
	}

	// Extract tenant ID
	tenantID, err := domain.ParseID(eventEnvelope.TenantID)
	if err != nil {
		s.logger.Error("Failed to parse tenant ID from maintenance request event",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: eventEnvelope.TenantID})
		return
	}

	// Extract maintenance request details from payload
	payload := eventEnvelope.Payload
	requestID, _ := payload["maintenance_request_id"].(string)
	priority, _ := payload["priority"].(string)

	s.logger.Info("Processing maintenance request created event for KPI tracking",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "tenant_id", Value: tenantID.String()},
		domain.Field{Key: "priority", Value: priority})

	// Track maintenance count for "submitted" status
	// New maintenance requests start in "submitted" status by default
	// This ensures the count updates for ALL maintenance requests from all sources
	// Tracker self-scopes tenant (see above).
	err = s.kpiTracker.TrackMaintenanceCount(ctx, tenantID, "submitted", "maintenance_request_created")
	if err != nil {
		s.logger.Error("Failed to track maintenance request count",
			domain.Field{Key: "request_id", Value: requestID},
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	processingTime := time.Since(startTime)
	s.logger.Info("Successfully processed maintenance request created event for KPI tracking",
		domain.Field{Key: "request_id", Value: requestID},
		domain.Field{Key: "status", Value: "submitted"},
		domain.Field{Key: "processing_time_ms", Value: processingTime.Milliseconds()})
}

// IsRunning returns whether the subscriber is currently running
func (s *KPIMaintenanceSubscriber) IsRunning() bool {
	return s.isRunning
}

// GetSubscriptionInfo returns information about the current subscription
func (s *KPIMaintenanceSubscriber) GetSubscriptionInfo() map[string]interface{} {
	info := map[string]interface{}{
		"is_running": s.isRunning,
		"subject":    maintenanceDomain.EventTypeWorkOrderStatusChanged,
	}

	if s.subscriber != nil {
		info["subscription_subject"] = s.subscriber.Subject
		info["is_valid"] = s.subscriber.IsValid()

		// Get subscription stats if available
		if delivered, err := s.subscriber.Delivered(); err == nil {
			info["messages_delivered"] = delivered
		}
		if pending, _, err := s.subscriber.Pending(); err == nil {
			info["messages_pending"] = pending
		}
		if dropped, err := s.subscriber.Dropped(); err == nil {
			info["messages_dropped"] = dropped
		}
	}

	return info
}
