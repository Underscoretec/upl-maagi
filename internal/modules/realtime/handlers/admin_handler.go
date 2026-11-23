package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	"maagi/internal/modules/realtime/hub"
	"maagi/internal/shared/domain"
)

// AdminHandler handles admin dashboard specific real-time events
type AdminHandler struct {
	hub        *hub.Hub
	natsConn   *nats.Conn
	jsContext  nats.JetStreamContext
	logger     domain.Logger

	// Health metrics integration
	healthMetricsStream   *nats.Subscription
	tenantEventsStream    *nats.Subscription
	systemAlertsStream    *nats.Subscription
}

// AdminHandlerConfig holds configuration for admin handler
type AdminHandlerConfig struct {
	Hub      *hub.Hub
	NATSConn *nats.Conn
	Logger   domain.Logger
}

// NewAdminHandler creates a new admin handler
func NewAdminHandler(cfg AdminHandlerConfig) (*AdminHandler, error) {
	if cfg.Hub == nil {
		return nil, fmt.Errorf("hub is required")
	}
	if cfg.NATSConn == nil {
		return nil, fmt.Errorf("NATS connection is required")
	}
	if cfg.Logger == nil {
		return nil, fmt.Errorf("logger is required")
	}

	js, err := cfg.NATSConn.JetStream()
	if err != nil {
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	handler := &AdminHandler{
		hub:       cfg.Hub,
		natsConn:  cfg.NATSConn,
		jsContext: js,
		logger:    cfg.Logger,
	}

	return handler, nil
}

// Start initializes the admin handler and sets up event streaming
func (h *AdminHandler) Start(ctx context.Context) error {
	// NOTE: NATS subscriptions for admin events (health_metric.>, tenant.>,
	// system_health.>) are handled by the Hub (websocket_hub.go) which already
	// subscribes to these subjects and broadcasts transformed events to WebSocket
	// clients. The AdminHandler no longer creates its own subscriptions to avoid
	// duplicate event delivery.
	//
	// The AdminHandler's transformation and helper methods remain available for
	// direct invocation if needed.

	h.logger.Info("Admin handler started successfully")
	return nil
}

// setupHealthMetricsStreaming sets up real-time health metrics streaming
func (h *AdminHandler) setupHealthMetricsStreaming(ctx context.Context) error {
	// Subscribe to health metric events
	sub, err := h.natsConn.Subscribe("health_metric.>", func(msg *nats.Msg) {
		h.handleHealthMetricEvent(msg)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to health metrics: %w", err)
	}
	h.healthMetricsStream = sub

	// Subscribe to service health events
	_, err = h.natsConn.Subscribe("service_health.>", func(msg *nats.Msg) {
		h.handleServiceHealthEvent(msg)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to service health: %w", err)
	}

	h.logger.Info("Health metrics streaming setup complete")
	return nil
}

// setupTenantEventsStreaming sets up tenant management events streaming
func (h *AdminHandler) setupTenantEventsStreaming(ctx context.Context) error {
	sub, err := h.natsConn.Subscribe("tenant.>", func(msg *nats.Msg) {
		h.handleTenantEvent(msg)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to tenant events: %w", err)
	}
	h.tenantEventsStream = sub

	h.logger.Info("Tenant events streaming setup complete")
	return nil
}

// setupSystemAlertsStreaming sets up system-wide alerts streaming
func (h *AdminHandler) setupSystemAlertsStreaming(ctx context.Context) error {
	sub, err := h.natsConn.Subscribe("system_health.>", func(msg *nats.Msg) {
		h.handleSystemAlertEvent(msg)
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to system alerts: %w", err)
	}
	h.systemAlertsStream = sub

	h.logger.Info("System alerts streaming setup complete")
	return nil
}

// handleHealthMetricEvent processes health metric events for admin dashboard
func (h *AdminHandler) handleHealthMetricEvent(msg *nats.Msg) {
	var eventData map[string]interface{}
	if err := json.Unmarshal(msg.Data, &eventData); err != nil {
		h.logger.Error("Failed to unmarshal health metric event",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	// Transform to admin dashboard format
	adminEvent := h.transformHealthMetricEvent(msg.Subject, eventData)

	// Broadcast to admin clients
	h.broadcastToAdminClients(adminEvent)

	// Log for monitoring
	h.logger.Info("Health metric event processed for admin dashboard",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "metric_name", Value: eventData["metric_name"]},
		domain.Field{Key: "service_name", Value: eventData["service_name"]})
}

// handleServiceHealthEvent processes service health events
func (h *AdminHandler) handleServiceHealthEvent(msg *nats.Msg) {
	var eventData map[string]interface{}
	if err := json.Unmarshal(msg.Data, &eventData); err != nil {
		h.logger.Error("Failed to unmarshal service health event",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	// Transform to admin dashboard format
	adminEvent := h.transformServiceHealthEvent(msg.Subject, eventData)

	// Broadcast to admin clients
	h.broadcastToAdminClients(adminEvent)

	h.logger.Info("Service health event processed for admin dashboard",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "service_name", Value: eventData["service_name"]})
}

// handleTenantEvent processes tenant management events
func (h *AdminHandler) handleTenantEvent(msg *nats.Msg) {
	var eventData map[string]interface{}
	if err := json.Unmarshal(msg.Data, &eventData); err != nil {
		h.logger.Error("Failed to unmarshal tenant event",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	// Transform to admin dashboard format
	adminEvent := h.transformTenantEvent(msg.Subject, eventData)

	// Broadcast to admin clients
	h.broadcastToAdminClients(adminEvent)

	h.logger.Info("Tenant event processed for admin dashboard",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "tenant_name", Value: eventData["tenant_name"]})
}

// handleSystemAlertEvent processes system-wide alert events
func (h *AdminHandler) handleSystemAlertEvent(msg *nats.Msg) {
	var eventData map[string]interface{}
	if err := json.Unmarshal(msg.Data, &eventData); err != nil {
		h.logger.Error("Failed to unmarshal system alert event",
			domain.Field{Key: "error", Value: err.Error()})
		return
	}

	// Transform to admin dashboard format
	adminEvent := h.transformSystemAlertEvent(msg.Subject, eventData)

	// Broadcast to admin clients with high priority
	h.broadcastToAdminClientsWithPriority(adminEvent, "high")

	h.logger.Info("System alert event processed for admin dashboard",
		domain.Field{Key: "subject", Value: msg.Subject},
		domain.Field{Key: "alert_level", Value: eventData["alert_level"]})
}

// transformHealthMetricEvent transforms health metric events for admin dashboard
func (h *AdminHandler) transformHealthMetricEvent(subject string, eventData map[string]interface{}) *hub.Message {
	// Determine WebSocket topic based on event type
	var topic string
	switch {
	case contains(subject, "recorded"):
		topic = "admin.health.metrics.recorded"
	case contains(subject, "threshold_breached"):
		topic = "admin.health.metrics.threshold_breached"
	case contains(subject, "recovered"):
		topic = "admin.health.metrics.recovered"
	default:
		topic = "admin.health.metrics.updated"
	}

	// Enhance event data for admin dashboard
	enhancedData := map[string]interface{}{
		"original_event": eventData,
		"dashboard_display": map[string]interface{}{
			"service_name":    eventData["service_name"],
			"metric_name":     eventData["metric_name"],
			"value":          eventData["value"],
			"status":         eventData["status"],
			"timestamp":      time.Now().Unix(),
		},
	}

	// Add threshold breach specific data
	if thresholdValue, exists := eventData["threshold_value"]; exists {
		enhancedData["dashboard_display"].(map[string]interface{})["threshold_value"] = thresholdValue
		enhancedData["dashboard_display"].(map[string]interface{})["breach_severity"] =
			h.calculateBreachSeverity(eventData)
	}

	return &hub.Message{
		ID:        domain.NewID().String(),
		Type:      hub.MessageTypeEvent,
		Topic:     topic,
		Data:      enhancedData,
		Timestamp: time.Now().Unix(),
		Metadata: map[string]interface{}{
			"source":        "health_metrics",
			"event_type":    "health_metric",
			"is_admin_event": true,
			"priority":      h.getHealthEventPriority(subject, eventData),
		},
	}
}

// transformServiceHealthEvent transforms service health events for admin dashboard
func (h *AdminHandler) transformServiceHealthEvent(subject string, eventData map[string]interface{}) *hub.Message {
	enhancedData := map[string]interface{}{
		"original_event": eventData,
		"dashboard_display": map[string]interface{}{
			"service_name":    eventData["service_name"],
			"overall_status":  eventData["overall_status"],
			"health_score":    eventData["health_score"],
			"checks_total":    eventData["checks_total"],
			"checks_passing":  eventData["checks_passing"],
			"checks_failing":  eventData["checks_failing"],
			"timestamp":       time.Now().Unix(),
		},
	}

	return &hub.Message{
		ID:        domain.NewID().String(),
		Type:      hub.MessageTypeEvent,
		Topic:     "admin.health.services.updated",
		Data:      enhancedData,
		Timestamp: time.Now().Unix(),
		Metadata: map[string]interface{}{
			"source":         "service_health",
			"event_type":     "service_health",
			"is_admin_event": true,
			"priority":       "medium",
		},
	}
}

// transformTenantEvent transforms tenant events for admin dashboard
func (h *AdminHandler) transformTenantEvent(subject string, eventData map[string]interface{}) *hub.Message {
	// Determine WebSocket topic based on event type
	var topic string
	switch {
	case contains(subject, "created"):
		topic = "admin.tenant.created"
	case contains(subject, "onboarding.step_completed"):
		topic = "admin.tenant.onboarding.step_completed"
	case contains(subject, "onboarding.completed"):
		topic = "admin.tenant.onboarding.completed"
	case contains(subject, "activated"):
		topic = "admin.tenant.status.activated"
	case contains(subject, "suspended"):
		topic = "admin.tenant.status.suspended"
	case contains(subject, "deleted"):
		topic = "admin.tenant.deleted"
	default:
		topic = "admin.tenant.updated"
	}

	enhancedData := map[string]interface{}{
		"original_event": eventData,
		"dashboard_display": map[string]interface{}{
			"tenant_id":    eventData["aggregate_id"],
			"tenant_name":  eventData["tenant_name"],
			"event_type":   h.extractTenantEventType(subject),
			"timestamp":    time.Now().Unix(),
		},
	}

	// Add onboarding specific data
	if step, exists := eventData["step"]; exists {
		enhancedData["dashboard_display"].(map[string]interface{})["onboarding_step"] = step
		enhancedData["dashboard_display"].(map[string]interface{})["current_stage"] = eventData["current_stage"]
	}

	return &hub.Message{
		ID:        domain.NewID().String(),
		Type:      hub.MessageTypeEvent,
		Topic:     topic,
		Data:      enhancedData,
		Timestamp: time.Now().Unix(),
		Metadata: map[string]interface{}{
			"source":         "tenant_management",
			"event_type":     "tenant",
			"is_admin_event": true,
			"priority":       h.getTenantEventPriority(subject),
		},
	}
}

// transformSystemAlertEvent transforms system alerts for admin dashboard
func (h *AdminHandler) transformSystemAlertEvent(subject string, eventData map[string]interface{}) *hub.Message {
	enhancedData := map[string]interface{}{
		"original_event": eventData,
		"dashboard_display": map[string]interface{}{
			"alert_level":        eventData["alert_level"],
			"affected_services":  eventData["affected_services"],
			"alert_message":      eventData["alert_message"],
			"metrics_count":      eventData["metrics_count"],
			"timestamp":          time.Now().Unix(),
			"requires_action":    h.requiresImmediateAction(eventData),
		},
	}

	return &hub.Message{
		ID:        domain.NewID().String(),
		Type:      hub.MessageTypeEvent,
		Topic:     "admin.system.health.alert",
		Data:      enhancedData,
		Timestamp: time.Now().Unix(),
		Metadata: map[string]interface{}{
			"source":         "system_health",
			"event_type":     "system_alert",
			"is_admin_event": true,
			"priority":       eventData["alert_level"], // critical, warning, info
			"urgent":         eventData["alert_level"] == "critical",
		},
	}
}

// broadcastToAdminClients broadcasts messages only to admin clients
func (h *AdminHandler) broadcastToAdminClients(message *hub.Message) {
	// Use the hub's broadcast mechanism but the message will only reach
	// admin clients due to topic-based filtering in client authorization
	h.hub.BroadcastToTenant(domain.ID{}, message) // Empty tenant ID for system-wide
}

// broadcastToAdminClientsWithPriority broadcasts with priority metadata
func (h *AdminHandler) broadcastToAdminClientsWithPriority(message *hub.Message, priority string) {
	if message.Metadata == nil {
		message.Metadata = make(map[string]interface{})
	}
	message.Metadata["priority"] = priority
	message.Metadata["urgent"] = priority == "critical" || priority == "high"

	h.broadcastToAdminClients(message)
}

// Helper functions

func contains(str, substr string) bool {
	return len(str) > 0 && len(substr) > 0 &&
		   (str == substr || (len(str) > len(substr) &&
		   (str[:len(substr)] == substr || str[len(str)-len(substr):] == substr ||
		   str[len(str)-len(substr)-1:len(str)-1] == substr)))
}

func (h *AdminHandler) calculateBreachSeverity(eventData map[string]interface{}) string {
	newStatus, ok := eventData["new_status"].(string)
	if !ok {
		return "unknown"
	}

	switch newStatus {
	case "critical", "unhealthy":
		return "critical"
	case "warning", "degraded":
		return "warning"
	case "healthy":
		return "info"
	default:
		return "warning"
	}
}

func (h *AdminHandler) getHealthEventPriority(subject string, eventData map[string]interface{}) string {
	if contains(subject, "threshold_breached") {
		if newStatus, ok := eventData["new_status"].(string); ok {
			if newStatus == "critical" || newStatus == "unhealthy" {
				return "critical"
			}
		}
		return "high"
	}
	if contains(subject, "recovered") {
		return "medium"
	}
	return "low"
}

func (h *AdminHandler) getTenantEventPriority(subject string) string {
	switch {
	case contains(subject, "created"), contains(subject, "deleted"), contains(subject, "suspended"):
		return "high"
	case contains(subject, "onboarding.completed"), contains(subject, "activated"):
		return "medium"
	default:
		return "low"
	}
}

func (h *AdminHandler) extractTenantEventType(subject string) string {
	switch {
	case contains(subject, "created"):
		return "creation"
	case contains(subject, "onboarding"):
		if contains(subject, "step_completed") {
			return "onboarding_step"
		} else if contains(subject, "completed") {
			return "onboarding_complete"
		}
		return "onboarding"
	case contains(subject, "activated"):
		return "activation"
	case contains(subject, "suspended"):
		return "suspension"
	case contains(subject, "deleted"):
		return "deletion"
	default:
		return "update"
	}
}

func (h *AdminHandler) requiresImmediateAction(eventData map[string]interface{}) bool {
	alertLevel, ok := eventData["alert_level"].(string)
	if !ok {
		return false
	}
	return alertLevel == "critical"
}

// Stop gracefully shuts down the admin handler
func (h *AdminHandler) Stop() error {
	if h.healthMetricsStream != nil {
		h.healthMetricsStream.Unsubscribe()
	}
	if h.tenantEventsStream != nil {
		h.tenantEventsStream.Unsubscribe()
	}
	if h.systemAlertsStream != nil {
		h.systemAlertsStream.Unsubscribe()
	}

	h.logger.Info("Admin handler stopped")
	return nil
}