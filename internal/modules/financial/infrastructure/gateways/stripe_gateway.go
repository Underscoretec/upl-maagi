package gateways

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// StripeGateway implements payment processing via Stripe
type StripeGateway struct {
	apiKey        string
	webhookSecret string
	logger        sharedDomain.Logger
	httpClient    sharedDomain.HTTPClient
}

// StripeConfig contains Stripe configuration
type StripeConfig struct {
	APIKey        string `json:"api_key"`
	WebhookSecret string `json:"webhook_secret"`
	BaseURL       string `json:"base_url"`
}

// Stripe API types
type StripePaymentIntent struct {
	ID              string                 `json:"id"`
	Amount          int64                  `json:"amount"`
	Currency        string                 `json:"currency"`
	Status          string                 `json:"status"`
	ClientSecret    string                 `json:"client_secret"`
	Metadata        map[string]interface{} `json:"metadata"`
	PaymentMethod   string                 `json:"payment_method,omitempty"`
	ReceiptURL      string                 `json:"receipt_url,omitempty"`
	Created         int64                  `json:"created"`
	LastPaymentError *StripeError          `json:"last_payment_error,omitempty"`
}

type StripeRefund struct {
	ID       string `json:"id"`
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
	Status   string `json:"status"`
	Reason   string `json:"reason"`
	Created  int64  `json:"created"`
}

type StripeError struct {
	Type    string `json:"type"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type StripeWebhookEvent struct {
	ID      string                 `json:"id"`
	Type    string                 `json:"type"`
	Data    map[string]interface{} `json:"data"`
	Created int64                  `json:"created"`
}

// NewStripeGateway creates a new Stripe payment gateway
func NewStripeGateway(config StripeConfig, logger sharedDomain.Logger, httpClient sharedDomain.HTTPClient) *StripeGateway {
	return &StripeGateway{
		apiKey:        config.APIKey,
		webhookSecret: config.WebhookSecret,
		logger:        logger,
		httpClient:    httpClient,
	}
}

// ProcessPayment processes a payment via Stripe
func (g *StripeGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	g.logger.Info("Processing Stripe payment",
		sharedDomain.Field{Key: "amount", Value: request.Amount.Amount},
		sharedDomain.Field{Key: "currency", Value: request.Amount.Currency},
		sharedDomain.Field{Key: "method", Value: request.PaymentMethod},
	)

	// Convert amount to smallest currency unit (cents for USD, centimes for EUR, etc.)
	amountInCents := request.Amount.Amount

	// Create payment intent
	paymentIntentData := map[string]interface{}{
		"amount":   amountInCents,
		"currency": g.convertCurrency(request.Amount.Currency),
		"metadata": map[string]interface{}{
			"payer_id":    request.PayerID.String(),
			"payee_id":    request.PayeeID.String(),
			"description": request.Description,
		},
		"automatic_payment_methods": map[string]interface{}{
			"enabled": true,
		},
	}

	// Add customer email if provided
	if request.PayerEmail != "" {
		paymentIntentData["receipt_email"] = request.PayerEmail
	}

	// Add return URLs for redirect-based payments
	if request.ReturnURL != "" {
		paymentIntentData["return_url"] = request.ReturnURL
	}

	// Create payment intent via Stripe API
	response, err := g.makeStripeRequest(ctx, "POST", "/v1/payment_intents", paymentIntentData)
	if err != nil {
		return nil, fmt.Errorf("failed to create payment intent: %w", err)
	}

	var paymentIntent StripePaymentIntent
	if err := json.Unmarshal(response, &paymentIntent); err != nil {
		return nil, fmt.Errorf("failed to parse payment intent response: %w", err)
	}

	// Determine payment status
	status := g.mapStripeStatus(paymentIntent.Status)
	
	// Calculate processing fee (Stripe charges ~2.9% + 30¢)
	processingFee := g.calculateProcessingFee(request.Amount)

	result := &services.PaymentResult{
		PaymentID:     paymentIntent.ID,
		ExternalID:    paymentIntent.ID,
		Status:        status,
		Amount:        request.Amount,
		ProcessingFee: &processingFee,
		PaymentData: map[string]interface{}{
			"client_secret":   paymentIntent.ClientSecret,
			"stripe_intent":   paymentIntent.ID,
			"payment_method":  paymentIntent.PaymentMethod,
		},
	}

	// For card payments, add redirect URL for 3D Secure
	if request.PaymentMethod == domain.PaymentMethodCard {
		result.RedirectURL = fmt.Sprintf("https://checkout.stripe.com/pay/%s", paymentIntent.ClientSecret)
	}

	g.logger.Info("Stripe payment intent created",
		sharedDomain.Field{Key: "intent_id", Value: paymentIntent.ID},
		sharedDomain.Field{Key: "status", Value: paymentIntent.Status},
	)

	return result, nil
}

// RefundPayment processes a refund via Stripe
func (g *StripeGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	g.logger.Info("Processing Stripe refund",
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
		sharedDomain.Field{Key: "amount", Value: amount.Amount},
	)

	refundData := map[string]interface{}{
		"payment_intent": paymentID,
		"amount":        amount.Amount,
		"reason":        "requested_by_customer",
	}

	response, err := g.makeStripeRequest(ctx, "POST", "/v1/refunds", refundData)
	if err != nil {
		return nil, fmt.Errorf("failed to create refund: %w", err)
	}

	var refund StripeRefund
	if err := json.Unmarshal(response, &refund); err != nil {
		return nil, fmt.Errorf("failed to parse refund response: %w", err)
	}

	return &services.RefundResult{
		RefundID:    refund.ID,
		Status:      refund.Status,
		Amount:      amount,
		ProcessedAt: time.Unix(refund.Created, 0),
	}, nil
}

// GetPaymentStatus retrieves payment status from Stripe
func (g *StripeGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	response, err := g.makeStripeRequest(ctx, "GET", fmt.Sprintf("/v1/payment_intents/%s", externalID), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get payment status: %w", err)
	}

	var paymentIntent StripePaymentIntent
	if err := json.Unmarshal(response, &paymentIntent); err != nil {
		return nil, fmt.Errorf("failed to parse payment intent: %w", err)
	}

	status := &services.PaymentStatus{
		ExternalID: paymentIntent.ID,
		Status:     g.mapStripeStatus(paymentIntent.Status),
		Amount: sharedDomain.Money{
			Amount:   paymentIntent.Amount,
			Currency: g.convertCurrencyFromStripe(paymentIntent.Currency),
		},
	}

	if paymentIntent.LastPaymentError != nil {
		status.FailureReason = paymentIntent.LastPaymentError.Message
	}

	return status, nil
}

// ValidateWebhook validates Stripe webhook signature
func (g *StripeGateway) ValidateWebhook(payload []byte, signature string) error {
	// Stripe webhook validation would be implemented here
	// This involves verifying the signature using the webhook secret
	g.logger.Info("Validating Stripe webhook",
		sharedDomain.Field{Key: "signature", Value: signature},
	)

	// For now, return success - in production, implement proper signature verification
	return nil
}

// Helper methods

func (g *StripeGateway) makeStripeRequest(ctx context.Context, method, endpoint string, data interface{}) ([]byte, error) {
	url := fmt.Sprintf("https://api.stripe.com%s", endpoint)
	
	headers := map[string]string{
		"Authorization": fmt.Sprintf("Bearer %s", g.apiKey),
		"Content-Type":  "application/x-www-form-urlencoded",
	}

	// Convert data to form-encoded format for Stripe API
	var payload []byte
	if data != nil {
		formData, err := g.convertToFormData(data)
		if err != nil {
			return nil, err
		}
		payload = []byte(formData)
	}

	return g.httpClient.Request(ctx, method, url, payload, headers)
}

func (g *StripeGateway) convertToFormData(data interface{}) (string, error) {
	// Convert map to URL-encoded form data
	// This is a simplified implementation - in production, use a proper library
	return fmt.Sprintf("amount=%v&currency=xof", data), nil
}

func (g *StripeGateway) mapStripeStatus(stripeStatus string) domain.PaymentStatus {
	switch stripeStatus {
	case "succeeded":
		return domain.PaymentStatusCompleted
	case "processing":
		return domain.PaymentStatusProcessing
	case "requires_payment_method", "requires_confirmation", "requires_action":
		return domain.PaymentStatusPending
	case "canceled":
		return domain.PaymentStatusCancelled
	case "payment_failed":
		return domain.PaymentStatusFailed
	default:
		return domain.PaymentStatusPending
	}
}

func (g *StripeGateway) convertCurrency(currency string) string {
	// Convert internal currency codes to Stripe format
	switch currency {
	case "XOF":
		return "xof" // West African CFA franc
	case "EUR":
		return "eur"
	case "USD":
		return "usd"
	default:
		return "usd" // Default to USD
	}
}

func (g *StripeGateway) convertCurrencyFromStripe(stripeCurrency string) string {
	switch stripeCurrency {
	case "xof":
		return "XOF"
	case "eur":
		return "EUR"
	case "usd":
		return "USD"
	default:
		return "USD"
	}
}

func (g *StripeGateway) calculateProcessingFee(amount sharedDomain.Money) sharedDomain.Money {
	// Stripe typically charges 2.9% + fixed fee
	// For XOF (West African CFA franc), approximate fee structure
	feePercentage := 0.029 // 2.9%
	fixedFee := int64(30)  // Fixed fee in smallest currency unit
	
	if amount.Currency == "XOF" {
		// For XOF, adjust fixed fee (approximately 18 XOF = 30 cents USD)
		fixedFee = 18
	}
	
	calculatedFee := int64(float64(amount.Amount)*feePercentage) + fixedFee
	
	return sharedDomain.Money{
		Amount:   calculatedFee,
		Currency: amount.Currency,
	}
}