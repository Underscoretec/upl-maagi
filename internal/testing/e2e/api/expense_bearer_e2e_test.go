package api_test

// Expense Bearer-Type E2E Tests
//
// Tests every bearer_type × category combination that the UI exposes,
// validating the full lifecycle: create → submit → approve (with ledger posting).
//
// The production bug was: POST /expenses/:id/approve failed with
//   "bearer_id_required_for_owner_bearer_expense"
// when bearer_type=owner and bearer_id was nil but property_id was set.
// The fix resolves owner from the property record before posting the accrual.
//
// Run:
//   ./internal/testing/e2e/api/run.sh -run TestExpenseBearer

import (
	"fmt"
	"net/http"
	"testing"
)

// ══════════════════════════════════════════════════════════════════════════════
// Helper: create → submit → approve an expense, return the approved expense ID
// ══════════════════════════════════════════════════════════════════════════════

func createSubmitApproveExpense(t *testing.T, c *testClient, payload string) string {
	t.Helper()

	// Create
	status, body := c.post(t, "/expenses", payload)
	if status != http.StatusCreated {
		t.Fatalf("create failed: %d: %s", status, truncate(body, 500))
	}
	env := mustDecodeEnvelope(t, body)
	expenseID := dataField(t, env, "id")
	if expenseID == "" {
		t.Fatal("create returned empty ID")
	}
	if dataField(t, env, "status") != "draft" {
		t.Errorf("expected status=draft, got %q", dataField(t, env, "status"))
	}
	t.Logf("created expense %s", expenseID)

	// Submit
	status, body = c.post(t, "/expenses/"+expenseID+"/submit", "{}")
	if status != http.StatusOK {
		t.Fatalf("submit failed: %d: %s", status, truncate(body, 500))
	}
	env = mustDecodeEnvelope(t, body)
	if dataField(t, env, "status") != "pending_approval" {
		t.Errorf("expected status=pending_approval after submit, got %q", dataField(t, env, "status"))
	}

	// Approve
	status, body = c.post(t, "/expenses/"+expenseID+"/approve", "{}")
	if status != http.StatusOK {
		t.Fatalf("approve failed: %d: %s", status, truncate(body, 500))
	}
	env = mustDecodeEnvelope(t, body)
	if dataField(t, env, "status") != "approved" {
		t.Errorf("expected status=approved after approve, got %q", dataField(t, env, "status"))
	}

	return expenseID
}

// buildExpensePayloadFull is an extended builder with optional fields.
func buildExpensePayloadFull(
	category, description, bearerType, incurredDate string,
	amountMajor float64,
	propertyID, vendorID, bearerID *string,
) string {
	base := fmt.Sprintf(`{
		"category": %q,
		"description": %q,
		"amount": {"amount": %g, "currency": "XOF"},
		"bearer_type": %q,
		"incurred_date": %q`, category, description, amountMajor, bearerType, incurredDate)

	if propertyID != nil {
		base += fmt.Sprintf(`, "property_id": %q`, *propertyID)
	}
	if vendorID != nil {
		base += fmt.Sprintf(`, "vendor_id": %q`, *vendorID)
	}
	if bearerID != nil {
		base += fmt.Sprintf(`, "bearer_id": %q`, *bearerID)
	}

	base += "}"
	return base
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Agency-bearer expenses (office costs — no property/owner needed)
// ══════════════════════════════════════════════════════════════════════════════

func TestExpenseBearer_Agency_OfficeRent(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("office_rent", e2eRef("agency-office-rent"), "agency", "2026-04-15", 500000)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Agency_Software(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("software_subscription", e2eRef("agency-software"), "agency", "2026-04-15", 150000)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Agency_Marketing(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("marketing", e2eRef("agency-marketing"), "agency", "2026-04-15", 200000)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Agency_Legal(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("professional_legal", e2eRef("agency-legal"), "agency", "2026-04-15", 350000)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Agency_BankFees(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("bank_fees", e2eRef("agency-bank-fees"), "agency", "2026-04-15", 5000)
	createSubmitApproveExpense(t, c, payload)
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Owner-bearer expenses (property costs — needs property_id)
//
// This is the production bug scenario: bearer_type=owner with property_id set
// but bearer_id left nil. The fix resolves the owner from the property record.
// ══════════════════════════════════════════════════════════════════════════════

func TestExpenseBearer_Owner_Maintenance_PropertyOnly(t *testing.T) {
	c := sharedClient

	// Get a property with an owner
	propID := getFirstPropertyID(t, c)
	if propID == "" {
		t.Skip("no properties in test tenant")
	}

	payload := buildExpensePayloadFull(
		"maintenance",
		e2eRef("owner-maintenance-proponly"),
		"owner",
		"2026-04-15",
		75000,
		&propID, nil, nil, // property_id set, NO bearer_id — the fix resolves it
	)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Owner_Repair_PropertyOnly(t *testing.T) {
	c := sharedClient
	propID := getFirstPropertyID(t, c)
	if propID == "" {
		t.Skip("no properties in test tenant")
	}

	payload := buildExpensePayloadFull(
		"repair",
		e2eRef("owner-repair-proponly"),
		"owner",
		"2026-04-15",
		120000,
		&propID, nil, nil,
	)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Owner_Insurance(t *testing.T) {
	c := sharedClient
	propID := getFirstPropertyID(t, c)
	if propID == "" {
		t.Skip("no properties in test tenant")
	}

	payload := buildExpensePayloadFull(
		"insurance",
		e2eRef("owner-insurance"),
		"owner",
		"2026-04-15",
		250000,
		&propID, nil, nil,
	)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Owner_PropertyTax(t *testing.T) {
	c := sharedClient
	propID := getFirstPropertyID(t, c)
	if propID == "" {
		t.Skip("no properties in test tenant")
	}

	payload := buildExpensePayloadFull(
		"property_tax",
		e2eRef("owner-property-tax"),
		"owner",
		"2026-04-15",
		180000,
		&propID, nil, nil,
	)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Owner_WithExplicitBearerID(t *testing.T) {
	c := sharedClient
	propID, ownerID := getFirstPropertyAndOwnerID(t, c)
	if propID == "" || ownerID == "" {
		t.Skip("no properties with owner in test tenant")
	}

	// When bearer_id is explicitly set, the system should use it directly
	payload := buildExpensePayloadFull(
		"utilities",
		e2eRef("owner-utilities-explicit"),
		"owner",
		"2026-04-15",
		45000,
		&propID, nil, &ownerID,
	)
	createSubmitApproveExpense(t, c, payload)
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Validation — owner-bearer without property_id or bearer_id should fail
// ══════════════════════════════════════════════════════════════════════════════

func TestExpenseBearer_Owner_NoPropertyOrBearer_FailsOnApprove(t *testing.T) {
	c := sharedClient

	// Create and submit with owner bearer but NO property_id and NO bearer_id
	payload := buildExpensePayload("maintenance", e2eRef("owner-no-prop"), "owner", "2026-04-15", 50000)
	status, body := c.post(t, "/expenses", payload)
	if status != http.StatusCreated {
		t.Fatalf("create failed: %d: %s", status, truncate(body, 400))
	}
	expenseID := dataField(t, mustDecodeEnvelope(t, body), "id")

	status, _ = c.post(t, "/expenses/"+expenseID+"/submit", "{}")
	if status != http.StatusOK {
		t.Fatalf("submit failed: %d", status)
	}

	// Approve should fail because we can't resolve the owner
	status, body = c.post(t, "/expenses/"+expenseID+"/approve", "{}")
	if status == http.StatusOK {
		t.Error("expected approve to fail for owner-bearer without property_id or bearer_id, but got 200")
	} else {
		t.Logf("correctly rejected: %d: %s", status, truncate(body, 300))
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Other categories
// ══════════════════════════════════════════════════════════════════════════════

func TestExpenseBearer_Agency_Other(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("other", e2eRef("agency-other"), "agency", "2026-04-15", 10000)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Owner_Cleaning(t *testing.T) {
	c := sharedClient
	propID := getFirstPropertyID(t, c)
	if propID == "" {
		t.Skip("no properties")
	}
	payload := buildExpensePayloadFull("cleaning", e2eRef("owner-cleaning"), "owner", "2026-04-15", 35000, &propID, nil, nil)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Owner_Security(t *testing.T) {
	c := sharedClient
	propID := getFirstPropertyID(t, c)
	if propID == "" {
		t.Skip("no properties")
	}
	payload := buildExpensePayloadFull("security", e2eRef("owner-security"), "owner", "2026-04-15", 100000, &propID, nil, nil)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Agency_Travel(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("travel", e2eRef("agency-travel"), "agency", "2026-04-15", 85000)
	createSubmitApproveExpense(t, c, payload)
}

func TestExpenseBearer_Agency_Accounting(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("professional_accounting", e2eRef("agency-accounting"), "agency", "2026-04-15", 275000)
	createSubmitApproveExpense(t, c, payload)
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: Reject flow
// ══════════════════════════════════════════════════════════════════════════════

func TestExpenseBearer_RejectFlow(t *testing.T) {
	c := sharedClient
	payload := buildExpensePayload("office_supplies", e2eRef("reject-flow"), "agency", "2026-04-15", 25000)

	// Create + submit
	status, body := c.post(t, "/expenses", payload)
	if status != http.StatusCreated {
		t.Fatalf("create failed: %d", status)
	}
	expenseID := dataField(t, mustDecodeEnvelope(t, body), "id")

	status, _ = c.post(t, "/expenses/"+expenseID+"/submit", "{}")
	if status != http.StatusOK {
		t.Fatalf("submit failed: %d", status)
	}

	// Reject
	status, body = c.post(t, "/expenses/"+expenseID+"/reject", `{"reason": "Budget exceeded"}`)
	if status != http.StatusOK {
		t.Fatalf("reject failed: %d: %s", status, truncate(body, 400))
	}
	env := mustDecodeEnvelope(t, body)
	if dataField(t, env, "status") != "rejected" {
		t.Errorf("expected status=rejected, got %q", dataField(t, env, "status"))
	}
}

// ══════════════════════════════════════════════════════════════════════════════
// Test: With tax amount
// ══════════════════════════════════════════════════════════════════════════════

func TestExpenseBearer_WithTaxAmount(t *testing.T) {
	c := sharedClient
	payload := `{
		"category": "office_supplies",
		"description": "` + e2eRef("with-tax") + `",
		"amount": {"amount": 100000, "currency": "XOF"},
		"tax_amount": {"amount": 18000, "currency": "XOF"},
		"bearer_type": "agency",
		"incurred_date": "2026-04-15"
	}`
	createSubmitApproveExpense(t, c, payload)
}

// ══════════════════════════════════════════════════════════════════════════════
// Helpers: get property/owner IDs from the test tenant
// ══════════════════════════════════════════════════════════════════════════════

func getFirstPropertyID(t *testing.T, c *testClient) string {
	t.Helper()
	status, body := c.get(t, "/properties?page_size=1")
	if status != http.StatusOK {
		t.Logf("failed to list properties: %d", status)
		return ""
	}
	env := mustDecodeEnvelope(t, body)
	var data struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	mustDecodeData(t, env, &data)
	if len(data.Items) == 0 {
		return ""
	}
	return data.Items[0].ID
}

func getFirstPropertyAndOwnerID(t *testing.T, c *testClient) (string, string) {
	t.Helper()
	status, body := c.get(t, "/properties?page_size=1")
	if status != http.StatusOK {
		return "", ""
	}
	env := mustDecodeEnvelope(t, body)
	var data struct {
		Items []struct {
			ID      string `json:"id"`
			OwnerID string `json:"owner_id"`
		} `json:"items"`
	}
	mustDecodeData(t, env, &data)
	if len(data.Items) == 0 {
		return "", ""
	}
	return data.Items[0].ID, data.Items[0].OwnerID
}
