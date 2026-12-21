package handlers

import (
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Request types

// CreateScheduleRequest represents the request to create a recurring schedule
type CreateScheduleRequest struct {
	Name               string                            `json:"name" binding:"required"`
	Description        string                            `json:"description"`
	ClientID           sharedDomain.ID                   `json:"client_id" binding:"required"`
	ClientName         string                            `json:"client_name" binding:"required"`
	ClientEmail        string                            `json:"client_email"`
	ClientPhone        string                            `json:"client_phone"`
	InvoiceTitle       string                            `json:"invoice_title" binding:"required"`
	InvoiceDescription string                            `json:"invoice_description"`
	Currency           string                            `json:"currency" binding:"required"`
	Frequency          domain.RecurringScheduleFrequency `json:"frequency" binding:"required"`
	Interval           int                               `json:"interval" binding:"min=1"`
	StartDate          time.Time                         `json:"start_date" binding:"required"`
	EndDate            *time.Time                        `json:"end_date,omitempty"`
	DaysInAdvance      int                               `json:"days_in_advance" binding:"min=0"`
	DueDaysOffset      int                               `json:"due_days_offset" binding:"min=0"`
	AutoSend           bool                              `json:"auto_send"`
	MaxOccurrences     *int                              `json:"max_occurrences,omitempty"`
	PropertyID         *sharedDomain.ID                  `json:"property_id,omitempty"`
	ContractID         *sharedDomain.ID                  `json:"contract_id,omitempty"`
	ProjectID          *sharedDomain.ID                  `json:"project_id,omitempty"`
	Items              []domain.InvoiceItemTemplate      `json:"items" binding:"required,min=1"`
	TaxRate            float64                           `json:"tax_rate" binding:"min=0,max=100"`
	PaymentTerms       string                            `json:"payment_terms"`
	PaymentMethods     []string                          `json:"payment_methods"`
	Template           string                            `json:"template"`
	Language           string                            `json:"language"`
	Notes              string                            `json:"notes"`
	Terms              string                            `json:"terms"`
	Tags               []string                          `json:"tags"`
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
	Interval           *int                               `json:"interval,omitempty" binding:"omitempty,min=1"`
	EndDate            *time.Time                         `json:"end_date,omitempty"`
	DaysInAdvance      *int                               `json:"days_in_advance,omitempty" binding:"omitempty,min=0"`
	DueDaysOffset      *int                               `json:"due_days_offset,omitempty" binding:"omitempty,min=0"`
	AutoSend           *bool                              `json:"auto_send,omitempty"`
	MaxOccurrences     *int                               `json:"max_occurrences,omitempty"`
	Items              []domain.InvoiceItemTemplate       `json:"items,omitempty"`
	TaxRate            *float64                           `json:"tax_rate,omitempty" binding:"omitempty,min=0,max=100"`
	PaymentTerms       *string                            `json:"payment_terms,omitempty"`
	PaymentMethods     []string                           `json:"payment_methods,omitempty"`
	Template           *string                            `json:"template,omitempty"`
	Language           *string                            `json:"language,omitempty"`
	Notes              *string                            `json:"notes,omitempty"`
	Terms              *string                            `json:"terms,omitempty"`
	Tags               []string                           `json:"tags,omitempty"`
}

// GenerateImmediateAndScheduleRequest represents a request to generate an invoice immediately and create a recurring schedule
type GenerateImmediateAndScheduleRequest struct {
	// Client information
	ClientID    sharedDomain.ID `json:"client_id" binding:"required"`
	ClientName  string          `json:"client_name" binding:"required"`
	ClientEmail string          `json:"client_email" binding:"required,email"`
	ClientPhone string          `json:"client_phone"`

	// Invoice details
	InvoiceTitle       string                       `json:"invoice_title" binding:"required"`
	InvoiceDescription string                       `json:"invoice_description"`
	Currency           string                       `json:"currency" binding:"required"`
	TaxRate            float64                      `json:"tax_rate" binding:"min=0,max=100"`
	Items              []domain.InvoiceItemTemplate `json:"items" binding:"required,min=1"`

	// Schedule details
	ScheduleName        string                            `json:"schedule_name" binding:"required"`
	ScheduleDescription string                            `json:"schedule_description"`
	Frequency           domain.RecurringScheduleFrequency `json:"frequency" binding:"required"`
	Interval            int                               `json:"interval" binding:"min=1"`
	StartDate           time.Time                         `json:"start_date" binding:"required"`
	EndDate             *time.Time                        `json:"end_date,omitempty"`
	DaysInAdvance       int                               `json:"days_in_advance" binding:"min=0"`
	DueDaysOffset       int                               `json:"due_days_offset" binding:"min=0"`
	AutoSend            bool                              `json:"auto_send"`
	MaxOccurrences      *int                              `json:"max_occurrences,omitempty"`

	// Optional references
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	ContractID *sharedDomain.ID `json:"contract_id,omitempty"`
	ProjectID  *sharedDomain.ID `json:"project_id,omitempty"`

	// Additional details
	PaymentTerms   string   `json:"payment_terms"`
	PaymentMethods []string `json:"payment_methods"`
	Template       string   `json:"template"`
	Language       string   `json:"language"`
	Notes          string   `json:"notes"`
	Terms          string   `json:"terms"`
	Tags           []string `json:"tags"`
}

// GenerateImmediateAndScheduleResponse represents the response for immediate invoice generation and schedule creation
type GenerateImmediateAndScheduleResponse struct {
	Success          bool                       `json:"success"`
	Message          string                     `json:"message"`
	InvoiceID        sharedDomain.ID            `json:"invoice_id"`
	InvoiceNumber    string                     `json:"invoice_number"`
	ScheduleID       sharedDomain.ID            `json:"schedule_id"`
	ScheduleName     string                     `json:"schedule_name"`
	PDFGenerated     bool                       `json:"pdf_generated"`
	EmailSent        bool                       `json:"email_sent"`
	NextGenerationAt time.Time                  `json:"next_generation_at"`
	TotalAmount      sharedDomain.Money         `json:"total_amount"`
	Invoice          *InvoiceResponse           `json:"invoice"`
	Schedule         *RecurringScheduleResponse `json:"schedule"`
}

// InvoiceResponse represents an invoice in API responses (simplified for this context)
type InvoiceResponse struct {
	ID            sharedDomain.ID    `json:"id"`
	InvoiceNumber string             `json:"invoice_number"`
	ClientName    string             `json:"client_name"`
	TotalAmount   sharedDomain.Money `json:"total_amount"`
	Currency      string             `json:"currency"`
	Status        string             `json:"status"`
	DueDate       time.Time          `json:"due_date"`
	CreatedAt     time.Time          `json:"created_at"`
}

// Response types

// RecurringScheduleResponse represents a recurring schedule in API responses
type RecurringScheduleResponse struct {
	ID                 sharedDomain.ID                   `json:"id"`
	Name               string                            `json:"name"`
	Description        string                            `json:"description"`
	ClientID           sharedDomain.ID                   `json:"client_id"`
	ClientName         string                            `json:"client_name"`
	ClientSalutation   string                            `json:"client_salutation,omitempty"`
	ClientEmail        string                            `json:"client_email"`
	ClientPhone        string                            `json:"client_phone"`
	InvoiceTitle       string                            `json:"invoice_title"`
	InvoiceDescription string                            `json:"invoice_description"`
	Currency           string                            `json:"currency"`
	Frequency          domain.RecurringScheduleFrequency `json:"frequency"`
	Interval           int                               `json:"interval"`
	StartDate          time.Time                         `json:"start_date"`
	EndDate            *time.Time                        `json:"end_date,omitempty"`
	NextGeneration     time.Time                         `json:"next_generation"`
	DaysInAdvance      int                               `json:"days_in_advance"`
	DueDaysOffset      int                               `json:"due_days_offset"`
	AutoSend           bool                              `json:"auto_send"`
	Status             domain.RecurringScheduleStatus    `json:"status"`
	MaxOccurrences     *int                              `json:"max_occurrences,omitempty"`
	CurrentOccurrence  int                               `json:"current_occurrence"`
	PropertyID         *sharedDomain.ID                  `json:"property_id,omitempty"`
	ContractID         *sharedDomain.ID                  `json:"contract_id,omitempty"`
	ProjectID          *sharedDomain.ID                  `json:"project_id,omitempty"`
	Items              []domain.InvoiceItemTemplate      `json:"items"`
	TaxRate            float64                           `json:"tax_rate"`
	PaymentTerms       string                            `json:"payment_terms"`
	PaymentMethods     []string                          `json:"payment_methods"`
	Template           string                            `json:"template"`
	Language           string                            `json:"language"`
	Notes              string                            `json:"notes"`
	Terms              string                            `json:"terms"`
	LastGeneratedAt    *time.Time                        `json:"last_generated_at,omitempty"`
	LastInvoiceID      *sharedDomain.ID                  `json:"last_invoice_id,omitempty"`
	TotalGenerated     int                               `json:"total_generated"`
	LastError          string                            `json:"last_error"`
	FailureCount       int                               `json:"failure_count"`
	Tags               []string                          `json:"tags"`
	CreatedAt          time.Time                         `json:"created_at"`
	UpdatedAt          time.Time                         `json:"updated_at"`
	CreatedBy          sharedDomain.ID                   `json:"created_by"`
	UpdatedBy          sharedDomain.ID                   `json:"updated_by"`
}

// InvoicePreviewResponse represents a preview of an invoice before generation
type InvoicePreviewResponse struct {
	Data InvoiceResponse `json:"data"`
}

// ScheduleStatsResponse represents schedule statistics
type ScheduleStatsResponse struct {
	Data map[string]interface{} `json:"data"`
}
