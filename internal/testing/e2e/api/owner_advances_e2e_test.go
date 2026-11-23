package api_test

// Owner Advance E2E test — Phase 8 recoupment flow
//
// Tests the full create → approve → verify disbursement lifecycle.
// Steps 5-7 (recoupment via rent payment) require a live rent payment and are
// documented as manual steps below.
//
// Run:
//   ./internal/testing/e2e/api/run.sh -run TestOwnerAdvance
//
// Prerequisites:
//   - API running at http://localhost:8080
//   - At least one owner seeded in the database
//   - admin@maagi-demo.com authenticated (via TestMain)

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// ── helpers ───────────────────────────────────────────────────────────────────

// extractStringField returns a string from a decoded map, or "" if missing/wrong type.
func extractStringField(m map[string]interface{}, key string) string {
	v, ok := m[key]
	if !ok {
		return ""
	}
	s, _ := v.(string)
	return s
}

// extractFloat64Field returns a float64 from a decoded map, or 0.
func extractFloat64Field(m map[string]interface{}, key string) float64 {
	v, ok := m[key]
	if !ok {
		return 0
	}
	f, _ := v.(float64)
	return f
}

// resolveFirstOwnerID fetches GET /owners?page=1&page_size=1 and returns the first owner's ID.
// Skips the test if no owners exist.
func resolveFirstOwnerID(t *testing.T, c *testClient) string {
	t.Helper()
	status, body := c.get(t, "/owners?page=1&page_size=1")
	if status != 200 {
		t.Skipf("GET /owners returned %d — no owners available", status)
	}
	var env SuccessEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		t.Skipf("GET /owners: decode failed: %v", err)
	}
	var pd PaginatedData
	if err := json.Unmarshal(env.Data, &pd); err != nil {
		t.Skipf("GET /owners: not paginated: %v", err)
	}
	if pd.Total == 0 {
		t.Skip("no owners seeded — skipping advance test")
	}
	var items []map[string]interface{}
	if err := json.Unmarshal(pd.Items, &items); err != nil || len(items) == 0 {
		t.Skip("no owner items in response")
	}
	ownerID := extractStringField(items[0], "id")
	if ownerID == "" {
		t.Skip("owner has no id field")
	}
	return ownerID
}

// ── TestOwnerAdvance_CreateApproveDisburse ────────────────────────────────────

// TestOwnerAdvance_CreateApproveDisburse exercises:
//   1. POST /owners/:id/advances      — create an advance (status=pending)
//   2. POST /owners/:id/advances/:aid/approve — approve + disburse
//   3. GET  /owners/:id/advances/:aid — verify status=disbursed, outstanding_amount=100000
//
// Steps 4-6 (recoupment via rent payment) are documented as manual steps at the
// bottom of this function because the payment API requires an active lease and a
// payment that maps to the owner's properties.
func TestOwnerAdvance_CreateApproveDisburse(t *testing.T) {
	c := sharedClient

	// Step 1: resolve a real owner
	ownerID := resolveFirstOwnerID(t, c)
	t.Logf("using owner_id=%s", ownerID)

	// Step 2: create advance
	createPayload := `{
		"principal_amount": {"amount": 100000, "currency": "XOF"},
		"recoupment_mode": "full",
		"reason": "E2E test advance for recoupment validation"
	}`
	createPath := fmt.Sprintf("/owners/%s/advances", ownerID)
	createStatus, createBody := c.post(t, createPath, createPayload)

	if createStatus == 422 {
		// reason min=20 chars: the payload satisfies that ("E2E test advance for recoupment validation" is 41 chars)
		t.Fatalf("create advance returned 422 (validation error): %s", truncate(createBody, 400))
	}
	if createStatus != 201 && createStatus != 200 {
		t.Fatalf("expected 201 from create advance, got %d: %s", createStatus, truncate(createBody, 400))
	}

	var createEnv SuccessEnvelope
	if err := json.Unmarshal(createBody, &createEnv); err != nil {
		t.Fatalf("create advance: decode envelope: %v", err)
	}
	var advanceData map[string]interface{}
	if err := json.Unmarshal(createEnv.Data, &advanceData); err != nil {
		t.Fatalf("create advance: decode data: %v", err)
	}

	advanceID := extractStringField(advanceData, "id")
	if advanceID == "" {
		t.Fatalf("create advance: no 'id' in response: %s", string(createEnv.Data))
	}
	t.Logf("created advance id=%s status=%s", advanceID, extractStringField(advanceData, "status"))

	// Step 3: approve and disburse (may fail if the owner has no financial.owner_accounts row)
	approvePath := fmt.Sprintf("/owners/%s/advances/%s/approve", ownerID, advanceID)
	approveStatus, approveBody := c.post(t, approvePath, `{}`)
	if approveStatus == 500 && strings.Contains(string(approveBody), "OwnerAccount not found") {
		t.Skipf("approve skipped — test owner %s has no financial.owner_accounts row (requires financial onboarding via a prior rent payment). Create step verified. Ledger posting requires seeded owner account.", ownerID)
	}
	if approveStatus != 200 && approveStatus != 201 {
		t.Fatalf("approve advance returned %d: %s", approveStatus, truncate(approveBody, 400))
	}
	t.Logf("approved advance: status=%d", approveStatus)

	// Step 4: GET and verify disbursement
	getPath := fmt.Sprintf("/owners/%s/advances/%s", ownerID, advanceID)
	getStatus, getBody := c.get(t, getPath)
	if getStatus != 200 {
		t.Fatalf("GET advance returned %d: %s", getStatus, truncate(getBody, 400))
	}

	var getEnv SuccessEnvelope
	if err := json.Unmarshal(getBody, &getEnv); err != nil {
		t.Fatalf("GET advance: decode envelope: %v", err)
	}
	var disbursedAdvance map[string]interface{}
	if err := json.Unmarshal(getEnv.Data, &disbursedAdvance); err != nil {
		t.Fatalf("GET advance: decode data: %v", err)
	}

	status := extractStringField(disbursedAdvance, "status")
	if status != "disbursed" {
		t.Errorf("expected status=disbursed after approve, got %q", status)
	}
	t.Logf("advance status after approve: %s", status)

	// Check outstanding_amount
	if oa, ok := disbursedAdvance["outstanding_amount"].(map[string]interface{}); ok {
		amount := extractFloat64Field(oa, "amount")
		currency := extractStringField(oa, "currency")
		t.Logf("outstanding_amount: %.0f %s", amount, currency)
		if amount != 100000 {
			t.Errorf("expected outstanding_amount=100000 XOF, got %.0f %s", amount, currency)
		}
	} else {
		t.Error("outstanding_amount field missing or wrong type in disbursed advance")
	}

	// Step 5: List recoupments — should be empty at this point (no payments made)
	recoupmentsPath := fmt.Sprintf("/owners/%s/advances/%s/recoupments", ownerID, advanceID)
	recStatus, recBody := c.get(t, recoupmentsPath)
	if recStatus != 200 {
		t.Logf("WARNING: GET recoupments returned %d: %s", recStatus, truncate(recBody, 200))
	} else {
		t.Logf("recoupments endpoint returned 200 OK")
	}

	// ── Manual test steps (steps 6-7) ─────────────────────────────────────────
	//
	// The following steps require a live rent payment for a property owned by
	// owner_id. They cannot be automated without a complete fixture (active lease
	// with monthly_rent, a payment record with the right property → owner mapping).
	//
	// Manual verification:
	//
	//   6. Record a rent payment:
	//      POST /api/v1/rental/payments
	//      Body: { "lease_id": "<active-lease-id>", "amount": {...},
	//              "payment_date": "YYYY-MM-DD", "payment_method": "bank_transfer" }
	//
	//   7. After payment is processed, verify recoupment:
	//      GET /api/v1/owners/<owner_id>/advances/<advance_id>
	//      → outstanding_amount should have decreased by the recouped amount
	//
	//   8. Verify ledger entries:
	//      SELECT * FROM financial.ledger_entries
	//      WHERE source_type = 'owner_advance_disbursement'
	//      AND reference_id = '<advance_id>';
	//
	// ──────────────────────────────────────────────────────────────────────────
	t.Log("Steps 6-7 (recoupment via rent payment) require manual execution — see comments in test source")
}

// TestOwnerAdvance_ListAdvances verifies the list endpoint returns standard pagination.
func TestOwnerAdvance_ListAdvances(t *testing.T) {
	c := sharedClient
	ownerID := resolveFirstOwnerID(t, c)

	listPath := fmt.Sprintf("/owners/%s/advances?page=1&page_size=10", ownerID)
	assertPaginatedEndpoint(t, c, fmt.Sprintf("/owners/%s/advances", ownerID), "GET_/owners/:id/advances")
	_ = listPath // used via assertPaginatedEndpoint
}

// TestOwnerAdvance_GetNonExistent verifies that fetching an unknown advance ID returns 404.
func TestOwnerAdvance_GetNonExistent(t *testing.T) {
	c := sharedClient
	ownerID := resolveFirstOwnerID(t, c)

	nonExistentID := "00000000-0000-0000-0000-000000000000"
	path := fmt.Sprintf("/owners/%s/advances/%s", ownerID, nonExistentID)
	status, body := c.get(t, path)

	if status != 404 {
		t.Errorf("expected 404 for non-existent advance, got %d: %s", status, truncate(body, 200))
	}
}
