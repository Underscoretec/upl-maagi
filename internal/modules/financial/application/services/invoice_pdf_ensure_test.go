package services

import (
	"testing"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestInvoiceHasPDF verifies the idempotency guard used by EnsureInvoicePDF: an
// invoice.created event must not re-render a PDF that already exists (the
// invoice's metadata records pdf_path once generateInvoicePDF has run). This
// keeps the event-driven render safe alongside the async render inside
// CreateInvoice — no duplicate documents.
func TestInvoiceHasPDF(t *testing.T) {
	s := &InvoiceService{}

	cases := []struct {
		name     string
		metadata string
		want     bool
	}{
		{"pdf_path present", `{"pdf_path":"/documents/invoice.pdf"}`, true},
		{"pdf_path empty string", `{"pdf_path":""}`, false},
		{"other metadata only", `{"foo":"bar"}`, false},
		{"empty object", `{}`, false},
		{"nil metadata", "", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := &domain.Invoice{}
			if tc.metadata != "" {
				inv.Metadata = sharedDomain.JSONRaw(tc.metadata)
			}
			if got := s.invoiceHasPDF(inv); got != tc.want {
				t.Errorf("invoiceHasPDF(metadata=%q) = %v, want %v", tc.metadata, got, tc.want)
			}
		})
	}
}
