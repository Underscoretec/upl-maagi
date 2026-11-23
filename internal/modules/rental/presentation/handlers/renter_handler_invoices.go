package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialDto "maagi/internal/modules/financial/presentation/dto"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// GetRenterInvoices returns paginated invoices for a renter (used on renter profile page)
// @Summary Get renter invoices
// @Description Retrieve invoices for a specific renter
// @Tags Renter Profiles
// @Produce json
// @Param renter_id path string true "Renter ID"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 20)"
// @Param status query string false "Invoice status (draft,sent,paid,overdue,cancelled)"
// @Param type query string false "Invoice type (rent,deposit,maintenance,penalty,other)"
// @Success 200 {object} financialDto.InvoiceListResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /renters/{renter_id}/invoices [get]
func (h *RenterProfileHandler) GetRenterInvoices(c *gin.Context) {
	renterIDStr := c.Param("renter_id")
	if renterIDStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Renter ID is required", nil)
		return
	}

	renterID, err := domain.ParseID(renterIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := presentation.ParseIDFromContext(tenantIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	// Parse pagination and filters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	status := c.Query("status")
	invType := c.Query("type")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	// Authorization: renters can only view own invoices; agency managers can view all; owners can view invoices for their properties (limited)
	userIDVal, _ := c.Get("user_id")
	userRolesVal, _ := c.Get("user_roles")
	var userRoles []string
	if ur, ok := userRolesVal.([]string); ok {
		userRoles = ur
	} else if urIface, ok := userRolesVal.([]interface{}); ok {
		userRoles = make([]string, len(urIface))
		for i, r := range urIface {
			if s, ok := r.(string); ok {
				userRoles[i] = s
			}
		}
	}

	// Helper checks
	hasRole := func(names ...string) bool {
		for _, r := range userRoles {
			for _, n := range names {
				if r == n || r == n+"" {
					return true
				}
			}
		}
		return false
	}

	// If tenant (renter) role, ensure they request their own invoices
	if hasRole("Tenant", "Renter", "tenant", "renter") {
		// userIDVal may be string or uuid
		userIDStr := ""
		if s, ok := userIDVal.(string); ok {
			userIDStr = s
		}
		if userIDStr == "" || userIDStr != renterID.String() {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Renters can only view their own invoices", nil)
			return
		}
	}

	// Agency manager/financial manager can view all - allow
	if !(hasRole("Agency Administrator", "Agency Admin", "agency_admin") || hasRole("Agency Financial Manager", "Financial Manager", "financial_manager") || hasRole("Tenant", "Renter", "tenant", "renter") || hasRole("Property Owner", "owner", "owner")) {
		// If none of the allowed roles
		presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", nil)
		return
	}

	// Build filter
	var fromDatePtr *time.Time
	var toDatePtr *time.Time
	filter := financialServices.InvoiceFilter{
		Status:   status,
		ClientID: nil,
		FromDate: fromDatePtr,
		ToDate:   toDatePtr,
		Type:     invType,
	}

	// Call financial service
	invoices, total, err := h.invoiceService.GetInvoicesByRenter(c.Request.Context(), renterID, filter, tenantID, pageSize, (page-1)*pageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get invoices for renter", err)
		return
	}

	// If requester is a property owner, restrict results to invoices tied to properties they own
	if hasRole("Property Owner", "owner") {
		// propertyService must be available to perform owner->property lookup
		if h.propertyService == nil {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Owner access not available", nil)
			return
		}

		// Parse current user as owner ID (support string or domain.ID stored in context)
		ownerID, err := presentation.ParseIDFromContext(userIDVal)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner user ID", err)
			return
		}

		// Retrieve properties owned by the owner (use a large limit to fetch all owned properties)
		props, _, perr := h.propertyService.ListPropertiesByOwner(c.Request.Context(), ownerID, tenantID, 10000, 0)
		if perr != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to verify owner properties", perr)
			return
		}

		// Build set of property IDs owned by requester
		owned := map[domain.ID]bool{}
		for _, p := range props {
			if p != nil {
				owned[p.ID] = true
			}
		}

		// Filter invoices in-place to those matching owned properties
		filtered := make([]*financialDomain.Invoice, 0, len(invoices))
		for _, inv := range invoices {
			// If invoice has a property and it's owned by requester, keep it
			if inv.PropertyID != nil && owned[*inv.PropertyID] {
				filtered = append(filtered, inv)
			}
		}

		invoices = filtered
		total = int64(len(invoices))
	}

	// Map to DTO
	resp := financialDto.InvoiceListResponse{
		Invoices:   []financialDto.InvoiceResponse{},
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}
	for _, inv := range invoices {
		resp.Invoices = append(resp.Invoices, financialDto.ToInvoiceResponse(inv))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoices retrieved successfully", resp)
}

// GetMyInvoices handles GET /api/v1/rental/renters/me/invoices — the renter
// portal's own "Mes factures" list. Self-scoped: it resolves the caller's renter
// profile from the JWT and returns only that renter's invoices, so it is safe
// under the renter /me allowlist (no financial:* permission needed). This is the
// endpoint the renter portal uses instead of the agency GET /invoices, which the
// data-access middleware blocks for renters.
func (h *RenterProfileHandler) GetMyInvoices(c *gin.Context) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := presentation.ParseIDFromContext(tenantIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	userIDVal, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	userID, err := presentation.ParseIDFromContext(userIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	profileResp, err := h.renterProfileService.GetRenterProfileByUserID(c.Request.Context(), userID, tenantID)
	if err != nil || profileResp == nil || profileResp.RenterProfile == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter profile is linked to your account", err)
		return
	}
	renterID := profileResp.RenterProfile.ID

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := financialServices.InvoiceFilter{Status: c.Query("status")}
	invoices, total, err := h.invoiceService.GetInvoicesByRenter(c.Request.Context(), renterID, filter, tenantID, pageSize, (page-1)*pageSize)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load your invoices", err)
		return
	}

	out := financialDto.InvoiceListResponse{
		Invoices:   []financialDto.InvoiceResponse{},
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: int((total + int64(pageSize) - 1) / int64(pageSize)),
	}
	for _, inv := range invoices {
		out.Invoices = append(out.Invoices, financialDto.ToInvoiceResponse(inv))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Invoices retrieved successfully", out)
}
