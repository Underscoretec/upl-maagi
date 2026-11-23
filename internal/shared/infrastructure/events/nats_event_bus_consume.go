package events

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"go.opentelemetry.io/otel/trace"

	"maagi/internal/shared/domain"
)

// Subscribe subscribes to events of a specific type with a handler
// Multiple handlers can subscribe to the same event type - all will be called when an event is received
func (bus *NATSEventBus) Subscribe(eventType string, handler domain.EventHandler) error {
	if handler == nil {
		return fmt.Errorf("handler cannot be nil")
	}

	bus.mu.Lock()
	defer bus.mu.Unlock()

	// Get handler name for logging
	handlerName := "handler"
	if hn, ok := handler.(interface{ GetHandlerName() string }); ok {
		handlerName = hn.GetHandlerName()
	}

	// Check if this is the first handler for this event type
	isFirstHandler := len(bus.handlers[eventType]) == 0

	// Add handler to local registry
	bus.handlers[eventType] = append(bus.handlers[eventType], handler)

	if bus.logger != nil {
		bus.logger.Info("📧 Subscribe: Adding handler to registry",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "handler_name", Value: handlerName},
			domain.Field{Key: "is_first_handler", Value: isFirstHandler},
			domain.Field{Key: "total_handlers", Value: len(bus.handlers[eventType])})
	}

	// Only create ONE consumer per event type - it will dispatch to ALL handlers
	if !isFirstHandler {
		// Log all current handlers for debugging
		var handlerNames []string
		for _, h := range bus.handlers[eventType] {
			if hn, ok := h.(interface{ GetHandlerName() string }); ok {
				handlerNames = append(handlerNames, hn.GetHandlerName())
			}
		}
		if bus.logger != nil {
			bus.logger.Info("📧 Subscribe: Consumer already exists for event type, handler added to dispatch list",
				domain.Field{Key: "event_type", Value: eventType},
				domain.Field{Key: "handler_name", Value: handlerName},
				domain.Field{Key: "total_handlers", Value: len(bus.handlers[eventType])},
				domain.Field{Key: "all_handlers", Value: handlerNames})
		}
		return nil
	}

	// Create JetStream consumer for this event type (only for the first handler)
	subject := bus.normalizeEventType(eventType)
	// Sanitize event type for use in consumer name (NATS doesn't allow . * > in consumer names)
	sanitizedEventType := strings.ReplaceAll(eventType, ".", "_")
	sanitizedEventType = strings.ReplaceAll(sanitizedEventType, "*", "all")
	sanitizedEventType = strings.ReplaceAll(sanitizedEventType, ">", "multi")
	consumerName := fmt.Sprintf("%s-consumer", sanitizedEventType)

	if bus.logger != nil {
		bus.logger.Info("📧 Subscribe: Creating shared consumer for event type",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "consumer_name", Value: consumerName},
			domain.Field{Key: "subject", Value: subject})
	}

	// Find appropriate stream for this event type
	streamName := bus.getStreamForEventType(eventType)

	bus.streamsMu.RLock()
	stream, exists := bus.streams[streamName]
	bus.streamsMu.RUnlock()

	if !exists {
		return fmt.Errorf("no stream found for event type: %s", eventType)
	}

	consumerConfig := jetstream.ConsumerConfig{
		Name:          consumerName,
		Durable:       consumerName,
		FilterSubject: subject,
		DeliverPolicy: jetstream.DeliverNewPolicy,
		AckPolicy:     jetstream.AckExplicitPolicy,
		ReplayPolicy:  jetstream.ReplayInstantPolicy,
		MaxDeliver:    3,
	}
	consumer, err := stream.CreateOrUpdateConsumer(context.Background(), consumerConfig)
	if err != nil {
		return fmt.Errorf("failed to create consumer for %s: %w", eventType, err)
	}
	consumer, err = bus.recreateIfAheadOfStream(stream, consumer, consumerConfig, streamName)
	if err != nil {
		return fmt.Errorf("failed to recreate consumer for %s: %w", eventType, err)
	}

	// Start consuming messages - this single consumer will dispatch to ALL handlers
	go bus.consumeMessagesForAllHandlers(consumer, eventType, consumerName)

	if bus.logger != nil {
		bus.logger.Info("📧 Subscribe: Event handler subscribed successfully",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "subject", Value: subject},
			domain.Field{Key: "consumer", Value: consumerName},
			domain.Field{Key: "handler_name", Value: handlerName})
	}

	return nil
}

// consumeMessagesForAllHandlers consumes messages and dispatches to ALL registered handlers for the event type
func (bus *NATSEventBus) consumeMessagesForAllHandlers(consumer jetstream.Consumer, eventType string, consumerName string) {
	if bus.logger != nil {
		bus.logger.Info("📧 consumeMessagesForAllHandlers: Starting shared consumer",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "consumer_name", Value: consumerName})
	}

	_, err := consumer.Consume(func(msg jetstream.Msg) {
		// Get all handlers for this event type (thread-safe read)
		bus.mu.RLock()
		handlers := make([]domain.EventHandler, len(bus.handlers[eventType]))
		copy(handlers, bus.handlers[eventType])
		bus.mu.RUnlock()

		// Collect handler names for logging
		var handlerNames []string
		for _, h := range handlers {
			if hn, ok := h.(interface{ GetHandlerName() string }); ok {
				handlerNames = append(handlerNames, hn.GetHandlerName())
			} else {
				handlerNames = append(handlerNames, "unknown")
			}
		}

		if bus.logger != nil {
			bus.logger.Info("📧 consumeMessagesForAllHandlers: Received message, dispatching to handlers",
				domain.Field{Key: "event_type", Value: eventType},
				domain.Field{Key: "subject", Value: msg.Subject()},
				domain.Field{Key: "consumer_name", Value: consumerName},
				domain.Field{Key: "handler_count", Value: len(handlers)},
				domain.Field{Key: "handler_names", Value: handlerNames})
		}

		// Process message with ALL handlers
		var lastErr error
		successCount := 0
		for _, handler := range handlers {
			handlerName := "unknown"
			if hn, ok := handler.(interface{ GetHandlerName() string }); ok {
				handlerName = hn.GetHandlerName()
			}

			if bus.logger != nil {
				bus.logger.Info("📧 consumeMessagesForAllHandlers: Dispatching to handler",
					domain.Field{Key: "event_type", Value: eventType},
					domain.Field{Key: "handler_name", Value: handlerName})
			}

			if err := bus.processMessage(msg, handler); err != nil {
				lastErr = err
				if bus.logger != nil {
					bus.logger.Error("Failed to process message with handler",
						domain.Field{Key: "error", Value: err.Error()},
						domain.Field{Key: "handler_name", Value: handlerName},
						domain.Field{Key: "subject", Value: msg.Subject()})
				}
			} else {
				successCount++
				if bus.logger != nil {
					bus.logger.Info("📧 consumeMessagesForAllHandlers: Handler completed successfully",
						domain.Field{Key: "event_type", Value: eventType},
						domain.Field{Key: "handler_name", Value: handlerName})
				}
			}
		}

		// Redeliver when ANY handler failed, so the failed one gets another try
		// (up to MaxDeliver). Handlers are idempotent (inbox dedup or idempotent
		// writes), so the ones that already succeeded do nothing on redelivery.
		// Acknowledging as soon as one handler succeeded used to drop the
		// failure for good (e.g. an agency left without its owner account).
		if lastErr != nil {
			if ackErr := msg.NakWithDelay(handlerRetryDelay); ackErr != nil && bus.logger != nil {
				bus.logger.Error("Failed to NACK message",
					domain.Field{Key: "error", Value: ackErr.Error()})
			}
		} else {
			if ackErr := msg.Ack(); ackErr != nil && bus.logger != nil {
				bus.logger.Error("Failed to ACK message",
					domain.Field{Key: "error", Value: ackErr.Error()})
			}
		}
	})

	if err != nil {
		if bus.logger != nil {
			bus.logger.Error("📧 consumeMessagesForAllHandlers: Failed to start consuming",
				domain.Field{Key: "event_type", Value: eventType},
				domain.Field{Key: "consumer_name", Value: consumerName},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return
	}

	if bus.logger != nil {
		bus.logger.Info("📧 consumeMessagesForAllHandlers: Consumer started successfully",
			domain.Field{Key: "event_type", Value: eventType},
			domain.Field{Key: "consumer_name", Value: consumerName})
	}
}

// consumeMessages consumes messages for a specific handler (DEPRECATED - kept for compatibility)
func (bus *NATSEventBus) consumeMessages(consumer jetstream.Consumer, handler domain.EventHandler, consumerName string) {
	handlerType := handler.GetEventType()

	// Get handler name for better logging
	handlerName := "unknown"
	if hn, ok := handler.(interface{ GetHandlerName() string }); ok {
		handlerName = hn.GetHandlerName()
	}

	if bus.logger != nil {
		bus.logger.Info("📧 consumeMessages: Starting consumer goroutine",
			domain.Field{Key: "event_type", Value: handlerType},
			domain.Field{Key: "consumer_name", Value: consumerName},
			domain.Field{Key: "handler_name", Value: handlerName})
	}

	_, err := consumer.Consume(func(msg jetstream.Msg) {
		if bus.logger != nil {
			bus.logger.Info("📧 consumeMessages: Received message",
				domain.Field{Key: "event_type", Value: handlerType},
				domain.Field{Key: "subject", Value: msg.Subject()},
				domain.Field{Key: "consumer_name", Value: consumerName},
				domain.Field{Key: "handler_name", Value: handlerName})
		}
		if err := bus.processMessage(msg, handler); err != nil {
			if bus.logger != nil {
				bus.logger.Error("Failed to process message",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "subject", Value: msg.Subject()})
			}
			// NACK the message for retry
			if ackErr := msg.Nak(); ackErr != nil && bus.logger != nil {
				bus.logger.Error("Failed to NACK message",
					domain.Field{Key: "error", Value: ackErr.Error()})
			}
		} else {
			// ACK the message
			if ackErr := msg.Ack(); ackErr != nil && bus.logger != nil {
				bus.logger.Error("Failed to ACK message",
					domain.Field{Key: "error", Value: ackErr.Error()})
			}
		}
	})

	if err != nil {
		if bus.logger != nil {
			bus.logger.Error("📧 consumeMessages: Failed to start consuming",
				domain.Field{Key: "event_type", Value: handlerType},
				domain.Field{Key: "consumer_name", Value: consumerName},
				domain.Field{Key: "handler_name", Value: handlerName},
				domain.Field{Key: "error", Value: err.Error()})
		}
		return
	}

	if bus.logger != nil {
		bus.logger.Info("📧 consumeMessages: Consumer started successfully",
			domain.Field{Key: "event_type", Value: handlerType},
			domain.Field{Key: "consumer_name", Value: consumerName},
			domain.Field{Key: "handler_name", Value: handlerName})
	}

	// Consumer will continue running in the background
	// The Consume callback will be called for each message
	// Note: consumeCtx would be stored if we needed to stop it later
}

// processMessage processes an individual NATS message
func (bus *NATSEventBus) processMessage(msg jetstream.Msg, handler domain.EventHandler) error {
	// Record start time for consumption metrics
	startTime := time.Now()

	var envelope EventEnvelope
	if err := json.Unmarshal(msg.Data(), &envelope); err != nil {
		// Record unmarshal error metric
		if bus.metrics != nil {
			bus.metrics.RecordEventConsumptionError("unknown", "unknown", "unmarshal_error")
		}
		return fmt.Errorf("failed to unmarshal event envelope: %w", err)
	}

	eventType := envelope.EventType
	consumerGroup := "default" // Could be extracted from msg metadata if available

	// Extract trace context and start consumption span
	ctx := context.Background()
	if bus.tracer.IsEnabled() && envelope.TraceContext != nil {
		// Extract parent trace context from the event envelope
		ctx = bus.tracer.ExtractTraceContext(ctx, envelope.TraceContext)
	}

	// Start distributed trace span for consuming
	var span trace.Span
	if bus.tracer.IsEnabled() {
		ctx, span = bus.tracer.StartConsumeSpan(ctx, eventType, envelope.EventID)
		defer bus.tracer.End(span)

		// Add consumer attributes to the span
		metadata, err := msg.Metadata()
		if err == nil {
			bus.tracer.AddConsumerAttributes(span, consumerGroup, int(metadata.NumDelivered))
		}
	}

	// Calculate consumption lag (time between event occurrence and consumption)
	if bus.metrics != nil && !envelope.OccurredAt.IsZero() {
		lagSeconds := time.Since(envelope.OccurredAt).Seconds()
		bus.metrics.RecordEventConsumptionLag(eventType, consumerGroup, lagSeconds)
	}

	// Create a domain event from the envelope
	event := &DomainEventImpl{
		EventID:       envelope.EventID,
		EventType:     envelope.EventType,
		AggregateID:   envelope.AggregateID,
		AggregateType: envelope.AggregateType,
		OccurredAt:    envelope.OccurredAt,
		UserID:        envelope.UserID,
		TenantID:      envelope.TenantID,
		Payload:       envelope.Payload,
	}

	// Add event attributes to trace span
	if bus.tracer.IsEnabled() {
		bus.tracer.AddEventAttributes(span, event)
	}

	// Handle the event (passing traced context)
	if err := handler.Handle(ctx, event); err != nil {
		// Record error in trace span
		if bus.tracer.IsEnabled() {
			bus.tracer.RecordError(span, err, "Event handler failed")
		}

		// Record handler error metric
		duration := time.Since(startTime)
		if bus.metrics != nil {
			bus.metrics.RecordEventConsumed(eventType, consumerGroup, "error", duration)
			bus.metrics.RecordEventConsumptionError(eventType, consumerGroup, "handler_error")
		}
		return fmt.Errorf("event handler failed: %w", err)
	}

	// Set span status to success
	if bus.tracer.IsEnabled() {
		bus.tracer.SetSpanStatus(span, nil)
	}

	// Record success metric
	duration := time.Since(startTime)
	if bus.metrics != nil {
		bus.metrics.RecordEventConsumed(eventType, consumerGroup, "success", duration)
	}

	return nil
}

// handlerRetryDelay is how long a message waits before it is redelivered after
// one of its handlers failed.
const handlerRetryDelay = 2 * time.Second

// consumerAheadOfStream reports whether a durable consumer's delivered position
// is past the stream's last message. That happens when the stream's sequence
// went back (its data was reset or restored) while the consumer kept its old
// position: it then waits for messages that never come and nothing is handled,
// silently.
func consumerAheadOfStream(deliveredStreamSeq, streamLastSeq uint64) bool {
	return deliveredStreamSeq > streamLastSeq
}

// recreateIfAheadOfStream detects a consumer stuck ahead of its stream, logs
// it loudly and recreates it (from new messages, like a first start).
func (bus *NATSEventBus) recreateIfAheadOfStream(stream jetstream.Stream, consumer jetstream.Consumer,
	cfg jetstream.ConsumerConfig, streamName string) (jetstream.Consumer, error) {
	ctx := context.Background()
	cInfo, err := consumer.Info(ctx)
	if err != nil {
		return consumer, nil // cannot tell; keep the consumer as it is
	}
	sInfo, err := stream.Info(ctx)
	if err != nil {
		return consumer, nil
	}
	if !consumerAheadOfStream(cInfo.Delivered.Stream, sInfo.State.LastSeq) {
		return consumer, nil
	}
	if bus.logger != nil {
		bus.logger.Error("Event consumer is ahead of its stream and would never receive messages; recreating it",
			domain.Field{Key: "stream", Value: streamName},
			domain.Field{Key: "consumer", Value: cfg.Name},
			domain.Field{Key: "consumer_stream_seq", Value: cInfo.Delivered.Stream},
			domain.Field{Key: "stream_last_seq", Value: sInfo.State.LastSeq})
	}
	if err := stream.DeleteConsumer(ctx, cfg.Name); err != nil {
		return nil, err
	}
	return stream.CreateOrUpdateConsumer(ctx, cfg)
}
