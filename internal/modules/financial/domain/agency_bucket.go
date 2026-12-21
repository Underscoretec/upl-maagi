package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// AgencyBucket classifies which sub-account of a tenant's single agency account
// a ledger leg affects. Under Model B the agency's financial position spans
// three economically distinct facets — an asset (cash held in trust), a
// liability (refundable deposits held), and equity/P&L (commission + fees −
// opex) — plus an optional pass-through liability (statutory/utility). These
// were previously modelled as separate `agency_accounts` rows keyed by
// AgencyAccountKind; M2 moves the classification onto the ledger entry
// (LedgerEntry.AgencyBucket) so there is ONE agency account aggregate per
// tenant whose per-bucket balances are projections over its legs.
//
//	AccountType answers "whose ledger" (renter / owner / agency / vendor);
//	AgencyBucket answers "which sub-account of the agency".
//
// A bucket is only meaningful for AccountType == agency; it is nil on
// renter/owner/vendor legs.
type AgencyBucket string

const (
	// AgencyBucketCash is the trust cash the agency physically holds (asset).
	AgencyBucketCash AgencyBucket = "cash"

	// AgencyBucketCommission is the agency's retained margin — commission income
	// plus service fees minus operating expenses (equity / P&L).
	AgencyBucketCommission AgencyBucket = "commission"

	// AgencyBucketDepositLiability tracks refundable security deposits held in
	// trust on behalf of renters (liability).
	AgencyBucketDepositLiability AgencyBucket = "deposit_liability"

	// AgencyBucketOther tracks amounts owed to third parties that transit the
	// agency but are neither owner payable nor agency revenue — statutory /
	// utility pass-throughs (liability). Optional; phase-gated.
	AgencyBucketOther AgencyBucket = "other"

	// AgencyBucketRenterCredit tracks standing renter credits the agency holds in
	// trust on behalf of renters — overpayments carried forward and legacy
	// credits imported from a prior system (liability). Mirrors deposit_liability:
	// the aggregate bucket is the trust total; the per-client detail lives in
	// financial.renter_credit_entries. See renter-credit-lifecycle.md.
	AgencyBucketRenterCredit AgencyBucket = "renter_credit"

	// AgencyBucketOwnerAdvances tracks trust cash lent to owners as advances and
	// not yet recovered (asset). A trust-funded advance moves cash into it; each
	// recovery moves it back out against the owner's balance. Advances paid from
	// the agency's own funds never touch it.
	AgencyBucketOwnerAdvances AgencyBucket = "owner_advances"

	// AgencyBucketUnderReview tracks trust cash paid out on lines that can't be
	// placed yet (asset, a suspense receivable). A held line moves cash into it;
	// its decision reverses the hold and posts the real record.
	AgencyBucketUnderReview AgencyBucket = "under_review"
)

// Validate returns an error when the bucket is not one of the recognised values.
func (b AgencyBucket) Validate() error {
	switch b {
	case AgencyBucketCash, AgencyBucketCommission, AgencyBucketDepositLiability,
		AgencyBucketOther, AgencyBucketRenterCredit, AgencyBucketOwnerAdvances, AgencyBucketUnderReview:
		return nil
	default:
		return sharedDomain.NewDomainError(
			"invalid_agency_bucket",
			fmt.Sprintf("unknown agency bucket %q; valid values: cash, commission, deposit_liability, other, renter_credit, owner_advances, under_review", string(b)),
		)
	}
}

// BucketFromKind maps the legacy per-row AgencyAccountKind to the entry-level
// AgencyBucket. Used by the M2 backfill and by the transition shims while the
// kind-keyed rows are collapsed into one aggregate. commission_revenue → the
// commission bucket; every other legacy kind maps 1:1.
func BucketFromKind(k AgencyAccountKind) AgencyBucket {
	switch k {
	case AgencyAccountKindCash:
		return AgencyBucketCash
	case AgencyAccountKindDepositLiability:
		return AgencyBucketDepositLiability
	default: // AgencyAccountKindCommissionRevenue (and any legacy default)
		return AgencyBucketCommission
	}
}

// AgencyBalances is the bucketed running balance of a tenant's single agency
// account. Each field is a projection over the account's ledger legs filtered by
// AgencyBucket; the materialised value is a cache of that fold, updated as legs
// post (exactly as the former per-row `balance` column was). All amounts share
// the account currency.
type AgencyBalances struct {
	Cash             sharedDomain.Money `json:"cash"`
	Commission       sharedDomain.Money `json:"commission"`
	DepositLiability sharedDomain.Money `json:"deposit_liability"`
	Other            sharedDomain.Money `json:"other"`
	RenterCredit     sharedDomain.Money `json:"renter_credit"`
	OwnerAdvances    sharedDomain.Money `json:"owner_advances"`
	UnderReview      sharedDomain.Money `json:"under_review"`
}

// NewAgencyBalances returns a zeroed AgencyBalances in the given currency.
func NewAgencyBalances(currency string) AgencyBalances {
	z := sharedDomain.NewMoneyFromMinorUnits(0, currency)
	return AgencyBalances{Cash: z, Commission: z, DepositLiability: z, Other: z, RenterCredit: z, OwnerAdvances: z, UnderReview: z}
}

// Get returns the balance held in the given bucket.
func (b AgencyBalances) Get(bucket AgencyBucket) sharedDomain.Money {
	switch bucket {
	case AgencyBucketCash:
		return b.Cash
	case AgencyBucketCommission:
		return b.Commission
	case AgencyBucketDepositLiability:
		return b.DepositLiability
	case AgencyBucketOther:
		return b.Other
	case AgencyBucketRenterCredit:
		return b.RenterCredit
	case AgencyBucketOwnerAdvances:
		return b.OwnerAdvances
	case AgencyBucketUnderReview:
		return b.UnderReview
	default:
		return sharedDomain.Money{}
	}
}

// Apply folds a signed minor-units delta (as produced by balanceDelta) into the
// named bucket, preserving the bucket's currency.
func (b *AgencyBalances) Apply(bucket AgencyBucket, deltaMinor int64) {
	switch bucket {
	case AgencyBucketCash:
		b.Cash = sharedDomain.NewMoneyFromMinorUnits(b.Cash.Amount+deltaMinor, b.Cash.Currency)
	case AgencyBucketCommission:
		b.Commission = sharedDomain.NewMoneyFromMinorUnits(b.Commission.Amount+deltaMinor, b.Commission.Currency)
	case AgencyBucketDepositLiability:
		b.DepositLiability = sharedDomain.NewMoneyFromMinorUnits(b.DepositLiability.Amount+deltaMinor, b.DepositLiability.Currency)
	case AgencyBucketOther:
		b.Other = sharedDomain.NewMoneyFromMinorUnits(b.Other.Amount+deltaMinor, b.Other.Currency)
	case AgencyBucketRenterCredit:
		b.RenterCredit = sharedDomain.NewMoneyFromMinorUnits(b.RenterCredit.Amount+deltaMinor, b.RenterCredit.Currency)
	case AgencyBucketOwnerAdvances:
		b.OwnerAdvances = sharedDomain.NewMoneyFromMinorUnits(b.OwnerAdvances.Amount+deltaMinor, b.OwnerAdvances.Currency)
	case AgencyBucketUnderReview:
		b.UnderReview = sharedDomain.NewMoneyFromMinorUnits(b.UnderReview.Amount+deltaMinor, b.UnderReview.Currency)
	}
}

// TrustImbalance returns the signed minor-units gap in the trust balance-sheet
// identity for this agency account:
//
//	cash + owner_advances + under_review − (ownerPayables + deposit_liability + other + renter_credit + commission)
//
// A zero result means the trust identity holds: the cash the agency physically
// holds equals everything it owes to others (owner payables + held deposits +
// pass-throughs + standing renter credits) plus its own retained margin.
// ownerPayables is passed in because it lives outside this aggregate (the owner
// accounts); the full identity is therefore a tenant-level reconciliation, not
// an invariant this aggregate can enforce alone.
func (b AgencyBalances) TrustImbalance(ownerPayablesMinor int64) int64 {
	claims := ownerPayablesMinor + b.DepositLiability.Amount + b.Other.Amount +
		b.RenterCredit.Amount + b.Commission.Amount
	// Cash lent to owners from trust is still trust money, held as a receivable.
	// Paid lines still under review are trust money held in suspense.
	return b.Cash.Amount + b.OwnerAdvances.Amount + b.UnderReview.Amount - claims
}
