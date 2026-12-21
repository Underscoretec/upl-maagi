package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tenant/application/resolvers"
	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakeDialCodeResolver struct {
	dialCode string
	err      error
}

func (f fakeDialCodeResolver) ResolvePhoneDefaults(_ context.Context, _ sharedDomain.ID) (resolvers.PhoneDefaults, error) {
	return resolvers.PhoneDefaults{DialCode: f.dialCode, PreferredCountries: []string{}}, f.err
}

func (f fakeDialCodeResolver) PlatformPhoneDefaults(context.Context) resolvers.PhoneDefaults {
	return resolvers.PhoneDefaults{DialCode: f.dialCode, PreferredCountries: []string{"CI"}}
}

func TestGetPublicPhoneDefaults_ReturnsThePlatformDefaults(t *testing.T) {
	h := NewDialCodeHandler(fakeDialCodeResolver{dialCode: "+225"})
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodGet, "/api/v1/phone-defaults", nil)

	h.GetPublicPhoneDefaults(c)

	var resp struct {
		Data resolvers.PhoneDefaults `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil || w.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", w.Code, w.Body.String())
	}
	if resp.Data.DialCode != "+225" || len(resp.Data.PreferredCountries) != 1 {
		t.Fatalf("got %+v", resp.Data)
	}
}

// ─── Test helpers ────────────────────────────────────────────────────────────

func newDialCodeTestContext(t *testing.T) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/customizations/dial-code", nil)
	c.Request = req
	// Handler expects tenant ID under "tenant_id" (extractTenantID convention).
	c.Set("tenant_id", sharedDomain.NewID())
	return c, w
}

// ─── Constructor ─────────────────────────────────────────────────────────────

func TestNewDialCodeHandler_NilResolver_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil resolver")
		}
	}()
	_ = NewDialCodeHandler(nil)
}

// ─── GetDialCode ─────────────────────────────────────────────────────────────
//
// Contract mirrors the DialCodeResolver's contract:
//   - Pack contributes +225 / +33 → HTTP 200, {dial_code: "+225"}
//   - Pack contributes nothing    → HTTP 200, {dial_code: ""} (empty is
//                                    the deliberate "no default; caller
//                                    must require full E.164" signal —
//                                    NOT an error)
//   - Resolver returns error      → HTTP 500 with a stable error code

func TestGetDialCode_PackContributesCI_ReturnsPlus225(t *testing.T) {
	h := NewDialCodeHandler(fakeDialCodeResolver{dialCode: "+225"})
	c, w := newDialCodeTestContext(t)

	h.GetDialCode(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body = %s", w.Code, w.Body.String())
	}
	var resp struct {
		Data struct {
			DialCode string `json:"dial_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v; body = %s", err, w.Body.String())
	}
	if resp.Data.DialCode != "+225" {
		t.Errorf("dial_code = %q, want %q", resp.Data.DialCode, "+225")
	}
}

func TestGetDialCode_PackContributesFrance_ReturnsPlus33(t *testing.T) {
	// Parametricity — handler doesn't hardcode any specific country.
	h := NewDialCodeHandler(fakeDialCodeResolver{dialCode: "+33"})
	c, w := newDialCodeTestContext(t)

	h.GetDialCode(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var resp struct {
		Data struct {
			DialCode string `json:"dial_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Data.DialCode != "+33" {
		t.Errorf("dial_code = %q, want %q", resp.Data.DialCode, "+33")
	}
}

func TestGetDialCode_PackContributesEmpty_Returns200WithEmptyDialCode(t *testing.T) {
	// The critical case: no L1 contribution is NOT an error. The frontend
	// interprets "" as "no default; require full E.164 from the user".
	// Silently 500-ing would be worse UX (blocks the phone form) AND
	// hides the fact that no pack is set up.
	h := NewDialCodeHandler(fakeDialCodeResolver{dialCode: ""})
	c, w := newDialCodeTestContext(t)

	h.GetDialCode(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (empty is a valid response, NOT an error)", w.Code)
	}
	var resp struct {
		Data struct {
			DialCode string `json:"dial_code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if resp.Data.DialCode != "" {
		t.Errorf("dial_code = %q, want empty string", resp.Data.DialCode)
	}
}

func TestGetDialCode_ResolverError_Returns500(t *testing.T) {
	sentinel := errors.New("pack-store-down")
	h := NewDialCodeHandler(fakeDialCodeResolver{err: sentinel})
	c, w := newDialCodeTestContext(t)

	h.GetDialCode(c)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", w.Code)
	}
	// Error code is stable for frontend consumption (i18n / retry logic).
	if body := w.Body.String(); body == "" || !contains(body, "CUSTOMIZATIONS_DIAL_CODE_RESOLVE_FAILED") {
		t.Errorf("expected error code CUSTOMIZATIONS_DIAL_CODE_RESOLVE_FAILED in response; body = %s", body)
	}
}

func TestGetDialCode_MissingTenantID_Returns401(t *testing.T) {
	h := NewDialCodeHandler(fakeDialCodeResolver{dialCode: "+225"})
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req, _ := http.NewRequest(http.MethodGet, "/api/v1/customizations/dial-code", nil)
	c.Request = req
	// Deliberately DO NOT set tenant ID.

	h.GetDialCode(c)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401 (missing tenant context)", w.Code)
	}
}

// contains — narrow substring check without importing strings just for tests
// that already have the wider test scaffolding.
func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
