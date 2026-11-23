package domain_test

import (
	"encoding/json"
	"testing"
	"time"

	"maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TestOverpaymentPolicy_IsValid exercises the closed-enum semantics.
func TestOverpaymentPolicy_IsValid(t *testing.T) {
	cases := []struct {
		name string
		p    domain.OverpaymentPolicy
		want bool
	}{
		{"apply-to-next is valid", domain.PolicyApplyToNext, true},
		{"hold-as-credit is valid", domain.PolicyHoldAsCredit, true},
		{"empty is invalid", "", false},
		{"unknown string is invalid", "refund", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.p.IsValid(); got != tc.want {
				t.Errorf("IsValid(%q) = %v, want %v", tc.p, got, tc.want)
			}
		})
	}
}

// TestApplication_JSONRoundTrip confirms the JSON marshalling produces the
// shape the rental.recompute_paid_amount_from_applications() trigger
// expects: applications[].amount.amount (a numeric string).
func TestApplication_JSONRoundTrip(t *testing.T) {
	received := time.Date(2025, time.April, 2, 14, 23, 0, 0, time.UTC)
	recorded := time.Date(2025, time.April, 2, 16, 0, 0, 0, time.UTC)
	app := domain.Application{
		ReceiptID:                  "550e8400-e29b-41d4-a716-446655440000",
		ReceivedAt:                 received,
		Amount:                     sharedDomain.Money{Amount: 75000, Currency: "XOF"},
		Method:                     "check",
		TransactionRef:             "TX-12345",
		ChequeBank:                 "SGBCI",
		ChequeNumber:               "2113533",
		ChequeScanURL:              "s3://bucket/scanchequenew_18014.pdf",
		Notes:                      "partial — operator to follow up",
		RecordedBy:                 sharedDomain.MustParseID("ffffffff-ffff-ffff-ffff-ffffffffffff"),
		RecordedAt:                 recorded,
		Late:                       false,
		AppliedPeriodIndexChosenBy: "auto",
	}

	raw, err := json.Marshal(app)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	// Trigger-side accessor uses (applications[].amount.amount)::BIGINT.
	// Verify the JSON shape exposes that path.
	var probe map[string]any
	if err := json.Unmarshal(raw, &probe); err != nil {
		t.Fatalf("unmarshal to probe: %v", err)
	}
	amount, ok := probe["amount"].(map[string]any)
	if !ok {
		t.Fatalf("expected `amount` to be an object, got %T", probe["amount"])
	}
	if got := amount["amount"]; got != float64(75000) {
		t.Errorf("amount.amount = %v (type %T), want 75000", got, got)
	}
	if got := amount["currency"]; got != "XOF" {
		t.Errorf("amount.currency = %v, want XOF", got)
	}

	// Round-trip back to struct.
	var back domain.Application
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("unmarshal back: %v", err)
	}
	if back.ReceiptID != app.ReceiptID {
		t.Errorf("ReceiptID round-trip lost: got %q", back.ReceiptID)
	}
	if back.Amount.Amount != app.Amount.Amount || back.Amount.Currency != app.Amount.Currency {
		t.Errorf("Amount round-trip lost: got %+v", back.Amount)
	}
	if back.ChequeNumber != app.ChequeNumber {
		t.Errorf("ChequeNumber round-trip lost: got %q", back.ChequeNumber)
	}
	if !back.ReceivedAt.Equal(app.ReceivedAt) {
		t.Errorf("ReceivedAt round-trip lost: got %v", back.ReceivedAt)
	}
}

// TestRentPayment_Applications_Accessors covers the helper trio:
// DecodeApplications / SetApplications / AppendApplication. The Append
// path is what the matcher uses on every receipt; SetApplications is what
// the import processor uses when rebuilding an entire row from CSV.
func TestRentPayment_Applications_Accessors(t *testing.T) {
	rp := &domain.RentPayment{}

	// 1) Empty JSONB → empty slice (not nil — callers can len() safely).
	apps, err := rp.DecodeApplications()
	if err != nil {
		t.Fatalf("DecodeApplications on empty: %v", err)
	}
	if len(apps) != 0 {
		t.Fatalf("expected empty slice on fresh row, got len=%d", len(apps))
	}

	// 2) Append → DecodeApplications returns the new entry.
	app1 := domain.Application{
		ReceiptID:  "receipt-1",
		ReceivedAt: time.Date(2025, time.March, 3, 0, 0, 0, 0, time.UTC),
		Amount:     sharedDomain.Money{Amount: 80000, Currency: "XOF"},
		Method:     "check",
		RecordedBy: sharedDomain.MustParseID("ffffffff-ffff-ffff-ffff-ffffffffffff"),
		RecordedAt: time.Date(2025, time.March, 3, 9, 0, 0, 0, time.UTC),
	}
	if err := rp.AppendApplication(app1); err != nil {
		t.Fatalf("AppendApplication 1: %v", err)
	}
	apps, err = rp.DecodeApplications()
	if err != nil || len(apps) != 1 {
		t.Fatalf("after first append: err=%v len=%d", err, len(apps))
	}
	if apps[0].ReceiptID != "receipt-1" {
		t.Errorf("first append: ReceiptID = %q", apps[0].ReceiptID)
	}

	// 3) Second append accumulates (append-only journal).
	app2 := app1
	app2.ReceiptID = "receipt-2"
	app2.Amount = sharedDomain.Money{Amount: 70000, Currency: "XOF"}
	if err := rp.AppendApplication(app2); err != nil {
		t.Fatalf("AppendApplication 2: %v", err)
	}
	apps, _ = rp.DecodeApplications()
	if len(apps) != 2 {
		t.Fatalf("after second append: len=%d, want 2", len(apps))
	}
	if apps[0].ReceiptID != "receipt-1" || apps[1].ReceiptID != "receipt-2" {
		t.Errorf("order lost: %v", apps)
	}

	// 4) SetApplications with empty slice clears.
	if err := rp.SetApplications(nil); err != nil {
		t.Fatalf("SetApplications nil: %v", err)
	}
	apps, _ = rp.DecodeApplications()
	if len(apps) != 0 {
		t.Errorf("after SetApplications(nil): len=%d, want 0", len(apps))
	}
}
