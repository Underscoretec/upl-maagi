package modules

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialDomain "maagi/internal/modules/financial/domain"
	ownerDomain "maagi/internal/modules/owner/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Owner accounts go through party accounts and come back unchanged, for
// every account type the owner screens offer.
func TestOwnerPartyAccounts_MappingRoundTrip(t *testing.T) {
	ownerID := sharedDomain.NewID()
	cases := []ownerDomain.OwnerFinancialAccount{
		{AccountType: "bank", BankName: "SGBCI", AccountNumber: "000111", AccountName: "Koffi", IBAN: "CI93", SwiftCode: "SGCICIAB", RoutingNumber: "CI008"},
		{AccountType: "mobile_money", BankName: "Orange Money", AccountNumber: "+2250707000000", AccountName: "Koffi"},
		{AccountType: "cash", BankName: "Agence Plateau", AccountName: "Koffi"},
		{AccountType: "other", BankName: "Western Union", AccountName: "Koffi"},
	}
	for _, in := range cases {
		in := in
		t.Run(in.AccountType, func(t *testing.T) {
			in.OwnerID = ownerID
			kind, details := partyDetails(&in)
			raw, err := json.Marshal(details)
			require.NoError(t, err)

			pa := &financialDomain.PartyAccount{
				HolderType: financialDomain.HolderTypeOwner, HolderID: ownerID, HolderName: "Koffi",
				Kind: kind, Details: sharedDomain.JSONRaw(raw), Active: true, Currency: "XOF",
			}
			out := ownerAccount(pa)
			assert.Equal(t, in.AccountType, out.AccountType)
			assert.Equal(t, in.BankName, out.BankName)
			assert.Equal(t, in.AccountNumber, out.AccountNumber)
			assert.Equal(t, in.AccountName, out.AccountName)
			assert.Equal(t, in.IBAN, out.IBAN)
			assert.Equal(t, in.SwiftCode, out.SwiftCode)
			assert.Equal(t, in.RoutingNumber, out.RoutingNumber)
			assert.Equal(t, ownerID, out.OwnerID)
			assert.True(t, out.IsActive)
		})
	}
}

// Before the financial service is wired every call fails instead of acting
// on nothing.
func TestOwnerPartyAccounts_UnwiredFails(t *testing.T) {
	a := NewOwnerPartyAccounts()
	_, err := a.FindByOwner(context.Background(), sharedDomain.NewID())
	require.Error(t, err)
	err = a.Create(context.Background(), &ownerDomain.OwnerFinancialAccount{OwnerID: sharedDomain.NewID()})
	require.Error(t, err)
}
