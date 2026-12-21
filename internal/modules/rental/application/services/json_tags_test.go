package services

import (
	"encoding/json"
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestLeaseMonthlyInvoicePreview_JSONTags(t *testing.T) {
	preview := &LeaseMonthlyInvoicePreview{
		LeaseID:         domain.NewID(),
		Month:           "2025-06",
		Title:           "Test",
		DueDate:         time.Now(),
		Currency:        "XOF",
		Items:           []InvoiceLineItem{},
		SubtotalAmount:  domain.Money{Amount: 100, Currency: "XOF"},
		TotalAmount:     domain.Money{Amount: 100, Currency: "XOF"},
		ArrearsAmount:   domain.Money{Amount: 0, Currency: "XOF"},
		PenaltiesAmount: domain.Money{Amount: 0, Currency: "XOF"},
	}
	b, err := json.Marshal(preview)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	// Every key in the JSON must be snake_case (no uppercase letters)
	for key := range m {
		for _, c := range key {
			if c >= 'A' && c <= 'Z' {
				t.Errorf("JSON key %q contains uppercase — missing or incorrect json tag", key)
				break
			}
		}
	}

	// Verify specific keys exist
	expectedKeys := []string{
		"lease_id", "month", "title", "due_date", "currency",
		"items", "subtotal_amount", "total_amount",
		"arrears_amount", "penalties_amount",
	}
	for _, k := range expectedKeys {
		if _, ok := m[k]; !ok {
			t.Errorf("expected JSON key %q not found in output", k)
		}
	}

	t.Logf("JSON keys: %v", func() []string {
		keys := make([]string, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		return keys
	}())
}
