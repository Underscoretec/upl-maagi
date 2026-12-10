package domain

import "testing"

// The country selects the agency's country settings, so it is set once.
func TestTenant_SetCountry(t *testing.T) {
	tn := &Tenant{}
	if err := tn.SetCountry(" ci "); err != nil || tn.Country == nil || *tn.Country != "CI" {
		t.Fatalf("set: %v %v", tn.Country, err)
	}
	if err := tn.SetCountry("CI"); err != nil {
		t.Fatalf("setting the same country again is a no-op: %v", err)
	}
	if err := tn.SetCountry("SN"); err == nil {
		t.Fatalf("an existing country cannot be changed")
	}
	for _, bad := range []string{"", "C", "CIV", "c1"} {
		if err := (&Tenant{}).SetCountry(bad); err == nil {
			t.Errorf("%q must be refused", bad)
		}
	}
}

// The country fills the localization the agency has not set, and nothing else.
func TestTenant_SetCountry_FillsEmptyLocalization(t *testing.T) {
	tn := &Tenant{}
	if err := tn.SetCountry("CI"); err != nil {
		t.Fatal(err)
	}
	if l := tn.Localization; l.PrimaryLanguage != "fr" || l.Currency != "XOF" || l.Timezone != "Africa/Abidjan" {
		t.Fatalf("CI localization: %+v", l)
	}

	tn = &Tenant{Localization: Localization{PrimaryLanguage: "en", Timezone: "UTC"}}
	if err := tn.SetCountry("CM"); err != nil {
		t.Fatal(err)
	}
	if l := tn.Localization; l.PrimaryLanguage != "en" || l.Timezone != "UTC" || l.Currency != "XAF" {
		t.Fatalf("existing values must be kept, the rest filled: %+v", l)
	}

	tn = &Tenant{}
	if err := tn.SetCountry("ZZ"); err != nil {
		t.Fatal(err)
	}
	tn.ApplyLocalizationFallbacks()
	if l := tn.Localization; l.PrimaryLanguage != FallbackLanguage || l.Currency != FallbackCurrency || l.Timezone != "" {
		t.Fatalf("unknown country: platform fallbacks, no time zone: %+v", l)
	}
}

// A new agency carries no language, currency or time zone until its country
// (or the fallbacks) set them.
func TestNewTenantWithOptions_LocalizationStartsEmpty(t *testing.T) {
	tn, err := NewTenantWithOptions("Agence Test", "", AgencyTypeIndependent, CompanyInfo{LegalName: "Agence Test SARL"}, SubscriptionPlanStarter)
	if err != nil {
		t.Fatal(err)
	}
	if l := tn.Localization; l.PrimaryLanguage != "" || l.Currency != "" || l.Timezone != "" {
		t.Fatalf("expected empty localization, got %+v", l)
	}
}
