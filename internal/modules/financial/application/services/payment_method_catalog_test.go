package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

// minimalCatalogYAML is the smallest valid YAML accepted by LoadFromYAML.
const minimalCatalogYAML = `
payment_methods:
  - code: cash
    label_en: Cash
    label_fr: Espèces
    sort_order: 10
    regions: []
`

// west africa catalog used across multiple test cases.
const westAfricaCatalogYAML = `
payment_methods:
  - code: cash
    label_en: Cash
    label_fr: Espèces
    sort_order: 10
    regions: []
  - code: bank_deposit
    label_en: Bank Deposit
    label_fr: Versement Bancaire
    sort_order: 30
    regions: []
  - code: moov_money
    label_en: Moov Money
    label_fr: Moov Money
    sort_order: 50
    regions: [west_africa]
  - code: orange_money
    label_en: Orange Money
    label_fr: Orange Money
    sort_order: 40
    regions: [west_africa]
`

// newCatalogFromYAML is a test helper that loads a catalog from a YAML string
// and fails the test immediately if the load returns an error.
func newCatalogFromYAML(t *testing.T, raw string) *PaymentMethodCatalog {
	t.Helper()
	c := &PaymentMethodCatalog{}
	require.NoError(t, c.LoadFromYAML([]byte(raw)))
	return c
}

// TestCatalog_LoadsAllPlatformDefaults verifies that the embedded YAML
// contains exactly the 10 platform-default payment method codes.
func TestCatalog_LoadsAllPlatformDefaults(t *testing.T) {
	c, err := NewPaymentMethodCatalog()
	require.NoError(t, err)

	expectedCodes := []string{
		"cash",
		"bank_transfer",
		"bank_deposit",
		"orange_money",
		"moov_money",
		"wave",
		"mtn_momo",
		"pispi",
		"check",
		"card",
		"other",
	}

	for _, code := range expectedCodes {
		_, ok := c.Lookup(code)
		assert.True(t, ok, "expected code %q to be in the catalog", code)
	}

	assert.Len(t, c.index, 11, "catalog should contain exactly 11 platform defaults")
}

// TestCatalog_IsValid_UniversalMethod_AnyTenant verifies that a method with
// empty Regions is valid regardless of the tenant's regulatory profile,
// including when the profile is empty.
func TestCatalog_IsValid_UniversalMethod_AnyTenant(t *testing.T) {
	c := newCatalogFromYAML(t, westAfricaCatalogYAML)

	// bank_deposit has regions: [] — must be valid for any profile.
	assert.True(t, c.IsValid("bank_deposit", "west_africa"), "universal method valid for west_africa")
	assert.True(t, c.IsValid("bank_deposit", "european_union"), "universal method valid for european_union")
	assert.True(t, c.IsValid("bank_deposit", ""), "universal method valid for empty profile")
}

// TestCatalog_IsValid_RegionalMethod_MatchingTenant verifies that a regional
// method is valid when the tenant's profile is in the method's Regions list.
func TestCatalog_IsValid_RegionalMethod_MatchingTenant(t *testing.T) {
	c := newCatalogFromYAML(t, westAfricaCatalogYAML)

	assert.True(t, c.IsValid("moov_money", "west_africa"))
}

// TestCatalog_IsValid_RegionalMethod_NonMatchingTenant verifies that a regional
// method is rejected when the tenant's profile is not in the Regions list.
func TestCatalog_IsValid_RegionalMethod_NonMatchingTenant(t *testing.T) {
	c := newCatalogFromYAML(t, westAfricaCatalogYAML)

	assert.False(t, c.IsValid("moov_money", "european_union"))
}

// TestCatalog_IsValid_RegionalMethod_NoTenantProfile verifies the safe default:
// regional methods are NOT available to tenants without a known profile.
func TestCatalog_IsValid_RegionalMethod_NoTenantProfile(t *testing.T) {
	c := newCatalogFromYAML(t, westAfricaCatalogYAML)

	assert.False(t, c.IsValid("moov_money", ""), "regional method must be invalid for empty profile")
}

// TestCatalog_IsValid_UnknownCode verifies that a code not present in the
// catalog is always invalid regardless of the regulatory profile.
func TestCatalog_IsValid_UnknownCode(t *testing.T) {
	c := newCatalogFromYAML(t, westAfricaCatalogYAML)

	assert.False(t, c.IsValid("widget_money", "west_africa"))
	assert.False(t, c.IsValid("widget_money", ""))
}

// TestCatalog_Lookup_ReturnsDescriptor verifies that Lookup returns the full
// descriptor for a known code and false for an unknown one.
func TestCatalog_Lookup_ReturnsDescriptor(t *testing.T) {
	c, err := NewPaymentMethodCatalog()
	require.NoError(t, err)

	d, ok := c.Lookup("bank_deposit")
	require.True(t, ok, "bank_deposit must be found")
	assert.Equal(t, "bank_deposit", d.Code)
	assert.Equal(t, "Bank Deposit", d.LabelEN)
	assert.Equal(t, "Versement Bancaire", d.LabelFR)
	assert.Equal(t, 30, d.SortOrder)
	assert.Empty(t, d.Regions, "bank_deposit should have no regional restriction")

	_, ok = c.Lookup("nonexistent_method")
	assert.False(t, ok, "unknown code must return false")
}

// TestCatalog_ListForTenant_SortedAndFiltered verifies that ListForTenant
// returns only the methods available to the given profile, in ascending
// SortOrder order.
func TestCatalog_ListForTenant_SortedAndFiltered(t *testing.T) {
	c := newCatalogFromYAML(t, westAfricaCatalogYAML)
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	// west_africa tenant should see all 4 methods (2 universal + 2 regional).
	waResults, err := c.ListForTenant(ctx, tenantID, "west_africa")
	require.NoError(t, err)
	require.Len(t, waResults, 4)

	// Assert ascending SortOrder.
	for i := 1; i < len(waResults); i++ {
		assert.LessOrEqual(t, waResults[i-1].SortOrder, waResults[i].SortOrder,
			"results must be sorted by SortOrder")
	}

	codes := make([]string, len(waResults))
	for i, r := range waResults {
		codes[i] = r.Code
	}
	assert.Contains(t, codes, "moov_money")
	assert.Contains(t, codes, "orange_money")
	assert.Contains(t, codes, "cash")
	assert.Contains(t, codes, "bank_deposit")

	// An unknown profile should see only universal methods (cash, bank_deposit).
	unknownResults, err := c.ListForTenant(ctx, sharedDomain.NewID(), "")
	require.NoError(t, err)
	require.Len(t, unknownResults, 2, "empty profile should return only universal methods")
}

// ============================================================================
// Wave 1 — SettlesAsync / IsSynchronous catalog tests
// ============================================================================

// asyncCatalogYAML is a minimal catalog that exercises both sync and async
// methods without touching the embedded production YAML (which may grow over
// time and make hardcoded expectations brittle).
const asyncCatalogYAML = `
payment_methods:
  - code: cash
    label_en: Cash
    label_fr: Espèces
    sort_order: 10
    regions: []
    # settles_async omitted — Go zero value (false) means synchronous

  - code: mobile_money
    label_en: Mobile Money
    label_fr: Mobile Money
    sort_order: 20
    regions: []
    settles_async: false         # explicit sync

  - code: credit_card
    label_en: Credit Card
    label_fr: Carte de Crédit
    sort_order: 30
    regions: []
    settles_async: false         # auth+capture is final for our purposes

  - code: debit_card
    label_en: Debit Card
    label_fr: Carte de Débit
    sort_order: 40
    regions: []
    settles_async: false         # PIN-debit captures funds immediately

  - code: check
    label_en: Check
    label_fr: Chèque
    sort_order: 80
    regions: []
    settles_async: true

  - code: bank_transfer
    label_en: Bank Transfer
    label_fr: Virement Bancaire
    sort_order: 20
    regions: []
    settles_async: true

  - code: bank_deposit
    label_en: Bank Deposit
    label_fr: Versement Bancaire
    sort_order: 30
    regions: []
    settles_async: true
`

// TestPaymentMethod_IsSynchronous_DefaultsTrue verifies that a method with no
// explicit settles_async entry (Go zero value false) is treated as synchronous.
func TestPaymentMethod_IsSynchronous_DefaultsTrue(t *testing.T) {
	c := newCatalogFromYAML(t, asyncCatalogYAML)

	d, ok := c.Lookup("cash")
	require.True(t, ok)
	assert.False(t, d.SettlesAsync, "cash must have SettlesAsync=false (default)")
	assert.True(t, d.IsSynchronous(), "cash must be synchronous")
}

// TestPaymentMethod_CheckBankTransferBankDeposit_AreAsync verifies that the
// three async payment methods have settles_async=true and IsSynchronous()=false.
func TestPaymentMethod_CheckBankTransferBankDeposit_AreAsync(t *testing.T) {
	c := newCatalogFromYAML(t, asyncCatalogYAML)

	for _, code := range []string{"check", "bank_transfer", "bank_deposit"} {
		d, ok := c.Lookup(code)
		require.True(t, ok, "expected %q in catalog", code)
		assert.True(t, d.SettlesAsync, "%q must have SettlesAsync=true", code)
		assert.False(t, d.IsSynchronous(), "%q must not be synchronous", code)
	}
}

// TestPaymentMethod_CashMobileMoneyCards_AreSynchronous verifies that cash,
// mobile_money, credit_card, and debit_card are all synchronous methods.
func TestPaymentMethod_CashMobileMoneyCards_AreSynchronous(t *testing.T) {
	c := newCatalogFromYAML(t, asyncCatalogYAML)

	for _, code := range []string{"cash", "mobile_money", "credit_card", "debit_card"} {
		d, ok := c.Lookup(code)
		require.True(t, ok, "expected %q in catalog", code)
		assert.False(t, d.SettlesAsync, "%q must have SettlesAsync=false", code)
		assert.True(t, d.IsSynchronous(), "%q must be synchronous", code)
	}
}

// TestProductionCatalog_AsyncMethods verifies that the embedded production
// YAML correctly flags check, bank_transfer, and bank_deposit as async.
func TestProductionCatalog_AsyncMethods(t *testing.T) {
	c, err := NewPaymentMethodCatalog()
	require.NoError(t, err)

	for _, code := range []string{"check", "bank_transfer", "bank_deposit"} {
		d, ok := c.Lookup(code)
		require.True(t, ok, "expected %q in embedded catalog", code)
		assert.True(t, d.SettlesAsync, "embedded catalog: %q must be async", code)
		assert.False(t, d.IsSynchronous(), "embedded catalog: %q must not be synchronous", code)
	}
}

// TestProductionCatalog_SyncMethods verifies that cash and card in the
// embedded production YAML are synchronous.
func TestProductionCatalog_SyncMethods(t *testing.T) {
	c, err := NewPaymentMethodCatalog()
	require.NoError(t, err)

	for _, code := range []string{"cash", "card"} {
		d, ok := c.Lookup(code)
		require.True(t, ok, "expected %q in embedded catalog", code)
		assert.False(t, d.SettlesAsync, "embedded catalog: %q must be synchronous", code)
		assert.True(t, d.IsSynchronous(), "embedded catalog: %q must be synchronous", code)
	}
}

// TestCatalog_LoadFromYAML_RejectsMalformed verifies that LoadFromYAML returns
// a non-nil error when given structurally invalid YAML.
func TestCatalog_LoadFromYAML_RejectsMalformed(t *testing.T) {
	c := &PaymentMethodCatalog{}

	// Structurally invalid YAML (tab where spaces expected, unclosed bracket).
	err := c.LoadFromYAML([]byte("payment_methods:\n\t- bad"))
	assert.Error(t, err, "malformed YAML must return an error")

	// Empty input.
	err = c.LoadFromYAML([]byte(""))
	assert.Error(t, err, "empty YAML must return an error")

	// Valid YAML syntax but no methods.
	err = c.LoadFromYAML([]byte("payment_methods: []"))
	assert.Error(t, err, "empty methods list must return an error")
}
