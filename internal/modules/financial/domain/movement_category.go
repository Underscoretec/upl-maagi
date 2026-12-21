package domain

// FinancialMovementCategory classifies the kind of financial movement a
// Transaction represents. The LedgerProjector (P3) uses this value to derive
// the correct debit/credit pair from a single transaction record.
//
// Comparison is case-sensitive — domain values are lowercase_snake_case.
// New categories MUST be added here and to ValidFinancialMovementCategories.
type FinancialMovementCategory string

const (
	// CategoryRentCollection is a rent payment received from a renter.
	CategoryRentCollection FinancialMovementCategory = "rent_collection"

	// CategoryOwnerPeriodPayout is the monthly payout disbursed to a property owner.
	CategoryOwnerPeriodPayout FinancialMovementCategory = "owner_period_payout"

	// CategoryOwnerAdvanceDisburse is an advance payment disbursed to an owner
	// against future rental revenue.
	CategoryOwnerAdvanceDisburse FinancialMovementCategory = "owner_advance_disbursement"

	// CategoryOwnerAdvanceRecoup is the recoupment of a previously disbursed owner
	// advance from subsequent rental proceeds.
	CategoryOwnerAdvanceRecoup FinancialMovementCategory = "owner_advance_recoupment"

	// CategoryAgencyCommissionEarned is the agency commission earned on a transaction.
	CategoryAgencyCommissionEarned FinancialMovementCategory = "agency_commission_earned"

	// CategoryVendorPayment is a payment made to a vendor (e.g. maintenance contractor).
	CategoryVendorPayment FinancialMovementCategory = "vendor_payment"

	// CategorySalesCommission is the commission earned on a property sale.
	CategorySalesCommission FinancialMovementCategory = "sales_commission"

	// CategoryRenterRefund is a refund returned to a renter (e.g. overpayment or
	// deposit return).
	CategoryRenterRefund FinancialMovementCategory = "renter_refund"

	// CategoryRenterCharge is the renter accounts-receivable CHARGE leg posted on
	// invoice issue (invoice-first path). It projects to a SINGLE renter debit
	// entry — the owner/agency split is posted separately on settlement, so this
	// must NOT re-derive it. The renter balance is maintained by the caller
	// (PostChargeToRenter), not the projector.
	CategoryRenterCharge FinancialMovementCategory = "renter_charge"

	// CategoryRenterPayment is the renter accounts-receivable PAYMENT leg posted
	// on settlement allocation. Projects to a SINGLE renter payment (credit)
	// entry; balance is maintained by the caller (PostPaymentToRenter).
	CategoryRenterPayment FinancialMovementCategory = "renter_payment"

	// CategoryManualAdjustment is a manually entered correction or one-off adjustment.
	CategoryManualAdjustment FinancialMovementCategory = "manual_adjustment"

	// CategoryDepositApplication is the move-out application of a held security
	// deposit against the renter's outstanding AR at lease settlement
	// (deposit-application-final-settlement-statement.md, Increment 2). It applies
	// the deposit A = min(D, AR) as `renter payment −A` + agency `deposit_liability
	// −A`, recognises owner + commission on the settled arrears portion, and either
	// returns the net as cash (`agency_cash −(D−AR)`) or leaves the residual as a
	// standing renter AR. Projector-authoritative: the projector resolves and
	// persists the renter/owner/agency balances for this category.
	CategoryDepositApplication FinancialMovementCategory = "deposit_application"

	// CategoryCreditApplication is the application of a renter's standing credit
	// (a prior overpayment carried forward, or a legacy credit imported from KCRA)
	// against an open invoice (renter-credit-lifecycle.md). It mirrors
	// CategoryDepositApplication with the renter_credit bucket in place of
	// deposit_liability: it posts the applied amount A as `renter payment −A` +
	// agency `renter_credit −A`, and recognises owner + commission on the
	// commissionable portion of A. There is NO cash leg — the cash was received
	// when the credit was created. Projector-authoritative: the projector resolves
	// and persists the renter/owner/agency balances for this category.
	CategoryCreditApplication FinancialMovementCategory = "credit_application"

	// CategoryReviewHold records a line that was paid but can't be placed yet:
	// trust cash moves into the agency's under_review bucket, charged to no one.
	CategoryReviewHold FinancialMovementCategory = "review_hold"

	// CategoryReviewRelease reverses a review hold once the line is decided; the
	// decided record (owner cost, agency cost, advance) posts through its own path.
	CategoryReviewRelease FinancialMovementCategory = "review_release"

	// CategoryAgencyFee is an agency fee charged to an owner outside rent
	// collection (e.g. the yearly tax management fee): the owner's balance goes
	// down, the agency's commission revenue goes up, and no cash moves — the fee
	// is kept back from the owner's next payout.
	CategoryAgencyFee FinancialMovementCategory = "agency_fee"
	// CategoryTaxPayment is a quarterly (or periodic) remittance to a tax authority
	// on behalf of the agency or a landlord.
	CategoryTaxPayment FinancialMovementCategory = "tax_payment"

	// CategoryUnknown is the backfill default for rows created before this column
	// was added. New code MUST NOT write this value explicitly.
	CategoryUnknown FinancialMovementCategory = "unknown"
)

// ValidFinancialMovementCategories returns all valid category values in
// declaration order. Use this for validation error messages and tests — never
// hardcode the list.
func ValidFinancialMovementCategories() []FinancialMovementCategory {
	return []FinancialMovementCategory{
		CategoryRentCollection,
		CategoryOwnerPeriodPayout,
		CategoryOwnerAdvanceDisburse,
		CategoryOwnerAdvanceRecoup,
		CategoryAgencyCommissionEarned,
		CategoryVendorPayment,
		CategorySalesCommission,
		CategoryRenterRefund,
		CategoryRenterCharge,
		CategoryRenterPayment,
		CategoryManualAdjustment,
		CategoryTaxPayment,
		CategoryDepositApplication,
		CategoryCreditApplication,
		CategoryReviewHold,
		CategoryReviewRelease,
		CategoryAgencyFee,
		CategoryUnknown,
	}
}

// IsValidFinancialMovementCategory reports whether s is a recognised category
// string. Comparison is case-sensitive — domain values are lowercase_snake_case.
func IsValidFinancialMovementCategory(s string) bool {
	for _, c := range ValidFinancialMovementCategories() {
		if string(c) == s {
			return true
		}
	}
	return false
}
