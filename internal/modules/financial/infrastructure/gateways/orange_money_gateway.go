package gateways

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// OrangeMoneyGateway implements payment processing via Orange Money API for West Africa
type OrangeMoneyGateway struct {
	merchantID    string
	apiKey        string
	secretKey     string
	baseURL       string
	webhookSecret string
	logger        sharedDomain.Logger
	httpClient    sharedDomain.HTTPClient
}

// OrangeMoneyConfig contains Orange Money configuration
type OrangeMoneyConfig struct {
	MerchantID    string `json:"merchant_id"`
	APIKey        string `json:"api_key"`
	SecretKey     string `json:"secret_key"`
	BaseURL       string `json:"base_url"`
	WebhookSecret string `json:"webhook_secret"`
}

// Orange Money API types
type OrangeMoneyPaymentRequest struct {
	MerchantID      string `json:"merchant_id"`
	TransactionID   string `json:"transaction_id"`
	Amount          int64  `json:"amount"`
	Currency        string `json:"currency"`
	CustomerPhone   string `json:"customer_phone"`
	CustomerEmail   string `json:"customer_email,omitempty"`
	Description     string `json:"description"`
	ReturnURL       string `json:"return_url,omitempty"`
	CancelURL       string `json:"cancel_url,omitempty"`
	WebhookURL      string `json:"webhook_url,omitempty"`
	Signature       string `json:"signature"`
	Timestamp       int64  `json:"timestamp"`
}

type OrangeMoneyPaymentResponse struct {
	Status        string `json:"status"`
	TransactionID string `json:"transaction_id"`
	PaymentURL    string `json:"payment_url,omitempty"`
	QRCode        string `json:"qr_code,omitempty"`
	PaymentCode   string `json:"payment_code,omitempty"`
	Message       string `json:"message,omitempty"`
	ErrorCode     string `json:"error_code,omitempty"`
}

type OrangeMoneyRefundRequest struct {
	MerchantID         string `json:"merchant_id"`
	OriginalTransactionID string `json:"original_transaction_id"`
	RefundTransactionID   string `json:"refund_transaction_id"`
	Amount             int64  `json:"amount"`
	Reason             string `json:"reason"`
	Signature          string `json:"signature"`
	Timestamp          int64  `json:"timestamp"`
}

type OrangeMoneyRefundResponse struct {
	Status            string `json:"status"`
	RefundTransactionID string `json:"refund_transaction_id"`
	Message           string `json:"message,omitempty"`
	ErrorCode         string `json:"error_code,omitempty"`
}

type OrangeMoneyStatusResponse struct {
	TransactionID   string `json:"transaction_id"`
	Status          string `json:"status"`
	Amount          int64  `json:"amount"`
	Currency        string `json:"currency"`
	CustomerPhone   string `json:"customer_phone"`
	ProcessedAt     string `json:"processed_at,omitempty"`
	FailureReason   string `json:"failure_reason,omitempty"`
}

type OrangeMoneyWebhook struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Amount        int64  `json:"amount"`
	Currency      string `json:"currency"`
	CustomerPhone string `json:"customer_phone"`
	ProcessedAt   string `json:"processed_at"`
	Signature     string `json:"signature"`
	Timestamp     int64  `json:"timestamp"`
}

// NewOrangeMoneyGateway creates a new Orange Money payment gateway
func NewOrangeMoneyGateway(config OrangeMoneyConfig, logger sharedDomain.Logger, httpClient sharedDomain.HTTPClient) *OrangeMoneyGateway {
	return &OrangeMoneyGateway{
		merchantID:    config.MerchantID,
		apiKey:        config.APIKey,
		secretKey:     config.SecretKey,
		baseURL:       config.BaseURL,
		webhookSecret: config.WebhookSecret,
		logger:        logger,
		httpClient:    httpClient,
	}
}

// ProcessPayment processes a payment via Orange Money
func (g *OrangeMoneyGateway) ProcessPayment(ctx context.Context, request services.PaymentRequest) (*services.PaymentResult, error) {
	g.logger.Info("Processing Orange Money payment",
		sharedDomain.Field{Key: "amount", Value: request.Amount.Amount},
		sharedDomain.Field{Key: "currency", Value: request.Amount.Currency},
		sharedDomain.Field{Key: "payer_phone", Value: request.PayerPhone},
	)

	// Validate phone number for Orange Money (must be West African format)
	if !g.isValidWestAfricaPhone(request.PayerPhone) {
		return nil, fmt.Errorf("invalid phone number for Orange Money: %s", request.PayerPhone)
	}

	// Generate unique transaction ID
	transactionID := fmt.Sprintf("TXN_%d_%s", time.Now().Unix(), sharedDomain.NewID().String()[:8])

	// Create payment request
	omRequest := &OrangeMoneyPaymentRequest{
		MerchantID:    g.merchantID,
		TransactionID: transactionID,
		Amount:        request.Amount.Amount,
		Currency:      g.convertCurrency(request.Amount.Currency),
		CustomerPhone: g.normalizeWestAfricaPhoneNumber(request.PayerPhone),
		CustomerEmail: request.PayerEmail,
		Description:   request.Description,
		ReturnURL:     request.ReturnURL,
		CancelURL:     request.CancelURL,
		WebhookURL:    request.WebhookURL,
		Timestamp:     time.Now().Unix(),
	}

	// Generate signature
	omRequest.Signature = g.generateSignature(omRequest)

	// Make API request
	response, err := g.makeOrangeMoneyRequest(ctx, "POST", "/api/v1/payments", omRequest)
	if err != nil {
		return nil, fmt.Errorf("Orange Money API request failed: %w", err)
	}

	var omResponse OrangeMoneyPaymentResponse
	if err := json.Unmarshal(response, &omResponse); err != nil {
		return nil, fmt.Errorf("failed to parse Orange Money response: %w", err)
	}

	// Handle API errors
	if omResponse.Status == "ERROR" {
		return nil, fmt.Errorf("Orange Money payment failed: %s (code: %s)", omResponse.Message, omResponse.ErrorCode)
	}

	// Map Orange Money status to domain status
	status := g.mapOrangeMoneyStatus(omResponse.Status)

	// Calculate processing fee (Orange Money typically charges 1-2%)
	processingFee := g.calculateProcessingFee(request.Amount)

	result := &services.PaymentResult{
		PaymentID:     transactionID,
		ExternalID:    omResponse.TransactionID,
		Status:        status,
		Amount:        request.Amount,
		ProcessingFee: &processingFee,
		QRCode:        omResponse.QRCode,
		PaymentData: map[string]interface{}{
			"payment_code":    omResponse.PaymentCode,
			"payment_url":     omResponse.PaymentURL,
			"customer_phone":  omRequest.CustomerPhone,
			"ussd_code":       g.generateUSSDCode(omRequest.Amount, omRequest.TransactionID),
		},
	}

	// For Orange Money, payments are typically pending initially
	if omResponse.PaymentURL != "" {
		result.RedirectURL = omResponse.PaymentURL
	}

	g.logger.Info("Orange Money payment initiated",
		sharedDomain.Field{Key: "transaction_id", Value: transactionID},
		sharedDomain.Field{Key: "status", Value: omResponse.Status},
		sharedDomain.Field{Key: "payment_code", Value: omResponse.PaymentCode},
	)

	return result, nil
}

// RefundPayment processes a refund via Orange Money
func (g *OrangeMoneyGateway) RefundPayment(ctx context.Context, paymentID string, amount sharedDomain.Money) (*services.RefundResult, error) {
	g.logger.Info("Processing Orange Money refund",
		sharedDomain.Field{Key: "payment_id", Value: paymentID},
		sharedDomain.Field{Key: "amount", Value: amount.Amount},
	)

	// Generate unique refund transaction ID
	refundTransactionID := fmt.Sprintf("REF_%d_%s", time.Now().Unix(), sharedDomain.NewID().String()[:8])

	refundRequest := &OrangeMoneyRefundRequest{
		MerchantID:            g.merchantID,
		OriginalTransactionID: paymentID,
		RefundTransactionID:   refundTransactionID,
		Amount:                amount.Amount,
		Reason:                "merchant_refund",
		Timestamp:             time.Now().Unix(),
	}

	// Generate signature
	refundRequest.Signature = g.generateRefundSignature(refundRequest)

	response, err := g.makeOrangeMoneyRequest(ctx, "POST", "/api/v1/refunds", refundRequest)
	if err != nil {
		return nil, fmt.Errorf("Orange Money refund request failed: %w", err)
	}

	var refundResponse OrangeMoneyRefundResponse
	if err := json.Unmarshal(response, &refundResponse); err != nil {
		return nil, fmt.Errorf("failed to parse Orange Money refund response: %w", err)
	}

	if refundResponse.Status == "ERROR" {
		return nil, fmt.Errorf("Orange Money refund failed: %s", refundResponse.Message)
	}

	return &services.RefundResult{
		RefundID:    refundResponse.RefundTransactionID,
		Status:      refundResponse.Status,
		Amount:      amount,
		ProcessedAt: time.Now(),
	}, nil
}

// GetPaymentStatus retrieves payment status from Orange Money
func (g *OrangeMoneyGateway) GetPaymentStatus(ctx context.Context, externalID string) (*services.PaymentStatus, error) {
	endpoint := fmt.Sprintf("/api/v1/payments/%s/status", externalID)
	
	response, err := g.makeOrangeMoneyRequest(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get Orange Money payment status: %w", err)
	}

	var statusResponse OrangeMoneyStatusResponse
	if err := json.Unmarshal(response, &statusResponse); err != nil {
		return nil, fmt.Errorf("failed to parse Orange Money status response: %w", err)
	}

	status := &services.PaymentStatus{
		ExternalID:    statusResponse.TransactionID,
		Status:        g.mapOrangeMoneyStatus(statusResponse.Status),
		Amount: sharedDomain.Money{
			Amount:   statusResponse.Amount,
			Currency: g.convertCurrencyFromOrangeMoney(statusResponse.Currency),
		},
		FailureReason: statusResponse.FailureReason,
	}

	if statusResponse.ProcessedAt != "" {
		if processedAt, err := time.Parse(time.RFC3339, statusResponse.ProcessedAt); err == nil {
			status.ProcessedAt = &processedAt
		}
	}

	return status, nil
}

// ValidateWebhook validates Orange Money webhook signature
func (g *OrangeMoneyGateway) ValidateWebhook(payload []byte, signature string) error {
	var webhook OrangeMoneyWebhook
	if err := json.Unmarshal(payload, &webhook); err != nil {
		return fmt.Errorf("invalid webhook payload: %w", err)
	}

	// Generate expected signature
	expectedSignature := g.generateWebhookSignature(&webhook)
	
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("invalid webhook signature")
	}

	g.logger.Info("Orange Money webhook validated",
		sharedDomain.Field{Key: "transaction_id", Value: webhook.TransactionID},
		sharedDomain.Field{Key: "status", Value: webhook.Status},
	)

	return nil
}

// Helper methods

func (g *OrangeMoneyGateway) makeOrangeMoneyRequest(ctx context.Context, method, endpoint string, data interface{}) ([]byte, error) {
	url := fmt.Sprintf("%s%s", g.baseURL, endpoint)
	
	headers := map[string]string{
		"Authorization": fmt.Sprintf("Bearer %s", g.apiKey),
		"Content-Type":  "application/json",
		"X-Merchant-ID": g.merchantID,
	}

	var payload []byte
	if data != nil {
		var err error
		payload, err = json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request data: %w", err)
		}
	}

	return g.httpClient.Request(ctx, method, url, payload, headers)
}

func (g *OrangeMoneyGateway) generateSignature(request *OrangeMoneyPaymentRequest) string {
	// Create signature string: merchantID + transactionID + amount + currency + phone + timestamp + secretKey
	signatureString := fmt.Sprintf("%s%s%d%s%s%d%s",
		request.MerchantID,
		request.TransactionID,
		request.Amount,
		request.Currency,
		request.CustomerPhone,
		request.Timestamp,
		g.secretKey,
	)
	
	hash := hmac.New(sha256.New, []byte(g.secretKey))
	hash.Write([]byte(signatureString))
	return hex.EncodeToString(hash.Sum(nil))
}

func (g *OrangeMoneyGateway) generateRefundSignature(request *OrangeMoneyRefundRequest) string {
	signatureString := fmt.Sprintf("%s%s%s%d%s%d%s",
		request.MerchantID,
		request.OriginalTransactionID,
		request.RefundTransactionID,
		request.Amount,
		request.Reason,
		request.Timestamp,
		g.secretKey,
	)
	
	hash := hmac.New(sha256.New, []byte(g.secretKey))
	hash.Write([]byte(signatureString))
	return hex.EncodeToString(hash.Sum(nil))
}

func (g *OrangeMoneyGateway) generateWebhookSignature(webhook *OrangeMoneyWebhook) string {
	signatureString := fmt.Sprintf("%s%s%d%s%s%s%d%s",
		webhook.TransactionID,
		webhook.Status,
		webhook.Amount,
		webhook.Currency,
		webhook.CustomerPhone,
		webhook.ProcessedAt,
		webhook.Timestamp,
		g.webhookSecret,
	)
	
	hash := hmac.New(sha256.New, []byte(g.webhookSecret))
	hash.Write([]byte(signatureString))
	return hex.EncodeToString(hash.Sum(nil))
}

func (g *OrangeMoneyGateway) isValidWestAfricaPhone(phone string) bool {
	// West African phone number patterns (Orange Money supported countries)
	// Senegal (+221), Côte d'Ivoire (+225), Mali (+223), Guinea (+224), etc.
	patterns := []string{
		// Senegal: +221 7X XXX XX XX or +221 6X XXX XX XX
		`^\+221[67]\d{8}$`,
		`^221[67]\d{8}$`,
		`^[67]\d{8}$`, // Local format
		
		// Côte d'Ivoire: +225 XX XX XX XX XX
		`^\+225[01457]\d{8}$`,
		`^225[01457]\d{8}$`,
		`^[01457]\d{8}$`,
		
		// Mali: +223 XX XX XX XX
		`^\+223[67]\d{7}$`,
		`^223[67]\d{7}$`,
		`^[67]\d{7}$`,
		
		// Guinea: +224 6XX XX XX XX
		`^\+224[6]\d{8}$`,
		`^224[6]\d{8}$`,
		`^[6]\d{8}$`,
		
		// General West African format with spaces/dashes
		`^\+22[134][0-9][\s\-]?[0-9][\d\s\-]{6,}$`,
	}
	
	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, phone); matched {
			return true
		}
	}
	return false
}

func (g *OrangeMoneyGateway) normalizeWestAfricaPhoneNumber(phone string) string {
	// Remove all non-digit characters except +
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	
	// Add country code if missing based on length and pattern
	if !strings.HasPrefix(phone, "+") {
		// Try to determine country based on phone length and pattern
		switch {
		case len(phone) == 9 && (strings.HasPrefix(phone, "7") || strings.HasPrefix(phone, "6")):
			// Likely Senegal mobile number
			return "+221" + phone
		case len(phone) == 10 && strings.HasPrefix(phone, "0"):
			// Could be Côte d'Ivoire with leading zero
			return "+225" + phone[1:]
		case len(phone) == 8 && (strings.HasPrefix(phone, "6") || strings.HasPrefix(phone, "7")):
			// Could be Mali
			return "+223" + phone
		case len(phone) == 9 && strings.HasPrefix(phone, "6"):
			// Could be Guinea
			return "+224" + phone
		case strings.HasPrefix(phone, "22"):
			// Already has partial country code
			return "+" + phone
		}
	}
	
	return phone // Return as-is if we can't normalize
}

func (g *OrangeMoneyGateway) mapOrangeMoneyStatus(omStatus string) domain.PaymentStatus {
	switch strings.ToUpper(omStatus) {
	case "SUCCESS", "SUCCESSFUL", "COMPLETED":
		return domain.PaymentStatusCompleted
	case "PENDING", "INITIATED":
		return domain.PaymentStatusPending
	case "PROCESSING":
		return domain.PaymentStatusProcessing
	case "FAILED", "ERROR":
		return domain.PaymentStatusFailed
	case "CANCELLED", "CANCELED":
		return domain.PaymentStatusCancelled
	case "EXPIRED":
		return domain.PaymentStatusExpired
	default:
		return domain.PaymentStatusPending
	}
}

func (g *OrangeMoneyGateway) convertCurrency(currency string) string {
	switch currency {
	case "XOF":
		return "XOF"
	default:
		return "XOF" // Default to XOF for Orange Money West Africa
	}
}

func (g *OrangeMoneyGateway) convertCurrencyFromOrangeMoney(omCurrency string) string {
	// Orange Money West Africa primarily uses XOF (West African CFA franc)
	return "XOF"
}

func (g *OrangeMoneyGateway) calculateProcessingFee(amount sharedDomain.Money) sharedDomain.Money {
	// Orange Money typically charges 1-2% + small fixed fee
	feePercentage := 0.015 // 1.5%
	fixedFee := int64(25)  // 25 XOF fixed fee
	
	calculatedFee := int64(float64(amount.Amount)*feePercentage) + fixedFee
	
	// Minimum fee of 50 XOF
	if calculatedFee < 50 {
		calculatedFee = 50
	}
	
	return sharedDomain.Money{
		Amount:   calculatedFee,
		Currency: amount.Currency,
	}
}

func (g *OrangeMoneyGateway) generateUSSDCode(amount int64, transactionID string) string {
	// Generate USSD code for Orange Money
	// Format: #150*1*1*AMOUNT*MERCHANT_CODE#
	return fmt.Sprintf("#150*1*1*%d*%s#", amount, g.merchantID)
}