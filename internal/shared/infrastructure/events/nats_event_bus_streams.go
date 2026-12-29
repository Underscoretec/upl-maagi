package events

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"maagi/internal/shared/domain"
)

// setupDefaultStreams creates default JetStream streams for event categories
func (bus *NATSEventBus) setupDefaultStreams() error {
	streams := map[string][]string{
		"property-events": {
			"property.registered",
			"property.updated",
			"property.status-changed",
			"property.characteristics-updated",
			"property.document-uploaded",
			"property.image-added",
			"property.ownership-transferred",
		},
		"listing-events": {
			"listing.created",
			"listing.updated",
			"listing.status-changed",
			"listing.expired",
			"listing.deleted",
		},
		"user-events": {
			"user.registered",
			"user.password-changed",
			"user.profile-updated",
			"user.activated",
			"user.deactivated",
			"user.suspended",
			"user.logged-in",
			"user.email-verified",
			"user.role-added",
			"user.role-removed",
		},
		"auth-events": {
			"role.created",
			"role.updated",
			"role.deleted",
			"role.permission-added",
			"role.permission-removed",
			"policy.created",
			"policy.activated",
			"policy.deactivated",
		},
		"financial-events": {
			"invoice.created",
			"invoice.updated",
			"invoice.status-changed",
			"invoice.sent",
			"invoice.paid",
			"invoice.cancelled",
			"invoice.overdue",
			"payment.initiated",
			"payment.completed",
			"payment.failed",
			"payment.refunded",
			"payment.cancelled",
			"transaction.created",
			"transaction.updated",
			"transaction.approved",
			"transaction.cancelled",
			"commission.calculated",
			"commission.approved",
			"commission.paid",
			"commission.disputed",
			"revenue.recognized",
			"revenue.adjusted",
			"revenue.projected",
			// Wildcard: the cron scheduler emits schedule.<schedule_type>.triggered
			// for every agency-configurable schedule type (invoice_generation,
			// maintenance_update, rent_reminder, …). Bind them all so publishes
			// get a stream ack instead of "no response from stream".
			"schedule.*.triggered",
			"owner_advance.*",
			// disbursement.paid → the owner's payout notice.
			"disbursement.*",
		},
		"rental-events": {
			"rental.prospect.created",
			"rental.application.submitted",
			"rental.prospect.approved",
			"rental.prospect.rejected",
			"rental.prospect.lease_created",
			"rental.prospect.payment_received",
			"rental.prospect.keys_handed_over",
			"rental.vetting.workflow_started",
			"rental.vetting.workflow_completed",
			"rental.renter.activated",
			"rental.bulk_import.progress",
			"rental.bulk_import.completed",
			"rental.document.uploaded",
			"rental.document.verified",
			"rental.lease.created",
			"rental.lease.activated",
			"rental.lease.signed",
			"rental.lease.terminated",
			"rental.lease.renewed",
			"rental.payment.due",
			"rental.payment.overdue",
			"rental.payment.received",
			"rental.tenant.move_in",
			"rental.tenant.move_out",
			"rental.property.status_changed",
			"rental.maintenance.requested",
			"rental.lease.expiration_warning",
		},
		"tenant-events": {
			"tenant.created",
			"tenant.updated",
			"tenant.activated",
			"tenant.deactivated",
			"tenant.suspended",
			"tenant.deleted",
			"tenant.billing-updated",
			"tenant.subscription-changed",
			"tenant.onboarding.started",
			"tenant.onboarding.completed",
			"tenant.configuration.updated",
			"tenant.settings.updated",
		},
		"import-events": {
			"import.job.created",
			"import.job.status_changed",
			"import.job.completed",
			"import.record.processed",
		},
		"kpi-events": {
			"kpi.owner.count_changed",
			"kpi.property.count_changed",
			"kpi.renter.count_changed",
			"kpi.maintenance.count_changed",
			"kpi.revenue.changed",
		},
		"maintenance-events": {
			"maintenance.request.created",
			"maintenance.request.updated",
			"maintenance.request.approved",
			"maintenance.request.rejected",
			"maintenance.request.assigned",
			"maintenance.request.completed",
			"maintenance.request.cancelled",
			"maintenance.work_order.created",
			"maintenance.work_order.updated",
			"maintenance.work_order.assigned",
			"maintenance.work_order.scheduled",
			"maintenance.work_order.started",
			"maintenance.work_order.completed",
			"maintenance.work_order.cancelled",
			"maintenance.contractor.created",
			"maintenance.contractor.updated",
			"maintenance.contractor.activated",
			"maintenance.contractor.deactivated",
			"maintenance.contractor.suspended",
			"maintenance.contractor.blacklisted",
			"maintenance.contractor.rating_updated",
			"maintenance.contractor.insurance_expiring",
			"maintenance.contractor.certification_expiring",
		},
		"owner-events": {
			"owner.created",
			"owner.status_changed",
			"owner.verified",
			"owner.succession_opened",
			"owner.succession_status_changed",
			"owner.contact_updated",
			"owner.agreement.created",
			"owner.agreement.submitted_for_signature",
			"owner.agreement.signed_by_owner",
			"owner.agreement.signed_by_agency",
			"owner.agreement.activated",
			"owner.agreement.terminated",
			"owner.agreement.expired",
			"owner.agreement.property_added",
			"owner.agreement.property_removed",
		},
		"activation-events": {
			"activation_code.created",
			"activation_code.used",
			"activation_code.expired",
			"activation_code.revoked",
			"activation_code.attempt_failed",
			"activation_code.suspended",
		},
		"messaging-events": {
			"messaging.announcement.created",
			"messaging.announcement.updated",
			"messaging.announcement.published",
			"messaging.announcement.scheduled",
			"messaging.announcement.cancelled",
			"messaging.message.sent",
		},
		// Calendar/agenda events emitted by the scheduler. Subjects are
		// schedule-driven (definition.EventType), so bind the whole namespace.
		"calendar-events": {
			"calendar.>",
		},
	}

	for streamName, subjects := range streams {
		streamConfig := jetstream.StreamConfig{
			Name:      streamName,
			Subjects:  subjects,
			Retention: bus.config.StreamRetentionPolicy,
			MaxMsgs:   bus.config.StreamMaxMessages,
			MaxBytes:  bus.config.StreamMaxBytes,
			MaxAge:    bus.config.StreamMaxAge,
			Replicas:  bus.config.StreamReplicas,
		}

		stream, err := bus.js.CreateStream(context.Background(), streamConfig)
		if err != nil {
			// If stream already exists, try to update it with new configuration
			stream, err = bus.js.UpdateStream(context.Background(), streamConfig)
			if err != nil {
				// Update failed (e.g., config incompatible) — use existing stream as-is
				// rather than deleting it (which loses data and can fail on storage limits)
				if bus.logger != nil {
					bus.logger.Warn("Stream update failed, using existing stream",
						domain.Field{Key: "stream", Value: streamName},
						domain.Field{Key: "error", Value: err.Error()})
				}
				stream, err = bus.js.Stream(context.Background(), streamName)
				if err != nil {
					return fmt.Errorf("failed to create, update, or get stream %s: %w", streamName, err)
				}
			}
		}

		bus.streamsMu.Lock()
		bus.streams[streamName] = stream
		bus.streamsMu.Unlock()

		if bus.logger != nil {
			bus.logger.Info("JetStream stream ready",
				domain.Field{Key: "stream", Value: streamName},
				domain.Field{Key: "subjects", Value: subjects})
		}
	}

	return nil
}

// setupStreamsFromConfig creates JetStream streams from external configuration file
func (bus *NATSEventBus) setupStreamsFromConfig() error {
	// Load configuration
	config, err := bus.configLoader.LoadConfiguration()
	if err != nil {
		return fmt.Errorf("failed to load stream configuration: %w", err)
	}

	// Create/update each stream from configuration
	for _, streamCfg := range config.Streams {
		jsConfig := streamCfg.ToJetStreamConfig()
		stream, err := bus.createOrUpdateStream(jsConfig)
		if err != nil {
			return fmt.Errorf("failed to setup stream %s: %w", streamCfg.Name, err)
		}

		bus.streamsMu.Lock()
		bus.streams[streamCfg.Name] = stream
		bus.streamsMu.Unlock()

		if bus.logger != nil {
			bus.logger.Info("JetStream stream configured from file",
				domain.Field{Key: "stream", Value: streamCfg.Name},
				domain.Field{Key: "subjects_count", Value: len(streamCfg.Subjects)},
				domain.Field{Key: "max_messages", Value: streamCfg.MaxMessages},
				domain.Field{Key: "max_age_hours", Value: streamCfg.MaxAgeHours})
		}
	}

	// Register event types from configuration into EventRegistry
	for eventType, eventCfg := range config.EventTypes {
		def := &EventTypeDefinition{
			EventType:     eventType,
			Category:      eventCfg.Category,
			Version:       eventCfg.Version,
			Description:   eventCfg.Description,
			StreamName:    eventCfg.Stream,
			PayloadSchema: eventCfg.PayloadSchema,
		}

		if err := bus.eventRegistry.RegisterEventType(def); err != nil {
			// Log warning but continue - registration failure shouldn't break stream setup
			if bus.logger != nil {
				bus.logger.Warn("Failed to register event type from config",
					domain.Field{Key: "event_type", Value: eventType},
					domain.Field{Key: "error", Value: err.Error()})
			}
			// Record registration failure metric
			if bus.metrics != nil {
				bus.metrics.RecordRegistryOperation("register", "error")
			}
		} else {
			// Record registration success metric
			if bus.metrics != nil {
				bus.metrics.RecordRegistryOperation("register", "success")
			}
		}
	}

	// Update registry metrics with current counts
	if bus.metrics != nil {
		stats := bus.eventRegistry.GetStats()
		totalEventTypes, _ := stats["total_event_types"].(int)
		eventsByCategory, _ := stats["events_by_category"].(map[string]int)
		bus.metrics.UpdateRegistryMetrics(totalEventTypes, len(eventsByCategory))
	}

	if bus.logger != nil {
		bus.logger.Info("All streams configured from external configuration",
			domain.Field{Key: "config_version", Value: config.Version},
			domain.Field{Key: "streams_count", Value: len(config.Streams)},
			domain.Field{Key: "event_types_count", Value: len(config.EventTypes)})
	}

	return nil
}

// createOrUpdateStream creates or updates a JetStream stream
func (bus *NATSEventBus) createOrUpdateStream(streamConfig jetstream.StreamConfig) (jetstream.Stream, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	stream, err := bus.js.CreateStream(ctx, streamConfig)
	if err != nil {
		// If stream already exists, try to update it
		stream, err = bus.js.UpdateStream(ctx, streamConfig)
		if err != nil {
			// Check if error is due to stream not found
			if strings.Contains(err.Error(), "stream not found") || strings.Contains(err.Error(), "10059") {
				if bus.logger != nil {
					bus.logger.Warn("Stream not found, attempting to create",
						domain.Field{Key: "stream", Value: streamConfig.Name},
						domain.Field{Key: "error", Value: err.Error()})
				}

				// Try to create the stream again (JetStream might not be fully ready)
				time.Sleep(1 * time.Second)
				stream, err = bus.js.CreateStream(ctx, streamConfig)
				if err != nil {
					return nil, fmt.Errorf("failed to create stream after retry: %w", err)
				}
				return stream, nil
			}

			// For other errors, try delete and recreate (for development)
			deleteErr := bus.js.DeleteStream(ctx, streamConfig.Name)
			if deleteErr != nil {
				// If delete fails, try to get the existing stream
				stream, err = bus.js.Stream(ctx, streamConfig.Name)
				if err != nil {
					return nil, fmt.Errorf("failed to create, update, delete, or get stream %s: %w (original error: %v)", streamConfig.Name, err, deleteErr)
				}
				return stream, nil
			} else {
				// Try to create the stream again after deletion
				stream, err = bus.js.CreateStream(ctx, streamConfig)
				if err != nil {
					return nil, fmt.Errorf("failed to recreate stream %s after deletion: %w", streamConfig.Name, err)
				}
			}
		}
	}

	return stream, nil
}
