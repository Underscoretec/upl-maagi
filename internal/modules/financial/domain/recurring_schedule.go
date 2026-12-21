package domain

import (
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// RecurringScheduleFrequency defines how often invoices should be generated
type RecurringScheduleFrequency string

const (
	FrequencyWeekly     RecurringScheduleFrequency = "weekly"
	FrequencyBiweekly   RecurringScheduleFrequency = "biweekly"
	FrequencyMonthly    RecurringScheduleFrequency = "monthly"
	FrequencyQuarterly  RecurringScheduleFrequency = "quarterly"
	FrequencySemiannual RecurringScheduleFrequency = "semiannual"
	FrequencyAnnually   RecurringScheduleFrequency = "annually"
)

// RecurringScheduleStatus defines the current state of a recurring schedule
type RecurringScheduleStatus string

const (
	ScheduleStatusActive    RecurringScheduleStatus = "active"
	ScheduleStatusPaused    RecurringScheduleStatus = "paused"
	ScheduleStatusCompleted RecurringScheduleStatus = "completed"
	ScheduleStatusCancelled RecurringScheduleStatus = "cancelled"
)

// RecurringInvoiceSchedule represents a recurring invoice generation schedule
type RecurringInvoiceSchedule struct {
	sharedDomain.AggregateRoot

	// Schedule identification
	Name        string `json:"name"`
	Description string `json:"description"`

	// Client information
	ClientID   sharedDomain.ID `json:"client_id"`
	ClientName string          `json:"client_name"`
	// ClientSalutation is the renter's title code, read on load and never stored.
	ClientSalutation string `json:"client_salutation,omitempty"`
	ClientEmail      string `json:"client_email"`
	ClientPhone      string `json:"client_phone,omitempty"`

	// Invoice template details
	InvoiceTitle       string `json:"invoice_title"`
	InvoiceDescription string `json:"invoice_description"`
	Currency           string `json:"currency"`

	// Schedule configuration
	Frequency      RecurringScheduleFrequency `json:"frequency"`
	Interval       int                        `json:"interval"` // Every X frequencies
	StartDate      time.Time                  `json:"start_date"`
	EndDate        *time.Time                 `json:"end_date,omitempty"`
	NextGeneration time.Time                  `json:"next_generation"`

	// Invoice generation settings
	DaysInAdvance int  `json:"days_in_advance"` // Generate X days before due
	DueDaysOffset int  `json:"due_days_offset"` // Invoice due X days after generation
	AutoSend      bool `json:"auto_send"`

	// Status and limits
	Status            RecurringScheduleStatus `json:"status"`
	MaxOccurrences    *int                    `json:"max_occurrences,omitempty"` // Null = unlimited
	CurrentOccurrence int                     `json:"current_occurrence"`

	// Related entities
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	ContractID *sharedDomain.ID `json:"contract_id,omitempty"`
	ProjectID  *sharedDomain.ID `json:"project_id,omitempty"`

	// Invoice line items template (JSON array of InvoiceItemTemplate)
	ItemsTemplate sharedDomain.JSONRaw `json:"items_template"`

	// Tax and payment settings
	TaxRate        float64  `json:"tax_rate"`
	PaymentTerms   string   `json:"payment_terms"`
	PaymentMethods []string `json:"payment_methods"`

	// Template and branding
	Template string `json:"template,omitempty"`
	Language string `json:"language"`
	Notes    string `json:"notes,omitempty"`
	Terms    string `json:"terms,omitempty"`

	// Generation tracking
	LastGeneratedAt *time.Time       `json:"last_generated_at,omitempty"`
	LastInvoiceID   *sharedDomain.ID `json:"last_invoice_id,omitempty"`
	TotalGenerated  int              `json:"total_generated"`

	// Error tracking
	LastError    string `json:"last_error,omitempty"`
	FailureCount int    `json:"failure_count"`

	// Metadata
	Tags     []string             `json:"tags"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// InvoiceItemTemplate represents a template for invoice line items
type InvoiceItemTemplate struct {
	Description string             `json:"description"`
	Quantity    float64            `json:"quantity"`
	UnitPrice   sharedDomain.Money `json:"unit_price"`
	Category    string             `json:"category,omitempty"`
	ProductCode string             `json:"product_code,omitempty"`
	TaxRate     float64            `json:"tax_rate,omitempty"`
	PropertyID  *sharedDomain.ID   `json:"property_id,omitempty"`
	ServiceID   *sharedDomain.ID   `json:"service_id,omitempty"`
}

// NewRecurringInvoiceSchedule creates a new recurring invoice schedule
func NewRecurringInvoiceSchedule(
	clientID, tenantID, createdBy sharedDomain.ID,
	name, clientName, invoiceTitle string,
	frequency RecurringScheduleFrequency,
	startDate time.Time,
	currency string,
) *RecurringInvoiceSchedule {
	schedule := &RecurringInvoiceSchedule{
		AggregateRoot:     sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		Name:              name,
		ClientID:          clientID,
		ClientName:        clientName,
		InvoiceTitle:      invoiceTitle,
		Currency:          currency,
		Frequency:         frequency,
		Interval:          1,
		StartDate:         startDate,
		NextGeneration:    startDate,
		DaysInAdvance:     0,
		DueDaysOffset:     30,
		AutoSend:          false,
		Status:            ScheduleStatusActive,
		CurrentOccurrence: 0,
		TotalGenerated:    0,
		Language:          "fr",
		PaymentTerms:      "Net 30",
		PaymentMethods:    make([]string, 0),
		Tags:              make([]string, 0),
		ItemsTemplate:     sharedDomain.JSONRaw("[]"),
		Metadata:          sharedDomain.JSONRaw("{}"),
		FailureCount:      0,
	}

	// Calculate first generation date
	schedule.calculateNextGeneration()

	return schedule
}

// IsActive checks if the schedule is currently active
func (s *RecurringInvoiceSchedule) IsActive() bool {
	return s.Status == ScheduleStatusActive
}

// CanGenerate checks if the schedule can generate an invoice now
func (s *RecurringInvoiceSchedule) CanGenerate() bool {
	return s.CanGenerateAt(time.Now().UTC())
}

// CanGenerateAt checks if the schedule can generate an invoice at the specified time
func (s *RecurringInvoiceSchedule) CanGenerateAt(checkTime time.Time) bool {
	if !s.IsActive() {
		return false
	}

	// Check if it's time to generate
	if s.NextGeneration.After(checkTime) {
		return false
	}

	// Check if we've reached max occurrences
	if s.MaxOccurrences != nil && s.CurrentOccurrence >= *s.MaxOccurrences {
		return false
	}

	// Check if we've passed the end date
	if s.EndDate != nil && checkTime.After(*s.EndDate) {
		return false
	}

	return true
}

// MarkGenerated marks that an invoice has been generated from this schedule
func (s *RecurringInvoiceSchedule) MarkGenerated(invoiceID sharedDomain.ID) error {
	if !s.CanGenerate() {
		return sharedDomain.NewDomainError("schedule_not_ready", "Schedule is not ready for generation")
	}

	now := time.Now().UTC()

	s.CurrentOccurrence++
	s.TotalGenerated++
	s.LastGeneratedAt = &now
	s.LastInvoiceID = &invoiceID
	s.LastError = ""
	s.FailureCount = 0

	// Calculate next generation date
	s.calculateNextGeneration()

	// Check if we should complete the schedule
	if s.MaxOccurrences != nil && s.CurrentOccurrence >= *s.MaxOccurrences {
		s.Status = ScheduleStatusCompleted
	}

	if s.EndDate != nil && s.NextGeneration.After(*s.EndDate) {
		s.Status = ScheduleStatusCompleted
	}

	return nil
}

// MarkFailed marks that generation failed for this schedule
func (s *RecurringInvoiceSchedule) MarkFailed(errorMsg string) {
	s.LastError = errorMsg
	s.FailureCount++

	// If too many failures, pause the schedule
	if s.FailureCount >= 5 {
		s.Status = ScheduleStatusPaused
	} else {
		// Retry in 1 hour
		s.NextGeneration = time.Now().UTC().Add(1 * time.Hour)
	}
}

// Pause pauses the schedule
func (s *RecurringInvoiceSchedule) Pause() error {
	if s.Status != ScheduleStatusActive {
		return sharedDomain.NewDomainError("invalid_status", "Can only pause active schedules")
	}

	s.Status = ScheduleStatusPaused
	return nil
}

// Resume resumes a paused schedule
func (s *RecurringInvoiceSchedule) Resume() error {
	if s.Status != ScheduleStatusPaused {
		return sharedDomain.NewDomainError("invalid_status", "Can only resume paused schedules")
	}

	s.Status = ScheduleStatusActive
	s.FailureCount = 0
	s.LastError = ""

	// Recalculate next generation date
	s.calculateNextGeneration()

	return nil
}

// Cancel cancels the schedule permanently
func (s *RecurringInvoiceSchedule) Cancel() error {
	if s.Status == ScheduleStatusCompleted || s.Status == ScheduleStatusCancelled {
		return sharedDomain.NewDomainError("invalid_status", "Schedule is already completed or cancelled")
	}

	s.Status = ScheduleStatusCancelled
	return nil
}

// UpdateItemsTemplate updates the invoice items template
func (s *RecurringInvoiceSchedule) UpdateItemsTemplate(items []InvoiceItemTemplate) error {
	if len(items) == 0 {
		return sharedDomain.NewDomainError("invalid_items", "At least one item template is required")
	}

	itemsJSON, err := json.Marshal(items)
	if err != nil {
		return sharedDomain.NewDomainError("invalid_items", "Failed to serialize items template")
	}

	s.ItemsTemplate = sharedDomain.JSONRaw(itemsJSON)
	return nil
}

// GetItemsTemplate returns the parsed items template
func (s *RecurringInvoiceSchedule) GetItemsTemplate() ([]InvoiceItemTemplate, error) {
	var items []InvoiceItemTemplate

	if len(s.ItemsTemplate) == 0 {
		return items, nil
	}

	err := json.Unmarshal(s.ItemsTemplate, &items)
	if err != nil {
		return nil, sharedDomain.NewDomainError("invalid_items", "Failed to parse items template")
	}

	return items, nil
}

// calculateNextGeneration calculates the next generation date based on frequency and interval
func (s *RecurringInvoiceSchedule) calculateNextGeneration() {
	baseDate := s.StartDate

	// If we've already generated invoices, start from the last generation date
	if s.LastGeneratedAt != nil {
		baseDate = *s.LastGeneratedAt
	}

	var nextDate time.Time

	switch s.Frequency {
	case FrequencyWeekly:
		nextDate = baseDate.AddDate(0, 0, 7*s.Interval)
	case FrequencyBiweekly:
		nextDate = baseDate.AddDate(0, 0, 14*s.Interval)
	case FrequencyMonthly:
		nextDate = baseDate.AddDate(0, s.Interval, 0)
	case FrequencyQuarterly:
		nextDate = baseDate.AddDate(0, 3*s.Interval, 0)
	case FrequencySemiannual:
		nextDate = baseDate.AddDate(0, 6*s.Interval, 0)
	case FrequencyAnnually:
		nextDate = baseDate.AddDate(s.Interval, 0, 0)
	default:
		// Default to monthly if frequency is invalid
		nextDate = baseDate.AddDate(0, s.Interval, 0)
	}

	// Subtract days in advance
	nextDate = nextDate.AddDate(0, 0, -s.DaysInAdvance)

	s.NextGeneration = nextDate
}

// GetDueDate calculates the due date for an invoice generated on the given date
func (s *RecurringInvoiceSchedule) GetDueDate(generationDate time.Time) time.Time {
	return generationDate.AddDate(0, 0, s.DueDaysOffset)
}

// TableName returns the table name for GORM
func (RecurringInvoiceSchedule) TableName() string {
	return "financial.recurring_invoice_schedules"
}

// ParseRecurringScheduleFrequency converts string to domain frequency type
func ParseRecurringScheduleFrequency(frequency string) (RecurringScheduleFrequency, error) {
	switch frequency {
	case "weekly":
		return FrequencyWeekly, nil
	case "biweekly":
		return FrequencyBiweekly, nil
	case "monthly":
		return FrequencyMonthly, nil
	case "quarterly":
		return FrequencyQuarterly, nil
	case "semiannual":
		return FrequencySemiannual, nil
	case "annually":
		return FrequencyAnnually, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_frequency", "Invalid recurring schedule frequency: "+frequency)
	}
}

// ParseRecurringScheduleStatus converts string to domain status type
func ParseRecurringScheduleStatus(status string) (RecurringScheduleStatus, error) {
	switch status {
	case "active":
		return ScheduleStatusActive, nil
	case "paused":
		return ScheduleStatusPaused, nil
	case "completed":
		return ScheduleStatusCompleted, nil
	case "cancelled":
		return ScheduleStatusCancelled, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_status", "Invalid recurring schedule status: "+status)
	}
}
