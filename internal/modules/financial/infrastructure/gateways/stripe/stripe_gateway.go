package stripe

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// StripeGateway is a lightweight placeholder adapter for Stripe.
// It implements the PaymentGateway interface defined by the payment service.
// This implementation is intentionally simple so it can be used as a drop-in
// provider for local/dev environments and later replaced with a real SDK-backed
// implementation.
type StripeGateway struct {
	apiKey string
}

// NewStripeGateway constructs a new StripeGateway. If apiKey is empty the gateway
// will operate in "mock" mode returning simulated responses.
func NewStripeGateway(apiKey string) *StripeGateway {
	return &StripeGateway{apiKey: apiKey}
}

// ProcessPayment simulates sending a payment to Stripe. In mock mode it returns
// a Pending status with a fake external ID and redirect URL for hosted payments.
func (g *StripeGateway) ProcessPayment(ctx context.Context, req services.PaymentRequest) (*services.PaymentResult, error) {
	// Basic input validation
	if req.Amount.Amount <= 0 {
		return nil, fmt.Errorf("invalid amount")
	}
	// If we have a Stripe secret key, create a Checkout Session so we can return
	// a hosted redirect URL. Otherwise fall back to mock behavior for local/dev.
	if g.apiKey != "" {
		// Build form values for Checkout Session creation
		form := url.Values{}
		form.Set("mode", "payment")
		// Success/Cancel URLs
		if req.ReturnURL != "" {
			form.Set("success_url", req.ReturnURL)
		} else {
			form.Set("success_url", "https://example.com/success")
		}
		if req.CancelURL != "" {
			form.Set("cancel_url", req.CancelURL)
		} else if req.ReturnURL != "" {
			form.Set("cancel_url", req.ReturnURL)
		} else {
			form.Set("cancel_url", "https://example.com/cancel")
		}

		// Payment method types
		form.Add("payment_method_types[]", "card")

		// Line item: unit amount expects integer in smallest currency unit
		// price_data sub-fields
		form.Set("line_items[0][price_data][currency]", req.Amount.Currency)
		form.Set("line_items[0][price_data][unit_amount]", strconv.FormatInt(req.Amount.Amount, 10))
		// Use description as product name when available
		prodName := req.Description
		if prodName == "" {
			prodName = "Payment"
		}
		form.Set("line_items[0][price_data][product_data][name]", prodName)
		form.Set("line_items[0][quantity]", "1")

		// Optional metadata: include tenant/payment references if present
		// (metadata keys must be flat strings)
		if req.Metadata != nil {
			for k, v := range req.Metadata {
				form.Set(fmt.Sprintf("metadata[%s]", k), fmt.Sprintf("%v", v))
			}
		}

		// Make HTTP request to Stripe
		stripeURL := "https://api.stripe.com/v1/checkout/sessions"
		client := &http.Client{Timeout: 10 * time.Second}
		httpReq, err := http.NewRequestWithContext(ctx, "POST", stripeURL, bytes.NewBufferString(form.Encode()))
		if err != nil {
			return nil, fmt.Errorf("failed to build stripe request: %w", err)
		}
		httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		// Use Bearer auth with secret key
		httpReq.Header.Set("Authorization", "Bearer "+g.apiKey)

		resp, err := client.Do(httpReq)
		if err != nil {
			return nil, fmt.Errorf("stripe request failed: %w", err)
		}
		defer resp.Body.Close()
		bodyBytes, _ := io.ReadAll(resp.Body)

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			// surface stripe's error payload when possible
			return nil, fmt.Errorf("stripe API returned status %d: %s", resp.StatusCode, string(bodyBytes))
		}

		var sessionResp struct {
			ID  string `json:"id"`
			URL string `json:"url"`
		}
		if err := json.Unmarshal(bodyBytes, &sessionResp); err != nil {
			return nil, fmt.Errorf("failed to parse stripe session response: %w", err)
		}

		// Defensive: if `url` was not present in the typed struct, try to
		// extract it from the raw JSON body in case of minor API shape
		// differences or additional nesting in some Stripe responses.
		if sessionResp.URL == "" {
			var raw map[string]interface{}
			if err := json.Unmarshal(bodyBytes, &raw); err == nil {
				if u, ok := raw["url"].(string); ok && u != "" {
					sessionResp.URL = u
				}
			}
		}

		// Ensure we have a usable redirect URL. Some Stripe accounts or API
		// versions may omit the `url` field while still returning an ID. If
		// that happens we construct a conservative fallback using the known
		// checkout URL pattern. This keeps the API caller experience stable.
		redirect := sessionResp.URL
		if redirect == "" && sessionResp.ID != "" {
			// Use the common hosted checkout pattern observed in Stripe responses.
			// Some responses include a `/c/pay/` path (with client/session id),
			// so prefer that form which matches returned URLs seen in the wild.
			redirect = "https://checkout.stripe.com/c/pay/" + sessionResp.ID
		}

		// Build result
		result := &services.PaymentResult{
			PaymentID:   sharedDomain.NewID().String(),
			ExternalID:  sessionResp.ID,
			Status:      domain.PaymentStatusPending,
			Amount:      req.Amount,
			RedirectURL: redirect,
			PaymentData: map[string]interface{}{
				"session_id":   sessionResp.ID,
				"raw_response": json.RawMessage(bodyBytes),
			},
		}

		return result, nil
	}

	// Fallback/mock behavior when no API key is set
	externalID := fmt.Sprintf("stripe_%s_%d", sharedDomain.NewID().String(), time.Now().Unix())
	result := &services.PaymentResult{
		PaymentID:  sharedDomain.NewID().String(),
		ExternalID: externalID,
		Status:     domain.PaymentStatusPending,
		Amount:     req.Amount,
		RedirectURL: func() string {
			// For card/hosted payment flows provide a placeholder redirect
			if req.PaymentMethod == domain.PaymentMethodCard {
				if os.Getenv("MAAGI_ENV") == "production" && g.apiKey != "" {
					return "https://checkout.stripe.com/pay/real-session"
				}
				return "https://checkout.stripe.com/pay/mock-session"
			}
			return ""
		}(),
	}

	return result, nil
}

// RefundPayment simulates refunds.
func (g *StripeGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	// In a real implementation we would call Stripe's refund API.
	return &services.RefundResult{
		RefundID:    fmt.Sprintf("rf_%s", sharedDomain.NewID().String()),
		Status:      "succeeded",
		Amount:      amount,
		ProcessedAt: time.Now(),
	}, nil
}

// GetPaymentStatus simulates status lookup using the external ID.
func (g *StripeGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	// Return a simulated completed status for any known-looking external ID
	return &services.PaymentStatus{
		ExternalID:  externalID,
		Status:      domain.PaymentStatusCompleted,
		Amount:      sharedDomain.Money{Amount: 0, Currency: "XOF"},
		ProcessedAt: func() *time.Time { t := time.Now(); return &t }(),
	}, nil
}

// ValidateWebhook is a placeholder that accepts all payloads when no API key is set.
// For a real integration this must verify signatures using Stripe's signing secret.
func (g *StripeGateway) ValidateWebhook(payload []byte, signature string) error {
	if g.apiKey == "" {
		// Mock mode - accept everything
		return nil
	}

	// Expect Stripe's signature header format: t=timestamp,v1=signature[,v0=...]
	if signature == "" {
		return fmt.Errorf("missing signature header")
	}

	signingSecret := os.Getenv("STRIPE_SIGNING_SECRET")
	if signingSecret == "" {
		return fmt.Errorf("missing STRIPE_SIGNING_SECRET environment variable")
	}

	// Parse signature header
	var timestamp string
	var v1 string
	parts := strings.Split(signature, ",")
	for _, p := range parts {
		kv := strings.SplitN(p, "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch kv[0] {
		case "t":
			timestamp = kv[1]
		case "v1":
			v1 = kv[1]
		}
	}
	if timestamp == "" || v1 == "" {
		return fmt.Errorf("invalid signature header format")
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid signature timestamp: %w", err)
	}

	// Reject events older than 5 minutes to avoid replay attacks
	now := time.Now().Unix()
	if ts < now-300 || ts > now+300 {
		return fmt.Errorf("signature timestamp outside tolerance")
	}

	signedPayload := fmt.Sprintf("%d.%s", ts, string(payload))
	mac := hmac.New(sha256.New, []byte(signingSecret))
	mac.Write([]byte(signedPayload))
	expected := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(expected), []byte(v1)) {
		return fmt.Errorf("signature mismatch")
	}

	return nil
}
