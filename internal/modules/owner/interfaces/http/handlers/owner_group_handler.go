package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	ownerDomain "maagi/internal/modules/owner/domain"
	ownerServices "maagi/internal/modules/owner/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerGroupHandler handles HTTP requests for owner group operations
type OwnerGroupHandler struct {
	groupService *ownerServices.OwnerGroupService
}

// NewOwnerGroupHandler creates a new owner group handler
func NewOwnerGroupHandler(groupService *ownerServices.OwnerGroupService) *OwnerGroupHandler {
	return &OwnerGroupHandler{groupService: groupService}
}

// CreateGroup creates a new owner group
// @Summary Create a new owner group
// @Description Create a named collection of owners for bulk operations
// @Tags owner-groups
// @Accept json
// @Produce json
// @Param request body ownerServices.CreateGroupRequest true "Group creation request"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups [post]
func (h *OwnerGroupHandler) CreateGroup(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	var req ownerServices.CreateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	req.TenantID = tenantID
	req.CreatedBy = userID

	group, err := h.groupService.CreateGroup(c.Request.Context(), req)
	if err != nil {
		if err == ownerDomain.ErrOwnerGroupNameRequired || err == ownerDomain.ErrOwnerGroupNameTooLong || err == ownerDomain.ErrOwnerGroupInvalidType {
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create owner group", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Owner group created successfully", group)
}

// ListGroups retrieves paginated owner groups
// @Summary List owner groups
// @Description Retrieve paginated list of owner groups for the tenant
// @Tags owner-groups
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search by name"
// @Param group_type query string false "Filter by group type"
// @Param status query string false "Filter by status"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups [get]
func (h *OwnerGroupHandler) ListGroups(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	filters := ownerDomain.OwnerGroupFilters{
		Search:    c.Query("search"),
		SortBy:    c.Query("sort_by"),
		SortOrder: c.Query("sort_order"),
	}

	if gt := c.Query("group_type"); gt != "" {
		filters.GroupType = ownerDomain.OwnerGroupType(gt)
	}
	if status := c.Query("status"); status != "" {
		filters.Status = ownerDomain.OwnerGroupStatus(status)
	}
	if page, err := strconv.Atoi(c.Query("page")); err == nil {
		filters.Page = page
	}
	if limit, err := strconv.Atoi(c.Query("limit")); err == nil {
		filters.Limit = limit
	}

	result, err := h.groupService.ListGroups(c.Request.Context(), tenantID, filters)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list owner groups", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner groups retrieved successfully", result)
}

// GetGroup retrieves an owner group by ID with members
// @Summary Get owner group
// @Description Retrieve an owner group with its members
// @Tags owner-groups
// @Produce json
// @Param id path string true "Group ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups/{id} [get]
func (h *OwnerGroupHandler) GetGroup(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	groupID, err := sharedDomain.ParseID(c.Param("group_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	group, err := h.groupService.GetGroup(c.Request.Context(), tenantID, groupID)
	if err != nil {
		if err == ownerDomain.ErrOwnerGroupNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner group not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve owner group", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner group retrieved successfully", group)
}

// UpdateGroup updates an owner group
// @Summary Update owner group
// @Description Update name and description of an owner group
// @Tags owner-groups
// @Accept json
// @Produce json
// @Param id path string true "Group ID"
// @Param request body ownerServices.UpdateGroupRequest true "Update request"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups/{id} [put]
func (h *OwnerGroupHandler) UpdateGroup(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	groupID, err := sharedDomain.ParseID(c.Param("group_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	var req ownerServices.UpdateGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	req.TenantID = tenantID
	req.UpdatedBy = userID

	group, err := h.groupService.UpdateGroup(c.Request.Context(), tenantID, groupID, req)
	if err != nil {
		if err == ownerDomain.ErrOwnerGroupNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner group not found", nil)
			return
		}
		if err == ownerDomain.ErrOwnerGroupNameRequired || err == ownerDomain.ErrOwnerGroupNameTooLong {
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update owner group", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner group updated successfully", group)
}

// ArchiveGroup soft-deletes an owner group
// @Summary Archive owner group
// @Description Archive an owner group (soft delete)
// @Tags owner-groups
// @Produce json
// @Param id path string true "Group ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups/{id} [delete]
func (h *OwnerGroupHandler) ArchiveGroup(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	groupID, err := sharedDomain.ParseID(c.Param("group_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	if err := h.groupService.ArchiveGroup(c.Request.Context(), tenantID, groupID, userID); err != nil {
		if err == ownerDomain.ErrOwnerGroupNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner group not found", nil)
			return
		}
		if err == ownerDomain.ErrOwnerGroupSystemDelete {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "System groups cannot be archived", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to archive owner group", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Owner group archived successfully", nil)
}

// AddMembers adds owners to a group
// @Summary Add members to group
// @Description Add one or more owners to an owner group
// @Tags owner-groups
// @Accept json
// @Produce json
// @Param id path string true "Group ID"
// @Param request body ownerServices.AddMembersRequest true "Members to add"
// @Success 201 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups/{id}/members [post]
func (h *OwnerGroupHandler) AddMembers(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	groupID, err := sharedDomain.ParseID(c.Param("group_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	var req ownerServices.AddMembersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	req.TenantID = tenantID
	req.AddedBy = userID

	members, err := h.groupService.AddMembers(c.Request.Context(), tenantID, groupID, req)
	if err != nil {
		if err == ownerDomain.ErrOwnerGroupNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner group not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add members", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Members added successfully", gin.H{
		"added_count": len(members),
		"members":     members,
	})
}

// RemoveMember removes an owner from a group
// @Summary Remove member from group
// @Description Remove an owner from an owner group
// @Tags owner-groups
// @Produce json
// @Param id path string true "Group ID"
// @Param owner_id path string true "Owner ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/owners/groups/{id}/members/{owner_id} [delete]
func (h *OwnerGroupHandler) RemoveMember(c *gin.Context) {
	tenantID, err := getIDFromContext(c, "tenant_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	userID, err := getIDFromContext(c, "user_id")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return
	}

	groupID, err := sharedDomain.ParseID(c.Param("group_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ownerID, err := sharedDomain.ParseID(c.Param("owner_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", nil)
		return
	}

	_ = userID // Used for audit trail via middleware

	if err := h.groupService.RemoveMember(c.Request.Context(), tenantID, groupID, ownerID, userID); err != nil {
		if err == ownerDomain.ErrOwnerGroupNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Owner group not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove member", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Member removed successfully", nil)
}
