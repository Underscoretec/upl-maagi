package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"

)

// RecurringInvoiceGenerationService handles the generation of invoices from recurring schedules
type RecurringInvoiceGenerationService struct {
	scheduleRepo   domain.RecurringInvoiceScheduleRepository
	invoiceRepo    domain.InvoiceRepository
	invoiceService *InvoiceService
	outboxStore outbox.Writer
	logger         sharedDomain.Logger
}

// NewRecurringInvoiceGenerationService creates a new invoice generation service
func NewRecurringInvoiceGenerationService(
	scheduleRepo domain.RecurringInvoiceScheduleRepository,
	invoiceRepo domain.InvoiceRepository,
	invoiceService *InvoiceService,
	outboxStore outbox.Writer,
	logger sharedDomain.Logger,
) *RecurringInvoiceGenerationService {
	return &RecurringInvoiceGenerationService{
		scheduleRepo:   scheduleRepo,
		invoiceRepo:    invoiceRepo,
		invoiceService: invoiceService,
		outboxStore:    outboxStore,
		logger:         logger,
	}
}

// GenerateScheduledInvoices finds and processes all schedules due for invoice generation
func (s *RecurringInvoiceGenerationService) GenerateScheduledInvoices(ctx context.Context, tenantID sharedDomain.ID) (*GenerationResult, error) {
	s.logger.Info("Starting scheduled invoice generation",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "timestamp", Value: time.Now().UTC()})

	// Get all schedules due for generation
	schedules, err := s.scheduleRepo.GetSchedulesDueForGeneration(ctx, tenantID, time.Now().UTC())
	if err != nil {
		s.logger.Error("Failed to get schedules due for generation",
			sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to get schedules due for generation: %w", err)
	}

	result := &GenerationResult{
		TotalSchedules:      len(schedules),
		SuccessfulGenerated: 0,
		FailedGenerated:     0,
		GeneratedInvoices:   make([]sharedDomain.ID, 0),
		Errors:              make([]GenerationError, 0),
		StartTime:           time.Now().UTC(),
	}

	// Process each schedule
	for _, schedule := range schedules {
		invoiceID, err := s.GenerateInvoiceFromSchedule(ctx, schedule)
		if err != nil {
			s.logger.Error("Failed to generate invoice from schedule",
				sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})

			result.FailedGenerated++
			result.Errors = append(result.Errors, GenerationError{
				ScheduleID: schedule.ID,
				Error:      err.Error(),
				Timestamp:  time.Now().UTC(),
			})

			// Mark schedule as failed
			schedule.MarkFailed(err.Error())
			if updateErr := s.scheduleRepo.Update(ctx, schedule); updateErr != nil {
				s.logger.Error("Failed to update schedule after failure",
					sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
					sharedDomain.Field{Key: "error", Value: updateErr.Error()})
			}
		} else {
			result.SuccessfulGenerated++
			result.GeneratedInvoices = append(result.GeneratedInvoices, invoiceID)
		}
	}

	result.EndTime = time.Now().UTC()
	result.Duration = result.EndTime.Sub(result.StartTime)

	s.logger.Info("Completed scheduled invoice generation",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "total_schedules", Value: result.TotalSchedules},
		sharedDomain.Field{Key: "successful_generated", Value: result.SuccessfulGenerated},
		sharedDomain.Field{Key: "failed_generated", Value: result.FailedGenerated},
		sharedDomain.Field{Key: "duration_seconds", Value: result.Duration.Seconds()})

	return result, nil
}

// GenerateInvoiceFromSchedule generates a single invoice from a recurring schedule
func (s *RecurringInvoiceGenerationService) GenerateInvoiceFromSchedule(ctx context.Context, schedule *domain.RecurringInvoiceSchedule) (sharedDomain.ID, error) {
	emptyID := sharedDomain.ID{}

	if !schedule.CanGenerate() {
		return emptyID, sharedDomain.NewDomainError("schedule_not_ready", "Schedule is not ready for generation")
	}

	s.logger.Debug("Generating invoice from schedule",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "client_id", Value: schedule.ClientID.String()},
		sharedDomain.Field{Key: "frequency", Value: schedule.Frequency},
		sharedDomain.Field{Key: "occurrence", Value: schedule.CurrentOccurrence + 1})

	// Get the items template
	itemTemplates, err := schedule.GetItemsTemplate()
	if err != nil {
		return emptyID, fmt.Errorf("failed to get items template: %w", err)
	}

	if len(itemTemplates) == 0 {
		return emptyID, sharedDomain.NewDomainError("no_items", "Schedule has no invoice items configured")
	}

	// Create the invoice
	generationDate := time.Now().UTC()
	dueDate := schedule.GetDueDate(generationDate)

	// Build invoice title with occurrence number
	invoiceTitle := fmt.Sprintf("%s (#%d)", schedule.InvoiceTitle, schedule.CurrentOccurrence+1)

	createRequest := CreateInvoiceRequest{
		ClientID:            schedule.ClientID,
		ClientName:          schedule.ClientName,
		ClientEmail:         schedule.ClientEmail,
		ClientPhone:         schedule.ClientPhone,
		Title:               invoiceTitle,
		Description:         schedule.InvoiceDescription,
		Currency:            schedule.Currency,
		Type:                "rental", // Default to rental for recurring schedules
		DueDate:             &dueDate,
		PropertyID:          schedule.PropertyID,
		ContractID:          schedule.ContractID,
		ProjectID:           schedule.ProjectID,
		PaymentTerms:        schedule.PaymentTerms,
		Template:            schedule.Template,
		Language:            schedule.Language,
		Notes:               schedule.Notes,
		Terms:               schedule.Terms,
		TaxRate:             schedule.TaxRate,
		Items:               make([]CreateInvoiceItemRequest, 0, len(itemTemplates)),
		RecurringScheduleID: &schedule.ID,
		ScheduleOccurrence:  &[]int{schedule.CurrentOccurrence + 1}[0],
		// AutoSend flows onto the invoice.created event CreateInvoice now emits.
		AutoSend: schedule.AutoSend,
	}

	// Convert item templates to invoice items
	for _, template := range itemTemplates {
		itemRequest := CreateInvoiceItemRequest{
			Description: template.Description,
			Quantity:    template.Quantity,
			UnitPrice:   template.UnitPrice,
			Category:    template.Category,
			ProductCode: template.ProductCode,
			TaxRate:     template.TaxRate,
			PropertyID:  template.PropertyID,
			ServiceID:   template.ServiceID,
		}
		createRequest.Items = append(createRequest.Items, itemRequest)
	}

	// Create the invoice
	invoice, err := s.invoiceService.CreateInvoice(ctx, createRequest, schedule.TenantID, schedule.CreatedBy)
	if err != nil {
		return emptyID, fmt.Errorf("failed to create invoice: %w", err)
	}

	// invoice.created is emitted by CreateInvoice (Option A) — the recurring
	// metadata (schedule id, occurrence, property, contract, auto-send) is
	// carried on createRequest, so the event the handler consumes is complete.
	// No separate emit here (was a duplicate, causing double-render).

	// Auto-send if configured
	if schedule.AutoSend {
		_, err = s.invoiceService.SendInvoice(ctx, invoice.ID, schedule.ClientEmail, "Automatically generated invoice", false, schedule.TenantID, schedule.CreatedBy)
		if err != nil {
			s.logger.Error("Failed to auto-send generated invoice",
				sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
				sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			// Don't fail the generation, just log the error
		}
	}

	// Mark the schedule as generated
	err = schedule.MarkGenerated(invoice.ID)
	if err != nil {
		return emptyID, fmt.Errorf("failed to mark schedule as generated: %w", err)
	}

	// Update the schedule
	err = s.scheduleRepo.Update(ctx, schedule)
	if err != nil {
		return emptyID, fmt.Errorf("failed to update schedule: %w", err)
	}

	s.logger.Info("Successfully generated invoice from schedule",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "client_id", Value: schedule.ClientID.String()},
		sharedDomain.Field{Key: "amount", Value: invoice.TotalAmount.Amount},
		sharedDomain.Field{Key: "currency", Value: invoice.Currency},
		sharedDomain.Field{Key: "due_date", Value: dueDate},
		sharedDomain.Field{Key: "auto_sent", Value: schedule.AutoSend})

	return invoice.ID, nil
}

// PreviewInvoiceFromSchedule generates a preview of what the next invoice would look like
func (s *RecurringInvoiceGenerationService) PreviewInvoiceFromSchedule(ctx context.Context, scheduleID, tenantID sharedDomain.ID) (*InvoicePreview, error) {
	// Get the schedule
	schedule, err := s.scheduleRepo.GetByID(ctx, scheduleID)
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	if schedule.TenantID != tenantID {
		return nil, sharedDomain.NewDomainError("unauthorized", "Schedule not found")
	}

	// Get the items template
	itemTemplates, err := schedule.GetItemsTemplate()
	if err != nil {
		return nil, fmt.Errorf("failed to get items template: %w", err)
	}

	// Calculate preview data
	generationDate := time.Now().UTC()
	if schedule.NextGeneration.After(generationDate) {
		generationDate = schedule.NextGeneration
	}

	dueDate := schedule.GetDueDate(generationDate)
	invoiceTitle := fmt.Sprintf("%s (#%d)", schedule.InvoiceTitle, schedule.CurrentOccurrence+1)

	// Calculate totals
	var subtotal, taxTotal int64
	previewItems := make([]InvoiceItemPreview, 0, len(itemTemplates))

	for _, template := range itemTemplates {
		totalPrice := sharedDomain.Money{
			Amount:   int64(template.Quantity * float64(template.UnitPrice.Amount)),
			Currency: template.UnitPrice.Currency,
		}

		taxAmount := sharedDomain.Money{
			Amount:   int64(float64(totalPrice.Amount) * template.TaxRate / 100),
			Currency: template.UnitPrice.Currency,
		}

		subtotal += totalPrice.Amount
		taxTotal += taxAmount.Amount

		previewItems = append(previewItems, InvoiceItemPreview{
			Description: template.Description,
			Quantity:    template.Quantity,
			UnitPrice:   template.UnitPrice,
			TotalPrice:  totalPrice,
			TaxRate:     template.TaxRate,
			TaxAmount:   taxAmount,
			Category:    template.Category,
		})
	}

	preview := &InvoicePreview{
		ScheduleID:     schedule.ID,
		Title:          invoiceTitle,
		Description:    schedule.InvoiceDescription,
		ClientName:     schedule.ClientName,
		Currency:       schedule.Currency,
		GenerationDate: generationDate,
		DueDate:        dueDate,
		Occurrence:     schedule.CurrentOccurrence + 1,
		Items:          previewItems,
		SubtotalAmount: sharedDomain.Money{Amount: subtotal, Currency: schedule.Currency},
		TaxAmount:      sharedDomain.Money{Amount: taxTotal, Currency: schedule.Currency},
		TotalAmount:    sharedDomain.Money{Amount: subtotal + taxTotal, Currency: schedule.Currency},
		PaymentTerms:   schedule.PaymentTerms,
		Language:       schedule.Language,
		AutoSend:       schedule.AutoSend,
	}

	return preview, nil
}

// GenerationResult represents the result of a scheduled invoice generation run
type GenerationResult struct {
	TotalSchedules      int               `json:"total_schedules"`
	SuccessfulGenerated int               `json:"successful_generated"`
	FailedGenerated     int               `json:"failed_generated"`
	GeneratedInvoices   []sharedDomain.ID `json:"generated_invoices"`
	Errors              []GenerationError `json:"errors"`
	StartTime           time.Time         `json:"start_time"`
	EndTime             time.Time         `json:"end_time"`
	Duration            time.Duration     `json:"duration"`
}

// GenerationError represents an error that occurred during invoice generation
type GenerationError struct {
	ScheduleID sharedDomain.ID `json:"schedule_id"`
	Error      string          `json:"error"`
	Timestamp  time.Time       `json:"timestamp"`
}

// InvoicePreview represents a preview of an invoice to be generated
type InvoicePreview struct {
	ScheduleID     sharedDomain.ID      `json:"schedule_id"`
	Title          string               `json:"title"`
	Description    string               `json:"description"`
	ClientName     string               `json:"client_name"`
	Currency       string               `json:"currency"`
	GenerationDate time.Time            `json:"generation_date"`
	DueDate        time.Time            `json:"due_date"`
	Occurrence     int                  `json:"occurrence"`
	Items          []InvoiceItemPreview `json:"items"`
	SubtotalAmount sharedDomain.Money   `json:"subtotal_amount"`
	TaxAmount      sharedDomain.Money   `json:"tax_amount"`
	TotalAmount    sharedDomain.Money   `json:"total_amount"`
	PaymentTerms   string               `json:"payment_terms"`
	Language       string               `json:"language"`
	AutoSend       bool                 `json:"auto_send"`
}

// InvoiceItemPreview represents a preview of an invoice line item
type InvoiceItemPreview struct {
	Description string             `json:"description"`
	Quantity    float64            `json:"quantity"`
	UnitPrice   sharedDomain.Money `json:"unit_price"`
	TotalPrice  sharedDomain.Money `json:"total_price"`
	TaxRate     float64            `json:"tax_rate"`
	TaxAmount   sharedDomain.Money `json:"tax_amount"`
	Category    string             `json:"category,omitempty"`
}

// GenerateImmediateAndScheduleRequest represents a request to generate an invoice immediately and create a recurring schedule
type GenerateImmediateAndScheduleRequest struct {
	// Client information
	ClientID    sharedDomain.ID `json:"client_id"`
	ClientName  string          `json:"client_name"`
	ClientEmail string          `json:"client_email"`
	ClientPhone string          `json:"client_phone,omitempty"`

	// Invoice details
	InvoiceTitle       string  `json:"invoice_title"`
	InvoiceDescription string  `json:"invoice_description"`
	Currency           string  `json:"currency"`
	TaxRate            float64 `json:"tax_rate"`
	Items              []CreateInvoiceItemRequest

	// Schedule details
	ScheduleName        string                            `json:"schedule_name"`
	ScheduleDescription string                            `json:"schedule_description"`
	Frequency           domain.RecurringScheduleFrequency `json:"frequency"`
	Interval            int                               `json:"interval"`
	StartDate           time.Time                         `json:"start_date"`
	EndDate             *time.Time                        `json:"end_date,omitempty"`
	DaysInAdvance       int                               `json:"days_in_advance"`
	DueDaysOffset       int                               `json:"due_days_offset"`
	AutoSend            bool                              `json:"auto_send"`
	MaxOccurrences      *int                              `json:"max_occurrences,omitempty"`

	// Optional references
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	ContractID *sharedDomain.ID `json:"contract_id,omitempty"`
	ProjectID  *sharedDomain.ID `json:"project_id,omitempty"`

	// Additional details
	PaymentTerms   string   `json:"payment_terms"`
	PaymentMethods []string `json:"payment_methods"`
	Template       string   `json:"template,omitempty"`
	Language       string   `json:"language,omitempty"`
	Notes          string   `json:"notes,omitempty"`
	Terms          string   `json:"terms,omitempty"`
	Tags           []string `json:"tags,omitempty"`
}

// GenerateImmediateAndScheduleResult represents the result of generating an immediate invoice and creating a schedule
type GenerateImmediateAndScheduleResult struct {
	Invoice          *domain.Invoice                  `json:"invoice"`
	InvoiceID        sharedDomain.ID                  `json:"invoice_id"`
	InvoiceNumber    string                           `json:"invoice_number"`
	Schedule         *domain.RecurringInvoiceSchedule `json:"schedule"`
	ScheduleID       sharedDomain.ID                  `json:"schedule_id"`
	PDFGenerated     bool                             `json:"pdf_generated"`
	EmailSent        bool                             `json:"email_sent"`
	NextGenerationAt time.Time                        `json:"next_generation_at"`
	TotalAmount      sharedDomain.Money               `json:"total_amount"`
	Message          string                           `json:"message"`
}

// GenerateImmediateInvoiceAndSchedule generates an invoice immediately and creates a recurring schedule
// This combines two operations:
// 1. Creates and generates an invoice immediately (with PDF generation)
// 2. Creates a recurring schedule for future automated invoice generation
func (s *RecurringInvoiceGenerationService) GenerateImmediateInvoiceAndSchedule(
	ctx context.Context,
	request GenerateImmediateAndScheduleRequest,
	tenantID, createdBy sharedDomain.ID,
) (*GenerateImmediateAndScheduleResult, error) {
	s.logger.Info("Starting immediate invoice generation and schedule creation",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "client_id", Value: request.ClientID.String()},
		sharedDomain.Field{Key: "schedule_name", Value: request.ScheduleName})

	// Step 1: Generate the immediate invoice
	s.logger.Debug("Creating immediate invoice",
		sharedDomain.Field{Key: "invoice_title", Value: request.InvoiceTitle})

	dueDate := time.Now().UTC().AddDate(0, 0, request.DueDaysOffset)

	createInvoiceRequest := CreateInvoiceRequest{
		ClientID:     request.ClientID,
		ClientName:   request.ClientName,
		ClientEmail:  request.ClientEmail,
		ClientPhone:  request.ClientPhone,
		Title:        request.InvoiceTitle,
		Description:  request.InvoiceDescription,
		Currency:     request.Currency,
		Type:         "rental", // Default to rental
		DueDate:      &dueDate,
		PropertyID:   request.PropertyID,
		ContractID:   request.ContractID,
		ProjectID:    request.ProjectID,
		PaymentTerms: request.PaymentTerms,
		Template:     request.Template,
		Language:     request.Language,
		Notes:        request.Notes,
		Terms:        request.Terms,
		TaxRate:      request.TaxRate,
		Items:        request.Items,
		AutoGenerate: true, // Always generate PDF for immediate invoice
		AutoSend:     request.AutoSend,
		Tags:         request.Tags,
	}

	invoice, err := s.invoiceService.CreateInvoice(ctx, createInvoiceRequest, tenantID, createdBy)
	if err != nil {
		s.logger.Error("Failed to create immediate invoice",
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create immediate invoice: %w", err)
	}

	s.logger.Info("Immediate invoice created successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
		sharedDomain.Field{Key: "invoice_number", Value: invoice.InvoiceNumber})

	// invoice.created is emitted by CreateInvoice (Option A); createInvoiceRequest
	// carries AutoSend + property/contract, so no separate emit is needed here.

	// Step 2: Create the recurring schedule
	s.logger.Debug("Creating recurring invoice schedule",
		sharedDomain.Field{Key: "schedule_name", Value: request.ScheduleName})

	schedule := domain.NewRecurringInvoiceSchedule(
		request.ClientID,
		tenantID,
		createdBy,
		request.ScheduleName,
		request.ClientName,
		request.InvoiceTitle,
		request.Frequency,
		request.StartDate,
		request.Currency,
	)

	// Set schedule fields
	schedule.Description = request.ScheduleDescription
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

	// Convert invoice items to template items for the schedule
	itemTemplates := make([]domain.InvoiceItemTemplate, len(request.Items))
	for i, item := range request.Items {
		itemTemplates[i] = domain.InvoiceItemTemplate{
			Description: item.Description,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TaxRate:     item.TaxRate,
			Category:    item.Category,
			ProductCode: item.ProductCode,
			PropertyID:  item.PropertyID,
			ServiceID:   item.ServiceID,
		}
	}

	if err := schedule.UpdateItemsTemplate(itemTemplates); err != nil {
		s.logger.Error("Failed to set schedule items template",
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to set schedule items template: %w", err)
	}

	// Save schedule to repository
	if err := s.scheduleRepo.Create(ctx, schedule); err != nil {
		s.logger.Error("Failed to create recurring schedule",
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil, fmt.Errorf("failed to create recurring schedule: %w", err)
	}

	s.logger.Info("Recurring schedule created successfully",
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "next_generation", Value: schedule.NextGeneration})

	// Build result
	result := &GenerateImmediateAndScheduleResult{
		Invoice:          invoice,
		InvoiceID:        invoice.ID,
		InvoiceNumber:    invoice.InvoiceNumber,
		Schedule:         schedule,
		ScheduleID:       schedule.ID,
		PDFGenerated:     true, // Assuming PDF generation happens via event
		EmailSent:        request.AutoSend,
		NextGenerationAt: schedule.NextGeneration,
		TotalAmount:      invoice.TotalAmount,
		Message:          fmt.Sprintf("Invoice %s created and recurring schedule %s established for %s invoices", invoice.InvoiceNumber, request.ScheduleName, request.Frequency),
	}

	s.logger.Info("Immediate invoice generation and schedule creation completed successfully",
		sharedDomain.Field{Key: "invoice_id", Value: invoice.ID.String()},
		sharedDomain.Field{Key: "schedule_id", Value: schedule.ID.String()},
		sharedDomain.Field{Key: "next_generation", Value: schedule.NextGeneration})

	return result, nil
}
