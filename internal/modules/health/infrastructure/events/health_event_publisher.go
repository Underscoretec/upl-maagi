package events

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"maagi/internal/shared/domain"
)

// HealthEventPublisher publishes health-related events to NATS JetStream
type HealthEventPublisher struct {
	js     jetstream.JetStream
	logger *slog.Logger
	config EventConfig
}

// EventConfig contains NATS JetStream configuration for health events
type EventConfig struct {
	StreamName      string        `json:"stream_name"`
	Subject         string        `json:"subject"`
	DurableName     string        `json:"durable_name"`
	PublishTimeout  time.Duration `json:"publish_timeout"`
	MaxPendingMsgs  int           `json:"max_pending_msgs"`
	RetentionPolicy string        `json:"retention_policy"`
}

// NewHealthEventPublisher creates a new health event publisher
func NewHealthEventPublisher(nc *nats.Conn, config EventConfig, logger *slog.Logger) (*HealthEventPublisher, error) {
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	publisher := &HealthEventPublisher{
		js:     js,
		logger: logger,
		config: config,
	}

	// Initialize stream if it doesn't exist
	if err := publisher.initializeStream(); err != nil {
		return nil, fmt.Errorf("failed to initialize stream: %w", err)
	}

	return publisher, nil
}

// PublishEvent publishes a single domain event
func (p *HealthEventPublisher) PublishEvent(ctx context.Context, event domain.DomainEvent) error {
	return p.publishEvent(ctx, event)
}

// PublishEvents publishes multiple domain events
func (p *HealthEventPublisher) PublishEvents(ctx context.Context, events []domain.DomainEvent) error {
	if len(events) == 0 {
		return nil
	}

	p.logger.Info("Publishing health events to NATS",
		"count", len(events),
		"stream", p.config.StreamName)

	for i, event := range events {
		if err := p.publishEvent(ctx, event); err != nil {
			p.logger.Error("Failed to publish event",
				"event_index", i,
				"event_type", event.GetEventType(),
				"event_id", event.GetEventID(),
				"error", err)
			return fmt.Errorf("failed to publish event %d: %w", i, err)
		}
	}

	p.logger.Info("Successfully published health events",
		"count", len(events))

	return nil
}

// publishEvent publishes a single event to JetStream
func (p *HealthEventPublisher) publishEvent(ctx context.Context, event domain.DomainEvent) error {
	// Create event envelope with metadata
	envelope := EventEnvelope{
		EventID:       event.GetEventID().String(),
		EventType:     event.GetEventType(),
		AggregateID:   event.GetAggregateID().String(),
		AggregateType: event.GetAggregateType(),
		OccurredAt:    event.GetOccurredAt(),
		UserID:        event.GetUserID().String(),
		TenantID:      event.GetTenantID().String(),
		Payload:       event.GetPayload(),
		Version:       "1.0",
		Source:        "health-service",
	}

	// Serialize event
	eventData, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Create message headers
	headers := nats.Header{
		"event-type":     []string{event.GetEventType()},
		"event-id":       []string{event.GetEventID().String()},
		"aggregate-type": []string{event.GetAggregateType()},
		"tenant-id":      []string{event.GetTenantID().String()},
		"content-type":   []string{"application/json"},
		"timestamp":      []string{event.GetOccurredAt().Format(time.RFC3339)},
	}

	// Determine subject based on event type
	subject := p.getSubjectForEvent(event)

	// Create NATS message
	msg := &nats.Msg{
		Subject: subject,
		Header:  headers,
		Data:    eventData,
	}

	// Publish with timeout
	publishCtx, cancel := context.WithTimeout(ctx, p.config.PublishTimeout)
	defer cancel()

	ack, err := p.js.PublishMsg(publishCtx, msg)
	if err != nil {
		return fmt.Errorf("failed to publish message to JetStream: %w", err)
	}

	p.logger.Debug("Published event to NATS",
		"event_type", event.GetEventType(),
		"event_id", event.GetEventID(),
		"subject", subject,
		"stream_seq", ack.Sequence,
		"duplicate", ack.Duplicate)

	return nil
}

// getSubjectForEvent determines the NATS subject for an event
func (p *HealthEventPublisher) getSubjectForEvent(event domain.DomainEvent) string {
	// Base subject pattern: health.{event_category}.{event_action}
	// Examples:
	// - health.metric.recorded
	// - health.metric.threshold_breached
	// - health.service.status_changed
	// - health.system.alert

	eventType := event.GetEventType()

	// Map event types to subjects
	subjectMap := map[string]string{
		"health_metric.recorded":         "health.metric.recorded",
		"health_metric.threshold_breached": "health.metric.threshold_breached",
		"health_metric.recovered":        "health.metric.recovered",
		"service_health.updated":         "health.service.status_changed",
		"system_health.alert":            "health.system.alert",
		"health_check.completed":         "health.system.check_completed",
		"health_dashboard.accessed":      "health.dashboard.accessed",
	}

	if subject, exists := subjectMap[eventType]; exists {
		return subject
	}

	// Fallback to generic health subject
	return "health.events.generic"
}

// initializeStream creates the JetStream stream if it doesn't exist
func (p *HealthEventPublisher) initializeStream() error {
	streamConfig := jetstream.StreamConfig{
		Name:        p.config.StreamName,
		Description: "Health monitoring events stream",
		Subjects:    []string{"health.>"},
		Retention:   jetstream.WorkQueuePolicy,
		MaxAge:      24 * time.Hour, // Retain events for 24 hours
		MaxBytes:    100 * 1024 * 1024, // 100MB max
		MaxMsgs:     1000000, // 1M messages max
		Storage:     jetstream.FileStorage,
		Replicas:    1,
		Discard:     jetstream.DiscardOld,
	}

	// Set retention policy from config
	switch p.config.RetentionPolicy {
	case "interest":
		streamConfig.Retention = jetstream.InterestPolicy
	case "limits":
		streamConfig.Retention = jetstream.LimitsPolicy
	default:
		streamConfig.Retention = jetstream.WorkQueuePolicy
	}

	// Try to get existing stream
	stream, err := p.js.Stream(context.Background(), p.config.StreamName)
	if err != nil {
		// Stream doesn't exist, create it
		stream, err = p.js.CreateStream(context.Background(), streamConfig)
		if err != nil {
			return fmt.Errorf("failed to create stream: %w", err)
		}
		p.logger.Info("Created JetStream stream",
			"stream", p.config.StreamName,
			"subjects", streamConfig.Subjects)
	} else {
		// Stream exists, update if needed
		currentConfig := stream.CachedInfo().Config
		if !p.streamConfigEqual(currentConfig, streamConfig) {
			_, err = p.js.UpdateStream(context.Background(), streamConfig)
			if err != nil {
				p.logger.Warn("Failed to update stream config", "error", err)
			} else {
				p.logger.Info("Updated JetStream stream config",
					"stream", p.config.StreamName)
			}
		}
	}

	return nil
}

// streamConfigEqual compares two stream configurations
func (p *HealthEventPublisher) streamConfigEqual(current, desired jetstream.StreamConfig) bool {
	return current.Name == desired.Name &&
		current.Retention == desired.Retention &&
		current.MaxAge == desired.MaxAge &&
		current.MaxBytes == desired.MaxBytes &&
		len(current.Subjects) == len(desired.Subjects)
}

// EventEnvelope wraps domain events with additional metadata for NATS
type EventEnvelope struct {
	EventID       string      `json:"event_id"`
	EventType     string      `json:"event_type"`
	AggregateID   string      `json:"aggregate_id"`
	AggregateType string      `json:"aggregate_type"`
	OccurredAt    time.Time   `json:"occurred_at"`
	UserID        string      `json:"user_id"`
	TenantID      string      `json:"tenant_id"`
	Payload       interface{} `json:"payload"`
	Version       string      `json:"version"`
	Source        string      `json:"source"`
}

// HealthEventSubscriber subscribes to health events from NATS JetStream
type HealthEventSubscriber struct {
	js       jetstream.JetStream
	logger   *slog.Logger
	config   EventConfig
	handlers map[string]EventHandler
}

// EventHandler handles specific event types
type EventHandler func(ctx context.Context, event EventEnvelope) error

// NewHealthEventSubscriber creates a new health event subscriber
func NewHealthEventSubscriber(nc *nats.Conn, config EventConfig, logger *slog.Logger) (*HealthEventSubscriber, error) {
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, fmt.Errorf("failed to create JetStream context: %w", err)
	}

	return &HealthEventSubscriber{
		js:       js,
		logger:   logger,
		config:   config,
		handlers: make(map[string]EventHandler),
	}, nil
}

// RegisterHandler registers an event handler for a specific event type
func (s *HealthEventSubscriber) RegisterHandler(eventType string, handler EventHandler) {
	s.handlers[eventType] = handler
	s.logger.Info("Registered event handler",
		"event_type", eventType)
}

// StartSubscription starts consuming events from the stream
func (s *HealthEventSubscriber) StartSubscription(ctx context.Context) error {
	consumerConfig := jetstream.ConsumerConfig{
		Name:           s.config.DurableName,
		Durable:        s.config.DurableName,
		Description:    "Health events consumer",
		FilterSubjects: []string{"health.>"},
		AckPolicy:      jetstream.AckExplicitPolicy,
		ReplayPolicy:   jetstream.ReplayInstantPolicy,
		MaxDeliver:     3,
		AckWait:        30 * time.Second,
		MaxAckPending:  s.config.MaxPendingMsgs,
	}

	// Create or get consumer
	consumer, err := s.js.CreateOrUpdateConsumer(ctx, s.config.StreamName, consumerConfig)
	if err != nil {
		return fmt.Errorf("failed to create consumer: %w", err)
	}

	// Start consuming messages
	_, err = consumer.Consume(s.handleMessage, jetstream.ConsumeErrHandler(func(consumeCtx jetstream.ConsumeContext, err error) {
		s.logger.Error("Error consuming messages", "error", err)
	}))

	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	s.logger.Info("Started health event subscription",
		"stream", s.config.StreamName,
		"consumer", s.config.DurableName)

	// Keep running until context is cancelled
	<-ctx.Done()
	return ctx.Err()
}

// handleMessage processes incoming messages
func (s *HealthEventSubscriber) handleMessage(msg jetstream.Msg) {
	// Parse event envelope
	var envelope EventEnvelope
	if err := json.Unmarshal(msg.Data(), &envelope); err != nil {
		s.logger.Error("Failed to unmarshal event", "error", err)
		msg.Nak()
		return
	}

	// Get handler for event type
	handler, exists := s.handlers[envelope.EventType]
	if !exists {
		s.logger.Debug("No handler registered for event type",
			"event_type", envelope.EventType)
		msg.Ack()
		return
	}

	// Handle event with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := handler(ctx, envelope); err != nil {
		s.logger.Error("Event handler failed",
			"event_type", envelope.EventType,
			"event_id", envelope.EventID,
			"error", err)
		msg.Nak()
		return
	}

	// Acknowledge successful processing
	msg.Ack()

	s.logger.Debug("Successfully processed event",
		"event_type", envelope.EventType,
		"event_id", envelope.EventID)
}

// DefaultEventConfig returns default configuration for health events
func DefaultEventConfig() EventConfig {
	return EventConfig{
		StreamName:      "HEALTH_EVENTS",
		Subject:         "health.>",
		DurableName:     "health-events-consumer",
		PublishTimeout:  5 * time.Second,
		MaxPendingMsgs:  1000,
		RetentionPolicy: "workqueue",
	}
}

// HealthNotificationHandler handles health events and triggers notifications
type HealthNotificationHandler struct {
	logger           *slog.Logger
	notificationChan chan NotificationRequest
}

// NotificationRequest represents a notification to be sent
type NotificationRequest struct {
	Type        string            `json:"type"`
	Recipients  []string          `json:"recipients"`
	Subject     string            `json:"subject"`
	Message     string            `json:"message"`
	Severity    string            `json:"severity"`
	Metadata    map[string]string `json:"metadata"`
}

// NewHealthNotificationHandler creates a new notification handler
func NewHealthNotificationHandler(logger *slog.Logger) *HealthNotificationHandler {
	return &HealthNotificationHandler{
		logger:           logger,
		notificationChan: make(chan NotificationRequest, 100),
	}
}

// HandleThresholdBreach handles threshold breach events
func (h *HealthNotificationHandler) HandleThresholdBreach(ctx context.Context, event EventEnvelope) error {
	h.logger.Info("Handling threshold breach event",
		"event_id", event.EventID,
		"service_name", event.Payload)

	// Extract payload information
	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload format")
	}

	serviceName, _ := payload["service_name"].(string)
	metricName, _ := payload["metric_name"].(string)
	value, _ := payload["value"].(float64)
	newStatus, _ := payload["new_status"].(string)

	// Create notification
	notification := NotificationRequest{
		Type:     "alert",
		Subject:  fmt.Sprintf("Health Alert: %s - %s", serviceName, metricName),
		Message:  fmt.Sprintf("Metric %s for service %s breached threshold with value %.2f (status: %s)", metricName, serviceName, value, newStatus),
		Severity: newStatus,
		Metadata: map[string]string{
			"service":    serviceName,
			"metric":     metricName,
			"event_id":   event.EventID,
			"tenant_id":  event.TenantID,
		},
	}

	// Send notification (would integrate with notification service)
	select {
	case h.notificationChan <- notification:
		h.logger.Info("Queued notification for threshold breach",
			"service", serviceName,
			"metric", metricName)
	default:
		h.logger.Warn("Notification queue full, dropping notification")
	}

	return nil
}

// HandleServiceHealthUpdate handles service health update events
func (h *HealthNotificationHandler) HandleServiceHealthUpdate(ctx context.Context, event EventEnvelope) error {
	h.logger.Info("Handling service health update event",
		"event_id", event.EventID)

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload format")
	}

	serviceName, _ := payload["service_name"].(string)
	overallStatus, _ := payload["overall_status"].(string)
	healthScore, _ := payload["health_score"].(float64)

	// Only notify on status changes to critical or if health score drops significantly
	if overallStatus == "critical" || healthScore < 50 {
		notification := NotificationRequest{
			Type:     "health_update",
			Subject:  fmt.Sprintf("Service Health Update: %s", serviceName),
			Message:  fmt.Sprintf("Service %s health status changed to %s (score: %.1f)", serviceName, overallStatus, healthScore),
			Severity: overallStatus,
			Metadata: map[string]string{
				"service":      serviceName,
				"health_score": fmt.Sprintf("%.1f", healthScore),
				"event_id":     event.EventID,
				"tenant_id":    event.TenantID,
			},
		}

		select {
		case h.notificationChan <- notification:
			h.logger.Info("Queued notification for service health update",
				"service", serviceName,
				"status", overallStatus)
		default:
			h.logger.Warn("Notification queue full, dropping notification")
		}
	}

	return nil
}

// HandleSystemAlert handles system-wide alerts
func (h *HealthNotificationHandler) HandleSystemAlert(ctx context.Context, event EventEnvelope) error {
	h.logger.Info("Handling system alert event",
		"event_id", event.EventID)

	payload, ok := event.Payload.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid payload format")
	}

	alertLevel, _ := payload["alert_level"].(string)
	alertMessage, _ := payload["alert_message"].(string)
	affectedServices, _ := payload["affected_services"].([]interface{})

	services := make([]string, len(affectedServices))
	for i, service := range affectedServices {
		services[i] = service.(string)
	}

	notification := NotificationRequest{
		Type:     "system_alert",
		Subject:  fmt.Sprintf("System Alert: %s", alertLevel),
		Message:  fmt.Sprintf("System alert: %s. Affected services: %v", alertMessage, services),
		Severity: alertLevel,
		Metadata: map[string]string{
			"alert_level":       alertLevel,
			"affected_services": fmt.Sprintf("%v", services),
			"event_id":          event.EventID,
			"tenant_id":         event.TenantID,
		},
	}

	select {
	case h.notificationChan <- notification:
		h.logger.Info("Queued notification for system alert",
			"alert_level", alertLevel,
			"affected_services", len(services))
	default:
		h.logger.Warn("Notification queue full, dropping notification")
	}

	return nil
}

// GetNotificationChannel returns the notification channel for processing
func (h *HealthNotificationHandler) GetNotificationChannel() <-chan NotificationRequest {
	return h.notificationChan
}