package handlers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/application/services"
	"maagi/internal/modules/financial/domain"
	"maagi/internal/modules/financial/presentation/dto"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// payment_receipt_handler.go — renter-safe receipt download for a completed
// payment (mirrors payment_renter_handler.go's ownership pattern exactly):
//
//	GET /api/v1/renters/me/payments/:id/receipt          (metadata + download_url)
//	GET /api/v1/renters/me/payments/:id/receipt/download (raw PDF bytes)
//
// Ownership is enforced the SAME way as GetMyPayment: the linked invoice's
// billing party (ClientID) must be the caller's resolved renter profile id, or,
// for a lease-level payment with no invoice, the renter id stamped on the
// payment at initiation. The receipt itself carries no owner field to
// trust — it is always resolved FROM the already-ownership-checked payment.

// ReceiptPDFResolver generates a NEW receipt PDF for a lease-linked payment
// (from its invoice, or from the payment itself when it has none), returning the generated document's id. Satisfied structurally by a
// bootstrap adapter over the documents module's DocumentGenerationService (see
// cmd/api/bootstrap/modules/financial_receipt_adapters.go), which ALSO
// implements StatementDocumentURLResolver's two methods — a single adapter
// value satisfies this combined interface.
type ReceiptPDFResolver interface {
	// GenerateReceiptDocument renders a fresh receipt PDF. Callers must call
	// this at most once per receipt (see ensureReceiptDocument) — the documents
	// module does not dedup receipt generation by related entity the way it
	// does for other document types.
	// sourceID is the payment's invoice id, or the payment id for a lease-level
	// payment with no invoice.
	GenerateReceiptDocument(ctx context.Context, tenantID, leaseID, sourceID sharedDomain.ID) (sharedDomain.ID, error)
	GetDocumentPDFURL(ctx context.Context, documentID, tenantID sharedDomain.ID, expiresIn time.Duration) (string, error)
	GetDocumentPDF(ctx context.Context, documentID, tenantID sharedDomain.ID) ([]byte, error)
}

// SetReceiptSupport wires the receipt repository + lazy PDF generator behind
// GET /renters/me/payments/:id/receipt(/download). Optional/nil-safe: a nil
// dependency disables only the receipt endpoints (503), never the rest of
// PaymentHandler.
func (h *PaymentHandler) SetReceiptSupport(repo domain.ReceiptRepository, pdf ReceiptPDFResolver) {
	h.receiptRepo = repo
	h.receiptPDFGenerator = pdf
}

// loadMyReceiptForPayment resolves the caller's renter id, loads the payment,
// verifies ownership (same rule as GetMyPayment), and loads the payment's
// receipt. Writes the error response and returns ok=false on any failure,
// INCLUDING "receipt not generated yet" (a genuinely completed payment whose
// durable payment.completed handler hasn't run yet — transient, retryable by
// the client) and "payment not completed" (no receipt is ever issued for a
// pending/failed payment).
func (h *PaymentHandler) loadMyReceiptForPayment(c *gin.Context) (receipt *domain.Receipt, tenantID sharedDomain.ID, ok bool) {
	renterID, _, tenantID, ok := h.resolveMyRenterID(c)
	if !ok {
		return nil, sharedDomain.ID{}, false
	}
	if h.invoiceReader == nil || h.receiptRepo == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Payment receipts are not available", nil)
		return nil, sharedDomain.ID{}, false
	}

	paymentID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid payment ID", err)
		return nil, sharedDomain.ID{}, false
	}

	payment, err := h.paymentService.GetPayment(c.Request.Context(), paymentID, tenantID)
	if err != nil || payment == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", nil)
		return nil, sharedDomain.ID{}, false
	}
	// Own-scope: identical rule to GetMyPayment — the linked invoice's billing
	// party, or for a lease-level payment (no invoice) the renter stamped on it.
	if payment.InvoiceID != nil {
		invoice, ierr := h.invoiceReader.GetInvoice(c.Request.Context(), *payment.InvoiceID, tenantID)
		if ierr != nil || !ownsInvoice(invoice, renterID) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", nil)
			return nil, sharedDomain.ID{}, false
		}
	} else if mid, mok := renterIDFromPaymentMetadata(payment); !mok || mid != renterID {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Payment not found", nil)
		return nil, sharedDomain.ID{}, false
	}

	if payment.Status != domain.PaymentStatusCompleted {
		presentation.SendErrorResponse(c, http.StatusConflict, "This payment has no receipt: it is not yet completed", nil)
		return nil, sharedDomain.ID{}, false
	}

	receipt, err = h.receiptRepo.FindByPaymentID(c.Request.Context(), payment.ID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load receipt", err)
		return nil, sharedDomain.ID{}, false
	}
	if receipt == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Receipt has not been generated yet; try again shortly", nil)
		return nil, sharedDomain.ID{}, false
	}
	return receipt, tenantID, true
}

// ensureReceiptDocument idempotently generates the receipt's PDF the FIRST time
// it is needed and caches the resulting document id on the receipt row, so a
// second request (metadata, then download) reuses it instead of rendering a
// second document — DocumentGenerationService itself does not dedup receipt
// generation (see ReceiptPDFResolver). Returns an error when the receipt has no
// lease (a "basic" receipt — see ReceiptIssuer) since the lease-receipt
// assembler cannot render one without a lease. A lease-level payment (no
// invoice) renders from the payment itself.
func (h *PaymentHandler) ensureReceiptDocument(ctx context.Context, tenantID sharedDomain.ID, receipt *domain.Receipt) (sharedDomain.ID, error) {
	var renderer services.ReceiptDocumentRenderer
	if h.receiptPDFGenerator != nil {
		renderer = h.receiptPDFGenerator
	}
	return services.EnsureReceiptDocument(ctx, renderer, h.receiptRepo, tenantID, receipt)
}

// GetMyPaymentReceipt handles GET /api/v1/renters/me/payments/:id/receipt
//
// Returns the receipt's metadata plus a time-limited download_url — the PDF is
// generated on demand (idempotently cached) the first time it's requested.
//
// @Summary Get my payment receipt (renter portal)
// @Tags Payments
// @Produce json
// @Param id path string true "Payment ID"
// @Success 200 {object} presentation.SuccessResponse{data=dto.PaymentReceiptResponse}
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/payments/{id}/receipt [get]
func (h *PaymentHandler) GetMyPaymentReceipt(c *gin.Context) {
	receipt, tenantID, ok := h.loadMyReceiptForPayment(c)
	if !ok {
		return
	}

	resp := dto.ToPaymentReceiptResponse(receipt)

	if docID, err := h.ensureReceiptDocument(c.Request.Context(), tenantID, receipt); err == nil && h.receiptPDFGenerator != nil {
		url, urlErr := h.receiptPDFGenerator.GetDocumentPDFURL(c.Request.Context(), docID, tenantID, time.Hour)
		switch {
		case urlErr == nil:
			resp.DownloadURL = url
		case errors.Is(urlErr, documentrender.ErrRenderPending):
			resp.PDFStatus = dto.PDFStatusRendering
		}
	}
	// A document-generation failure (e.g. no lease context) is NOT fatal here —
	// the receipt metadata is still valid proof a payment settled; only the PDF
	// is unavailable, and download_url is simply left empty.

	presentation.SendSuccessResponse(c, http.StatusOK, "Receipt retrieved successfully", resp)
}

// DownloadMyPaymentReceipt handles
// GET /api/v1/renters/me/payments/:id/receipt/download (renter portal).
// Streams the receipt's PDF bytes as an attachment so the frontend's blob-based
// download flow (paymentApi.downloadReceipt) can save it directly.
//
// @Summary Download my payment receipt (renter portal)
// @Tags Payments
// @Produce application/pdf
// @Param id path string true "Payment ID"
// @Success 200 {file} binary "PDF"
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/me/payments/{id}/receipt/download [get]
func (h *PaymentHandler) DownloadMyPaymentReceipt(c *gin.Context) {
	receipt, tenantID, ok := h.loadMyReceiptForPayment(c)
	if !ok {
		return
	}
	if h.receiptPDFGenerator == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Receipt download is not available", nil)
		return
	}

	docID, err := h.ensureReceiptDocument(c.Request.Context(), tenantID, receipt)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No document is available for this receipt", err)
		return
	}
	pdf, err := h.receiptPDFGenerator.GetDocumentPDF(c.Request.Context(), docID, tenantID)
	if err != nil {
		sendStatementPDFError(c, "Failed to load receipt document", err)
		return
	}

	filename := receipt.ReceiptNumber
	if filename == "" {
		filename = "receipt"
	}
	c.Header("Content-Disposition", "attachment; filename=\""+filename+".pdf\"")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", pdf)
}
