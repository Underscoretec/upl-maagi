// Package http implements the read-only HTTP surface for the shared
// statements seam (internal/shared/statements): one party-agnostic listing +
// get-by-id endpoint over every registered per-party Source (currently just
// the owner statement source — see
// docs/proposals/agency/renter-statements-and-document-culture.md §6).
package http

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/statements"
)

// Handler exposes the shared Reader over HTTP.
type Handler struct {
	reader *statements.Reader
}

// NewHandler builds the statements HTTP handler.
func NewHandler(reader *statements.Reader) *Handler {
	return &Handler{reader: reader}
}

// ListStatements handles GET /api/v1/statements.
//
// Query params: party_type (optional), party_id (optional), search
// (optional — case-insensitive substring over party name/code), limit,
// offset.
func (h *Handler) ListStatements(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND", "Tenant not found", err)
		return
	}

	filter := statements.Filter{
		Search: strings.TrimSpace(c.Query("search")),
		Limit:  parseIntQueryParam(c.Query("limit"), 20),
		Offset: parseIntQueryParam(c.Query("offset"), 0),
	}

	if raw := c.Query("party_type"); raw != "" {
		pt := statements.PartyType(raw)
		if !pt.IsValid() {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PARTY_TYPE", "Invalid party_type", nil)
			return
		}
		filter.PartyType = &pt
	}

	if raw := c.Query("party_id"); raw != "" {
		partyID, err := sharedDomain.ParseID(raw)
		if err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PARTY_ID", "Invalid party_id", err)
			return
		}
		filter.PartyID = &partyID
	}

	page, err := h.reader.List(c.Request.Context(), tenantID, filter)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "STATEMENTS_LIST_FAILED", "Failed to list statements", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statements retrieved successfully", page)
}

// GetStatement handles GET /api/v1/statements/:party_type/:id.
func (h *Handler) GetStatement(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "TENANT_NOT_FOUND", "Tenant not found", err)
		return
	}

	partyType := statements.PartyType(c.Param("party_type"))
	if !partyType.IsValid() {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_PARTY_TYPE", "Invalid party_type", nil)
		return
	}

	statementID, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "INVALID_STATEMENT_ID", "Invalid statement id", err)
		return
	}

	statement, err := h.reader.Get(c.Request.Context(), tenantID, partyType, statementID)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "STATEMENT_GET_FAILED", "Failed to get statement", err)
		return
	}
	if statement == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "STATEMENT_NOT_FOUND", "Statement not found", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Statement retrieved successfully", statement)
}

// parseIntQueryParam parses an integer query parameter with a default value.
// Mirrors internal/modules/tasks/interfaces/http/helpers.go.
func parseIntQueryParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return defaultValue
	}
	return parsed
}
