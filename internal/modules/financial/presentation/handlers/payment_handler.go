package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type PaymentHandler struct {
	paymentService       *services.PaymentService
	validator            *validator.Validate
	paymentMethodCatalog *services.PaymentMethodCatalog
	tenantRepo           tenantDomain.TenantRepository

	// Renter-safe self-service endpoints (task #427: POST/GET /payments/me).
	// All three are optional/nil-safe — wired in bootstrap via the setters in
	// payment_renter_handler.go; a nil dependency disables only the renter
	// self-service endpoints (503), never the rest of PaymentHandler.
	identityResolver   RenterIdentityResolver
	invoiceReader      PaymentInvoiceReader
	leaseInvoiceReader RenterLeaseInvoiceReader
	credentialService  *services.PaymentProviderCredentialService
	paymentPreferences domain.RenterPaymentPreferenceRepository
	leaseContacts      services.LeaseRenterContactReader

	// Payment links (pay without signing in): wired via SetPaymentLinkSupport
	// (payment_link_handler.go); nil disables the link endpoints (503).
	paymentLinks *services.PaymentLinkService
	// publicFrontendURL is the frontend base for payment-link return URLs.
	publicFrontendURL string

	// Renter-safe receipt download (GET /renters/me/payments/:id/receipt*).
	// Wired via SetReceiptSupport (payment_receipt_handler.go); nil-safe.
	receiptRepo         domain.ReceiptRepository
	receiptPDFGenerator ReceiptPDFResolver
}

// NewPaymentHandler creates a new PaymentHandler. paymentMethodCatalog and
// tenantRepo are used by ListPaymentMethods (Phase 1C); pass nil to retain
// backward compatibility until all call sites are updated.
func NewPaymentHandler(
	paymentService *services.PaymentService,
	paymentMethodCatalog *services.PaymentMethodCatalog,
	tenantRepo tenantDomain.TenantRepository,
) *PaymentHandler {
	return &PaymentHandler{
		paymentService:       paymentService,
		validator:            validator.New(),
		paymentMethodCatalog: paymentMethodCatalog,
		tenantRepo:           tenantRepo,
	}
}

// parseContextID handles parsing IDs from gin context (supports both string and ID types)
func parseContextID(contextValue interface{}, fieldName string) (sharedDomain.ID, error) {
	switch v := contextValue.(type) {
	case string:
		return sharedDomain.ParseID(v)
	case sharedDomain.ID:
		return v, nil
	default:
		return sharedDomain.ID{}, sharedDomain.NewDomainError("invalid_"+fieldName+"_format", "Invalid "+fieldName+" format")
	}
}

// InitiatePayment initiates a new payment
// @Summary Initiate a new payment
// @Description Initiate a new payment with the specified provider
// @Tags Payments
// @Accept json
// @Produce json
// @Param payment body dto.InitiatePaymentRequest true "Payment data"
// @Success 201 {object} presentation.SuccessResponse{data=dto.PaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments [post]
func (h *PaymentHandler) InitiatePayment(c *gin.Context) {
	var req dto.InitiatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.Struct(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Parse enums — resolve tenant's regulatory profile for catalog-backed validation.
	tenantIDParsedForMethod, tenantParseErr := parseContextID(tenantID, "tenant_id")
	regulatoryProfileForMethod := ""
	if tenantParseErr == nil && h.tenantRepo != nil {
		if rp, rpErr := h.tenantRepo.GetRegulatoryProfile(c.Request.Context(), tenantIDParsedForMethod); rpErr == nil {
			regulatoryProfileForMethod = rp
		}
	}
	paymentMethod, err := dto.ParsePaymentMethod(req.PaymentMethod, regulatoryProfileForMethod, h.paymentMethodCatalog)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment method", err)
		return
	}

	provider, err := dto.ParsePaymentProvider(req.Provider)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment provider", err)
		return
	}

	paymentType, err := dto.ParsePaymentType(req.PaymentType)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment type", err)
		return
	}

	// Convert request to service request
	serviceReq := services.InitiatePaymentRequest{
		Amount:        sharedDomain.Money{Amount: req.Amount, Currency: req.Currency},
		Description:   req.Description,
		PaymentMethod: paymentMethod,
		Provider:      provider,
		PaymentType:   paymentType,
		Payer: domain.PayerInfo{
			Name:        req.Payer.Name,
			Email:       req.Payer.Email,
			Phone:       req.Payer.Phone,
			Address:     req.Payer.Address,
			CountryCode: req.Payer.CountryCode,
		},
		CallbackURL: req.CallbackURL,
		ReturnURL:   req.ReturnURL,
		Metadata:    req.Metadata,
	}

	// Convert property, transaction, and invoice IDs
	if req.PropertyID != nil {
		propertyID, err := sharedDomain.ParseID(*req.PropertyID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
			return
		}
		serviceReq.PropertyID = &propertyID
	}
	if req.TransactionID != nil {
		transactionID, err := sharedDomain.ParseID(*req.TransactionID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transaction ID", err)
			return
		}
		serviceReq.TransactionID = &transactionID
	}
	if req.InvoiceID != nil {
		invoiceID, err := sharedDomain.ParseID(*req.InvoiceID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
			return
		}
		serviceReq.InvoiceID = &invoiceID
	}

	// Parse tenant and user IDs
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	userIDParsed, err := parseContextID(userID, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	// Initiate payment
	payment, err := h.paymentService.InitiatePayment(
		c.Request.Context(),
		serviceReq,
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to initiate payment", err)
		return
	}

	// task #426: surface the gateway RedirectURL/Instructions/QRCode/PaymentData —
	// mapping only payment.Payment (as before) silently dropped the mobile-money
	// redirect the service already computed.
	response := dto.ToPaymentResponseFromService(payment)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Payment initiated successfully", response)
}

// GetPayment retrieves a payment by ID
// @Summary Get payment by ID
// @Description Retrieve a specific payment by its ID
// @Tags Payments
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentResponse}
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/{id} [get]
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Payment ID is required", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Parse IDs
	paymentIDParsed, err := sharedDomain.ParseID(paymentID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	payment, err := h.paymentService.GetPayment(
		c.Request.Context(),
		paymentIDParsed,
		tenantIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "payment_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve payment", err)
		return
	}

	// task #426: recover the gateway redirect_url/qr_code/payment_data from the
	// persisted ProviderDetails (written by InitiatePayment) so a poller/return
	// page can re-obtain them; instructions is recomputed (pure function of
	// method+provider, never persisted per-payment).
	response := dto.ToPaymentResponse(payment)
	response.RedirectURL, response.QRCode, response.PaymentData = dto.ExtractProviderRedirect(payment.ProviderDetails)
	response.Instructions = h.paymentService.GetPaymentInstructions(payment.PaymentMethod, payment.Provider)
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment retrieved successfully", response)
}

// ListPayments lists payments with pagination and filtering
// @Summary List payments
// @Description List payments with optional filtering and pagination
// @Tags Payments
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20, max: 100)"
// @Param status query string false "Filter by status"
// @Param method query string false "Filter by payment method"
// @Param provider query string false "Filter by provider"
// @Param from_date query string false "Filter from date (YYYY-MM-DD)"
// @Param to_date query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments [get]
func (h *PaymentHandler) ListPayments(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")
	method := c.Query("method")
	provider := c.Query("provider")
	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Validate pagination
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Parse dates
	var fromDate, toDate *time.Time
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			fromDate = &parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			toDate = &parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Create filter
	filter := services.PaymentFilter{
		Status:        status,
		PaymentMethod: method,
		Provider:      provider,
		FromDate:      fromDate,
		ToDate:        toDate,
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// List payments
	payments, totalCount, err := h.paymentService.ListPayments(
		c.Request.Context(),
		tenantIDParsed,
		filter,
		pageSize,
		(page-1)*pageSize,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list payments", err)
		return
	}

	// Convert to response
	paymentResponses := make([]dto.PaymentResponse, len(payments))
	for i, payment := range payments {
		paymentResponses[i] = dto.ToPaymentResponse(payment)
	}

	totalPages := int((totalCount + int64(pageSize) - 1) / int64(pageSize))

	response := dto.PaymentListResponse{
		Payments:   paymentResponses,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payments retrieved successfully", response)
}

// RefundPayment refunds a payment
// @Summary Refund a payment
// @Description Refund a payment (full or partial)
// @Tags Payments
// @Accept json
// @Produce json
// @Param id path string true "Payment ID"
// @Param request body dto.RefundPaymentRequest true "Refund data"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/{id}/refund [post]
// PatchPayment is the canonical PATCH /payments/:id entrypoint (API item 6). The
// body's "action" selects a transition (refund). Financial payments have no
// partial-update endpoint, so an empty action is rejected. The delegated handler
// re-reads the cached body via ShouldBindBodyWith.
func (h *PaymentHandler) PatchPayment(c *gin.Context) {
	var peek struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindBodyWith(&peek, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	switch peek.Action {
	case "refund":
		h.RefundPayment(c)
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid action; expected refund", nil)
	}
}

func (h *PaymentHandler) RefundPayment(c *gin.Context) {
	paymentID := c.Param("id")
	if paymentID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Payment ID is required", nil)
		return
	}

	var req dto.RefundPaymentRequest
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Parse IDs
	paymentIDParsed, err := sharedDomain.ParseID(paymentID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	userIDParsed, err := parseContextID(userID, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	// Create refund amount
	refundAmount := sharedDomain.Money{Amount: *req.Amount, Currency: "XOF"} // Default currency

	// Refund payment
	payment, err := h.paymentService.RefundPayment(
		c.Request.Context(),
		paymentIDParsed,
		tenantIDParsed,
		userIDParsed,
		refundAmount,
		req.Reason,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "payment_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to refund payment", err)
		return
	}

	response := dto.ToPaymentResponse(payment)
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment refunded successfully", response)
}

// GetPaymentStats retrieves payment statistics
// @Summary Get payment statistics
// @Description Get comprehensive payment statistics for a period
// @Tags Payments
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentStatsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/stats [get]
func (h *PaymentHandler) GetPaymentStats(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get stats
	stats, err := h.paymentService.GetPaymentStats(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payment statistics", err)
		return
	}

	response := dto.ToPaymentStatsResponse(stats)
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment statistics retrieved successfully", response)
}

// GetPaymentMethodAnalytics retrieves payment method analytics
// @Summary Get payment method analytics
// @Description Get analytics for different payment methods and providers
// @Tags Payments
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=[]dto.PaymentMethodAnalyticsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/method-analytics [get]
func (h *PaymentHandler) GetPaymentMethodAnalytics(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

	// Default to last 30 days if not specified
	to := time.Now().UTC()
	from := to.AddDate(0, 0, -30)

	// Parse dates if provided
	if fromDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			from = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid from_date format. Use YYYY-MM-DD", err)
			return
		}
	}
	if toDateStr != "" {
		if parsed, err := time.Parse("2006-01-02", toDateStr); err == nil {
			to = parsed
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_date format. Use YYYY-MM-DD", err)
			return
		}
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Get analytics
	analytics, err := h.paymentService.GetPaymentMethodAnalytics(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get payment method analytics", err)
		return
	}

	response := dto.ToPaymentMethodAnalyticsResponse(analytics)
	presentation.SendSuccessResponse(c, http.StatusOK, "Payment method analytics retrieved successfully", response)
}

// HandleWebhook handles webhook notifications from payment providers
// @Summary Handle payment webhook
// @Description Handle webhook notifications from payment providers
// @Tags Payments
// @Accept json
// @Produce json
// @Param provider path string true "Payment provider"
// @Param webhook body dto.PaymentWebhookRequest true "Webhook data"
// @Success 200 {object} presentation.SuccessResponse{data=dto.WebhookEventResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /payments/webhooks/{provider} [post]
func (h *PaymentHandler) HandleWebhook(c *gin.Context) {
	provider := c.Param("provider")
	if provider == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Provider is required", nil)
		return
	}

	// Get raw body for webhook processing
	body, err := c.GetRawData()
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to read request body", err)
		return
	}

	// Get signature from the provider's header. Each provider names it differently:
	// Wave → Wave-Signature (t=..,v1=..), Stripe → Stripe-Signature, others (Orange
	// notif, mock) → a generic X-Signature. First non-empty wins.
	signature := c.GetHeader("Wave-Signature")
	if signature == "" {
		signature = c.GetHeader("Stripe-Signature")
	}
	if signature == "" {
		signature = c.GetHeader("X-Signature")
	}

	// The webhook is unauthenticated: the service resolves the owning tenant from
	// the payment reference echoed in the payload and validates the signature
	// against that tenant's credentials before any state change (P0-2). No caller-
	// supplied tenant/user placeholder.
	event, err := h.paymentService.ProcessWebhook(
		c.Request.Context(),
		provider,
		body,
		signature,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "webhook_verification_failed" {
				presentation.SendErrorResponse(c, http.StatusUnauthorized, domainErr.Message, err)
				return
			}
			if domainErr.Type == "payment_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, domainErr.Message, err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process webhook", err)
		return
	}

	response := dto.WebhookEventResponse{
		EventID:       event.EventID,
		PaymentID:     event.PaymentID.String(),
		EventType:     event.EventType,
		Processed:     event.Processed,
		ProcessedAt:   event.ProcessedAt,
		Message:       event.Message,
		UpdatedStatus: string(event.UpdatedStatus),
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Webhook processed successfully", response)
}

// ListPaymentMethods returns the catalog of payment methods visible to the
// calling tenant, filtered by the tenant's regulatory profile.
// @Summary List available payment methods
// @Description Returns the catalog of payment methods filtered by the tenant's regulatory profile (e.g. moov_money is included only for west_africa tenants).
// @Tags Payments
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=object} "Payment methods retrieved"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /payments/methods [get]
func (h *PaymentHandler) ListPaymentMethods(c *gin.Context) {
	// 1. Extract tenant context (CRITICAL for security)
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant ID not found in context", nil)
		return
	}
	tenantID, err := parseContextID(tenantIDValue, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Invalid tenant ID type", nil)
		return
	}

	// 2. Extract user context (template step — unused in body but required for audit trail)
	_, exists = c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"User ID not found in context", nil)
		return
	}

	// 3. No request body to parse.

	// 4. Resolve tenant regulatory profile for catalog filtering.
	regulatoryProfile := ""
	if h.tenantRepo != nil {
		// Tenant-existence guard (not-found → 500): must surface the lookup error.
		if _, lookupErr := h.tenantRepo.FindByID(c.Request.Context(), tenantID); lookupErr != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError,
				"Failed to retrieve tenant information", lookupErr)
			return
		}
		// Resolve the profile via the overlay-aware getter (CFG.3b-4) rather than a raw
		// tenant.Settings read, so the L2-store value wins and it survives the
		// organizations.settings drop (3c). A resolve error is non-fatal here — the
		// existence guard above already covered the hard not-found case; at worst the
		// catalog is not region-filtered.
		if rp, rpErr := h.tenantRepo.GetRegulatoryProfile(c.Request.Context(), tenantID); rpErr == nil {
			regulatoryProfile = rp
		}
	}

	// 5. Retrieve catalog entries for the tenant (resolved L0 -> L1 -> L2 via
	// the customizations resolver — see payment_method_catalog.go).
	descriptors, err := h.paymentMethodCatalog.ListForTenant(c.Request.Context(), tenantID, regulatoryProfile)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to resolve payment methods", err)
		return
	}

	// 6. Marshal to wire DTOs and respond.
	items := make([]dto.PaymentMethodResponse, 0, len(descriptors))
	for _, d := range descriptors {
		items = append(items, dto.FromDescriptor(d))
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Payment methods retrieved successfully",
		gin.H{"items": items})
}
