package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	tenantDomain "maagi/internal/modules/tenant/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/logger"
)

// dispatchPatchLeaseDefaults wires the handler to a request body and tenant
// context, returning the response recorder.
func dispatchPatchLeaseDefaults(
	t *testing.T, h *TenantSettingsHandler, tenantID domain.ID, body any,
) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPatch, "/api/v1/tenants/current/lease-defaults", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	setupSettingsTestContext(c, tenantID)
	h.UpdateLeaseDefaults(c)
	return w
}

func dispatchPutFeeCatalog(
	t *testing.T, h *TenantSettingsHandler, tenantID domain.ID, body any,
) *httptest.ResponseRecorder {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(http.MethodPut, "/api/v1/tenants/current/lease-defaults/fee-catalog", bytes.NewReader(raw))
	c.Request.Header.Set("Content-Type", "application/json")
	setupSettingsTestContext(c, tenantID)
	h.ReplaceFeeCatalog(c)
	return w
}

// decodeErrorCode pulls the `code` field out of an error response body.
func decodeErrorCode(t *testing.T, body []byte) string {
	t.Helper()
	var resp map[string]any
	require.NoError(t, json.Unmarshal(body, &resp))
	code, _ := resp["code"].(string)
	return code
}

func TestUpdateLeaseDefaults_Happy_FullPaymentProfile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)
	repo.On("UpdateLeaseDefaults", mock.Anything, tenantID, mock.MatchedBy(func(d tenantDomain.LeaseDefaults) bool {
		return d.PaymentProfile != nil &&
			d.PaymentProfile.Basis == "advance" &&
			d.PaymentProfile.Frequency == "quarterly" &&
			d.PaymentProfile.DueDay == 5 &&
			d.PaymentProfile.DueDayOverflow == "clamp" &&
			d.PaymentProfile.FirstPayment.DepositMonths == 2
	})).Return(nil)

	body := map[string]any{
		"payment_profile": map[string]any{
			"basis":            "advance",
			"frequency":        "quarterly",
			"due_day":          5,
			"due_day_overflow": "clamp",
			"first_payment":    map[string]any{"deposit_months": 2},
		},
	}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
	repo.AssertExpectations(t)
}

func TestUpdateLeaseDefaults_Happy_PartialOverridesPreservesRest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	existing := tenantDomain.LeaseDefaults{
		PaymentProfile: &tenantDomain.PaymentProfileSnapshot{
			Basis:          "advance",
			Frequency:      "monthly",
			DueDay:         1,
			DueDayOverflow: "clamp",
			FirstPayment:   tenantDomain.FirstPaymentConfigSnapshot{DepositMonths: 2},
		},
	}
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(existing, nil)
	repo.On("UpdateLeaseDefaults", mock.Anything, tenantID, mock.MatchedBy(func(d tenantDomain.LeaseDefaults) bool {
		// due_day changed; everything else preserved
		return d.PaymentProfile.Basis == "advance" &&
			d.PaymentProfile.Frequency == "monthly" &&
			d.PaymentProfile.DueDay == 15 &&
			d.PaymentProfile.DueDayOverflow == "clamp" &&
			d.PaymentProfile.FirstPayment.DepositMonths == 2
	})).Return(nil)

	body := map[string]any{
		"payment_profile": map[string]any{"due_day": 15},
	}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestUpdateLeaseDefaults_InvalidBasis(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)

	body := map[string]any{"payment_profile": map[string]any{"basis": "bogus"}}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_BASIS", decodeErrorCode(t, w.Body.Bytes()))
	// UpdateLeaseDefaults must NOT have been called when validation fails.
	repo.AssertNotCalled(t, "UpdateLeaseDefaults", mock.Anything, mock.Anything, mock.Anything)
}

func TestUpdateLeaseDefaults_InvalidFrequency(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)

	body := map[string]any{"payment_profile": map[string]any{"frequency": "weekly"}}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_FREQUENCY", decodeErrorCode(t, w.Body.Bytes()))
}

func TestUpdateLeaseDefaults_InvalidDueDay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)

	body := map[string]any{"payment_profile": map[string]any{"due_day": 32}}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_DUE_DAY", decodeErrorCode(t, w.Body.Bytes()))
}

func TestUpdateLeaseDefaults_InvalidOverflow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)

	body := map[string]any{"payment_profile": map[string]any{"due_day_overflow": "roll_back"}}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_OVERFLOW", decodeErrorCode(t, w.Body.Bytes()))
}

func TestUpdateLeaseDefaults_InvalidDepositMonths(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)

	body := map[string]any{"payment_profile": map[string]any{"first_payment": map[string]any{"deposit_months": 13}}}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_DEPOSIT_MONTHS", decodeErrorCode(t, w.Body.Bytes()))
}

func TestUpdateLeaseDefaults_UnknownFeeCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	// Tenant catalog has only "agency_fee" — request references "mystery_fee".
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{
		FeeCatalog: []tenantDomain.CatalogFee{{
			Code: "agency_fee", Translations: map[string]string{"en": "Agency"},
			DefaultAmount: "1000", Currency: "XOF", DefaultKind: "fixed",
		}},
	}, nil)

	body := map[string]any{
		"payment_profile": map[string]any{
			"first_payment": map[string]any{"fee_codes": []string{"agency_fee", "mystery_fee"}},
		},
	}
	w := dispatchPatchLeaseDefaults(t, h, tenantID, body)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_UNKNOWN_FEE_CODE", decodeErrorCode(t, w.Body.Bytes()))
}

func TestReplaceFeeCatalog_Happy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	fees := []tenantDomain.CatalogFee{
		{Code: "agency_fee", Translations: map[string]string{"fr": "Frais d'agence", "en": "Agency fee"},
			DefaultAmount: "50000", Currency: "XOF", DefaultKind: "fixed"},
		{Code: "registration_fee", Translations: map[string]string{"fr": "Frais d'enregistrement"},
			DefaultAmount: "25000", Currency: "XOF", DefaultKind: "fixed"},
	}
	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)
	repo.On("UpdateLeaseDefaults", mock.Anything, tenantID, mock.MatchedBy(func(d tenantDomain.LeaseDefaults) bool {
		return len(d.FeeCatalog) == 2 && d.FeeCatalog[0].Code == "agency_fee"
	})).Return(nil)

	w := dispatchPutFeeCatalog(t, h, tenantID, map[string]any{"fees": fees})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

func TestReplaceFeeCatalog_InvalidEntryReturnsCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	fees := []tenantDomain.CatalogFee{
		// First entry valid
		{Code: "agency_fee", Translations: map[string]string{"en": "Agency fee"},
			DefaultAmount: "50000", Currency: "XOF", DefaultKind: "fixed"},
		// Second entry has bad code (contains uppercase)
		{Code: "BAD_CODE", Translations: map[string]string{"en": "Bad"},
			DefaultAmount: "100", Currency: "XOF", DefaultKind: "fixed"},
	}
	w := dispatchPutFeeCatalog(t, h, tenantID, map[string]any{"fees": fees})
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_FEE_CATALOG", decodeErrorCode(t, w.Body.Bytes()))
	repo.AssertNotCalled(t, "UpdateLeaseDefaults", mock.Anything, mock.Anything, mock.Anything)
}

func TestReplaceFeeCatalog_EmptyArrayAllowed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	repo := new(mockTenantSettingsRepo)
	h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
	tenantID := domain.NewID()

	repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{
		FeeCatalog: []tenantDomain.CatalogFee{{
			Code: "agency_fee", Translations: map[string]string{"en": "x"},
			DefaultAmount: "100", Currency: "XOF", DefaultKind: "fixed",
		}},
	}, nil)
	repo.On("UpdateLeaseDefaults", mock.Anything, tenantID, mock.MatchedBy(func(d tenantDomain.LeaseDefaults) bool {
		return len(d.FeeCatalog) == 0
	})).Return(nil)

	w := dispatchPutFeeCatalog(t, h, tenantID, map[string]any{"fees": []tenantDomain.CatalogFee{}})
	assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
}

// ─── StatementDayOfMonth validation ───────────────────────────────────────────

func TestUpdateLeaseDefaults_StatementDayOfMonth_Happy(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, day := range []int{1, 5, 15, 28} {
		day := day
		t.Run(fmt.Sprintf("day=%d accepted", day), func(t *testing.T) {
			repo := new(mockTenantSettingsRepo)
			h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
			tenantID := domain.NewID()

			repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)
			repo.On("UpdateLeaseDefaults", mock.Anything, tenantID, mock.MatchedBy(func(d tenantDomain.LeaseDefaults) bool {
				return d.StatementDayOfMonth == day
			})).Return(nil)

			w := dispatchPatchLeaseDefaults(t, h, tenantID, map[string]any{"statement_day_of_month": day})
			assert.Equal(t, http.StatusOK, w.Code, w.Body.String())
			repo.AssertExpectations(t)
		})
	}
}

func TestUpdateLeaseDefaults_StatementDayOfMonth_Invalid(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, day := range []int{0, 29, 31, -1, 99} {
		day := day
		t.Run(fmt.Sprintf("day=%d rejected", day), func(t *testing.T) {
			repo := new(mockTenantSettingsRepo)
			h := NewTenantSettingsHandler(repo, logger.NewTestDomainLogger())
			tenantID := domain.NewID()

			repo.On("GetLeaseDefaults", mock.Anything, tenantID).Return(tenantDomain.LeaseDefaults{}, nil)

			w := dispatchPatchLeaseDefaults(t, h, tenantID, map[string]any{"statement_day_of_month": day})
			assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
			var resp map[string]interface{}
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
			assert.Equal(t, "TENANT_LEASE_DEFAULTS_INVALID_STATEMENT_DAY", resp["code"])
			repo.AssertNotCalled(t, "UpdateLeaseDefaults", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}
