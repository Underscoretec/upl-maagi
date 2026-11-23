package domain

import (
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// ExpenseFrequency defines how often an expense schedule generates expenses.
// Values mirror RecurringScheduleFrequency for symmetry.
type ExpenseFrequency string

const (
	ExpenseFrequencyWeekly     ExpenseFrequency = "weekly"
	ExpenseFrequencyBiweekly   ExpenseFrequency = "biweekly"
	ExpenseFrequencyMonthly    ExpenseFrequency = "monthly"
	ExpenseFrequencyQuarterly  ExpenseFrequency = "quarterly"
	ExpenseFrequencySemiannual ExpenseFrequency = "semiannual"
	ExpenseFrequencyAnnually   ExpenseFrequency = "annually"
)

var validExpenseFrequencies = map[ExpenseFrequency]struct{}{
	ExpenseFrequencyWeekly:     {},
	ExpenseFrequencyBiweekly:   {},
	ExpenseFrequencyMonthly:    {},
	ExpenseFrequencyQuarterly:  {},
	ExpenseFrequencySemiannual: {},
	ExpenseFrequencyAnnually:   {},
}

// IsValid returns true if f is a known ExpenseFrequency value.
func (f ExpenseFrequency) IsValid() bool {
	_, ok := validExpenseFrequencies[f]
	return ok
}

// ParseExpenseFrequency converts a raw string to ExpenseFrequency or returns an error.
func ParseExpenseFrequency(s string) (ExpenseFrequency, error) {
	f := ExpenseFrequency(s)
	if !f.IsValid() {
		return "", sharedDomain.NewDomainError("invalid_frequency", "invalid expense frequency: "+s)
	}
	return f, nil
}

// RecurringExpenseScheduleStatus is the lifecycle state of a recurring expense schedule.
type RecurringExpenseScheduleStatus string

const (
	RecurringExpenseScheduleStatusActive    RecurringExpenseScheduleStatus = "active"
	RecurringExpenseScheduleStatusPaused    RecurringExpenseScheduleStatus = "paused"
	RecurringExpenseScheduleStatusCompleted RecurringExpenseScheduleStatus = "completed"
	RecurringExpenseScheduleStatusCancelled RecurringExpenseScheduleStatus = "cancelled"
)

// maxConsecutiveFailuresBeforePause is the threshold at which the scheduler auto-pauses
// a schedule that keeps failing, matching the invoice schedule behaviour.
const maxConsecutiveFailuresBeforePause = 5

// RecurringExpenseSchedule is the aggregate root for auto-generating expenses on a
// fixed cadence. On each scheduler tick the FinancialScheduler queries schedules whose
// NextGenerationDate <= now() and status = 'active', then calls
// RecurringExpenseScheduleService.GenerateDueExpenses which creates an Expense using
// the template fields embedded here.
//
// The aggregate mirrors RecurringInvoiceSchedule patterns: failure tracking,
// 5-failure auto-pause, explicit Pause/Resume/Cancel transitions, and EndDate
// completion logic.
type RecurringExpenseSchedule struct {
	sharedDomain.AggregateRoot

	// --- Template fields (copied into every generated Expense) ---

	// Name is a human-readable label, e.g. "Monthly fire insurance — 25 rue Mozart".
	Name string `json:"name"`

	// Description is written verbatim into the generated expense Description field.
	Description string `json:"description"`

	// Category classifies the generated expense (reuses ExpenseCategory enum).
	Category ExpenseCategory `json:"category"`

	// BearerType identifies who bears the cost (owner/renter/agency/passthrough).
	BearerType ExpenseBearerType `json:"bearer_type"`

	// BearerID is the entity ID of the bearer when BearerType != agency.
	BearerID *sharedDomain.ID `json:"bearer_id,omitempty"`

	// PropertyID links the generated expense to a property.
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`

	// VendorID links the generated expense to a vendor (FK to financial.vendors).
	VendorID *sharedDomain.ID `json:"vendor_id,omitempty"`

	// Amount is the net amount of each generated expense.
	Amount sharedDomain.Money `json:"amount"`

	// TaxAmount is the optional tax component of each generated expense.
	TaxAmount *sharedDomain.Money `json:"tax_amount,omitempty"`

	// --- Recurrence configuration ---

	// Frequency controls how often expenses are generated.
	Frequency ExpenseFrequency `json:"frequency"`

	// StartDate is the date of the first generation.
	StartDate time.Time `json:"start_date"`

	// EndDate, if set, marks the last allowable generation date. After the last
	// generation would push NextGenerationDate past EndDate, the status becomes
	// "completed" automatically.
	EndDate *time.Time `json:"end_date,omitempty"`

	// NextGenerationDate is the next UTC timestamp at which the scheduler will
	// generate an expense. Indexed to make the scheduler cross-tenant query fast.
	NextGenerationDate time.Time `json:"next_generation_date"`

	// LastGeneratedAt is the UTC timestamp when the most recent expense was created.
	LastGeneratedAt *time.Time `json:"last_generated_at,omitempty"`

	// LastGeneratedExpenseID is the ID of the most recently generated expense.
	LastGeneratedExpenseID *sharedDomain.ID `json:"last_generated_expense_id,omitempty"`

	// --- Behaviour flags ---

	// AutoApprove: if true, the scheduler immediately submits the generated expense
	// (draft → pending_approval) after creation. Final human approval is still required.
	AutoApprove bool `json:"auto_approve"`

	// Status is the current lifecycle state of this schedule.
	Status RecurringExpenseScheduleStatus `json:"status"`

	// --- Failure tracking (mirrors RecurringInvoiceSchedule) ---

	// FailureCount is the number of consecutive generation failures. Resets to 0 on success.
	FailureCount int `json:"failure_count"`

	// LastFailureAt is the timestamp of the most recent failure.
	LastFailureAt *time.Time `json:"last_failure_at,omitempty"`

	// LastFailureReason is the error message from the most recent failure.
	LastFailureReason string `json:"last_failure_reason,omitempty"`

	// --- Pause tracking ---

	// PausedAt is set when the schedule transitions to "paused".
	PausedAt *time.Time `json:"paused_at,omitempty"`

	// PausedReason records why the schedule was paused.
	PausedReason string `json:"paused_reason,omitempty"`

	// --- Audit / metrics ---

	// GeneratedCount is the total number of expenses this schedule has created.
	GeneratedCount int `json:"generated_count"`

	// Metadata is a free-form JSONB bag for extensibility.
	Metadata sharedDomain.JSONMap `json:"metadata,omitempty"`
}

// TableName tells GORM to use the financial schema table.
func (RecurringExpenseSchedule) TableName() string {
	return "financial.recurring_expense_schedules"
}

// NewRecurringExpenseSchedule constructs and validates a new RecurringExpenseSchedule.
// NextGenerationDate is set to StartDate; the caller persists the returned aggregate.
func NewRecurringExpenseSchedule(
	tenantID sharedDomain.ID,
	createdBy sharedDomain.ID,
	name string,
	description string,
	category ExpenseCategory,
	bearerType ExpenseBearerType,
	amount sharedDomain.Money,
	frequency ExpenseFrequency,
	startDate time.Time,
) (*RecurringExpenseSchedule, error) {
	if name == "" {
		return nil, sharedDomain.NewDomainError("invalid_name", "name is required")
	}
	if description == "" {
		return nil, sharedDomain.NewDomainError("invalid_description", "description is required")
	}
	if !category.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_category", "expense category is not valid")
	}
	if !bearerType.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_bearer_type", "expense bearer type is not valid")
	}
	if !amount.IsPositive() {
		return nil, sharedDomain.NewDomainError("invalid_amount", "amount must be positive")
	}
	if !frequency.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_frequency", "expense frequency is not valid")
	}
	if startDate.IsZero() {
		return nil, sharedDomain.NewDomainError("invalid_start_date", "start date is required")
	}

	s := &RecurringExpenseSchedule{
		AggregateRoot:      sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Name:               name,
		Description:        description,
		Category:           category,
		BearerType:         bearerType,
		Amount:             amount,
		Frequency:          frequency,
		StartDate:          startDate.UTC(),
		NextGenerationDate: startDate.UTC(), // first generation = start date
		Status:             RecurringExpenseScheduleStatusActive,
		GeneratedCount:     0,
		FailureCount:       0,
		Metadata:           make(sharedDomain.JSONMap),
	}

	s.AddEvent(NewRecurringExpenseScheduleCreatedEvent(s, createdBy))
	return s, nil
}

// ComputeNextDate returns the next generation date from a given base time, based on Frequency.
func (s *RecurringExpenseSchedule) ComputeNextDate(from time.Time) time.Time {
	switch s.Frequency {
	case ExpenseFrequencyWeekly:
		return from.AddDate(0, 0, 7)
	case ExpenseFrequencyBiweekly:
		return from.AddDate(0, 0, 14)
	case ExpenseFrequencyMonthly:
		return from.AddDate(0, 1, 0)
	case ExpenseFrequencyQuarterly:
		return from.AddDate(0, 3, 0)
	case ExpenseFrequencySemiannual:
		return from.AddDate(0, 6, 0)
	case ExpenseFrequencyAnnually:
		return from.AddDate(1, 0, 0)
	default:
		// Fallback to monthly; should not happen given IsValid() guards at construction.
		return from.AddDate(0, 1, 0)
	}
}

// IsDueNow returns true when the schedule should generate an expense at the given time.
func (s *RecurringExpenseSchedule) IsDueNow(now time.Time) bool {
	return s.Status == RecurringExpenseScheduleStatusActive &&
		!s.NextGenerationDate.After(now)
}

// MarkGenerated records a successful generation:
//   - Stores the expense ID and timestamp
//   - Resets FailureCount to 0
//   - Increments GeneratedCount
//   - Advances NextGenerationDate
//   - Transitions to "completed" if NextGenerationDate would exceed EndDate
func (s *RecurringExpenseSchedule) MarkGenerated(expenseID sharedDomain.ID, generatedAt time.Time) {
	generatedAtUTC := generatedAt.UTC()

	s.LastGeneratedExpenseID = &expenseID
	s.LastGeneratedAt = &generatedAtUTC
	s.FailureCount = 0
	s.LastFailureReason = ""
	s.GeneratedCount++
	s.IncrementVersion()

	// Advance the window.
	next := s.ComputeNextDate(generatedAtUTC)
	s.NextGenerationDate = next

	// Auto-complete when the next date would be past the end date.
	if s.EndDate != nil && s.NextGenerationDate.After(*s.EndDate) {
		s.Status = RecurringExpenseScheduleStatusCompleted
		s.AddEvent(NewRecurringExpenseScheduleCompletedEvent(s, s.CreatedBy))
		return
	}

	s.AddEvent(NewRecurringExpenseScheduleGeneratedEvent(s, expenseID, s.CreatedBy))
}

// MarkFailed records a generation failure:
//   - Increments FailureCount and logs the reason
//   - If FailureCount >= 5, auto-pauses with reason "auto_paused_after_5_failures"
//   - Otherwise, the next attempt will happen on the next scheduler tick (no date shift)
func (s *RecurringExpenseSchedule) MarkFailed(reason string) {
	now := time.Now().UTC()
	s.FailureCount++
	s.LastFailureAt = &now
	s.LastFailureReason = reason
	s.IncrementVersion()

	s.AddEvent(NewRecurringExpenseScheduleFailedEvent(s, reason, s.CreatedBy))

	if s.FailureCount >= maxConsecutiveFailuresBeforePause {
		pauseReason := "auto_paused_after_5_failures"
		s.Status = RecurringExpenseScheduleStatusPaused
		s.PausedAt = &now
		s.PausedReason = pauseReason
		s.AddEvent(NewRecurringExpenseSchedulePausedEvent(s, pauseReason, s.CreatedBy))
	}
}

// Pause explicitly pauses an active schedule with a reason.
func (s *RecurringExpenseSchedule) Pause(reason string) error {
	if s.Status != RecurringExpenseScheduleStatusActive {
		return sharedDomain.NewDomainError("invalid_status", "can only pause active schedules")
	}
	now := time.Now().UTC()
	s.Status = RecurringExpenseScheduleStatusPaused
	s.PausedAt = &now
	s.PausedReason = reason
	s.IncrementVersion()
	s.AddEvent(NewRecurringExpenseSchedulePausedEvent(s, reason, s.CreatedBy))
	return nil
}

// Resume transitions a paused schedule back to active and resets failure tracking.
func (s *RecurringExpenseSchedule) Resume() error {
	if s.Status != RecurringExpenseScheduleStatusPaused {
		return sharedDomain.NewDomainError("invalid_status", "can only resume paused schedules")
	}
	s.Status = RecurringExpenseScheduleStatusActive
	s.FailureCount = 0
	s.LastFailureReason = ""
	s.PausedAt = nil
	s.PausedReason = ""
	s.IncrementVersion()
	s.AddEvent(NewRecurringExpenseScheduleResumedEvent(s, s.CreatedBy))
	return nil
}

// Cancel permanently cancels the schedule. Only active or paused schedules can be cancelled.
func (s *RecurringExpenseSchedule) Cancel(reason string) error {
	if s.Status == RecurringExpenseScheduleStatusCompleted ||
		s.Status == RecurringExpenseScheduleStatusCancelled {
		return sharedDomain.NewDomainError("invalid_status", "schedule is already completed or cancelled")
	}
	s.Status = RecurringExpenseScheduleStatusCancelled
	s.IncrementVersion()
	s.AddEvent(NewRecurringExpenseScheduleCancelledEvent(s, reason, s.CreatedBy))
	return nil
}
