package events

import (
	"fmt"
	"testing"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

// buildProjector returns a LedgerProjector with nil dependencies — safe for
// unit-testing deriveLedgerEntries (which does not use the repo, inbox or db).
func buildProjector() *LedgerProjector {
	return &LedgerProjector{logger: &noopProjectorLogger{}}
}

// makeEvent creates a minimal TransactionCreatedEvent for a given category.
func makeEvent(category financialDomain.FinancialMovementCategory, amount int64, currency string) financialDomain.TransactionCreatedEvent {
	txID := sharedDomain.NewID()
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	propID := sharedDomain.NewID()
	return financialDomain.TransactionCreatedEvent{
		TransactionID: txID,
		TenantID:      tenantID,
		Category:      category,
		Amount:        sharedDomain.Money{Amount: amount, Currency: currency},
		PropertyID:    &propID,
		OccurredAt:    time.Now().UTC(),
		Description:   "unit test transaction",
		CreatedBy:     createdBy,
	}
}

// assertEntryLeg verifies the projector set leg_index correctly and that
// TransactionID matches the event's ID.
func assertEntryLeg(t *testing.T, entry *financialDomain.LedgerEntry, expectedLeg int16, event financialDomain.TransactionCreatedEvent) {
	t.Helper()
	require.NotNil(t, entry.LegIndex, "leg_index must not be nil")
	assert.Equal(t, expectedLeg, *entry.LegIndex, "unexpected leg_index")
	assert.Equal(t, event.TransactionID, entry.TransactionID, "TransactionID must match event")
}

// noopProjectorLogger satisfies sharedDomain.Logger with no output — unit tests
// do not need real logs.
type noopProjectorLogger struct{}

func (l *noopProjectorLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *noopProjectorLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *noopProjectorLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *noopProjectorLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *noopProjectorLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *noopProjectorLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// ---------------------------------------------------------------------------
// GetEventType / GetHandlerName
// ---------------------------------------------------------------------------

func TestLedgerProjector_GetEventType(t *testing.T) {
	p := buildProjector()
	assert.Equal(t, "transaction.created", p.GetEventType())
}

func TestLedgerProjector_GetHandlerName(t *testing.T) {
	p := buildProjector()
	assert.Equal(t, "LedgerProjector", p.GetHandlerName())
}

// ---------------------------------------------------------------------------
// owner_period_payout  (2 legs)
// ---------------------------------------------------------------------------

func TestLedgerProjector_OwnerPeriodPayout_TwoLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 500_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "owner_period_payout must produce exactly 2 legs")

	// Legacy parity (LedgerService.PostPaymentToOwner): both legs use
	// entry_type 'payment' with the amount negated — cash leaves both the
	// agency and the owner-owed balance on payout.
	negated := ev.Amount.Negate()

	// Leg 0 — payment on owner account (we now owe them less).
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[0].AccountType, "leg 0 must affect owner account")
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[0].EntryType, "leg 0 must be 'payment' (legacy vocabulary, not 'debit')")
	assert.Equal(t, negated, entries[0].Amount, "leg 0 amount must be negated (legacy convention)")

	// Leg 1 — payment on agency_cash (cash physically leaves the agency).
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, "leg 1 must affect agency account")
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[1].EntryType, "leg 1 must be 'payment' (agency cash outflow)")
	assert.Equal(t, negated, entries[1].Amount, "leg 1 amount must be negated (legacy convention)")
}

// Both owner-payout legs must carry a source_id (the payout transaction) so they
// satisfy the "entries without source_id" ledger invariant; distinct source_types
// keep the two legs off the same (tenant, source_type, source_id) idempotency key.
func TestLedgerProjector_OwnerPeriodPayout_StampsSourceOnBothLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 450_000, "XOF")

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)

	for i, e := range entries {
		require.NotNil(t, e.SourceID, "leg %d must carry a source_id (no NULL)", i)
		assert.Equal(t, ev.TransactionID, *e.SourceID, "source_id must be the payout transaction id")
		assert.NotEmpty(t, e.SourceType, "leg %d must carry a source_type", i)
	}
	assert.NotEqual(t, entries[0].SourceType, entries[1].SourceType,
		"owner and agency legs need distinct source_types to avoid idempotency-index collision")
	assert.Equal(t, "owner_period_payout", entries[0].SourceType)
	assert.Equal(t, "agency_period_payout", entries[1].SourceType)
}

// newEntry defaults the entry's source_type/source_id from the originating
// transaction so derived legs are not orphaned (fixes the orphan-source_id
// invariant). Applies to the unguarded source types — the ones that actually
// orphan (expense_accrual/rent_payment/sales_commission).
func TestLedgerProjector_NewEntry_StampsSourceForUnguardedType(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryVendorPayment, 100_000, "XOF")
	ev.SourceType = "expense_accrual"
	sid := sharedDomain.NewID()
	ev.SourceID = &sid

	entry := p.newEntry(ev, 0, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeDebit,
		"vendor_payment", "desc", ev.Amount, ev.Amount, ev.OccurredAt)

	require.NotNil(t, entry.SourceID, "unguarded source_id must be stamped")
	assert.Equal(t, sid, *entry.SourceID)
	assert.Equal(t, "expense_accrual", entry.SourceType)
}

// newEntry must NOT stamp the source types guarded by the IF-14 partial unique
// index uq_ledger_entries_tenant_source_idempotent (invoice / payment_allocation
// / owner_rent_collection / agency_commission): that index omits leg_index, so a
// multi-leg projection sharing one guarded source would collide. Those types are
// written WITH source by their dedicated single-source direct writers instead.
func TestLedgerProjector_NewEntry_SkipsSourceForGuardedTypes(t *testing.T) {
	p := buildProjector()
	for _, guarded := range []string{"invoice", "payment_allocation", "owner_rent_collection", "agency_commission"} {
		ev := makeEvent(financialDomain.CategoryVendorPayment, 100_000, "XOF")
		ev.SourceType = guarded
		sid := sharedDomain.NewID()
		ev.SourceID = &sid

		entry := p.newEntry(ev, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypeCharge,
			"cat", "desc", ev.Amount, ev.Amount, ev.OccurredAt)

		assert.Empty(t, entry.SourceType, "guarded source_type %q must not be stamped by the multi-leg projector", guarded)
		assert.Nil(t, entry.SourceID, "guarded source_id (%q) must not be stamped", guarded)
	}
}

// A payout must post the NET reversed to the owner (gross collected minus
// expenses/commission), NOT the gross. Regression for the KCRA historical
// reversements that posted 3.0B of payouts against 2.2B actually disbursed
// because deriveOwnerPayout used t.Amount (gross) instead of t.NetAmount.
func TestLedgerProjector_OwnerPeriodPayout_UsesNetAmountNotGross(t *testing.T) {
	p := buildProjector()
	// Gross collected 500k; 50k expenses → only 450k net reversed to the owner.
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 500_000, "XOF")
	ev.NetAmount = sharedDomain.Money{Amount: 450_000, Currency: "XOF"}

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2, "owner_period_payout must produce exactly 2 legs")

	wantNet := ev.NetAmount.Negate()
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[0].AccountType)
	assert.Equal(t, wantNet, entries[0].Amount, "owner leg must post NET reversed, not gross")
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, wantNet, entries[1].Amount, "agency cash leg must post NET reversed, not gross")
	assert.NotEqual(t, ev.Amount.Negate(), entries[0].Amount, "must NOT post the gross amount")
}

// Fallback: when NetAmount is zero/unset, the payout uses the gross Amount —
// callers whose Amount already IS the payout (e.g. live owner payouts) are
// unaffected.
func TestLedgerProjector_OwnerPeriodPayout_FallsBackToAmountWhenNetUnset(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 300_000, "XOF") // NetAmount left zero

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)

	want := ev.Amount.Negate()
	assert.Equal(t, want, entries[0].Amount, "owner leg falls back to gross when net unset")
	assert.Equal(t, want, entries[1].Amount, "agency leg falls back to gross when net unset")
}

func TestLedgerProjector_OwnerPeriodPayout_TransactionIDSet(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 100_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	for i, e := range entries {
		assert.Equal(t, ev.TransactionID, e.TransactionID,
			"entry[%d] TransactionID must equal event TransactionID", i)
	}
}

func TestLedgerProjector_OwnerPeriodPayout_LegIndexSequential(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 100_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	for i, e := range entries {
		require.NotNil(t, e.LegIndex)
		assert.Equal(t, int16(i), *e.LegIndex, "leg_index must be sequential starting from 0")
	}
}

// ---------------------------------------------------------------------------
// sales_commission  (2 legs)
// ---------------------------------------------------------------------------

func TestLedgerProjector_SalesCommission_TwoLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategorySalesCommission, 2_000_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "sales_commission must produce exactly 2 legs")

	// Leg 0 — CREDIT cash bucket (cash in, +X) — Phase 3: was a debit that
	// self-cancelled the revenue leg.
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[0].EntryType)
	assert.Equal(t, ev.Amount, entries[0].Amount)
	require.NotNil(t, entries[0].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCash, *entries[0].AgencyBucket, "cash-in leg → cash bucket")

	// Leg 1 — CREDIT commission bucket (revenue, +X)
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
	assert.Equal(t, ev.Amount, entries[1].Amount)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[1].AgencyBucket, "revenue leg → commission bucket")
}

// ---------------------------------------------------------------------------
// owner_advance_disbursement  (2 legs)
// ---------------------------------------------------------------------------

func TestLedgerProjector_OwnerAdvanceDisbursement_TwoLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerAdvanceDisburse, 300_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "owner_advance_disbursement must produce exactly 2 legs")

	// The owner's balance is not touched: the advance is held separately.
	// Leg 0 — CREDIT agency owner_advances (the trust lends X to the owner)
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[0].EntryType)
	require.NotNil(t, entries[0].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketOwnerAdvances, *entries[0].AgencyBucket)
	assert.Equal(t, ev.Amount, entries[0].Amount)

	// Leg 1 — DEBIT agency cash (cash leaves the trust → −X)
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[1].EntryType)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCash, *entries[1].AgencyBucket)
	assert.Equal(t, ev.Amount, entries[1].Amount)
}

// ---------------------------------------------------------------------------
// rent_collection  (4 legs after Gap D — legacy parity)
// ---------------------------------------------------------------------------

func TestLedgerProjector_RentCollection_FourLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 4, "rent_collection must produce exactly 4 legs (renter charge + payment + owner credit + agency credit)")
}

func TestLedgerProjector_RentCollection_LegIndexSequential(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	for i, e := range entries {
		require.NotNil(t, e.LegIndex, "leg_index must not be nil on entry %d", i)
		assert.Equal(t, int16(i), *e.LegIndex, "entry %d must have leg_index = %d", i, i)
	}
}

func TestLedgerProjector_RentCollection_AccountTypesAndEntryTypes(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4)

	// Leg 0 — renter charge (Gap E: legacy vocabulary 'charge', not 'debit')
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType, "leg 0 must be renter")
	assert.Equal(t, financialDomain.LedgerEntryTypeCharge, entries[0].EntryType, "leg 0 must use 'charge' entry type")

	// Leg 1 — renter payment
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[1].AccountType, "leg 1 must be renter (payment side)")
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[1].EntryType, "leg 1 must use 'payment' entry type")

	// Leg 2 — owner credit
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[2].AccountType, "leg 2 must be owner")
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[2].EntryType)

	// Leg 3 — agency credit (commission)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[3].AccountType, "leg 3 must be agency")
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[3].EntryType)
}

func TestLedgerProjector_RentCollection_RenterChargeFallsBackToAmount(t *testing.T) {
	p := buildProjector()
	totalAmount := int64(200_000)
	ev := makeEvent(financialDomain.CategoryRentCollection, totalAmount, "XOF")
	// No Metadata["rent_charge_amount"] → charge leg falls back to t.Amount.

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4)
	assert.Equal(t, totalAmount, entries[0].Amount.Amount, "renter charge falls back to Amount when metadata absent")
	// Legacy parity: renter payment leg stores amount as NEGATIVE.
	assert.Equal(t, -totalAmount, entries[1].Amount.Amount, "renter payment leg negates the amount (legacy convention)")
}

// TestLedgerProjector_RentCollection_DescriptionsFromMetadata locks in Gap F:
// the projector must use per-leg pre-localised descriptions when the import
// provides them via Metadata, not concatenate an English prefix.
func TestLedgerProjector_RentCollection_DescriptionsFromMetadata(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")
	ev.Description = "Fallback that should NOT appear on any leg"
	ev.Metadata = map[string]interface{}{
		"desc_renter_charge":  "Charge de loyer historique (importé, lot job-123)",
		"desc_renter_payment": "Paiement de loyer historique (importé, job job-123)",
		"desc_owner_credit":   "Paiement de loyer historique (importé, job job-123) (déduction faite de la commission de 10.0%)",
		"desc_agency_credit":  "Commission sur paiement de loyer (10.0%)",
	}

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4)
	assert.Equal(t, "Charge de loyer historique (importé, lot job-123)", entries[0].Description)
	assert.Equal(t, "Paiement de loyer historique (importé, job job-123)", entries[1].Description)
	assert.Contains(t, entries[2].Description, "déduction faite de la commission")
	assert.Equal(t, "Commission sur paiement de loyer (10.0%)", entries[3].Description)
}

// TestLedgerProjector_RentCollection_DescriptionsFallback verifies the
// fallback path: when metadata doesn't carry per-leg descriptions, every
// leg uses the transaction-level description verbatim — no English prefix,
// no concatenation.
func TestLedgerProjector_RentCollection_DescriptionsFallback(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")
	ev.Description = "Generic transaction description"
	// No Metadata["desc_*"] keys.

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4)
	for i, e := range entries {
		assert.Equal(t, "Generic transaction description", e.Description,
			"leg %d should fall back to t.Description without any prefix", i)
	}
}

func TestLedgerProjector_RentCollection_RenterChargeFromMetadata(t *testing.T) {
	p := buildProjector()
	// Full obligation 300k, only 200k actually paid (partial).
	paidAmount := int64(200_000)
	totalDue := int64(300_000)
	ev := makeEvent(financialDomain.CategoryRentCollection, paidAmount, "XOF")
	ev.Metadata = map[string]interface{}{
		"rent_charge_amount": float64(totalDue), // JSON unmarshal shape
	}

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4)
	assert.Equal(t, totalDue, entries[0].Amount.Amount,
		"renter charge must use metadata rent_charge_amount (full obligation)")
	// Legacy parity: renter payment leg stores amount as NEGATIVE so SUM(amount)
	// over the ledger cancels the charge for fully-paid rows.
	assert.Equal(t, -paidAmount, entries[1].Amount.Amount,
		"renter payment must store amount negated (legacy convention)")
	// Net renter balance change = +300k + (-200k) = +100k (arrears) — verified by
	// the balanceDelta path; this test only checks the entry-level signs.
}

func TestLedgerProjector_RentCollection_TransactionIDOnAllLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	for i, e := range entries {
		assert.Equal(t, ev.TransactionID, e.TransactionID,
			"entry[%d] TransactionID must match event", i)
	}
}

// ---------------------------------------------------------------------------
// rent_collection — rent_legs metadata variants (Phase 2 foundation)
//
// The rent_legs hint lets installment N (N>1) suppress the charge leg so the
// renter isn't re-charged for the same period once per installment. Without
// this, operational AND import flows both double-charge under multi-installment.
// ---------------------------------------------------------------------------

// TestLedgerProjector_RentCollection_RentLegsFullEmitsAllFour pins the default
// behaviour: when rent_legs metadata is absent or "full", projector emits the
// classic 4-leg shape (charge + payment + owner credit + agency commission).
func TestLedgerProjector_RentCollection_RentLegsFullEmitsAllFour(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")
	ev.Metadata = map[string]interface{}{"rent_legs": "full"}

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 4, "rent_legs=full must emit all 4 legs")
	assert.Equal(t, financialDomain.LedgerEntryTypeCharge, entries[0].EntryType)
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[1].EntryType)
}

// TestLedgerProjector_RentCollection_RentLegsPaymentOnlyEmitsThree verifies
// that rent_legs=payment_only suppresses the charge leg. The remaining 3 legs
// (payment, owner credit, agency commission) fire normally.
func TestLedgerProjector_RentCollection_RentLegsPaymentOnlyEmitsThree(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 50_000, "XOF")
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(2_500, "XOF")
	ev.Metadata = map[string]interface{}{"rent_legs": "payment_only"}

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 3, "rent_legs=payment_only must emit 3 legs (no charge)")
	// No charge leg present.
	for i, e := range entries {
		assert.NotEqual(t, financialDomain.LedgerEntryTypeCharge, e.EntryType,
			"leg %d must not be a charge entry when rent_legs=payment_only", i)
	}
	// Order: payment / owner credit / agency credit.
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[0].EntryType)
	assert.Equal(t, int64(-50_000), entries[0].Amount.Amount, "payment amount negated per legacy convention")

	assert.Equal(t, financialDomain.AccountTypeOwner, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
	assert.Equal(t, int64(47_500), entries[1].Amount.Amount, "owner credit = payment − commission")

	assert.Equal(t, financialDomain.AccountTypeAgency, entries[2].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[2].EntryType)
	assert.Equal(t, int64(2_500), entries[2].Amount.Amount, "agency commission")
}

// TestLedgerProjector_RentCollection_RentLegsAbsentDefaultsToFull pins
// backwards compatibility: existing transactions written before this metadata
// key existed must keep producing 4 legs.
func TestLedgerProjector_RentCollection_RentLegsAbsentDefaultsToFull(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRentCollection, 150_000, "XOF")
	// No Metadata at all — must default to "full".

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 4, "missing rent_legs must default to the 4-leg shape")
	assert.Equal(t, financialDomain.LedgerEntryTypeCharge, entries[0].EntryType)
}

// ---------------------------------------------------------------------------
// owner_advance_recoupment  (2 legs) — P4 Wave 3
// ---------------------------------------------------------------------------

func TestLedgerProjector_OwnerAdvanceRecoupment_TwoLegs(t *testing.T) {
	p := buildProjector()

	// Trust-funded: the owner's share pays the trust receivable back.
	ev := makeEvent(financialDomain.CategoryOwnerAdvanceRecoup, 50_000, "XOF")
	ev.Metadata = map[string]interface{}{"funding_source": "trust"}
	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2, "owner_advance_recoupment must produce exactly 2 legs")
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[0].AccountType, "leg 0 debits the owner's share")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, ev.Amount, entries[0].Amount)
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[1].EntryType, "the trust receivable shrinks")
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketOwnerAdvances, *entries[1].AgencyBucket)

	// Agency-funded: the agency is repaid out of trust.
	ev = makeEvent(financialDomain.CategoryOwnerAdvanceRecoup, 50_000, "XOF")
	ev.Metadata = map[string]interface{}{"funding_source": "agency_funds"}
	entries = p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[1].AgencyBucket)
}

func TestLedgerProjector_OwnerAdvanceRecoupment_TransactionIDSet(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerAdvanceRecoup, 50_000, "XOF")

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	for i, e := range entries {
		assert.Equal(t, ev.TransactionID, e.TransactionID, "entry[%d] TransactionID must match event", i)
	}
}

// ---------------------------------------------------------------------------
// agency_commission_earned  (2 legs) — P4 Wave 3
// ---------------------------------------------------------------------------

func TestLedgerProjector_AgencyCommissionEarned_TwoLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryAgencyCommissionEarned, 30_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "agency_commission_earned must produce exactly 2 legs")

	// Leg 0 — debit agency_cash (commission received)
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[0].AccountType, "leg 0 must be agency (debit — cash in)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType, "leg 0 must be a debit")
	assert.Equal(t, ev.Amount, entries[0].Amount)

	// Leg 1 — credit agency_commission_revenue
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, "leg 1 must be agency (credit — revenue)")
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType, "leg 1 must be a credit")
	assert.Equal(t, ev.Amount, entries[1].Amount)
}

func TestLedgerProjector_AgencyCommissionEarned_ExplicitAccountHints(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryAgencyCommissionEarned, 20_000, "XOF")
	ev.DebitAccount = "agency_cash"
	ev.CreditAccount = "agency_commission_revenue"

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	// Descriptions should include the hint text
	assert.Contains(t, entries[0].Description, "agency_cash")
	assert.Contains(t, entries[1].Description, "agency_commission_revenue")
}

// ---------------------------------------------------------------------------
// vendor_payment  (2 legs, 3 source-type variants) — P4 Wave 3
// ---------------------------------------------------------------------------

// An owner-borne expense with no tracked vendor is not agency opex: neither the accrual
// nor its void may touch the commission bucket (the payment moves cash).
func TestLedgerProjector_OwnerExpenseWithoutVendor_LeavesCommissionAlone(t *testing.T) {
	p := buildProjector()
	for _, source := range []string{"expense_accrual", "expense_void"} {
		ev := makeEvent(financialDomain.CategoryVendorPayment, 75_000, "XOF")
		ev.SourceType = source
		ev.BearerType = "owner"
		ev.HasVendor = false

		entries := p.deriveLedgerEntries(ev)

		require.Len(t, entries, 2, source)
		assert.Equal(t, financialDomain.AccountTypeOwner, entries[0].AccountType, source)
		assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, source)
		assert.Nil(t, entries[1].AgencyBucket, "%s: owner expense agency leg stays unbucketed", source)
	}
}

// An agency-borne expense with no tracked vendor stays opex in the commission bucket.
func TestLedgerProjector_AgencyExpenseWithoutVendor_IsCommission(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryVendorPayment, 75_000, "XOF")
	ev.SourceType = "expense_accrual"
	ev.BearerType = "agency"
	ev.HasVendor = false

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 1)
	require.NotNil(t, entries[0].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[0].AgencyBucket)
}

func TestLedgerProjector_VendorPayment_Accrual(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryVendorPayment, 75_000, "XOF")
	ev.SourceType = "expense_accrual"

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "vendor_payment accrual must produce 2 legs")

	// Leg 0 — debit agency (expense incurred) → commission bucket (opex reduces P&L)
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[0].AccountType, "accrual leg 0: agency debit (expense)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, ev.Amount, entries[0].Amount)
	require.NotNil(t, entries[0].AgencyBucket, "agency opex leg must carry a bucket (Phase 3)")
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[0].AgencyBucket, "agency-borne opex is a commission-bucket (P&L) movement")

	// Leg 1 — credit vendor_account (we owe the vendor)
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeVendor, entries[1].AccountType, "accrual leg 1: vendor credit (liability)")
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
	assert.Equal(t, ev.Amount, entries[1].Amount)
}

func TestLedgerProjector_VendorPayment_DefaultToAccrual(t *testing.T) {
	// Empty SourceType should default to accrual semantics.
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryVendorPayment, 40_000, "XOF")
	// ev.SourceType is intentionally empty

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[0].AccountType, "default shape: agency debit (accrual)")
	assert.Equal(t, financialDomain.AccountTypeVendor, entries[1].AccountType, "default shape: vendor credit (accrual)")
}

func TestLedgerProjector_VendorPayment_Payment(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryVendorPayment, 60_000, "XOF")
	ev.SourceType = "expense_payment"

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "vendor_payment payment must produce 2 legs")

	// Leg 0 — debit vendor_account (reduces liability)
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeVendor, entries[0].AccountType, "payment leg 0: vendor debit (reduces liability)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, ev.Amount, entries[0].Amount)

	// Leg 1 — DEBIT agency cash (Phase 3: cash out → −X), stamped the cash bucket.
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, "payment leg 1: agency debit (cash out)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[1].EntryType)
	assert.Equal(t, ev.Amount, entries[1].Amount)
	require.NotNil(t, entries[1].AgencyBucket, "agency leg must carry a bucket (M2/Phase 3)")
	assert.Equal(t, financialDomain.AgencyBucketCash, *entries[1].AgencyBucket, "vendor payment is a cash-bucket movement")
}

func TestLedgerProjector_VendorPayment_Void(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryVendorPayment, 55_000, "XOF")
	ev.SourceType = "expense_void"

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "vendor_payment void must produce 2 legs")

	// Leg 0 — debit vendor_account (reverses liability)
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeVendor, entries[0].AccountType, "void leg 0: vendor debit (reverses liability)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)

	// Leg 1 — credit agency (reverses accrual)
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, "void leg 1: agency credit (reverses expense)")
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
}

func TestLedgerProjector_VendorPayment_TransactionIDOnAllLegs(t *testing.T) {
	p := buildProjector()
	for _, sourceType := range []string{"expense_accrual", "expense_payment", "expense_void", ""} {
		ev := makeEvent(financialDomain.CategoryVendorPayment, 10_000, "XOF")
		ev.SourceType = sourceType
		entries := p.deriveLedgerEntries(ev)
		require.Len(t, entries, 2, "source_type=%q", sourceType)
		for i, e := range entries {
			assert.Equal(t, ev.TransactionID, e.TransactionID, "source_type=%q entry[%d] TransactionID must match", sourceType, i)
		}
	}
}

// ---------------------------------------------------------------------------
// renter_refund  (2 legs) — P4 Wave 3
// ---------------------------------------------------------------------------

func TestLedgerProjector_RenterRefund_TwoLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRenterRefund, 30_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "renter_refund must produce exactly 2 legs")

	// Leg 0 — debit renter_account (reduces what we held)
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType, "leg 0 must be renter (debit — reduces held balance)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, ev.Amount, entries[0].Amount)

	// Leg 1 — DEBIT agency cash (Phase 3: cash out → −X), stamped the cash bucket.
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, "leg 1 must be agency (debit — cash out)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[1].EntryType)
	assert.Equal(t, ev.Amount, entries[1].Amount)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCash, *entries[1].AgencyBucket, "refund cash-out → cash bucket")
}

func TestLedgerProjector_RenterRefund_TransactionIDSet(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRenterRefund, 12_000, "XOF")
	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	for i, e := range entries {
		assert.Equal(t, ev.TransactionID, e.TransactionID, "entry[%d] TransactionID must match event", i)
	}
}

// ---------------------------------------------------------------------------
// manual_adjustment  (2 legs, or nil when fields missing) — P4 Wave 3
// ---------------------------------------------------------------------------

func TestLedgerProjector_ManualAdjustment_WithExplicitAccounts(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryManualAdjustment, 10_000, "XOF")
	ev.DebitAccount = "owner_account"
	ev.CreditAccount = "agency_cash"

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "manual_adjustment with valid accounts must produce 2 legs")

	// Leg 0 — debit per operator's DebitAccount
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[0].AccountType, "leg 0 must use DebitAccount type (owner)")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, ev.Amount, entries[0].Amount)

	// Leg 1 — credit per operator's CreditAccount
	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType, "leg 1 must use CreditAccount type (agency)")
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
	assert.Equal(t, ev.Amount, entries[1].Amount)
}

func TestLedgerProjector_ManualAdjustment_MissingDebitAccount_ReturnsNil(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryManualAdjustment, 5_000, "XOF")
	ev.DebitAccount = "" // missing
	ev.CreditAccount = "agency_cash"

	entries := p.deriveLedgerEntries(ev)
	assert.Nil(t, entries, "manual_adjustment with missing DebitAccount must return nil (operator error)")
}

func TestLedgerProjector_ManualAdjustment_MissingCreditAccount_ReturnsNil(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryManualAdjustment, 5_000, "XOF")
	ev.DebitAccount = "owner_account"
	ev.CreditAccount = "" // missing

	entries := p.deriveLedgerEntries(ev)
	assert.Nil(t, entries, "manual_adjustment with missing CreditAccount must return nil (operator error)")
}

func TestLedgerProjector_ManualAdjustment_BothMissing_ReturnsNil(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryManualAdjustment, 5_000, "XOF")
	// Both DebitAccount and CreditAccount intentionally empty

	entries := p.deriveLedgerEntries(ev)
	assert.Nil(t, entries, "manual_adjustment with both accounts missing must return nil")
}

func TestLedgerProjector_ManualAdjustment_VendorAccountType(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryManualAdjustment, 8_000, "XOF")
	ev.DebitAccount = "vendor_account"
	ev.CreditAccount = "renter_account"

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	assert.Equal(t, financialDomain.AccountTypeVendor, entries[0].AccountType)
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[1].AccountType)
}

func TestLedgerProjector_ManualAdjustment_TransactionIDSet(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryManualAdjustment, 7_000, "XOF")
	ev.DebitAccount = "agency_cash"
	ev.CreditAccount = "owner_account"

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)
	for i, e := range entries {
		assert.Equal(t, ev.TransactionID, e.TransactionID, "entry[%d] TransactionID must match event", i)
	}
}

// ---------------------------------------------------------------------------
// Unknown category — should return nil without error
// ---------------------------------------------------------------------------

func TestLedgerProjector_UnknownCategory_ReturnsNil(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryUnknown, 10_000, "XOF")
	entries := p.deriveLedgerEntries(ev)
	assert.Nil(t, entries, "unknown category must return nil silently (safe skip, not DLQ)")
}

// ---------------------------------------------------------------------------
// isUniqueConstraintViolation helper
// ---------------------------------------------------------------------------

func TestIsUniqueConstraintViolation_DetectsKnownMessages(t *testing.T) {
	cases := []struct {
		name   string
		errMsg string
		want   bool
	}{
		{"nil error", "", false},
		{"23505 sqlstate", "ERROR: duplicate key value violates unique constraint \"uq_ledger_entries_transaction_leg\" (SQLSTATE 23505)", true},
		{"pq style", "pq: duplicate key value violates unique constraint \"uq_ledger_entries_transaction_leg\"", true},
		{"generic duplicate", "duplicate key value violates unique constraint", true},
		{"unrelated error", "connection refused", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.errMsg == "" {
				assert.False(t, isUniqueConstraintViolation(nil))
				return
			}
			got := isUniqueConstraintViolation(fmt.Errorf("%s", tc.errMsg))
			assert.Equal(t, tc.want, got)
		})
	}
}

// ---------------------------------------------------------------------------
// PropertyID propagation
// ---------------------------------------------------------------------------

func TestLedgerProjector_OwnerPayout_PropertyIDPropagated(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryOwnerPeriodPayout, 100_000, "XOF")

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2)

	for i, e := range entries {
		require.NotNil(t, e.PropertyID, "entry[%d] PropertyID must be set", i)
		assert.Equal(t, *ev.PropertyID, *e.PropertyID, "entry[%d] PropertyID must match event", i)
	}
}

// ---------------------------------------------------------------------------
// renter_charge / renter_payment — single renter audit leg (#1168)
// ---------------------------------------------------------------------------

// A renter_charge transaction must project to exactly ONE renter debit (charge)
// entry — no owner/agency split (that's posted separately). Previously the leg
// used the invalid category "rent" → manual_adjustment → dropped.
func TestLedgerProjector_RenterCharge_SingleRenterChargeLeg(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRenterCharge, 120_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 1, "renter_charge must produce exactly 1 renter leg (no owner/agency split)")
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCharge, entries[0].EntryType)
	assert.Equal(t, string(financialDomain.CategoryRenterCharge), entries[0].Category)
	assert.Equal(t, ev.Amount, entries[0].Amount)
}

// A renter_payment transaction must project to exactly ONE renter payment
// (credit) entry.
func TestLedgerProjector_RenterPayment_SingleRenterPaymentLeg(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRenterPayment, 80_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 1, "renter_payment must produce exactly 1 renter leg")
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[0].EntryType)
	assert.Equal(t, string(financialDomain.CategoryRenterPayment), entries[0].Category)
	assert.Equal(t, ev.Amount, entries[0].Amount)
}

// resolveRenterLegAccounts stamps the renter account id (ClientID) onto the leg
// and returns false so the projector does NOT re-apply the balance (the posting
// service owns it).
func TestLedgerProjector_ResolveRenterLegAccounts_StampsClientIDSkipsBalance(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryRenterCharge, 120_000, "XOF")
	renterAccountID := sharedDomain.NewID()
	ev.ClientID = renterAccountID

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 1)

	applied := p.resolveRenterLegAccounts(ev, entries)
	assert.False(t, applied, "renter-AR legs must skip projector balance updates (caller owns balance)")
	assert.Equal(t, renterAccountID, entries[0].AccountID, "renter leg must carry the real renter account id")
}

// ---------------------------------------------------------------------------
// deposit_application  (Increment 2)
// ---------------------------------------------------------------------------

// Residual case (ETST): AR > D, whole deposit applied to arrears. 4 legs:
// renter payment −A, agency deposit_liability −A, owner +net, agency commission +.
func TestLedgerProjector_DepositApplication_Residual(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryDepositApplication, 180_000, "XOF") // Amount = D
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(18_000, "XOF")
	ev.Metadata = map[string]interface{}{
		"applied_amount":  float64(180_000),
		"arrears_settled": float64(180_000),
		"refund_amount":   float64(0),
	}

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4, "residual deposit application must produce 4 legs")

	// Leg 0 — renter payment, stored negated (AR down by A).
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[0].EntryType)
	assert.Equal(t, int64(-180_000), entries[0].Amount.Amount)

	// Leg 1 — agency deposit_liability release (debit, bucket deposit_liability).
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[1].EntryType)
	assert.Equal(t, int64(180_000), entries[1].Amount.Amount)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketDepositLiability, *entries[1].AgencyBucket)

	// Leg 2 — owner credit, net of commission.
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[2].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[2].EntryType)
	assert.Equal(t, int64(162_000), entries[2].Amount.Amount)

	// Leg 3 — agency commission credit (bucket commission).
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[3].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[3].EntryType)
	assert.Equal(t, int64(18_000), entries[3].Amount.Amount)
	require.NotNil(t, entries[3].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[3].AgencyBucket)

	// balanceDelta sanity: owner +net, commission +, deposit_liability −A.
	assert.Equal(t, int64(-180_000), balanceDelta(entries[0])) // renter AR down by A
	assert.Equal(t, int64(-180_000), balanceDelta(entries[1])) // deposit liability down by A
	assert.Equal(t, int64(162_000), balanceDelta(entries[2]))
	assert.Equal(t, int64(18_000), balanceDelta(entries[3]))
}

// Net refund case: D > AR. 6 legs — the applied pair, the arrears recognition
// pair, plus the refund pair (deposit_liability −refund, agency_cash −refund).
func TestLedgerProjector_DepositApplication_NetRefund(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryDepositApplication, 180_000, "XOF") // Amount = D
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(5_000, "XOF")
	ev.Metadata = map[string]interface{}{
		"applied_amount":  float64(50_000),
		"arrears_settled": float64(50_000),
		"refund_amount":   float64(130_000),
	}

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 6, "net-refund deposit application must produce 6 legs")

	// The last two legs are the refund pair.
	refundRelease := entries[4]
	refundCash := entries[5]
	assert.Equal(t, financialDomain.AccountTypeAgency, refundRelease.AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, refundRelease.EntryType)
	assert.Equal(t, int64(130_000), refundRelease.Amount.Amount)
	require.NotNil(t, refundRelease.AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketDepositLiability, *refundRelease.AgencyBucket)

	assert.Equal(t, financialDomain.AccountTypeAgency, refundCash.AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, refundCash.EntryType)
	assert.Equal(t, int64(130_000), refundCash.Amount.Amount)
	require.NotNil(t, refundCash.AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCash, *refundCash.AgencyBucket)

	// Total deposit_liability movement = −(A + refund) = −D.
	var depositDelta int64
	for _, e := range entries {
		if e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketDepositLiability {
			depositDelta += balanceDelta(e)
		}
	}
	assert.Equal(t, int64(-180_000), depositDelta, "whole deposit D released from the liability bucket")
}

// Pure refund (A==0, AR==0): no renter/owner/commission legs, only the refund pair.
func TestLedgerProjector_DepositApplication_PureRefund_NoRenterOwnerLegs(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryDepositApplication, 500_000, "XOF")
	ev.Metadata = map[string]interface{}{
		"applied_amount":  float64(0),
		"arrears_settled": float64(0),
		"refund_amount":   float64(500_000),
	}

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 2, "A==0 full refund must produce only the refund pair")
	for _, e := range entries {
		assert.Equal(t, financialDomain.AccountTypeAgency, e.AccountType, "no renter/owner legs when A==0")
	}
}

// ---------------------------------------------------------------------------
// credit_application  (renter-credit lifecycle — consume path)
// ---------------------------------------------------------------------------

// Credit applied to a commissionable invoice: 4 legs — renter payment −A,
// agency renter_credit −A, owner +(A−comm), agency commission +comm. NO cash leg.
func TestLedgerProjector_CreditApplication_Commissionable(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryCreditApplication, 20_000, "XOF") // Amount = A
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(2_000, "XOF")

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 4, "credit application to a commissionable invoice produces 4 legs")

	// Leg 0 — renter payment, stored negated (AR down by A).
	assert.Equal(t, financialDomain.AccountTypeRenter, entries[0].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypePayment, entries[0].EntryType)
	assert.Equal(t, int64(-20_000), entries[0].Amount.Amount)

	// Leg 1 — agency renter_credit release (debit, bucket renter_credit).
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[1].EntryType)
	assert.Equal(t, int64(20_000), entries[1].Amount.Amount)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketRenterCredit, *entries[1].AgencyBucket)

	// Leg 2 — owner credit, net of commission.
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[2].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[2].EntryType)
	assert.Equal(t, int64(18_000), entries[2].Amount.Amount)

	// Leg 3 — agency commission credit (bucket commission).
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[3].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[3].EntryType)
	assert.Equal(t, int64(2_000), entries[3].Amount.Amount)
	require.NotNil(t, entries[3].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[3].AgencyBucket)

	// balanceDelta identity: Δcash 0 == owner + commission − renter_credit.
	assert.Equal(t, int64(-20_000), balanceDelta(entries[0])) // renter AR down by A
	assert.Equal(t, int64(-20_000), balanceDelta(entries[1])) // renter_credit liability down by A
	assert.Equal(t, int64(18_000), balanceDelta(entries[2]))
	assert.Equal(t, int64(2_000), balanceDelta(entries[3]))
	var cashDelta int64
	for _, e := range entries {
		if e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketCash {
			cashDelta += balanceDelta(e)
		}
	}
	assert.Equal(t, int64(0), cashDelta, "credit application moves no cash")
}

// Credit applied to a NON-commissionable invoice (e.g. a fee): comm=0 → 3 legs,
// owner gets the full A, no commission leg.
func TestLedgerProjector_CreditApplication_NonCommissionable(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryCreditApplication, 15_000, "XOF")
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")

	entries := p.deriveLedgerEntries(ev)
	require.Len(t, entries, 3, "no commission → renter payment, renter_credit release, owner credit")
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[2].AccountType)
	assert.Equal(t, int64(15_000), entries[2].Amount.Amount, "owner recognises the full applied amount")
	for _, e := range entries {
		assert.NotEqual(t, financialDomain.AgencyBucketCommission, bucketOrEmpty(e), "no commission leg")
	}
}

func bucketOrEmpty(e *financialDomain.LedgerEntry) financialDomain.AgencyBucket {
	if e.AgencyBucket == nil {
		return ""
	}
	return *e.AgencyBucket
}

// Owner-held deposit: the owner gives the deposit back wherever an agency-held
// one is released, and the agency's deposit bucket never moves. The example from
// the KCRA workflow: a 400,000 deposit covers the last two unpaid months at 10%.
func TestLedgerProjector_DepositApplication_OwnerHeld(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryDepositApplication, 400_000, "XOF")
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(40_000, "XOF")
	ev.Metadata = map[string]interface{}{
		"deposit_custody": "held_by_owner",
		"applied_amount":  float64(400_000),
		"arrears_settled": float64(400_000),
		"refund_amount":   float64(0),
	}

	entries := p.deriveLedgerEntries(ev)
	var owner, renter, commission, depositBucket, cash int64
	for _, e := range entries {
		switch {
		case e.AccountType == financialDomain.AccountTypeOwner:
			owner += balanceDelta(e)
		case e.AccountType == financialDomain.AccountTypeRenter:
			renter += balanceDelta(e)
		case e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketCommission:
			commission += balanceDelta(e)
		case e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketDepositLiability:
			depositBucket += balanceDelta(e)
		case e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketCash:
			cash += balanceDelta(e)
		}
	}
	assert.Equal(t, int64(-40_000), owner, "owner: −400,000 deposit held + 360,000 rent net")
	assert.Equal(t, int64(-400_000), renter, "the renter's two months are settled")
	assert.Equal(t, int64(40_000), commission, "the agency's commission on the recovered rent")
	assert.Zero(t, depositBucket, "the agency never held this deposit")
	assert.Zero(t, cash, "no cash moves")

	// With a refund: the agency pays it from the owner's funds.
	ev.Metadata = map[string]interface{}{
		"deposit_custody": "held_by_owner",
		"applied_amount":  float64(100_000),
		"arrears_settled": float64(0),
		"refund_amount":   float64(300_000),
	}
	ev.CommissionAmount = sharedDomain.NewMoneyFromMinorUnits(0, "XOF")
	owner, cash, depositBucket = 0, 0, 0
	for _, e := range p.deriveLedgerEntries(ev) {
		switch {
		case e.AccountType == financialDomain.AccountTypeOwner:
			owner += balanceDelta(e)
		case e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketCash:
			cash += balanceDelta(e)
		case e.AgencyBucket != nil && *e.AgencyBucket == financialDomain.AgencyBucketDepositLiability:
			depositBucket += balanceDelta(e)
		}
	}
	assert.Equal(t, int64(-400_000), owner, "owner gives back 100,000 applied + 300,000 refunded")
	assert.Equal(t, int64(-300_000), cash, "the refund leaves trust cash")
	assert.Zero(t, depositBucket)
}

// ---------------------------------------------------------------------------
// agency_fee (2 legs) — an agency fee charged to the owner (yearly tax fee)
// ---------------------------------------------------------------------------

func TestLedgerProjector_AgencyFee_OwnerDebitAgencyCommission(t *testing.T) {
	p := buildProjector()
	ev := makeEvent(financialDomain.CategoryAgencyFee, 75_000, "XOF")

	entries := p.deriveLedgerEntries(ev)

	require.Len(t, entries, 2, "agency_fee must produce exactly 2 legs")
	assertEntryLeg(t, entries[0], 0, ev)
	assert.Equal(t, financialDomain.AccountTypeOwner, entries[0].AccountType, "leg 0 charges the owner")
	assert.Equal(t, financialDomain.LedgerEntryTypeDebit, entries[0].EntryType)
	assert.Equal(t, int64(-75_000), balanceDelta(entries[0]), "the owner's balance goes down")

	assertEntryLeg(t, entries[1], 1, ev)
	assert.Equal(t, financialDomain.AccountTypeAgency, entries[1].AccountType)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, entries[1].EntryType)
	require.NotNil(t, entries[1].AgencyBucket)
	assert.Equal(t, financialDomain.AgencyBucketCommission, *entries[1].AgencyBucket, "earned as commission, no cash moves")
	assert.Equal(t, int64(75_000), balanceDelta(entries[1]))
}
