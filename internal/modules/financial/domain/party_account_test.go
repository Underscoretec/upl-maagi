package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── helpers ──────────────────────────────────────────────────────────────────

func newPDFixtureTenant() (sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) {
	return sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
}

// ─── BankTransfer kind ────────────────────────────────────────────────────────

func TestNewBankAccountDestination_Valid(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou Diallo",
		domain.BankAccountDetails{
			BankName:      "CBAO",
			AccountNumber: "12345678",
			AccountName:   "Amadou Diallo",
		},
		true, "XOF",
	)
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindBankTransfer, pd.Kind)
	assert.True(t, pd.IsPrimary)
	assert.True(t, pd.Active)
	assert.False(t, pd.Verified)
	assert.Contains(t, string(pd.Details), "CBAO")
}

func TestNewBankAccountDestination_MissingBankName(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou Diallo",
		domain.BankAccountDetails{
			AccountNumber: "12345678",
			AccountName:   "Amadou Diallo",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_bank_name")
}

func TestNewBankAccountDestination_MissingAccountNumber(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou Diallo",
		domain.BankAccountDetails{
			BankName:    "CBAO",
			AccountName: "Amadou Diallo",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_account_number")
}

func TestNewBankAccountDestination_MissingAccountName(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou Diallo",
		domain.BankAccountDetails{
			BankName:      "CBAO",
			AccountNumber: "12345678",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_account_name")
}

// ─── MobileMoney kind ─────────────────────────────────────────────────────────

func TestNewMobileMoneyDestination_Valid(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewMobileMoneyDestination(
		tenantID, createdBy,
		domain.HolderTypeVendor, payeeID, "Vendor Co",
		domain.MobileMoneyDetails{
			Provider:    "Orange Money",
			Phone:       "+221701234567",
			AccountName: "Vendor Co",
		},
		false, "XOF",
	)
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindMobileMoney, pd.Kind)
	assert.Contains(t, string(pd.Details), "Orange Money")
}

func TestNewMobileMoneyDestination_MissingProvider(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewMobileMoneyDestination(
		tenantID, createdBy,
		domain.HolderTypeVendor, payeeID, "Vendor",
		domain.MobileMoneyDetails{
			Phone:       "+221701234567",
			AccountName: "Vendor",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_provider")
}

func TestNewMobileMoneyDestination_MissingPhone(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewMobileMoneyDestination(
		tenantID, createdBy,
		domain.HolderTypeVendor, payeeID, "Vendor",
		domain.MobileMoneyDetails{
			Provider:    "Wave",
			AccountName: "Vendor",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_phone")
}

func TestNewMobileMoneyDestination_MissingAccountName(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewMobileMoneyDestination(
		tenantID, createdBy,
		domain.HolderTypeVendor, payeeID, "Vendor",
		domain.MobileMoneyDetails{
			Provider: "Wave",
			Phone:    "+221701234567",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_account_name")
}

// ─── CashPickup kind ──────────────────────────────────────────────────────────

func TestNewCashPickupDestination_Valid(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewCashPickupDestination(
		tenantID, createdBy,
		domain.HolderTypeRenter, payeeID, "Fatou Ba",
		domain.CashPickupDetails{
			PickupLocation: "Agency office",
			ContactName:    "Fatou Ba",
			ContactPhone:   "+221771234567",
		},
		false, "XOF",
	)
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindCashPickup, pd.Kind)
	assert.Contains(t, string(pd.Details), "Agency office")
}

func TestNewCashPickupDestination_MissingPickupLocation(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewCashPickupDestination(
		tenantID, createdBy,
		domain.HolderTypeRenter, payeeID, "Fatou",
		domain.CashPickupDetails{
			ContactName: "Fatou",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_pickup_location")
}

func TestNewCashPickupDestination_MissingContactName(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewCashPickupDestination(
		tenantID, createdBy,
		domain.HolderTypeRenter, payeeID, "Fatou",
		domain.CashPickupDetails{
			PickupLocation: "Agency",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_contact_name")
}

// ─── CheckToPayee kind ────────────────────────────────────────────────────────

func TestNewCheckToPayeeDestination_Valid(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewCheckToPayeeDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Moussa Sow",
		domain.CheckToPayeeDetails{
			PayableTo:      "Moussa Sow",
			MailingAddress: "123 Rue Thiong, Dakar",
		},
		false, "XOF",
	)
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindCheckToPayee, pd.Kind)
	assert.Contains(t, string(pd.Details), "Moussa Sow")
}

func TestNewCheckToPayeeDestination_MissingPayableTo(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewCheckToPayeeDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Moussa",
		domain.CheckToPayeeDetails{
			MailingAddress: "123 Rue",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_payable_to")
}

func TestNewCheckToPayeeDestination_MissingMailingAddress(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewCheckToPayeeDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Moussa",
		domain.CheckToPayeeDetails{
			PayableTo: "Moussa Sow",
		},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_mailing_address")
}

// ─── WireSwift kind ───────────────────────────────────────────────────────────

func TestNewWireSwiftDestination_Valid(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewWireSwiftDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Global Corp",
		domain.WireSwiftDetails{
			SwiftCode:     "CBAOSNDA",
			BankName:      "CBAO",
			AccountNumber: "987654321",
			AccountName:   "Global Corp",
		},
		false, "USD",
	)
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindWireSwift, pd.Kind)
	assert.Equal(t, "USD", pd.Currency)
	assert.Contains(t, string(pd.Details), "CBAOSNDA")
}

func TestNewWireSwiftDestination_MissingSwiftCode(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewWireSwiftDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Corp",
		domain.WireSwiftDetails{
			BankName:      "CBAO",
			AccountNumber: "123",
			AccountName:   "Corp",
		},
		false, "USD",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_swift_code")
}

func TestNewWireSwiftDestination_MissingBankName(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewWireSwiftDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Corp",
		domain.WireSwiftDetails{
			SwiftCode:     "CBAOSNDA",
			AccountNumber: "123",
			AccountName:   "Corp",
		},
		false, "USD",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_bank_name")
}

func TestNewWireSwiftDestination_MissingAccountNumber(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewWireSwiftDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Corp",
		domain.WireSwiftDetails{
			SwiftCode:   "CBAOSNDA",
			BankName:    "CBAO",
			AccountName: "Corp",
		},
		false, "USD",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_account_number")
}

func TestNewWireSwiftDestination_MissingAccountName(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewWireSwiftDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Corp",
		domain.WireSwiftDetails{
			SwiftCode:     "CBAOSNDA",
			BankName:      "CBAO",
			AccountNumber: "123",
		},
		false, "USD",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_account_name")
}

// ─── Other kind ───────────────────────────────────────────────────────────────

func TestNewOtherDestination_Valid(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewOtherDestination(
		tenantID, createdBy,
		domain.HolderTypeTaxAuthority, payeeID, "DGI Sénégal",
		domain.OtherDestinationDetails{
			Description: "Tax authority wire via treasury",
		},
		false, "XOF",
	)
	require.NoError(t, err)
	assert.Equal(t, domain.DestinationKindOther, pd.Kind)
	assert.Contains(t, string(pd.Details), "treasury")
}

func TestNewOtherDestination_MissingDescription(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewOtherDestination(
		tenantID, createdBy,
		domain.HolderTypeTaxAuthority, payeeID, "DGI",
		domain.OtherDestinationDetails{},
		false, "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "missing_description")
}

// ─── Generic constructor validation ──────────────────────────────────────────

func TestNewPartyAccount_InvalidKind(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewPartyAccount(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Someone",
		"carrier_pigeon",
		nil, false, "", "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_destination_kind")
}

func TestNewPartyAccount_InvalidHolderType(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	_, err := domain.NewPartyAccount(
		tenantID, createdBy,
		"alien", payeeID, "Someone",
		domain.DestinationKindBankTransfer,
		nil, false, "", "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_holder_type")
}

func TestNewPartyAccount_EmptyHolderID(t *testing.T) {
	tenantID := sharedDomain.NewID()
	createdBy := sharedDomain.NewID()
	_, err := domain.NewPartyAccount(
		tenantID, createdBy,
		domain.HolderTypeOwner, sharedDomain.ID{}, "Someone",
		domain.DestinationKindBankTransfer,
		nil, false, "", "XOF",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid_holder_id")
}

// ─── Holders and purposes ─────────────────────────────────────────────────────

func TestNewPartyAccount_AgencyAccountsCollect(t *testing.T) {
	tenantID, createdBy, _ := newPDFixtureTenant()
	pa, err := domain.NewBankAccountDestination(tenantID, createdBy,
		domain.HolderTypeAgency, tenantID, "Kouamé & Associés",
		domain.BankAccountDetails{BankName: "BICICI", AccountNumber: "000123456789", AccountName: "Kouamé & Associés",
			BankCode: "CI006", BranchCode: "01234", RIBKey: "12"},
		true, "XOF")
	require.NoError(t, err)
	assert.Equal(t, []domain.AccountPurpose{domain.AccountPurposeCollection}, pa.Purposes)
	assert.True(t, pa.HasPurpose(domain.AccountPurposeCollection))
	assert.False(t, pa.HasPurpose(domain.AccountPurposePayout), "the agency is never paid into its collection account")
	assert.Equal(t, "CI006", pa.DetailString("bank_code"))
	assert.Equal(t, "12", pa.DetailString("rib_key"))
	assert.Equal(t, "", pa.DetailString("missing"))
}

func TestNewPartyAccount_PayeeAccountsReceivePayouts(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	for _, h := range []domain.HolderType{domain.HolderTypeOwner, domain.HolderTypeVendor, domain.HolderTypeRenter, domain.HolderTypeTaxAuthority} {
		pa, err := domain.NewOtherDestination(tenantID, createdBy, h, payeeID, "Someone",
			domain.OtherDestinationDetails{Description: "x"}, false, "XOF")
		require.NoError(t, err, h)
		assert.Equal(t, []domain.AccountPurpose{domain.AccountPurposePayout}, pa.Purposes, h)
	}
}

func TestHolderTypeOf_MapsEveryPayeeType(t *testing.T) {
	for _, p := range []domain.PayeeType{domain.PayeeTypeOwner, domain.PayeeTypeVendor, domain.PayeeTypeRenter, domain.PayeeTypeTaxAuthority, domain.PayeeTypeOther} {
		assert.True(t, domain.IsValidHolderType(string(domain.HolderTypeOf(p))), p)
	}
	assert.False(t, domain.IsValidPayeeType(string(domain.HolderTypeAgency)), "the agency is not a payee")
}

// ─── MarkVerified ─────────────────────────────────────────────────────────────

func TestMarkVerified_SetsFields(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou",
		domain.BankAccountDetails{
			BankName:      "CBAO",
			AccountNumber: "123",
			AccountName:   "Amadou",
		},
		false, "XOF",
	)
	require.NoError(t, err)
	assert.False(t, pd.Verified)

	by := sharedDomain.NewID()
	at := time.Now().UTC().Add(-1 * time.Hour)
	pd.MarkVerified("bank_statement", at, by)

	assert.True(t, pd.Verified)
	require.NotNil(t, pd.VerifiedAt)
	assert.Equal(t, at.UTC(), pd.VerifiedAt.UTC())
	assert.Equal(t, by, *pd.VerifiedBy)
	assert.Equal(t, "bank_statement", pd.VerificationMethod)
}

func TestMarkVerified_IdempotentOnDoubleVerify(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou",
		domain.BankAccountDetails{
			BankName:      "CBAO",
			AccountNumber: "123",
			AccountName:   "Amadou",
		},
		false, "XOF",
	)
	require.NoError(t, err)

	by1 := sharedDomain.NewID()
	by2 := sharedDomain.NewID()
	at1 := time.Now().UTC().Add(-2 * time.Hour)
	at2 := time.Now().UTC().Add(-1 * time.Hour)

	pd.MarkVerified("bank_statement", at1, by1)
	assert.True(t, pd.Verified)

	// Second verify should succeed (no error) and update fields
	pd.MarkVerified("phone_call", at2, by2)
	assert.True(t, pd.Verified)
	assert.Equal(t, by2, *pd.VerifiedBy)
	assert.Equal(t, "phone_call", pd.VerificationMethod)
}

// ─── SoftDelete ───────────────────────────────────────────────────────────────

func TestSoftDelete_TogglesActive(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou",
		domain.BankAccountDetails{
			BankName:      "CBAO",
			AccountNumber: "123",
			AccountName:   "Amadou",
		},
		true, "XOF",
	)
	require.NoError(t, err)
	assert.True(t, pd.Active)

	by := sharedDomain.NewID()
	before := time.Now().UTC()
	pd.SoftDelete(by)

	assert.False(t, pd.Active)
	require.NotNil(t, pd.DeletedAt)
	require.NotNil(t, pd.DeletedBy)
	assert.Equal(t, by, *pd.DeletedBy)
	assert.False(t, pd.DeletedAt.Before(before))
}

// ─── Default currency fallback ────────────────────────────────────────────────

func TestNewPartyAccount_DefaultCurrencyXOF(t *testing.T) {
	tenantID, createdBy, payeeID := newPDFixtureTenant()
	pd, err := domain.NewBankAccountDestination(
		tenantID, createdBy,
		domain.HolderTypeOwner, payeeID, "Amadou",
		domain.BankAccountDetails{
			BankName:      "CBAO",
			AccountNumber: "123",
			AccountName:   "Amadou",
		},
		false, "", // empty currency → should default to XOF
	)
	require.NoError(t, err)
	assert.Equal(t, "XOF", pd.Currency)
}
