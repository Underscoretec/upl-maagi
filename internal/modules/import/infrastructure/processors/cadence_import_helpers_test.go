package processors

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
)

func TestCadenceTemplateFields_HasAllSixColumns(t *testing.T) {
	fields := CadenceTemplateFields()
	require.Len(t, fields, 6)

	want := map[string]bool{
		"payment_basis":                false,
		"payment_frequency":            false,
		"payment_due_day":              false,
		"payment_due_day_overflow":     false,
		"first_payment_prepaid_months": false,
		"first_payment_fee_codes":      false,
	}
	for _, f := range fields {
		_, ok := want[f.Name]
		require.True(t, ok, "unexpected field %s", f.Name)
		want[f.Name] = true
		assert.False(t, f.Required, "%s should not be Required (sparse override)", f.Name)
	}
	for k, seen := range want {
		assert.True(t, seen, "missing field %s", k)
	}
}

func TestParseCadenceOverride_AllEmpty_ReturnsNil(t *testing.T) {
	got := ParseCadenceOverride(map[string]string{
		"payment_basis":                "",
		"payment_frequency":            "",
		"payment_due_day":              "",
		"payment_due_day_overflow":     "",
		"first_payment_prepaid_months": "",
		"first_payment_fee_codes":      "",
		"some_other_column":            "ignored",
	})
	assert.Nil(t, got, "all-empty cadence columns must return nil (inherit tenant defaults)")
}

func TestParseCadenceOverride_FullPayload(t *testing.T) {
	got := ParseCadenceOverride(map[string]string{
		"payment_basis":                "advance",
		"payment_frequency":            "quarterly",
		"payment_due_day":              "15",
		"payment_due_day_overflow":     "clamp",
		"first_payment_prepaid_months": "2",
		"first_payment_fee_codes":      "agency_fee, registration_fee",
	})
	require.NotNil(t, got)
	require.NotNil(t, got.PaymentProfile)
	p := got.PaymentProfile
	assert.Equal(t, rentalDomain.BillingBasis("advance"), p.Basis)
	assert.Equal(t, rentalDomain.PaymentFrequency("quarterly"), p.Frequency)
	assert.Equal(t, 15, p.DueDay)
	assert.Equal(t, rentalDomain.DueDayOverflow("clamp"), p.DueDayOverflow)
	// DepositMonths is intentionally NOT in CSV anymore — operator sets the
	// existing security_deposit column with money instead; tenant policy
	// auto-fills lease.SecurityDeposit at creation time.
	assert.Equal(t, 0, p.FirstPayment.DepositMonths)
	require.NotNil(t, p.FirstPayment.PrepaidRentMonths)
	assert.Equal(t, 2, *p.FirstPayment.PrepaidRentMonths)
	// Whitespace around fee codes is trimmed.
	assert.Equal(t, []string{"agency_fee", "registration_fee"}, p.FirstPayment.FeeCodes)
}

func TestParseCadenceOverride_PartialOnlyDueDay(t *testing.T) {
	got := ParseCadenceOverride(map[string]string{
		"payment_due_day": "28",
	})
	require.NotNil(t, got)
	require.NotNil(t, got.PaymentProfile)
	assert.Equal(t, 28, got.PaymentProfile.DueDay)
	assert.Equal(t, rentalDomain.BillingBasis(""), got.PaymentProfile.Basis, "basis stays empty so the resolver inherits tenant default")
}

func TestValidateCadenceFields_HappyPath(t *testing.T) {
	errs := ValidateCadenceFields(7, map[string]string{
		"payment_basis":                "arrears",
		"payment_frequency":            "bimonthly",
		"payment_due_day":              "1",
		"payment_due_day_overflow":     "next_month",
		"first_payment_prepaid_months": "12",
		"first_payment_fee_codes":      "agency_fee",
	})
	assert.Empty(t, errs)
}

func TestValidateCadenceFields_SkipsEmptyValues(t *testing.T) {
	errs := ValidateCadenceFields(1, map[string]string{
		"payment_basis": "",
	})
	assert.Empty(t, errs)
}

func TestValidateCadenceFields_RejectsBadBasis(t *testing.T) {
	errs := ValidateCadenceFields(3, map[string]string{"payment_basis": "bogus"})
	require.Len(t, errs, 1)
	assert.Equal(t, 3, errs[0].Row)
	assert.Equal(t, "payment_basis", errs[0].Column)
	assert.Equal(t, "bogus", errs[0].Value)
}

func TestValidateCadenceFields_RejectsOutOfRangeDueDay(t *testing.T) {
	errs := ValidateCadenceFields(4, map[string]string{"payment_due_day": "32"})
	require.Len(t, errs, 1)
	assert.Equal(t, "payment_due_day", errs[0].Column)
}

func TestValidateCadenceFields_RejectsMalformedFeeCode(t *testing.T) {
	errs := ValidateCadenceFields(5, map[string]string{
		"first_payment_fee_codes": "agency_fee,Bad-Code",
	})
	require.Len(t, errs, 1)
	assert.Equal(t, "first_payment_fee_codes", errs[0].Column)
	assert.Equal(t, "Bad-Code", errs[0].Value)
}

func TestValidateCadenceFields_MultipleErrorsInOneRecord(t *testing.T) {
	errs := ValidateCadenceFields(8, map[string]string{
		"payment_basis":                "bogus",
		"payment_frequency":            "weekly",
		"payment_due_day":              "0",
		"first_payment_prepaid_months": "13",
	})
	require.Len(t, errs, 4, "expected one error per malformed field")
}

func TestValidateCadenceFields_NumericRangeAcceptsBoundaries(t *testing.T) {
	errs := ValidateCadenceFields(9, map[string]string{
		"payment_due_day":              "31",
		"first_payment_prepaid_months": "0",
	})
	assert.Empty(t, errs)
}
