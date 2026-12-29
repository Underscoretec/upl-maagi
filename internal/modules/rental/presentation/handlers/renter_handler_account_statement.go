package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/rental/application/services"
	rentalDocumentGen "maagi/internal/modules/rental/infrastructure/adapters/documentgen"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// statementDateLayout is the accepted ?from=/?to= query format (ISO date, no
// time component — the ledger ranges on calendar days).
const statementDateLayout = "2006-01-02"

// GetRenterAccountStatement handles GET /api/v1/renters/:id/account-statement
// — the agency-side computed Renter Account Statement (build-order step 2).
// Optional query params: ?lease_id=, ?from=YYYY-MM-DD, ?to=YYYY-MM-DD.
func (h *RenterProfileHandler) GetRenterAccountStatement(c *gin.Context) {
	if h.statementService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Account statement service is not available", nil)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	renterID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	leaseID, from, to, err := parseStatementQuery(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", err)
		return
	}

	view, err := h.statementService.GetStatement(services.WithLocale(c.Request.Context(), c.GetHeader("Accept-Language")), tenantID, renterID, leaseID, from, to)
	if err != nil {
		if errors.Is(err, services.ErrRenterHasNoActiveLease) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "renter_has_no_active_lease", "The renter has no active lease", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to compute account statement", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Account statement computed successfully", view)
}

// PreviewRenterAccountStatement handles
// GET /api/v1/renters/:id/account-statement/preview — an HTML preview of the
// Renter Account Statement rendered WITHOUT persisting a Document/PDF or
// assigning a sequence number (same no-persist contract as
// InvoiceHandler.PreviewInvoice). Guarded by the same permission as the
// computed-statement endpoint (agency_financials:view). Optional query
// params: ?lease_id=, ?from=YYYY-MM-DD, ?to=YYYY-MM-DD.
func (h *RenterProfileHandler) PreviewRenterAccountStatement(c *gin.Context) {
	if h.documentService == nil {
		presentation.SendErrorResponse(c, http.StatusServiceUnavailable, "Document generation service is not available", nil)
		return
	}

	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	renterID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	data, err := buildAccountStatementPreviewData(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid query parameters", err)
		return
	}

	html, err := renderAccountStatementPreviewHTML(c, h.documentService, tenantID, renterID, userID, data)
	if err != nil {
		if errors.Is(err, services.ErrRenterHasNoActiveLease) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "renter_has_no_active_lease", "The renter has no active lease", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to render account statement preview", err)
		return
	}

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
}

// buildAccountStatementPreviewData validates the ?lease_id=/?from=/?to= query
// params via parseStatementQuery (the same parsing the computed-statement
// endpoints use) and re-emits them as the raw string keys the
// RenterAccountStatementAssembler's options map expects — "lease_id"/"from"/
// "to" (see renter_account_statement_assembler.go) — so the assembler parses
// them itself rather than this handler pre-adjusting (e.g. end-of-day) dates
// that would then be re-adjusted.
func buildAccountStatementPreviewData(c *gin.Context) (map[string]interface{}, error) {
	if _, _, _, err := parseStatementQuery(c); err != nil {
		return nil, err
	}
	data := make(map[string]interface{})
	if v := c.Query("lease_id"); v != "" {
		data["lease_id"] = v
	}
	if v := c.Query("from"); v != "" {
		data["from"] = v
	}
	if v := c.Query("to"); v != "" {
		data["to"] = v
	}
	return data, nil
}

// renderAccountStatementPreviewHTML builds the GenerateDocumentRequest (via
// the rental module's documentgen adapter, so this presentation-layer file
// never imports documents/domain directly — see
// internal/architecture/cross_module_coupling_test.go) and renders the
// Renter Account Statement via PreviewDocumentHTML — no persist, no PDF, no
// sequence number. Shared by the agency and renter-portal preview handlers.
func renderAccountStatementPreviewHTML(
	c *gin.Context,
	documentService *documentsServices.DocumentGenerationService,
	tenantID, renterID, userID domain.ID,
	data map[string]interface{},
) (string, error) {
	req := rentalDocumentGen.BuildAccountStatementPreviewRequest(tenantID, renterID, userID, data)
	return documentService.PreviewDocumentHTML(c.Request.Context(), req)
}

// parseStatementQuery parses the ?lease_id=/?from=/?to= query params shared by
// the agency and renter-portal account-statement endpoints.
func parseStatementQuery(c *gin.Context) (leaseID *domain.ID, from, to *time.Time, err error) {
	if v := c.Query("lease_id"); v != "" {
		id, parseErr := domain.ParseID(v)
		if parseErr != nil {
			return nil, nil, nil, parseErr
		}
		leaseID = &id
	}
	if v := c.Query("from"); v != "" {
		t, parseErr := time.Parse(statementDateLayout, v)
		if parseErr != nil {
			return nil, nil, nil, parseErr
		}
		from = &t
	}
	if v := c.Query("to"); v != "" {
		t, parseErr := time.Parse(statementDateLayout, v)
		if parseErr != nil {
			return nil, nil, nil, parseErr
		}
		// End-of-day so a same-day range includes that day's movements.
		t = t.Add(24*time.Hour - time.Nanosecond)
		to = &t
	}
	return leaseID, from, to, nil
}
