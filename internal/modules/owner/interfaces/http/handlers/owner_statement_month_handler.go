package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	ownerServices "maagi/internal/modules/owner/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// monthRequest is the body of the month-wide statement actions.
type monthRequest struct {
	Period   string   `json:"period" binding:"required"` // YYYY-MM
	OwnerIDs []string `json:"owner_ids"`                 // generate: only these owners (all when empty)
}

// parseOwnerIDs reads owner ids, skipping blanks; a malformed id is an error.
func parseOwnerIDs(raw []string) ([]sharedDomain.ID, error) {
	out := make([]sharedDomain.ID, 0, len(raw))
	for _, r := range raw {
		if strings.TrimSpace(r) == "" {
			continue
		}
		id, err := sharedDomain.ParseID(strings.TrimSpace(r))
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}

func sendMonthError(c *gin.Context, err error, what string) {
	switch {
	case errors.Is(err, ownerServices.ErrStatementMonthInvalid):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_STATEMENT_MONTH", err.Error(), nil)
	case errors.Is(err, ownerServices.ErrStatementDeliveryUnavailable):
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "STATEMENT_DELIVERY_UNAVAILABLE", err.Error(), nil)
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, what, err)
	}
}

// ListStatementMonth handles GET /owners/statements?period=YYYY-MM: every
// active owner with the state of their statement for the month.
func (h *OwnerFinancialHandler) ListStatementMonth(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	overview, err := h.statementService.StatementMonth(c.Request.Context(), tenantID, c.Query("period"))
	if err != nil {
		sendMonthError(c, err, "Failed to list the month's statements")
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Owner statements for the month", overview)
}

// GenerateStatementMonth handles POST /owners/statements {period}: generates
// the month's statement for every active owner without one, then applies the
// review rules. Returns how many were generated, ready, held and skipped.
func (h *OwnerFinancialHandler) GenerateStatementMonth(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	var req monthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_STATEMENT_MONTH", "period is required as YYYY-MM", nil)
		return
	}
	ownerIDs, err := parseOwnerIDs(req.OwnerIDs)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "owner_ids must be owner ids", nil)
		return
	}
	run, err := h.statementService.GenerateMonthStatements(c.Request.Context(), tenantID, req.Period, userID, ownerIDs)
	if err != nil {
		sendMonthError(c, err, "Failed to generate the month's statements")
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statements generated", run)
}

// SendStatementMonth handles POST /owners/statements/deliveries {period}:
// emails every ready (finalized) statement of the month.
func (h *OwnerFinancialHandler) SendStatementMonth(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	var req monthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_STATEMENT_MONTH", "period is required as YYYY-MM", nil)
		return
	}
	run, err := h.statementService.SendReadyStatements(c.Request.Context(), tenantID, req.Period, userID)
	if err != nil {
		sendMonthError(c, err, "Failed to send the month's statements")
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Ready statements sent", run)
}

// EstimateStatementMonth handles GET /owners/statements/estimates?period=YYYY-MM&owner_id=…:
// for each owner given (up to 100), the rent collected and net due their
// statement for the month would show, computed now (nothing saved).
func (h *OwnerFinancialHandler) EstimateStatementMonth(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	ownerIDs, err := parseOwnerIDs(c.QueryArray("owner_id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_OWNER_ID", "owner_id must be owner ids", nil)
		return
	}
	estimates, err := h.statementService.EstimateMonth(c.Request.Context(), tenantID, c.Query("period"), ownerIDs)
	if err != nil {
		sendMonthError(c, err, "Failed to compute the month's figures")
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Statement estimates", gin.H{"estimates": estimates})
}
