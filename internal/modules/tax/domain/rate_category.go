package domain

// rate_category.go — a property's fiscal classification (AssetHolding) says whether it is held personally
// or as an enterprise asset. With the owner's taxpayer classification it resolves to the rate category of
// the rule set; the country's taxpayer categories say how (TaxpayerCategory.RateCategoryFor).

// AssetHolding is the fiscal classification of a property: held personally or as an enterprise asset.
type AssetHolding string

const (
	AssetHoldingPersonal   AssetHolding = "personal"
	AssetHoldingEnterprise AssetHolding = "enterprise"
)

// IsValid reports whether the holding is a known value (the empty value is "not set", not valid).
func (h AssetHolding) IsValid() bool { return h == AssetHoldingPersonal || h == AssetHoldingEnterprise }

// ValidateAssetHolding checks that a holding, when given, is a known value. Nothing else is enforced when
// saving: classification and holding only feed estimates, so an inconsistent pair (a company with a
// personal asset, an individual enterprise with no holding) never blocks saving. The estimate reports it
// (TaxpayerCategories.ResolveRateCategory).
func ValidateAssetHolding(h AssetHolding) error {
	if h != "" && !h.IsValid() {
		return NewFiscalError(ErrCodeInvalidAssetHolding, "asset holding must be personal or enterprise")
	}
	return nil
}
