package gateways

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// mock_momo_gateway.go — a MOCK mobile-money provider (mobile-money Phase 1). It
// implements services.PaymentGateway so the whole async chain — per-tenant
// credential resolution, webhook signature validation, settle-then-post, and the
// reconciliation sweeper — can be exercised end-to-end with NO real operator.
//
// It is deterministic and stateless: the desired outcome is derived from the payer
// MSISDN at ProcessPayment and encoded into the returned external id, so a later
// GetPaymentStatus (the reconciliation path) resolves to the same outcome without
// server-side state. The signed-webhook emission (the callback path) is wired in a
// follow-up; ValidateWebhook here already verifies the HMAC the mock produces.
//
// MSISDN outcome convention (suffix of the digits):
//   - ...0000 → decline (failed)
//   - ...9999 → timeout (stays pending; the sweeper eventually expires it)
//   - anything else → approve (completed)

// MockMomoConfig configures the mock gateway (from a tenant's mock_momo credential).
type MockMomoConfig struct {
	MerchantID    string
	WebhookSecret string
	BaseURL       string

	// CallbackBaseURL is where the mock POSTs its signed webhook callback (our own
	// public base, e.g. http://localhost:8080). Empty → no callback is emitted and
	// the reconciliation sweeper resolves the payment instead.
	CallbackBaseURL string
	// HTTPClient is used to deliver the callback. Nil → no callback emitted.
	HTTPClient sharedDomain.HTTPClient
}

// MockMomoGateway is the mock provider adapter.
type MockMomoGateway struct {
	merchantID      string
	webhookSecret   string
	baseURL         string
	callbackBaseURL string
	httpClient      sharedDomain.HTTPClient
	logger          sharedDomain.Logger
}

// NewMockMomoGateway builds the mock gateway.
func NewMockMomoGateway(config MockMomoConfig, logger sharedDomain.Logger) *MockMomoGateway {
	return &MockMomoGateway{
		merchantID:      config.MerchantID,
		webhookSecret:   config.WebhookSecret,
		baseURL:         config.BaseURL,
		callbackBaseURL: config.CallbackBaseURL,
		httpClient:      config.HTTPClient,
		logger:          logger,
	}
}

// mockWebhookPath is the endpoint the mock posts its callback to.
const mockWebhookPath = "/api/v1/payments/webhooks/mock_momo"

type mockOutcome string

const (
	mockOutcomeApprove mockOutcome = "approve"
	mockOutcomeDecline mockOutcome = "decline"
	mockOutcomeTimeout mockOutcome = "timeout"

	mockExternalPrefix = "MOCK"
)

// ProcessPayment always returns pending (mobile money is async); the outcome is
// derived from the MSISDN and encoded in the external id for later resolution.
func (g *MockMomoGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	outcome := outcomeForMSISDN(request.PayerPhone)
	externalID := fmt.Sprintf("%s-%s-%s", mockExternalPrefix, outcome, sharedDomain.NewID().String()[:8])

	if g.logger != nil {
		g.logger.Info("Mock momo payment initiated",
			sharedDomain.Field{Key: "external_id", Value: externalID},
			sharedDomain.Field{Key: "outcome", Value: string(outcome)},
			sharedDomain.Field{Key: "payer_phone", Value: request.PayerPhone},
		)
	}

	// Emit a signed async webhook callback into the real webhook path (unless the
	// outcome is timeout, which leaves the payment for the reconciliation sweeper).
	// Requires a callback URL + HTTP client + our reference to echo back.
	if g.callbackBaseURL != "" && g.httpClient != nil && request.Reference != "" {
		if cbStatus := callbackStatusFor(outcome); cbStatus != "" {
			ref, extID := request.Reference, externalID
			go g.emitCallback(ref, extID, cbStatus)
		}
	}

	return &services.PaymentResult{
		ExternalID: externalID,
		Status:     domain.PaymentStatusPending,
		Amount:     request.Amount,
		PaymentData: map[string]interface{}{
			"mock":     true,
			"outcome":  string(outcome),
			"merchant": g.merchantID,
		},
	}, nil
}

// GetPaymentStatus resolves the outcome encoded in the external id. This is what
// lets the reconciliation sweeper drive a mock payment to a terminal state.
func (g *MockMomoGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	now := time.Now().UTC()
	status := &services.PaymentStatus{ExternalID: externalID, ProcessedAt: &now}
	switch parseMockOutcome(externalID) {
	case mockOutcomeApprove:
		status.Status = domain.PaymentStatusCompleted
	case mockOutcomeDecline:
		status.Status = domain.PaymentStatusFailed
		status.FailureReason = "mock decline"
	default: // timeout / unknown → still pending
		status.Status = domain.PaymentStatusPending
		status.ProcessedAt = nil
	}
	return status, nil
}

// RefundPayment simulates an immediate successful refund.
func (g *MockMomoGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	return &services.RefundResult{
		RefundID:    fmt.Sprintf("%s-REFUND-%s", mockExternalPrefix, sharedDomain.NewID().String()[:8]),
		Status:      "completed",
		Amount:      amount,
		ProcessedAt: time.Now().UTC(),
	}, nil
}

// ValidateWebhook verifies the HMAC-SHA256 signature the mock emits over the raw
// payload with the tenant's webhook secret.
func (g *MockMomoGateway) ValidateWebhook(payload []byte, signature string) error {
	expected := g.Sign(payload)
	if !hmac.Equal([]byte(signature), []byte(expected)) {
		return fmt.Errorf("invalid mock webhook signature")
	}
	return nil
}

// Sign returns the HMAC-SHA256 hex signature for a payload. Exported so the (future)
// callback emitter signs with the exact scheme ValidateWebhook verifies.
func (g *MockMomoGateway) Sign(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(g.webhookSecret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// outcomeForMSISDN maps a payer phone to a deterministic outcome (see file header).
func outcomeForMSISDN(phone string) mockOutcome {
	digits := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, phone)
	switch {
	case strings.HasSuffix(digits, "0000"):
		return mockOutcomeDecline
	case strings.HasSuffix(digits, "9999"):
		return mockOutcomeTimeout
	default:
		return mockOutcomeApprove
	}
}

// parseMockOutcome extracts the outcome from a mock external id (MOCK-<outcome>-<rand>).
func parseMockOutcome(externalID string) mockOutcome {
	parts := strings.Split(externalID, "-")
	if len(parts) >= 2 && parts[0] == mockExternalPrefix {
		return mockOutcome(parts[1])
	}
	return mockOutcomeTimeout // unknown → treat as unresolved
}

// mockCheckoutQuery builds the `?amount=&currency=&ref=` query string appended
// to the mock hosted-checkout launch URL (see momo_mock_checkout.go), so the
// dev-only checkout page can render the payment context without any lookup.
// Values are URL-encoded by url.Values; the path shape (/c/<id>, /webpayment/<id>)
// is left untouched so outcome/session parsing elsewhere is unaffected.
func mockCheckoutQuery(amount sharedDomain.Money, reference string) string {
	q := url.Values{}
	q.Set("amount", strconv.FormatInt(amount.Amount, 10))
	q.Set("currency", amount.Currency)
	if reference != "" {
		q.Set("ref", reference)
	}
	return "?" + q.Encode()
}

// mockReturnParam carries the payer's return page (e.g. a payment link) to the
// mock checkout page; empty when the payer returns to the portal.
func mockReturnParam(returnURL string) string {
	if returnURL == "" {
		return ""
	}
	return "&return=" + url.QueryEscape(returnURL)
}

// callbackStatusFor maps an outcome to the status the mock reports in its webhook
// callback. Timeout → "" (no callback; the sweeper handles it).
func callbackStatusFor(outcome mockOutcome) domain.PaymentStatus {
	switch outcome {
	case mockOutcomeApprove:
		return domain.PaymentStatusCompleted
	case mockOutcomeDecline:
		return domain.PaymentStatusFailed
	default:
		return ""
	}
}

// buildCallbackPayload builds the (JSON) webhook body the mock posts back and its
// HMAC signature. The body follows the MAAGI convention the generic parser reads
// (reference / transaction_id / status). Exported shape is tested directly; the
// signature verifies against ValidateWebhook.
func (g *MockMomoGateway) buildCallbackPayload(reference, externalID string, status domain.PaymentStatus) ([]byte, string) {
	payload, _ := json.Marshal(map[string]interface{}{
		"reference":      reference,
		"transaction_id": externalID,
		"status":         string(status),
	})
	return payload, g.Sign(payload)
}

// emitCallback POSTs the signed callback to our own webhook endpoint, driving the
// real settle-then-post → outbox → ledger path. Runs in a goroutine with its own
// context (the initiation request context is already gone).
func (g *MockMomoGateway) emitCallback(reference, externalID string, status domain.PaymentStatus) {
	payload, sig := g.buildCallbackPayload(reference, externalID, status)
	url := strings.TrimRight(g.callbackBaseURL, "/") + mockWebhookPath
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := g.httpClient.Request(ctx, "POST", url, payload, map[string]string{
		"Content-Type": "application/json",
		"X-Signature":  sig,
	}); err != nil && g.logger != nil {
		g.logger.Warn("Mock momo webhook callback failed",
			sharedDomain.Field{Key: "reference", Value: reference},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}
}
