package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// InvoiceServiceInterface defines the interface that invoice services must implement
type InvoiceServiceInterface interface {
	CreateInvoice(ctx context.Context, request services.CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (*domain.Invoice, error)
	GetInvoice(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*domain.Invoice, error)
	ListInvoices(ctx context.Context, tenantID sharedDomain.ID, filter services.InvoiceFilter, limit, offset int) ([]*domain.Invoice, int64, error)
	UpdateInvoiceStatus(ctx context.Context, invoiceID sharedDomain.ID, status domain.InvoiceStatus, notes string, tenantID, userID sharedDomain.ID) (*domain.Invoice, error)
	SendInvoice(ctx context.Context, invoiceID sharedDomain.ID, recipientEmail string, message string, sendCopy bool, tenantID, userID sharedDomain.ID) (*domain.Invoice, error)
	MarkInvoicePaid(ctx context.Context, invoiceID sharedDomain.ID, paymentMethod string, paymentReference string, paymentDate time.Time, notes string, metadata sharedDomain.JSONMap, tenantID, userID sharedDomain.ID) (*domain.Invoice, error)
	CancelInvoice(ctx context.Context, invoiceID sharedDomain.ID, tenantID, userID sharedDomain.ID) (*domain.Invoice, error)
	GetInvoiceStats(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error)
	ProcessOverdueInvoices(ctx context.Context, tenantID, userID sharedDomain.ID) (*services.ProcessOverdueResult, error)
	PreviewInvoiceHTML(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (string, error)
	PreviewInvoiceDraftHTML(ctx context.Context, request services.CreateInvoiceRequest, tenantID, createdBy sharedDomain.ID) (string, error)
	EnsureInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) error
	// RegenerateInvoicePDF reports true while the new PDF is still rendering.
	RegenerateInvoicePDF(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (bool, error)
}

type InvoiceHandler struct {
	invoiceService InvoiceServiceInterface
	validator      *validator.Validate

	// allocationRepo resolves the payments that settled an invoice. Optional:
	// nil (e.g. in tests that don't exercise allocations) simply omits the
	// "allocations" field from the response rather than erroring.
	allocationRepo domain.PaymentAllocationRepository

	// taxLinePolicy optionally resolves the country-pack tax-line policy
	// (auto|hidden|always) to override the DTO's automatic show_tax_line. Nil →
	// automatic rule only. Wired in bootstrap via the tenant TaxLinePolicyResolver.
	taxLinePolicy TaxLinePolicyResolver
}

// TaxLinePolicyResolver resolves the invoice tax-line policy for a tenant
// ("auto"|"hidden"|"always"). Satisfied by the tenant module's
// resolvers.TaxLinePolicyResolver; wired via SetTaxLinePolicyResolver.
type TaxLinePolicyResolver interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// SetTaxLinePolicyResolver wires the optional country-pack tax-line resolver.
func (h *InvoiceHandler) SetTaxLinePolicyResolver(r TaxLinePolicyResolver) {
	h.taxLinePolicy = r
}

func NewInvoiceHandler(invoiceService InvoiceServiceInterface, allocationRepo domain.PaymentAllocationRepository) *InvoiceHandler {
	return &InvoiceHandler{
		invoiceService: invoiceService,
		validator:      validator.New(),
		allocationRepo: allocationRepo,
	}
}

// CreateInvoice creates a new invoice
// @Summary Create a new invoice
// @Description Create a new invoice in the system
// @Tags Invoices
// @Accept json
// @Produce json
// @Param invoice body dto.CreateInvoiceRequest true "Invoice data"
// @Success 201 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices [post]
func (h *InvoiceHandler) CreateInvoice(c *gin.Context) {
	var req dto.CreateInvoiceRequest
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

	// Parse client ID
	clientID, err := sharedDomain.ParseID(req.ClientID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid client ID", err)
		return
	}

	// Convert request to service request
	serviceReq := services.CreateInvoiceRequest{
		ClientID:    clientID,
		ClientName:  req.ClientName,
		ClientEmail: req.ClientEmail,
		Title:       req.Title,
		Description: req.Description,
		DueDate:     &req.DueDate,
		Currency:    req.Currency,
		TaxRate:     req.TaxRate,
		Notes:       req.Notes,
		Terms:       req.Terms,
		Tags:        req.Tags,
		Metadata:    req.Metadata,
	}

	// Convert property and transaction IDs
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

	if req.LeaseID != nil {
		leaseID, err := sharedDomain.ParseID(*req.LeaseID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
			return
		}
		serviceReq.LeaseID = &leaseID
	}
	serviceReq.PeriodStart, serviceReq.PeriodEnd = req.PeriodStart, req.PeriodEnd

	// Convert items
	serviceReq.Items = make([]services.CreateInvoiceItemRequest, len(req.Items))
	for i, item := range req.Items {
		kind := domain.LineKind(item.Kind)
		if kind != "" && !kind.IsValid() {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid item kind: "+item.Kind, nil)
			return
		}
		serviceReq.Items[i] = services.CreateInvoiceItemRequest{
			Description: item.Description,
			Quantity:    item.Quantity,
			UnitPrice:   sharedDomain.Money{Amount: item.UnitPrice, Currency: req.Currency},
			TaxRate:     item.TaxRate,
			Kind:        kind,
		}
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

	// Create invoice
	invoice, err := h.invoiceService.CreateInvoice(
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
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create invoice", err)
		return
	}

	response := dto.ToInvoiceResponse(invoice)
	presentation.SendSuccessResponse(c, http.StatusCreated, "Invoice created successfully", response)
}

// GetInvoice retrieves an invoice by ID
// @Summary Get invoice by ID
// @Description Retrieve a specific invoice by its ID
// @Tags Invoices
// @Produce json
// @Param id path string true "Invoice ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/{id} [get]
func (h *InvoiceHandler) GetInvoice(c *gin.Context) {
	invoiceID := c.Param("id")
	if invoiceID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Parse IDs
	invoiceIDParsed, err := sharedDomain.ParseID(invoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
		return
	}
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	invoice, err := h.invoiceService.GetInvoice(
		c.Request.Context(),
		invoiceIDParsed,
		tenantIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "invoice_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
				return
			}
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve invoice", err)
		return
	}

	// Enrich the detail view with the payments that settled this invoice.
	// The invoice was just tenant-verified above, so scoping allocations by
	// its ID is implicitly tenant-safe. Best-effort: a lookup failure logs
	// nothing here (repo errors are rare/transient) and simply falls back to
	// an invoice response without allocations rather than failing the whole
	// request.
	var allocations []domain.PaymentAllocation
	if h.allocationRepo != nil {
		if found, allocErr := h.allocationRepo.FindByInvoice(c.Request.Context(), invoiceIDParsed); allocErr == nil {
			allocations = found
		}
	}

	response := dto.ToInvoiceResponseWithAllocations(invoice, allocations)

	// #499 — country-pack override of the tax-line policy. Default (no resolver /
	// "auto") keeps the automatic rule computed in the DTO (show only when tax ≠
	// 0); "hidden" (e.g. CI) forces it off, "always" forces it on. Best-effort.
	if h.taxLinePolicy != nil {
		if policy, perr := h.taxLinePolicy.Resolve(c.Request.Context(), tenantIDParsed); perr == nil {
			switch policy {
			case "hidden":
				response.ShowTaxLine = false
			case "always":
				response.ShowTaxLine = true
			}
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice retrieved successfully", response)
}

// PreviewInvoice renders an HTML preview of a persisted invoice. Read-only:
// nothing is persisted, no PDF, no event — decouples preview from PDF document
// generation. Returns text/html.
// @Router /invoices/{id}/preview [get]
func (h *InvoiceHandler) PreviewInvoice(c *gin.Context) {
	invoiceID := c.Param("id")
	if invoiceID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
		return
	}
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	invoiceIDParsed, err := sharedDomain.ParseID(invoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
		return
	}
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	html, err := h.invoiceService.PreviewInvoiceHTML(c.Request.Context(), invoiceIDParsed, tenantIDParsed)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok && domainErr.Type == "invoice_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to render invoice preview", err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// PreviewInvoiceDraft renders an HTML preview from a draft invoice request
// WITHOUT persisting anything — the proforma primitive. Same construction as
// CreateInvoice (so preview == issued). Returns text/html.
// @Router /invoices/preview [post]
func (h *InvoiceHandler) PreviewInvoiceDraft(c *gin.Context) {
	var req dto.CreateInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}
	if err := h.validator.Struct(&req); err != nil {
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
	clientID, err := sharedDomain.ParseID(req.ClientID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid client ID", err)
		return
	}

	serviceReq := services.CreateInvoiceRequest{
		ClientID:    clientID,
		ClientName:  req.ClientName,
		ClientEmail: req.ClientEmail,
		Title:       req.Title,
		Description: req.Description,
		DueDate:     &req.DueDate,
		Currency:    req.Currency,
		TaxRate:     req.TaxRate,
		Notes:       req.Notes,
		Terms:       req.Terms,
		Tags:        req.Tags,
		Metadata:    req.Metadata,
	}
	serviceReq.Items = make([]services.CreateInvoiceItemRequest, len(req.Items))
	for i, item := range req.Items {
		serviceReq.Items[i] = services.CreateInvoiceItemRequest{
			Description: item.Description,
			Quantity:    item.Quantity,
			UnitPrice:   sharedDomain.Money{Amount: item.UnitPrice, Currency: req.Currency},
			TaxRate:     item.TaxRate,
		}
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

	html, err := h.invoiceService.PreviewInvoiceDraftHTML(c.Request.Context(), serviceReq, tenantIDParsed, userIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to render draft invoice preview", err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// ListInvoices lists invoices with pagination and filtering
// @Summary List invoices
// @Description List invoices with optional filtering and pagination
// @Tags Invoices
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20, max: 100)"
// @Param status query string false "Filter by status"
// @Param client_id query string false "Filter by client ID"
// @Param from_date query string false "Filter from date (YYYY-MM-DD)"
// @Param to_date query string false "Filter to date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceListResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices [get]
func (h *InvoiceHandler) ListInvoices(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// Parse query parameters
	status := c.Query("status")
	clientID := c.Query("client_id")
	fromDateStr := c.Query("from_date")
	toDateStr := c.Query("to_date")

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

	// Text search: match client name or invoice number (q or search).
	search := c.Query("q")
	if search == "" {
		search = c.Query("search")
	}

	// Create filter
	filter := services.InvoiceFilter{
		Status:   status,
		FromDate: fromDate,
		ToDate:   toDate,
		Search:   search,
	}
	if clientID != "" {
		clientIDParsed, err := sharedDomain.ParseID(clientID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid client ID", err)
			return
		}
		filter.ClientID = &clientIDParsed
	}

	// Parse tenant ID
	tenantIDParsed, err := parseContextID(tenantID, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// List invoices
	invoices, totalCount, err := h.invoiceService.ListInvoices(
		c.Request.Context(),
		tenantIDParsed,
		filter,
		pp.PageSize,
		pp.Offset(),
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list invoices", err)
		return
	}

	// Convert to response
	invoiceResponses := make([]dto.InvoiceResponse, len(invoices))
	for i, invoice := range invoices {
		invoiceResponses[i] = dto.ToInvoiceResponse(invoice)
	}

	presentation.SendPaginatedResponse(c, "Invoices retrieved successfully", invoiceResponses, totalCount, pp.Page, pp.PageSize)
}

// UpdateInvoiceStatus updates the status of an invoice
// @Summary Update invoice status
// @Description Update the status of an existing invoice
// @Tags Invoices
// @Accept json
// @Produce json
// @Param id path string true "Invoice ID"
// @Param request body dto.UpdateInvoiceStatusRequest true "Status update data"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/{id}/status [put]
func (h *InvoiceHandler) UpdateInvoiceStatus(c *gin.Context) {
	invoiceID := c.Param("id")
	if invoiceID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
		return
	}

	var req dto.UpdateInvoiceStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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

	// Parse status
	status, err := dto.ParseInvoiceStatus(req.Status)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice status", err)
		return
	}

	// Parse IDs
	invoiceIDParsed, err := sharedDomain.ParseID(invoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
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

	// Update status
	invoice, err := h.invoiceService.UpdateInvoiceStatus(
		c.Request.Context(),
		invoiceIDParsed,
		status,
		req.Notes,
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "invoice_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update invoice status", err)
		return
	}

	response := dto.ToInvoiceResponse(invoice)
	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice status updated successfully", response)
}

// SendInvoice sends an invoice to the client
// @Summary Send invoice
// @Description Send an invoice to the client via email
// @Tags Invoices
// @Accept json
// @Produce json
// @Param id path string true "Invoice ID"
// @Param request body dto.SendInvoiceRequest true "Send invoice data"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/{id}/send [post]
func (h *InvoiceHandler) SendInvoice(c *gin.Context) {
	invoiceID := c.Param("id")
	if invoiceID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
		return
	}

	var req dto.SendInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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
	invoiceIDParsed, err := sharedDomain.ParseID(invoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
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

	// Send invoice
	invoice, err := h.invoiceService.SendInvoice(
		c.Request.Context(),
		invoiceIDParsed,
		req.RecipientEmail,
		req.Message,
		req.SendCopy,
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "invoice_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send invoice", err)
		return
	}

	response := dto.ToInvoiceResponse(invoice)
	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice sent successfully", response)
}

// MarkInvoicePaid marks an invoice as paid
// @Summary Mark invoice as paid
// @Description Mark an invoice as paid with payment details
// @Tags Invoices
// @Accept json
// @Produce json
// @Param id path string true "Invoice ID"
// @Param request body dto.MarkInvoicePaidRequest true "Payment data"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/{id}/mark-paid [post]
func (h *InvoiceHandler) MarkInvoicePaid(c *gin.Context) {
	invoiceID := c.Param("id")
	if invoiceID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
		return
	}

	var req dto.MarkInvoicePaidRequest
	if err := c.ShouldBindJSON(&req); err != nil {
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

	paymentDate := time.Now().UTC()
	if req.PaymentDate != nil {
		paymentDate = *req.PaymentDate
	}

	// Parse IDs
	invoiceIDParsed, err := sharedDomain.ParseID(invoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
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

	// Mark as paid
	invoice, err := h.invoiceService.MarkInvoicePaid(
		c.Request.Context(),
		invoiceIDParsed,
		req.PaymentMethod,
		req.PaymentReference,
		paymentDate,
		req.Notes,
		req.Metadata,
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "invoice_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to mark invoice as paid", err)
		return
	}

	response := dto.ToInvoiceResponse(invoice)
	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice marked as paid successfully", response)
}

// CancelInvoice cancels an invoice
// @Summary Cancel invoice
// @Description Cancel an existing invoice
// @Tags Invoices
// @Produce json
// @Param id path string true "Invoice ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/{id}/cancel [post]
func (h *InvoiceHandler) CancelInvoice(c *gin.Context) {
	invoiceID := c.Param("id")
	if invoiceID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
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
	invoiceIDParsed, err := sharedDomain.ParseID(invoiceID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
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

	// Cancel invoice
	invoice, err := h.invoiceService.CancelInvoice(
		c.Request.Context(),
		invoiceIDParsed,
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		if domainErr, ok := err.(*sharedDomain.DomainError); ok {
			if domainErr.Type == "invoice_not_found" {
				presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
				return
			}
			presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to cancel invoice", err)
		return
	}

	response := dto.ToInvoiceResponse(invoice)
	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice cancelled successfully", response)
}

// extractInvoiceActionContext parses the invoice ID (path) + tenant/user IDs
// (context) shared by the invoice action endpoints. On failure it sends the
// error response and returns ok=false.
func (h *InvoiceHandler) extractInvoiceActionContext(c *gin.Context) (invoiceID, tenantID, userID sharedDomain.ID, ok bool) {
	idStr := c.Param("id")
	if idStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invoice ID is required", nil)
		return
	}
	userIDRaw, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	tenantIDRaw, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	invoiceID, err := sharedDomain.ParseID(idStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid invoice ID", err)
		return
	}
	tenantID, err = parseContextID(tenantIDRaw, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	userID, err = parseContextID(userIDRaw, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}
	return invoiceID, tenantID, userID, true
}

// PatchInvoiceRequest is the body for the PATCH-with-action invoice dispatcher.
type PatchInvoiceRequest struct {
	Action string `json:"action" binding:"required"` // send | mark-paid | cancel | generate

	// send
	RecipientEmail string `json:"recipient_email"`
	Message        string `json:"message"`
	SendCopy       bool   `json:"send_copy"`

	// mark-paid
	PaymentMethod    string                 `json:"payment_method"`
	PaymentReference string                 `json:"payment_reference"`
	PaymentDate      *time.Time             `json:"payment_date"`
	Notes            string                 `json:"notes"`
	Metadata         map[string]interface{} `json:"metadata"`
}

// PatchInvoice handles PATCH /api/v1/invoices/:id
//
// Single PATCH-with-action endpoint replacing the action-verb routes
// POST /:id/send, POST /:id/mark-paid, POST /:id/cancel (per the
// no-action-verbs-in-URLs convention). The `action` field selects the operation.
//
// @Summary Invoice action (send / mark-paid / cancel)
// @Tags Invoices
// @Accept json
// @Produce json
// @Param id path string true "Invoice ID"
// @Param request body PatchInvoiceRequest true "Action + parameters"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/{id} [patch]
func (h *InvoiceHandler) PatchInvoice(c *gin.Context) {
	invoiceID, tenantID, userID, ok := h.extractInvoiceActionContext(c)
	if !ok {
		return
	}

	var req PatchInvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.ValidationErrorResponse(c, err.Error())
		return
	}

	switch req.Action {
	case "send":
		if req.RecipientEmail == "" {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "recipient_email is required for action 'send'", nil)
			return
		}
		invoice, err := h.invoiceService.SendInvoice(c.Request.Context(), invoiceID,
			req.RecipientEmail, req.Message, req.SendCopy, tenantID, userID)
		if err != nil {
			h.handleInvoiceActionError(c, err, "Failed to send invoice")
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invoice sent successfully", dto.ToInvoiceResponse(invoice))
	case "mark-paid":
		if req.PaymentMethod == "" {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "payment_method is required for action 'mark-paid'", nil)
			return
		}
		paymentDate := time.Now().UTC()
		if req.PaymentDate != nil {
			paymentDate = *req.PaymentDate
		}
		invoice, err := h.invoiceService.MarkInvoicePaid(c.Request.Context(), invoiceID,
			req.PaymentMethod, req.PaymentReference, paymentDate, req.Notes, req.Metadata, tenantID, userID)
		if err != nil {
			h.handleInvoiceActionError(c, err, "Failed to mark invoice as paid")
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invoice marked as paid successfully", dto.ToInvoiceResponse(invoice))
	case "cancel":
		invoice, err := h.invoiceService.CancelInvoice(c.Request.Context(), invoiceID, tenantID, userID)
		if err != nil {
			h.handleInvoiceActionError(c, err, "Failed to cancel invoice")
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invoice cancelled successfully", dto.ToInvoiceResponse(invoice))
	case "generate":
		// Persist the avis (renter statement) PDF on demand. Idempotent —
		// EnsureInvoicePDF skips when a document already exists, so re-issuing is
		// safe; the UI gates the button on the invoice already having a document.
		// A PDF still being prepared by its job answers 202 with the invoice.
		err := h.invoiceService.EnsureInvoicePDF(c.Request.Context(), invoiceID, tenantID)
		pending := errors.Is(err, documentrender.ErrRenderPending)
		if err != nil && !pending {
			h.handleInvoiceActionError(c, err, "Failed to generate invoice document")
			return
		}
		invoice, err := h.invoiceService.GetInvoice(c.Request.Context(), invoiceID, tenantID)
		if err != nil {
			h.handleInvoiceActionError(c, err, "Failed to load invoice after generation")
			return
		}
		if pending {
			presentation.SendSuccessResponse(c, http.StatusAccepted, "The PDF is being prepared", dto.ToInvoiceResponse(invoice))
			return
		}
		presentation.SendSuccessResponse(c, http.StatusOK, "Invoice document generated successfully", dto.ToInvoiceResponse(invoice))
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid action; expected 'send', 'mark-paid', 'cancel', or 'generate'", nil)
	}
}

// handleInvoiceActionError maps invoice service errors to HTTP responses,
// shared by the PATCH dispatcher branches (mirrors the legacy handlers).
func (h *InvoiceHandler) handleInvoiceActionError(c *gin.Context, err error, fallback string) {
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	if domainErr, ok := err.(*sharedDomain.DomainError); ok {
		if domainErr.Type == "invoice_not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Invoice not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, domainErr.Message, err)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, fallback, err)
}

// GetInvoiceStats retrieves invoice statistics
// @Summary Get invoice statistics
// @Description Get comprehensive invoice statistics for a period
// @Tags Invoices
// @Produce json
// @Param from_date query string false "From date (YYYY-MM-DD)"
// @Param to_date query string false "To date (YYYY-MM-DD)"
// @Success 200 {object} presentation.SuccessResponse{data=dto.InvoiceStatsResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/stats [get]
func (h *InvoiceHandler) GetInvoiceStats(c *gin.Context) {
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
	stats, err := h.invoiceService.GetInvoiceStats(
		c.Request.Context(),
		tenantIDParsed,
		from,
		to,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get invoice statistics", err)
		return
	}

	response := dto.ToInvoiceStatsResponse(stats)
	presentation.SendSuccessResponse(c, http.StatusOK, "Invoice statistics retrieved successfully", response)
}

// ProcessOverdueInvoices processes overdue invoices
// @Summary Process overdue invoices
// @Description Process all overdue invoices and send notifications
// @Tags Invoices
// @Produce json
// @Success 200 {object} presentation.SuccessResponse{data=dto.ProcessOverdueInvoicesResponse}
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /invoices/process-overdue [post]
func (h *InvoiceHandler) ProcessOverdueInvoices(c *gin.Context) {
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	// Parse IDs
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

	// Process overdue invoices
	result, err := h.invoiceService.ProcessOverdueInvoices(
		c.Request.Context(),
		tenantIDParsed,
		userIDParsed,
	)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to process overdue invoices", err)
		return
	}

	// Convert result to response
	invoiceIDs := make([]string, len(result.ProcessedInvoiceIDs))
	for i, id := range result.ProcessedInvoiceIDs {
		invoiceIDs[i] = id.String()
	}

	response := dto.ProcessOverdueInvoicesResponse{
		ProcessedCount:      result.ProcessedCount,
		NotificationsSent:   result.NotificationsSent,
		ProcessedInvoiceIDs: invoiceIDs,
		Errors:              result.Errors,
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Overdue invoices processed successfully", response)
}
