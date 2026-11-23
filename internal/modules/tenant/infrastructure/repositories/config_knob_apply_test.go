package repositories

import (
	"encoding/json"
	"testing"

	tenantDomain "maagi/internal/modules/tenant/domain"
)

func raw(s string) json.RawMessage { return json.RawMessage(s) }

// applyKnobToSettings is the key->field mapping behind the generic PATCH /config
// write. These cover each knob type without a DB.
func TestApplyKnobToSettings_EachKnob(t *testing.T) {
	cases := []struct {
		name   string
		key    string
		value  string
		assert func(t *testing.T, s *tenantDomain.TenantSettings)
	}{
		{"attribution", "owner_statement_attribution_mode", `"deposit"`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.Accounting.OwnerStatementAttributionMode != "deposit" {
				t.Fatalf("got %q", s.Accounting.OwnerStatementAttributionMode)
			}
		}},
		{"renter schedule", "renter_generation_schedule", `{"mode":"absolute","absolute_day":12}`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.Generation.RenterGenerationSchedule == nil || s.Generation.RenterGenerationSchedule.AbsoluteDay != 12 {
				t.Fatalf("got %+v", s.Generation.RenterGenerationSchedule)
			}
		}},
		{"owner schedule", "owner_generation_schedule", `{"mode":"absolute","absolute_day":28}`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.Generation.OwnerGenerationSchedule == nil || s.Generation.OwnerGenerationSchedule.AbsoluteDay != 28 {
				t.Fatalf("got %+v", s.Generation.OwnerGenerationSchedule)
			}
		}},
		{"renter allow partial", "renter_payment.allow_partial_payments", `true`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.RenterPayment.AllowPartialPayments == nil || !*s.RenterPayment.AllowPartialPayments {
				t.Fatalf("got %+v", s.RenterPayment.AllowPartialPayments)
			}
		}},
		{"currency", "currency", `"XOF"`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.Currency != "XOF" {
				t.Fatalf("got %q", s.Currency)
			}
		}},
		{"timezone", "timezone", `"Africa/Abidjan"`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.Timezone != "Africa/Abidjan" {
				t.Fatalf("got %q", s.Timezone)
			}
		}},
		{"supported languages", "supported_languages", `["en","fr"]`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if len(s.SupportedLanguages) != 2 || s.SupportedLanguages[1] != "fr" {
				t.Fatalf("got %+v", s.SupportedLanguages)
			}
		}},
		{"allow self registration", "allow_self_registration", `true`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if !s.AllowSelfRegistration {
				t.Fatalf("got %v", s.AllowSelfRegistration)
			}
		}},
		{"max users", "max_users", `25`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.MaxUsers != 25 {
				t.Fatalf("got %d", s.MaxUsers)
			}
		}},
		{"regulatory profile", "regulatory_profile", `"west_africa"`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.RegulatoryProfile != "west_africa" {
				t.Fatalf("got %q", s.RegulatoryProfile)
			}
		}},
		{"pp due_day", "payment_profile.due_day", `7`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			if s.LeaseDefaults.PaymentProfile == nil || s.LeaseDefaults.PaymentProfile.DueDay != 7 {
				t.Fatalf("got %+v", s.LeaseDefaults.PaymentProfile)
			}
		}},
		{"pp grace_days ptr", "payment_profile.grace_days", `3`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			pp := s.LeaseDefaults.PaymentProfile
			if pp == nil || pp.GraceDays == nil || *pp.GraceDays != 3 {
				t.Fatalf("got %+v", pp)
			}
		}},
		{"pp fee_codes", "payment_profile.first_payment.fee_codes", `["agency_fee"]`, func(t *testing.T, s *tenantDomain.TenantSettings) {
			pp := s.LeaseDefaults.PaymentProfile
			if pp == nil || len(pp.FirstPayment.FeeCodes) != 1 || pp.FirstPayment.FeeCodes[0] != "agency_fee" {
				t.Fatalf("got %+v", pp)
			}
		}},
		{"fee_catalog", "billing.fee_catalog",
			`[{"code":"agency_fee","translations":{"en":"Agency fee"},"default_amount":"50000","currency":"XOF","default_kind":"fixed"}]`,
			func(t *testing.T, s *tenantDomain.TenantSettings) {
				fc := s.LeaseDefaults.FeeCatalog
				if len(fc) != 1 || fc[0].Code != "agency_fee" || fc[0].DefaultAmount != "50000" {
					t.Fatalf("got %+v", fc)
				}
			}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var s tenantDomain.TenantSettings
			applyKnobToSettings(&s, tc.key, raw(tc.value))
			tc.assert(t, &s)
		})
	}
}

// A payment_profile leaf write must preserve the other profile fields.
func TestApplyKnobToSettings_PaymentProfileLeafPreservesOthers(t *testing.T) {
	s := tenantDomain.TenantSettings{
		LeaseDefaults: tenantDomain.LeaseDefaults{
			PaymentProfile: &tenantDomain.PaymentProfileSnapshot{Basis: "advance", DueDay: 1},
		},
	}
	applyKnobToSettings(&s, "payment_profile.due_day", raw(`9`))
	if s.LeaseDefaults.PaymentProfile.DueDay != 9 {
		t.Fatalf("due_day not updated: %d", s.LeaseDefaults.PaymentProfile.DueDay)
	}
	if s.LeaseDefaults.PaymentProfile.Basis != "advance" {
		t.Fatalf("basis clobbered: %q", s.LeaseDefaults.PaymentProfile.Basis)
	}
}

// CFG.5c+3c — the fee-catalog override round-trips through the reverse mapper
// (tenantSettingsOverrides) and back through applyKnobToSettings, so the decompose
// rollout carries lease_defaults.fee_catalog into config.tenant_settings losslessly.
func TestTenantSettingsOverrides_FeeCatalogRoundTrip(t *testing.T) {
	src := tenantDomain.TenantSettings{
		LeaseDefaults: tenantDomain.LeaseDefaults{
			FeeCatalog: []tenantDomain.CatalogFee{{
				Code:          "agency_fee",
				Translations:  map[string]string{"en": "Agency fee", "fr": "Frais d'agence"},
				DefaultAmount: "50000",
				Currency:      "XOF",
				DefaultKind:   "fixed",
			}},
		},
	}
	// Reverse-map to the canonical override writes.
	writes := tenantSettingsOverrides(&src)
	var feeRaw json.RawMessage
	for _, w := range writes {
		if w.Key == "billing.fee_catalog" {
			feeRaw = w.Value
		}
	}
	if feeRaw == nil {
		t.Fatalf("billing.fee_catalog not emitted by tenantSettingsOverrides; got %+v", writes)
	}
	// Apply back onto a fresh settings and assert equality.
	var dst tenantDomain.TenantSettings
	applyKnobToSettings(&dst, "billing.fee_catalog", feeRaw)
	got := dst.LeaseDefaults.FeeCatalog
	if len(got) != 1 || got[0].Code != "agency_fee" || got[0].DefaultAmount != "50000" ||
		got[0].Currency != "XOF" || got[0].DefaultKind != "fixed" || got[0].Translations["fr"] != "Frais d'agence" {
		t.Fatalf("round-trip mismatch: %+v", got)
	}
}

// A batch applies cumulatively onto one settings struct.
func TestApplyKnobToSettings_Cumulative(t *testing.T) {
	var s tenantDomain.TenantSettings
	applyKnobToSettings(&s, "currency", raw(`"XOF"`))
	applyKnobToSettings(&s, "payment_profile.due_day", raw(`5`))
	applyKnobToSettings(&s, "owner_statement_attribution_mode", raw(`"deposit"`))
	if s.Currency != "XOF" || s.LeaseDefaults.PaymentProfile.DueDay != 5 || s.Accounting.OwnerStatementAttributionMode != "deposit" {
		t.Fatalf("cumulative apply failed: %+v", s)
	}
}
