package domain

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

func historyAccount(t *testing.T, details string) *PartyAccount {
	t.Helper()
	pd, err := NewPartyAccount(sharedDomain.NewID(), sharedDomain.NewID(), HolderTypeOwner, sharedDomain.NewID(), "Awa",
		DestinationKindBankTransfer, sharedDomain.JSONRaw(details), false, "SGBCI", "XOF")
	require.NoError(t, err)
	return pd
}

func TestMaskTail(t *testing.T) {
	assert.Equal(t, "••••0008", MaskTail("003395090008"))
	assert.Equal(t, "••••0008", MaskTail("0033 9509 0008"), "spaces are dropped")
	assert.Equal(t, "••••", MaskTail("1234"))
	assert.Equal(t, "••", MaskTail("12"))
	assert.Equal(t, "", MaskTail(""))
}

func TestDiffPartyAccounts_NothingChanged(t *testing.T) {
	a := historyAccount(t, `{"bank_name":"SGBCI","account_number":"003395090008"}`)
	b := *a
	assert.Empty(t, DiffPartyAccounts(a, &b))
}

func TestDiffPartyAccounts_FieldsAndDetails(t *testing.T) {
	before := historyAccount(t, `{"bank_name":"SGBCI","account_number":"003395090008","account_name":"Awa","account_number_last4":"0008"}`)
	after := *before
	bankID := sharedDomain.NewID()
	after.Label = "Main"
	after.IsPrimary = true
	after.Purposes = []AccountPurpose{AccountPurposePayout, AccountPurposeCollection}
	after.Currency = "EUR"
	after.ShowOnDocuments = true
	after.Notes = "n"
	after.BankID = &bankID
	after.Details = sharedDomain.JSONRaw(`{"bank_name":"BICICI","account_number":"003395091234","account_name":"Awa","iban":"CI93CI0080111301134291200589"}`)

	changes := DiffPartyAccounts(before, &after)

	assert.Equal(t, FieldChange{From: "SGBCI", To: "Main"}, changes["label"])
	assert.Equal(t, FieldChange{From: false, To: true}, changes["is_primary"])
	assert.Equal(t, FieldChange{From: []string{"payout"}, To: []string{"collection", "payout"}}, changes["purposes"])
	assert.Equal(t, FieldChange{From: "XOF", To: "EUR"}, changes["currency"])
	assert.Equal(t, FieldChange{From: false, To: true}, changes["show_on_documents"])
	assert.Equal(t, FieldChange{From: "", To: "n"}, changes["notes"])
	assert.Equal(t, FieldChange{From: nil, To: bankID.String()}, changes["bank_id"])
	assert.Equal(t, FieldChange{From: "SGBCI", To: "BICICI"}, changes["bank_name"])
	assert.NotContains(t, changes, "account_name", "unchanged")
	assert.NotContains(t, changes, "account_number_last4", "derived, not a change")

	// Sensitive details are masked, never in clear.
	assert.Equal(t, FieldChange{From: "••••0008", To: "••••1234"}, changes["account_number"])
	assert.Equal(t, FieldChange{From: nil, To: "••••0589"}, changes["iban"])
	b, err := json.Marshal(changes)
	require.NoError(t, err)
	for _, secret := range []string{"003395090008", "003395091234", "CI93CI0080111301134291200589"} {
		assert.False(t, strings.Contains(string(b), secret), "%s must not appear in a change", secret)
	}
}

func TestDiffPartyAccounts_EveryDetailIsMaskedWhenSensitive(t *testing.T) {
	before := historyAccount(t, `{}`)
	after := *before
	after.Details = sharedDomain.JSONRaw(`{"account_number":"1111222233","iban":"FR761111222233","swift_code":"SGCIABCD","routing_number":"021000021","rib_key":"57"}`)
	changes := DiffPartyAccounts(before, &after)
	for _, k := range SensitiveDetailKeys {
		require.Contains(t, changes, k)
		to, _ := changes[k].To.(string)
		assert.True(t, strings.HasPrefix(to, "••"), "%s must be masked, got %q", k, to)
	}
	assert.Equal(t, "••", changes["rib_key"].To)
}

func TestDiffPartyAccounts_AbsentAndEmptyDetailAreTheSame(t *testing.T) {
	before := historyAccount(t, `{"bank_name":"SGBCI"}`)
	after := *before
	after.Details = sharedDomain.JSONRaw(`{"bank_name":"SGBCI","iban":""}`)
	assert.Empty(t, DiffPartyAccounts(before, &after))
}

func TestDiffPartyAccounts_NewAccountListsWhatItHas(t *testing.T) {
	after := historyAccount(t, `{"bank_name":"SGBCI","account_number":"003395090008"}`)
	changes := DiffPartyAccounts(nil, after)
	assert.Equal(t, FieldChange{From: nil, To: "••••0008"}, changes["account_number"])
	assert.Equal(t, FieldChange{From: nil, To: "SGBCI"}, changes["bank_name"])
	assert.NotContains(t, changes, "notes", "empty values are not listed on creation")
}

func TestPartyAccountSnapshot_NumberTail(t *testing.T) {
	cases := []struct {
		name    string
		kind    DestinationKind
		details string
		want    string
	}{
		{"bank transfer uses the account number", DestinationKindBankTransfer, `{"account_number":"003395090008","iban":"CI93CI0080111301134291200589"}`, "••••0008"},
		{"wire uses the account number", DestinationKindWireSwift, `{"account_number":"99887766"}`, "••••7766"},
		{"falls back to the IBAN", DestinationKindBankTransfer, `{"iban":"CI93CI0080111301134291200589"}`, "••••0589"},
		{"mobile money uses the phone", DestinationKindMobileMoney, `{"phone":"+2250700001234"}`, "••••1234"},
		{"cash pickup has none", DestinationKindCashPickup, `{"pickup_location":"Office"}`, ""},
		{"a phone is only a number for mobile money", DestinationKindOther, `{"phone":"+2250700001234"}`, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pd := historyAccount(t, c.details)
			pd.Kind = c.kind
			snap := pd.Snapshot()
			assert.Equal(t, pd.ID.String(), snap["id"])
			assert.Equal(t, string(c.kind), snap["kind"])
			assert.Equal(t, "SGBCI", snap["label"])
			assert.Equal(t, "XOF", snap["currency"])
			assert.Equal(t, false, snap["is_primary"])
			if c.want == "" {
				assert.NotContains(t, snap, "number_tail")
			} else {
				assert.Equal(t, c.want, snap["number_tail"])
			}
		})
	}
}

func TestKeepStoredNumbers(t *testing.T) {
	pd := &PartyAccount{Details: sharedDomain.JSONRaw(`{"account_number":"003395090008","iban":"CI93CI0920100900339509000874","rib_key":"74"}`)}
	in := map[string]interface{}{"account_number": "••••0008", "iban": "CI00NEW0000000000000001111", "rib_key": "••", "bank_name": "BNI"}

	out := pd.KeepStoredNumbers(in)
	assert.Equal(t, "003395090008", out["account_number"], "a masked value keeps the stored one")
	assert.Equal(t, "CI00NEW0000000000000001111", out["iban"], "a new value replaces it")
	assert.Equal(t, "74", out["rib_key"], "a short value masked in full")
	assert.Equal(t, "BNI", out["bank_name"])
	assert.Equal(t, "••••0008", in["account_number"], "the input is not modified")

	// Nothing stored (a new account): masked values are dropped.
	var none *PartyAccount
	out = none.KeepStoredNumbers(map[string]interface{}{"account_number": "••••0008", "iban": "CI93"})
	assert.NotContains(t, out, "account_number")
	assert.Equal(t, "CI93", out["iban"])
	assert.Nil(t, none.KeepStoredNumbers(nil))
}
