package presentation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

func TestSetDeprecationHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SetDeprecationHeaders(c, DeprecationInfo{
		Sunset:    "Mon, 11 Aug 2026 00:00:00 GMT",
		Successor: "/api/v1/tenants/:id",
		Message:   `Use PATCH /api/v1/tenants/:id with {"action":"suspend"}`,
	})

	if got := w.Header().Get("Deprecation"); got != "true" {
		t.Errorf("Deprecation = %q, want \"true\"", got)
	}
	if got := w.Header().Get("Sunset"); got != "Mon, 11 Aug 2026 00:00:00 GMT" {
		t.Errorf("Sunset = %q", got)
	}
	if got := w.Header().Get("Link"); got != `</api/v1/tenants/:id>; rel="successor-version"` {
		t.Errorf("Link = %q", got)
	}
	if got := w.Header().Get("X-Deprecation-Message"); got == "" {
		t.Error("X-Deprecation-Message missing")
	}
}

func TestSetDeprecationHeaders_OptionalFieldsOmitted(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SetDeprecationHeaders(c, DeprecationInfo{}) // all optional fields empty

	if got := w.Header().Get("Deprecation"); got != "true" {
		t.Errorf("Deprecation = %q, want \"true\"", got)
	}
	for _, h := range []string{"Sunset", "Link", "X-Deprecation-Message"} {
		if got := w.Header().Get(h); got != "" {
			t.Errorf("%s should be absent, got %q", h, got)
		}
	}
}

func TestSendEndpointRemoved(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SendEndpointRemoved(c, DeprecationInfo{
		Sunset:    "Mon, 11 Aug 2026 00:00:00 GMT",
		Successor: "/api/v1/tenants/:id",
		Message:   "Use PATCH /api/v1/tenants/:id with an action.",
	})

	if w.Code != http.StatusGone {
		t.Fatalf("status = %d, want 410", w.Code)
	}
	// RFC 8594 headers still present on the 410.
	if got := w.Header().Get("Deprecation"); got != "true" {
		t.Errorf("Deprecation header missing on 410")
	}
	if got := w.Header().Get("Link"); got == "" {
		t.Errorf("Link header missing on 410")
	}

	var body APIErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body not JSON: %v", err)
	}
	if body.Code != "ENDPOINT_REMOVED" {
		t.Errorf("code = %q, want ENDPOINT_REMOVED", body.Code)
	}
	if body.Message == "" {
		t.Error("message should be populated")
	}
}

func TestSendEndpointRemoved_DefaultMessage(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SendEndpointRemoved(c, DeprecationInfo{}) // no message

	if w.Code != http.StatusGone {
		t.Fatalf("status = %d, want 410", w.Code)
	}
	var body APIErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Message == "" {
		t.Error("default message should be set when none provided")
	}
}
