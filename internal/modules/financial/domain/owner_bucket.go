package domain

import (
	"fmt"

	sharedDomain "maagi/internal/shared/domain"
)

// OwnerBucket classifies which sub-account of an owner's ledger a leg belongs to, the owner-side twin of
// AgencyBucket. A leg with no bucket is the owner's available funds. The money of every bucket stays in the
// agency client account; the bucket ring-fences it in the ledger.
//
//	AccountType answers "whose ledger"; OwnerBucket answers "which part of the owner's money".
//
// A bucket is only meaningful for AccountType == owner.
type OwnerBucket string

const (
	// OwnerBucketTaxReserve is money set aside for the owner's property tax under an approved funding plan
	// (docs/proposals/owner/tax/property-tax-management-redesign.md section 4.3). Reserved money cannot fund an
	// owner payout or a vendor payment.
	OwnerBucketTaxReserve OwnerBucket = "tax_reserve"
)

// Ledger categories of the tax reserve. owner_tax_reserve moves money into the reserve, owner_tax_reserve_release
// moves it back to the owner's available funds, and owner_tax_reserve_payment takes it out of the reserve to pay
// the owner's property tax (property tax redesign P0.4).
const (
	CategoryOwnerTaxReserve        = "owner_tax_reserve"
	CategoryOwnerTaxReserveRelease = "owner_tax_reserve_release"
	CategoryOwnerTaxReservePayment = "owner_tax_reserve_payment"
)

// Source types of the tax reserve legs. A set-aside or release is sourced on its plan version; a payment on
// the caller's source (the tax payment allocation it pays).
const (
	SourceTypeOwnerTaxReserve        = "owner_tax_reserve"
	SourceTypeOwnerTaxReservePayment = "owner_tax_reserve_payment"
)

// Validate returns an error when the bucket is not a recognised value.
func (b OwnerBucket) Validate() error {
	switch b {
	case OwnerBucketTaxReserve:
		return nil
	default:
		return sharedDomain.NewDomainError("invalid_owner_bucket",
			fmt.Sprintf("unknown owner bucket %q; valid values: tax_reserve", string(b)))
	}
}

// IsTaxReserveCategory reports whether a ledger category is one of the two tax reserve movements that net to
// zero on the owner (set-aside and release). A payment from the reserve is not one: it lowers the balance.
func IsTaxReserveCategory(category string) bool {
	return category == CategoryOwnerTaxReserve || category == CategoryOwnerTaxReserveRelease
}
