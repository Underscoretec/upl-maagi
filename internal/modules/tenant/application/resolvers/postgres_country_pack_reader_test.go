package resolvers

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakeTenantCountryReader struct {
	country string
	err     error
}

func (f fakeTenantCountryReader) GetCountry(_ context.Context, _ sharedDomain.ID) (string, error) {
	return f.country, f.err
}

type fakeProfileReader struct {
	profile *sharedDomain.RegulatoryProfile
	err     error
}

func (f fakeProfileReader) GetMostSpecificByCountry(_ context.Context, _ string) (*sharedDomain.RegulatoryProfile, error) {
	return f.profile, f.err
}

// ─── Fixtures ────────────────────────────────────────────────────────────────

func packWithFeeCatalog(t *testing.T) *sharedDomain.RegulatoryProfile {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"fee_catalog": []map[string]any{
			{
				"code":           "agency_fee",
				"translations":   map[string]string{"fr": "Frais d'agence"},
				"default_amount": "50000",
				"currency":       "XOF",
				"default_kind":   "fixed",
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal defaults: %v", err)
	}
	return &sharedDomain.RegulatoryProfile{
		ID:        "cote_d_ivoire",
		Name:      "Côte d'Ivoire",
		Countries: []string{"CI"},
		Config: sharedDomain.RegulatoryProfileConfig{
			Defaults: raw,
		},
		IsActive: true,
	}
}

// ─── Tests ────────────────────────────────────────────────────────────────────

func TestGetFeeCatalogForTenant_NoCountry_ReturnsNilWithoutError(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: ""},
		fakeProfileReader{},
	)
	got, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil (no L1 contribution), got %+v", got)
	}
}

func TestGetFeeCatalogForTenant_HappyPath(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: packWithFeeCatalog(t)},
	)
	got, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Code != "agency_fee" {
		t.Errorf("expected [agency_fee], got %+v", got)
	}
}

func TestGetFeeCatalogForTenant_PackNotFound_ReturnsNilWithoutError(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "ZZ"},
		fakeProfileReader{err: sharedDomain.ErrNotFound},
	)
	got, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestGetFeeCatalogForTenant_TenantReaderError_Propagates(t *testing.T) {
	sentinel := errors.New("db-down")
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{err: sentinel},
		fakeProfileReader{},
	)
	_, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestGetFeeCatalogForTenant_ProfileReaderNonNotFoundError_Propagates(t *testing.T) {
	sentinel := errors.New("profile-store-down")
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{err: sentinel},
	)
	_, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestGetFeeCatalogForTenant_PackHasNoDefaults_ReturnsNil(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			// Config.Defaults intentionally empty
		}},
	)
	got, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestGetFeeCatalogForTenant_PackHasDefaultsButNoFeeCatalog_ReturnsNil(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config: sharedDomain.RegulatoryProfileConfig{
				Defaults: json.RawMessage(`{"currency":"XOF"}`),
			},
		}},
	)
	got, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestGetFeeCatalogForTenant_MalformedDefaults_Errors(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config: sharedDomain.RegulatoryProfileConfig{
				Defaults: json.RawMessage(`not-json`),
			},
		}},
	)
	_, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatal("expected error from malformed JSONB, got nil")
	}
}

// ─── GetPaymentMethodsForTenant ──────────────────────────────────────────────

func packWithPaymentMethods(t *testing.T) *sharedDomain.RegulatoryProfile {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"payment_methods": []map[string]any{
			{
				"code":       "orange_money",
				"label_en":   "Orange Money",
				"label_fr":   "Orange Money",
				"sort_order": 40,
			},
			{
				"code":       "wave",
				"label_en":   "Wave",
				"label_fr":   "Wave",
				"sort_order": 60,
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal defaults: %v", err)
	}
	return &sharedDomain.RegulatoryProfile{
		ID:        "west_africa_default",
		Name:      "West Africa Default (OHADA)",
		Countries: []string{"CI", "SN"},
		Config: sharedDomain.RegulatoryProfileConfig{
			Defaults: raw,
		},
		IsActive: true,
	}
}

func TestGetPaymentMethodsForTenant_NoCountry_ReturnsNilWithoutError(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: ""},
		fakeProfileReader{},
	)
	got, err := r.GetPaymentMethodsForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil (no L1 contribution), got %+v", got)
	}
}

func TestGetPaymentMethodsForTenant_HappyPath(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: packWithPaymentMethods(t)},
	)
	got, err := r.GetPaymentMethodsForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 2 || got[0].Code != "orange_money" || got[1].Code != "wave" {
		t.Errorf("expected [orange_money, wave], got %+v", got)
	}
}

func TestGetPaymentMethodsForTenant_PackNotFound_ReturnsNilWithoutError(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "ZZ"},
		fakeProfileReader{err: sharedDomain.ErrNotFound},
	)
	got, err := r.GetPaymentMethodsForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestGetPaymentMethodsForTenant_PackHasDefaultsButNoPaymentMethods_ReturnsNil(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config: sharedDomain.RegulatoryProfileConfig{
				Defaults: json.RawMessage(`{"currency":"XOF"}`),
			},
		}},
	)
	got, err := r.GetPaymentMethodsForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestGetPaymentMethodsForTenant_MalformedDefaults_Errors(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config: sharedDomain.RegulatoryProfileConfig{
				Defaults: json.RawMessage(`not-json`),
			},
		}},
	)
	_, err := r.GetPaymentMethodsForTenant(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatal("expected error from malformed JSONB, got nil")
	}
}

// ─── GetDefaultCurrencyForTenant ─────────────────────────────────────────────
//
// The reader returns "" (not an error) when no L1 currency contributes —
// tenant has no country, no pack covers it, or the pack simply doesn't
// declare a top-level currency. CurrencyResolver then falls through to
// PlatformDefaultCurrency.

func TestGetDefaultCurrencyForTenant_NoCountry_ReturnsEmpty(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: ""},
		fakeProfileReader{},
	)
	got, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty (no L1 contribution), got %q", got)
	}
}

func TestGetDefaultCurrencyForTenant_HappyPath(t *testing.T) {
	// Pack declares currency at the top level of config.defaults — reader
	// returns it verbatim.
	raw, err := json.Marshal(map[string]any{"currency": "XOF"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		}},
	)
	got, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "XOF" {
		t.Errorf("got %q, want %q", got, "XOF")
	}
}

func TestGetDefaultCurrencyForTenant_FrancePack_ReturnsEUR(t *testing.T) {
	// Proves the reader doesn't hardcode any specific value — the pack's
	// declaration flows through.
	raw, err := json.Marshal(map[string]any{"currency": "EUR"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "FR"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "france",
			IsActive: true,
			Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		}},
	)
	got, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "EUR" {
		t.Errorf("got %q, want %q", got, "EUR")
	}
}

func TestGetDefaultCurrencyForTenant_PackNotFound_ReturnsEmpty(t *testing.T) {
	// Country configured but no pack covers it → treat as "no L1
	// contribution", not an error. Symmetric with GetFeeCatalogForTenant.
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "ZW"},
		fakeProfileReader{err: sharedDomain.ErrNotFound},
	)
	got, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestGetDefaultCurrencyForTenant_PackHasNoCurrency_ReturnsEmpty(t *testing.T) {
	// Pack has other defaults (fee catalog, etc.) but no top-level currency.
	raw, err := json.Marshal(map[string]any{"fee_catalog": []map[string]any{}})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		}},
	)
	got, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestGetDefaultCurrencyForTenant_TenantReaderError_Propagates(t *testing.T) {
	sentinel := errors.New("db-down")
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{err: sentinel},
		fakeProfileReader{},
	)
	_, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestGetDefaultCurrencyForTenant_ProfileReaderNonNotFoundError_Propagates(t *testing.T) {
	sentinel := errors.New("profile-store-down")
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{err: sentinel},
	)
	_, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestGetDefaultCurrencyForTenant_MalformedDefaults_Errors(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config: sharedDomain.RegulatoryProfileConfig{
				Defaults: json.RawMessage(`not-json`),
			},
		}},
	)
	_, err := r.GetDefaultCurrencyForTenant(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatal("expected error from malformed JSONB, got nil")
	}
}

// ─── GetDefaultDialCodeForTenant ─────────────────────────────────────────────
//
// Same "empty ⇒ no L1 contribution, not an error" semantics as the
// currency/fee-catalog readers. DialCodeResolver treats empty as
// "no default; frontend requires full E.164 from the user".

func TestGetDefaultDialCodeForTenant_NoCountry_ReturnsEmpty(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: ""},
		fakeProfileReader{},
	)
	got, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty (no L1 contribution), got %q", got)
	}
}

func TestGetDefaultDialCodeForTenant_HappyPath_CI(t *testing.T) {
	raw, err := json.Marshal(map[string]any{"default_dial_code": "+225"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		}},
	)
	got, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "+225" {
		t.Errorf("got %q, want %q", got, "+225")
	}
}

func TestGetDefaultDialCodeForTenant_FrancePack_ReturnsPlus33(t *testing.T) {
	// Parametricity check — reader doesn't hardcode +225.
	raw, err := json.Marshal(map[string]any{"default_dial_code": "+33"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "FR"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "france",
			IsActive: true,
			Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		}},
	)
	got, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "+33" {
		t.Errorf("got %q, want %q", got, "+33")
	}
}

func TestGetDefaultDialCodeForTenant_PackNotFound_ReturnsEmpty(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "ZW"},
		fakeProfileReader{err: sharedDomain.ErrNotFound},
	)
	got, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestGetDefaultDialCodeForTenant_PackHasNoDialCode_ReturnsEmpty(t *testing.T) {
	// Pack has other defaults but no default_dial_code.
	raw, err := json.Marshal(map[string]any{"currency": "XOF"})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		}},
	)
	got, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty, got %q", got)
	}
}

func TestGetDefaultDialCodeForTenant_TenantReaderError_Propagates(t *testing.T) {
	sentinel := errors.New("db-down")
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{err: sentinel},
		fakeProfileReader{},
	)
	_, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestGetDefaultDialCodeForTenant_ProfileReaderNonNotFoundError_Propagates(t *testing.T) {
	sentinel := errors.New("profile-store-down")
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{err: sentinel},
	)
	_, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
}

func TestGetDefaultDialCodeForTenant_MalformedDefaults_Errors(t *testing.T) {
	r := NewPostgresCountryPackReader(
		fakeTenantCountryReader{country: "CI"},
		fakeProfileReader{profile: &sharedDomain.RegulatoryProfile{
			ID:       "cote_d_ivoire",
			IsActive: true,
			Config: sharedDomain.RegulatoryProfileConfig{
				Defaults: json.RawMessage(`not-json`),
			},
		}},
	)
	_, err := r.GetDefaultDialCodeForTenant(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatal("expected error from malformed JSONB, got nil")
	}
}

func TestConstructor_NilTenantReader_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil tenants reader")
		}
	}()
	_ = NewPostgresCountryPackReader(nil, fakeProfileReader{})
}

func TestConstructor_NilProfileReader_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil profiles reader")
		}
	}()
	_ = NewPostgresCountryPackReader(fakeTenantCountryReader{}, nil)
}

// ─── CFG.v2: by-CODE readers (country first-invoice simulator) ──────────────────

func packWithPaymentProfile(t *testing.T) *sharedDomain.RegulatoryProfile {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"payment_profile": map[string]any{
			"basis":     "advance",
			"frequency": "monthly",
			"due_day":   5,
		},
	})
	if err != nil {
		t.Fatalf("marshal defaults: %v", err)
	}
	return &sharedDomain.RegulatoryProfile{
		ID: "CI", Name: "CI", Countries: []string{"CI"},
		Config:   sharedDomain.RegulatoryProfileConfig{Defaults: raw},
		IsActive: true,
	}
}

func TestGetFeeCatalogForCountry_HappyPath(t *testing.T) {
	r := NewPostgresCountryPackReader(fakeTenantCountryReader{}, fakeProfileReader{profile: packWithFeeCatalog(t)})
	got, err := r.GetFeeCatalogForCountry(context.Background(), "CI")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Code != "agency_fee" {
		t.Fatalf("expected the CI fee catalog, got %+v", got)
	}
}

func TestGetFeeCatalogForCountry_NotFound_ReturnsNilNoError(t *testing.T) {
	r := NewPostgresCountryPackReader(fakeTenantCountryReader{}, fakeProfileReader{err: sharedDomain.ErrNotFound})
	got, err := r.GetFeeCatalogForCountry(context.Background(), "ZZ")
	if err != nil || got != nil {
		t.Fatalf("expected (nil,nil) for an uncovered country, got (%+v, %v)", got, err)
	}
}

func TestGetFeeCatalogForCountry_EmptyCode_ReturnsNilNoError(t *testing.T) {
	r := NewPostgresCountryPackReader(fakeTenantCountryReader{}, fakeProfileReader{profile: packWithFeeCatalog(t)})
	got, err := r.GetFeeCatalogForCountry(context.Background(), "")
	if err != nil || got != nil {
		t.Fatalf("expected (nil,nil) for an empty code, got (%+v, %v)", got, err)
	}
}

func TestGetPaymentProfileForCountry_HappyPath(t *testing.T) {
	r := NewPostgresCountryPackReader(fakeTenantCountryReader{}, fakeProfileReader{profile: packWithPaymentProfile(t)})
	got, err := r.GetPaymentProfileForCountry(context.Background(), "CI")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got == nil || got.Basis != "advance" || got.DueDay != 5 {
		t.Fatalf("expected the CI payment profile, got %+v", got)
	}
}

// By-tenant delegates to by-code: same pack via GetCountry → identical result.
func TestGetFeeCatalogForTenant_DelegatesToByCode(t *testing.T) {
	r := NewPostgresCountryPackReader(fakeTenantCountryReader{country: "CI"}, fakeProfileReader{profile: packWithFeeCatalog(t)})
	byTenant, err := r.GetFeeCatalogForTenant(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	byCode, _ := r.GetFeeCatalogForCountry(context.Background(), "CI")
	if len(byTenant) != len(byCode) || (len(byTenant) == 1 && byTenant[0].Code != byCode[0].Code) {
		t.Fatalf("by-tenant %+v != by-code %+v", byTenant, byCode)
	}
}
