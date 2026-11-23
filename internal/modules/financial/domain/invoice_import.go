package domain

import (
	"encoding/json"
	"time"


	sharedDomain "maagi/internal/shared/domain"
)

// ImportedInvoiceInput carries the resolved fields for a legacy invoice being
// imported. Unlike NewInvoice, it preserves the ORIGINAL issue/due dates and
// carries the legacy identifier — the importer resolves InvoiceNumber up front
// (the legacy number verbatim in "preserve" mode, or a scheme-generated number
// in "regenerate" mode) and always stores the legacy id in ExternalID for
// correlation. See docs/proposals/agency/financial/invoice/08-legacy-invoice-import.md §6.1.
type ImportedInvoiceInput struct {
	TenantID    sharedDomain.ID
	CreatedBy   sharedDomain.ID
	ClientID    sharedDomain.ID
	ClientName  string
	ClientEmail string

	InvoiceNumber string // resolved by the importer (preserve = legacy id; regenerate = scheme)
	ExternalID    string // the legacy invoice id — always set, correlation key

	Type        InvoiceType
	BillingRole BillingRole
	Currency    string
	Country     string
	LeaseType   string
	LeaseID     *sharedDomain.ID

	IssueDate   time.Time
	DueDate     time.Time
	PeriodStart *time.Time
	PeriodEnd   *time.Time

	// Notes / extra metadata merged into the invoice metadata under "import".
	Notes string
}

// NewImportedInvoice builds a DRAFT invoice for a historical/legacy record,
// preserving its original dates and legacy identity. Line items are added by the
// caller via AddComposedItem/AddItem (draft-only), after which the importer
// Sends it and applies the imported payment(s) as allocations — so paid/partial
// state and paid_amount are only ever set through settlement (proposal §6.2),
// never written here.
func NewImportedInvoice(in ImportedInvoiceInput) *Invoice {
	invoiceType := in.Type
	if invoiceType == "" {
		invoiceType = InvoiceTypeRental
	}
	number := in.InvoiceNumber
	if number == "" {
		number = generateInvoiceNumber() // safety net; importer normally resolves it
	}

	meta := map[string]any{
		"source":    "import",
		"legacy_id": in.ExternalID,
	}
	if in.Notes != "" {
		meta["import_notes"] = in.Notes
	}
	metaJSON, _ := json.Marshal(meta)

	inv := &Invoice{
		AggregateRoot: sharedDomain.NewAggregateRoot(sharedDomain.NewID(), in.TenantID, in.CreatedBy),
		InvoiceNumber: number,
		ExternalID:    in.ExternalID,
		Title:         in.ClientName,
		Type:          invoiceType,
		Currency:      in.Currency,
		ClientID:      in.ClientID,
		ClientName:    in.ClientName,
		ClientEmail:   in.ClientEmail,
		Status:        InvoiceStatusDraft,
		IssueDate:     in.IssueDate,
		DueDate:       in.DueDate,
		BillingRole:   in.BillingRole,
		LeaseID:       in.LeaseID,
		LeaseType:     in.LeaseType,
		Country:       in.Country,
		PeriodStart:   in.PeriodStart,
		PeriodEnd:     in.PeriodEnd,
		Language:      "fr",
		StatusHistory: sharedDomain.JSONRaw("[]"),
		Items:         make([]InvoiceItem, 0),
		Payments:      make([]sharedDomain.ID, 0),
		Metadata:      sharedDomain.JSONRaw(metaJSON),
	}

	zero := sharedDomain.Money{Amount: 0, Currency: in.Currency}
	inv.SubtotalAmount = zero
	inv.TaxAmount = zero
	inv.DiscountAmount = zero
	inv.TotalAmount = zero
	inv.PaidAmount = zero
	inv.OutstandingAmount = zero

	inv.addStatusChange(InvoiceStatusDraft, &in.CreatedBy, "Imported (legacy invoice)", in.ExternalID)
	return inv
}
