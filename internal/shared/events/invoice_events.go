package events

import (
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// InvoiceCreatedEvent represents an event that is published when an invoice is created
type InvoiceCreatedEvent struct {
	InvoiceID           sharedDomain.ID        `json:"invoice_id"`
	InvoiceNumber       string                 `json:"invoice_number"`
	TenantID            sharedDomain.ID        `json:"tenant_id"`
	ClientID            sharedDomain.ID        `json:"client_id"`
	ClientName          string                 `json:"client_name"`
	ClientEmail         string                 `json:"client_email"`
	PropertyID          *sharedDomain.ID       `json:"property_id,omitempty"`
	ContractID          *sharedDomain.ID       `json:"contract_id,omitempty"`
	Amount              int64                  `json:"amount"`
	Currency            string                 `json:"currency"`
	DueDate             time.Time              `json:"due_date"`
	InvoiceType         string                 `json:"invoice_type"`
	AutoGeneratePDF     bool                   `json:"auto_generate_pdf"`
	AutoSend            bool                   `json:"auto_send"`
	RecurringScheduleID *sharedDomain.ID       `json:"recurring_schedule_id,omitempty"`
	ScheduleOccurrence  *int                   `json:"schedule_occurrence,omitempty"`
	CreatedBy           sharedDomain.ID        `json:"created_by"`
	CreatedAt           time.Time              `json:"created_at"`
	Metadata            map[string]interface{} `json:"metadata,omitempty"`
}

// NewInvoiceCreatedEvent creates a new invoice created event
func NewInvoiceCreatedEvent(
	invoiceID sharedDomain.ID,
	invoiceNumber string,
	tenantID sharedDomain.ID,
	clientID sharedDomain.ID,
	clientName string,
	clientEmail string,
	amount int64,
	currency string,
	dueDate time.Time,
	invoiceType string,
	autoGeneratePDF bool,
	autoSend bool,
	createdBy sharedDomain.ID,
) *InvoiceCreatedEvent {
	return &InvoiceCreatedEvent{
		InvoiceID:       invoiceID,
		InvoiceNumber:   invoiceNumber,
		TenantID:        tenantID,
		ClientID:        clientID,
		ClientName:      clientName,
		ClientEmail:     clientEmail,
		Amount:          amount,
		Currency:        currency,
		DueDate:         dueDate,
		InvoiceType:     invoiceType,
		AutoGeneratePDF: autoGeneratePDF,
		AutoSend:        autoSend,
		CreatedBy:       createdBy,
		CreatedAt:       time.Now().UTC(),
		Metadata:        make(map[string]interface{}),
	}
}

// GetEventID returns a unique event identifier
func (e *InvoiceCreatedEvent) GetEventID() sharedDomain.ID {
	return sharedDomain.NewID() // Generate new unique ID for the event
}

// GetEventType returns the event type
func (e *InvoiceCreatedEvent) GetEventType() string {
	return "invoice.created"
}

// GetAggregateID returns the aggregate ID (invoice ID)
func (e *InvoiceCreatedEvent) GetAggregateID() sharedDomain.ID {
	return e.InvoiceID
}

// GetAggregateType returns the aggregate type
func (e *InvoiceCreatedEvent) GetAggregateType() string {
	return "invoice"
}

// GetOccurredAt returns when the event occurred
func (e *InvoiceCreatedEvent) GetOccurredAt() time.Time {
	return e.CreatedAt
}

// GetUserID returns the user who created the invoice
func (e *InvoiceCreatedEvent) GetUserID() sharedDomain.ID {
	return e.CreatedBy
}

// GetTenantID returns the tenant ID
func (e *InvoiceCreatedEvent) GetTenantID() sharedDomain.ID {
	return e.TenantID
}

// GetPayload returns the event payload
func (e *InvoiceCreatedEvent) GetPayload() interface{} {
	return e
}

// Legacy methods for backward compatibility
// EventType returns the event type
func (e *InvoiceCreatedEvent) EventType() string {
	return e.GetEventType()
}

// EventID returns a unique event identifier
func (e *InvoiceCreatedEvent) EventID() string {
	return e.GetEventID().String()
}

// AggregateID returns the aggregate ID (invoice ID)
func (e *InvoiceCreatedEvent) AggregateID() string {
	return e.GetAggregateID().String()
}

// AggregateType returns the aggregate type
func (e *InvoiceCreatedEvent) AggregateType() string {
	return e.GetAggregateType()
}

// OccurredAt returns when the event occurred
func (e *InvoiceCreatedEvent) OccurredAt() time.Time {
	return e.GetOccurredAt()
}

// EventData returns the event data as a map
func (e *InvoiceCreatedEvent) EventData() map[string]interface{} {
	data := make(map[string]interface{})

	// Convert event to JSON and back to map for easy serialization
	jsonData, _ := json.Marshal(e)
	json.Unmarshal(jsonData, &data)

	return data
}

// SetMetadata sets metadata for the event
func (e *InvoiceCreatedEvent) SetMetadata(key string, value interface{}) {
	if e.Metadata == nil {
		e.Metadata = make(map[string]interface{})
	}
	e.Metadata[key] = value
}

// WithProperty sets property information
func (e *InvoiceCreatedEvent) WithProperty(propertyID sharedDomain.ID) *InvoiceCreatedEvent {
	e.PropertyID = &propertyID
	return e
}

// WithContract sets contract information
func (e *InvoiceCreatedEvent) WithContract(contractID sharedDomain.ID) *InvoiceCreatedEvent {
	e.ContractID = &contractID
	return e
}

// WithRecurringSchedule sets recurring schedule information
func (e *InvoiceCreatedEvent) WithRecurringSchedule(scheduleID sharedDomain.ID, occurrence int) *InvoiceCreatedEvent {
	e.RecurringScheduleID = &scheduleID
	e.ScheduleOccurrence = &occurrence
	return e
}

// IsAutomated returns true if this event was generated from an automated process
func (e *InvoiceCreatedEvent) IsAutomated() bool {
	return e.RecurringScheduleID != nil
}

// Subject returns the NATS subject for this event
func (e *InvoiceCreatedEvent) Subject() string {
	return "invoice.created"
}
