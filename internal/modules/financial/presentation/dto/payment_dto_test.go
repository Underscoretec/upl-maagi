package dto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// newCatalog returns a real PaymentMethodCatalog loaded from the embedded YAML.
// The YAML embed makes this trivially testable — no fixture file is required.
func newCatalog(t *testing.T) *services.PaymentMethodCatalog {
	t.Helper()
	cat, err := services.NewPaymentMethodCatalog()
	require.NoError(t, err, "catalog must load from embedded YAML")
	return cat
}

// TestParsePaymentMethod_BankDeposit verifies that bank_deposit is accepted for
// any tenant regulatory profile (it is a universal method in the catalog).
func TestParsePaymentMethod_BankDeposit(t *testing.T) {
	cat := newCatalog(t)

	for _, profile := range []string{"", "west_africa", "european_union", "some_unknown"} {
		t.Run("profile="+profile, func(t *testing.T) {
			got, err := ParsePaymentMethod("bank_deposit", profile, cat)
			require.NoError(t, err,
				"bank_deposit is universal and must be accepted for any regulatory profile")
			assert.Equal(t, domain.PaymentMethodBankDeposit, got,
				"the returned value must round-trip as the domain constant")
		})
	}
}

// TestParsePaymentMethod_MoovMoney_WestAfrica verifies that moov_money is
// accepted for the west_africa regulatory profile.
func TestParsePaymentMethod_MoovMoney_WestAfrica(t *testing.T) {
	cat := newCatalog(t)
	got, err := ParsePaymentMethod("moov_money", "west_africa", cat)
	require.NoError(t, err,
		"moov_money must be accepted for west_africa tenants (CI customer requirement)")
	assert.Equal(t, domain.PaymentMethodMoovMoney, got)
}

// TestParsePaymentMethod_MoovMoney_NonWestAfrica_Rejected verifies that
// moov_money is rejected for tenants outside the west_africa profile.
func TestParsePaymentMethod_MoovMoney_NonWestAfrica_Rejected(t *testing.T) {
	cat := newCatalog(t)

	for _, profile := range []string{"", "european_union", "north_america"} {
		t.Run("profile="+profile, func(t *testing.T) {
			_, err := ParsePaymentMethod("moov_money", profile, cat)
			require.Error(t, err,
				"moov_money is regional (west_africa only) and must be rejected for other profiles")

			// Verify the error type is the standard invalid_payment_method code
			var domErr *sharedDomain.DomainError
			if assert.ErrorAs(t, err, &domErr) {
				assert.Equal(t, "invalid_payment_method", domErr.Type)
			}
		})
	}
}

// TestParsePaymentMethod_KnownValues_StillAccepted is a guardrail table test
// that asserts every platform-default method is accepted with an appropriate
// regulatory profile. It pins the catalog shape so a future YAML change
// that accidentally drops a method is caught here.
func TestParsePaymentMethod_KnownValues_StillAccepted(t *testing.T) {
	cat := newCatalog(t)

	cases := []struct {
		method  string
		profile string
	}{
		// Universal methods — accepted for any profile
		{"cash", ""},
		{"bank_transfer", ""},
		{"bank_deposit", ""},
		{"check", ""},
		{"card", ""},
		// Regional (west_africa) methods — must be accepted with the matching profile
		{"orange_money", "west_africa"},
		{"moov_money", "west_africa"},
		{"wave", "west_africa"},
		{"mtn_momo", "west_africa"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.method+"/"+tc.profile, func(t *testing.T) {
			got, err := ParsePaymentMethod(tc.method, tc.profile, cat)
			assert.NoError(t, err, "%q must be a valid payment method for profile %q", tc.method, tc.profile)
			assert.Equal(t, domain.PaymentMethod(tc.method), got,
				"the returned domain.PaymentMethod must match the input code")
		})
	}
}

// TestParsePaymentMethod_UnknownCode_Rejected verifies that an arbitrary code
// not in the catalog is rejected with the standard invalid_payment_method error.
func TestParsePaymentMethod_UnknownCode_Rejected(t *testing.T) {
	cat := newCatalog(t)

	_, err := ParsePaymentMethod("widget_money", "west_africa", cat)
	require.Error(t, err, "an unrecognised payment method code must be rejected")
	assert.Contains(t, err.Error(), "widget_money",
		"the error message should include the rejected code for diagnostics")
}
