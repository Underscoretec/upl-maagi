package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/presentation"
)

// BankCatalogHandler handles HTTP requests for the global bank catalog.
// The catalog has no tenant_id and no RLS; all authenticated users may query it.
type BankCatalogHandler struct {
	repo domain.BankCatalogRepository
}

// NewBankCatalogHandler creates a new BankCatalogHandler.
func NewBankCatalogHandler(repo domain.BankCatalogRepository) *BankCatalogHandler {
	return &BankCatalogHandler{repo: repo}
}

// ListBanks returns all active banks for a given country.
// @Summary      List banks by country
// @Description  Returns all active banks in the global catalog for the specified country code.
//
//	Tenant context is validated for authentication but does not scope the query
//	because the bank catalog is a global reference table.
//
// @Tags         Banks
// @Produce      json
// @Param        country  query  string  false  "ISO 3166-1 alpha-2 country code (e.g. CI, SN, GH). Defaults to 'CI' when omitted."
// @Success      200  {object}  presentation.SuccessResponse{data=[]domain.BankCatalogEntry}
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/banks [get]
func (h *BankCatalogHandler) ListBanks(c *gin.Context) {
	// Validate tenant context (required for auth; not used to scope the query).
	_, _, ok := contextIDs(c)
	if !ok {
		return
	}

	country := strings.ToUpper(strings.TrimSpace(c.DefaultQuery("country", "CI")))

	banks, err := h.repo.ListByCountry(c.Request.Context(), country)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve banks", err)
		return
	}

	total := int64(len(banks))
	presentation.SendPaginatedResponse(c, "Banks retrieved successfully", banks, total, 1, int(total))
}

// SearchBanks performs a case-insensitive partial-match search across short_name
// and full_name in the bank catalog.
// @Summary      Search banks
// @Description  Searches active banks in the global catalog by name (case-insensitive partial match).
//
//	Optionally filtered to a specific country.
//
// @Tags         Banks
// @Produce      json
// @Param        q        query  string  true   "Search term (partial match on short_name or full_name)"
// @Param        country  query  string  false  "ISO 3166-1 alpha-2 country code filter (e.g. CI)"
// @Success      200  {object}  presentation.SuccessResponse{data=[]domain.BankCatalogEntry}
// @Failure      400  {object}  presentation.APIErrorResponse
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/banks/search [get]
func (h *BankCatalogHandler) SearchBanks(c *gin.Context) {
	// Validate tenant context (required for auth; not used to scope the query).
	_, _, ok := contextIDs(c)
	if !ok {
		return
	}

	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Query parameter 'q' is required", nil)
		return
	}

	country := strings.ToUpper(strings.TrimSpace(c.Query("country")))

	banks, err := h.repo.Search(c.Request.Context(), query, country)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search banks", err)
		return
	}

	total := int64(len(banks))
	presentation.SendPaginatedResponse(c, "Banks retrieved successfully", banks, total, 1, int(total))
}

// createBankRequest is the request body for CreateBank.
type createBankRequest struct {
	Country   string  `json:"country"    binding:"required,len=2"`
	ShortName string  `json:"short_name" binding:"required,max=50"`
	FullName  string  `json:"full_name"  binding:"required,max=200"`
	SwiftCode *string `json:"swift_code,omitempty"`
}

// CreateBank adds a new bank entry to the global catalog.
// This endpoint is restricted to system administrators.
// @Summary      Create a bank catalog entry
// @Description  Adds a new bank to the global read-only catalog. System administrators only.
// @Tags         Banks
// @Accept       json
// @Produce      json
// @Param        request  body  createBankRequest  true  "Bank details"
// @Success      201  {object}  presentation.SuccessResponse{data=domain.BankCatalogEntry}
// @Failure      400  {object}  presentation.APIErrorResponse
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      403  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /api/v1/admin/banks [post]
func (h *BankCatalogHandler) CreateBank(c *gin.Context) {
	// Validate tenant context (required for auth).
	_, _, ok := contextIDs(c)
	if !ok {
		return
	}

	var req createBankRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	entry := &domain.BankCatalogEntry{
		Country:   strings.ToUpper(strings.TrimSpace(req.Country)),
		ShortName: strings.TrimSpace(req.ShortName),
		FullName:  strings.TrimSpace(req.FullName),
		SwiftCode: req.SwiftCode,
		Active:    true,
	}

	if err := h.repo.Create(c.Request.Context(), entry); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create bank catalog entry", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Bank created successfully", entry)
}
