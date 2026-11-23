package integration

import (
	"context"
	"encoding/json"
	"fmt"

	taxServices "maagi/internal/modules/tax/application/services"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/domain/scheduling"
)

// Schedule types for tax reminders
const (
	ScheduleTypeTaxDueReminder     = "tax_due_reminder"
	ScheduleTypeTaxOverdueReminder = "tax_overdue_reminder"
	ScheduleTypeTaxEscalation      = "tax_escalation"
)

// TaxScheduleActionHandler bridges scheduling executions to the Tax module.
// It handles different types of tax reminder schedules based on per-tenant configuration.
//
// Supported schedule types:
//   - tax_due_reminder: Sends reminders for upcoming tax payments
//   - tax_overdue_reminder: Sends reminders for overdue tax payments
//   - tax_escalation: Handles escalation for severely overdue payments
//
// Expected schedule.Config structure:
//
//	For tax_due_reminder:
//	{
//	  "reminder_days": [7, 3, 1],       // Days before due date to send reminders
//	  "reminder_types": ["7_days", "3_days", "1_day"]  // Optional: specific reminder types
//	}
//
//	For tax_overdue_reminder:
//	{
//	  "min_days_overdue": 1            // Minimum days overdue before sending reminder (default: 1)
//	}
//
//	For tax_escalation:
//	{
//	  "escalation_days": [7, 14, 30],  // Days overdue for each escalation level
//	  "escalation_levels": [1, 2, 3]   // Escalation levels (1=warning, 2=notice, 3=legal)
//	}
type TaxScheduleActionHandler struct {
	reminderService *taxServices.TaxReminderService
	logger          sharedDomain.Logger
}

// NewTaxScheduleActionHandler creates a new tax schedule action handler
func NewTaxScheduleActionHandler(
	reminderService *taxServices.TaxReminderService,
	logger sharedDomain.Logger,
) *TaxScheduleActionHandler {
	return &TaxScheduleActionHandler{
		reminderService: reminderService,
		logger:          logger,
	}
}

// Handle implements scheduler.ScheduleActionHandler
func (h *TaxScheduleActionHandler) Handle(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	definition *scheduling.ScheduleDefinition,
	execution *scheduling.ScheduleExecution,
) error {
	if h.reminderService == nil {
		return fmt.Errorf("tax reminder service not available")
	}

	cfg, err := h.getConfig(schedule)
	if err != nil {
		return fmt.Errorf("invalid schedule config: %w", err)
	}

	h.logger.Info("Executing tax schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "schedule_type", Value: definition.ScheduleType},
		sharedDomain.Field{Key: "tenant_id", Value: schedule.TenantID.String()})

	switch definition.ScheduleType {
	case ScheduleTypeTaxDueReminder:
		return h.handleDueReminder(ctx, schedule, cfg, execution)
	case ScheduleTypeTaxOverdueReminder:
		return h.handleOverdueReminder(ctx, schedule, cfg, execution)
	case ScheduleTypeTaxEscalation:
		return h.handleEscalation(ctx, schedule, cfg, execution)
	default:
		return fmt.Errorf("unsupported schedule type: %s", definition.ScheduleType)
	}
}

// handleDueReminder processes due reminders for upcoming payments
func (h *TaxScheduleActionHandler) handleDueReminder(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	cfg map[string]interface{},
	execution *scheduling.ScheduleExecution,
) error {
	// Get reminder days from config or use defaults
	reminderDays := h.getIntSlice(cfg, "reminder_days", []int{7, 3, 1})

	h.logger.Info("Processing tax due reminders",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "reminder_days", Value: reminderDays})

	totalReminders := 0
	totalErrors := 0

	for _, days := range reminderDays {
		reminderType := h.getReminderTypeForDays(days)

		result, err := h.reminderService.ProcessUpcomingPaymentReminders(ctx, days, reminderType)
		if err != nil {
			h.logger.Error("Failed to process due reminders",
				sharedDomain.Field{Key: "days_before", Value: days},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			totalErrors++
			execution.IncrementFailed()
			continue
		}

		totalReminders += result.RemindersSent
		totalErrors += result.Errors

		for i := 0; i < result.RemindersSent; i++ {
			execution.IncrementSuccessful()
		}
		for i := 0; i < result.Errors; i++ {
			execution.IncrementFailed()
		}
	}

	h.logger.Info("Completed processing tax due reminders",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "total_reminders", Value: totalReminders},
		sharedDomain.Field{Key: "total_errors", Value: totalErrors})

	if totalErrors > 0 && totalReminders == 0 {
		return fmt.Errorf("all due reminder processing failed with %d errors", totalErrors)
	}

	return nil
}

// handleOverdueReminder processes reminders for overdue payments
func (h *TaxScheduleActionHandler) handleOverdueReminder(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	cfg map[string]interface{},
	execution *scheduling.ScheduleExecution,
) error {
	h.logger.Info("Processing tax overdue reminders",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()})

	result, err := h.reminderService.ProcessOverduePaymentReminders(ctx)
	if err != nil {
		execution.IncrementFailed()
		return fmt.Errorf("failed to process overdue reminders: %w", err)
	}

	for i := 0; i < result.RemindersSent; i++ {
		execution.IncrementSuccessful()
	}
	for i := 0; i < result.Errors; i++ {
		execution.IncrementFailed()
	}

	h.logger.Info("Completed processing tax overdue reminders",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "reminders_sent", Value: result.RemindersSent},
		sharedDomain.Field{Key: "errors", Value: result.Errors})

	if result.Errors > 0 && result.RemindersSent == 0 {
		return fmt.Errorf("all overdue reminder processing failed with %d errors", result.Errors)
	}

	return nil
}

// handleEscalation processes escalation for severely overdue payments
func (h *TaxScheduleActionHandler) handleEscalation(
	ctx context.Context,
	schedule *scheduling.TenantSchedule,
	cfg map[string]interface{},
	execution *scheduling.ScheduleExecution,
) error {
	// Get escalation configuration or use defaults
	escalationDays := h.getIntSlice(cfg, "escalation_days", []int{7, 14, 30})
	escalationLevels := h.getIntSlice(cfg, "escalation_levels", []int{1, 2, 3})

	h.logger.Info("Processing tax payment escalations",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "escalation_days", Value: escalationDays})

	totalEscalations := 0
	totalErrors := 0

	// Process each escalation level
	for i := 0; i < len(escalationDays) && i < len(escalationLevels); i++ {
		daysOverdue := escalationDays[i]
		level := escalationLevels[i]

		result, err := h.reminderService.ProcessEscalations(ctx, daysOverdue, level)
		if err != nil {
			h.logger.Error("Failed to process escalations",
				sharedDomain.Field{Key: "days_overdue", Value: daysOverdue},
				sharedDomain.Field{Key: "level", Value: level},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			totalErrors++
			execution.IncrementFailed()
			continue
		}

		totalEscalations += result.EscalationsTriggered
		totalErrors += result.Errors

		for j := 0; j < result.EscalationsTriggered; j++ {
			execution.IncrementSuccessful()
		}
		for j := 0; j < result.Errors; j++ {
			execution.IncrementFailed()
		}
	}

	h.logger.Info("Completed processing tax payment escalations",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "total_escalations", Value: totalEscalations},
		sharedDomain.Field{Key: "total_errors", Value: totalErrors})

	if totalErrors > 0 && totalEscalations == 0 {
		return fmt.Errorf("all escalation processing failed with %d errors", totalErrors)
	}

	return nil
}

// getConfig extracts the config map from the schedule
func (h *TaxScheduleActionHandler) getConfig(schedule *scheduling.TenantSchedule) (map[string]interface{}, error) {
	if len(schedule.Config) == 0 {
		return make(map[string]interface{}), nil
	}

	var cfg map[string]interface{}
	if err := json.Unmarshal(schedule.Config, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse schedule config: %w", err)
	}

	return cfg, nil
}

// getIntSlice extracts an int slice from config or returns the default
func (h *TaxScheduleActionHandler) getIntSlice(cfg map[string]interface{}, key string, defaultVal []int) []int {
	raw, ok := cfg[key]
	if !ok {
		return defaultVal
	}

	// Handle JSON array which comes as []interface{}
	arr, ok := raw.([]interface{})
	if !ok {
		return defaultVal
	}

	result := make([]int, 0, len(arr))
	for _, v := range arr {
		switch n := v.(type) {
		case float64:
			result = append(result, int(n))
		case int:
			result = append(result, n)
		case int64:
			result = append(result, int(n))
		}
	}

	if len(result) == 0 {
		return defaultVal
	}

	return result
}

// getReminderTypeForDays returns the appropriate reminder type for the days before due
func (h *TaxScheduleActionHandler) getReminderTypeForDays(days int) domain.ReminderType {
	switch days {
	case 7:
		return domain.ReminderType7Days
	case 3:
		return domain.ReminderType3Days
	case 1:
		return domain.ReminderType1Day
	case 0:
		return domain.ReminderTypeDueDay
	default:
		if days < 0 {
			return domain.ReminderTypeOverdue
		}
		return domain.ReminderType7Days
	}
}
