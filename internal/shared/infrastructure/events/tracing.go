package events

import (
	"context"
	"encoding/json"
	"fmt"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"maagi/internal/shared/domain"
)

const (
	// TracerName is the name of the tracer for NATS events
	TracerName = "maagi.events.nats"

	// Trace context header key for NATS messages
	traceContextHeader = "traceparent"
	traceStateHeader   = "tracestate"
)

// EventTracer provides distributed tracing capabilities for NATS events
type EventTracer struct {
	tracer     trace.Tracer
	propagator propagation.TextMapPropagator
	enabled    bool
}

// TracingConfig holds configuration for distributed tracing
type TracingConfig struct {
	Enabled     bool
	ServiceName string
}

// DefaultTracingConfig returns default tracing configuration
func DefaultTracingConfig() TracingConfig {
	return TracingConfig{
		Enabled:     false, // Disabled by default to avoid performance impact
		ServiceName: "maagi-events",
	}
}

// NewEventTracer creates a new event tracer
func NewEventTracer(config TracingConfig) *EventTracer {
	if !config.Enabled {
		return &EventTracer{
			enabled: false,
		}
	}

	tracer := otel.Tracer(TracerName)
	propagator := otel.GetTextMapPropagator()

	return &EventTracer{
		tracer:     tracer,
		propagator: propagator,
		enabled:    true,
	}
}

// IsEnabled returns whether tracing is enabled
func (t *EventTracer) IsEnabled() bool {
	return t != nil && t.enabled
}

// StartPublishSpan starts a span for event publishing
func (t *EventTracer) StartPublishSpan(ctx context.Context, event domain.DomainEvent) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	eventType := event.GetEventType()
	spanCtx, span := t.tracer.Start(ctx, fmt.Sprintf("publish %s", eventType),
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			attribute.String("event.type", eventType),
			attribute.String("event.id", event.GetEventID().String()),
			attribute.String("aggregate.type", event.GetAggregateType()),
			attribute.String("aggregate.id", event.GetAggregateID().String()),
			attribute.String("tenant.id", event.GetTenantID().String()),
			attribute.String("user.id", event.GetUserID().String()),
			attribute.String("messaging.system", "nats"),
			attribute.String("messaging.destination_kind", "topic"),
		),
	)

	return spanCtx, span
}

// StartConsumeSpan starts a span for event consumption
func (t *EventTracer) StartConsumeSpan(ctx context.Context, eventType string, eventID domain.ID) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	spanCtx, span := t.tracer.Start(ctx, fmt.Sprintf("consume %s", eventType),
		trace.WithSpanKind(trace.SpanKindConsumer),
		trace.WithAttributes(
			attribute.String("event.type", eventType),
			attribute.String("event.id", eventID.String()),
			attribute.String("messaging.system", "nats"),
			attribute.String("messaging.operation", "receive"),
		),
	)

	return spanCtx, span
}

// StartProcessSpan starts a span for event processing/handling
func (t *EventTracer) StartProcessSpan(ctx context.Context, eventType string, handlerName string) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	spanCtx, span := t.tracer.Start(ctx, fmt.Sprintf("process %s", eventType),
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("event.type", eventType),
			attribute.String("handler.name", handlerName),
			attribute.String("messaging.system", "nats"),
		),
	)

	return spanCtx, span
}

// InjectTraceContext injects trace context into event payload
func (t *EventTracer) InjectTraceContext(ctx context.Context, carrier map[string]string) {
	if !t.IsEnabled() {
		return
	}

	t.propagator.Inject(ctx, propagation.MapCarrier(carrier))
}

// ExtractTraceContext extracts trace context from event payload
func (t *EventTracer) ExtractTraceContext(ctx context.Context, carrier map[string]string) context.Context {
	if !t.IsEnabled() {
		return ctx
	}

	return t.propagator.Extract(ctx, propagation.MapCarrier(carrier))
}

// RecordError records an error in the current span
func (t *EventTracer) RecordError(span trace.Span, err error, description string) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, description)
	span.SetAttributes(
		attribute.String("error.message", err.Error()),
		attribute.String("error.type", fmt.Sprintf("%T", err)),
	)
}

// SetSpanStatus sets the status of a span
func (t *EventTracer) SetSpanStatus(span trace.Span, err error) {
	if !t.IsEnabled() || span == nil {
		return
	}

	if err != nil {
		span.SetStatus(codes.Error, err.Error())
	} else {
		span.SetStatus(codes.Ok, "")
	}
}

// AddEventAttributes adds event-specific attributes to a span
func (t *EventTracer) AddEventAttributes(span trace.Span, event domain.DomainEvent) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.SetAttributes(
		attribute.String("event.type", event.GetEventType()),
		attribute.String("event.id", event.GetEventID().String()),
		attribute.String("aggregate.type", event.GetAggregateType()),
		attribute.String("aggregate.id", event.GetAggregateID().String()),
		attribute.String("tenant.id", event.GetTenantID().String()),
		attribute.String("user.id", event.GetUserID().String()),
		attribute.Int64("event.timestamp", event.GetOccurredAt().Unix()),
	)
}

// AddStreamAttributes adds stream-specific attributes to a span
func (t *EventTracer) AddStreamAttributes(span trace.Span, streamName string, subject string) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.SetAttributes(
		attribute.String("messaging.destination", streamName),
		attribute.String("messaging.nats.subject", subject),
	)
}

// AddPublishAttributes adds publish-specific attributes to a span
func (t *EventTracer) AddPublishAttributes(span trace.Span, messageSize int, sequence uint64) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.SetAttributes(
		attribute.Int("messaging.message.payload_size_bytes", messageSize),
		attribute.Int64("messaging.nats.sequence", int64(sequence)),
	)
}

// AddConsumerAttributes adds consumer-specific attributes to a span
func (t *EventTracer) AddConsumerAttributes(span trace.Span, consumerGroup string, redeliveryCount int) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.SetAttributes(
		attribute.String("messaging.consumer.group", consumerGroup),
		attribute.Int("messaging.nats.redelivery_count", redeliveryCount),
	)
}

// TraceContextCarrier is a helper for carrying trace context in event metadata
type TraceContextCarrier struct {
	TraceParent string `json:"traceparent,omitempty"`
	TraceState  string `json:"tracestate,omitempty"`
}

// InjectIntoMetadata injects trace context into event metadata
func (t *EventTracer) InjectIntoMetadata(ctx context.Context) map[string]string {
	if !t.IsEnabled() {
		return nil
	}

	carrier := make(map[string]string)
	t.InjectTraceContext(ctx, carrier)
	return carrier
}

// ExtractFromMetadata extracts trace context from event metadata
func (t *EventTracer) ExtractFromMetadata(ctx context.Context, metadata map[string]interface{}) context.Context {
	if !t.IsEnabled() || metadata == nil {
		return ctx
	}

	// Convert metadata to string map for propagator
	carrier := make(map[string]string)
	for k, v := range metadata {
		if str, ok := v.(string); ok {
			carrier[k] = str
		}
	}

	return t.ExtractTraceContext(ctx, carrier)
}

// SerializeTraceContext serializes trace context to JSON
func (t *EventTracer) SerializeTraceContext(ctx context.Context) ([]byte, error) {
	if !t.IsEnabled() {
		return nil, nil
	}

	carrier := make(map[string]string)
	t.InjectTraceContext(ctx, carrier)

	traceCarrier := TraceContextCarrier{
		TraceParent: carrier["traceparent"],
		TraceState:  carrier["tracestate"],
	}

	return json.Marshal(traceCarrier)
}

// DeserializeTraceContext deserializes trace context from JSON
func (t *EventTracer) DeserializeTraceContext(ctx context.Context, data []byte) (context.Context, error) {
	if !t.IsEnabled() || len(data) == 0 {
		return ctx, nil
	}

	var traceCarrier TraceContextCarrier
	if err := json.Unmarshal(data, &traceCarrier); err != nil {
		return ctx, fmt.Errorf("failed to unmarshal trace context: %w", err)
	}

	carrier := map[string]string{
		"traceparent": traceCarrier.TraceParent,
		"tracestate":  traceCarrier.TraceState,
	}

	return t.ExtractTraceContext(ctx, carrier), nil
}

// End ends a span
func (t *EventTracer) End(span trace.Span) {
	if t.IsEnabled() && span != nil {
		span.End()
	}
}

// GetTracer returns the underlying OpenTelemetry tracer
func (t *EventTracer) GetTracer() trace.Tracer {
	if !t.IsEnabled() {
		return nil
	}
	return t.tracer
}

// GetPropagator returns the text map propagator
func (t *EventTracer) GetPropagator() propagation.TextMapPropagator {
	if !t.IsEnabled() {
		return nil
	}
	return t.propagator
}

// StartInboxCheckSpan starts a span for inbox idempotency check
func (t *EventTracer) StartInboxCheckSpan(ctx context.Context, messageID string, handlerName string) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	spanCtx, span := t.tracer.Start(ctx, "inbox check",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("inbox.message_id", messageID),
			attribute.String("inbox.handler_name", handlerName),
			attribute.String("inbox.operation", "check"),
		),
	)

	return spanCtx, span
}

// StartInboxProcessSpan starts a span for inbox idempotent processing
func (t *EventTracer) StartInboxProcessSpan(ctx context.Context, messageID string, handlerName string, eventType string) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	spanCtx, span := t.tracer.Start(ctx, fmt.Sprintf("inbox process %s", eventType),
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("inbox.message_id", messageID),
			attribute.String("inbox.handler_name", handlerName),
			attribute.String("inbox.event_type", eventType),
			attribute.String("inbox.operation", "process_idempotent"),
		),
	)

	return spanCtx, span
}

// StartOutboxSaveSpan starts a span for saving event to outbox
func (t *EventTracer) StartOutboxSaveSpan(ctx context.Context, event domain.DomainEvent) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	spanCtx, span := t.tracer.Start(ctx, fmt.Sprintf("outbox save %s", event.GetEventType()),
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.String("outbox.event_type", event.GetEventType()),
			attribute.String("outbox.event_id", event.GetEventID().String()),
			attribute.String("outbox.aggregate_type", event.GetAggregateType()),
			attribute.String("outbox.aggregate_id", event.GetAggregateID().String()),
			attribute.String("outbox.operation", "save"),
		),
	)

	return spanCtx, span
}

// StartOutboxPublishSpan starts a span for publishing outbox events
func (t *EventTracer) StartOutboxPublishSpan(ctx context.Context, batchSize int) (context.Context, trace.Span) {
	if !t.IsEnabled() {
		return ctx, trace.SpanFromContext(ctx)
	}

	spanCtx, span := t.tracer.Start(ctx, "outbox publish batch",
		trace.WithSpanKind(trace.SpanKindInternal),
		trace.WithAttributes(
			attribute.Int("outbox.batch_size", batchSize),
			attribute.String("outbox.operation", "publish_batch"),
		),
	)

	return spanCtx, span
}

// AddInboxAttributes adds inbox-specific attributes to a span
func (t *EventTracer) AddInboxAttributes(span trace.Span, alreadyProcessed bool, tenantID string) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.SetAttributes(
		attribute.Bool("inbox.already_processed", alreadyProcessed),
		attribute.String("inbox.tenant_id", tenantID),
	)
}

// AddOutboxAttributes adds outbox-specific attributes to a span
func (t *EventTracer) AddOutboxAttributes(span trace.Span, eventID string, published bool, attempts int) {
	if !t.IsEnabled() || span == nil {
		return
	}

	span.SetAttributes(
		attribute.String("outbox.event_id", eventID),
		attribute.Bool("outbox.published", published),
		attribute.Int("outbox.publish_attempts", attempts),
	)
}
