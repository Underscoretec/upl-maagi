package dto

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
)

// The vendor API shows bank numbers masked, as payment destinations do.
func TestVendorToResponse_MasksBankNumbers(t *testing.T) {
	v := &domain.Vendor{DisplayName: "Ets Koné", BankDetails: &domain.VendorBankDetails{
		BankName: "SGBCI", AccountNumber: "003300014417", IBAN: "CI93 CI00 8011 1300 0144 17", RoutingCode: "01001", SwiftCode: "SGCICIAB", AccountHolder: "Ets Koné",
	}}
	r := VendorToResponse(v)
	require.NotNil(t, r.BankDetails)
	assert.Equal(t, "••••4417", r.BankDetails.AccountNumber)
	assert.Equal(t, "••••4417", r.BankDetails.IBAN)
	assert.Equal(t, "••••1001", r.BankDetails.RoutingCode)
	assert.Equal(t, "SGCICIAB", r.BankDetails.SwiftCode)
	assert.Equal(t, "SGBCI", r.BankDetails.BankName)
	assert.Equal(t, "Ets Koné", r.BankDetails.AccountHolder)

	v.BankDetails = &domain.VendorBankDetails{BankName: "SGBCI"}
	assert.Equal(t, "", VendorToResponse(v).BankDetails.AccountNumber, "nothing stays nothing")
}
