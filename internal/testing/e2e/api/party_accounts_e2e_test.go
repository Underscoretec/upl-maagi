package api_test

// Owner bank accounts and payout destinations against a running API
// (financial.party_accounts). Uses the agency of the signed-in user
// (E2E_EMAIL) and its first owner; creates one account and deletes it.
//
//   E2E_EMAIL=admin@kcra.com ./internal/testing/e2e/api/run.sh -run TestPartyAccounts
//
// E2E_OTHER_AGENCY_EMAIL (optional): an admin of another agency; when set,
// the test also checks that agency gets 404 on every route for this owner
// and account, and that nothing changes.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

type e2eBankAccount struct {
	ID       string `json:"id"`
	BankName string `json:"bank_name"`
}

func listOwnerAccounts(t *testing.T, c *testClient, ownerID string) []e2eBankAccount {
	t.Helper()
	status, body := c.get(t, "/owners/"+ownerID+"/bank-accounts")
	if status != http.StatusOK {
		t.Fatalf("list owner accounts: %d: %s", status, truncate(body, 300))
	}
	var accounts []e2eBankAccount
	mustDecodeData(t, mustDecodeEnvelope(t, body), &accounts)
	return accounts
}

// payoutDestination returns the owner's destination with this id as the
// Payment Center lists it, or nil.
func payoutDestination(t *testing.T, c *testClient, ownerID, id string) map[string]interface{} {
	t.Helper()
	status, body := c.get(t, "/payment-destinations?payee_type=owner&payee_id="+ownerID)
	if status != http.StatusOK {
		t.Fatalf("list destinations: %d: %s", status, truncate(body, 300))
	}
	env := mustDecodeEnvelope(t, body)
	var items []map[string]interface{}
	if err := json.Unmarshal(env.Data, &items); err != nil {
		var wrapped struct {
			Items []map[string]interface{} `json:"items"`
		}
		mustDecodeData(t, env, &wrapped)
		items = wrapped.Items
	}
	for _, d := range items {
		if d["id"] == id {
			return d
		}
	}
	return nil
}

func TestPartyAccounts_OwnerAccountIsThePayoutDestination(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("the agency has no owners")
	}
	number := fmt.Sprintf("E2E%d", time.Now().UnixNano())

	status, body := c.post(t, "/owners/"+ownerID+"/bank-accounts", fmt.Sprintf(
		`{"account_holder_name":"E2E Holder","bank_name":"SGBCI","account_number":%q}`, number))
	if status != http.StatusCreated {
		t.Fatalf("create: %d: %s", status, truncate(body, 300))
	}
	var created e2eBankAccount
	mustDecodeData(t, mustDecodeEnvelope(t, body), &created)
	defer c.del(t, "/owners/"+ownerID+"/bank-accounts/"+created.ID)

	dest := payoutDestination(t, c, ownerID, created.ID)
	if dest == nil {
		t.Fatalf("account %s is not listed as a payout destination of owner %s", created.ID, ownerID)
	}
	details, _ := dest["details"].(map[string]interface{})
	if details["account_number"] != number {
		t.Errorf("destination account_number = %v, want %s", details["account_number"], number)
	}

	status, body = c.patch(t, "/owners/"+ownerID+"/bank-accounts/"+created.ID, `{"bank_name":"SGBCI Plateau"}`)
	if status != http.StatusOK {
		t.Fatalf("update: %d: %s", status, truncate(body, 300))
	}
	dest = payoutDestination(t, c, ownerID, created.ID)
	if d, _ := dest["details"].(map[string]interface{}); d["bank_name"] != "SGBCI Plateau" {
		t.Errorf("the Payment Center does not see the update: %v", dest["details"])
	}

	if status, body := c.del(t, "/owners/"+ownerID+"/bank-accounts/"+created.ID); status != http.StatusNoContent {
		t.Fatalf("delete: %d: %s", status, truncate(body, 300))
	}
	if payoutDestination(t, c, ownerID, created.ID) != nil {
		t.Error("a deleted account is still a payout destination")
	}
}

func TestPartyAccounts_OutsideTheAgencyIsNotFound(t *testing.T) {
	c := sharedClient
	ownerID := getFirstOwnerID(t, c)
	if ownerID == "" {
		t.Skip("the agency has no owners")
	}
	status, body := c.post(t, "/owners/"+ownerID+"/bank-accounts", fmt.Sprintf(
		`{"account_holder_name":"E2E Isolation","bank_name":"SGBCI","account_number":"ISO%d"}`, time.Now().UnixNano()))
	if status != http.StatusCreated {
		t.Fatalf("create: %d: %s", status, truncate(body, 300))
	}
	var created e2eBankAccount
	mustDecodeData(t, mustDecodeEnvelope(t, body), &created)
	defer c.del(t, "/owners/"+ownerID+"/bank-accounts/"+created.ID)

	// An owner that is not one of this agency's.
	unknownOwner := "00000000-0000-4000-8000-000000000001"
	expect404 := func(label string, status int, body []byte) {
		t.Helper()
		if status != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404: %s", label, status, truncate(body, 200))
		}
	}
	s, b := c.get(t, "/owners/"+unknownOwner+"/bank-accounts")
	expect404("list for an unknown owner", s, b)
	s, b = c.patch(t, "/owners/"+unknownOwner+"/bank-accounts/"+created.ID, `{"bank_name":"Changed"}`)
	expect404("update through an unknown owner", s, b)
	s, b = c.del(t, "/owners/"+unknownOwner+"/bank-accounts/"+created.ID)
	expect404("delete through an unknown owner", s, b)

	if other := os.Getenv("E2E_OTHER_AGENCY_EMAIL"); other != "" {
		o := loginAs(t, other)
		s, b = o.get(t, "/owners/"+ownerID+"/bank-accounts")
		expect404("other agency: list", s, b)
		s, b = o.get(t, "/owners/"+ownerID+"/bank-accounts/full")
		expect404("other agency: full list", s, b)
		s, b = o.post(t, "/owners/"+ownerID+"/bank-accounts", `{"account_holder_name":"Intrus","bank_name":"X","account_number":"999"}`)
		expect404("other agency: create", s, b)
		s, b = o.patch(t, "/owners/"+ownerID+"/bank-accounts/"+created.ID, `{"account_number":"999999"}`)
		expect404("other agency: update", s, b)
		s, b = o.del(t, "/owners/"+ownerID+"/bank-accounts/"+created.ID)
		expect404("other agency: delete", s, b)
		s, b = o.get(t, "/payment-destinations/"+created.ID)
		expect404("other agency: destination", s, b)
	}

	for _, a := range listOwnerAccounts(t, c, ownerID) {
		if a.ID == created.ID {
			if a.BankName != "SGBCI" {
				t.Errorf("the account was changed: bank_name = %s", a.BankName)
			}
			return
		}
	}
	t.Error("the account is no longer listed")
}
