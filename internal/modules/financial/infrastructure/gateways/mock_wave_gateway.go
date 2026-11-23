package gateways

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// mock_wave_gateway.go — a MOCK that faithfully emulates Wave's Checkout API shape
// (mobile-money Phase 1), so the FE/e2e exercise the real redirect+webhook UX and
// the real WaveWebhookParser/validator are written against faithful traffic. Going
// live = drop `wave` from MOMO_MOCK_PROVIDERS + store real keys; nothing else changes.
//
// Shape mirrored from https://docs.wave.com/checkout :
//   - initiate returns a `wave_launch_url` (RedirectURL) + a `cos-…` session id
//   - the callback is `checkout.session.completed` carrying our `client_reference`
//   - the callback is signed with `Wave-Signature: t=<ts>,v1=<HMAC-SHA256(t.body)>`
//
// Outcome is derived from the payer MSISDN and encoded in the session id (so a later
// GetPaymentStatus — the reconciliation path — resolves identically, stateless).

// MockWaveConfig configures the mock Wave gateway (from a tenant's `wave` credential).
type MockWaveConfig struct {
	APIKey          string
	WebhookSecret   string
	BaseURL         string
	CallbackBaseURL string
	HTTPClient      sharedDomain.HTTPClient
}

// MockWaveGateway is the mock Wave adapter.
type MockWaveGateway struct {
	apiKey          string
	webhookSecret   string
	baseURL         string
	callbackBaseURL string
	httpClient      sharedDomain.HTTPClient
	logger          sharedDomain.Logger
}

// NewMockWaveGateway builds the mock Wave gateway.
func NewMockWaveGateway(config MockWaveConfig, logger sharedDomain.Logger) *MockWaveGateway {
	return &MockWaveGateway{
		apiKey:          config.APIKey,
		webhookSecret:   config.WebhookSecret,
		baseURL:         config.BaseURL,
		callbackBaseURL: config.CallbackBaseURL,
		httpClient:      config.HTTPClient,
		logger:          logger,
	}
}

const waveWebhookPath = "/api/v1/payments/webhooks/wave"
const waveSessionPrefix = "cos" // Wave checkout session id prefix

// ProcessPayment creates a checkout session: returns pending + a wave_launch_url and
// a `cos-<outcome>-<rand>` session id, and (approve/decline) emits a signed webhook.
func (g *MockWaveGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	outcome := outcomeForMSISDN(request.PayerPhone)
	sessionID := fmt.Sprintf("%s-%s-%s", waveSessionPrefix, outcome, sharedDomain.NewID().String()[:8])
	// wave_launch_url shape, plus the payment context so the dev-only mock
	// checkout page (cmd/api/bootstrap/modules/momo_mock_checkout.go) can
	// render it without a lookup.
	launchURL := strings.TrimRight(g.baseURL, "/") + "/c/" + sessionID + mockCheckoutQuery(request.Amount, request.Reference) + mockReturnParam(request.ReturnURL)

	if g.logger != nil {
		g.logger.Info("Mock Wave checkout session created",
			sharedDomain.Field{Key: "session_id", Value: sessionID},
			sharedDomain.Field{Key: "outcome", Value: string(outcome)},
		)
	}

	if g.callbackBaseURL != "" && g.httpClient != nil && request.Reference != "" {
		if status := callbackStatusFor(outcome); status != "" {
			ref, sid := request.Reference, sessionID
			// Defer settlement to the renter's action on the hosted checkout page:
			// the mock checkout "Pay" button fires this, "Cancel" drops it. Real
			// Wave fires its webhook only on completion — so an abandoned/cancelled
			// checkout must NOT settle (previously it did, via an eager emit).
			ArmMockConfirmation(sid, func() { g.emitCallback(ref, sid, status) })
		}
	}

	return &services.PaymentResult{
		ExternalID:  sessionID,
		Status:      domain.PaymentStatusPending,
		Amount:      request.Amount,
		RedirectURL: launchURL,
		PaymentData: map[string]interface{}{"wave_launch_url": launchURL, "outcome": string(outcome)},
	}, nil
}

// GetPaymentStatus resolves the outcome encoded in the session id (reconciliation path).
func (g *MockWaveGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	now := time.Now().UTC()
	st := &services.PaymentStatus{ExternalID: externalID, ProcessedAt: &now}
	switch parseSessionOutcome(externalID, waveSessionPrefix) {
	case mockOutcomeApprove:
		st.Status = domain.PaymentStatusCompleted
	case mockOutcomeDecline:
		st.Status = domain.PaymentStatusFailed
		st.FailureReason = "wave payment declined"
	default:
		st.Status = domain.PaymentStatusPending
		st.ProcessedAt = nil
	}
	return st, nil
}

// RefundPayment simulates an immediate refund.
func (g *MockWaveGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	return &services.RefundResult{
		RefundID:    fmt.Sprintf("%s-refund-%s", waveSessionPrefix, sharedDomain.NewID().String()[:8]),
		Status:      "succeeded",
		Amount:      amount,
		ProcessedAt: time.Now().UTC(),
	}, nil
}

// ValidateWebhook verifies Wave's `Wave-Signature: t=<ts>,v1=<hmac>` header against
// the RAW body (do not re-serialize) with the tenant's webhook secret.
func (g *MockWaveGateway) ValidateWebhook(payload []byte, signature string) error {
	ts, v1 := parseWaveSignature(signature)
	if v1 == "" {
		return fmt.Errorf("malformed Wave-Signature header")
	}
	if !hmac.Equal([]byte(v1), []byte(g.signWave(ts, payload))) {
		return fmt.Errorf("invalid Wave webhook signature")
	}
	return nil
}

// signWave computes v1 = HMAC-SHA256(secret, "<t>.<body>"), Wave's signed content.
func (g *MockWaveGateway) signWave(ts string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(g.webhookSecret))
	mac.Write([]byte(ts + "."))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// buildWaveCallback builds the checkout.session.completed body + the Wave-Signature
// header value it is signed with.
func (g *MockWaveGateway) buildWaveCallback(reference, sessionID string, status domain.PaymentStatus) (payload []byte, sigHeader string) {
	paymentStatus := "cancelled"
	if status == domain.PaymentStatusCompleted {
		paymentStatus = "succeeded"
	}
	payload, _ = json.Marshal(map[string]interface{}{
		"type": "checkout.session.completed",
		"data": map[string]interface{}{
			"id":               sessionID,
			"client_reference": reference,
			"transaction_id":   "T" + sessionID,
			"payment_status":   paymentStatus,
			"checkout_status":  "complete",
		},
	})
	ts := strconv.FormatInt(time.Now().UTC().Unix(), 10)
	return payload, fmt.Sprintf("t=%s,v1=%s", ts, g.signWave(ts, payload))
}

func (g *MockWaveGateway) emitCallback(reference, sessionID string, status domain.PaymentStatus) {
	payload, sigHeader := g.buildWaveCallback(reference, sessionID, status)
	url := strings.TrimRight(g.callbackBaseURL, "/") + waveWebhookPath
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := g.httpClient.Request(ctx, "POST", url, payload, map[string]string{
		"Content-Type":   "application/json",
		"Wave-Signature": sigHeader,
	}); err != nil && g.logger != nil {
		g.logger.Warn("Mock Wave webhook callback failed",
			sharedDomain.Field{Key: "reference", Value: reference},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}
}

// parseWaveSignature splits "t=<ts>,v1=<sig>" into its parts.
func parseWaveSignature(h string) (ts, v1 string) {
	for _, part := range strings.Split(h, ",") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			ts = kv[1]
		case "v1":
			v1 = kv[1]
		}
	}
	return ts, v1
}

// parseSessionOutcome extracts the outcome from a "<prefix>-<outcome>-<rand>" id.
func parseSessionOutcome(externalID, prefix string) mockOutcome {
	parts := strings.Split(externalID, "-")
	if len(parts) >= 2 && parts[0] == prefix {
		return mockOutcome(parts[1])
	}
	return mockOutcomeTimeout
}
