package gateways

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// mock_orange_gateway.go — a MOCK that emulates Orange Money's Web Payment shape
// (mobile-money Phase 1), so the FE/e2e exercise the redirect+notif UX and the
// OrangeWebhookParser is written against faithful traffic.
//
// Shape mirrored from https://developer.orange.com/apis/om-webpay :
//   - initiate returns a `payment_url` (RedirectURL), a `pay_token`, and a per-txn
//     `notif_token`
//   - Orange POSTs `notif_url` server-to-server with {status, txnid, order_id}
//
// NOTE on validation: Orange's real notif carries a per-transaction `notif_token`
// (not a static secret). The agreed design (provider-flows doc §8) is to store that
// token on the payment at initiation and verify the notif against it — a webhook-flow
// enhancement scheduled with the REAL Orange adapter (Phase 2). This MOCK signs the
// notif with the tenant's webhook secret so it validates through the current stateless
// ValidateWebhook, and also returns/echoes `notif_token` for forward-compatibility.
// The redirect + reconciliation-sweep paths are fully faithful today.

// MockOrangeConfig configures the mock Orange gateway (from a tenant `orange_money` cred).
type MockOrangeConfig struct {
	MerchantID      string
	APIKey          string
	SecretKey       string
	WebhookSecret   string
	BaseURL         string
	CallbackBaseURL string
	HTTPClient      sharedDomain.HTTPClient
}

// MockOrangeGateway is the mock Orange Money adapter.
type MockOrangeGateway struct {
	merchantID      string
	webhookSecret   string
	baseURL         string
	callbackBaseURL string
	httpClient      sharedDomain.HTTPClient
	logger          sharedDomain.Logger
}

// NewMockOrangeGateway builds the mock Orange gateway.
func NewMockOrangeGateway(config MockOrangeConfig, logger sharedDomain.Logger) *MockOrangeGateway {
	return &MockOrangeGateway{
		merchantID:      config.MerchantID,
		webhookSecret:   config.WebhookSecret,
		baseURL:         config.BaseURL,
		callbackBaseURL: config.CallbackBaseURL,
		httpClient:      config.HTTPClient,
		logger:          logger,
	}
}

const orangeWebhookPath = "/api/v1/payments/webhooks/orange_money"
const orangeTokenPrefix = "OM"

// ProcessPayment creates a web payment: returns pending + a payment_url and a
// pay_token; (approve/decline) emits a signed notif carrying our order_id.
func (g *MockOrangeGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	outcome := outcomeForMSISDN(request.PayerPhone)
	payToken := fmt.Sprintf("%s-%s-%s", orangeTokenPrefix, outcome, sharedDomain.NewID().String()[:8])
	// payment_url shape, plus the payment context so the dev-only mock
	// checkout page (cmd/api/bootstrap/modules/momo_mock_checkout.go) can
	// render it without a lookup.
	paymentURL := strings.TrimRight(g.baseURL, "/") + "/webpayment/" + payToken + mockCheckoutQuery(request.Amount, request.Reference) + mockReturnParam(request.ReturnURL)
	notifToken := sharedDomain.NewID().String()

	if g.logger != nil {
		g.logger.Info("Mock Orange web payment created",
			sharedDomain.Field{Key: "pay_token", Value: payToken},
			sharedDomain.Field{Key: "outcome", Value: string(outcome)},
		)
	}

	if g.callbackBaseURL != "" && g.httpClient != nil && request.Reference != "" {
		if status := callbackStatusFor(outcome); status != "" {
			ref, tok, nt := request.Reference, payToken, notifToken
			// Defer settlement to the renter's action on the hosted checkout page
			// (mock "Pay" fires, "Cancel" drops) — matches real Orange Money, whose
			// notification fires only on completion, so a cancelled checkout no
			// longer settles (previously an eager emit settled it regardless).
			ArmMockConfirmation(tok, func() { g.emitNotif(ref, tok, nt, status) })
		}
	}

	return &services.PaymentResult{
		ExternalID:  payToken,
		Status:      domain.PaymentStatusPending,
		Amount:      request.Amount,
		RedirectURL: paymentURL,
		PaymentData: map[string]interface{}{
			"payment_url": paymentURL,
			"pay_token":   payToken,
			"notif_token": notifToken, // stored on the payment for Phase-2 per-txn verify
			"outcome":     string(outcome),
		},
	}, nil
}

// GetPaymentStatus resolves the outcome encoded in the pay_token (reconciliation path).
func (g *MockOrangeGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	now := time.Now().UTC()
	st := &services.PaymentStatus{ExternalID: externalID, ProcessedAt: &now}
	switch parseSessionOutcome(externalID, orangeTokenPrefix) {
	case mockOutcomeApprove:
		st.Status = domain.PaymentStatusCompleted
	case mockOutcomeDecline:
		st.Status = domain.PaymentStatusFailed
		st.FailureReason = "orange payment failed"
	default:
		st.Status = domain.PaymentStatusPending
		st.ProcessedAt = nil
	}
	return st, nil
}

// RefundPayment simulates an immediate refund.
func (g *MockOrangeGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	return &services.RefundResult{
		RefundID:    fmt.Sprintf("%s-refund-%s", orangeTokenPrefix, sharedDomain.NewID().String()[:8]),
		Status:      "SUCCESS",
		Amount:      amount,
		ProcessedAt: time.Now().UTC(),
	}, nil
}

// ValidateWebhook verifies the mock notif's HMAC (X-Signature) over the raw body with
// the tenant's webhook secret. (Real Orange: per-txn notif_token — see file header.)
func (g *MockOrangeGateway) ValidateWebhook(payload []byte, signature string) error {
	if !hmac.Equal([]byte(signature), []byte(g.sign(payload))) {
		return fmt.Errorf("invalid Orange notif signature")
	}
	return nil
}

func (g *MockOrangeGateway) sign(payload []byte) string {
	mac := hmac.New(sha256.New, []byte(g.webhookSecret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}

// buildNotif builds the Orange notif body + its X-Signature.
func (g *MockOrangeGateway) buildNotif(reference, payToken, notifToken string, status domain.PaymentStatus) (payload []byte, sig string) {
	omStatus := "FAILED"
	if status == domain.PaymentStatusCompleted {
		omStatus = "SUCCESS"
	}
	payload, _ = json.Marshal(map[string]interface{}{
		"status":      omStatus,
		"order_id":    reference,
		"txnid":       payToken,
		"notif_token": notifToken,
	})
	return payload, g.sign(payload)
}

func (g *MockOrangeGateway) emitNotif(reference, payToken, notifToken string, status domain.PaymentStatus) {
	payload, sig := g.buildNotif(reference, payToken, notifToken, status)
	url := strings.TrimRight(g.callbackBaseURL, "/") + orangeWebhookPath
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := g.httpClient.Request(ctx, "POST", url, payload, map[string]string{
		"Content-Type": "application/json",
		"X-Signature":  sig,
	}); err != nil && g.logger != nil {
		g.logger.Warn("Mock Orange notif callback failed",
			sharedDomain.Field{Key: "reference", Value: reference},
			sharedDomain.Field{Key: "error", Value: err.Error()},
		)
	}
}
