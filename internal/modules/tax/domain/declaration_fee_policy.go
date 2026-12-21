package domain

import (
	"math/big"

	"maagi/internal/shared/domain"
)

// declaration_fee_policy.go — what an agency actually charges for a declaration. The country's fee scale
// is a cap: an agency (or one owner, by override) may charge the scale, a percentage less, or nothing,
// never more. The fee the scale allows but the agency does not charge is the forgone fee.

// FeePolicyKind is how the declaration fee is charged.
type FeePolicyKind string

const (
	FeePolicyScale    FeePolicyKind = "scale"    // the full scale (default)
	FeePolicyDiscount FeePolicyKind = "discount" // the scale less a percentage
	FeePolicyWaived   FeePolicyKind = "waived"   // nothing charged
)

// IsValid reports whether the kind is a known value.
func (k FeePolicyKind) IsValid() bool {
	return k == FeePolicyScale || k == FeePolicyDiscount || k == FeePolicyWaived
}

// FeePolicy is a fee policy; DiscountPercent (0-100) only matters for the discount kind.
type FeePolicy struct {
	Kind            FeePolicyKind `json:"kind"`
	DiscountPercent int           `json:"discount_percent"`
}

// NewFeePolicy validates and builds a policy. The percent is cleared for kinds that do not use it.
func NewFeePolicy(kind FeePolicyKind, discountPercent int) (FeePolicy, error) {
	if !kind.IsValid() {
		return FeePolicy{}, NewFiscalError(ErrCodeInvalidFeePolicy, "policy must be scale, discount or waived")
	}
	if kind != FeePolicyDiscount {
		return FeePolicy{Kind: kind}, nil
	}
	if discountPercent < 0 || discountPercent > 100 {
		return FeePolicy{}, NewFiscalError(ErrCodeInvalidDiscountPercent, "discount percent must be between 0 and 100")
	}
	return FeePolicy{Kind: kind, DiscountPercent: discountPercent}, nil
}

// FeePolicySource tells where the policy that applied came from.
type FeePolicySource string

const (
	FeePolicySourceOwner   FeePolicySource = "owner"   // override on the owner's taxpayer profile
	FeePolicySourceAgency  FeePolicySource = "agency"  // the agency setting
	FeePolicySourceDefault FeePolicySource = "default" // nothing set: the scale
)

// AppliedFeePolicy is the policy used for a fee and where it came from.
type AppliedFeePolicy struct {
	FeePolicy
	Source FeePolicySource `json:"source"`
}

// Allows reports whether the country's scale lets an agency choose the policy kind. An empty list allows
// all kinds.
func (fs *FeeScale) Allows(kind FeePolicyKind) bool {
	if fs == nil || len(fs.AgencyPolicies) == 0 || kind == FeePolicyScale {
		return true
	}
	for _, k := range fs.AgencyPolicies {
		if k == kind {
			return true
		}
	}
	return false
}

// ResolveFeePolicy picks the policy: the owner's override if set, else the agency's, else the scale. A
// policy the country does not allow is ignored.
func ResolveFeePolicy(scale *FeeScale, agency, ownerOverride *FeePolicy) AppliedFeePolicy {
	if ownerOverride != nil && scale.Allows(ownerOverride.Kind) {
		return AppliedFeePolicy{FeePolicy: *ownerOverride, Source: FeePolicySourceOwner}
	}
	if agency != nil && scale.Allows(agency.Kind) {
		return AppliedFeePolicy{FeePolicy: *agency, Source: FeePolicySourceAgency}
	}
	return AppliedFeePolicy{FeePolicy: FeePolicy{Kind: FeePolicyScale}, Source: FeePolicySourceDefault}
}

// FeeAmounts is a fee excluding VAT, its VAT and the total.
type FeeAmounts struct {
	ExclVAT domain.Money `json:"excl_vat"`
	VAT     domain.Money `json:"vat"`
	InclVAT domain.Money `json:"incl_vat"`
}

// Add returns the component-wise sum.
func (a FeeAmounts) Add(b FeeAmounts) FeeAmounts {
	return FeeAmounts{
		ExclVAT: domain.Money{Amount: a.ExclVAT.Amount + b.ExclVAT.Amount, Currency: a.ExclVAT.Currency},
		VAT:     domain.Money{Amount: a.VAT.Amount + b.VAT.Amount, Currency: a.VAT.Currency},
		InclVAT: domain.Money{Amount: a.InclVAT.Amount + b.InclVAT.Amount, Currency: a.InclVAT.Currency},
	}
}

// ZeroFeeAmounts is a zero fee in a currency.
func ZeroFeeAmounts(currency string) FeeAmounts {
	z := domain.Money{Currency: currency}
	return FeeAmounts{ExclVAT: z, VAT: z, InclVAT: z}
}

// Amounts returns the fee's three amounts.
func (f *DeclarationFee) Amounts() FeeAmounts {
	return FeeAmounts{ExclVAT: f.ExclVAT, VAT: f.VAT, InclVAT: f.InclVAT}
}

// FeeAssessment compares the scale fee with what the policy charges.
type FeeAssessment struct {
	Policy  AppliedFeePolicy `json:"policy"`
	Scale   FeeAmounts       `json:"scale_fee"`
	Charged FeeAmounts       `json:"charged_fee"`
	Forgone FeeAmounts       `json:"forgone"`
}

// Assess applies a policy to a scale fee. The charged VAT is recomputed on the charged fee at the scale's
// VAT rate, so a discount also lowers the VAT.
func (fs *FeeScale) Assess(fee *DeclarationFee, policy AppliedFeePolicy) FeeAssessment {
	cur := fee.ExclVAT.Currency
	scale := fee.Amounts()
	var excl int64
	switch policy.Kind {
	case FeePolicyWaived:
		excl = 0
	case FeePolicyDiscount:
		n := new(big.Int).Mul(big.NewInt(fee.ExclVAT.Amount), big.NewInt(int64(100-policy.DiscountPercent)))
		n.Add(n, big.NewInt(50))
		n.Quo(n, big.NewInt(100))
		excl = n.Int64()
	default:
		excl = fee.ExclVAT.Amount
	}
	charged := FeeAmounts{ExclVAT: domain.Money{Amount: excl, Currency: cur}}
	if policy.Kind == FeePolicyScale {
		charged = scale
	} else {
		var vat int64
		if fs.VATApplies {
			vat = mulPPMRound(excl, ratioPPM(fs.VATRate))
		}
		charged.VAT = domain.Money{Amount: vat, Currency: cur}
		charged.InclVAT = domain.Money{Amount: excl + vat, Currency: cur}
	}
	forgone := FeeAmounts{
		ExclVAT: domain.Money{Amount: scale.ExclVAT.Amount - charged.ExclVAT.Amount, Currency: cur},
		VAT:     domain.Money{Amount: scale.VAT.Amount - charged.VAT.Amount, Currency: cur},
		InclVAT: domain.Money{Amount: scale.InclVAT.Amount - charged.InclVAT.Amount, Currency: cur},
	}
	return FeeAssessment{Policy: policy, Scale: scale, Charged: charged, Forgone: forgone}
}
