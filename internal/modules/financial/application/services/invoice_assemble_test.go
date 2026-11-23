package services

import (
	"testing"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestAssembleInvoice verifies the shared, non-persisting invoice construction
// used by BOTH CreateInvoice and the draft (proforma) HTML preview. Sharing it
// is what guarantees "what you preview is what gets issued" — the draft preview
// renders the exact invoice CreateInvoice would persist.
func TestAssembleInvoice(t *testing.T) {
	s := &InvoiceService{config: InvoiceConfig{
		DefaultCurrency:     "XOF",
		DefaultDueDays:      30,
		DefaultPaymentTerms: "Net 30",
		DefaultTemplate:     "standard",
		DefaultLanguage:     "fr",
		MaxDueDays:          365,
	}}

	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	req := CreateInvoiceRequest{
		ClientID:    sharedDomain.NewID(),
		ClientName:  "Preview Client",
		ClientEmail: "preview@x.com",
		Title:       "Preview Invoice",
		Currency:    "XOF",
		Type:        "rental",
		Items: []CreateInvoiceItemRequest{
			{Description: "Rent", Quantity: 1, UnitPrice: sharedDomain.Money{Amount: 100000, Currency: "XOF"}},
			{Description: "Charges", Quantity: 2, UnitPrice: sharedDomain.Money{Amount: 25000, Currency: "XOF"}},
		},
	}

	inv, err := s.assembleInvoice(req, tenantID, createdBy)
	if err != nil {
		t.Fatalf("assembleInvoice: %v", err)
	}

	if inv.ClientName != "Preview Client" {
		t.Errorf("ClientName = %q, want Preview Client", inv.ClientName)
	}
	if inv.Title != "Preview Invoice" {
		t.Errorf("Title = %q, want Preview Invoice", inv.Title)
	}
	if inv.Currency != "XOF" {
		t.Errorf("Currency = %q, want XOF", inv.Currency)
	}
	if inv.Type != domain.InvoiceTypeRental {
		t.Errorf("Type = %q, want rental", inv.Type)
	}
	if inv.TenantID != tenantID {
		t.Errorf("TenantID = %s, want %s", inv.TenantID, tenantID)
	}
	if len(inv.Items) != 2 {
		t.Fatalf("Items = %d, want 2", len(inv.Items))
	}
	// subtotal = 100000*1 + 25000*2 = 150000; no tax → total == subtotal
	if inv.SubtotalAmount.Amount != 150000 {
		t.Errorf("SubtotalAmount = %d, want 150000", inv.SubtotalAmount.Amount)
	}
	if inv.TotalAmount.Amount != 150000 {
		t.Errorf("TotalAmount = %d, want 150000", inv.TotalAmount.Amount)
	}
}

// TestAssembleInvoice_Validation ensures the shared builder rejects invalid
// requests (so a draft preview surfaces the same errors as a real create).
func TestAssembleInvoice_Validation(t *testing.T) {
	s := &InvoiceService{config: InvoiceConfig{DefaultCurrency: "XOF", MaxDueDays: 365}}
	if _, err := s.assembleInvoice(CreateInvoiceRequest{ClientName: "x", Title: "y"}, sharedDomain.NewID(), sharedDomain.NewID()); err == nil {
		t.Error("expected error for missing ClientID")
	}
}
