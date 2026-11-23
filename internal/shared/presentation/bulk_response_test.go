package presentation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// payload returned by services that fan-out per item — mirrors
// rental.BulkUpdateStatusResponse / owner.BulkStatusUpdateResponse shape.
type fakeBulkPayload struct {
	SuccessCount int `json:"success_count"`
	FailureCount int `json:"failure_count"`
}

func runBulkResponse(t *testing.T, successCount, failureCount int) (int, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	data := fakeBulkPayload{SuccessCount: successCount, FailureCount: failureCount}

	SendBulkResponse(c, successCount, failureCount,
		"all-success-msg",
		"mixed-msg",
		"all-fail-msg",
		"FAKE_ALL_FAILED",
		data,
	)

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response body not JSON: %v\n%s", err, w.Body.String())
	}
	return w.Code, body
}

func TestSendBulkResponse_AllSucceeded_Returns200(t *testing.T) {
	code, body := runBulkResponse(t, 3, 0)
	if code != http.StatusOK {
		t.Errorf("status = %d, want 200", code)
	}
	if body["success"] != true {
		t.Errorf("success = %v, want true", body["success"])
	}
	if body["message"] != "all-success-msg" {
		t.Errorf("message = %v", body["message"])
	}
	if _, ok := body["data"]; !ok {
		t.Error("data field missing")
	}
}

func TestSendBulkResponse_AllFailed_Returns400(t *testing.T) {
	code, body := runBulkResponse(t, 0, 4)
	if code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", code)
	}
	if body["success"] != false {
		t.Errorf("success = %v, want false", body["success"])
	}
	if body["code"] != "FAKE_ALL_FAILED" {
		t.Errorf("code = %v, want FAKE_ALL_FAILED", body["code"])
	}
	if body["message"] != "all-fail-msg" {
		t.Errorf("message = %v", body["message"])
	}
	// data must still be present so callers can render per-item errors.
	if _, ok := body["data"]; !ok {
		t.Error("data field missing on all-fail response")
	}
}

func TestSendBulkResponse_Mixed_Returns207(t *testing.T) {
	code, body := runBulkResponse(t, 2, 1)
	if code != http.StatusMultiStatus {
		t.Errorf("status = %d, want 207", code)
	}
	if body["success"] != true {
		t.Errorf("success = %v, want true (caller inspects results[])", body["success"])
	}
	if body["message"] != "mixed-msg" {
		t.Errorf("message = %v", body["message"])
	}
	if _, ok := body["data"]; !ok {
		t.Error("data field missing on mixed response")
	}
}

// Edge case: zero items overall — treat as success (no failures means the
// all-success branch fires).
func TestSendBulkResponse_EmptyBatch_Returns200(t *testing.T) {
	code, _ := runBulkResponse(t, 0, 0)
	if code != http.StatusOK {
		t.Errorf("status = %d, want 200 for empty batch", code)
	}
}
