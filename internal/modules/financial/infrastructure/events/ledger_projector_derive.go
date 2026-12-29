package events

import (
	"fmt"
	"time"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
)

// deriveLedgerEntries switches on the transaction category and returns the
// paired entries to be inserted.  Returns nil when the category is unknown
// (safe skip) or when manual_adjustment is missing required account fields
// (operator error — also a safe skip, not DLQ-worthy).
//
// NOTE: The method itself cannot return an error because it is also called
// internally from ProjectInline.  All nine categories are now fully implemented.
func (p *LedgerProjector) deriveLedgerEntries(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	switch t.Category {
	case financialDomain.CategoryRentCollection:
		return p.deriveRentCollection(t)
	case financialDomain.CategoryOwnerPeriodPayout:
		return p.deriveOwnerPayout(t)
	case financialDomain.CategoryOwnerAdvanceDisburse:
		return p.deriveOwnerAdvanceDisbursement(t)
	case financialDomain.CategoryOwnerAdvanceRecoup:
		return p.deriveOwnerAdvanceRecoupment(t)
	case financialDomain.CategoryAgencyFee:
		return p.deriveAgencyFee(t)
	case financialDomain.CategoryAgencyCommissionEarned:
		return p.deriveAgencyCommission(t)
	case financialDomain.CategoryVendorPayment:
		return p.deriveVendorPayment(t)
	case financialDomain.CategorySalesCommission:
		return p.deriveSalesCommission(t)
	case financialDomain.CategoryRenterRefund:
		return p.deriveRenterRefund(t)
	case financialDomain.CategoryRenterCharge:
		return p.deriveRenterCharge(t)
	case financialDomain.CategoryRenterPayment:
		return p.deriveRenterPayment(t)
	case financialDomain.CategoryManualAdjustment:
		return p.deriveManualAdjustment(t)
	case financialDomain.CategoryDepositApplication:
		return p.deriveDepositApplication(t)
	case financialDomain.CategoryCreditApplication:
		return p.deriveCreditApplication(t)
	case financialDomain.CategoryReviewHold:
		return p.deriveReviewTransfer(t, true)
	case financialDomain.CategoryReviewRelease:
		return p.deriveReviewTransfer(t, false)
	case financialDomain.CategoryTaxPayment:
		return p.deriveTaxPayment(t)
	case financialDomain.CategoryUnknown:
		p.logger.Warn("LedgerProjector: skipping unknown-category transaction (likely legacy backfill data)",
			domain.Field{Key: "transaction_id", Value: t.TransactionID.String()},
		)
		return nil
	default:
		p.logger.Warn("LedgerProjector: skipping unrecognised category",
			domain.Field{Key: "category", Value: string(t.Category)},
			domain.Field{Key: "transaction_id", Value: t.TransactionID.String()},
		)
		return nil
	}
}

// deriveOwnerPayout handles CategoryOwnerPeriodPayout.
//
// Accounting:
//
//	Leg 0 (debit)  — owner_account  : agency owes owner money → debit owner-side
//	Leg 1 (credit) — agency_cash    : agency's cash goes out → credit cash account
func (p *LedgerProjector) deriveOwnerPayout(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	// Legacy parity (matches LedgerService.PostPaymentToOwner, line 1067):
	//   - entry_type = "payment" (legacy vocabulary, not "debit")
	//   - amount     = Negate(t.Amount)  (legacy convention: payouts stored
	//                  with negative amount so SUM(amount) reduces and the
	//                  balanceDelta path-1 short-circuit subtracts cleanly)
	//
	// Without Negate, a positive amount on an owner-payment leg made
	// `balanceDelta` return -amt (decrease — correct direction) but SUM(amount)
	// inflated to legacy×2, AND any caller that passed a negative t.Amount
	// would double-negate and end up INCREASING the balance, which is the
	// pattern that doubled the owner-balance display in the 2026-05-20 test.
	//
	// A payout moves the NET amount reversed to the owner (gross collected minus
	// expenses/commission) out of both the owner-payable and the agency cash —
	// NOT the gross collection. The disbursement import sets NetAmount explicitly
	// (solde_a_reverser); without this the owner-payout ledger overstated by the
	// gross−net gap (expenses), e.g. KCRA historical reversements posted 3.0B of
	// payouts against 2.2B actually disbursed. Fall back to Amount for callers
	// whose Amount already IS the payout (NetAmount zero/unset).
	payoutBase := t.NetAmount
	if payoutBase.Amount <= 0 {
		payoutBase = t.Amount
	}
	payoutAmount := payoutBase.Negate()

	// Gap F-equivalent for disbursements: read per-leg pre-localised
	// descriptions from Metadata when the upstream writer (the disbursement
	// import) provides them. Falls back to the transaction-level Description
	// for callers that don't pre-localise. Drops the mixed-language English
	// prefixes that previously produced output like
	// "Owner period payout — Historical owner disbursement".
	descOwner := metaStringOrFallback(t.Metadata, "desc_owner_payment", t.Description)
	descAgency := metaStringOrFallback(t.Metadata, "desc_agency_payment", t.Description)

	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypePayment,
		string(financialDomain.CategoryOwnerPeriodPayout),
		descOwner,
		payoutAmount, zeroBalance, now)

	// Agency cash also leaves on a payout → agency balance must go DOWN. Use
	// "payment" + negative amount so balanceDelta path-1 returns the amount
	// as-is (negative). The previous (credit, +amt) shape produced
	// balanceDelta = +amt (agency balance UP), the opposite of legacy.
	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypePayment,
		string(financialDomain.CategoryOwnerPeriodPayout),
		descAgency,
		payoutAmount, zeroBalance, now)

	// Stamp a source on each leg so they satisfy the "entries without source_id"
	// ledger invariant (previously these payout legs carried NULL source_id). The
	// source is the payout transaction; distinct source_types per leg keep the
	// owner and agency legs from colliding on the (tenant, source_type, source_id)
	// idempotency index (mirrors rent collection's owner_rent_collection /
	// agency_commission split, keyed there on the allocation id).
	if !t.TransactionID.IsEmpty() {
		leg0.WithSource("owner_period_payout", t.TransactionID)
		leg1.WithSource("agency_period_payout", t.TransactionID)
	}

	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveSalesCommission handles CategorySalesCommission.
//
// Accounting:
//
//	Leg 0 (debit)  — agency_cash              : buyer/agency pays
//	Leg 1 (credit) — agency_commission_revenue : commission income earned
func (p *LedgerProjector) deriveSalesCommission(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	// Phase 3: sales commission is revenue received in cash — cash IN (+X, cash
	// bucket) + commission revenue (+X, commission bucket), like a gift to the
	// agency. The former shape posted leg0 as a DEBIT on the same single agency
	// account, so it self-cancelled the credit (audit: net 0 — revenue lost). With
	// distinct buckets both legs are +X and the revenue is retained.
	cashBucket := financialDomain.AgencyBucketCash
	commissionBucket := financialDomain.AgencyBucketCommission

	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategorySalesCommission),
		fmt.Sprintf("Sales commission received (cash in) — %s", t.Description),
		t.Amount, zeroBalance, now)
	leg0.AgencyBucket = &cashBucket

	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategorySalesCommission),
		fmt.Sprintf("Commission revenue earned — %s", t.Description),
		t.Amount, zeroBalance, now)
	leg1.AgencyBucket = &commissionBucket

	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveOwnerAdvanceDisbursement handles CategoryOwnerAdvanceDisburse — an
// advance paid from TRUST cash. (Advances paid from the agency's own funds post
// no transaction at payout: trust cash does not move.)
//
// The owner's balance is not touched: the advance is a separate amount owed,
// recovered from later rent by explicit recovery postings. Trust cash moves into
// the owner_advances bucket, which holds what owners owe the trust.
//
//	Leg 0 (credit) — agency owner_advances : trust lends X to the owner (+X)
//	Leg 1 (debit)  — agency cash           : cash leaves trust (−X)
func (p *LedgerProjector) deriveOwnerAdvanceDisbursement(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategoryOwnerAdvanceDisburse),
		fmt.Sprintf("Advance lent to owner — %s", t.Description),
		t.Amount, zeroBalance, now)
	stampAgencyBucket(leg0, financialDomain.AgencyBucketOwnerAdvances)

	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryOwnerAdvanceDisburse),
		fmt.Sprintf("Agency cash outflow — advance to owner %s", t.Description),
		t.Amount, zeroBalance, now)
	stampAgencyBucket(leg1, financialDomain.AgencyBucketCash)

	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveRentCollection handles CategoryRentCollection.
//
// This is a 3-leg entry: the renter pays rent, the owner receives the net
// amount, and the agency earns its commission.
//
// Accounting:
//
//	Leg 0 (debit)  — renter_account           : renter's balance decreases by full amount
//	Leg 1 (credit) — owner_account             : owner receives gross minus commission
//	Leg 2 (credit) — agency_commission_revenue : agency earns commission portion
//
// Commission: uses CommissionAmount from the event when non-zero.
// When CommissionAmount.Amount == 0 (e.g. legacy / no commission) the owner
// receives the full payment amount and the agency commission leg is zero.
// deriveRentCollection produces the 4-leg shape that matches the pre-Alt-B
// LedgerService output (Gap D in alt-b-legacy-parity.md):
//
//	Leg 0 — renter charge:  full rent obligation (balance UP / arrears UP)
//	Leg 1 — renter payment: amount actually paid (balance DOWN)
//	Leg 2 — owner credit:   payment − commission (balance UP)
//	Leg 3 — agency credit:  commission portion (balance UP)
//
// Net effect on renter balance = chargeAmount − paymentAmount.
//   - Fully paid (charge == payment): 0
//   - Partial   (charge > payment):  +arrears
//   - Overpaid  (charge < payment):  −credit
//
// chargeAmount comes from Transaction.Metadata["rent_charge_amount"] when
// the upstream writer (the import) provides it. Falls back to t.Amount when
// missing — gives correct net for fully-paid rows but wrong arrears for
// partial/overpaid. The import path sets the metadata, so the fallback is
// only hit for non-import callers (manual posts, tests).
//
// Entry types use the legacy vocabulary (charge / payment / credit) per
// Gap E — keeps the projector output byte-comparable to the legacy ledger
// for the parity diff. Standardising on debit/credit is a separate future
// migration.
func (p *LedgerProjector) deriveRentCollection(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	paymentAmount := t.Amount
	commAmt := t.CommissionAmount
	if commAmt.Currency == "" {
		commAmt.Currency = t.Amount.Currency
	}

	// Net owner amount: paid minus commission. Owner is credited what's
	// actually been collected for them (not the obligation), legacy-equivalent.
	netOwnerAmt := domain.NewMoneyFromMinorUnits(
		paymentAmount.Amount-commAmt.Amount,
		paymentAmount.Currency,
	)

	// Resolve the charge amount. Metadata["rent_charge_amount"] is written
	// by the import as the total amount due (distinct from amount paid).
	// JSON unmarshaling makes numbers come through as float64.
	chargeAmount := paymentAmount
	if t.Metadata != nil {
		if v, ok := t.Metadata["rent_charge_amount"]; ok {
			if f, fok := v.(float64); fok {
				chargeAmount = domain.NewMoneyFromMinorUnits(int64(f), paymentAmount.Currency)
			}
		}
	}

	// Gap F: each leg gets its own pre-localised description from the import
	// (via Metadata["desc_*"]). Falls back to t.Description for callers that
	// don't pre-localise per leg — produces a uniform description for all 4
	// legs in that case (consistent with the transaction-level description
	// the caller already chose). Avoids the previous mixed-language output
	// where the projector prefixed an English label onto a French body.
	descCharge := metaStringOrFallback(t.Metadata, "desc_renter_charge", t.Description)
	descPayment := metaStringOrFallback(t.Metadata, "desc_renter_payment", t.Description)
	descOwner := metaStringOrFallback(t.Metadata, "desc_owner_credit", t.Description)
	descAgency := metaStringOrFallback(t.Metadata, "desc_agency_credit", t.Description)

	// rent_legs metadata controls which legs this projection emits:
	//   absent / "" / "full"   → all 4 legs (default). The renter charge
	//                             leg fires the full obligation. Used for the
	//                             FIRST installment of a (lease, due_date) and
	//                             for any single-payment-per-period flow.
	//   "payment_only"          → 3 legs (payment + owner credit + agency
	//                             commission). The renter charge leg is
	//                             suppressed because a prior installment for
	//                             this period already emitted it — without this
	//                             knob the renter would be charged once per
	//                             installment instead of once per period.
	rentLegs := metaStringOrFallback(t.Metadata, "rent_legs", "full")

	// Sign convention: legacy stores the renter payment leg with NEGATED
	// amount (LedgerService.PostPaymentToRenter passed req.Amount.Negate()
	// to NewLedgerEntry). A SUM(amount) over the ledger then collapses the
	// charge/payment pair to zero for fully-paid rows. Match that here so
	// downstream reports that aggregate by SUM stay comparable.
	legPayment := p.newEntry(t, 1, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypePayment,
		string(financialDomain.CategoryRentCollection),
		descPayment,
		paymentAmount.Negate(), zeroBalance, now)

	legOwner := p.newEntry(t, 2, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategoryRentCollection),
		descOwner,
		netOwnerAmt, zeroBalance, now)

	legAgency := p.newEntry(t, 3, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategoryRentCollection),
		descAgency,
		commAmt, zeroBalance, now)

	if rentLegs == "payment_only" {
		return []*financialDomain.LedgerEntry{legPayment, legOwner, legAgency}
	}

	legCharge := p.newEntry(t, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypeCharge,
		string(financialDomain.CategoryRentCollection),
		descCharge,
		chargeAmount, zeroBalance, now)

	return []*financialDomain.LedgerEntry{legCharge, legPayment, legOwner, legAgency}
}

// metaStringOrFallback reads a string value from a metadata map; returns the
// fallback when the key is missing, the value isn't a string, or the string
// is empty. JSON unmarshaling deserialises string values as string (not
// interface{} of another shape), so the type assertion is the common path.
func metaStringOrFallback(meta map[string]interface{}, key, fallback string) string {
	if meta == nil {
		return fallback
	}
	v, ok := meta[key]
	if !ok {
		return fallback
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return fallback
	}
	return s
}

// deriveOwnerAdvanceRecoupment handles CategoryOwnerAdvanceRecoup — rent
// collected for the owner recovers part of an advance.
//
// The owner's balance goes down by the recovered amount. Where the money goes
// depends on who funded the advance (metadata funding_source):
//
//	trust:        Leg 1 (debit)  — agency owner_advances : the trust receivable shrinks
//	agency_funds: Leg 1 (credit) — agency commission     : the agency is repaid out of trust
//
//	Leg 0 (debit) — owner_account : recovered from the owner's share
func (p *LedgerProjector) deriveOwnerAdvanceRecoupment(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryOwnerAdvanceRecoup),
		fmt.Sprintf("Advance recovered from rent — %s", t.Description),
		t.Amount, zeroBalance, now)

	var leg1 *financialDomain.LedgerEntry
	if src, _ := t.Metadata["funding_source"].(string); src == string(financialDomain.FundingAgencyFunds) {
		leg1 = p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryOwnerAdvanceRecoup),
			fmt.Sprintf("Agency repaid for advance — %s", t.Description),
			t.Amount, zeroBalance, now)
		stampAgencyBucket(leg1, financialDomain.AgencyBucketCommission)
	} else {
		leg1 = p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryOwnerAdvanceRecoup),
			fmt.Sprintf("Advance repaid to trust — %s", t.Description),
			t.Amount, zeroBalance, now)
		stampAgencyBucket(leg1, financialDomain.AgencyBucketOwnerAdvances)
	}
	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveAgencyFee handles CategoryAgencyFee: an agency fee charged to the owner
// (t.ClientID) outside rent collection, such as the yearly tax management fee.
//
// Accounting:
//
//	Leg 0 (debit)  — owner_account             : the owner's balance goes down
//	Leg 1 (credit) — agency commission bucket  : the agency's fee revenue goes up
//
// No cash moves: the fee is kept back from the owner's next payout.
func (p *LedgerProjector) deriveAgencyFee(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)
	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryAgencyFee),
		fmt.Sprintf("Agency fee charged to the owner — %s", t.Description),
		t.Amount, zeroBalance, now)
	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategoryAgencyFee),
		fmt.Sprintf("Agency fee earned — %s", t.Description),
		t.Amount, zeroBalance, now)
	stampAgencyBucket(leg1, financialDomain.AgencyBucketCommission)
	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveAgencyCommission handles CategoryAgencyCommissionEarned.
//
// Triggered when the agency earns commission revenue (e.g. PostIncome in
// AgencyAccountService). If the transaction carries explicit DebitAccount /
// CreditAccount hints (set by the writer), the entry descriptions reflect those;
// otherwise the projector uses the standard agency-cash / agency-commission-revenue
// account type pair.
//
// Accounting:
//
//	Leg 0 (debit)  — agency_cash               : commission received into cash
//	Leg 1 (credit) — agency_commission_revenue : commission income earned
func (p *LedgerProjector) deriveAgencyCommission(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	debitDesc := fmt.Sprintf("Agency commission received — %s", t.Description)
	creditDesc := fmt.Sprintf("Agency commission revenue earned — %s", t.Description)
	if t.DebitAccount != "" {
		debitDesc = fmt.Sprintf("Commission debit (%s) — %s", t.DebitAccount, t.Description)
	}
	if t.CreditAccount != "" {
		creditDesc = fmt.Sprintf("Commission credit (%s) — %s", t.CreditAccount, t.Description)
	}

	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryAgencyCommissionEarned),
		debitDesc,
		t.Amount, zeroBalance, now)

	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategoryAgencyCommissionEarned),
		creditDesc,
		t.Amount, zeroBalance, now)

	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveVendorPayment handles CategoryVendorPayment.
//
// Three SourceType sub-shapes plus bearer-aware accrual routing:
//
//   - "expense_payment":
//     Leg 0 (debit)  — vendor_account  : reduces what we owe the vendor
//     Leg 1 (credit) — agency_cash     : cash goes out to vendor
//
//   - "expense_void":
//     Leg 0 (debit)  — vendor_account  : reverses the accrual credit
//     Leg 1 (credit) — expense_account : reverses the accrual debit
//
//   - "expense_accrual" (or unrecognised): bearer-aware accrual routing
//     controlled by t.BearerType + t.HasVendor (Wave 6 P4.14-P4.16):
//
//     bearer=owner + has_vendor:    owner debit   + vendor credit   (2 legs)
//     bearer=owner + no_vendor:     owner debit   + agency debit    (2 legs)
//     bearer=agency + has_vendor:   agency debit  + vendor credit   (2 legs)
//     bearer=agency + no_vendor:    agency debit  only              (1 leg)
//     bearer=renter + has_vendor:   renter charge + vendor credit   (2 legs)
//     bearer=renter + no_vendor:    renter charge + owner credit    (2 legs)
//     bearer="" (legacy/agency_expense): agency debit + vendor credit (2 legs, prior behaviour)
func (p *LedgerProjector) deriveVendorPayment(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	return p.inferVendorPaymentLegs(t)
}

// inferVendorPaymentLegs selects the correct leg shape for vendor_payment based on
// SourceType.  Extracted into its own method so tests can call it directly if needed.
func (p *LedgerProjector) inferVendorPaymentLegs(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	switch t.SourceType {
	case "expense_payment":
		// Cash leaves the agency and reduces the vendor liability.
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Vendor payment — reduces vendor liability — %s", t.Description),
			t.Amount, zeroBalance, now)

		// Phase 3: cash OUT → DEBIT (balanceDelta −X), stamped the CASH bucket. Was
		// a credit (+X) on the P&L account — the "vendor_payment −108M on the P&L"
		// audit bug. A vendor payment is pure trust cash-out, never a P&L movement
		// (commission moved at accrual).
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Agency cash outflow — vendor payment — %s", t.Description),
			t.Amount, zeroBalance, now)

		legs := []*financialDomain.LedgerEntry{leg0, leg1}
		stampVendorAgencyBucket(legs, financialDomain.AgencyBucketCash)
		return legs

	case "expense_void":
		// Reverses an accrual using bearer-aware mirror logic.
		// BearerType + HasVendor are stamped by postExpenseVoidAltB to match the
		// original accrual's shape; the resulting void legs are exact negations of
		// the accrual legs, preserving the SUM=0 invariant.
		legs := p.inferExpenseVoidLegs(t, zeroBalance, now)
		stampExpenseAccrualAgencyBucket(t, legs)
		return legs

	default:
		// "expense_accrual" or any unrecognised source type.
		// When BearerType is set (Wave 6 Alt-B path) we route by bearer + vendor
		// presence to replicate exactly what PostExpenseAccrual's legacy path writes.
		// When BearerType is empty (prior usage e.g. agency_expense from P4.13) we
		// fall back to the original 2-leg agency-debit / vendor-credit shape.
		legs := p.inferExpenseAccrualLegs(t, zeroBalance, now)
		stampExpenseAccrualAgencyBucket(t, legs)
		return legs
	}
}

// stampExpenseAccrualAgencyBucket buckets the agency leg of an expense accrual (or its
// void). An expense the agency bears is opex → commission bucket. An owner-borne expense
// with no tracked vendor is not agency opex: its agency leg only stands in for the payee
// until the payment, and the payment moves the cash bucket. That leg stays unbucketed so
// it touches neither commission nor cash.
func stampExpenseAccrualAgencyBucket(t financialDomain.TransactionCreatedEvent, legs []*financialDomain.LedgerEntry) {
	if t.BearerType == "owner" && !t.HasVendor {
		return
	}
	stampVendorAgencyBucket(legs, financialDomain.AgencyBucketCommission)
}

// stampVendorAgencyBucket stamps the given bucket on every agency leg in the
// slice (Phase 3). The vendor_payment categories are not yet resolved by
// resolveAccountIDs (they'd need per-bearer owner/vendor/renter account ids), so
// the bucket is stamped here in the derive — the per-bucket agency projection
// (AgencyBucketBalanceReader) sums by agency_bucket independent of account_id, so
// the agency cash/commission balances read correctly even while the owner/vendor/
// renter legs remain unresolved.
func stampVendorAgencyBucket(legs []*financialDomain.LedgerEntry, bucket financialDomain.AgencyBucket) {
	for _, leg := range legs {
		if leg.AccountType == financialDomain.AccountTypeAgency {
			b := bucket
			leg.AgencyBucket = &b
		}
	}
}

// inferExpenseAccrualLegs derives ledger legs for the expense_accrual sub-case of
// vendor_payment.  It reads BearerType and HasVendor from the event to select the
// same leg shape that PostExpenseAccrual's legacy path produces.
//
// Legacy shape matrix (from LedgerService.PostExpenseAccrual, lines 1433-1956):
//
//	bearer=owner  + has_vendor : [owner debit, vendor credit]
//	bearer=owner  + no_vendor  : [owner debit, agency debit]
//	bearer=agency + has_vendor : [agency debit, vendor credit]
//	bearer=agency + no_vendor  : [agency debit]               (single-leg)
//	bearer=renter + has_vendor : [renter charge, vendor credit]
//	bearer=renter + no_vendor  : [renter charge, owner credit]
//	bearer="" (legacy)         : [agency debit, vendor credit] (P4.13 fallback)
func (p *LedgerProjector) inferExpenseAccrualLegs(
	t financialDomain.TransactionCreatedEvent,
	zeroBalance domain.Money,
	now time.Time,
) []*financialDomain.LedgerEntry {
	switch t.BearerType {
	case "owner":
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense accrual — owner bears — %s", t.Description),
			t.Amount, zeroBalance, now)
		if t.HasVendor {
			// Leg 1: vendor credit — agency now owes vendor.
			leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeCredit,
				string(financialDomain.CategoryVendorPayment),
				fmt.Sprintf("Vendor liability accrual — owner-bearer expense — %s", t.Description),
				t.Amount, zeroBalance, now)
			return []*financialDomain.LedgerEntry{leg0, leg1}
		}
		// No tracked vendor: the agency pays the payee directly (cash leaves at payment).
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Owner expense — no tracked vendor, paid by the agency — %s", t.Description),
			t.Amount, zeroBalance, now)
		return []*financialDomain.LedgerEntry{leg0, leg1}

	case "agency":
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense accrual — agency bears — %s", t.Description),
			t.Amount, zeroBalance, now)
		if t.HasVendor {
			// Leg 1: vendor credit — agency now owes vendor.
			leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeCredit,
				string(financialDomain.CategoryVendorPayment),
				fmt.Sprintf("Vendor liability accrual — agency-bearer expense — %s", t.Description),
				t.Amount, zeroBalance, now)
			return []*financialDomain.LedgerEntry{leg0, leg1}
		}
		// No tracked vendor: single-leg agency debit (Phase 11 reconciles vs cash).
		return []*financialDomain.LedgerEntry{leg0}

	case "renter":
		// Renter charge (positive, debt grows).
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypeCharge,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense accrual — renter bears — %s", t.Description),
			t.Amount, zeroBalance, now)
		if t.HasVendor {
			// Move-out recoup (deposit-application-final-settlement-statement.md):
			// the agency fronts a third-party vendor (utility / repair) and recoups
			// the cost from the renter. Leg 1: vendor credit — agency now owes the
			// vendor. The owner is NOT involved; the agency's cash leaves at payment.
			leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeCredit,
				string(financialDomain.CategoryVendorPayment),
				fmt.Sprintf("Vendor liability accrual — renter-bearer expense — %s", t.Description),
				t.Amount, zeroBalance, now)
			return []*financialDomain.LedgerEntry{leg0, leg1}
		}
		// No tracked vendor: renter reimburses the owner (pass-through shape).
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Owner credit — renter-bearer expense — %s", t.Description),
			t.Amount, zeroBalance, now)
		return []*financialDomain.LedgerEntry{leg0, leg1}

	default:
		// BearerType="" — legacy / P4.13 AgencyAccountService.PostExpense path.
		// Original behaviour: agency debit + vendor credit.
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense accrual — %s", t.Description),
			t.Amount, zeroBalance, now)
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Vendor liability accrual — %s", t.Description),
			t.Amount, zeroBalance, now)
		return []*financialDomain.LedgerEntry{leg0, leg1}
	}
}

// inferExpenseVoidLegs derives the mirror (reversal) legs for the expense_void sub-case.
// The void must produce legs that are exact negations of the original accrual legs so
// that the combined SUM across accrual + void = 0 for each account.
//
// BearerType + HasVendor hints are carried from postExpenseVoidAltB, which reads them
// from the original accrual transaction's metadata.
//
// Void leg matrix (mirrors of inferExpenseAccrualLegs):
//
//	bearer=owner  + has_vendor : [owner credit, vendor debit]      (2 legs)
//	bearer=owner  + no_vendor  : [owner credit, agency credit]     (2 legs)
//	bearer=agency + has_vendor : [agency credit, vendor debit]     (2 legs)
//	bearer=agency + no_vendor  : [agency credit]                   (1 leg)
//	bearer=renter + has_vendor : [renter payment, vendor debit]    (2 legs)
//	bearer=renter + no_vendor  : [renter payment, owner debit]     (2 legs)
//	bearer="" (legacy)         : [vendor debit, agency credit]     (2 legs, original behaviour)
func (p *LedgerProjector) inferExpenseVoidLegs(
	t financialDomain.TransactionCreatedEvent,
	zeroBalance domain.Money,
	now time.Time,
) []*financialDomain.LedgerEntry {
	switch t.BearerType {
	case "owner":
		// Reverses: owner debit → owner credit.
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense void — reverses owner debit — %s", t.Description),
			t.Amount, zeroBalance, now)
		if t.HasVendor {
			// Reverses: vendor credit → vendor debit.
			leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryVendorPayment),
				fmt.Sprintf("Expense void — reverses vendor liability — %s", t.Description),
				t.Amount, zeroBalance, now)
			return []*financialDomain.LedgerEntry{leg0, leg1}
		}
		// No vendor: reverses agency debit → agency credit.
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense void — reverses agency absorption — %s", t.Description),
			t.Amount, zeroBalance, now)
		return []*financialDomain.LedgerEntry{leg0, leg1}

	case "agency":
		// Reverses: agency debit → agency credit.
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense void — reverses agency expense accrual — %s", t.Description),
			t.Amount, zeroBalance, now)
		if t.HasVendor {
			// Reverses: vendor credit → vendor debit.
			leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryVendorPayment),
				fmt.Sprintf("Expense void — reverses vendor liability — %s", t.Description),
				t.Amount, zeroBalance, now)
			return []*financialDomain.LedgerEntry{leg0, leg1}
		}
		// No vendor: single-leg agency credit only.
		return []*financialDomain.LedgerEntry{leg0}

	case "renter":
		// Reverses: renter charge → renter payment.
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypePayment,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense void — reverses renter charge — %s", t.Description),
			t.Amount, zeroBalance, now)
		if t.HasVendor {
			// Reverses the move-out recoup accrual: vendor credit → vendor debit.
			leg1 := p.newEntry(t, 1, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryVendorPayment),
				fmt.Sprintf("Expense void — reverses vendor liability — %s", t.Description),
				t.Amount, zeroBalance, now)
			return []*financialDomain.LedgerEntry{leg0, leg1}
		}
		// No vendor: reverses owner credit → owner debit.
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense void — reverses owner credit — %s", t.Description),
			t.Amount, zeroBalance, now)
		return []*financialDomain.LedgerEntry{leg0, leg1}

	default:
		// BearerType="" — legacy behaviour: vendor debit + agency credit.
		leg0 := p.newEntry(t, 0, financialDomain.AccountTypeVendor, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Vendor expense void — reverses vendor liability — %s", t.Description),
			t.Amount, zeroBalance, now)
		leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryVendorPayment),
			fmt.Sprintf("Expense void — reverses expense accrual — %s", t.Description),
			t.Amount, zeroBalance, now)
		return []*financialDomain.LedgerEntry{leg0, leg1}
	}
}

// deriveRenterRefund handles CategoryRenterRefund.
//
// The agency returns money to the renter (e.g. overpayment, security deposit
// refund after settlement).
//
// Accounting:
//
//	Leg 0 (debit)  — renter_account : reduces what we held for the renter
//	Leg 1 (credit) — agency_cash    : cash going out to renter
func (p *LedgerProjector) deriveRenterRefund(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	// Renter leg: a genuine refund returns a standing renter credit, so the renter
	// AR moves toward zero → debit (+X). (Overpayments are NOT refunded — they
	// carry as a credit to the next invoice; see the plan's S2c.) Already correct.
	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryRenterRefund),
		fmt.Sprintf("Renter refund — consumes renter credit — %s", t.Description),
		t.Amount, zeroBalance, now)

	// Phase 3: cash OUT → DEBIT (balanceDelta −X), stamped the CASH bucket. Was a
	// credit (+X) on the P&L account — the "renter_refund +100k wrong sign" audit
	// row. A refund is pure trust cash-out, never a P&L movement.
	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryRenterRefund),
		fmt.Sprintf("Agency cash outflow — renter refund — %s", t.Description),
		t.Amount, zeroBalance, now)
	cashBucket := financialDomain.AgencyBucketCash
	leg1.AgencyBucket = &cashBucket

	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveManualAdjustment handles CategoryManualAdjustment.
//
// General-purpose admin-driven ledger correction. The operator picked the
// DebitAccount and CreditAccount explicitly via the admin tool, so the
// projector must use them verbatim without applying any default shape.
//
// If either field is missing, the transaction is a misuse of this category —
// the projector logs a Warn and returns nil (no entries, no DLQ — operator
// error, not a system fault).
//
// Accounting:
//
//	Leg 0 (debit)  — t.DebitAccount  (REQUIRED)
//	Leg 1 (credit) — t.CreditAccount (REQUIRED)
//
// deriveRenterCharge projects the renter accounts-receivable CHARGE leg
// (invoice-first) to a SINGLE renter debit entry (#1168). Owner/agency legs are
// posted separately (postOwnerAgencyLegsForAllocation) and the renter balance is
// owned by PostChargeToRenter, so this emits ONLY the audit-trail entry and must
// not re-derive the owner/agency split. The renter account id is stamped by
// resolveRenterLegAccounts (from t.ClientID); balance updates are skipped.
func (p *LedgerProjector) deriveRenterCharge(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)
	leg := p.newEntry(t, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypeCharge,
		string(financialDomain.CategoryRenterCharge), t.Description, t.Amount, zeroBalance, now)
	// Stamp the invoice linkage from the transaction (source_type="invoice",
	// source_id=invoice.id) onto the leg — previously the renter charge leg carried
	// NO source, so the invoice reference was lost (the row couldn't be grouped per
	// invoice in the ledger view, and ExistsBySource idempotency never matched).
	stampRenterLegSource(leg, t)
	return []*financialDomain.LedgerEntry{leg}
}

// deriveRenterPayment projects the renter accounts-receivable PAYMENT leg
// (settlement allocation) to a SINGLE renter payment (credit) entry (#1168).
// Same contract as deriveRenterCharge: audit-trail only; balance owned by
// PostPaymentToRenter.
func (p *LedgerProjector) deriveRenterPayment(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)
	leg := p.newEntry(t, 0, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypePayment,
		string(financialDomain.CategoryRenterPayment), t.Description, t.Amount, zeroBalance, now)
	// Stamp the settlement linkage from the transaction (source_type=
	// "payment_allocation", source_id=allocation.id) — the allocation maps to its
	// invoice via financial.payment_allocations, so with the charge leg's invoice
	// source this closes the per-invoice chain. Also restores ExistsBySource dedup.
	stampRenterLegSource(leg, t)
	return []*financialDomain.LedgerEntry{leg}
}

// stampRenterLegSource copies the transaction's source (type + id) onto a renter
// leg when present. Renter charge/payment legs are projector audit entries that
// previously carried no source; without it the invoice/allocation reference is
// lost and the per-(source_type, source_id) idempotency guard never matches.
func stampRenterLegSource(leg *financialDomain.LedgerEntry, t financialDomain.TransactionCreatedEvent) {
	if t.SourceType != "" && t.SourceID != nil && !t.SourceID.IsEmpty() {
		leg.WithSource(t.SourceType, *t.SourceID)
	}
}

func (p *LedgerProjector) deriveManualAdjustment(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	if t.DebitAccount == "" || t.CreditAccount == "" {
		p.logger.Warn("LedgerProjector: manual_adjustment transaction missing DebitAccount or CreditAccount — skipping (operator error, not DLQ-worthy)",
			domain.Field{Key: "transaction_id", Value: t.TransactionID.String()},
			domain.Field{Key: "debit_account", Value: t.DebitAccount},
			domain.Field{Key: "credit_account", Value: t.CreditAccount},
		)
		return nil
	}

	now := eventOccurredAtOrNow(t)
	zeroBalance := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)

	// Map the account name string to an AccountType for storage.
	// Use the provided account string as both the AccountType and category label
	// so the ledger row reflects the operator's intent exactly.
	debitAccType := accountTypeFromString(t.DebitAccount)
	creditAccType := accountTypeFromString(t.CreditAccount)

	leg0 := p.newEntry(t, 0, debitAccType, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryManualAdjustment),
		fmt.Sprintf("Manual adjustment debit (%s) — %s", t.DebitAccount, t.Description),
		t.Amount, zeroBalance, now)

	leg1 := p.newEntry(t, 1, creditAccType, financialDomain.LedgerEntryTypeCredit,
		string(financialDomain.CategoryManualAdjustment),
		fmt.Sprintf("Manual adjustment credit (%s) — %s", t.CreditAccount, t.Description),
		t.Amount, zeroBalance, now)

	return []*financialDomain.LedgerEntry{leg0, leg1}
}

// deriveDepositApplication handles CategoryDepositApplication — the move-out
// application of a held security deposit against the renter's outstanding AR
// (deposit-application-final-settlement-statement.md §"Generic platform model",
// Increment 2). Custody does NOT branch the ledger application: the deposit is
// always deducted from the total due (default = trust-held deposit_liability).
//
// Inputs (the service, processSettlementAltB, is the authority that computes them):
//   - t.Amount                       = D, the deposit held (always > 0 here — the
//     transaction amount; the applied amount A is read from metadata so the A==0
//     full-refund case can still post a valid >0-amount transaction).
//   - t.Metadata["applied_amount"]   = A = min(D, AR), the deposit applied to AR.
//   - t.Metadata["arrears_settled"]  = R_settled = min(A, arrears), the arrears
//     portion settled by the deposit (owner/commission recognised on this only).
//   - t.CommissionAmount             = commission on the arrears portion (may be 0).
//   - t.Metadata["refund_amount"]    = refund = max(0, D − AR), cash returned.
//
// Legs (balanceDelta semantics — how each leg moves its account balance):
//
//	renter payment −A                  (AR down by A)                  [A>0]
//	agency deposit_liability −A         (release held deposit)          [A>0]
//	owner +(R_settled − commission)     (owner payable up by the net)   [R_settled>0]
//	agency commission +commission       (commission earned on arrears)  [commission>0]
//	agency deposit_liability −refund    (release the refunded portion)  [refund>0]
//	agency agency_cash −refund          (cash returned to the renter)   [refund>0]
//
// The non-arrears part of A (restoration) gets NO owner/commission leg — it was
// already recognised at its own accrual/payment (Increment 1); here it is covered
// by the renter-payment + deposit_liability legs. Residual (AR > D): nothing
// extra — the renter AR is left at AR − A by the renter-payment leg.
//
// Projector-authoritative: resolveDepositApplicationAccounts returns true so the
// projector persists the renter/owner/agency balances for this category.
func (p *LedgerProjector) deriveDepositApplication(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	currency := t.Amount.Currency
	zeroBalance := domain.NewMoneyFromMinorUnits(0, currency)

	appliedMinor := metaMinorUnits(t.Metadata, "applied_amount")
	arrearsMinor := metaMinorUnits(t.Metadata, "arrears_settled")
	refundMinor := metaMinorUnits(t.Metadata, "refund_amount")

	commMinor := t.CommissionAmount.Amount
	// Owner net = arrears settled − commission on it. Commission is only
	// meaningful when there is an arrears portion; guard against a stray
	// commission value with no arrears.
	if arrearsMinor <= 0 {
		commMinor = 0
	}
	netOwnerMinor := arrearsMinor - commMinor

	depositBucket := financialDomain.AgencyBucketDepositLiability
	commissionBucket := financialDomain.AgencyBucketCommission
	cashBucket := financialDomain.AgencyBucketCash
	// An owner-held deposit was never in the agency's deposit bucket: the owner
	// gives it back (owner debit) wherever an agency-held one is released.
	ownerHeld, _ := t.Metadata["deposit_custody"].(string)
	releaseFromOwner := ownerHeld == "held_by_owner"

	entries := make([]*financialDomain.LedgerEntry, 0, 6)
	var leg int16

	// renter payment −A + deposit_liability −A (applied portion).
	if appliedMinor > 0 {
		applied := domain.NewMoneyFromMinorUnits(appliedMinor, currency)
		legPayment := p.newEntry(t, leg, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypePayment,
			string(financialDomain.CategoryDepositApplication),
			fmt.Sprintf("Deposit applied to renter balance — %s", t.Description),
			applied.Negate(), zeroBalance, now)
		entries = append(entries, legPayment)
		leg++

		if releaseFromOwner {
			legOwnerReturn := p.newEntry(t, leg, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryDepositApplication),
				fmt.Sprintf("Deposit held by the owner applied to the renter balance — %s", t.Description),
				applied, zeroBalance, now)
			entries = append(entries, legOwnerReturn)
		} else {
			legRelease := p.newEntry(t, leg, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryDepositApplication),
				fmt.Sprintf("Deposit liability released — deposit applied — %s", t.Description),
				applied, zeroBalance, now)
			legRelease.AgencyBucket = &depositBucket
			entries = append(entries, legRelease)
		}
		leg++
	}

	// Arrears recognition: owner net + agency commission (arrears portion only).
	if arrearsMinor > 0 {
		legOwner := p.newEntry(t, leg, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryDepositApplication),
			fmt.Sprintf("Owner credit — arrears settled from deposit — %s", t.Description),
			domain.NewMoneyFromMinorUnits(netOwnerMinor, currency), zeroBalance, now)
		entries = append(entries, legOwner)
		leg++

		if commMinor > 0 {
			legComm := p.newEntry(t, leg, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
				string(financialDomain.CategoryDepositApplication),
				fmt.Sprintf("Agency commission — arrears settled from deposit — %s", t.Description),
				domain.NewMoneyFromMinorUnits(commMinor, currency), zeroBalance, now)
			legComm.AgencyBucket = &commissionBucket
			entries = append(entries, legComm)
			leg++
		}
	}

	// Net refund (D > AR): release the remaining deposit + return the cash.
	if refundMinor > 0 {
		refund := domain.NewMoneyFromMinorUnits(refundMinor, currency)
		if releaseFromOwner {
			legOwnerRefund := p.newEntry(t, leg, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryDepositApplication),
				fmt.Sprintf("Deposit refund to renter paid from the owner's funds — %s", t.Description),
				refund, zeroBalance, now)
			entries = append(entries, legOwnerRefund)
		} else {
			legRefundRelease := p.newEntry(t, leg, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
				string(financialDomain.CategoryDepositApplication),
				fmt.Sprintf("Deposit liability released — refund to renter — %s", t.Description),
				refund, zeroBalance, now)
			legRefundRelease.AgencyBucket = &depositBucket
			entries = append(entries, legRefundRelease)
		}
		leg++

		legCash := p.newEntry(t, leg, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
			string(financialDomain.CategoryDepositApplication),
			fmt.Sprintf("Agency cash outflow — deposit refund to renter — %s", t.Description),
			refund, zeroBalance, now)
		legCash.AgencyBucket = &cashBucket
		entries = append(entries, legCash)
		leg++
	}

	return entries
}

// deriveCreditApplication handles CategoryCreditApplication — applying a renter's
// standing credit (a prior overpayment carried forward, or a legacy KCRA credit)
// against an open invoice (renter-credit-lifecycle.md). It is the exact
// deposit-application pattern with the renter_credit bucket in place of
// deposit_liability, and NO refund/cash path (cash was received when the credit
// was created; applying it moves no cash).
//
// Inputs (the caller — the apply-at-issue / apply-at-settlement wiring, or the
// legacy-import processor — is the authority that computes them):
//   - t.Amount           = A, the credit applied to the invoice (always > 0).
//   - t.CommissionAmount  = commission on the commissionable portion of A (may be
//     0 when the credit is applied to a non-commissionable line, e.g. a fee).
//
// Legs (balanceDelta semantics — how each leg moves its account balance):
//
//	renter payment −A                   (renter AR down by A)
//	agency renter_credit −A             (release the held credit)
//	owner +(A − commission)             (owner payable up by the net recognised)
//	agency commission +commission       (commission earned on the applied amount)
//
// Identity: Δcash 0 == owner (A−comm) + commission comm − renter_credit A = 0 ✓.
//
// Projector-authoritative: resolveAccountIDs routes this category to
// resolveDepositApplicationAccounts (identical leg shape), which returns true so
// the projector persists the renter/owner/agency balances.
func (p *LedgerProjector) deriveCreditApplication(t financialDomain.TransactionCreatedEvent) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	currency := t.Amount.Currency
	zeroBalance := domain.NewMoneyFromMinorUnits(0, currency)

	appliedMinor := t.Amount.Amount
	if appliedMinor <= 0 {
		return nil
	}
	commMinor := t.CommissionAmount.Amount
	if commMinor < 0 {
		commMinor = 0
	}
	if commMinor > appliedMinor {
		commMinor = appliedMinor
	}
	netOwnerMinor := appliedMinor - commMinor

	creditBucket := financialDomain.AgencyBucketRenterCredit
	commissionBucket := financialDomain.AgencyBucketCommission

	entries := make([]*financialDomain.LedgerEntry, 0, 4)
	var leg int16

	applied := domain.NewMoneyFromMinorUnits(appliedMinor, currency)

	// renter payment −A: the invoice's A is settled from the held credit.
	legPayment := p.newEntry(t, leg, financialDomain.AccountTypeRenter, financialDomain.LedgerEntryTypePayment,
		string(financialDomain.CategoryCreditApplication),
		fmt.Sprintf("Credit applied to renter balance — %s", t.Description),
		applied.Negate(), zeroBalance, now)
	entries = append(entries, legPayment)
	leg++

	// agency renter_credit −A: release the standing credit liability.
	legRelease := p.newEntry(t, leg, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeDebit,
		string(financialDomain.CategoryCreditApplication),
		fmt.Sprintf("Renter credit released — credit applied — %s", t.Description),
		applied, zeroBalance, now)
	legRelease.AgencyBucket = &creditBucket
	entries = append(entries, legRelease)
	leg++

	// owner +(A − commission): owner payable recognised on the applied amount.
	if netOwnerMinor > 0 {
		legOwner := p.newEntry(t, leg, financialDomain.AccountTypeOwner, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryCreditApplication),
			fmt.Sprintf("Owner credit — invoice settled from renter credit — %s", t.Description),
			domain.NewMoneyFromMinorUnits(netOwnerMinor, currency), zeroBalance, now)
		entries = append(entries, legOwner)
		leg++
	}

	// agency commission +commission: commission earned on the applied amount.
	if commMinor > 0 {
		legComm := p.newEntry(t, leg, financialDomain.AccountTypeAgency, financialDomain.LedgerEntryTypeCredit,
			string(financialDomain.CategoryCreditApplication),
			fmt.Sprintf("Agency commission — invoice settled from renter credit — %s", t.Description),
			domain.NewMoneyFromMinorUnits(commMinor, currency), zeroBalance, now)
		legComm.AgencyBucket = &commissionBucket
		entries = append(entries, legComm)
		leg++
	}

	return entries
}

// metaMinorUnits reads a numeric metadata value (JSON numbers deserialise as
// float64) and returns it as int64 minor units. Returns 0 when the key is
// missing or not numeric — the derive treats a zero value as "no such leg".
func metaMinorUnits(meta map[string]interface{}, key string) int64 {
	if meta == nil {
		return 0
	}
	v, ok := meta[key]
	if !ok {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case int:
		return int64(n)
	default:
		return 0
	}
}

// deriveReviewTransfer handles CategoryReviewHold and CategoryReviewRelease.
// A held line was paid but can't be placed yet: trust cash moves into the
// under_review bucket, charged to no one. Its release moves it back once the
// line is decided; the decided record then posts through its own path.
//
//	hold:    Leg 0 credit agency under_review (+X), Leg 1 debit agency cash (−X)
//	release: Leg 0 debit agency under_review (−X), Leg 1 credit agency cash (+X)
func (p *LedgerProjector) deriveReviewTransfer(t financialDomain.TransactionCreatedEvent, hold bool) []*financialDomain.LedgerEntry {
	now := eventOccurredAtOrNow(t)
	zero := domain.NewMoneyFromMinorUnits(0, t.Amount.Currency)
	reviewType, cashType := financialDomain.LedgerEntryTypeCredit, financialDomain.LedgerEntryTypeDebit
	if !hold {
		reviewType, cashType = financialDomain.LedgerEntryTypeDebit, financialDomain.LedgerEntryTypeCredit
	}
	leg0 := p.newEntry(t, 0, financialDomain.AccountTypeAgency, reviewType, string(t.Category),
		t.Description, t.Amount, zero, now)
	stampAgencyBucket(leg0, financialDomain.AgencyBucketUnderReview)
	leg1 := p.newEntry(t, 1, financialDomain.AccountTypeAgency, cashType, string(t.Category),
		t.Description, t.Amount, zero, now)
	stampAgencyBucket(leg1, financialDomain.AgencyBucketCash)
	return []*financialDomain.LedgerEntry{leg0, leg1}
}
