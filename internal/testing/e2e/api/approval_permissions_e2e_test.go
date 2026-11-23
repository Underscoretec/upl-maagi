package api_test

// approval_permissions_e2e_test.go
//
// Reproduces bug #88: any authenticated user can approve/reject owners and
// properties, even without agency_admin or agency_manager roles.
//
// Run:
//   ./internal/testing/e2e/api/run.sh -run TestApprovalPermissions
//
// Uses loginAs() from pagination_e2e_test.go and sharedClient from TestMain.

import (
	"net/http"
	"testing"
)

// dummyOwnerID is a non-existent UUID — we're testing permission checks, not business logic.
// A 403 means permission denied (correct). A 404 means permission passed but entity not found (bug).
const dummyOwnerID = "00000000-0000-0000-0000-000000000099"
const dummyPropertyID = "00000000-0000-0000-0000-000000000099"

// ─── Tests: Non-admin roles should NOT be able to verify/reject owners ────────

func TestApprovalPermissions_PropertyManager_CannotVerifyOwner(t *testing.T) {
	// agency@maagi-demo.com is a Property Owner — should NOT be able to verify owners
	c := loginAs(t, "agency@maagi-demo.com")

	status, body := c.post(t, "/owners/"+dummyOwnerID+"/verify", "")

	if status == http.StatusForbidden {
		t.Log("PASS: Agency manager (no owners:approve permission in DB) correctly blocked from verifying owners (403)")
	} else {
		t.Errorf("BUG #88: Agency manager (no owners:approve permission in DB) should get 403, got %d: %s", status, string(body))
	}
}

func TestApprovalPermissions_PropertyManager_CannotRejectOwner(t *testing.T) {
	c := loginAs(t, "agency@maagi-demo.com")

	status, body := c.post(t, "/owners/"+dummyOwnerID+"/reject", `{"reason":"test"}`)

	if status == http.StatusForbidden {
		t.Log("PASS: Agency manager (no owners:approve permission in DB) correctly blocked from rejecting owners (403)")
	} else {
		t.Errorf("BUG #88: Agency manager (no owners:approve permission in DB) should get 403, got %d: %s", status, string(body))
	}
}

func TestApprovalPermissions_FinanceManager_CannotVerifyOwner(t *testing.T) {
	c := loginAs(t, "finance@maagi-demo.com")

	status, body := c.post(t, "/owners/"+dummyOwnerID+"/verify", "")

	if status == http.StatusForbidden {
		t.Log("PASS: Finance manager correctly blocked from verifying owners (403)")
	} else {
		t.Errorf("BUG #88: Finance manager should get 403, got %d: %s", status, string(body))
	}
}

func TestApprovalPermissions_Renter_CannotVerifyOwner(t *testing.T) {
	c := loginAs(t, "renter01@maagi-demo.com")

	status, _ := c.post(t, "/owners/"+dummyOwnerID+"/verify", "")

	// Renter should be blocked — either by DataAccessMiddleware (403) or RequirePermission (403)
	if status == http.StatusForbidden {
		t.Log("PASS: Renter correctly blocked from verifying owners (403)")
	} else {
		t.Errorf("BUG #88: Renter should get 403, got %d", status)
	}
}

// ─── Tests: Non-admin roles should NOT be able to change property status ──────

func TestApprovalPermissions_FinanceManager_CannotApproveProperty(t *testing.T) {
	c := loginAs(t, "finance@maagi-demo.com")

	status, body := c.patch(t, "/properties/"+dummyPropertyID+"/status", `{"status":"available"}`)

	if status == http.StatusForbidden {
		t.Log("PASS: Finance manager correctly blocked from approving properties (403)")
	} else {
		t.Errorf("BUG #88: Finance manager should get 403, got %d: %s", status, string(body))
	}
}

// ─── Tests: Admin roles SHOULD be able to verify/approve ─────────────────────

func TestApprovalPermissions_AgencyAdmin_CanVerifyOwner(t *testing.T) {
	if sharedClient == nil {
		t.Skip("sharedClient not initialized — run via TestMain")
	}

	// sharedClient is logged in as admin@maagi-demo.com (agency admin)
	status, _ := sharedClient.post(t, "/owners/"+dummyOwnerID+"/verify", "")

	// Should NOT be 403. 404 (not found) or 400 (bad request) is acceptable.
	if status == http.StatusForbidden {
		t.Error("FAIL: Agency admin was blocked from verifying owners — should be allowed")
	} else {
		t.Logf("PASS: Agency admin can access verify endpoint — got %d (404/400 expected for dummy ID)", status)
	}
}

func TestApprovalPermissions_AgencyAdmin_CanChangePropertyStatus(t *testing.T) {
	if sharedClient == nil {
		t.Skip("sharedClient not initialized — run via TestMain")
	}

	status, _ := sharedClient.patch(t, "/properties/"+dummyPropertyID+"/status", `{"status":"available"}`)

	if status == http.StatusForbidden {
		t.Error("FAIL: Agency admin was blocked from changing property status — should be allowed")
	} else {
		t.Logf("PASS: Agency admin can access property status endpoint — got %d", status)
	}
}

// ─── Tests: Bulk status update requires permission ───────────────────────────

func TestApprovalPermissions_PropertyManager_CannotBulkUpdateOwnerStatus(t *testing.T) {
	c := loginAs(t, "agency@maagi-demo.com")

	body := `{"owner_ids":["` + dummyOwnerID + `"],"status":"verified"}`
	status, respBody := c.patch(t, "/owners/bulk-status", body)

	if status == http.StatusForbidden {
		t.Log("PASS: Agency manager (no owners:approve permission in DB) correctly blocked from bulk owner status update (403)")
	} else {
		t.Errorf("BUG #88: Agency manager (no owners:approve permission in DB) should get 403 for bulk status, got %d: %s", status, string(respBody))
	}
}
