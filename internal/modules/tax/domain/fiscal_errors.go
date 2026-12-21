package domain

import "fmt"

// FiscalError is a business-rule failure of the fiscal profile, taxable asset and rule set features.
// Code is a stable machine-readable identifier (the API returns it; the frontend localizes it); the
// message is for logs only.
type FiscalError struct {
	Code    string
	Message string
}

func (e *FiscalError) Error() string {
	if e.Message == "" {
		return e.Code
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewFiscalError builds a FiscalError.
func NewFiscalError(code, message string) *FiscalError {
	return &FiscalError{Code: code, Message: message}
}

// Error codes returned by the fiscal features.
const (
	ErrCodeInvalidTaxpayerType            = "tax.taxpayer.invalid_type"
	ErrCodeInvalidDevelopmentStatus       = "tax.fiscal_profile.invalid_development_status"
	ErrCodeInvalidPropertyUse             = "tax.fiscal_profile.invalid_use"
	ErrCodeInvalidArea                    = "tax.fiscal_profile.invalid_area"
	ErrCodeEffectiveFromRequired          = "tax.fiscal_profile.effective_from_required"
	ErrCodeEffectiveFromNotAfter          = "tax.fiscal_profile.effective_from_not_after_current"
	ErrCodeFiscalProfileClosed            = "tax.fiscal_profile.already_closed"
	ErrCodeFiscalProfileNotFound          = "tax.fiscal_profile.not_found"
	ErrCodeFiscalProfileConflict          = "tax.fiscal_profile.conflict"
	ErrCodeInvalidAssetKind               = "tax.asset.invalid_kind"
	ErrCodeInvalidAssetStatus             = "tax.asset.invalid_status"
	ErrCodeAssetLabelRequired             = "tax.asset.label_required"
	ErrCodeAssetNotFound                  = "tax.asset.not_found"
	ErrCodeAssetLinkNotFound              = "tax.asset.link_not_found"
	ErrCodeAssetLinkExists                = "tax.asset.link_exists"
	ErrCodePropertyRequired               = "tax.property_required"
	ErrCodeRuleSetNotFound                = "tax.rule_set.not_found"
	ErrCodeNoFeeScale                     = "tax.rule_set.no_fee_scale"
	ErrCodeInvalidFeeScale                = "tax.fee_scale.invalid"
	ErrCodeInvalidAnnualRentalValue       = "tax.fee_scale.invalid_annual_rental_value"
	ErrCodeFeeCurrencyMismatch            = "tax.fee_scale.currency_mismatch"
	ErrCodeCountryUnknown                 = "tax.country_unknown"
	ErrCodeCountryCurrencyUnknown         = "tax.country_currency_unknown"
	ErrCodeInvalidTaxpayerSubcategory     = "tax.taxpayer.invalid_subcategory"
	ErrCodeClassificationLegalIdentity    = "tax.classification.incompatible_with_legal_identity"
	ErrCodeEnterpriseAssetNeedsEnterprise = "tax.classification.enterprise_asset_requires_enterprise_taxpayer"
	ErrCodePersonalAssetCompanyTaxpayer   = "tax.classification.personal_asset_requires_individual_taxpayer"
	ErrCodeAssetHoldingRequired           = "tax.fiscal_profile.asset_holding_required"
	ErrCodeInvalidAssetHolding            = "tax.fiscal_profile.invalid_asset_holding"
	ErrCodeInvalidCatalog                 = "tax.rules_catalog.invalid"
	ErrCodeInvalidAuthority               = "tax.authority.invalid"
	ErrCodeAuthorityNotFound              = "tax.authority.not_found"
	ErrCodeInvalidCalendar                = "tax.rule_set.invalid_calendar"
	ErrCodeInvalidRate                    = "tax.rule_set.invalid_rate"
	ErrCodeRateNotFound                   = "tax.estimate.rate_not_found"
	ErrCodeTaxpayerTypeRequired           = "tax.estimate.taxpayer_type_required"
	ErrCodeMarketValueRequired            = "tax.estimate.market_value_required"
	ErrCodeInvalidFeePolicy               = "tax.declaration_fee.invalid_policy"
	ErrCodeInvalidDiscountPercent         = "tax.declaration_fee.invalid_discount_percent"
	ErrCodeFeePolicyNotAllowed            = "tax.declaration_fee.policy_not_allowed"
	ErrCodeChangeReasonRequired           = "tax.fiscal_profile.change_reason_required"

	// Fiscal years, tax files (dossiers), DGI notices (assessments) and instalments (obligations).
	ErrCodeInvalidFiscalYear       = "tax.fiscal_year.invalid"
	ErrCodeFiscalYearNotFound      = "tax.fiscal_year.not_found"
	ErrCodeFiscalYearExists        = "tax.fiscal_year.already_open"
	ErrCodeFiscalYearClosed        = "tax.fiscal_year.closed"
	ErrCodeDossierNotFound         = "tax.dossier.not_found"
	ErrCodeDossierClosed           = "tax.dossier.closed"
	ErrCodeDossierTaxpayerRequired = "tax.dossier.taxpayer_required"
	ErrCodeInvalidDossierOrigin    = "tax.dossier.invalid_origin"
	ErrCodeInvalidAmount           = "tax.invalid_amount"
	ErrCodeNoticeNumberRequired    = "tax.assessment.notice_number_required"
	ErrCodeNoticeDateRequired      = "tax.assessment.issue_date_required"
	ErrCodeInvalidAssessmentSource = "tax.assessment.invalid_source"
	ErrCodeAssessmentNotFound      = "tax.assessment.not_found"
	ErrCodeAssessmentExists        = "tax.assessment.already_recorded"
	ErrCodeObligationsNeedTaxpayer = "tax.obligations.taxpayer_type_required"
	ErrCodeUnknownComponent        = "tax.assessment.unknown_component"
	ErrCodeDuplicateComponent      = "tax.assessment.duplicate_component"
)
