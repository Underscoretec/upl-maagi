package http

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"maagi/internal/modules/documents/application/commands"
	"maagi/internal/modules/documents/application/interfaces"
	"maagi/internal/modules/documents/application/queries"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// DocumentPDFReader is the narrow read-only port GetDocumentContent needs —
// just the raw-bytes primitive, tenant-scoped (404s on a cross-tenant or
// missing document). Satisfied structurally by
// *documentsServices.DocumentGenerationService.GetDocumentPDF; declared here
// (rather than importing the application/services package directly) so this
// handler depends on the narrowest possible surface, mirroring
// StatementDocumentURLResolver's GetDocumentPDF port in
// financial/presentation/handlers/renter_statement_handler.go.
type DocumentPDFReader interface {
	GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error)
}

// DocumentRevisionLister lists a document's revisions, newest first, scoped to
// the tenant. Satisfied by DocumentGenerationService.DocumentRevisions.
type DocumentRevisionLister interface {
	DocumentRevisions(ctx context.Context, tenantID, documentID sharedDomain.ID) ([]*domain.DocumentRevision, error)
}

// DocumentHandler handles HTTP requests for documents
type DocumentHandler struct {
	generateDocumentHandler    *commands.GenerateDocumentHandler
	regenerateDocumentHandler  *commands.RegenerateDocumentHandler
	sendDocumentHandler        *commands.SendDocumentHandler
	archiveDocumentHandler     *commands.ArchiveDocumentHandler
	voidDocumentHandler        *commands.VoidDocumentHandler
	getDocumentHandler         *queries.GetDocumentQueryHandler
	listDocumentsHandler       *queries.ListDocumentsQueryHandler
	getDocumentByNumberHandler *queries.GetDocumentByNumberQueryHandler
	getPresignedURLHandler     *queries.GetDocumentPresignedURLHandler
	logger                     sharedDomain.Logger
	paymentIntegrator          interfaces.DocumentPaymentIntegrator
	pdfReader                  DocumentPDFReader
	revisions                  DocumentRevisionLister
}

// NewDocumentHandler creates a new document handler
func NewDocumentHandler(
	generateDocumentHandler *commands.GenerateDocumentHandler,
	regenerateDocumentHandler *commands.RegenerateDocumentHandler,
	sendDocumentHandler *commands.SendDocumentHandler,
	archiveDocumentHandler *commands.ArchiveDocumentHandler,
	voidDocumentHandler *commands.VoidDocumentHandler,
	getDocumentHandler *queries.GetDocumentQueryHandler,
	listDocumentsHandler *queries.ListDocumentsQueryHandler,
	getDocumentByNumberHandler *queries.GetDocumentByNumberQueryHandler,
	getPresignedURLHandler *queries.GetDocumentPresignedURLHandler,
	logger sharedDomain.Logger,
) *DocumentHandler {
	return &DocumentHandler{
		generateDocumentHandler:    generateDocumentHandler,
		regenerateDocumentHandler:  regenerateDocumentHandler,
		sendDocumentHandler:        sendDocumentHandler,
		archiveDocumentHandler:     archiveDocumentHandler,
		voidDocumentHandler:        voidDocumentHandler,
		getDocumentHandler:         getDocumentHandler,
		listDocumentsHandler:       listDocumentsHandler,
		getDocumentByNumberHandler: getDocumentByNumberHandler,
		getPresignedURLHandler:     getPresignedURLHandler,
		logger:                     logger,
	}
}

// SetPaymentIntegrator allows wiring a DocumentPaymentIntegrator after handler creation
func (h *DocumentHandler) SetPaymentIntegrator(pi interfaces.DocumentPaymentIntegrator) {
	h.paymentIntegrator = pi
}

// SetDocumentPDFReader wires the raw-bytes PDF reader GetDocumentContent
// needs, after handler creation (mirrors SetPaymentIntegrator).
func (h *DocumentHandler) SetDocumentPDFReader(r DocumentPDFReader) {
	h.pdfReader = r
}

// SetDocumentRevisionLister wires the revision history
// (GET /documents/:id/revisions).
func (h *DocumentHandler) SetDocumentRevisionLister(l DocumentRevisionLister) {
	h.revisions = l
}

// documentRevisionResponse is one render of a document. The render input is
// not returned: it holds the document's full data and stays server-side.
type documentRevisionResponse struct {
	Revision        int     `json:"revision"`
	Status          string  `json:"status"`
	Reason          string  `json:"reason"`
	TemplateVersion int     `json:"template_version"`
	Engine          string  `json:"engine"`
	Renderer        string  `json:"renderer,omitempty"`
	PDFSHA256       string  `json:"pdf_sha256,omitempty"`
	PDFSize         int64   `json:"pdf_size,omitempty"`
	FailureCode     string  `json:"failure_code,omitempty"`
	CreatedBy       *string `json:"created_by,omitempty"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// ListDocumentRevisions handles GET /api/v1/documents/:id/revisions: the
// document's renders, newest first.
func (h *DocumentHandler) ListDocumentRevisions(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	documentID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}
	if h.revisions == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Document history is not available", nil)
		return
	}
	revs, err := h.revisions.DocumentRevisions(c.Request.Context(), tenantID, documentID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list document revisions", err)
		return
	}
	out := make([]documentRevisionResponse, 0, len(revs))
	for _, r := range revs {
		item := documentRevisionResponse{
			Revision: r.Revision, Status: string(r.Status), Reason: string(r.Reason),
			TemplateVersion: r.TemplateVersion, Engine: string(r.Engine), Renderer: r.Renderer,
			PDFSHA256: r.PDFSHA256, PDFSize: r.PDFSize, FailureCode: r.FailureCode,
			CreatedAt: r.CreatedAt.UTC().Format(time.RFC3339), UpdatedAt: r.UpdatedAt.UTC().Format(time.RFC3339),
		}
		if r.CreatedBy != nil {
			by := r.CreatedBy.String()
			item.CreatedBy = &by
		}
		out = append(out, item)
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Document revisions", map[string]interface{}{"revisions": out})
}

// GenerateDocumentRequest represents the HTTP request for generating a document
type GenerateDocumentRequest struct {
	DocumentType   string                 `json:"document_type"`
	TemplateID     *string                `json:"template_id,omitempty"`
	Title          string                 `json:"title"`
	Description    string                 `json:"description,omitempty"`
	Language       string                 `json:"language"`
	Data           map[string]interface{} `json:"data"`
	EntityRef      *string                `json:"entity_ref,omitempty"` // Entity reference for data assembly (format: "type:uuid")
	RelatedEntity  string                 `json:"related_entity,omitempty"`
	CustomBranding *domain.BrandSettings  `json:"custom_branding,omitempty"`
}

// GenerateDocumentResponse represents the HTTP response for document generation
type GenerateDocumentResponse struct {
	DocumentID           string  `json:"document_id"`
	DocumentNumber       string  `json:"document_number"`
	PDFPath              string  `json:"pdf_path"`
	HTMLPreview          string  `json:"html_preview,omitempty"`
	DownloadURL          *string `json:"download_url,omitempty"`
	DownloadURLExpiresAt *string `json:"download_url_expires_at,omitempty"`
	// Status is "ready" when the PDF is there, "rendering" while it is still
	// being prepared (202); the user is notified when it is ready.
	Status string `json:"status"`
	// Revision is the document revision this render produces.
	Revision int `json:"revision,omitempty"`
}

// ListDocumentsResponse represents the HTTP response for listing documents
type ListDocumentsResponse struct {
	Documents   []*domain.Document `json:"documents"`
	Total       int64              `json:"total"`
	Page        int                `json:"page"`
	Limit       int                `json:"limit"`
	TotalPages  int                `json:"total_pages"`
	HasNext     bool               `json:"has_next"`
	HasPrevious bool               `json:"has_previous"`
}

// GenerateDocument handles POST /api/v1/documents/generate
func (h *DocumentHandler) GenerateDocument(c *gin.Context) {
	// Extract tenant ID from context (set by auth middleware)
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract user ID from context
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Parse request
	var req GenerateDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Parse document type
	docType := domain.DocumentType(req.DocumentType)
	if !docType.IsValid() {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document type", nil)
		return
	}

	// Parse template ID if provided
	var templateID *sharedDomain.ID
	if req.TemplateID != nil {
		id, err := sharedDomain.ParseID(*req.TemplateID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid template ID", err)
			return
		}
		templateID = &id
	}

	// Create command
	cmd := commands.GenerateDocumentCommand{
		TenantID:       tenantID,
		DocumentType:   docType,
		TemplateID:     templateID,
		Title:          req.Title,
		Description:    req.Description,
		Language:       req.Language,
		Data:           req.Data,
		EntityRef:      req.EntityRef,
		RelatedEntity:  req.RelatedEntity,
		GeneratedBy:    userID,
		CustomBranding: req.CustomBranding,
	}

	// Execute command
	result, err := h.generateDocumentHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		sendRenderError(c, "Failed to generate document", err)
		return
	}
	h.sendRenderResult(c, tenantID, result, http.StatusCreated, "Document generated successfully")
}

// sendRenderResult answers a generate or regenerate: the document with its
// download link when the PDF is ready (readyStatus), or 202 while its job is
// still preparing it.
func (h *DocumentHandler) sendRenderResult(c *gin.Context, tenantID sharedDomain.ID, result *commands.GenerateDocumentResult, readyStatus int, readyMessage string) {
	response := GenerateDocumentResponse{
		DocumentID:     result.DocumentID.String(),
		DocumentNumber: result.DocumentNumber,
		PDFPath:        result.PDFPath,
		HTMLPreview:    result.HTMLPreview,
		Status:         "ready",
		Revision:       result.Revision,
	}
	if result.Rendering {
		response.Status = "rendering"
		presentation.SendSuccessResponse(c, http.StatusAccepted, "The PDF is being prepared", response)
		return
	}

	// Generate presigned download URL (best-effort, non-fatal)
	q := queries.GetDocumentPresignedURLQuery{
		DocumentID: result.DocumentID,
		TenantID:   tenantID,
		ExpiresIn:  1 * time.Hour,
	}
	if downloadURL, err := h.getPresignedURLHandler.Handle(c.Request.Context(), q); err == nil {
		response.DownloadURL = &downloadURL
		expiresAt := time.Now().Add(1 * time.Hour).UTC().Format(time.RFC3339)
		response.DownloadURLExpiresAt = &expiresAt
	}
	presentation.SendSuccessResponse(c, readyStatus, readyMessage, response)
}

// sendRenderError answers a failed generate or regenerate with a code the
// frontend translates where one applies.
func sendRenderError(c *gin.Context, message string, err error) {
	switch {
	case errors.Is(err, domain.ErrRegenerateNeedsInput):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "document_regenerate_unavailable", "This document can't be regenerated here", err)
	case presentation.SendDocumentRenderUnavailable(c, err):
	case errors.Is(err, domain.ErrRentNoticeUnnumbered):
		presentation.SendErrorResponseWithCode(c, http.StatusUnprocessableEntity, "rent_notice_unnumbered", "A rent notice is issued from its invoice", err)
	case errors.Is(err, domain.ErrRenderFailed):
		presentation.SendErrorResponseWithCode(c, http.StatusUnprocessableEntity, "document_render_failed", "The PDF could not be prepared", err)
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, message, err)
	}
}

// GetDocument handles GET /api/v1/documents/:id
func (h *DocumentHandler) GetDocument(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Create query
	query := queries.GetDocumentQuery{
		DocumentID: documentID,
		TenantID:   tenantID,
	}

	// Execute query
	document, err := h.getDocumentHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Document not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document retrieved successfully", document)
}

// ListDocuments handles GET /api/v1/documents
func (h *DocumentHandler) ListDocuments(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Parse query parameters
	var documentType *domain.DocumentType
	if docTypeStr := c.Query("document_type"); docTypeStr != "" {
		dt := domain.DocumentType(docTypeStr)
		if dt.IsValid() {
			documentType = &dt
		}
	}

	var status *domain.DocumentStatus
	if statusStr := c.Query("status"); statusStr != "" {
		st := domain.DocumentStatus(statusStr)
		if st.IsValid() {
			status = &st
		}
	}

	var dateFrom, dateTo, relatedEntity, searchQuery *string
	if df := c.Query("date_from"); df != "" {
		dateFrom = &df
	}
	if dt := c.Query("date_to"); dt != "" {
		dateTo = &dt
	}
	if re := c.Query("related_entity"); re != "" {
		relatedEntity = &re
	}
	if sq := c.Query("search"); sq != "" {
		searchQuery = &sq
	}

	var pp presentation.PaginationParams
	if err := c.ShouldBindQuery(&pp); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid pagination parameters", err)
		return
	}
	pp.Defaults()

	sortBy := c.Query("sort_by")
	sortOrder := c.Query("sort_order")

	// Create query
	query := queries.ListDocumentsQuery{
		TenantID:      tenantID,
		DocumentType:  documentType,
		Status:        status,
		DateFrom:      dateFrom,
		DateTo:        dateTo,
		RelatedEntity: relatedEntity,
		SearchQuery:   searchQuery,
		Limit:         pp.PageSize,
		Offset:        pp.Offset(),
		SortBy:        sortBy,
		SortOrder:     sortOrder,
	}

	// Execute query
	result, err := h.listDocumentsHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list documents", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Documents retrieved successfully",
		result.Documents, result.TotalCount, pp.Page, pp.PageSize)
}

// GetDocumentByNumber handles GET /api/v1/documents/by-number/:number
func (h *DocumentHandler) GetDocumentByNumber(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document number from path
	documentNumber := c.Param("number")

	// Create query
	query := queries.GetDocumentByNumberQuery{
		DocumentNumber: documentNumber,
		TenantID:       tenantID,
	}

	// Execute query
	document, err := h.getDocumentByNumberHandler.Handle(c.Request.Context(), query)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Document not found", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document retrieved successfully", document)
}

// GetDocumentPresignedURL handles GET /api/v1/documents/:id/presigned
func (h *DocumentHandler) GetDocumentPresignedURL(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Parse expiry from query (seconds) - default to 3600s
	expires := parseIntQueryParam(c.Query("expires"), 3600)

	// Build query
	q := queries.GetDocumentPresignedURLQuery{
		DocumentID: documentID,
		TenantID:   tenantID,
		ExpiresIn:  time.Duration(expires) * time.Second,
	}

	url, err := h.getPresignedURLHandler.Handle(c.Request.Context(), q)
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate presigned URL", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Pre-signed URL generated", map[string]string{"url": url})
}

// RegenerateDocument handles POST /api/v1/documents/:id/regenerate
func (h *DocumentHandler) RegenerateDocument(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Create command
	cmd := commands.RegenerateDocumentCommand{
		DocumentID: documentID,
		TenantID:   tenantID,
	}

	// Execute command
	result, err := h.regenerateDocumentHandler.Handle(c.Request.Context(), cmd)
	if err != nil {
		sendRenderError(c, "Failed to regenerate document", err)
		return
	}
	h.sendRenderResult(c, tenantID, result, http.StatusOK, "Document regenerated successfully")
}

// SendDocumentRequest represents the HTTP request for sending a document
type SendDocumentRequest struct {
	Recipient string `json:"recipient"`
}

// SendDocument handles POST /api/v1/documents/:id/send
func (h *DocumentHandler) SendDocument(c *gin.Context) {
	// Extract tenant ID and user ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Parse request
	var req SendDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Create command
	cmd := commands.SendDocumentCommand{
		DocumentID: documentID,
		TenantID:   tenantID,
		Recipient:  req.Recipient,
		SentBy:     userID,
	}

	// Execute command
	if err := h.sendDocumentHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to send document", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document sent successfully", nil)
}

// PayRequest represents a request to initiate payment for a document
type PayRequest struct {
	Provider      string `json:"provider" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
	ReturnURL     string `json:"return_url"`
	Amount        int64  `json:"amount" binding:"required"` // Amount in smallest currency unit (e.g., cents)
	Currency      string `json:"currency"`
	// Payer information - Email is required by Financial service
	PayerEmail string `json:"payer_email" binding:"required,email"`
	PayerPhone string `json:"payer_phone"`
}

// PayForDocument handles POST /api/v1/documents/:id/pay
// It calls the registered documents.paymentIntegrator and returns a provider
// redirect URL or payment reference.
func (h *DocumentHandler) PayForDocument(c *gin.Context) {
	// Check integrator
	if h.paymentIntegrator == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Payment integration not available", nil)
		return
	}

	// Extract tenant and user
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}
	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Parse document ID
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Parse request body
	var req PayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Default currency
	if req.Currency == "" {
		req.Currency = "USD"
	}

	// Require amount to be provided (documents currently carry totals but structure is not final)
	if req.Amount <= 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Amount is required and must be greater than zero", nil)
		return
	}

	res, err := h.paymentIntegrator.InitiatePaymentForDocument(c.Request.Context(), tenantID, userID, documentID, req.Amount, req.Currency, req.Provider, req.PaymentMethod, req.ReturnURL, req.PayerEmail, req.PayerPhone)
	log.Println("Payment integrator result:", res)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to initiate payment", err)
		return
	}

	// Return structured result to make frontend handling unambiguous
	// Include provider payment data when available (e.g., Stripe client_secret) so
	// frontends can complete non-redirect flows.
	respData := map[string]interface{}{
		"redirect_url":       res.RedirectURL,
		"external_reference": res.ExternalReference,
		"payment_id":         res.PaymentID,
	}
	if res.PaymentData != nil {
		respData["payment_data"] = res.PaymentData
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Payment initiated", respData)
}

// DownloadDocument handles GET /api/v1/documents/:id/download
// It redirects to a pre-signed URL for the document PDF
func (h *DocumentHandler) DownloadDocument(c *gin.Context) {
	// Extract tenant ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Build query for presigned URL (1 hour expiry)
	q := queries.GetDocumentPresignedURLQuery{
		DocumentID: documentID,
		TenantID:   tenantID,
		ExpiresIn:  time.Hour,
	}

	url, err := h.getPresignedURLHandler.Handle(c.Request.Context(), q)
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	if err != nil {
		h.logger.Error("Failed to generate presigned URL for download",
			sharedDomain.Field{Key: "error", Value: err.Error()},
			sharedDomain.Field{Key: "document_id", Value: documentIDStr},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate download URL", err)
		return
	}

	// Redirect to the presigned URL
	c.Redirect(http.StatusTemporaryRedirect, url)
}

// GetDocumentContent handles GET /api/v1/documents/:id/content — streams any
// generated document's PDF bytes INLINE (same-origin), as opposed to
// DownloadDocument's redirect-to-presigned-URL (which forces a browser
// download). This is the generic, document_id-keyed counterpart to the
// statement-id-keyed inline-preview endpoints (e.g.
// RenterStatementHandler.streamStatementDocument) — any module that has
// generated a document via DocumentGenerationService can let the FE preview
// it without a dedicated route. Tenant-scoped: GetDocumentPDF's own
// FindByID(documentID, tenantID) 404s a not-found or cross-tenant document,
// so no extra ownership check is needed here.
func (h *DocumentHandler) GetDocumentContent(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	if h.pdfReader == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Document preview is not available", nil)
		return
	}

	pdf, err := h.pdfReader.GetDocumentPDF(c.Request.Context(), documentID, tenantID)
	if presentation.SendDocumentRenderUnavailable(c, err) {
		return
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Document not found", err)
		return
	}

	c.Header("Content-Disposition", "inline; filename=\""+documentIDStr+".pdf\"")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

// VoidDocumentRequest represents the HTTP request for voiding a document
type VoidDocumentRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// VoidDocument handles POST /api/v1/documents/:id/void
func (h *DocumentHandler) VoidDocument(c *gin.Context) {
	// Extract tenant ID and user ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Parse request body
	var req VoidDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Create command
	cmd := commands.VoidDocumentCommand{
		DocumentID: documentID,
		TenantID:   tenantID,
		VoidedBy:   userID,
		Reason:     req.Reason,
	}

	// Execute command
	if err := h.voidDocumentHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to void document", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document voided successfully", nil)
}

// ArchiveDocument handles POST /api/v1/documents/:id/archive
func (h *DocumentHandler) ArchiveDocument(c *gin.Context) {
	// Extract tenant ID and user ID
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	userID, err := extractUserID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	// Extract document ID from path
	documentIDStr := c.Param("id")
	documentID, err := sharedDomain.ParseID(documentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid document ID", err)
		return
	}

	// Create command
	cmd := commands.ArchiveDocumentCommand{
		DocumentID: documentID,
		TenantID:   tenantID,
		ArchivedBy: userID,
	}

	// Execute command
	if err := h.archiveDocumentHandler.Handle(c.Request.Context(), cmd); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to archive document", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document archived successfully", nil)
}
