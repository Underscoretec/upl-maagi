package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateInvoiceRequest represents the request to create an invoice
type CreateInvoiceRequest struct {
	ClientID    string               `json:"client_id" binding:"required" validate:"uuid4"`
	ClientName  string               `json:"client_name" binding:"required"`
	ClientEmail string               `json:"client_email,omitempty" validate:"email"`
	Title       string               `json:"title" binding:"required"`
	Description string               `json:"description,omitempty"`
	DueDate     time.Time            `json:"due_date" binding:"required"`
	Currency    string               `json:"currency" binding:"required,len=3"`
	TaxRate     float64              `json:"tax_rate,omitempty" validate:"min=0,max=100"`
	Items       []InvoiceItemRequest `json:"items" binding:"required,min=1"`
	Notes       string               `json:"notes,omitempty"`
	Terms       string               `json:"terms,omitempty"`
	PropertyID  *string              `json:"property_id,omitempty" validate:"omitempty,uuid4"`
	// LeaseID links the invoice to a lease, so its notice, payments and ledger
	// postings work like a generated lease invoice. PeriodStart/PeriodEnd are the
	// period it bills (the notice month comes from PeriodStart).
	LeaseID       *string                `json:"lease_id,omitempty" validate:"omitempty,uuid4"`
	PeriodStart   *time.Time             `json:"period_start,omitempty"`
	PeriodEnd     *time.Time             `json:"period_end,omitempty"`
	TransactionID *string                `json:"transaction_id,omitempty" validate:"omitempty,uuid4"`
	Tags          []string               `json:"tags,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// InvoiceItemRequest represents an invoice item in the request
type InvoiceItemRequest struct {
	Description string  `json:"description" binding:"required"`
	Quantity    float64 `json:"quantity" binding:"required,min=1"`
	UnitPrice   int64   `json:"unit_price" binding:"required,min=1"` // Price in cents
	TaxRate     float64 `json:"tax_rate,omitempty" validate:"min=0,max=100"`
	// Kind classifies the line (rent, prepaid_rent, deposit, fee, penalty, ...).
	// Without it a line is treated as a general charge.
	Kind string `json:"kind,omitempty"`
}

// UpdateInvoiceStatusRequest represents the request to update invoice status
type UpdateInvoiceStatusRequest struct {
	Status string `json:"status" binding:"required"`
	Notes  string `json:"notes,omitempty"`
}

// SendInvoiceRequest represents the request to send an invoice
type SendInvoiceRequest struct {
	RecipientEmail string `json:"recipient_email" binding:"required,email"`
	Message        string `json:"message,omitempty"`
	SendCopy       bool   `json:"send_copy,omitempty"`
}

// MarkInvoicePaidRequest represents the request to mark an invoice as paid
type MarkInvoicePaidRequest struct {
	PaymentMethod    string                 `json:"payment_method" binding:"required"`
	PaymentReference string                 `json:"payment_reference,omitempty"`
	PaymentDate      *time.Time             `json:"payment_date,omitempty"`
	Notes            string                 `json:"notes,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}

// InvoiceResponse represents an invoice in the response
type InvoiceResponse struct {
	ID               string `json:"id"`
	InvoiceNumber    string `json:"invoice_number"`
	ClientID         string `json:"client_id"`
	ClientName       string `json:"client_name"`
	ClientSalutation string `json:"client_salutation,omitempty"`
	ClientEmail      string `json:"client_email,omitempty"`
	Title            string `json:"title"`
	Description      string `json:"description,omitempty"`
	Status           string `json:"status"`
	Currency         string `json:"currency"`
	SubtotalAmount   int64  `json:"subtotal_amount"`
	TaxAmount        int64  `json:"tax_amount"`
	TotalAmount      int64  `json:"total_amount"`
	// PaidAmount / OutstandingAmount are the invoice's authoritative stored
	// settlement figures (SUM of allocations, incl. credit). The detail view
	// reads these for "Amount paid"/"Balance due" rather than summing the
	// cash-only allocation list — so a credit- or admin-settled invoice shows the
	// correct paid/balance. Minor units.
	PaidAmount        int64   `json:"paid_amount"`
	OutstandingAmount int64   `json:"outstanding_amount"`
	TaxRate           float64 `json:"tax_rate"`
	// ShowTaxLine tells the UI/PDF whether to render the Tax row + Tax-Rate
	// column (#499). Automatic: false when the invoice carries no tax
	// (amount == 0 && rate == 0) — so jurisdictions with no invoice tax (e.g.
	// Côte d'Ivoire) never show a "Tax 0" line. A country-pack override to force
	// hidden/always is a planned extension; the automatic rule is the default.
	ShowTaxLine bool                        `json:"show_tax_line"`
	Items       []InvoiceItemResponse       `json:"items"`
	IssueDate   time.Time                   `json:"issue_date"`
	DueDate     time.Time                   `json:"due_date"`
	SentDate    *time.Time                  `json:"sent_date,omitempty"`
	PaidDate    *time.Time                  `json:"paid_date,omitempty"`
	Notes       string                      `json:"notes,omitempty"`
	Terms       string                      `json:"terms,omitempty"`
	PropertyID  *string                     `json:"property_id,omitempty"`
	ContractID  *string                     `json:"contract_id,omitempty"`
	ProjectID   *string                     `json:"project_id,omitempty"`
	Tags        []string                    `json:"tags,omitempty"`
	Metadata    map[string]interface{}      `json:"metadata,omitempty"`
	CreatedAt   time.Time                   `json:"created_at"`
	UpdatedAt   time.Time                   `json:"updated_at"`
	TenantID    string                      `json:"tenant_id"`
	CreatedBy   string                      `json:"created_by"`
	Allocations []InvoiceAllocationResponse `json:"allocations,omitempty"`
}

// InvoiceAllocationResponse represents a payment allocation applied to an
// invoice — i.e. "this much of that payment settled this invoice". Populated
// only on the invoice detail GET (see ToInvoiceResponseWithAllocations); the
// list endpoint omits it to avoid an N+1 lookup per invoice.
type InvoiceAllocationResponse struct {
	ID         string    `json:"id"`
	PaymentID  string    `json:"payment_id"`
	Amount     int64     `json:"amount"` // minor units; convert using Currency's ISO-4217 exponent
	Currency   string    `json:"currency"`
	AppliedAt  time.Time `json:"applied_at"`
	Method     string    `json:"method,omitempty"`
	ReceiptRef string    `json:"receipt_ref,omitempty"`
}

// InvoiceItemResponse represents an invoice item in the response
type InvoiceItemResponse struct {
	ID          string  `json:"id"`
	Description string  `json:"description"`
	Quantity    float64 `json:"quantity"`
	UnitPrice   int64   `json:"unit_price"`
	TotalPrice  int64   `json:"total_price"`
	TaxRate     float64 `json:"tax_rate"`
	TaxAmount   int64   `json:"tax_amount"`
}

// InvoiceListResponse represents a list of invoices
type InvoiceListResponse struct {
	Invoices   []InvoiceResponse `json:"invoices"`
	TotalCount int64             `json:"total_count"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// InvoiceStatsResponse represents invoice statistics
type InvoiceStatsResponse struct {
	TotalInvoices     int64   `json:"total_invoices"`
	TotalAmount       int64   `json:"total_amount"`
	PaidAmount        int64   `json:"paid_amount"`
	OutstandingAmount int64   `json:"outstanding_amount"`
	OverdueAmount     int64   `json:"overdue_amount"`
	AvgPaymentTime    int     `json:"avg_payment_time_days"`
	CollectionRate    float64 `json:"collection_rate"`
	Currency          string  `json:"currency"`
	Period            string  `json:"period"`
}

// ProcessOverdueInvoicesResponse represents the result of processing overdue invoices
type ProcessOverdueInvoicesResponse struct {
	ProcessedCount      int      `json:"processed_count"`
	NotificationsSent   int      `json:"notifications_sent"`
	ProcessedInvoiceIDs []string `json:"processed_invoice_ids"`
	Errors              []string `json:"errors,omitempty"`
}

// Helper functions to convert between domain and DTO

// ToInvoiceResponse converts a domain invoice to response DTO
func ToInvoiceResponse(invoice *domain.Invoice) InvoiceResponse {
	response := InvoiceResponse{
		ID:                invoice.ID.String(),
		InvoiceNumber:     invoice.InvoiceNumber,
		ClientID:          invoice.ClientID.String(),
		ClientName:        invoice.ClientName,
		ClientSalutation:  invoice.ClientSalutation,
		ClientEmail:       invoice.ClientEmail,
		Title:             invoice.Title,
		Description:       invoice.Description,
		Status:            string(invoice.Status),
		Currency:          invoice.Currency,
		SubtotalAmount:    invoice.SubtotalAmount.Amount,
		TaxAmount:         invoice.TaxAmount.Amount,
		TotalAmount:       invoice.TotalAmount.Amount,
		PaidAmount:        invoice.PaidAmount.Amount,
		OutstandingAmount: invoice.OutstandingAmount.Amount,
		TaxRate:           invoice.TaxRate,
		ShowTaxLine:       invoice.TaxAmount.Amount != 0 || invoice.TaxRate != 0,
		IssueDate:         invoice.IssueDate,
		DueDate:           invoice.DueDate,
		SentDate:          invoice.SentDate,
		PaidDate:          invoice.PaidDate,
		Notes:             invoice.Notes,
		Terms:             invoice.Terms,
		Tags:              invoice.Tags,
		Metadata:          convertJSONToMap(invoice.Metadata),
		CreatedAt:         invoice.CreatedAt,
		UpdatedAt:         invoice.UpdatedAt,
		TenantID:          invoice.TenantID.String(),
		CreatedBy:         invoice.CreatedBy.String(),
	}

	// Convert property, contract, and project IDs
	if invoice.PropertyID != nil {
		propertyID := invoice.PropertyID.String()
		response.PropertyID = &propertyID
	}
	if invoice.ContractID != nil {
		contractID := invoice.ContractID.String()
		response.ContractID = &contractID
	}
	if invoice.ProjectID != nil {
		projectID := invoice.ProjectID.String()
		response.ProjectID = &projectID
	}

	// Convert items
	response.Items = make([]InvoiceItemResponse, len(invoice.Items))
	for i, item := range invoice.Items {
		response.Items[i] = InvoiceItemResponse{
			ID:          item.ID.String(),
			Description: item.Description,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice.Amount,
			TotalPrice:  item.TotalPrice.Amount,
			TaxRate:     item.TaxRate,
			TaxAmount:   item.TaxAmount.Amount,
		}
	}

	return response
}

// ToInvoiceAllocationResponse converts a domain payment allocation to its
// response DTO.
func ToInvoiceAllocationResponse(allocation domain.PaymentAllocation) InvoiceAllocationResponse {
	return InvoiceAllocationResponse{
		ID:         allocation.ID.String(),
		PaymentID:  allocation.PaymentID.String(),
		Amount:     allocation.Amount.Amount,
		Currency:   allocation.Amount.Currency,
		AppliedAt:  allocation.AppliedAt,
		Method:     allocation.Method,
		ReceiptRef: allocation.ReceiptRef,
	}
}

// ToInvoiceResponseWithAllocations converts a domain invoice to response DTO
// and attaches its settling payment allocations. Used by the invoice detail
// GET only — ToInvoiceResponse (list/other endpoints) intentionally omits
// allocations to avoid an N+1 lookup per invoice.
func ToInvoiceResponseWithAllocations(invoice *domain.Invoice, allocations []domain.PaymentAllocation) InvoiceResponse {
	response := ToInvoiceResponse(invoice)
	if len(allocations) > 0 {
		response.Allocations = make([]InvoiceAllocationResponse, len(allocations))
		for i, a := range allocations {
			response.Allocations[i] = ToInvoiceAllocationResponse(a)
		}
	}
	return response
}

// ToInvoiceStatsResponse converts domain invoice stats to response DTO
func ToInvoiceStatsResponse(stats *domain.InvoiceStats) InvoiceStatsResponse {
	return InvoiceStatsResponse{
		TotalInvoices:     stats.TotalInvoices,
		TotalAmount:       stats.TotalAmount.Amount,
		PaidAmount:        stats.PaidAmount.Amount,
		OutstandingAmount: stats.OutstandingAmount.Amount,
		OverdueAmount:     stats.OverdueAmount.Amount,
		AvgPaymentTime:    stats.AvgPaymentTime,
		CollectionRate:    stats.CollectionRate,
		Currency:          stats.TotalAmount.Currency,
		Period:            stats.Period,
	}
}

// ParseInvoiceStatus converts string status to domain invoice status
func ParseInvoiceStatus(status string) (domain.InvoiceStatus, error) {
	switch status {
	case "draft":
		return domain.InvoiceStatusDraft, nil
	case "sent":
		return domain.InvoiceStatusSent, nil
	case "paid":
		return domain.InvoiceStatusPaid, nil
	case "overdue":
		return domain.InvoiceStatusOverdue, nil
	case "cancelled":
		return domain.InvoiceStatusCancelled, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_invoice_status", "Invalid invoice status: "+status)
	}
}
