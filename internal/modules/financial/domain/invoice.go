package domain

import (
	"encoding/json"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// InvoiceType represents the type of invoice
type InvoiceType string

const (
	InvoiceTypeRental      InvoiceType = "rental"
	InvoiceTypeMaintenance InvoiceType = "maintenance"
	InvoiceTypeUtility     InvoiceType = "utility"
	InvoiceTypePenalty     InvoiceType = "penalty"
	InvoiceTypeDeposit     InvoiceType = "deposit"
	InvoiceTypeOther       InvoiceType = "other"
)

// Invoice represents an invoice in the system
type Invoice struct {
	sharedDomain.AggregateRoot

	// Invoice identification.
	// Uniqueness is PER TENANT — enforced by the DB index uq_invoices_tenant_number
	// (migration 20260806050724), not a global unique here (TenantID lives on the
	// embedded AggregateRoot, so the composite can't be expressed as a struct tag).
	InvoiceNumber string `json:"invoice_number"`
	ExternalID    string `json:"external_id,omitempty"`

	// Invoice details
	Type        InvoiceType `json:"type"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Currency    string      `json:"currency"`

	// Amounts - using JSON columns for Money type compatibility
	SubtotalAmount    sharedDomain.Money `json:"subtotal_amount"`
	TaxAmount         sharedDomain.Money `json:"tax_amount"`
	DiscountAmount    sharedDomain.Money `json:"discount_amount"`
	TotalAmount       sharedDomain.Money `json:"total_amount"`
	PaidAmount        sharedDomain.Money `json:"paid_amount"`
	OutstandingAmount sharedDomain.Money `json:"outstanding_amount"`

	// Invoice parties
	ClientID   sharedDomain.ID `json:"client_id"`
	ClientName string          `json:"client_name"`
	// ClientSalutation is the renter's title code, read from the renter on load
	// and never stored on the invoice. Empty for a company renter.
	ClientSalutation string         `json:"client_salutation,omitempty"`
	ClientEmail      string         `json:"client_email"`
	ClientPhone      string         `json:"client_phone,omitempty"`
	ClientAddress    InvoiceAddress `json:"client_address"`

	// Billing details
	BillingAddress InvoiceAddress `json:"billing_address"`

	// Status and timing
	Status        InvoiceStatus        `json:"status"`
	StatusHistory sharedDomain.JSONRaw `json:"status_history"`

	// Dates
	IssueDate     time.Time  `json:"issue_date"`
	DueDate       time.Time  `json:"due_date"`
	SentDate      *time.Time `json:"sent_date,omitempty"`
	PaidDate      *time.Time `json:"paid_date,omitempty"`
	CancelledDate *time.Time `json:"cancelled_date,omitempty"`

	// Related entities
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	ContractID *sharedDomain.ID `json:"contract_id,omitempty"`
	ProjectID  *sharedDomain.ID `json:"project_id,omitempty"`

	// Composition axes (see 06): the lease/period this bills, the billing role
	// that selects the composition, and the lease type. billing_role + lease_id
	// + period_start form the go-forward idempotency key.
	LeaseID     *sharedDomain.ID `json:"lease_id,omitempty"`
	BillingRole BillingRole      `json:"billing_role,omitempty"`
	LeaseType   string           `json:"lease_type,omitempty"`
	PeriodStart *time.Time       `json:"period_start,omitempty"`
	PeriodEnd   *time.Time       `json:"period_end,omitempty"`

	// Render-time formatting, frozen at issue.
	Country       string `json:"country,omitempty"`
	AmountInWords string `json:"amount_in_words,omitempty"`

	// RuleSetSnapshot freezes the resolved rule set (pack version, policies,
	// labels, currency) on issue — invariants #1/#2.
	RuleSetSnapshot sharedDomain.JSONRaw `json:"rule_set_snapshot,omitempty"`

	// Recurring schedule relationship
	RecurringScheduleID *sharedDomain.ID `json:"recurring_schedule_id,omitempty"`
	ScheduleOccurrence  *int             `json:"schedule_occurrence,omitempty"` // Which occurrence in the schedule

	// Invoice items
	Items []InvoiceItem `json:"items"`

	// Payment information
	Payments       []sharedDomain.ID `json:"payments"`
	PaymentTerms   string            `json:"payment_terms,omitempty"`
	PaymentMethods []string          `json:"payment_methods"`

	// Tax information
	TaxRate         float64 `json:"tax_rate"`
	TaxType         string  `json:"tax_type,omitempty"`
	TaxRegistration string  `json:"tax_registration,omitempty"`

	// Templates and branding
	Template string `json:"template,omitempty"`
	Language string `json:"language"`
	Notes    string `json:"notes,omitempty"`
	Terms    string `json:"terms,omitempty"`

	// Reminders and communication
	RemindersSent  int        `json:"reminders_sent"`
	LastReminderAt *time.Time `json:"last_reminder_at,omitempty"`
	NextReminderAt *time.Time `json:"next_reminder_at,omitempty"`

	// Metadata
	Tags     []string             `json:"tags"`
	Metadata sharedDomain.JSONRaw `json:"metadata"`
}

// InvoiceStatus represents the current status of an invoice
type InvoiceStatus string

const (
	InvoiceStatusDraft     InvoiceStatus = "draft"
	InvoiceStatusSent      InvoiceStatus = "sent"
	InvoiceStatusViewed    InvoiceStatus = "viewed"
	InvoiceStatusPartial   InvoiceStatus = "partial"
	InvoiceStatusPaid      InvoiceStatus = "paid"
	InvoiceStatusOverdue   InvoiceStatus = "overdue"
	InvoiceStatusCancelled InvoiceStatus = "cancelled"
	InvoiceStatusRefunded  InvoiceStatus = "refunded"
	InvoiceStatusDisputed  InvoiceStatus = "disputed"
)

// ParseInvoiceStatus converts string status to domain invoice status
func ParseInvoiceStatus(status string) (InvoiceStatus, error) {
	switch status {
	case "draft":
		return InvoiceStatusDraft, nil
	case "sent":
		return InvoiceStatusSent, nil
	case "viewed":
		return InvoiceStatusViewed, nil
	case "partial":
		return InvoiceStatusPartial, nil
	case "paid":
		return InvoiceStatusPaid, nil
	case "overdue":
		return InvoiceStatusOverdue, nil
	case "cancelled":
		return InvoiceStatusCancelled, nil
	case "refunded":
		return InvoiceStatusRefunded, nil
	case "disputed":
		return InvoiceStatusDisputed, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_invoice_status", "Invalid invoice status: "+status)
	}
}

// InvoiceAddress represents an address on an invoice
type InvoiceAddress struct {
	Street     string `json:"street,omitempty"`
	City       string `json:"city,omitempty"`
	Region     string `json:"region,omitempty"`
	PostalCode string `json:"postal_code,omitempty"`
	Country    string `json:"country,omitempty"`
}

// InvoiceItem represents a line item on an invoice
type InvoiceItem struct {
	sharedDomain.BaseEntity
	InvoiceID sharedDomain.ID `json:"invoice_id"`

	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`

	// Required fields - dual mapping to satisfy NOT NULL numeric constraints
	ItemType         string  `json:"item_type"`
	UnitPriceNumeric float64 `json:"-"`
	TaxRateNumeric   float64 `json:"-"`

	// Money fields for JSON columns and business logic
	UnitPrice  sharedDomain.Money `json:"unit_price"`
	TotalPrice sharedDomain.Money `json:"total_price"`
	TaxAmount  sharedDomain.Money `json:"tax_amount"`

	// Tax information for item
	TaxRate float64 `json:"tax_rate"` // Computed from TaxRateNumeric

	// Optional categorization
	Category    string `json:"category,omitempty"`
	ProductCode string `json:"product_code,omitempty"`

	// Composition metadata (the real carrier of flexibility, see 06). Populated
	// by the composition/assembly engine so first/recurring/business/residential
	// all produce consistent, auditable lines.
	Code         string   `json:"code,omitempty"`
	Kind         LineKind `json:"kind,omitempty"`
	DisplayOrder int      `json:"display_order"`

	// Calc provenance: how this line's amount was derived (populated by feecalc).
	CalcKind CalcKind `json:"calc_kind,omitempty"`
	Base     string   `json:"base,omitempty"`
	RateBP   int      `json:"rate_bp,omitempty"`

	// Flags driving tax base, commission, refunds, first-period attach.
	Taxable            bool `json:"taxable"`
	CommissionEligible bool `json:"commission_eligible"`
	Refundable         bool `json:"refundable"`
	AppliesFirstPeriod bool `json:"applies_first_period"`

	// Related entities
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	ServiceID  *sharedDomain.ID `json:"service_id,omitempty"`
}

// NOTE: the former InvoiceItem GORM lifecycle hooks (BeforeCreate/BeforeUpdate
// syncing unit_price/tax_rate numeric columns from the Money fields, AfterFind
// rehydrating TaxRate) were removed with the GORM exit — invoice persistence is
// sqlc/pgx and invoice_pgx_writer.go replicates that column mapping directly.

// InvoiceStatusChange tracks status changes over time
type InvoiceStatusChange struct {
	Status    InvoiceStatus    `json:"status"`
	Timestamp time.Time        `json:"timestamp"`
	ChangedBy *sharedDomain.ID `json:"changed_by,omitempty"`
	Reason    string           `json:"reason,omitempty"`
	Details   string           `json:"details,omitempty"`
}

// NewInvoice creates a new invoice
func NewInvoice(
	clientID, tenantID, createdBy sharedDomain.ID,
	clientName, title string,
	dueDate time.Time,
	currency string,
	invoiceType InvoiceType,
) *Invoice {
	now := time.Now().UTC()

	// Set default type if not provided
	if invoiceType == "" {
		invoiceType = InvoiceTypeRental
	}

	invoice := &Invoice{
		AggregateRoot:  sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, createdBy),
		InvoiceNumber:  generateInvoiceNumber(),
		Title:          title,
		Type:           invoiceType,
		Currency:       currency,
		ClientID:       clientID,
		ClientName:     clientName,
		Status:         InvoiceStatusDraft,
		IssueDate:      now,
		DueDate:        dueDate,
		Language:       "fr",
		StatusHistory:  sharedDomain.JSONRaw("[]"),
		Items:          make([]InvoiceItem, 0),
		Payments:       make([]sharedDomain.ID, 0),
		PaymentMethods: make([]string, 0),
		Tags:           make([]string, 0),
		Metadata:       sharedDomain.JSONRaw("{}"),
		RemindersSent:  0,
	}

	// Initialize amounts
	invoice.SubtotalAmount = sharedDomain.Money{Amount: 0, Currency: currency}
	invoice.TaxAmount = sharedDomain.Money{Amount: 0, Currency: currency}
	invoice.DiscountAmount = sharedDomain.Money{Amount: 0, Currency: currency}
	invoice.TotalAmount = sharedDomain.Money{Amount: 0, Currency: currency}
	invoice.PaidAmount = sharedDomain.Money{Amount: 0, Currency: currency}
	invoice.OutstandingAmount = sharedDomain.Money{Amount: 0, Currency: currency}

	// Add initial status change
	invoice.addStatusChange(InvoiceStatusDraft, &createdBy, "Invoice created", "")

	// Note: Domain event will be published by the application service
	// to include additional context (recurring schedule, property, contract, etc.)

	return invoice
}

// AddItem adds a new item to the invoice
func (i *Invoice) AddItem(description string, quantity float64, unitPrice sharedDomain.Money, taxRate float64) error {
	if i.Status != InvoiceStatusDraft {
		return sharedDomain.NewDomainError("invoice_not_editable", "Cannot modify invoice that is not in draft status")
	}

	// Calculate total price
	totalPrice := sharedDomain.Money{
		Amount:   int64(float64(unitPrice.Amount) * quantity),
		Currency: unitPrice.Currency,
	}

	// Calculate tax amount
	taxAmount := sharedDomain.Money{
		Amount:   int64(float64(totalPrice.Amount) * taxRate / 100),
		Currency: unitPrice.Currency,
	}

	item := InvoiceItem{
		BaseEntity:       sharedDomain.NewBaseEntity(sharedDomain.NewID(), i.TenantID, i.CreatedBy),
		InvoiceID:        i.ID,
		Description:      description,
		Quantity:         quantity,
		ItemType:         "general",
		UnitPriceNumeric: unitPrice.Float64(), // Set numeric field explicitly
		TaxRateNumeric:   taxRate,             // Set numeric field explicitly
		UnitPrice:        unitPrice,
		TotalPrice:       totalPrice,
		TaxRate:          taxRate,
		TaxAmount:        taxAmount,
	}

	i.Items = append(i.Items, item)
	i.recalculateAmounts()
	i.IncrementVersion()

	return nil
}

// RemoveItem removes an item from the invoice
func (i *Invoice) RemoveItem(itemID sharedDomain.ID) error {
	if i.Status != InvoiceStatusDraft {
		return sharedDomain.NewDomainError("invoice_not_editable", "Cannot modify invoice that is not in draft status")
	}

	for idx, item := range i.Items {
		if item.ID == itemID {
			i.Items = append(i.Items[:idx], i.Items[idx+1:]...)
			i.recalculateAmounts()
			i.IncrementVersion()
			return nil
		}
	}

	return sharedDomain.NewDomainError("item_not_found", "Invoice item not found")
}

// UpdateStatus updates the invoice status and adds to history
func (i *Invoice) UpdateStatus(newStatus InvoiceStatus, changedBy *sharedDomain.ID, reason, details string) error {
	if i.Status == newStatus {
		return sharedDomain.NewDomainError("status_unchanged", "Invoice status is already "+string(newStatus))
	}

	// Validate status transition
	if !i.isValidStatusTransition(i.Status, newStatus) {
		return sharedDomain.NewDomainError("invalid_status_transition",
			"Cannot change status from "+string(i.Status)+" to "+string(newStatus))
	}

	i.Status = newStatus
	i.addStatusChange(newStatus, changedBy, reason, details)

	// Update timestamps based on status
	now := time.Now().UTC()
	switch newStatus {
	case InvoiceStatusSent:
		if i.SentDate == nil {
			i.SentDate = &now
		}
		i.scheduleReminders()
	case InvoiceStatusPaid:
		if i.PaidDate == nil {
			i.PaidDate = &now
		}
		i.clearReminders()
	case InvoiceStatusCancelled:
		if i.CancelledDate == nil {
			i.CancelledDate = &now
		}
		// A cancelled invoice asks for nothing more; what was already paid stays on it.
		i.OutstandingAmount = sharedDomain.Money{Amount: 0, Currency: i.Currency}
		i.clearReminders()
	case InvoiceStatusOverdue:
		i.scheduleOverdueReminders()
	}

	i.IncrementVersion()

	// Emit status change event based on new status
	switch newStatus {
	case InvoiceStatusPaid:
		// Find the payment that completed this invoice
		var paymentID sharedDomain.ID
		if len(i.Payments) > 0 {
			paymentID = i.Payments[len(i.Payments)-1] // Most recent payment
		}
		i.AddEvent(NewInvoicePaidEvent(i.ID, i.TenantID, paymentID, i.ClientID, i.InvoiceNumber, i.TotalAmount))
	}

	return nil
}

// AddPayment records a payment against this invoice
func (i *Invoice) AddPayment(paymentID sharedDomain.ID, amount sharedDomain.Money, paidBy sharedDomain.ID) error {
	if i.Status == InvoiceStatusCancelled {
		return sharedDomain.NewDomainError("invoice_cancelled", "Cannot add payment to cancelled invoice")
	}

	// Add payment ID to list
	i.Payments = append(i.Payments, paymentID)

	// Update paid amount
	i.PaidAmount.Amount += amount.Amount
	i.OutstandingAmount.Amount = i.TotalAmount.Amount - i.PaidAmount.Amount

	// Update status based on payment
	if i.OutstandingAmount.Amount <= 0 {
		i.UpdateStatus(InvoiceStatusPaid, &paidBy, "Invoice fully paid", "")
	} else if i.PaidAmount.Amount > 0 && i.Status == InvoiceStatusSent {
		i.UpdateStatus(InvoiceStatusPartial, &paidBy, "Partial payment received", "")
	}

	i.IncrementVersion()

	return nil
}

// SettlementResult reports how much of a payment was applied to this invoice
// and how much (if any) was left over. Excess is the caller's to route to the
// renter credit balance — the invoice is never over-applied.
type SettlementResult struct {
	Applied sharedDomain.Money `json:"applied"`
	Excess  sharedDomain.Money `json:"excess"`
}

// ApplySettlement applies (part of) a payment to this invoice. It supports
// partial and multi-installment settlement: call it once per allocation and
// PaidAmount accumulates, moving the status sent/viewed/overdue -> partial and
// partial -> paid as the balance clears. Any amount beyond the outstanding
// balance is returned as Excess (overpayment) — OutstandingAmount never goes
// negative and the invoice is never over-applied.
//
// Settlement requires an issued invoice (not draft, not cancelled). A payment
// against an already-paid invoice applies nothing and returns the whole amount
// as Excess.
func (i *Invoice) ApplySettlement(amount sharedDomain.Money, at time.Time, by sharedDomain.ID) (SettlementResult, error) {
	zero := sharedDomain.Money{Amount: 0, Currency: i.Currency}

	if amount.Currency != i.Currency {
		return SettlementResult{}, sharedDomain.NewDomainError("currency_mismatch",
			"Settlement currency "+amount.Currency+" does not match invoice currency "+i.Currency)
	}
	if amount.Amount <= 0 {
		return SettlementResult{}, sharedDomain.NewDomainError("invalid_settlement_amount",
			"Settlement amount must be positive")
	}

	switch i.Status {
	case InvoiceStatusCancelled:
		return SettlementResult{}, sharedDomain.NewDomainError("invoice_cancelled",
			"Cannot settle a cancelled invoice")
	case InvoiceStatusDraft:
		return SettlementResult{}, sharedDomain.NewDomainError("invoice_not_issued",
			"Cannot settle a draft invoice; issue (send) it first")
	case InvoiceStatusPaid, InvoiceStatusRefunded:
		// Nothing outstanding — the whole amount is excess (credit).
		return SettlementResult{Applied: zero, Excess: amount}, nil
	}

	outstanding := i.TotalAmount.Amount - i.PaidAmount.Amount
	if outstanding < 0 {
		outstanding = 0
	}
	applied := amount.Amount
	if applied > outstanding {
		applied = outstanding
	}
	excess := amount.Amount - applied

	i.PaidAmount.Amount += applied
	i.OutstandingAmount.Amount = i.TotalAmount.Amount - i.PaidAmount.Amount

	if i.OutstandingAmount.Amount <= 0 {
		if i.PaidDate == nil {
			i.PaidDate = &at
		}
		if err := i.UpdateStatus(InvoiceStatusPaid, &by, "Invoice fully settled", ""); err != nil {
			return SettlementResult{}, err
		}
	} else if i.Status != InvoiceStatusPartial {
		// First partial from an active state (sent/viewed/overdue). Repeated
		// partials keep the status and just accumulate.
		if err := i.UpdateStatus(InvoiceStatusPartial, &by, "Partial payment received", ""); err != nil {
			return SettlementResult{}, err
		}
	} else {
		i.IncrementVersion()
	}

	return SettlementResult{
		Applied: sharedDomain.Money{Amount: applied, Currency: i.Currency},
		Excess:  sharedDomain.Money{Amount: excess, Currency: i.Currency},
	}, nil
}

// MarkAsOverdue marks the invoice as overdue
func (i *Invoice) MarkAsOverdue() error {
	if i.Status != InvoiceStatusSent && i.Status != InvoiceStatusPartial {
		return sharedDomain.NewDomainError("invalid_overdue_status", "Only sent or partial invoices can be marked overdue")
	}

	if !i.IsOverdue() {
		return sharedDomain.NewDomainError("not_overdue", "Invoice is not yet overdue")
	}

	return i.UpdateStatus(InvoiceStatusOverdue, nil, "Invoice is overdue", "")
}

// Send marks the invoice as sent to the client
func (i *Invoice) Send(sentAt time.Time, recipientEmail string, sentBy sharedDomain.ID) error {
	if i.Status != InvoiceStatusDraft {
		return sharedDomain.NewDomainError("invalid_send_status", "Only draft invoices can be sent")
	}

	if recipientEmail != "" {
		i.ClientEmail = recipientEmail
	}

	i.SentDate = &sentAt

	return i.UpdateStatus(InvoiceStatusSent, &sentBy, "Invoice sent to client", "")
}

// MarkAsPaid marks the invoice as fully paid with payment details
func (i *Invoice) MarkAsPaid(paidAt time.Time, paymentMethod, paymentReference string, paidBy sharedDomain.ID) error {
	if i.Status == InvoiceStatusCancelled {
		return sharedDomain.NewDomainError("cannot_pay_cancelled", "Cannot mark cancelled invoice as paid")
	}

	if i.Status == InvoiceStatusPaid {
		return sharedDomain.NewDomainError("already_paid", "Invoice is already paid")
	}

	// Create a synthetic payment ID for this payment
	paymentID := sharedDomain.NewID()

	// Mark as fully paid
	i.PaidAmount = i.TotalAmount
	i.OutstandingAmount = sharedDomain.Money{Amount: 0, Currency: i.Currency}
	i.Payments = append(i.Payments, paymentID)

	// Add payment metadata if available
	if i.Metadata == nil {
		i.Metadata = sharedDomain.JSONRaw("{}")
	}
	// For simplified implementation, we'll just update the metadata as JSON
	// In a full implementation, you'd unmarshal, modify, and remarshal
	paymentData := map[string]interface{}{
		"payment_method":    paymentMethod,
		"payment_reference": paymentReference,
		"paid_at":           paidAt,
	}
	if jsonBytes, err := json.Marshal(paymentData); err == nil {
		i.Metadata = sharedDomain.JSONRaw(jsonBytes)
	}

	return i.UpdateStatus(InvoiceStatusPaid, &paidBy, "Invoice marked as paid", "")
}

// Cancel cancels the invoice
func (i *Invoice) Cancel(reason string, cancelledBy sharedDomain.ID) error {
	if i.Status == InvoiceStatusPaid {
		return sharedDomain.NewDomainError("cannot_cancel_paid", "Cannot cancel paid invoice")
	}

	return i.UpdateStatus(InvoiceStatusCancelled, &cancelledBy, "Invoice cancelled", reason)
}

// IsOverdue checks if the invoice is overdue
func (i *Invoice) IsOverdue() bool {
	if i.Status == InvoiceStatusPaid || i.Status == InvoiceStatusCancelled {
		return false
	}

	return time.Now().UTC().After(i.DueDate)
}

// GetDaysOverdue returns the number of days the invoice is overdue
func (i *Invoice) GetDaysOverdue() int {
	if !i.IsOverdue() {
		return 0
	}

	return int(time.Since(i.DueDate).Hours() / 24)
}

// GetFormattedTotal returns the total amount formatted for display
func (i *Invoice) GetFormattedTotal() string {
	return formatMoney(i.TotalAmount)
}

// Helper methods

func (i *Invoice) addStatusChange(status InvoiceStatus, changedBy *sharedDomain.ID, reason, details string) {
	change := InvoiceStatusChange{
		Status:    status,
		Timestamp: time.Now().UTC(),
		ChangedBy: changedBy,
		Reason:    reason,
		Details:   details,
	}

	// Convert to JSON array for storage
	var history []InvoiceStatusChange
	if len(i.StatusHistory) > 0 {
		_ = json.Unmarshal(i.StatusHistory, &history)
	}
	history = append(history, change)
	if jsonBytes, err := json.Marshal(history); err == nil {
		i.StatusHistory = sharedDomain.JSONRaw(jsonBytes)
	}
}

func (i *Invoice) isValidStatusTransition(from, to InvoiceStatus) bool {
	validTransitions := map[InvoiceStatus][]InvoiceStatus{
		InvoiceStatusDraft: {
			InvoiceStatusSent,
			InvoiceStatusCancelled,
		},
		InvoiceStatusSent: {
			InvoiceStatusViewed,
			InvoiceStatusPartial,
			InvoiceStatusPaid,
			InvoiceStatusOverdue,
			InvoiceStatusCancelled,
		},
		InvoiceStatusViewed: {
			InvoiceStatusPartial,
			InvoiceStatusPaid,
			InvoiceStatusOverdue,
			InvoiceStatusCancelled,
		},
		InvoiceStatusPartial: {
			InvoiceStatusPaid,
			InvoiceStatusOverdue,
			InvoiceStatusCancelled,
		},
		InvoiceStatusOverdue: {
			InvoiceStatusPartial,
			InvoiceStatusPaid,
			InvoiceStatusCancelled,
		},
		InvoiceStatusPaid: {
			InvoiceStatusRefunded,
			InvoiceStatusDisputed,
		},
		InvoiceStatusDisputed: {
			InvoiceStatusPaid,
			InvoiceStatusRefunded,
		},
	}

	allowedTransitions, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == to {
			return true
		}
	}

	return false
}

func (i *Invoice) recalculateAmounts() {
	subtotal := int64(0)
	totalTax := int64(0)

	for _, item := range i.Items {
		subtotal += item.TotalPrice.Amount
		totalTax += item.TaxAmount.Amount
	}

	i.SubtotalAmount.Amount = subtotal
	i.TaxAmount.Amount = totalTax
	i.TotalAmount.Amount = subtotal + totalTax - i.DiscountAmount.Amount
	i.OutstandingAmount.Amount = i.TotalAmount.Amount - i.PaidAmount.Amount
}

func (i *Invoice) scheduleReminders() {
	// Schedule first reminder 3 days before due date
	firstReminder := i.DueDate.AddDate(0, 0, -3)
	if firstReminder.After(time.Now().UTC()) {
		i.NextReminderAt = &firstReminder
	}
}

func (i *Invoice) scheduleOverdueReminders() {
	// Schedule overdue reminder every 7 days
	nextReminder := time.Now().UTC().AddDate(0, 0, 7)
	i.NextReminderAt = &nextReminder
}

func (i *Invoice) clearReminders() {
	i.NextReminderAt = nil
}

func generateInvoiceNumber() string {
	// Generate unique invoice number
	timestamp := time.Now().Unix()
	return sharedDomain.GenerateUniqueCode("INV", timestamp)
}

// TableName returns the table name for GORM
func (Invoice) TableName() string {
	return "financial.invoices"
}

// TableName returns the table name for GORM
func (InvoiceItem) TableName() string {
	return "financial.invoice_items"
}
