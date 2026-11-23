package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RecurringScheduleService provides CRUD operations for recurring invoice schedules
type RecurringScheduleService struct {
	scheduleRepo domain.RecurringInvoiceScheduleRepository
	eventBus     sharedDomain.EventBus
	logger       sharedDomain.Logger
}

// NewRecurringScheduleService creates a new recurring schedule service
func NewRecurringScheduleService(
	scheduleRepo domain.RecurringInvoiceScheduleRepository,
	eventBus sharedDomain.EventBus,
	logger sharedDomain.Logger,
) *RecurringScheduleService {
	return &RecurringScheduleService{
		scheduleRepo: scheduleRepo,
		eventBus:     eventBus,
		logger:       logger,
	}
}

// CreateScheduleRequest represents the request to create a recurring schedule
type CreateScheduleRequest struct {
	Name               string                            `json:"name"`
	Description        string                            `json:"description"`
	ClientID           sharedDomain.ID                   `json:"client_id"`
	ClientName         string                            `json:"client_name"`
	ClientEmail        string                            `json:"client_email"`
	ClientPhone        string                            `json:"client_phone,omitempty"`
	InvoiceTitle       string                            `json:"invoice_title"`
	InvoiceDescription string                            `json:"invoice_description"`
	Currency           string                            `json:"currency"`
	Frequency          domain.RecurringScheduleFrequency `json:"frequency"`
	Interval           int                               `json:"interval"`
	StartDate          time.Time                         `json:"start_date"`
	EndDate            *time.Time                        `json:"end_date,omitempty"`
	DaysInAdvance      int                               `json:"days_in_advance"`
	DueDaysOffset      int                               `json:"due_days_offset"`
	AutoSend           bool                              `json:"auto_send"`
	MaxOccurrences     *int                              `json:"max_occurrences,omitempty"`
	PropertyID         *sharedDomain.ID                  `json:"property_id,omitempty"`
	ContractID         *sharedDomain.ID                  `json:"contract_id,omitempty"`
	ProjectID          *sharedDomain.ID                  `json:"project_id,omitempty"`
	Items              []domain.InvoiceItemTemplate      `json:"items"`
	TaxRate            float64                           `json:"tax_rate"`
	PaymentTerms       string                            `json:"payment_terms"`
	PaymentMethods     []string                          `json:"payment_methods"`
	Template           string                            `json:"template,omitempty"`
	Language           string                            `json:"language,omitempty"`
	Notes              string                            `json:"notes,omitempty"`
	Terms              string                            `json:"terms,omitempty"`
	Tags               []string                          `json:"tags,omitempty"`
}

// UpdateScheduleRequest represents the request to update a recurring schedule
type UpdateScheduleRequest struct {
	Name               *string                            `json:"name,omitempty"`
	Description        *string                            `json:"description,omitempty"`
	ClientEmail        *string                            `json:"client_email,omitempty"`
	ClientPhone        *string                            `json:"client_phone,omitempty"`
	InvoiceTitle       *string                            `json:"invoice_title,omitempty"`
	InvoiceDescription *string                            `json:"invoice_description,omitempty"`
	Currency           *string                            `json:"currency,omitempty"`
	Frequency          *domain.RecurringScheduleFrequency `json:"frequency,omitempty"`
	Interval           *int                               `json:"interval,omitempty"`
	EndDate            *time.Time                         `json:"end_date,omitempty"`
	DaysInAdvance      *int                               `json:"days_in_advance,omitempty"`
	DueDaysOffset      *int                               `json:"due_days_offset,omitempty"`
	AutoSend           *bool                              `json:"auto_send,omitempty"`
	MaxOccurrences     *int                               `json:"max_occurrences,omitempty"`
	Items              []domain.InvoiceItemTemplate       `json:"items,omitempty"`
	TaxRate            *float64                           `json:"tax_rate,omitempty"`
	PaymentTerms       *string                            `json:"payment_terms,omitempty"`
	PaymentMethods     []string                           `json:"payment_methods,omitempty"`
	Template           *string                            `json:"template,omitempty"`
	Language           *string                            `json:"language,omitempty"`
	Notes              *string                            `json:"notes,omitempty"`
	Terms              *string                            `json:"terms,omitempty"`
	Tags               []string                           `json:"tags,omitempty"`
}

// CreateSchedule creates a new recurring invoice schedule
func (s *RecurringScheduleService) CreateSchedule(
	ctx context.Context,
	request CreateScheduleRequest,
	tenantID, createdBy sharedDomain.ID,
) (*domain.RecurringInvoiceSchedule, error) {
	s.logger.Info("Creating recurring invoice schedule",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "client_id", Value: request.ClientID.String()},
		sharedDomain.Field{Key: "name", Value: request.Name},
		sharedDomain.Field{Key: "frequency", Value: request.Frequency})

	// Validate request
	if err := s.validateCreateRequest(request); err != nil {
		return nil, err
	}

	// Create schedule
	schedule := domain.NewRecurringInvoiceSchedule(
		request.ClientID,
		tenantID,
		createdBy,
		request.Name,
		request.ClientName,
		request.InvoiceTitle,
		request.Frequency,
		request.StartDate,
		request.Currency,
	)

	// Set optional fields
	schedule.Description = request.Description
	schedule.ClientEmail = request.ClientEmail
	schedule.ClientPhone = request.ClientPhone
	schedule.InvoiceDescription = request.InvoiceDescription
	schedule.Interval = request.Interval
	schedule.EndDate = request.EndDate
	schedule.DaysInAdvance = request.DaysInAdvance
	schedule.DueDaysOffset = request.DueDaysOffset
	schedule.AutoSend = request.AutoSend
	schedule.MaxOccurrences = request.MaxOccurrences
	schedule.PropertyID = request.PropertyID
	schedule.ContractID = request.ContractID
	schedule.ProjectID = request.ProjectID
	schedule.TaxRate = request.TaxRate
	schedule.PaymentTerms = request.PaymentTerms
	schedule.PaymentMethods = request.PaymentMethods
	schedule.Template = request.Template
	schedule.Language = request.Language
	schedule.Notes = request.Notes
	schedule.Terms = request.Terms
	schedule.Tags = request.Tags

	// Set items template
	if len(request.Items) > 0 {
		if err := schedule.UpdateItemsTemplate(request.Items); err != nil {
			return nil, fmt.Errorf("failed to set items template: %w", err)
		}
	}

	// Save to repository
	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}

	s.logger.Info("Created recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "next_generation", Value: schedule.NextGeneration})

	return schedule, nil
}

// GetScheduleByID retrieves a recurring schedule by ID
func (s *RecurringScheduleService) GetScheduleByID(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.RecurringInvoiceSchedule, error) {
	schedule, err := s.scheduleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	if schedule.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("schedule_not_found", "Schedule not found")
	}

	return schedule, nil
}

// UpdateSchedule updates an existing recurring schedule
func (s *RecurringScheduleService) UpdateSchedule(
	ctx context.Context,
	id sharedDomain.ID,
	request UpdateScheduleRequest,
	tenantID, updatedBy sharedDomain.ID,
) (*domain.RecurringInvoiceSchedule, error) {
	s.logger.Info("Updating recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_id", Value: id.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	// Get existing schedule
	schedule, err := s.GetScheduleByID(ctx, id, tenantID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if request.Name != nil {
		schedule.Name = *request.Name
	}
	if request.Description != nil {
		schedule.Description = *request.Description
	}
	if request.ClientEmail != nil {
		schedule.ClientEmail = *request.ClientEmail
	}
	if request.ClientPhone != nil {
		schedule.ClientPhone = *request.ClientPhone
	}
	if request.InvoiceTitle != nil {
		schedule.InvoiceTitle = *request.InvoiceTitle
	}
	if request.InvoiceDescription != nil {
		schedule.InvoiceDescription = *request.InvoiceDescription
	}
	if request.Currency != nil {
		schedule.Currency = *request.Currency
	}
	if request.Frequency != nil {
		schedule.Frequency = *request.Frequency
	}
	if request.Interval != nil {
		schedule.Interval = *request.Interval
	}
	if request.EndDate != nil {
		schedule.EndDate = request.EndDate
	}
	if request.DaysInAdvance != nil {
		schedule.DaysInAdvance = *request.DaysInAdvance
	}
	if request.DueDaysOffset != nil {
		schedule.DueDaysOffset = *request.DueDaysOffset
	}
	if request.AutoSend != nil {
		schedule.AutoSend = *request.AutoSend
	}
	if request.MaxOccurrences != nil {
		schedule.MaxOccurrences = request.MaxOccurrences
	}
	if len(request.Items) > 0 {
		if err := schedule.UpdateItemsTemplate(request.Items); err != nil {
			return nil, fmt.Errorf("failed to update items template: %w", err)
		}
	}
	if request.TaxRate != nil {
		schedule.TaxRate = *request.TaxRate
	}
	if request.PaymentTerms != nil {
		schedule.PaymentTerms = *request.PaymentTerms
	}
	if len(request.PaymentMethods) > 0 {
		schedule.PaymentMethods = request.PaymentMethods
	}
	if request.Template != nil {
		schedule.Template = *request.Template
	}
	if request.Language != nil {
		schedule.Language = *request.Language
	}
	if request.Notes != nil {
		schedule.Notes = *request.Notes
	}
	if request.Terms != nil {
		schedule.Terms = *request.Terms
	}
	if len(request.Tags) > 0 {
		schedule.Tags = request.Tags
	}

	// Update metadata
	schedule.UpdatedBy = updatedBy
	schedule.UpdatedAt = time.Now().UTC()

	// Save to repository
	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return nil, fmt.Errorf("failed to update schedule: %w", err)
	}

	s.logger.Info("Updated recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	return schedule, nil
}

// PauseSchedule pauses a recurring schedule
func (s *RecurringScheduleService) PauseSchedule(ctx context.Context, id, tenantID, pausedBy sharedDomain.ID) error {
	schedule, err := s.GetScheduleByID(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if err := schedule.Pause(); err != nil {
		return err
	}

	schedule.UpdatedBy = pausedBy
	schedule.UpdatedAt = time.Now().UTC()

	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return fmt.Errorf("failed to pause schedule: %w", err)
	}

	s.logger.Info("Paused recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// ResumeSchedule resumes a paused recurring schedule
func (s *RecurringScheduleService) ResumeSchedule(ctx context.Context, id, tenantID, resumedBy sharedDomain.ID) error {
	schedule, err := s.GetScheduleByID(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if err := schedule.Resume(); err != nil {
		return err
	}

	schedule.UpdatedBy = resumedBy
	schedule.UpdatedAt = time.Now().UTC()

	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return fmt.Errorf("failed to resume schedule: %w", err)
	}

	s.logger.Info("Resumed recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// CancelSchedule cancels a recurring schedule permanently
func (s *RecurringScheduleService) CancelSchedule(ctx context.Context, id, tenantID, cancelledBy sharedDomain.ID) error {
	schedule, err := s.GetScheduleByID(ctx, id, tenantID)
	if err != nil {
		return err
	}

	if err := schedule.Cancel(); err != nil {
		return err
	}

	schedule.UpdatedBy = cancelledBy
	schedule.UpdatedAt = time.Now().UTC()

	if err := s.scheduleRepo.Update(ctx, schedule); err != nil {
		return fmt.Errorf("failed to cancel schedule: %w", err)
	}

	s.logger.Info("Cancelled recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()})

	return nil
}

// GetSchedules retrieves recurring schedules with pagination and filtering
func (s *RecurringScheduleService) GetSchedules(
	ctx context.Context,
	tenantID sharedDomain.ID,
	limit, offset int,
	status *domain.RecurringScheduleStatus,
	clientID *sharedDomain.ID,
) ([]*domain.RecurringInvoiceSchedule, int64, error) {
	if status != nil {
		return s.scheduleRepo.GetByStatus(ctx, *status, tenantID, limit, offset)
	}
	if clientID != nil {
		return s.scheduleRepo.GetByClient(ctx, *clientID, tenantID, limit, offset)
	}
	return s.scheduleRepo.GetByTenant(ctx, tenantID, limit, offset)
}

// GetScheduleStats retrieves statistics for recurring schedules
func (s *RecurringScheduleService) GetScheduleStats(ctx context.Context, tenantID sharedDomain.ID) (*domain.ScheduleStats, error) {
	return s.scheduleRepo.GetScheduleStats(ctx, tenantID)
}

// GetUpcomingGenerations retrieves schedules with upcoming generations
func (s *RecurringScheduleService) GetUpcomingGenerations(ctx context.Context, tenantID sharedDomain.ID, daysAhead int) ([]*domain.RecurringInvoiceSchedule, error) {
	return s.scheduleRepo.GetUpcomingGenerations(ctx, tenantID, daysAhead)
}

// validateCreateRequest validates the create schedule request
func (s *RecurringScheduleService) validateCreateRequest(request CreateScheduleRequest) error {
	if request.Name == "" {
		return sharedDomain.NewValidationError("name", "Name is required")
	}
	if request.ClientID.IsEmpty() {
		return sharedDomain.NewValidationError("client_id", "Client ID is required")
	}
	if request.ClientName == "" {
		return sharedDomain.NewValidationError("client_name", "Client name is required")
	}
	if request.InvoiceTitle == "" {
		return sharedDomain.NewValidationError("invoice_title", "Invoice title is required")
	}
	if request.Currency == "" {
		return sharedDomain.NewValidationError("currency", "Currency is required")
	}
	if request.Frequency == "" {
		return sharedDomain.NewValidationError("frequency", "Frequency is required")
	}
	if request.Interval <= 0 {
		return sharedDomain.NewValidationError("interval", "Interval must be greater than 0")
	}
	if request.StartDate.IsZero() {
		return sharedDomain.NewValidationError("start_date", "Start date is required")
	}
	if request.DueDaysOffset < 0 {
		return sharedDomain.NewValidationError("due_days_offset", "Due days offset cannot be negative")
	}
	if len(request.Items) == 0 {
		return sharedDomain.NewValidationError("items", "At least one item is required")
	}

	// Validate items
	for i, item := range request.Items {
		if item.Description == "" {
			return sharedDomain.NewValidationError(fmt.Sprintf("items[%d].description", i), "Item description is required")
		}
		if item.Quantity <= 0 {
			return sharedDomain.NewValidationError(fmt.Sprintf("items[%d].quantity", i), "Item quantity must be greater than 0")
		}
		if item.UnitPrice.Amount <= 0 {
			return sharedDomain.NewValidationError(fmt.Sprintf("items[%d].unit_price", i), "Item unit price must be greater than 0")
		}
	}

	return nil
}
