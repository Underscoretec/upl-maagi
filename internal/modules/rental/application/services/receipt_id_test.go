package services_test

import (
	"testing"
	"time"

	"maagi/internal/modules/rental/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

const (
	tenantA = "11111111-1111-1111-1111-111111111111"
	tenantB = "22222222-2222-2222-2222-222222222222"
	leaseA  = "33333333-3333-3333-3333-333333333333"
	leaseB  = "44444444-4444-4444-4444-444444444444"
)

func mustID(s string) sharedDomain.ID {
	return sharedDomain.MustParseID(s)
}

// TestDeriveReceiptID_Determinism — same inputs always produce same ID.
// This is the core property the idempotency check relies on.
func TestDeriveReceiptID_Determinism(t *testing.T) {
	tenant := mustID(tenantA)
	lease := mustID(leaseA)
	paidAt := time.Date(2025, time.April, 2, 14, 23, 0, 0, time.UTC)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}

	id1 := services.DeriveReceiptID(tenant, lease, paidAt, amount, "TX-123", "")
	id2 := services.DeriveReceiptID(tenant, lease, paidAt, amount, "TX-123", "")
	if id1 != id2 {
		t.Errorf("same inputs produced different IDs: %q vs %q", id1, id2)
	}
}

// TestDeriveReceiptID_TenantNamespace — same content hash but different
// tenants yield different IDs. Guarantees per-tenant idempotency isolation.
func TestDeriveReceiptID_TenantNamespace(t *testing.T) {
	lease := mustID(leaseA)
	paidAt := time.Date(2025, time.April, 2, 0, 0, 0, 0, time.UTC)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}

	idA := services.DeriveReceiptID(mustID(tenantA), lease, paidAt, amount, "TX-1", "")
	idB := services.DeriveReceiptID(mustID(tenantB), lease, paidAt, amount, "TX-1", "")
	if idA == idB {
		t.Errorf("different tenants produced same ID: %q", idA)
	}
}

// TestDeriveReceiptID_DifferentLeases — same tenant, different leases →
// different IDs. Two leases can have identical receipts (same date, same
// amount, no ref) and the matcher must still tell them apart.
func TestDeriveReceiptID_DifferentLeases(t *testing.T) {
	tenant := mustID(tenantA)
	paidAt := time.Date(2025, time.April, 2, 0, 0, 0, 0, time.UTC)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}

	idA := services.DeriveReceiptID(tenant, mustID(leaseA), paidAt, amount, "", "")
	idB := services.DeriveReceiptID(tenant, mustID(leaseB), paidAt, amount, "", "")
	if idA == idB {
		t.Errorf("different leases produced same ID: %q", idA)
	}
}

// TestDeriveReceiptID_AmountSensitivity — 1-unit-different amounts → distinct
// IDs. Protects against the "renter pays 149999 vs 150000" near-collision.
func TestDeriveReceiptID_AmountSensitivity(t *testing.T) {
	tenant := mustID(tenantA)
	lease := mustID(leaseA)
	paidAt := time.Date(2025, time.April, 2, 0, 0, 0, 0, time.UTC)

	id1 := services.DeriveReceiptID(tenant, lease,
		paidAt, sharedDomain.Money{Amount: 150000, Currency: "XOF"}, "", "")
	id2 := services.DeriveReceiptID(tenant, lease,
		paidAt, sharedDomain.Money{Amount: 149999, Currency: "XOF"}, "", "")
	if id1 == id2 {
		t.Errorf("1-unit-different amounts collided: %q", id1)
	}
}

// TestDeriveReceiptID_DateSensitivity — same content, different paid_at →
// distinct IDs. Two payments on consecutive days should never collide.
func TestDeriveReceiptID_DateSensitivity(t *testing.T) {
	tenant := mustID(tenantA)
	lease := mustID(leaseA)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}

	d1 := time.Date(2025, time.April, 2, 0, 0, 0, 0, time.UTC)
	d2 := time.Date(2025, time.April, 3, 0, 0, 0, 0, time.UTC)

	id1 := services.DeriveReceiptID(tenant, lease, d1, amount, "TX-1", "")
	id2 := services.DeriveReceiptID(tenant, lease, d2, amount, "TX-1", "")
	if id1 == id2 {
		t.Errorf("consecutive dates collided: %q", id1)
	}
}

// TestDeriveReceiptID_DateNormalization — paid_at varies only in time-of-day,
// hash uses only the date portion → same ID. Operators recording a payment
// at 9am vs 5pm should not produce distinct receipts.
func TestDeriveReceiptID_DateNormalization(t *testing.T) {
	tenant := mustID(tenantA)
	lease := mustID(leaseA)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}

	morning := time.Date(2025, time.April, 2, 9, 0, 0, 0, time.UTC)
	evening := time.Date(2025, time.April, 2, 17, 30, 0, 0, time.UTC)

	id1 := services.DeriveReceiptID(tenant, lease, morning, amount, "TX-1", "")
	id2 := services.DeriveReceiptID(tenant, lease, evening, amount, "TX-1", "")
	if id1 != id2 {
		t.Errorf("same date different times produced different IDs: %q vs %q", id1, id2)
	}
}

// TestDeriveReceiptID_TiebreakerHierarchy — when transaction_ref is empty,
// cheque_number is used. When both are empty, the ID is still
// deterministic (collisions WILL happen for identical cash payments —
// caller must supply ref/cheque or rely on the source's unique id_recouvrement).
func TestDeriveReceiptID_TiebreakerHierarchy(t *testing.T) {
	tenant := mustID(tenantA)
	lease := mustID(leaseA)
	paidAt := time.Date(2025, time.April, 2, 0, 0, 0, 0, time.UTC)
	amount := sharedDomain.Money{Amount: 150000, Currency: "XOF"}

	// 1. ref alone vs cheque alone with same value → SAME ID (tiebreaker
	//    falls through to whichever is present).
	idRef := services.DeriveReceiptID(tenant, lease, paidAt, amount, "TX-1", "")
	idCheque := services.DeriveReceiptID(tenant, lease, paidAt, amount, "", "TX-1")
	if idRef != idCheque {
		t.Errorf("ref vs cheque with same value should collapse to same hash: %q vs %q",
			idRef, idCheque)
	}

	// 2. ref takes priority over cheque when both supplied.
	idBoth := services.DeriveReceiptID(tenant, lease, paidAt, amount, "TX-1", "CHEQUE-99")
	if idBoth != idRef {
		t.Errorf("ref should win over cheque when both supplied: got %q want %q",
			idBoth, idRef)
	}

	// 3. Different refs → different IDs.
	idAlt := services.DeriveReceiptID(tenant, lease, paidAt, amount, "TX-2", "")
	if idAlt == idRef {
		t.Errorf("different refs produced same ID: %q", idAlt)
	}

	// 4. Empty tiebreakers — same content collides (documented behaviour).
	idEmpty1 := services.DeriveReceiptID(tenant, lease, paidAt, amount, "", "")
	idEmpty2 := services.DeriveReceiptID(tenant, lease, paidAt, amount, "", "")
	if idEmpty1 != idEmpty2 {
		t.Errorf("empty tiebreakers should still be deterministic: %q vs %q",
			idEmpty1, idEmpty2)
	}
}

// TestDeriveReceiptID_CurrencySensitivity — same numeric amount in different
// currencies → distinct IDs. Critical because the matcher's currency check
// happens after the receipt_id lookup.
func TestDeriveReceiptID_CurrencySensitivity(t *testing.T) {
	tenant := mustID(tenantA)
	lease := mustID(leaseA)
	paidAt := time.Date(2025, time.April, 2, 0, 0, 0, 0, time.UTC)

	idXOF := services.DeriveReceiptID(tenant, lease,
		paidAt, sharedDomain.Money{Amount: 150000, Currency: "XOF"}, "TX-1", "")
	idUSD := services.DeriveReceiptID(tenant, lease,
		paidAt, sharedDomain.Money{Amount: 150000, Currency: "USD"}, "TX-1", "")
	if idXOF == idUSD {
		t.Errorf("different currencies collided: %q", idXOF)
	}
}
