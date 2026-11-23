package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"

	docInterfaces "maagi/internal/modules/documents/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

// mockPaymentIntegrator is a small test double for DocumentPaymentIntegrator
type mockPaymentIntegrator struct{}

func (m *mockPaymentIntegrator) InitiatePaymentForDocument(ctxCtx context.Context, tenantID sharedDomain.ID, userID sharedDomain.ID, documentID sharedDomain.ID, amount int64, currency string, provider string, paymentMethod string, returnURL string, payerEmail string, payerPhone string) (docInterfaces.PaymentIntegrationResult, error) {
	return docInterfaces.PaymentIntegrationResult{
		RedirectURL:       "https://payments.example/redirect",
		ExternalReference: "ext-12345",
		PaymentID:         "pay-abcde",
	}, nil
}

// noopLogger implements sharedDomain.Logger for tests
type noopLogger struct{}

func (l *noopLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

func TestPayForDocumentHandler_HappyPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Prepare request body (include required payer email)
	body := map[string]interface{}{
		"provider":       "stripe",
		"payment_method": "card",
		"amount":         1000,
		"currency":       "USD",
		"payer_email":    "renter@example.com",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest("POST", "/api/v1/documents/00000000-0000-0000-0000-000000000010/pay", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Set path param and auth context
	docID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000010")
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Params = gin.Params{{Key: "id", Value: docID.String()}}
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	// Create handler with mock integrator
	h := &DocumentHandler{
		paymentIntegrator: &mockPaymentIntegrator{},
		logger:            &noopLogger{},
	}

	h.PayForDocument(c)

	require.Equal(t, 200, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	data, ok := resp["data"].(map[string]interface{})
	require.True(t, ok)
	require.Equal(t, "https://payments.example/redirect", data["redirect_url"])
	require.Equal(t, "ext-12345", data["external_reference"])
	require.Equal(t, "pay-abcde", data["payment_id"])
}
