package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// previewRequest reads the owner and the period (?start=YYYY-MM-DD&end=YYYY-MM-DD)
// of a statement preview. On a bad request it has already answered.
func previewRequest(c *gin.Context) (tenantID, ownerID sharedDomain.ID, period ownerServices.PreviewPeriod, ok bool) {
	ownerID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "Invalid owner ID", nil)
		return
	}
	tenantID, err = getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	start, err1 := time.Parse("2006-01-02", c.Query("start"))
	end, err2 := time.Parse("2006-01-02", c.Query("end"))
	if err1 != nil || err2 != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PREVIEW_PERIOD",
			"start and end are required as YYYY-MM-DD", nil)
		return
	}
	return tenantID, ownerID, ownerServices.PreviewPeriod{Start: start, End: end}, true
}

// sendPreviewError maps a preview failure to its response.
func sendPreviewError(c *gin.Context, err error) {
	var notFound *sharedDomain.NotFoundError
	switch {
	case errors.Is(err, ownerServices.ErrPreviewPeriodInvalid):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PREVIEW_PERIOD", err.Error(), nil)
	case errors.As(err, &notFound):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "OWNER_NOT_FOUND", "Owner not found", nil)
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to preview the statement", err)
	}
}

// PreviewStatement handles GET /owners/:id/statements/preview?start=&end=:
// what the owner's statement for the period would say, computed now from the
// ledger. Nothing is saved.
func (h *OwnerFinancialHandler) PreviewStatement(c *gin.Context) {
	tenantID, ownerID, period, ok := previewRequest(c)
	if !ok {
		return
	}
	preview, err := h.statementService.PreviewStatement(c.Request.Context(), tenantID, ownerID, period)
	if err != nil {
		sendPreviewError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statement preview", preview)
}

// PreviewStatementPDF handles GET /owners/:id/statements/preview/pdf?start=&end=&lang=:
// the preview as a PDF marked PREVIEW on every page, with no number. Nothing
// is saved or stored.
func (h *OwnerFinancialHandler) PreviewStatementPDF(c *gin.Context) {
	tenantID, ownerID, period, ok := previewRequest(c)
	if !ok {
		return
	}
	pdf, err := h.statementService.PreviewStatementPDF(c.Request.Context(), tenantID, ownerID, period, c.Query("lang"))
	if err != nil {
		sendPreviewError(c, err)
		return
	}
	filename := fmt.Sprintf("statement-preview-%s-%s.pdf", period.Start.Format("2006-01-02"), period.End.Format("2006-01-02"))
	c.Header("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "application/pdf", pdf)
}

// PreviewStatementHTML handles GET /owners/:id/statements/preview/html?start=&end=&lang=:
// the statement template for the period as HTML (marked PREVIEW), for the
// on-screen preview. Nothing is saved.
func (h *OwnerFinancialHandler) PreviewStatementHTML(c *gin.Context) {
	tenantID, ownerID, period, ok := previewRequest(c)
	if !ok {
		return
	}
	html, err := h.statementService.PreviewStatementHTML(c.Request.Context(), tenantID, ownerID, period, c.Query("lang"))
	if err != nil {
		sendPreviewError(c, err)
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// sendPreviewEmailRequest is the body of POST /owners/:id/statements/preview/emails.
type sendPreviewEmailRequest struct {
	Start string `json:"start" binding:"required"` // YYYY-MM-DD
	End   string `json:"end" binding:"required"`   // YYYY-MM-DD, inclusive
	Lang  string `json:"lang"`                     // fr (default) or en
}

// SendStatementPreview handles POST /owners/:id/statements/preview/emails:
// emails the preview PDF (marked PREVIEW, no number) for the period to the
// owner. Nothing is saved.
func (h *OwnerFinancialHandler) SendStatementPreview(c *gin.Context) {
	ownerID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "Invalid owner ID", nil)
		return
	}
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	var req sendPreviewEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PREVIEW_PERIOD", "start and end are required as YYYY-MM-DD", nil)
		return
	}
	start, err1 := time.Parse("2006-01-02", req.Start)
	end, err2 := time.Parse("2006-01-02", req.End)
	if err1 != nil || err2 != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PREVIEW_PERIOD", "start and end are required as YYYY-MM-DD", nil)
		return
	}
	status, err := h.statementService.SendStatementPreview(c.Request.Context(), tenantID, ownerID,
		ownerServices.PreviewPeriod{Start: start, End: end}, req.Lang)
	if err != nil {
		var domainErr *sharedDomain.DomainError
		if errors.As(err, &domainErr) && !errors.Is(err, ownerServices.ErrPreviewPeriodInvalid) {
			presentation.SendErrorResponseWithCode(c, http.StatusUnprocessableEntity, string(domainErr.Type), domainErr.Message, nil)
			return
		}
		sendPreviewError(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statement preview emailed", gin.H{"delivery_status": status})
}
