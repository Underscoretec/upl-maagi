package services

import (
	"fmt"

	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CompositionOutcome discriminates the five composition-validation results
// from §9.1.4 of the proposal. Each maps to a different import-summary
// counter and (where applicable) a different next-step action.
type CompositionOutcome int

const (
	// CompositionClean — receipt amount matches expected total within
	// tolerance. Apply as a clean first payment with auto-derived
	// line_items.
	CompositionClean CompositionOutcome = iota

	// CompositionExcess — receipt amount > expected total. Apply expected
	// portion; surface excess for operator decision (add to fees, hold as
	// credit, refund). Operator review required.
	CompositionExcess

	// CompositionPartial — receipt amount < expected total but ≥ 50% of
	// expected. Treat as a first-payment installment (multi-row first
	// payment); subsequent receipts will top up the row over time.
	CompositionPartial

	// CompositionLikelyMisclassified — receipt amount differs by > ±50%
	// from expected. Probably a single recurring payment that landed in
	// the first-payment slot due to out-of-order CSV (or a different lease
	// number was accidentally grouped). Do NOT auto-apply — surface for
	// reclassification.
	CompositionLikelyMisclassified
)

// String returns the snake_case name used in summary counters and log lines.
func (o CompositionOutcome) String() string {
	switch o {
	case CompositionClean:
		return "first_payment_clean"
	case CompositionExcess:
		return "first_payment_excess"
	case CompositionPartial:
		return "first_payment_partial"
	case CompositionLikelyMisclassified:
		return "first_payment_likely_misclassified"
	}
	return "first_payment_unknown"
}

// CompositionInput is what the validator needs to compute the expected
// total. The validator computes from the lease's current configuration —
// see §9.1.4. When the historical CSV row was paid under an older fee
// structure the mismatch is surfaced (operator retro-updates lease config
// and re-imports, OR accepts the mismatch and records the lump sum).
type CompositionInput struct {
	// SecurityDeposit comes from the lease (set at creation, possibly
	// derived from deposit_months × monthly_rent).
	SecurityDeposit sharedDomain.Money

	// MonthlyRent is the lease's nominal monthly rent. Used together with
	// PrepaidRentMonths to compute the prepaid-rent portion of expected.
	MonthlyRent sharedDomain.Money

	// PrepaidRentMonths is the number of months to prepay at lease start
	// (from payment_profile.first_payment.prepaid_rent_months, resolved via
	// LeaseSettingsResolver). Zero is valid (e.g. promotional lease).
	PrepaidRentMonths int

	// OneOffFees is the sum of fees the lease has configured for the first
	// payment (kind=one_off in the fee catalog — agency commission,
	// inscription fee, key deposit, etc.). Empty/zero when no fees apply.
	OneOffFees sharedDomain.Money

	// ReceiptAmount is the actual amount from the CSV row.
	ReceiptAmount sharedDomain.Money

	// Tolerance in minor units (e.g. 1 XOF or 1 cent USD). Defaults to 1
	// when zero; absorbs rounding from the source system.
	Tolerance int64
}

// CompositionResult carries the validator's verdict and the diagnostic
// numbers (expected vs actual, components) so the import summary can show
// the operator exactly why a mismatch fired.
type CompositionResult struct {
	Outcome CompositionOutcome

	// ExpectedTotal is what the validator computed from the lease config:
	// security_deposit + (prepaid_rent_months × monthly_rent) + one_off_fees.
	ExpectedTotal sharedDomain.Money

	// ActualAmount is the CSV row amount (echoed from input for the
	// summary report).
	ActualAmount sharedDomain.Money

	// Excess is populated for CompositionExcess: ActualAmount - ExpectedTotal.
	Excess sharedDomain.Money

	// Shortfall is populated for CompositionPartial: ExpectedTotal - ActualAmount.
	Shortfall sharedDomain.Money

	// Reason is a human-readable diagnostic suitable for inclusion in the
	// import-summary report. Always populated.
	Reason string
}

// FirstPaymentCompositionValidator validates that a first-payment CSV row's
// amount matches the expected composition. Hard-reject is enforced by the
// caller (the import processor) reading the Outcome — the validator itself
// is pure: it computes the verdict and returns it.
//
// See proposal §9.1.4 + Appendix F.4 (operator decision: hard-reject for
// new imports; "two-tier strict/lenient" was rejected in favour of one rule
// for simplicity).
type FirstPaymentCompositionValidator struct{}

// NewFirstPaymentCompositionValidator constructs a validator. Stateless.
func NewFirstPaymentCompositionValidator() *FirstPaymentCompositionValidator {
	return &FirstPaymentCompositionValidator{}
}

// Validate returns the verdict for one first-payment-classified row. The
// classifier (PaymentKindClassifier) decides which rows reach this
// validator; the validator just checks composition arithmetic.
//
// Currency: all four money inputs must share the same currency. The
// validator does NOT do FX conversion — cross-currency rows are rejected
// upstream by the import processor.
func (v *FirstPaymentCompositionValidator) Validate(in CompositionInput) (CompositionResult, error) {
	currency := in.ReceiptAmount.Currency
	if currency == "" {
		return CompositionResult{}, fmt.Errorf("CompositionInput.ReceiptAmount.Currency is required")
	}

	// Build expected total. SecurityDeposit + (months × rent) + fees.
	// All operands must share currency.
	expectedAmount := in.SecurityDeposit.Amount +
		(in.MonthlyRent.Amount * int64(in.PrepaidRentMonths)) +
		in.OneOffFees.Amount
	expected := sharedDomain.Money{Amount: expectedAmount, Currency: currency}

	tolerance := in.Tolerance
	if tolerance <= 0 {
		tolerance = 1
	}

	actual := in.ReceiptAmount.Amount
	diff := actual - expectedAmount

	res := CompositionResult{
		ExpectedTotal: expected,
		ActualAmount:  in.ReceiptAmount,
	}

	switch {
	case absInt64(diff) <= tolerance:
		// Within tolerance → clean.
		res.Outcome = CompositionClean
		res.Reason = "amount matches expected composition within tolerance"
		return res, nil

	case diff > 0:
		// Receipt > expected. Excess case — but if the excess is > 100% of
		// expected (i.e. receipt is more than 2× expected), classify as
		// likely-misclassified instead (could be two installments
		// concatenated, or a different lease's data merged in).
		if expectedAmount > 0 && actual > 2*expectedAmount {
			res.Outcome = CompositionLikelyMisclassified
			res.Reason = fmt.Sprintf(
				"receipt amount %d is more than 2× expected %d — likely two installments or wrong lease",
				actual, expectedAmount,
			)
			return res, nil
		}
		res.Outcome = CompositionExcess
		res.Excess = sharedDomain.Money{Amount: diff, Currency: currency}
		res.Reason = fmt.Sprintf(
			"receipt amount %d exceeds expected %d by %d — operator decides (add to fees, hold as credit, refund)",
			actual, expectedAmount, diff,
		)
		return res, nil

	default:
		// diff < 0 → receipt < expected.
		shortfall := -diff
		// Likely-misclassified when receipt is less than 50% of expected.
		// This catches the "single recurring payment landed in the
		// first-payment slot due to out-of-order CSV" case.
		if expectedAmount > 0 && shortfall > expectedAmount/2 {
			res.Outcome = CompositionLikelyMisclassified
			res.Reason = fmt.Sprintf(
				"receipt amount %d is less than 50%% of expected %d — likely a recurring payment misclassified",
				actual, expectedAmount,
			)
			return res, nil
		}
		// Otherwise: partial first-payment installment (between 50% and
		// 100% of expected). Multi-installment first-payment handler picks
		// it up.
		res.Outcome = CompositionPartial
		res.Shortfall = sharedDomain.Money{Amount: shortfall, Currency: currency}
		res.Reason = fmt.Sprintf(
			"receipt amount %d is short of expected %d by %d — treat as installment",
			actual, expectedAmount, shortfall,
		)
		return res, nil
	}
}

func absInt64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

// Compile-time check: the validator implements no specific interface yet —
// the import processor consumes it directly via the concrete type. Future
// alternative validators (e.g. lenient mode) can be introduced behind an
// interface when needed.
var _ rentalDomain.PaymentKind // keep rentalDomain referenced for clarity
