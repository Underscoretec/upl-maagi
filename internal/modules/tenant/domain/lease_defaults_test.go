package domain

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ─── CatalogFee.Validate ─────────────────────────────────────────────────────

func TestCatalogFee_Validate_HappyPath(t *testing.T) {
	fee := CatalogFee{
		Code:          "agency_fee",
		Translations:  map[string]string{"fr": "Frais d'agence", "en": "Agency fee"},
		DefaultAmount: "50000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	assert.NoError(t, fee.Validate())
}

func TestCatalogFee_Validate_PercentKind(t *testing.T) {
	fee := CatalogFee{
		Code:          "commission",
		Translations:  map[string]string{"fr": "Commission"},
		DefaultAmount: "10000",
		Currency:      "XOF",
		DefaultKind:   "percent_of_monthly_rent",
	}
	assert.NoError(t, fee.Validate())
}

func TestCatalogFee_Validate_InvalidCode(t *testing.T) {
	cases := []struct {
		name string
		code string
	}{
		{"uppercase", "AgencyFee"},
		{"starts with digit", "1fee"},
		{"too short", "ab"},
		{"has space", "agency fee"},
		{"has dash", "agency-fee"},
		{"empty", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fee := CatalogFee{
				Code:          tc.code,
				Translations:  map[string]string{"en": "Test"},
				DefaultAmount: "100",
				Currency:      "XOF",
				DefaultKind:   "fixed",
			}
			assert.Error(t, fee.Validate(), "code %q should be invalid", tc.code)
		})
	}
}

func TestCatalogFee_Validate_ValidCodes(t *testing.T) {
	cases := []string{
		"agency_fee",
		"registration_fee",
		"abc",
		"fee123",
		"x_y_z_123",
	}
	for _, code := range cases {
		t.Run(code, func(t *testing.T) {
			fee := CatalogFee{
				Code:          code,
				Translations:  map[string]string{"en": "Test fee"},
				DefaultAmount: "5000",
				Currency:      "XOF",
				DefaultKind:   "fixed",
			}
			assert.NoError(t, fee.Validate(), "code %q should be valid", code)
		})
	}
}

func TestCatalogFee_Validate_MissingTranslations(t *testing.T) {
	fee := CatalogFee{
		Code:          "agency_fee",
		Translations:  map[string]string{},
		DefaultAmount: "50000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	assert.Error(t, fee.Validate())
}

func TestCatalogFee_Validate_OtherLocaleOnly_Rejected(t *testing.T) {
	fee := CatalogFee{
		Code:          "agency_fee",
		Translations:  map[string]string{"de": "Agenturgebühr"},
		DefaultAmount: "50000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	// No "en" or "fr" key — should fail.
	assert.Error(t, fee.Validate())
}

func TestCatalogFee_Validate_OnlyFrTranslation_OK(t *testing.T) {
	fee := CatalogFee{
		Code:          "agency_fee",
		Translations:  map[string]string{"fr": "Frais d'agence"},
		DefaultAmount: "50000",
		Currency:      "XOF",
		DefaultKind:   "fixed",
	}
	assert.NoError(t, fee.Validate())
}

func TestCatalogFee_Validate_InvalidAmount(t *testing.T) {
	cases := []string{"", "abc", "-100", "1e5", "12.34.56"}
	for _, amt := range cases {
		t.Run("amount="+amt, func(t *testing.T) {
			fee := CatalogFee{
				Code:          "agency_fee",
				Translations:  map[string]string{"en": "Fee"},
				DefaultAmount: amt,
				Currency:      "XOF",
				DefaultKind:   "fixed",
			}
			assert.Error(t, fee.Validate())
		})
	}
}

func TestCatalogFee_Validate_ValidDecimalAmount(t *testing.T) {
	fee := CatalogFee{
		Code:          "agency_fee",
		Translations:  map[string]string{"en": "Fee"},
		DefaultAmount: "50000.50",
		Currency:      "USD",
		DefaultKind:   "fixed",
	}
	assert.NoError(t, fee.Validate())
}

func TestCatalogFee_Validate_InvalidCurrency(t *testing.T) {
	cases := []struct {
		name     string
		currency string
	}{
		{"empty", ""},
		{"two chars", "EU"},
		{"four chars", "EURO"},
		{"lowercase", "xof"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fee := CatalogFee{
				Code:          "agency_fee",
				Translations:  map[string]string{"en": "Fee"},
				DefaultAmount: "100",
				Currency:      tc.currency,
				DefaultKind:   "fixed",
			}
			assert.Error(t, fee.Validate())
		})
	}
}

func TestCatalogFee_Validate_InvalidKind(t *testing.T) {
	fee := CatalogFee{
		Code:          "agency_fee",
		Translations:  map[string]string{"en": "Fee"},
		DefaultAmount: "100",
		Currency:      "XOF",
		DefaultKind:   "per_unit",
	}
	assert.Error(t, fee.Validate())
}

// ─── LeaseDefaults.ValidateFeeCatalog ────────────────────────────────────────

func TestLeaseDefaults_ValidateFeeCatalog_DuplicateCodes(t *testing.T) {
	ld := LeaseDefaults{
		FeeCatalog: []CatalogFee{
			{Code: "agency_fee", Translations: map[string]string{"en": "A"}, DefaultAmount: "100", Currency: "XOF", DefaultKind: "fixed"},
			{Code: "agency_fee", Translations: map[string]string{"en": "B"}, DefaultAmount: "200", Currency: "XOF", DefaultKind: "fixed"},
		},
	}
	assert.Error(t, ld.ValidateFeeCatalog(), "duplicate codes must be rejected")
}

func TestLeaseDefaults_ValidateFeeCatalog_Valid(t *testing.T) {
	ld := LeaseDefaults{
		FeeCatalog: []CatalogFee{
			{Code: "agency_fee", Translations: map[string]string{"fr": "Frais"}, DefaultAmount: "50000", Currency: "XOF", DefaultKind: "fixed"},
			{Code: "notary_fee", Translations: map[string]string{"en": "Notary"}, DefaultAmount: "30000", Currency: "XOF", DefaultKind: "fixed"},
		},
	}
	assert.NoError(t, ld.ValidateFeeCatalog())
}

func TestLeaseDefaults_ValidateFeeCatalog_Empty(t *testing.T) {
	ld := LeaseDefaults{}
	assert.NoError(t, ld.ValidateFeeCatalog(), "empty catalog is valid")
}

// ─── LeaseDefaults.LookupFee ─────────────────────────────────────────────────

func TestLeaseDefaults_LookupFee_Found(t *testing.T) {
	ld := LeaseDefaults{
		FeeCatalog: []CatalogFee{
			{Code: "agency_fee", Translations: map[string]string{"en": "Agency"}, DefaultAmount: "50000", Currency: "XOF", DefaultKind: "fixed"},
			{Code: "notary_fee", Translations: map[string]string{"en": "Notary"}, DefaultAmount: "30000", Currency: "XOF", DefaultKind: "fixed"},
		},
	}
	fee, err := ld.LookupFee("agency_fee")
	require.NoError(t, err)
	assert.Equal(t, "agency_fee", fee.Code)
	assert.Equal(t, "50000", fee.DefaultAmount)
}

func TestLeaseDefaults_LookupFee_NotFound(t *testing.T) {
	ld := LeaseDefaults{
		FeeCatalog: []CatalogFee{
			{Code: "agency_fee", Translations: map[string]string{"en": "Agency"}, DefaultAmount: "50000", Currency: "XOF", DefaultKind: "fixed"},
		},
	}
	_, err := ld.LookupFee("unknown_code")
	require.Error(t, err)
}

// ─── DefaultFeeCatalog ───────────────────────────────────────────────────────

func TestDefaultFeeCatalog_HasThreeEntries(t *testing.T) {
	catalog := DefaultFeeCatalog()
	assert.Len(t, catalog, 3)
}

func TestDefaultFeeCatalog_AllEntriesValid(t *testing.T) {
	for _, fee := range DefaultFeeCatalog() {
		t.Run(fee.Code, func(t *testing.T) {
			assert.NoError(t, fee.Validate())
		})
	}
}

func TestDefaultFeeCatalog_ExpectedCodes(t *testing.T) {
	catalog := DefaultFeeCatalog()
	codes := make([]string, len(catalog))
	for i, fee := range catalog {
		codes[i] = fee.Code
	}
	assert.Contains(t, codes, "agency_fee")
	assert.Contains(t, codes, "registration_fee")
	assert.Contains(t, codes, "notary_fee")
}

func TestDefaultFeeCatalog_HasBothLocales(t *testing.T) {
	for _, fee := range DefaultFeeCatalog() {
		t.Run(fee.Code, func(t *testing.T) {
			_, hasFR := fee.Translations["fr"]
			_, hasEN := fee.Translations["en"]
			assert.True(t, hasFR, "missing fr translation")
			assert.True(t, hasEN, "missing en translation")
		})
	}
}
