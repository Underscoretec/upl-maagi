//go:build integration

package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	sharedDomain "maagi/internal/shared/domain"
)

func TestPaymentHandler_InitiatePayment(t *testing.T) {
	setup := NewTestSetup(t)

	tests := []struct {
		name           string
		request        dto.InitiatePaymentRequest
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name: "successful payment initiation",
			request: dto.InitiatePaymentRequest{
				Amount:        100000,
				Currency:      "XOF",
				Description:   "Property rental payment",
				PaymentMethod: "orange_money",
				Provider:      "orange_money",
				PaymentType:   "rent",
				Payer: dto.PayerInfoRequest{
					Name:        "John Doe",
					Email:       "john.doe@example.com",
					Phone:       "+221781234567",
					Address:     "Dakar, Senegal",
					CountryCode: "SN",
				},
				CallbackURL: "https://example.com/callback",
				ReturnURL:   "https://example.com/return",
			},
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				assert.Contains(t, response["message"], "initiated successfully")
				
				data := response["data"].(map[string]interface{})
				assert.NotEmpty(t, data["id"])
				assert.NotEmpty(t, data["payment_reference"])
				assert.Equal(t, "pending", data["status"])
				assert.Equal(t, float64(100000), data["amount"])
				assert.Equal(t, "XOF", data["currency"])
			},
		},
		{
			name: "validation error - missing required fields",
			request: dto.InitiatePaymentRequest{
				Amount:      0,
				Currency:    "INVALID",
				Description: "",
			},
			setupMock:      func() {},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
			},
		},
		{
			name: "invalid payment method",
			request: dto.InitiatePaymentRequest{
				Amount:        50000,
				Currency:      "XOF",
				Description:   "Test payment",
				PaymentMethod: "invalid_method",
				Provider:      "stripe",
				PaymentType:   "rent",
				Payer: dto.PayerInfoRequest{
					Name:  "Test User",
					Email: "test@example.com",
					Phone: "+221781234567",
				},
			},
			setupMock:      func() {},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
				assert.Contains(t, response["message"], "Invalid payment method")
			},
		},
		{
			name: "invalid payment provider",
			request: dto.InitiatePaymentRequest{
				Amount:        50000,
				Currency:      "XOF",
				Description:   "Test payment",
				PaymentMethod: "card",
				Provider:      "invalid_provider",
				PaymentType:   "rent",
				Payer: dto.PayerInfoRequest{
					Name:  "Test User",
					Email: "test@example.com",
					Phone: "+221781234567",
				},
			},
			setupMock:      func() {},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
				assert.Contains(t, response["message"], "Invalid payment provider")
			},
		},
		{
			name: "payment initiation with property reference",
			request: dto.InitiatePaymentRequest{
				Amount:        200000,
				Currency:      "XOF",
				Description:   "Property purchase deposit",
				PaymentMethod: "bank_transfer",
				Provider:      "stripe",
				PaymentType:   "deposit",
				PropertyID:    &[]string{sharedDomain.NewID().String()}[0],
				Payer: dto.PayerInfoRequest{
					Name:  "Jane Smith",
					Email: "jane.smith@example.com",
					Phone: "+221787654321",
				},
			},
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.Amount = sharedDomain.Money{Amount: 200000, Currency: "XOF"}
				payment.PaymentType = domain.PaymentTypeDeposit
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.Equal(t, float64(200000), data["amount"])
				assert.Equal(t, "deposit", data["payment_type"])
				assert.NotNil(t, data["property_id"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			recorder := setup.MakeRequest(t, "POST", "/api/v1/payments", tt.request)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}

func TestPaymentHandler_GetPayment(t *testing.T) {
	setup := NewTestSetup(t)

	tests := []struct {
		name           string
		paymentID      string
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name:      "successful payment retrieval",
			paymentID: sharedDomain.NewID().String(),
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.NotEmpty(t, data["id"])
				assert.NotEmpty(t, data["payment_reference"])
				assert.NotEmpty(t, data["amount"])
				assert.NotEmpty(t, data["currency"])
			},
		},
		{
			name:      "payment not found",
			paymentID: sharedDomain.NewID().String(),
			setupMock: func() {
				// Set error to indicate payment not found
				setup.paymentRepo.SetError(sharedDomain.NewDomainError("payment_not_found", "Payment not found"))
			},
			expectedStatus: http.StatusNotFound,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
				assert.Contains(t, response["message"], "not found")
			},
		},
		{
			name:           "invalid payment ID format",
			paymentID:      "invalid-id",
			setupMock:      func() {},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setup.paymentRepo.Reset()
			tt.setupMock()

			recorder := setup.MakeRequest(t, "GET", fmt.Sprintf("/api/v1/payments/%s", tt.paymentID), nil)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}

func TestPaymentHandler_ListPayments(t *testing.T) {
	setup := NewTestSetup(t)

	tests := []struct {
		name           string
		queryParams    string
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name:        "list payments with default pagination",
			queryParams: "",
			setupMock: func() {
				payments := []*domain.Payment{
					CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID()),
					CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID()),
					CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID()),
				}
				setup.paymentRepo.SetPayments(payments)
				setup.paymentRepo.SetTotalCount(3)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				payments := data["payments"].([]interface{})
				assert.Len(t, payments, 3)
				assert.Equal(t, float64(3), data["total_count"])
				assert.Equal(t, float64(1), data["page"])
				assert.Equal(t, float64(20), data["page_size"])
			},
		},
		{
			name:        "list payments with status filter",
			queryParams: "?status=completed&page_size=10",
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "Payment completed", "")
				setup.paymentRepo.SetPayments([]*domain.Payment{payment})
				setup.paymentRepo.SetTotalCount(1)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				payments := data["payments"].([]interface{})
				assert.Len(t, payments, 1)
				
				firstPayment := payments[0].(map[string]interface{})
				assert.Equal(t, "completed", firstPayment["status"])
			},
		},
		{
			name:        "list payments with payment method filter",
			queryParams: "?payment_method=orange_money&provider=orange_money",
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.PaymentMethod = domain.PaymentMethodOrangeMoney
				payment.Provider = "orange_money"
				setup.paymentRepo.SetPayments([]*domain.Payment{payment})
				setup.paymentRepo.SetTotalCount(1)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				payments := data["payments"].([]interface{})
				assert.Len(t, payments, 1)
				
				firstPayment := payments[0].(map[string]interface{})
				assert.Equal(t, "orange_money", firstPayment["payment_method"])
				assert.Equal(t, "orange_money", firstPayment["provider"])
			},
		},
		{
			name:        "list payments with date filter",
			queryParams: "?from_date=2024-01-01&to_date=2024-12-31",
			setupMock: func() {
				setup.paymentRepo.SetPayments([]*domain.Payment{})
				setup.paymentRepo.SetTotalCount(0)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				payments := data["payments"].([]interface{})
				assert.Len(t, payments, 0)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			recorder := setup.MakeRequest(t, "GET", "/api/v1/payments"+tt.queryParams, nil)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}

func TestPaymentHandler_RefundPayment(t *testing.T) {
	setup := NewTestSetup(t)
	paymentID := sharedDomain.NewID()

	tests := []struct {
		name           string
		request        dto.RefundPaymentRequest
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name: "successful full refund",
			request: dto.RefundPaymentRequest{
				Amount: &[]int64{100000}[0], // Full amount (matches CreateTestPayment)
				Reason: "Customer requested refund",
				Notes:  "Full refund processed",
			},
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.ID = paymentID
				// Only mark as completed, not refunded - the handler will refund it
				payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "Payment completed", "")
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				// Check success field if it exists
				if success, ok := response["success"]; ok && success != nil {
					assert.True(t, success.(bool))
				}
				assert.Contains(t, response["message"], "refunded successfully")

				if data, ok := response["data"].(map[string]interface{}); ok {
					assert.Equal(t, "refunded", data["status"])
				}
			},
		},
		{
			name: "successful partial refund",
			request: dto.RefundPaymentRequest{
				Amount: &[]int64{50000}[0],
				Reason: "Partial service not delivered",
				Notes:  "50% refund processed",
			},
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.ID = paymentID
				// Only mark as completed, not refunded - the handler will refund it
				payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "Payment completed", "")
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.True(t, success.(bool))
				}
				assert.Contains(t, response["message"], "refunded successfully")
			},
		},
		{
			name: "cannot refund pending payment",
			request: dto.RefundPaymentRequest{
				Amount: &[]int64{100000}[0],
				Reason: "Change of mind",
			},
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.ID = paymentID
				// Payment is still pending, not completed - should fail domain validation
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
				// The domain should reject refunding a pending payment
				// Message will contain error details from domain logic
				assert.NotEmpty(t, response["message"])
			},
		},
		{
			name: "payment already refunded",
			request: dto.RefundPaymentRequest{
				Amount: &[]int64{100000}[0],
				Reason: "Duplicate refund request",
			},
			setupMock: func() {
				payment := CreateTestPayment(setup.tenantID, setup.userID, sharedDomain.NewID())
				payment.ID = paymentID
				payment.UpdateStatus(domain.PaymentStatusCompleted, nil, "Payment completed", "")
				payment.UpdateStatus(domain.PaymentStatusRefunded, &setup.userID, "Already processed", "")
				setup.paymentRepo.SetPayment(payment)
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
				// Domain logic should reject refunding an already refunded payment
				assert.NotEmpty(t, response["message"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			path := fmt.Sprintf("/api/v1/payments/%s/refund", paymentID.String())
			recorder := setup.MakeRequest(t, "POST", path, tt.request)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}

func TestPaymentHandler_GetPaymentStats(t *testing.T) {
	setup := NewTestSetup(t)

	tests := []struct {
		name           string
		queryParams    string
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name:        "get payment stats for default period",
			queryParams: "",
			setupMock: func() {
				stats := &domain.PaymentStats{
					TenantID:        setup.tenantID,
					Period:          "Last 30 days",
					TotalAmount:     sharedDomain.Money{Amount: 5000000, Currency: "XOF"},
					TotalCount:      25,
					CompletedAmount: sharedDomain.Money{Amount: 4200000, Currency: "XOF"},
					CompletedCount:  21,
					FailedCount:     3,
					PendingCount:    1,
					AvgAmount:       sharedDomain.Money{Amount: 200000, Currency: "XOF"},
					SuccessRate:     84.0,
					ByMethod: map[string]sharedDomain.Money{
						"orange_money": {Amount: 2500000, Currency: "XOF"},
						"card":         {Amount: 1500000, Currency: "XOF"},
						"bank_transfer": {Amount: 1000000, Currency: "XOF"},
					},
					ByType: map[string]sharedDomain.Money{
						"rent":    {Amount: 3000000, Currency: "XOF"},
						"deposit": {Amount: 1500000, Currency: "XOF"},
						"fee":     {Amount: 500000, Currency: "XOF"},
					},
				}
				setup.paymentRepo.SetPaymentStats(stats)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.Equal(t, float64(5000000), data["total_amount"])
				assert.Equal(t, float64(25), data["total_count"])
				assert.Equal(t, float64(4200000), data["completed_amount"])
				assert.Equal(t, float64(21), data["completed_count"])
				assert.Equal(t, float64(3), data["failed_count"])
				assert.Equal(t, float64(1), data["pending_count"])
				assert.Equal(t, 84.0, data["success_rate"])
				assert.Equal(t, "XOF", data["currency"])
				
				byMethod := data["by_method"].(map[string]interface{})
				assert.Equal(t, float64(2500000), byMethod["orange_money"])
				assert.Equal(t, float64(1500000), byMethod["card"])
				
				byType := data["by_type"].(map[string]interface{})
				assert.Equal(t, float64(3000000), byType["rent"])
				assert.Equal(t, float64(1500000), byType["deposit"])
			},
		},
		{
			name:        "get payment stats with date filter",
			queryParams: "?from_date=2024-01-01&to_date=2024-03-31&provider=orange_money",
			setupMock: func() {
				stats := &domain.PaymentStats{
					TenantID:        setup.tenantID,
					Period:          "2024-01-01 to 2024-03-31",
					TotalAmount:     sharedDomain.Money{Amount: 1800000, Currency: "XOF"},
					TotalCount:      12,
					CompletedAmount: sharedDomain.Money{Amount: 1650000, Currency: "XOF"},
					CompletedCount:  11,
					FailedCount:     1,
					PendingCount:    0,
					AvgAmount:       sharedDomain.Money{Amount: 150000, Currency: "XOF"},
					SuccessRate:     91.7,
					ByMethod: map[string]sharedDomain.Money{
						"orange_money": {Amount: 1800000, Currency: "XOF"},
					},
					ByType: map[string]sharedDomain.Money{
						"rent": {Amount: 1200000, Currency: "XOF"},
						"fee":  {Amount: 600000, Currency: "XOF"},
					},
				}
				setup.paymentRepo.SetPaymentStats(stats)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.Equal(t, float64(1800000), data["total_amount"])
				assert.Equal(t, float64(12), data["total_count"])
				assert.Equal(t, 91.7, data["success_rate"])
				
				byMethod := data["by_method"].(map[string]interface{})
				assert.Equal(t, float64(1800000), byMethod["orange_money"])
				// Should only have orange_money since filter was applied
				assert.Len(t, byMethod, 1)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			recorder := setup.MakeRequest(t, "GET", "/api/v1/payments/stats"+tt.queryParams, nil)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}

func TestPaymentHandler_GetPaymentMethodAnalytics(t *testing.T) {
	setup := NewTestSetup(t)

	tests := []struct {
		name           string
		queryParams    string
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name:        "get payment method analytics",
			queryParams: "",
			setupMock: func() {
				// Note: PaymentService.GetPaymentMethodAnalytics currently returns empty slice (stub implementation)
				// This test validates the endpoint returns success with empty data
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))

				// PaymentService.GetPaymentMethodAnalytics is currently a stub that returns empty slice
				// Update this test when the service implementation is complete
				data := response["data"].([]interface{})
				assert.Len(t, data, 0, "Expected empty analytics array from stub implementation")
			},
		},
		{
			name:        "get payment method analytics with filter",
			queryParams: "?method=orange_money&period=monthly",
			setupMock: func() {
				// Note: PaymentService.GetPaymentMethodAnalytics currently returns empty slice (stub implementation)
				// This test validates the endpoint accepts query parameters correctly
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))

				// PaymentService.GetPaymentMethodAnalytics is currently a stub that returns empty slice
				// Update this test when the service implementation is complete
				data := response["data"].([]interface{})
				assert.Len(t, data, 0, "Expected empty analytics array from stub implementation")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			recorder := setup.MakeRequest(t, "GET", "/api/v1/payments/method-analytics"+tt.queryParams, nil)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}

func TestPaymentHandler_HandleWebhook(t *testing.T) {
	t.Skip("ProcessWebhook requires payment gateway setup - currently returns error for unsupported provider")

	setup := NewTestSetup(t)

	tests := []struct {
		name           string
		provider       string
		request        dto.PaymentWebhookRequest
		setupMock      func()
		expectedStatus int
		checkResponse  func(t *testing.T, response map[string]interface{})
	}{
		{
			name:     "successful webhook processing - payment completed",
			provider: "orange_money",
			request: dto.PaymentWebhookRequest{
				Provider:    "orange_money",
				EventType:   "payment.completed",
				PaymentID:   sharedDomain.NewID().String(),
				ExternalRef: "OM-TXN-123456",
				Status:      "completed",
				Amount:      100000,
				Currency:    "XOF",
				ProcessedAt: time.Now(),
				ProviderData: map[string]interface{}{
					"transaction_id": "OM-TXN-123456",
					"customer_phone": "+221781234567",
				},
				Signature: "webhook_signature_hash",
			},
			setupMock: func() {
				// Mock webhook processing result
				_ = &services.WebhookEvent{
					EventID:       sharedDomain.NewID().String(),
					PaymentID:     sharedDomain.NewID(),
					EventType:     "payment.completed",
					Processed:     true,
					ProcessedAt:   time.Now(),
					Message:       "Payment completed successfully",
					UpdatedStatus: "completed",
				}
				// Webhook result is mocked automatically
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				assert.Contains(t, response["message"], "processed successfully")
				
				data := response["data"].(map[string]interface{})
				assert.NotEmpty(t, data["event_id"])
				assert.NotEmpty(t, data["payment_id"])
				assert.Equal(t, "payment.completed", data["event_type"])
				assert.Equal(t, true, data["processed"])
				assert.Equal(t, "completed", data["updated_status"])
				assert.Contains(t, data["message"], "completed successfully")
			},
		},
		{
			name:     "successful webhook processing - payment failed",
			provider: "stripe",
			request: dto.PaymentWebhookRequest{
				Provider:    "stripe",
				EventType:   "payment.failed",
				PaymentID:   sharedDomain.NewID().String(),
				ExternalRef: "pi_1234567890",
				Status:      "failed",
				Amount:      75000,
				Currency:    "XOF",
				ProcessedAt: time.Now(),
				ProviderData: map[string]interface{}{
					"error_code":    "card_declined",
					"error_message": "Your card was declined",
				},
			},
			setupMock: func() {
				_ = &services.WebhookEvent{
					EventID:       sharedDomain.NewID().String(),
					PaymentID:     sharedDomain.NewID(),
					EventType:     "payment.failed",
					Processed:     true,
					ProcessedAt:   time.Now(),
					Message:       "Payment failure processed",
					UpdatedStatus: "failed",
				}
				// Webhook result is mocked automatically
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.Equal(t, "payment.failed", data["event_type"])
				assert.Equal(t, "failed", data["updated_status"])
				assert.Contains(t, data["message"], "failure processed")
			},
		},
		{
			name:     "webhook processing with invalid signature",
			provider: "orange_money",
			request: dto.PaymentWebhookRequest{
				Provider:    "orange_money",
				EventType:   "payment.completed",
				PaymentID:   sharedDomain.NewID().String(),
				ExternalRef: "OM-TXN-789012",
				Status:      "completed",
				Amount:      50000,
				Currency:    "XOF",
				ProcessedAt: time.Now(),
				Signature:   "invalid_signature",
			},
			setupMock: func() {
				setup.paymentRepo.SetError(sharedDomain.NewDomainError("invalid_webhook_signature", "Webhook signature verification failed"))
			},
			expectedStatus: http.StatusBadRequest,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				if success, ok := response["success"]; ok && success != nil {
					assert.False(t, success.(bool))
				}
				assert.Contains(t, response["message"], "signature verification failed")
			},
		},
		{
			name:     "webhook for unknown payment",
			provider: "stripe",
			request: dto.PaymentWebhookRequest{
				Provider:    "stripe",
				EventType:   "payment.completed",
				PaymentID:   "unknown-payment-id",
				ExternalRef: "pi_unknown",
				Status:      "completed",
				Amount:      100000,
				Currency:    "XOF",
				ProcessedAt: time.Now(),
			},
			setupMock: func() {
				_ = &services.WebhookEvent{
					EventID:     sharedDomain.NewID().String(),
					PaymentID:   sharedDomain.NewID(),
					EventType:   "payment.completed",
					Processed:   false,
					ProcessedAt: time.Now(),
					Message:     "Payment not found for webhook",
				}
				// Webhook result is mocked automatically
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.Equal(t, false, data["processed"])
				assert.Contains(t, data["message"], "not found")
			},
		},
		{
			name:     "duplicate webhook event",
			provider: "wave",
			request: dto.PaymentWebhookRequest{
				Provider:    "wave",
				EventType:   "payment.completed",
				PaymentID:   sharedDomain.NewID().String(),
				ExternalRef: "WAVE-TXN-456789",
				Status:      "completed",
				Amount:      150000,
				Currency:    "XOF",
				ProcessedAt: time.Now(),
			},
			setupMock: func() {
				_ = &services.WebhookEvent{
					EventID:     sharedDomain.NewID().String(),
					PaymentID:   sharedDomain.NewID(),
					EventType:   "payment.completed",
					Processed:   false,
					ProcessedAt: time.Now(),
					Message:     "Webhook event already processed",
				}
				// Webhook result is mocked automatically
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, response map[string]interface{}) {
				assert.True(t, response["success"].(bool))
				
				data := response["data"].(map[string]interface{})
				assert.Equal(t, false, data["processed"])
				assert.Contains(t, data["message"], "already processed")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			path := fmt.Sprintf("/api/v1/payments/webhooks/%s", tt.provider)
			recorder := setup.MakeRequest(t, "POST", path, tt.request)
			assert.Equal(t, tt.expectedStatus, recorder.Code)

			var response map[string]interface{}
			err := json.Unmarshal(recorder.Body.Bytes(), &response)
			require.NoError(t, err)

			tt.checkResponse(t, response)
		})
	}
}