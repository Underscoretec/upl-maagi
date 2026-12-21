package domain

import (
	"strings"

	sharedDomain "maagi/internal/shared/domain"
)

// Statement-line attributes describe every expense line the same way, whatever
// the agency: what it is for (LinePurpose), who funded it (FundedBy), how it
// was paid (the channel, a payment-method code from the agency's catalog) and
// to whom (RecipientType). The four are independent: an advance is a way of
// funding a cost, not a kind of cost, and a mobile money transfer can pay an
// owner or a vendor.

// LinePurpose says what an expense line is for.
type LinePurpose string

const (
	// Lines taken from the owner's share.
	PurposeOwnerCost           LinePurpose = "owner_cost"
	PurposePaidOnOwnerBehalf   LinePurpose = "paid_on_owner_behalf"
	PurposeRenterRefund        LinePurpose = "renter_refund"
	PurposeReserveHeld         LinePurpose = "reserve_held"
	PurposeRentReceivedByOwner LinePurpose = "rent_received_by_owner"

	// Lines borne by the agency or charged to a renter.
	PurposeAgencyCost   LinePurpose = "agency_cost"
	PurposeRenterCharge LinePurpose = "renter_charge"
)

var validLinePurposes = map[LinePurpose]struct{}{
	PurposeOwnerCost: {}, PurposePaidOnOwnerBehalf: {}, PurposeRenterRefund: {},
	PurposeReserveHeld: {}, PurposeRentReceivedByOwner: {},
	PurposeAgencyCost: {}, PurposeRenterCharge: {},
}

// IsValid reports whether p is a known purpose.
func (p LinePurpose) IsValid() bool {
	_, ok := validLinePurposes[p]
	return ok
}

// IsOwnerShare reports whether the line is taken from the owner's share.
func (p LinePurpose) IsOwnerShare() bool {
	switch p {
	case PurposeOwnerCost, PurposePaidOnOwnerBehalf, PurposeRenterRefund,
		PurposeReserveHeld, PurposeRentReceivedByOwner:
		return true
	}
	return false
}

// DefaultPurposeForBearer is the purpose of an expense recorded without one.
func DefaultPurposeForBearer(b ExpenseBearerType) LinePurpose {
	switch b {
	case ExpenseBearerAgency:
		return PurposeAgencyCost
	case ExpenseBearerRenter:
		return PurposeRenterCharge
	}
	return PurposeOwnerCost
}

// FundedBy says whose money paid an owner-share line.
type FundedBy string

const (
	FundedByOwnerFunds    FundedBy = "owner_funds"
	FundedByAgencyAdvance FundedBy = "agency_advance"
	FundedByAgencyLoan    FundedBy = "agency_loan"
)

// IsValid reports whether f is a known funding source.
func (f FundedBy) IsValid() bool {
	switch f {
	case FundedByOwnerFunds, FundedByAgencyAdvance, FundedByAgencyLoan:
		return true
	}
	return false
}

// RecipientType says who was paid.
type RecipientType string

const (
	RecipientOwner      RecipientType = "owner"
	RecipientThirdParty RecipientType = "third_party" // on the owner's instruction
	RecipientVendor     RecipientType = "vendor"
	RecipientRenter     RecipientType = "renter"
)

// IsValid reports whether r is a known recipient type.
func (r RecipientType) IsValid() bool {
	switch r {
	case RecipientOwner, RecipientThirdParty, RecipientVendor, RecipientRenter:
		return true
	}
	return false
}

// CostType groups owner-cost categories for statements and import rules.
type CostType string

const (
	CostTypeWorks     CostType = "works"
	CostTypeService   CostType = "service"
	CostTypeUtilities CostType = "utilities"
	CostTypeTax       CostType = "tax"
	CostTypeLegal     CostType = "legal"
	CostTypeOther     CostType = "other"
)

// CostType returns the owner-cost type a category belongs to.
func (c ExpenseCategory) CostType() CostType {
	switch c {
	case CategoryMaintenance, CategoryRepair, CategoryDamage:
		return CostTypeWorks
	case CategoryCleaning, CategorySecurity, CategoryGardening, CategoryHOAFees, CategoryInsurance:
		return CostTypeService
	case CategoryUtilities:
		return CostTypeUtilities
	case CategoryPropertyTax, CategoryLandTax:
		return CostTypeTax
	case CategoryLegal:
		return CostTypeLegal
	}
	return CostTypeOther
}

// LineAttributes is the set of statement-line attributes carried by an expense.
// Channel is a payment-method code; the application layer checks it against the
// agency's catalog, since the catalog is configuration, not domain.
type LineAttributes struct {
	Purpose          LinePurpose
	FundedBy         FundedBy
	Channel          string
	ChannelDetail    string
	PaymentReference string
	RecipientType    RecipientType
	RecipientName    string
}

// NormalizeLineAttributes fills defaults from the bearer and validates the set.
// Owner-share lines always carry a funding source (default: the owner's funds);
// agency and renter lines never do.
func NormalizeLineAttributes(a LineAttributes, bearer ExpenseBearerType) (LineAttributes, error) {
	if a.Purpose == "" {
		a.Purpose = DefaultPurposeForBearer(bearer)
	}
	if !a.Purpose.IsValid() {
		return a, sharedDomain.NewDomainError("invalid_purpose", "expense purpose is not valid")
	}
	ownerShare := bearer == ExpenseBearerOwner || bearer == ExpenseBearerPassthrough
	if a.Purpose.IsOwnerShare() != ownerShare {
		return a, sharedDomain.NewDomainError("purpose_bearer_mismatch", "expense purpose does not match who bears it")
	}
	if ownerShare {
		if a.FundedBy == "" {
			a.FundedBy = FundedByOwnerFunds
		}
		if !a.FundedBy.IsValid() {
			return a, sharedDomain.NewDomainError("invalid_funded_by", "expense funding source is not valid")
		}
	} else if a.FundedBy != "" {
		return a, sharedDomain.NewDomainError("funded_by_not_owner_share", "only owner-share expenses have a funding source")
	}
	a.Channel = strings.TrimSpace(a.Channel)
	a.ChannelDetail = strings.TrimSpace(a.ChannelDetail)
	a.PaymentReference = strings.TrimSpace(a.PaymentReference)
	a.RecipientName = strings.TrimSpace(a.RecipientName)
	if a.RecipientType != "" && !a.RecipientType.IsValid() {
		return a, sharedDomain.NewDomainError("invalid_recipient_type", "expense recipient type is not valid")
	}
	if a.RecipientType == "" && a.RecipientName != "" {
		return a, sharedDomain.NewDomainError("recipient_type_required", "a recipient name needs a recipient type")
	}
	return a, nil
}
