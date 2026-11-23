package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	services "maagi/internal/modules/financial/application/services"
)

// fakeCountryPreviewer is a one-method fake for services.CountryFirstInvoicePreviewer.
type fakeCountryPreviewer struct {
	out       *services.FirstInvoicePreview
	err       error
	gotCode   string
	gotRent   int64
	callCount int
}

func (f *fakeCountryPreviewer) PreviewCountryFirstInvoice(_ context.Context, code string, rentMinor int64, _, _, _ string) (*services.FirstInvoicePreview, error) {
	f.callCount++
	f.gotCode = code
	f.gotRent = rentMinor
	return f.out, f.err
}

func countryPreviewCtx(target string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	c.Params = gin.Params{{Key: "code", Value: "CI"}}
	return c, w
}

func TestCountryFirstInvoicePreview_NilProvider_501(t *testing.T) {
	h := NewCountryFirstInvoicePreviewHandler(func() services.CountryFirstInvoicePreviewer { return nil })
	c, w := countryPreviewCtx("/api/v1/admin/config/countries/CI/first-invoice")
	h.Preview(c)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("status=%d, want 501; body=%s", w.Code, w.Body.String())
	}
}

func TestCountryFirstInvoicePreview_EmptyCode_400(t *testing.T) {
	fake := &fakeCountryPreviewer{out: &services.FirstInvoicePreview{Scope: "country"}}
	h := NewCountryFirstInvoicePreviewHandler(func() services.CountryFirstInvoicePreviewer { return fake })
	c, w := countryPreviewCtx("/api/v1/admin/config/countries//first-invoice")
	c.Params = gin.Params{{Key: "code", Value: "  "}} // whitespace → empty after trim
	h.Preview(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", w.Code, w.Body.String())
	}
	if fake.callCount != 0 {
		t.Fatalf("previewer must not be called for an empty code")
	}
}

func TestCountryFirstInvoicePreview_BadRent_400(t *testing.T) {
	fake := &fakeCountryPreviewer{out: &services.FirstInvoicePreview{Scope: "country"}}
	h := NewCountryFirstInvoicePreviewHandler(func() services.CountryFirstInvoicePreviewer { return fake })
	c, w := countryPreviewCtx("/api/v1/admin/config/countries/CI/first-invoice?rent=-5")
	h.Preview(c)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400; body=%s", w.Code, w.Body.String())
	}
	if fake.callCount != 0 {
		t.Fatalf("previewer must not be called for a non-positive rent")
	}
}

func TestCountryFirstInvoicePreview_RulesOnly_200(t *testing.T) {
	fake := &fakeCountryPreviewer{out: &services.FirstInvoicePreview{Scope: "country", RulesOnly: true}}
	h := NewCountryFirstInvoicePreviewHandler(func() services.CountryFirstInvoicePreviewer { return fake })
	c, w := countryPreviewCtx("/api/v1/admin/config/countries/CI/first-invoice") // no rent → rules-only
	h.Preview(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	if fake.gotCode != "CI" || fake.gotRent != 0 {
		t.Fatalf("expected code=CI rent=0, got code=%q rent=%d", fake.gotCode, fake.gotRent)
	}
	var env map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &env)
	data, _ := env["data"].(map[string]any)
	if data == nil || data["scope"] != "country" {
		t.Fatalf("expected data.scope=country, body=%s", w.Body.String())
	}
}

func TestCountryFirstInvoicePreview_WithRent_PassesThrough(t *testing.T) {
	fake := &fakeCountryPreviewer{out: &services.FirstInvoicePreview{Scope: "country"}}
	h := NewCountryFirstInvoicePreviewHandler(func() services.CountryFirstInvoicePreviewer { return fake })
	c, w := countryPreviewCtx("/api/v1/admin/config/countries/CI/first-invoice?rent=150000")
	h.Preview(c)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	if fake.gotRent != 150000 {
		t.Fatalf("expected rent=150000 passed through, got %d", fake.gotRent)
	}
}
