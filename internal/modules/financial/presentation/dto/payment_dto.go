package dto

import (
	"encoding/json"
	"time"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// InitiatePaymentRequest represents the request to initiate a payment
type InitiatePaymentRequest struct {
	Amount        int64                  `json:"amount" binding:"required,min=1"` // Amount in cents
	Currency      string                 `json:"currency" binding:"required,len=3"`
	Description   string                 `json:"description" binding:"required"`
	PaymentMethod string                 `json:"payment_method" binding:"required"`
	Provider      string                 `json:"provider" binding:"required"`
	Payer         PayerInfoRequest       `json:"payer" binding:"required"`
	PaymentType   string                 `json:"payment_type" binding:"required"`
	PropertyID    *string                `json:"property_id,omitempty" validate:"omitempty,uuid4"`
	TransactionID *string                `json:"transaction_id,omitempty" validate:"omitempty,uuid4"`
	InvoiceID     *string                `json:"invoice_id,omitempty" validate:"omitempty,uuid4"`
	CallbackURL   string                 `json:"callback_url,omitempty" validate:"omitempty,url"`
	ReturnURL     string                 `json:"return_url,omitempty" validate:"omitempty,url"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// RenterLeasePaymentSummary is the pay-toward-account balance for one lease:
// the statement balance (arrears + current + penalties = sum of the lease's open
// invoices) plus a per-invoice breakdown, in allocation order (penalties last).
type RenterLeasePaymentSummary struct {
	LeaseID   string                       `json:"lease_id"`
	Balance   int64                        `json:"balance"` // minor units
	Currency  string                       `json:"currency"`
	Breakdown []RenterLeasePaymentLineItem `json:"breakdown"`
}

// RenterLeasePaymentLineItem is one open invoice in the lease balance breakdown.
type RenterLeasePaymentLineItem struct {
	InvoiceID     string `json:"invoice_id"`
	InvoiceNumber string `json:"invoice_number"`
	Outstanding   int64  `json:"outstanding"` // minor units
	Currency      string `json:"currency"`
	DueDate       string `json:"due_date"` // YYYY-MM-DD
	IsPenalty     bool   `json:"is_penalty"`
}

// ToRenterLeasePaymentSummary builds the summary from a lease's open invoices
// (already in allocation order — penalties last).
func ToRenterLeasePaymentSummary(leaseID string, balance sharedDomain.Money, open []*domain.Invoice) RenterLeasePaymentSummary {
	items := make([]RenterLeasePaymentLineItem, 0, len(open))
	for _, inv := range open {
		items = append(items, RenterLeasePaymentLineItem{
			InvoiceID:     inv.ID.String(),
			InvoiceNumber: inv.InvoiceNumber,
			Outstanding:   inv.OutstandingAmount.Amount,
			Currency:      inv.OutstandingAmount.Currency,
			DueDate:       inv.DueDate.Format("2006-01-02"),
			IsPenalty:     inv.Type == domain.InvoiceTypePenalty || inv.BillingRole == domain.BillingRolePenalty,
		})
	}
	return RenterLeasePaymentSummary{
		LeaseID:   leaseID,
		Balance:   balance.Amount,
		Currency:  balance.Currency,
		Breakdown: items,
	}
}

// PayerInfoRequest represents payer information in the request
type PayerInfoRequest struct {
	Name        string `json:"name" binding:"required"`
	Email       string `json:"email" binding:"required,email"`
	Phone       string `json:"phone" binding:"required"`
	Address     string `json:"address,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}

// InitiateMyPaymentRequest is the renter self-service initiation payload
// (POST /api/v1/renters/me/payments). Two mutually-exclusive modes:
//
//   - Legacy per-invoice: set InvoiceID. Amount is always the invoice's
//     outstanding balance (task #427) — no client amount.
//   - Pay-toward-account (per-lease): set LeaseID, and OPTIONALLY Amount (minor
//     units). Amount defaults to the lease's statement balance; a provided amount
//     is a request only — the server validates it (min 1, currency, policy) and
//     persists the VERIFIED amount, so #427's "never trust the client amount"
//     posture holds. Settles FIFO across the lease's open invoices (penalties
//     last); overpayment routes to renter credit.
//
// Exactly one of InvoiceID / LeaseID must be set (validated in the handler).
type InitiateMyPaymentRequest struct {
	Provider string `json:"provider" binding:"required"`
	// Phone is required for mobile-money providers; PayerAlias for PI-SPI.
	Phone      string `json:"phone,omitempty"`
	PayerAlias string `json:"payer_alias,omitempty"`
	InvoiceID  string `json:"invoice_id,omitempty"`
	LeaseID    string `json:"lease_id,omitempty"`
	// Amount in minor units; pay-toward-account only. Omit/0 → full lease balance.
	Amount int64 `json:"amount,omitempty"`
}

// RefundPaymentRequest represents the request to refund a payment
type RefundPaymentRequest struct {
	Amount   *int64                 `json:"amount,omitempty"` // Partial refund amount in cents
	Reason   string                 `json:"reason" binding:"required"`
	Notes    string                 `json:"notes,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// PaymentWebhookRequest represents webhook notification from payment provider
type PaymentWebhookRequest struct {
	Provider     string                 `json:"provider"`
	EventType    string                 `json:"event_type"`
	PaymentID    string                 `json:"payment_id"`
	ExternalRef  string                 `json:"external_ref"`
	Status       string                 `json:"status"`
	Amount       int64                  `json:"amount"`
	Currency     string                 `json:"currency"`
	ProcessedAt  time.Time              `json:"processed_at"`
	ProviderData map[string]interface{} `json:"provider_data"`
	Signature    string                 `json:"signature,omitempty"`
}

// PaymentResponse represents a payment in the response
type PaymentResponse struct {
	ID                string                 `json:"id"`
	PaymentReference  string                 `json:"payment_reference"`
	ExternalReference string                 `json:"external_reference,omitempty"`
	Amount            int64                  `json:"amount"`
	Currency          string                 `json:"currency"`
	Description       string                 `json:"description"`
	PaymentMethod     string                 `json:"payment_method"`
	Provider          string                 `json:"provider"`
	Status            string                 `json:"status"`
	PaymentType       string                 `json:"payment_type"`
	PayerID           string                 `json:"payer_id"`
	PayeeID           string                 `json:"payee_id"`
	PayerEmail        string                 `json:"payer_email,omitempty"`
	PayerPhone        string                 `json:"payer_phone,omitempty"`
	PropertyID        *string                `json:"property_id,omitempty"`
	ContractID        *string                `json:"contract_id,omitempty"`
	InvoiceID         *string                `json:"invoice_id,omitempty"`
	InitiatedAt       time.Time              `json:"initiated_at"`
	ProcessedAt       *time.Time             `json:"processed_at,omitempty"`
	CompletedAt       *time.Time             `json:"completed_at,omitempty"`
	ExpiresAt         *time.Time             `json:"expires_at,omitempty"`
	ErrorCode         string                 `json:"error_code,omitempty"`
	ErrorMessage      string                 `json:"error_message,omitempty"`
	FailureReason     string                 `json:"failure_reason,omitempty"`
	Category          string                 `json:"category,omitempty"`
	Tags              []string               `json:"tags,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
	TenantID          string                 `json:"tenant_id"`
	CreatedBy         string                 `json:"created_by"`

	// Gateway hand-off fields (task #426). Populated on initiation from the live
	// services.PaymentResponse; on a later GetPayment/GetMyPayment read they are
	// recovered from the payment's persisted ProviderDetails (RedirectURL/QRCode/
	// PaymentData) — see ExtractProviderRedirect — so a poller/return page can
	// re-obtain the redirect. Instructions is a pure function of payment_method +
	// provider and is recomputed on read (PaymentService.GetPaymentInstructions)
	// rather than stored.
	RedirectURL  string                 `json:"redirect_url,omitempty"`
	Instructions string                 `json:"instructions,omitempty"`
	QRCode       string                 `json:"qr_code,omitempty"`
	PaymentData  map[string]interface{} `json:"payment_data,omitempty"`
}

// PayerInfoResponse represents payer information in the response
type PayerInfoResponse struct {
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Address     string `json:"address,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}

// PaymentStatsResponse represents payment statistics
type PaymentStatsResponse struct {
	TenantID        string           `json:"tenant_id"`
	Period          string           `json:"period"`
	TotalAmount     int64            `json:"total_amount"`
	TotalCount      int64            `json:"total_count"`
	CompletedAmount int64            `json:"completed_amount"`
	CompletedCount  int64            `json:"completed_count"`
	FailedCount     int64            `json:"failed_count"`
	PendingCount    int64            `json:"pending_count"`
	AvgAmount       int64            `json:"avg_amount"`
	ByMethod        map[string]int64 `json:"by_method"`
	ByType          map[string]int64 `json:"by_type"`
	SuccessRate     float64          `json:"success_rate"`
	Currency        string           `json:"currency"`
}

// PaymentListResponse represents a list of payments
type PaymentListResponse struct {
	Payments   []PaymentResponse `json:"payments"`
	TotalCount int64             `json:"total_count"`
	Page       int               `json:"page"`
	PageSize   int               `json:"page_size"`
	TotalPages int               `json:"total_pages"`
}

// PaymentMethodAnalyticsResponse represents payment method analytics
type PaymentMethodAnalyticsResponse struct {
	Method      string  `json:"method"`
	Provider    string  `json:"provider"`
	TotalAmount int64   `json:"total_amount"`
	TotalCount  int64   `json:"total_count"`
	SuccessRate float64 `json:"success_rate"`
	AvgAmount   int64   `json:"avg_amount"`
	Currency    string  `json:"currency"`
}

// WebhookEventResponse represents webhook event processing result
type WebhookEventResponse struct {
	EventID       string    `json:"event_id"`
	PaymentID     string    `json:"payment_id"`
	EventType     string    `json:"event_type"`
	Processed     bool      `json:"processed"`
	ProcessedAt   time.Time `json:"processed_at"`
	Message       string    `json:"message"`
	UpdatedStatus string    `json:"updated_status,omitempty"`
}

// Helper functions to convert between domain and DTO

// ToPaymentResponse converts a domain payment to response DTO
func ToPaymentResponse(payment *domain.Payment) PaymentResponse {
	response := PaymentResponse{
		ID:                payment.ID.String(),
		PaymentReference:  payment.PaymentReference,
		ExternalReference: payment.ExternalReference,
		Amount:            payment.Amount.Amount,
		Currency:          payment.Currency,
		Description:       payment.Description,
		PaymentMethod:     string(payment.PaymentMethod),
		Provider:          payment.Provider,
		Status:            string(payment.Status),
		PaymentType:       string(payment.PaymentType),
		PayerID:           payment.PayerID.String(),
		PayeeID:           payment.PayeeID.String(),
		PayerEmail:        payment.PayerEmail,
		PayerPhone:        payment.PayerPhone,
		InitiatedAt:       payment.InitiatedAt,
		ProcessedAt:       payment.ProcessedAt,
		CompletedAt:       payment.CompletedAt,
		ExpiresAt:         payment.ExpiresAt,
		ErrorCode:         payment.ErrorCode,
		ErrorMessage:      payment.ErrorMessage,
		FailureReason:     payment.FailureReason,
		Category:          payment.Category,
		Tags:              payment.Tags,
		Metadata:          convertJSONToMap(payment.Metadata),
		CreatedAt:         payment.CreatedAt,
		UpdatedAt:         payment.UpdatedAt,
		TenantID:          payment.TenantID.String(),
		CreatedBy:         payment.CreatedBy.String(),
	}

	// Convert property, contract, and invoice IDs
	if payment.PropertyID != nil {
		propertyID := payment.PropertyID.String()
		response.PropertyID = &propertyID
	}
	if payment.ContractID != nil {
		contractID := payment.ContractID.String()
		response.ContractID = &contractID
	}
	if payment.InvoiceID != nil {
		invoiceID := payment.InvoiceID.String()
		response.InvoiceID = &invoiceID
	}

	return response
}

// ToPaymentResponseFromService converts a live services.PaymentResponse (the
// result of InitiatePayment) to the wire DTO, carrying over the gateway
// RedirectURL/QRCode/Instructions/PaymentData that ToPaymentResponse alone
// drops (task #426 — without this, no mobile-money redirect ever reached the
// client).
func ToPaymentResponseFromService(resp *services.PaymentResponse) PaymentResponse {
	response := ToPaymentResponse(resp.Payment)
	response.RedirectURL = resp.RedirectURL
	response.Instructions = resp.Instructions
	response.QRCode = resp.QRCode
	response.PaymentData = resp.PaymentData
	return response
}

// providerDataView mirrors the JSON object PaymentService.InitiatePayment
// marshals into PaymentProviderDetails.ProviderData (see the `providerMap` in
// application/services/payment_service.go: external_id/redirect_url/qr_code/
// payment_data). Used by ExtractProviderRedirect to recover the gateway
// hand-off on a later read, when only the persisted payment — not a live
// services.PaymentResponse — is available.
type providerDataView struct {
	RedirectURL string                 `json:"redirect_url,omitempty"`
	QRCode      string                 `json:"qr_code,omitempty"`
	PaymentData map[string]interface{} `json:"payment_data,omitempty"`
}

// ExtractProviderRedirect recovers the redirect_url/qr_code/payment_data
// persisted at initiation time from a payment's ProviderDetails, for
// GetPayment/GetMyPayment polling reads. Absent or malformed provider data
// yields zero values — this never invents storage, it only decodes what
// InitiatePayment already wrote.
func ExtractProviderRedirect(details domain.PaymentProviderDetails) (redirectURL, qrCode string, paymentData map[string]interface{}) {
	if len(details.ProviderData) == 0 {
		return "", "", nil
	}
	var v providerDataView
	if err := json.Unmarshal(details.ProviderData, &v); err != nil {
		return "", "", nil
	}
	return v.RedirectURL, v.QRCode, v.PaymentData
}

// ToPaymentStatsResponse converts domain payment stats to response DTO
func ToPaymentStatsResponse(stats *domain.PaymentStats) PaymentStatsResponse {
	response := PaymentStatsResponse{
		TenantID:        stats.TenantID.String(),
		Period:          stats.Period,
		TotalAmount:     stats.TotalAmount.Amount,
		TotalCount:      stats.TotalCount,
		CompletedAmount: stats.CompletedAmount.Amount,
		CompletedCount:  stats.CompletedCount,
		FailedCount:     stats.FailedCount,
		PendingCount:    stats.PendingCount,
		AvgAmount:       stats.AvgAmount.Amount,
		SuccessRate:     stats.SuccessRate,
		Currency:        stats.TotalAmount.Currency,
		ByMethod:        make(map[string]int64),
		ByType:          make(map[string]int64),
	}

	// Convert method breakdown
	for method, amount := range stats.ByMethod {
		response.ByMethod[method] = amount.Amount
	}

	// Convert type breakdown
	for paymentType, amount := range stats.ByType {
		response.ByType[paymentType] = amount.Amount
	}

	return response
}

// ToPaymentMethodAnalyticsResponse converts service analytics to response DTO
func ToPaymentMethodAnalyticsResponse(analytics []*services.PaymentMethodAnalytics) []PaymentMethodAnalyticsResponse {
	response := make([]PaymentMethodAnalyticsResponse, len(analytics))
	for i, analytic := range analytics {
		response[i] = PaymentMethodAnalyticsResponse{
			Method:      analytic.Method,
			Provider:    analytic.Provider,
			TotalAmount: analytic.TotalAmount.Amount,
			TotalCount:  analytic.TotalCount,
			SuccessRate: analytic.SuccessRate,
			AvgAmount:   analytic.AvgAmount.Amount,
			Currency:    analytic.TotalAmount.Currency,
		}
	}
	return response
}

// ParsePaymentMethod validates a payment method code against the catalog and
// returns the corresponding domain.PaymentMethod. The regulatoryProfile is the
// tenant's regulatory profile (e.g. "west_africa"); pass "" for tenants with no
// configured profile — the catalog will accept only universal methods in that case.
//
// When catalog is nil (e.g. in tests that do not wire the catalog) any non-empty
// method string is accepted without validation so that pre-existing handler-level
// tests remain unaffected.
func ParsePaymentMethod(method string, regulatoryProfile string, catalog *services.PaymentMethodCatalog) (domain.PaymentMethod, error) {
	if catalog == nil {
		// Nil-safe fallback: accept any non-empty method string.
		// This path is hit in handler tests that construct PaymentHandler without
		// a catalog — they focus on business logic above the validation layer.
		if method == "" {
			return "", sharedDomain.NewDomainError("invalid_payment_method", "Invalid payment method: "+method)
		}
		return domain.PaymentMethod(method), nil
	}
	if !catalog.IsValid(method, regulatoryProfile) {
		return "", sharedDomain.NewDomainError("invalid_payment_method", "Invalid payment method: "+method)
	}
	return domain.PaymentMethod(method), nil
}

// ParsePaymentProvider validates and returns the provider string
func ParsePaymentProvider(provider string) (string, error) {
	validProviders := map[string]bool{
		"stripe": true, "orange_money": true, "paypal": true,
		"flutterwave": true, "mtn_momo": true, "wave": true, "manual": true,
	}
	if !validProviders[provider] {
		return "", sharedDomain.NewDomainError("invalid_payment_provider", "Invalid payment provider: "+provider)
	}
	return provider, nil
}

// ParsePaymentType converts string to domain payment type
func ParsePaymentType(paymentType string) (domain.PaymentType, error) {
	switch paymentType {
	case "rent":
		return domain.PaymentTypeRent, nil
	case "sale":
		return domain.PaymentTypeSale, nil
	case "deposit":
		return domain.PaymentTypeDeposit, nil
	case "commission":
		return domain.PaymentTypeCommission, nil
	case "fee":
		return domain.PaymentTypeFee, nil
	case "refund":
		return domain.PaymentTypeRefund, nil
	case "maintenance":
		return domain.PaymentTypeMaintenance, nil
	case "utility":
		return domain.PaymentTypeUtility, nil
	case "insurance":
		return domain.PaymentTypeInsurance, nil
	case "document":
		return domain.PaymentTypeDocument, nil
	case "other":
		return domain.PaymentTypeOther, nil
	default:
		return "", sharedDomain.NewDomainError("invalid_payment_type", "Invalid payment type: "+paymentType)
	}
}
