package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// CreateProperty creates a new property
// @Summary Create a new property
// @Description Create a new property in the system
// @Tags Properties
// @Accept json
// @Produce json
// @Param property body services.CreatePropertyRequest true "Property data"
// @Success 201 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties [post]
func (h *PropertyHandler) CreateProperty(c *gin.Context) {
	var req services.CreatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// The city is required, except for a draft that is still being filled in.
	if req.Status != propertyDomain.PropertyStatusDraft && strings.TrimSpace(req.City) == "" {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation.city", "city is required", nil)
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

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.CreateProperty(c.Request.Context(), req, userIDParsed, tenantIDParsed)
	if err != nil {
		if errors.Is(err, propertyDomain.ErrQuotaExceeded) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"entitlement.quota_exceeded", "Your plan's property limit has been reached.", nil)
			return
		}
		if sendPropertyRuleError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create property", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Property created successfully", response)
}

// GetProperty retrieves a property by ID
// @Summary Get property by ID
// @Description Get a specific property by its ID
// @Tags Properties
// @Produce json
// @Param id path string true "Property ID"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id} [get]
func (h *PropertyHandler) GetProperty(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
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

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve property", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property retrieved successfully", response)
}

// UpdateProperty updates an existing property
// @Summary Update property
// @Description Update an existing property
// @Tags Properties
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param property body services.UpdatePropertyRequest true "Property update data"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id} [put]
func (h *PropertyHandler) UpdateProperty(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req services.UpdatePropertyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.UpdateProperty(c.Request.Context(), propertyID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		if sendPropertyRuleError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update property", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property updated successfully", response)
}

// ChangePropertyStatus changes the status of a property
// @Summary Change property status
// @Description Change the status of a property
// @Tags Properties
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param request body object{status=string,reason=string} true "Status change request"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id}/status [patch]
func (h *PropertyHandler) ChangePropertyStatus(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req struct {
		Status string `json:"status" binding:"required"`
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	status := propertyDomain.PropertyStatus(req.Status)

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

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.ChangePropertyStatus(c.Request.Context(), propertyID, status, req.Reason, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		if sendPropertyRuleError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to change property status", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Property status changed successfully", response)
}

// ListProperties lists properties with pagination
// @Summary List properties
// @Description List properties with pagination and optional filtering
// @Tags Properties
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Param status query string false "Filter by status"
// @Param ownerId query string false "Filter by owner ID"
// @Param include query string false "Include related entities (e.g., 'units')"
// @Param has_active_engagement query string false "Restrict to properties with at least one active engagement of the given type" Enums(rental, sales, tax)
// @Param has_available_unit query bool false "Restrict to properties with at least one unit currently in 'available' status"
// @Success 200 {object} services.PropertiesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties [get]
func (h *PropertyHandler) ListProperties(c *gin.Context) {
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// Parse query parameters
	var statusFilter *propertyDomain.PropertyStatus
	var ownerIDFilter *domain.ID
	var searchQuery string
	includeUnits := false

	// Parse include parameter for related entities
	if include := c.Query("include"); include != "" {
		// Support comma-separated values: include=units,images
		includes := strings.Split(include, ",")
		for _, inc := range includes {
			if strings.TrimSpace(inc) == "units" {
				includeUnits = true
			}
		}
	}

	// Parse and validate status filter
	if status := c.Query("status"); status != "" {
		if !isValidPropertyStatus(status) {
			presentation.SendErrorResponse(c, http.StatusBadRequest,
				fmt.Sprintf("Invalid status '%s'. Valid values are: %s", status, getValidPropertyStatusList()), nil)
			return
		}
		propertyStatus := propertyDomain.PropertyStatus(status)
		statusFilter = &propertyStatus
	}

	// Parse has_active_engagement filter (e.g. "rental", "sales", "tax").
	// When set, the result is restricted to properties that have at least
	// one engagement of that type currently in the "active" state.
	var hasActiveEngagementType *string
	if engType := strings.TrimSpace(c.Query("has_active_engagement")); engType != "" {
		hasActiveEngagementType = &engType
	}

	// Parse has_available_unit filter. When "true", only properties that
	// have at least one unit with status "available" are returned. Used by
	// flows that require an open unit to attach to (e.g. lease creation).
	var hasAvailableUnit *bool
	if v := strings.TrimSpace(c.Query("has_available_unit")); v != "" {
		b := v == "true" || v == "1"
		hasAvailableUnit = &b
	}

	// Parse search query (searches title, description, property_code, city, neighborhood)
	searchQuery = strings.TrimSpace(c.Query("search"))

	// Parse owner ID filter (supports both ownerId and owner_id query params)
	if ownerIDStr := c.Query("ownerId"); ownerIDStr != "" {
		if parsed, err := domain.ParseID(ownerIDStr); err == nil {
			ownerIDFilter = &parsed
		}
	} else if ownerIDStr := c.Query("owner_id"); ownerIDStr != "" {
		if parsed, err := domain.ParseID(ownerIDStr); err == nil {
			ownerIDFilter = &parsed
		}
	}

	criteria, filterErr := parsePropertyListFilters(c)
	if filterErr != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, filterErr.Error(), nil)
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

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	// Get user roles to determine access level
	roles, rolesExist := c.Get("roles")
	var userRoles []string
	if rolesExist {
		if roleSlice, ok := roles.([]string); ok {
			userRoles = roleSlice
		} else {
			// Try to handle []interface{} type (common in JWT claims)
			if roleInterface, ok := roles.([]interface{}); ok {
				userRoles = make([]string, len(roleInterface))
				for i, r := range roleInterface {
					if str, ok := r.(string); ok {
						userRoles[i] = str
					}
				}
			}
		}
	}

	// Check if user is a property owner - should only see their own properties
	isPropertyOwner := false
	for _, role := range userRoles {
		if role == "owner" || role == "Property Owner" {
			isPropertyOwner = true
			break
		}
	}

	// One path for every list: the criteria carry the filters, so search, the
	// owner filter and the plain list all exclude the same statuses.
	criteria.TenantID = tenantIDParsed
	criteria.Status = statusFilter
	criteria.OwnerID = ownerIDFilter
	criteria.HasActiveEngagementType = hasActiveEngagementType
	criteria.HasAvailableUnit = hasAvailableUnit
	criteria.IncludeUnits = includeUnits
	criteria.Limit = pp.PageSize
	criteria.Offset = pp.Offset()
	if searchQuery != "" {
		criteria.Keywords = &searchQuery
	}

	var response *services.PropertiesResponse
	if isPropertyOwner {
		// Property owners can only see their own properties
		// Need to look up the owner by user_id to get the owner's actual ID
		var ownerID domain.ID
		if h.ownerRepo != nil {
			owner, lookupErr := h.ownerRepo.GetByUserID(c.Request.Context(), tenantIDParsed, userIDParsed)
			if lookupErr != nil {
				presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to look up owner profile", lookupErr)
				return
			}
			if owner == nil {
				// No owner profile linked to this user
				presentation.SendSuccessResponse(c, http.StatusOK, "Properties retrieved successfully", &services.PropertiesResponse{
					Properties: []*propertyDomain.Property{},
					Total:      0,
					Page:       1,
					PageSize:   pp.PageSize,
				})
				return
			}
			ownerID = owner.ID
		} else {
			// Fallback: assume user_id == owner_id (legacy behavior)
			ownerID = userIDParsed
		}
		criteria.OwnerID = &ownerID
	}
	response, err = h.propertyService.SearchProperties(c.Request.Context(), criteria)

	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list properties", err)
		return
	}

	presentation.SendPaginatedResponse(c, "Properties retrieved successfully", response.Properties, response.Total, pp.Page, pp.PageSize)
}

// ListPropertiesByOwner lists properties for a specific owner
// @Summary List properties by owner
// @Description List properties for a specific owner with pagination
// @Tags Properties
// @Produce json
// @Param owner_id path string true "Owner ID"
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} services.PropertiesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/owner/{owner_id} [get]
func (h *PropertyHandler) ListPropertiesByOwner(c *gin.Context) {
	ownerID, err := domain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}

	// Parse query parameters
	limit := 10
	offset := 0

	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	if o := c.Query("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	response, err := h.propertyService.ListPropertiesByOwner(c.Request.Context(), ownerID, tenantIDParsed, limit, offset)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list properties by owner", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Properties retrieved successfully", response)
}

// SearchProperties searches properties based on criteria
// @Summary Search properties
// @Description Search properties based on various criteria
// @Tags Properties
// @Accept json
// @Produce json
// @Param criteria body propertyDomain.PropertySearchCriteria true "Search criteria"
// @Success 200 {object} services.PropertiesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/search [post]
func (h *PropertyHandler) SearchProperties(c *gin.Context) {
	var criteria propertyDomain.PropertySearchCriteria
	if err := c.ShouldBindJSON(&criteria); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid search criteria", err)
		return
	}

	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	// Set tenant ID in criteria
	criteria.TenantID = tenantIDParsed

	// Set default pagination if not provided
	if criteria.Limit == 0 {
		criteria.Limit = 10
	}

	response, err := h.propertyService.SearchProperties(c.Request.Context(), criteria)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to search properties", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Properties retrieved successfully", response)
}

// DeleteProperty deletes a property (soft delete)
// @Summary Delete property
// @Description Delete a property (soft delete by changing status)
// @Tags Properties
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param request body object{reason=string} true "Delete reason"
// @Success 204
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id} [delete]
func (h *PropertyHandler) DeleteProperty(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// The request body is optional — `reason` is only an audit note, so a
	// bodyless DELETE is valid. Ignore an empty-body EOF; still reject malformed
	// JSON when a payload is actually present.
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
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

	userIDParsed, err := presentation.ParseIDFromContext(userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	err = h.propertyService.DeleteProperty(c.Request.Context(), propertyID, req.Reason, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		if err == services.ErrPropertyCannotBeDeleted {
			presentation.ErrorResponse(c, http.StatusBadRequest, "Property cannot be deleted", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete property", err)
		return
	}

	c.Status(http.StatusNoContent)
}

// ExportPropertiesCSV exports all properties as a CSV file for lease import preparation
// @Summary Export properties to CSV
// @Description Export all properties as a CSV file with fields needed for lease import
// @Tags Properties
// @Produce text/csv
// @Success 200 {file} file "CSV file download"
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/export [get]
func (h *PropertyHandler) ExportPropertiesCSV(c *gin.Context) {
	// Get tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", err)
		return
	}

	// Default: hide inactive/terminated/sold (matches the UI default — operators
	// don't want those rows in day-to-day workflows). Opt-in flag exposes the
	// full set, required by the legacy-migration transform's owner-bundle
	// pipeline so owners whose properties are ALL terminated don't disappear
	// from the export — without this, their `legacy_owner_id` lookup fails and
	// any owner_disbursement rows for them are rejected at import time.
	includeAllStatuses := strings.EqualFold(c.Query("include_all_statuses"), "true")

	var response *services.PropertiesResponse
	if includeAllStatuses {
		response, err = h.propertyService.ListAllProperties(c.Request.Context(), tenantIDParsed, 10000, 0)
	} else {
		response, err = h.propertyService.ListProperties(c.Request.Context(), tenantIDParsed, 10000, 0, nil, nil, nil)
	}
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list properties", err)
		return
	}

	// Build maps of owner_id -> owner_code, owner_name, legacy_owner_id for efficient lookup.
	// legacy_owner_id is the join key the legacy-migration transform script uses to
	// auto-resolve owner_disbursements and owner-bearer expenses (see
	// docs/implementation/agency/bulk-import/legacy-migration/owner-disbursement-bundle/PLAN.md).
	ownerCodes := make(map[string]string)
	ownerNames := make(map[string]string)
	legacyOwnerIDs := make(map[string]string)
	if h.ownerRepo != nil {
		// Collect unique owner IDs
		ownerIDs := make(map[string]bool)
		for _, property := range response.Properties {
			ownerIDs[property.OwnerID.String()] = true
		}

		// Fetch owner data for each unique owner
		for ownerIDStr := range ownerIDs {
			ownerID, parseErr := domain.ParseID(ownerIDStr)
			if parseErr != nil {
				continue
			}
			owner, fetchErr := h.ownerRepo.GetByID(c.Request.Context(), tenantIDParsed, ownerID)
			if fetchErr == nil && owner != nil {
				if owner.OwnerCode != nil {
					ownerCodes[ownerIDStr] = *owner.OwnerCode
				}
				// Build owner name based on owner type
				if owner.CompanyName != "" {
					ownerNames[ownerIDStr] = owner.CompanyName
				} else if owner.FirstName != "" || owner.LastName != "" {
					ownerNames[ownerIDStr] = strings.TrimSpace(owner.FirstName + " " + owner.LastName)
				}
				// Pull legacy_owner_id from owners.metadata JSONB (set by legacy_combo importer).
				if owner.Metadata != nil {
					if v, ok := owner.Metadata["legacy_owner_id"]; ok {
						if s, ok := v.(string); ok && s != "" {
							legacyOwnerIDs[ownerIDStr] = s
						}
					}
				}
			}
		}
	}

	// Build CSV content
	var csvContent string

	// Header row — fields useful for lease import + legacy-bundle resolution.
	// legacy_property_id and legacy_owner_id at the END to keep existing column
	// positions stable for any consumer parsing by index rather than by name.
	csvContent = "property_id,property_code,title,property_type,status,address,district,estate,lot_number,block,parcel,city,neighborhood,region,country,owner_id,owner_name,owner_code,legacy_property_id,legacy_owner_id\n"

	// Data rows
	for _, property := range response.Properties {
		propertyCode := ""
		if property.PropertyCode != nil {
			propertyCode = *property.PropertyCode
		}

		// Get owner data from our lookup maps
		ownerCode := ""
		if code, exists := ownerCodes[property.OwnerID.String()]; exists {
			ownerCode = code
		}
		ownerName := ""
		if name, exists := ownerNames[property.OwnerID.String()]; exists {
			ownerName = name
		}

		// Format address as a single string
		addressStr := ""
		if property.Address.Street != "" {
			addressStr = property.Address.Street
		}
		if property.Address.City != "" {
			if addressStr != "" {
				addressStr += ", "
			}
			addressStr += property.Address.City
		}

		// Pull legacy_property_id from property.import_metadata JSONB.
		legacyPropertyID := ""
		if len(property.ImportMetadata) > 0 {
			var meta map[string]interface{}
			if err := json.Unmarshal(property.ImportMetadata, &meta); err == nil {
				if v, ok := meta["legacy_property_id"]; ok {
					if s, ok := v.(string); ok {
						legacyPropertyID = s
					}
				}
			}
		}
		legacyOwnerID := legacyOwnerIDs[property.OwnerID.String()]

		// Escape fields that might contain commas or special characters.
		// legacy_property_id and legacy_owner_id appended at the end — they're
		// alphanumeric in legacy systems, no need for quoting, but kept consistent.
		csvContent += fmt.Sprintf("%s,%s,\"%s\",%s,%s,\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",\"%s\",%s,\"%s\",%s,%s,%s\n",
			property.ID.String(),
			propertyCode,
			escapeCSVField(property.Title),
			property.PropertyType,
			property.PropertyStatus,
			escapeCSVField(addressStr),
			escapeCSVField(property.District),
			escapeCSVField(property.Estate),
			escapeCSVField(property.LotNumber),
			escapeCSVField(property.Block),
			escapeCSVField(property.Parcel),
			escapeCSVField(property.City),
			escapeCSVField(property.Neighborhood),
			escapeCSVField(property.Region),
			escapeCSVField(property.Country),
			property.OwnerID.String(),
			escapeCSVField(ownerName),
			ownerCode,
			escapeCSVField(legacyPropertyID),
			escapeCSVField(legacyOwnerID),
		)
	}

	// Set headers for file download
	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=properties_export_%s.csv", time.Now().Format("2006-01-02")))
	c.String(http.StatusOK, csvContent)
}

// parsePropertyListFilters reads the list filters GET /properties shares with
// POST /properties/search: type, min_price/max_price (minor units),
// min_bedrooms/max_bedrooms, min_bathrooms/max_bathrooms, min_area/max_area,
// city, neighborhood, and sortBy/sortOrder (sort_by/sort_order also accepted).
// A value that does not parse is refused.
func parsePropertyListFilters(c *gin.Context) (propertyDomain.PropertySearchCriteria, error) {
	var cr propertyDomain.PropertySearchCriteria
	q := func(names ...string) string {
		for _, n := range names {
			if v := strings.TrimSpace(c.Query(n)); v != "" {
				return v
			}
		}
		return ""
	}
	intParam := func(name string) (*int, error) {
		v := q(name)
		if v == "" {
			return nil, nil
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("Invalid %s '%s': expected a non-negative integer", name, v)
		}
		return &n, nil
	}
	floatParam := func(name string) (*float64, error) {
		v := q(name)
		if v == "" {
			return nil, nil
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 {
			return nil, fmt.Errorf("Invalid %s '%s': expected a non-negative number", name, v)
		}
		return &f, nil
	}
	moneyParam := func(name string) (*domain.Money, error) {
		v := q(name)
		if v == "" {
			return nil, nil
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("Invalid %s '%s': expected an amount in minor units", name, v)
		}
		return &domain.Money{Amount: n}, nil
	}

	if t := q("type", "property_type"); t != "" {
		pt := propertyDomain.PropertyType(strings.ToLower(t))
		cr.PropertyType = &pt
	}
	var err error
	if cr.MinPrice, err = moneyParam("min_price"); err != nil {
		return cr, err
	}
	if cr.MaxPrice, err = moneyParam("max_price"); err != nil {
		return cr, err
	}
	if cr.MinBedrooms, err = intParam("min_bedrooms"); err != nil {
		return cr, err
	}
	if cr.MaxBedrooms, err = intParam("max_bedrooms"); err != nil {
		return cr, err
	}
	if cr.MinBathrooms, err = intParam("min_bathrooms"); err != nil {
		return cr, err
	}
	if cr.MaxBathrooms, err = intParam("max_bathrooms"); err != nil {
		return cr, err
	}
	if cr.MinArea, err = floatParam("min_area"); err != nil {
		return cr, err
	}
	if cr.MaxArea, err = floatParam("max_area"); err != nil {
		return cr, err
	}
	if v := q("city"); v != "" {
		cr.City = &v
	}
	if v := q("neighborhood"); v != "" {
		cr.Neighborhood = &v
	}
	cr.SortBy = q("sortBy", "sort_by")
	cr.SortOrder = q("sortOrder", "sort_order")
	return cr, nil
}

// sendPropertyRuleError answers a validation or business-rule error from the
// domain with 400 and its code (e.g. ENGAGEMENT-style codes such as
// property_draft_incomplete); it reports whether it handled err.
func sendPropertyRuleError(c *gin.Context, err error) bool {
	var ve *domain.ValidationError
	var de *domain.DomainError
	switch {
	case errors.As(err, &ve):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation."+ve.Field, ve.Message, nil)
		return true
	case errors.As(err, &de):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, de.Type, de.Message, nil)
		return true
	}
	return false
}
