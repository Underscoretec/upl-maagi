package customizations

// key_aliases.go — config key standardization (CFG.1.5).
//
// All config keys are standardized to dot-separated concept namespaces with
// snake_case segments (see docs/proposals/architecture/config-key-standardization.md).
// legacyKeyAliases maps every pre-standardization key to its canonical name; it is the
// single source of truth used to (a) accept legacy keys on the write path for one
// release (FE compat) via CanonicalKey, and (b) drive the L2 data migration.

var legacyKeyAliases = map[string]string{
	// statements.*
	"owner_statement_attribution_mode": "statements.owner.attribution_basis",
	"owner_generation_schedule":        "statements.owner.generation_schedule",
	"renter_generation_schedule":       "statements.renter.generation_schedule",
	// billing.*
	"invoice.tax_line":                                  "billing.invoice.tax_line_mode",
	"payment_profile.basis":                             "billing.payment_schedule.billing_basis",
	"payment_profile.frequency":                         "billing.payment_schedule.frequency",
	"payment_profile.due_day":                           "billing.payment_schedule.due_day",
	"payment_profile.due_day_overflow":                  "billing.payment_schedule.day_overflow_policy",
	"payment_profile.grace_days":                        "billing.payment_schedule.grace_period_days",
	"payment_profile.lead_time_days":                    "billing.payment_schedule.lead_time_days",
	"payment_profile.first_payment.deposit_months":      "billing.first_payment.security_deposit_months",
	"payment_profile.first_payment.prepaid_rent_months": "billing.first_payment.advance_rent_months",
	"payment_profile.first_payment.fee_codes":           "billing.first_payment.additional_charge_codes",
	"charge_schedule":                                   "billing.charge_schedule",
	"fee_catalog":                                       "billing.fee_catalog",
	"payment_profile":                                   "billing.payment_schedule", // composite L0
	// payments.*
	"renter_payment.allow_partial_payments": "payments.collection.allow_partial_payments",
	"renter_payment.allow_overpayment":      "payments.collection.allow_overpayments",
	"settlement_policy":                     "payments.settlement_policy",
	// localization.*
	"currency":            "localization.default_currency",
	"timezone":            "localization.default_timezone",
	"primary_language":    "localization.primary_language",
	"supported_languages": "localization.supported_languages",
	"dial_code":           "localization.default_dial_code",
	// identity.* / limits.*
	"allow_self_registration": "identity.allow_self_registration",
	"default_user_role":       "identity.default_user_role",
	"max_users":               "limits.users.max_count",
	// compliance.*
	"regulatory_profile": "compliance.regulatory_profile",
	// inspections.* / documents.*
	"move_inspection_template.furnished":   "inspections.move_in.templates.furnished",
	"move_inspection_template.unfurnished": "inspections.move_in.templates.unfurnished",
	"renter_document_culture":              "documents.renter.default_locale",
	// NOTE: payment_methods.<region> → payments.methods.available (region dropped
	// from the key) is handled at the call site, not here (not a 1:1 string map).
}

// CanonicalKey returns the standardized key for k: a legacy key maps to its new name;
// an already-canonical or unknown key is returned unchanged. Use it at write/validation
// boundaries so legacy keys (e.g. from an un-upgraded FE) still resolve.
func CanonicalKey(k string) string {
	if v, ok := legacyKeyAliases[k]; ok {
		return v
	}
	return k
}

// LegacyKeyAliases returns a copy of the legacy→canonical map (for the data migration
// / tests). The internal map is not mutated.
func LegacyKeyAliases() map[string]string {
	out := make(map[string]string, len(legacyKeyAliases))
	for k, v := range legacyKeyAliases {
		out[k] = v
	}
	return out
}
