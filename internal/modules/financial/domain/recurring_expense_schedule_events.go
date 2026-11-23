package domain

import (
	sharedDomain "maagi/internal/shared/domain"
)

// RecurringExpenseScheduleCreatedEvent is emitted when a new schedule is persisted.
type RecurringExpenseScheduleCreatedEvent struct {
	sharedDomain.BaseDomainEvent
	Name      string           `json:"name"`
	Category  ExpenseCategory  `json:"category"`
	Frequency ExpenseFrequency `json:"frequency"`
}

// NewRecurringExpenseScheduleCreatedEvent constructs the event.
func NewRecurringExpenseScheduleCreatedEvent(
	s *RecurringExpenseSchedule,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleCreatedEvent {
	event := RecurringExpenseScheduleCreatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.created",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
		Name:      s.Name,
		Category:  s.Category,
		Frequency: s.Frequency,
	}
	event.Payload["name"] = s.Name
	event.Payload["category"] = string(s.Category)
	event.Payload["frequency"] = string(s.Frequency)
	return event
}

// RecurringExpenseScheduleUpdatedEvent is emitted when schedule fields are changed.
type RecurringExpenseScheduleUpdatedEvent struct {
	sharedDomain.BaseDomainEvent
}

// NewRecurringExpenseScheduleUpdatedEvent constructs the event.
func NewRecurringExpenseScheduleUpdatedEvent(
	s *RecurringExpenseSchedule,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleUpdatedEvent {
	event := RecurringExpenseScheduleUpdatedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.updated",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
	}
	event.Payload["schedule_id"] = s.ID.String()
	return event
}

// RecurringExpenseScheduleGeneratedEvent is emitted after a successful generation cycle.
type RecurringExpenseScheduleGeneratedEvent struct {
	sharedDomain.BaseDomainEvent
	ExpenseID      sharedDomain.ID `json:"expense_id"`
	GeneratedCount int             `json:"generated_count"`
}

// NewRecurringExpenseScheduleGeneratedEvent constructs the event.
func NewRecurringExpenseScheduleGeneratedEvent(
	s *RecurringExpenseSchedule,
	expenseID sharedDomain.ID,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleGeneratedEvent {
	event := RecurringExpenseScheduleGeneratedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.generated",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
		ExpenseID:      expenseID,
		GeneratedCount: s.GeneratedCount,
	}
	event.Payload["expense_id"] = expenseID.String()
	event.Payload["generated_count"] = s.GeneratedCount
	return event
}

// RecurringExpenseScheduleFailedEvent is emitted each time a generation attempt fails.
type RecurringExpenseScheduleFailedEvent struct {
	sharedDomain.BaseDomainEvent
	Reason       string `json:"reason"`
	FailureCount int    `json:"failure_count"`
}

// NewRecurringExpenseScheduleFailedEvent constructs the event.
func NewRecurringExpenseScheduleFailedEvent(
	s *RecurringExpenseSchedule,
	reason string,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleFailedEvent {
	event := RecurringExpenseScheduleFailedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.failed",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
		Reason:       reason,
		FailureCount: s.FailureCount,
	}
	event.Payload["reason"] = reason
	event.Payload["failure_count"] = s.FailureCount
	return event
}

// RecurringExpenseSchedulePausedEvent is emitted when a schedule transitions to "paused".
type RecurringExpenseSchedulePausedEvent struct {
	sharedDomain.BaseDomainEvent
	Reason string `json:"reason"`
}

// NewRecurringExpenseSchedulePausedEvent constructs the event.
func NewRecurringExpenseSchedulePausedEvent(
	s *RecurringExpenseSchedule,
	reason string,
	actorID sharedDomain.ID,
) RecurringExpenseSchedulePausedEvent {
	event := RecurringExpenseSchedulePausedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.paused",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
		Reason: reason,
	}
	event.Payload["reason"] = reason
	return event
}

// RecurringExpenseScheduleResumedEvent is emitted when a paused schedule resumes.
type RecurringExpenseScheduleResumedEvent struct {
	sharedDomain.BaseDomainEvent
}

// NewRecurringExpenseScheduleResumedEvent constructs the event.
func NewRecurringExpenseScheduleResumedEvent(
	s *RecurringExpenseSchedule,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleResumedEvent {
	event := RecurringExpenseScheduleResumedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.resumed",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
	}
	event.Payload["schedule_id"] = s.ID.String()
	return event
}

// RecurringExpenseScheduleCompletedEvent is emitted when the schedule exhausts its EndDate.
type RecurringExpenseScheduleCompletedEvent struct {
	sharedDomain.BaseDomainEvent
	GeneratedCount int `json:"generated_count"`
}

// NewRecurringExpenseScheduleCompletedEvent constructs the event.
func NewRecurringExpenseScheduleCompletedEvent(
	s *RecurringExpenseSchedule,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleCompletedEvent {
	event := RecurringExpenseScheduleCompletedEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.completed",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
		GeneratedCount: s.GeneratedCount,
	}
	event.Payload["generated_count"] = s.GeneratedCount
	return event
}

// RecurringExpenseScheduleCancelledEvent is emitted when a schedule is explicitly cancelled.
type RecurringExpenseScheduleCancelledEvent struct {
	sharedDomain.BaseDomainEvent
	Reason string `json:"reason"`
}

// NewRecurringExpenseScheduleCancelledEvent constructs the event.
func NewRecurringExpenseScheduleCancelledEvent(
	s *RecurringExpenseSchedule,
	reason string,
	actorID sharedDomain.ID,
) RecurringExpenseScheduleCancelledEvent {
	event := RecurringExpenseScheduleCancelledEvent{
		BaseDomainEvent: sharedDomain.NewBaseDomainEvent(
			"recurring_expense_schedule.cancelled",
			s.ID,
			"RecurringExpenseSchedule",
			actorID,
			s.TenantID,
		),
		Reason: reason,
	}
	event.Payload["reason"] = reason
	return event
}
