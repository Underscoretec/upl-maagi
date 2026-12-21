package services

import (
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
)

// TestBuildInvoiceTemplateData_CountryDrivenDateFormat verifies that the
// financial invoice PDF template data formats invoiceDate + dueDate using the
// tenant's country civil format — DD/MM/YYYY for CI, MM/DD/YYYY for US, and the
// ISO (YYYY-MM-DD) platform fallback for unknown/empty — matching the capability
// the (to-be-retired) invoice module provided via
// chromedp_invoice_generator_service_test.go:TestPrepareTemplateData_CountryDrivenDateFormat.
//
// Ported here as the failing test that proves the financial module cannot yet
// render customizations-aware invoice PDFs: before the port,
// buildInvoiceTemplateData took no country and hardcoded "2006-01-02" (ISO) for
// both dates regardless of jurisdiction. Retiring the invoice module without
// this port would regress CIV invoices from DD/MM/YYYY to YYYY-MM-DD.
func TestBuildInvoiceTemplateData_CountryDrivenDateFormat(t *testing.T) {
	issue := time.Date(2026, 7, 11, 0, 0, 0, 0, time.UTC)
	due := time.Date(2026, 8, 3, 0, 0, 0, 0, time.UTC)

	cases := []struct {
		name          string
		country       string
		wantIssueDate string
		wantDueDate   string
	}{
		{"CI (DD/MM/YYYY)", "CI", "11/07/2026", "03/08/2026"},
		{"US (MM/DD/YYYY)", "US", "07/11/2026", "08/03/2026"},
		{"unknown falls back to ISO", "", "2026-07-11", "2026-08-03"},
	}

	s := &InvoiceService{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv := &domain.Invoice{
				InvoiceNumber: "FACT-2026-001",
				Currency:      "XOF",
				IssueDate:     issue,
				DueDate:       due,
			}

			out := s.buildInvoiceTemplateData(inv, tc.country, true)

			data, ok := out["data"].(map[string]interface{})
			if !ok {
				t.Fatalf("template data missing 'data' map")
			}
			if got := data["invoiceDate"]; got != tc.wantIssueDate {
				t.Errorf("invoiceDate = %v, want %q (country=%s)", got, tc.wantIssueDate, tc.country)
			}
			if got := data["dueDate"]; got != tc.wantDueDate {
				t.Errorf("dueDate = %v, want %q (country=%s)", got, tc.wantDueDate, tc.country)
			}
		})
	}
}
