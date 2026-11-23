package events

import (
	"context"
	"fmt"

	"maagi/internal/shared/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
	"maagi/internal/shared/infrastructure/scheduler"
)

// ScheduleEventHandler handles domain events related to schedule lifecycle
type ScheduleEventHandler struct {
	tenantScheduleRepo scheduling.TenantScheduleRepository
	cronScheduler      CronScheduler
	logger             domain.Logger
}

// CronScheduler defines the interface for cron job management
type CronScheduler interface {
	RegisterJob(scheduleID domain.ID, cronExpression string, timezone string) error
	UnregisterJob(scheduleID domain.ID) error
	UpdateJob(scheduleID domain.ID, cronExpression string, timezone string) error
	IsRegistered(scheduleID domain.ID) bool
}

// NewScheduleEventHandler creates a new schedule event handler
func NewScheduleEventHandler(
	tenantScheduleRepo scheduling.TenantScheduleRepository,
	cronScheduler CronScheduler,
	logger domain.Logger,
) *ScheduleEventHandler {
	return &ScheduleEventHandler{
		tenantScheduleRepo: tenantScheduleRepo,
		cronScheduler:      cronScheduler,
		logger:             logger,
	}
}

// HandleScheduleCreated handles the ScheduleCreatedEvent
// This event is published after a schedule is successfully created
// Registers the schedule with the cron scheduler
func (h *ScheduleEventHandler) HandleScheduleCreated(ctx context.Context, event services.ScheduleCreatedEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling ScheduleCreated event",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID},
			domain.Field{Key: "schedule_type", Value: event.ScheduleType})
	}

	// Fetch the schedule to get latest details
	schedule, err := h.tenantScheduleRepo.FindByID(ctx, event.ScheduleID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find schedule for ScheduleCreated event",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: event.ScheduleID})
		}
		return fmt.Errorf("failed to find schedule: %w", err)
	}

	// Register with cron scheduler (idempotent - only registers if not already registered)
	if !h.cronScheduler.IsRegistered(event.ScheduleID) {
		err = h.cronScheduler.RegisterJob(event.ScheduleID, schedule.CronExpression, schedule.Timezone)
		if err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to register cron job for new schedule",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "schedule_id", Value: event.ScheduleID})
			}
			return fmt.Errorf("failed to register cron job: %w", err)
		}

		if h.logger != nil {
			h.logger.Info("Cron job registered for new schedule",
				domain.Field{Key: "schedule_id", Value: event.ScheduleID},
				domain.Field{Key: "cron_expression", Value: schedule.CronExpression})
		}
	}

	return nil
}

// HandleScheduleUpdated handles the ScheduleUpdatedEvent
// This event is published after a schedule is successfully updated
// Updates the cron job if the cron expression or timezone changed
func (h *ScheduleEventHandler) HandleScheduleUpdated(ctx context.Context, event services.ScheduleUpdatedEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling ScheduleUpdated event",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Fetch the schedule to get latest details
	schedule, err := h.tenantScheduleRepo.FindByID(ctx, event.ScheduleID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find schedule for ScheduleUpdated event",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: event.ScheduleID})
		}
		return fmt.Errorf("failed to find schedule: %w", err)
	}

	// Update cron job if schedule is active
	if schedule.Status == scheduling.StatusActive {
		err = h.cronScheduler.UpdateJob(event.ScheduleID, schedule.CronExpression, schedule.Timezone)
		if err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to update cron job",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "schedule_id", Value: event.ScheduleID})
			}
			return fmt.Errorf("failed to update cron job: %w", err)
		}

		if h.logger != nil {
			h.logger.Info("Cron job updated for schedule",
				domain.Field{Key: "schedule_id", Value: event.ScheduleID},
				domain.Field{Key: "cron_expression", Value: schedule.CronExpression})
		}
	}

	return nil
}

// HandleSchedulePaused handles the SchedulePausedEvent
// This event is published after a schedule is successfully paused
// Unregisters the cron job to stop automatic executions
func (h *ScheduleEventHandler) HandleSchedulePaused(ctx context.Context, event services.SchedulePausedEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling SchedulePaused event",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Unregister cron job if it's registered
	if h.cronScheduler.IsRegistered(event.ScheduleID) {
		err := h.cronScheduler.UnregisterJob(event.ScheduleID)
		if err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to unregister cron job for paused schedule",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "schedule_id", Value: event.ScheduleID})
			}
			return fmt.Errorf("failed to unregister cron job: %w", err)
		}

		if h.logger != nil {
			h.logger.Info("Cron job unregistered for paused schedule",
				domain.Field{Key: "schedule_id", Value: event.ScheduleID})
		}
	}

	return nil
}

// HandleScheduleResumed handles the ScheduleResumedEvent
// This event is published after a schedule is successfully resumed
// Re-registers the cron job to restart automatic executions
func (h *ScheduleEventHandler) HandleScheduleResumed(ctx context.Context, event services.ScheduleResumedEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling ScheduleResumed event",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Fetch the schedule to get latest details
	schedule, err := h.tenantScheduleRepo.FindByID(ctx, event.ScheduleID)
	if err != nil {
		if h.logger != nil {
			h.logger.Error("Failed to find schedule for ScheduleResumed event",
				domain.Field{Key: "error", Value: err.Error()},
				domain.Field{Key: "schedule_id", Value: event.ScheduleID})
		}
		return fmt.Errorf("failed to find schedule: %w", err)
	}

	// Register cron job if not already registered
	if !h.cronScheduler.IsRegistered(event.ScheduleID) {
		err = h.cronScheduler.RegisterJob(event.ScheduleID, schedule.CronExpression, schedule.Timezone)
		if err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to register cron job for resumed schedule",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "schedule_id", Value: event.ScheduleID})
			}
			return fmt.Errorf("failed to register cron job: %w", err)
		}

		if h.logger != nil {
			h.logger.Info("Cron job registered for resumed schedule",
				domain.Field{Key: "schedule_id", Value: event.ScheduleID},
				domain.Field{Key: "cron_expression", Value: schedule.CronExpression})
		}
	}

	return nil
}

// HandleScheduleDeleted handles the ScheduleDeletedEvent
// This event is published after a schedule is successfully deleted
// Unregisters the cron job to stop automatic executions
func (h *ScheduleEventHandler) HandleScheduleDeleted(ctx context.Context, event services.ScheduleDeletedEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling ScheduleDeleted event",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID})
	}

	// Unregister cron job if it's registered
	if h.cronScheduler.IsRegistered(event.ScheduleID) {
		err := h.cronScheduler.UnregisterJob(event.ScheduleID)
		if err != nil {
			if h.logger != nil {
				h.logger.Error("Failed to unregister cron job for deleted schedule",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "schedule_id", Value: event.ScheduleID})
			}
			return fmt.Errorf("failed to unregister cron job: %w", err)
		}

		if h.logger != nil {
			h.logger.Info("Cron job unregistered for deleted schedule",
				domain.Field{Key: "schedule_id", Value: event.ScheduleID})
		}
	}

	return nil
}

// HandleScheduleTriggered handles the ScheduleTriggeredEvent
// This event is published when a cron job executes and triggers a schedule
// This is the main entry point for scheduled execution - it should delegate to
// the appropriate handler based on schedule type
func (h *ScheduleEventHandler) HandleScheduleTriggered(ctx context.Context, event scheduler.ScheduleTriggeredEvent) error {
	if h.logger != nil {
		h.logger.Info("Handling ScheduleTriggered event",
			domain.Field{Key: "schedule_id", Value: event.ScheduleID},
			domain.Field{Key: "tenant_id", Value: event.TenantID},
			domain.Field{Key: "schedule_type", Value: event.ScheduleType},
			domain.Field{Key: "event_type", Value: event.EventType})
	}

	// Note: This handler just logs the trigger
	// The actual notification/action logic is handled by specific handlers
	// (e.g., NotificationScheduleHandler) that subscribe to ScheduleTriggeredEvent
	// and filter by schedule_type or event_type

	return nil
}
