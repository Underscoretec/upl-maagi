package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/documentrender"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/presentation/middleware"
)

// DocumentHandler handles document generation requests
type DocumentHandler struct {
	documentService *services.DocumentService
	logger          domain.Logger
}

// NewDocumentHandler creates a new document handler
func NewDocumentHandler(documentService *services.DocumentService, logger domain.Logger) *DocumentHandler {
	return &DocumentHandler{
		documentService: documentService,
		logger:          logger,
	}
}

// RegisterRoutes registers document routes
func (h *DocumentHandler) RegisterRoutes(router *gin.RouterGroup) {
	documents := router.Group("/documents")
	{
		// Lease documents
		documents.POST("/lease-agreement/:leaseId", middleware.RequirePermission("rental.document.generate"), h.GenerateLeaseAgreement)
		documents.POST("/rent-receipt/:paymentId", middleware.RequirePermission("rental.document.generate"), h.GenerateRentReceipt)
		documents.POST("/termination-notice/:leaseId", middleware.RequirePermission("rental.document.generate"), h.GenerateTerminationNotice)
		documents.POST("/renewal-offer/:leaseId", middleware.RequirePermission("rental.document.generate"), h.GenerateRenewalOffer)
		
		// Bulk document generation
		documents.POST("/bulk/rent-receipts", middleware.RequirePermission("rental.document.generate"), h.GenerateBulkRentReceipts)
		documents.POST("/bulk/lease-renewals", middleware.RequirePermission("rental.document.generate"), h.GenerateBulkRenewalOffers)
	}
}

// GenerateLeaseAgreement generates a lease agreement PDF
// @Summary Generate lease agreement
// @Description Generate a PDF lease agreement for a specific lease
// @Tags Documents
// @Accept json
// @Produce json
// @Param leaseId path string true "Lease ID"
// @Success 200 {object} DocumentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security Bearer
// @Router /api/v1/rental/documents/lease-agreement/{leaseId} [post]
func (h *DocumentHandler) GenerateLeaseAgreement(c *gin.Context) {
	leaseIDStr := c.Param("leaseId")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", nil)
		return
	}

	// Generate lease agreement
	response, err := h.documentService.GenerateLeaseAgreement(c.Request.Context(), leaseID, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to generate lease agreement",
			domain.Field{Key: "lease_id", Value: leaseID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate document", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease agreement generated successfully", response)
}

// GenerateRentReceipt generates a rent payment receipt
// @Summary Generate rent receipt
// @Description Generate a PDF receipt for a rent payment
// @Tags Documents
// @Accept json
// @Produce json
// @Param paymentId path string true "Payment ID"
// @Success 200 {object} DocumentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security Bearer
// @Router /api/v1/rental/documents/rent-receipt/{paymentId} [post]
func (h *DocumentHandler) GenerateRentReceipt(c *gin.Context) {
	paymentIDStr := c.Param("paymentId")
	paymentID, err := domain.ParseID(paymentIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return
	}

	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", nil)
		return
	}

	// Generate rent receipt
	response, err := h.documentService.GenerateRentReceipt(c.Request.Context(), paymentID, tenantID.(domain.ID))
	if err != nil {
		h.logger.Error("Failed to generate rent receipt",
			domain.Field{Key: "payment_id", Value: paymentID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate receipt", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Rent receipt generated successfully", response)
}

// GenerateTerminationNotice generates a lease termination notice
// @Summary Generate termination notice
// @Description Generate a PDF termination notice for a lease
// @Tags Documents
// @Accept json
// @Produce json
// @Param leaseId path string true "Lease ID"
// @Param request body TerminationNoticeRequest true "Termination details"
// @Success 200 {object} DocumentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security Bearer
// @Router /api/v1/rental/documents/termination-notice/{leaseId} [post]
func (h *DocumentHandler) GenerateTerminationNotice(c *gin.Context) {
	leaseIDStr := c.Param("leaseId")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}
	
	var req TerminationNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", nil)
		return
	}

	// Generate termination notice
	response, err := h.documentService.GenerateTerminationNotice(
		c.Request.Context(),
		leaseID,
		tenantID.(domain.ID),
		req.Reason,
		req.TerminationDate,
	)
	if err != nil {
		h.logger.Error("Failed to generate termination notice",
			domain.Field{Key: "lease_id", Value: leaseID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate notice", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Termination notice generated successfully", response)
}

// GenerateRenewalOffer generates a lease renewal offer
// @Summary Generate renewal offer
// @Description Generate a PDF renewal offer for an expiring lease
// @Tags Documents
// @Accept json
// @Produce json
// @Param leaseId path string true "Lease ID"
// @Param request body RenewalOfferRequest true "Renewal terms"
// @Success 200 {object} DocumentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security Bearer
// @Router /api/v1/rental/documents/renewal-offer/{leaseId} [post]
func (h *DocumentHandler) GenerateRenewalOffer(c *gin.Context) {
	leaseIDStr := c.Param("leaseId")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req RenewalOfferRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", nil)
		return
	}

	// Generate renewal offer
	response, err := h.documentService.GenerateRenewalOffer(
		c.Request.Context(),
		leaseID,
		tenantID.(domain.ID),
		req.NewTerms,
		req.NewEndDate,
	)
	if err != nil {
		h.logger.Error("Failed to generate renewal offer",
			domain.Field{Key: "lease_id", Value: leaseID},
			domain.Field{Key: "error", Value: err.Error()},
		)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to generate offer", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Renewal offer generated successfully", response)
}

// GenerateBulkRentReceipts generates multiple rent receipts
// @Summary Generate bulk rent receipts
// @Description Generate PDF receipts for multiple rent payments
// @Tags Documents
// @Accept json
// @Produce json
// @Param request body BulkReceiptRequest true "Payment IDs"
// @Success 200 {object} BulkDocumentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security Bearer
// @Router /api/v1/rental/documents/bulk/rent-receipts [post]
func (h *DocumentHandler) GenerateBulkRentReceipts(c *gin.Context) {
	var req BulkReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", nil)
		return
	}
	
	// Many renders in one request: keep the slot reserved for on-screen requests free.
	ctx := documentrender.WithBulkRender(c.Request.Context())
	responses := make([]*services.DocumentResponse, 0, len(req.PaymentIDs))
	errors := make([]string, 0)
	
	for _, paymentIDStr := range req.PaymentIDs {
		paymentID, err := domain.ParseID(paymentIDStr)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Invalid payment ID: %s", paymentIDStr))
			continue
		}
		
		response, err := h.documentService.GenerateRentReceipt(ctx, paymentID, tenantID.(domain.ID))
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to generate receipt for payment %s: %v", paymentIDStr, err))
			continue
		}
		
		responses = append(responses, response)
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Bulk rent receipts generated", BulkDocumentResponse{
		Documents: responses,
		Errors:    errors,
		Total:     len(req.PaymentIDs),
		Success:   len(responses),
		Failed:    len(errors),
	})
}

// GenerateBulkRenewalOffers generates renewal offers for multiple leases
// @Summary Generate bulk renewal offers
// @Description Generate PDF renewal offers for multiple expiring leases
// @Tags Documents
// @Accept json
// @Produce json
// @Param request body BulkRenewalRequest true "Lease IDs and terms"
// @Success 200 {object} BulkDocumentResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security Bearer
// @Router /api/v1/rental/documents/bulk/lease-renewals [post]
func (h *DocumentHandler) GenerateBulkRenewalOffers(c *gin.Context) {
	var req BulkRenewalRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", nil)
		return
	}
	
	// Many renders in one request: keep the slot reserved for on-screen requests free.
	ctx := documentrender.WithBulkRender(c.Request.Context())
	responses := make([]*services.DocumentResponse, 0, len(req.Renewals))
	errors := make([]string, 0)
	
	for _, renewal := range req.Renewals {
		leaseID, err := domain.ParseID(renewal.LeaseID)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Invalid lease ID: %s", renewal.LeaseID))
			continue
		}
		
		response, err := h.documentService.GenerateRenewalOffer(
			ctx,
			leaseID,
			tenantID.(domain.ID),
			renewal.NewTerms,
			renewal.NewEndDate,
		)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to generate renewal for lease %s: %v", renewal.LeaseID, err))
			continue
		}
		
		responses = append(responses, response)
	}
	
	presentation.SendSuccessResponse(c, http.StatusOK, "Bulk renewal offers generated", BulkDocumentResponse{
		Documents: responses,
		Errors:    errors,
		Total:     len(req.Renewals),
		Success:   len(responses),
		Failed:    len(errors),
	})
}

// Request/Response types

type TerminationNoticeRequest struct {
	Reason          string    `json:"reason" binding:"required"`
	TerminationDate time.Time `json:"termination_date" binding:"required"`
}

type RenewalOfferRequest struct {
	NewTerms   *rentalDomain.LeaseTerms `json:"new_terms"`
	NewEndDate time.Time                `json:"new_end_date" binding:"required"`
}

type BulkReceiptRequest struct {
	PaymentIDs []string `json:"payment_ids" binding:"required,min=1"`
}

type BulkRenewalRequest struct {
	Renewals []RenewalItem `json:"renewals" binding:"required,min=1"`
}

type RenewalItem struct {
	LeaseID    string                   `json:"lease_id" binding:"required"`
	NewTerms   *rentalDomain.LeaseTerms `json:"new_terms"`
	NewEndDate time.Time                `json:"new_end_date" binding:"required"`
}

type BulkDocumentResponse struct {
	Documents []*services.DocumentResponse `json:"documents"`
	Errors    []string                      `json:"errors,omitempty"`
	Total     int                           `json:"total"`
	Success   int                           `json:"success"`
	Failed    int                           `json:"failed"`
}

type DocumentResponse struct {
	DocumentID   string    `json:"document_id"`
	DocumentType string    `json:"document_type"`
	FileName     string    `json:"file_name"`
	URL          string    `json:"url"`
	Size         int       `json:"size"`
	ContentType  string    `json:"content_type"`
	GeneratedAt  time.Time `json:"generated_at"`
}