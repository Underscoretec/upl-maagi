package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	services "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// capturingPreviewer records the override that the handler attached to the context, so we can assert the
// live-preview query params are parsed and threaded through.
type capturingPreviewer struct {
	gotOverride *services.FirstInvoicePreviewOverride
}

func (p *capturingPreviewer) PreviewFirstInvoice(ctx context.Context, _, _ sharedDomain.ID, _ int64, _, _, _ string) (*services.FirstInvoicePreview, error) {
	p.gotOverride = services.FirstInvoiceOverrideFrom(ctx)
	return &services.FirstInvoicePreview{Scope: "sample"}, nil
}

func previewCtx(target string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, target, nil)
	c.Set("tenant_id", sharedDomain.NewID())
	return c, w
}

func TestFirstInvoicePreview_Override_ParsedAndThreaded(t *testing.T) {
	fake := &capturingPreviewer{}
	h := NewFirstInvoicePreviewHandler(func() services.FirstInvoicePreviewer { return fake })
	c, w := previewCtx("/api/v1/settings/config/first-invoice?rent=250000&deposit_months=3&prepaid_rent_months=2&fee_codes=agency_fee,application_fee")
	h.Preview(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	ov := fake.gotOverride
	if ov == nil {
		t.Fatal("expected an override on the context, got nil")
	}
	if ov.DepositMonths == nil || *ov.DepositMonths != 3 {
		t.Fatalf("deposit override = %v, want 3", ov.DepositMonths)
	}
	if ov.PrepaidMonths == nil || *ov.PrepaidMonths != 2 {
		t.Fatalf("prepaid override = %v, want 2", ov.PrepaidMonths)
	}
	if ov.FeeCodes == nil || len(*ov.FeeCodes) != 2 || (*ov.FeeCodes)[0] != "agency_fee" || (*ov.FeeCodes)[1] != "application_fee" {
		t.Fatalf("fee_codes override = %v, want [agency_fee application_fee]", ov.FeeCodes)
	}
}

func TestFirstInvoicePreview_EmptyFeeCodes_DistinctFromAbsent(t *testing.T) {
	fake := &capturingPreviewer{}
	h := NewFirstInvoicePreviewHandler(func() services.FirstInvoicePreviewer { return fake })
	// fee_codes present but empty = "no fees selected" (a cleared selection), NOT "leave saved config".
	c, w := previewCtx("/api/v1/settings/config/first-invoice?rent=250000&fee_codes=")
	h.Preview(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	if fake.gotOverride == nil || fake.gotOverride.FeeCodes == nil {
		t.Fatal("empty fee_codes must still produce an override with a non-nil (empty) FeeCodes slice")
	}
	if len(*fake.gotOverride.FeeCodes) != 0 {
		t.Fatalf("fee_codes = %v, want empty", *fake.gotOverride.FeeCodes)
	}
}

func TestFirstInvoicePreview_NoOverrideParams_NilOverride(t *testing.T) {
	fake := &capturingPreviewer{}
	h := NewFirstInvoicePreviewHandler(func() services.FirstInvoicePreviewer { return fake })
	c, w := previewCtx("/api/v1/settings/config/first-invoice?rent=250000")
	h.Preview(c)

	if w.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200; body=%s", w.Code, w.Body.String())
	}
	if fake.gotOverride != nil {
		t.Fatalf("expected nil override when no override params present, got %+v", fake.gotOverride)
	}
}
