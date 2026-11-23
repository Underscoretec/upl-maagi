package services

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestRecordInvoicePaymentResult_SnakeCaseJSON proves the fix for the
// invoice-settlement response that serialized in PascalCase
// (data.PaymentID / data.PendingClearance) instead of the API-wide snake_case
// convention. The result struct (and its nested Correlation) must now marshal
// with snake_case keys.
func TestRecordInvoicePaymentResult_SnakeCaseJSON(t *testing.T) {
	b, err := json.Marshal(RecordInvoicePaymentResult{})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	got := string(b)

	wantKeys := []string{
		`"payment_id"`,
		`"correlation"`,
		`"pending_clearance"`,
		`"touched_invoice_ids"`,
		`"settled_invoice_ids"`,
	}
	for _, k := range wantKeys {
		if !strings.Contains(got, k) {
			t.Errorf("expected snake_case key %s in %s", k, got)
		}
	}

	forbidden := []string{`"PaymentID"`, `"PendingClearance"`, `"Correlation"`, `"TouchedInvoiceIDs"`}
	for _, k := range forbidden {
		if strings.Contains(got, k) {
			t.Errorf("unexpected PascalCase key %s in %s", k, got)
		}
	}
}
