package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/user/application/interfaces"
	"maagi/internal/modules/user/application/services"
	userDomain "maagi/internal/modules/user/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RoleHandler handles HTTP requests for role management
type RoleHandler struct {
	roleService interfaces.RoleManagementServiceInterface
}

// NewRoleHandler creates a new role handler
func NewRoleHandler(roleService interfaces.RoleManagementServiceInterface) *RoleHandler {
	return &RoleHandler{
		roleService: roleService,
	}
}

// CreateRole creates a new role
func (h *RoleHandler) CreateRole(c *gin.Context) {
	var req services.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get tenant ID from context (assuming it's set by auth middleware)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	req.TenantID = tenantID.(domain.ID)

	// Get current user ID for audit trail
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.CreatedBy = currentUserID.(domain.ID)

	role, err := h.roleService.CreateRole(c.Request.Context(), req)
	if err != nil {
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, validationErr.Field, validationErr.Message, nil)
			return
		}
		// Subscription-plan gating (S4.5): custom_roles cap and the derived module ceiling.
		if errors.Is(err, userDomain.ErrCustomRoleQuotaExceeded) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict, "entitlement.quota_exceeded", "Custom role limit reached for your plan", nil)
			return
		}
		if errors.Is(err, userDomain.ErrPermissionOutsidePlanModules) {
			presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "entitlement.module_disabled", "Role includes permissions not available on your plan", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to create role", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Role created successfully", role)
}

// GetRole retrieves a specific role by ID
// Supports ?include=users,permissions query parameter for expanded response
func (h *RoleHandler) GetRole(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := domain.ParseID(roleIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID", nil)
		return
	}

	// Get tenant ID from context for security check
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Get role from service
	role, err := h.roleService.GetRole(c.Request.Context(), tenantID.(domain.ID), roleID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "Role not found", err)
		return
	}

	// Parse include parameter for expanded response
	includeParam := c.Query("include")
	if includeParam == "" {
		// No includes - return role only
		presentation.SendSuccessResponse(c, http.StatusOK, "Role retrieved successfully", role)
		return
	}

	// Build response with optional includes
	response := gin.H{
		"id":                 role.ID,
		"tenant_id":          role.TenantID,
		"name":               role.Name,
		"slug":               role.Slug,
		"description":        role.Description,
		"category":           role.Category,
		"ui_profile":         role.UIProfile,
		"organization_level": role.OrganizationLevel,
		"department":         role.Department,
		"parent_role_id":     role.ParentRoleID,
		"is_system":          role.IsSystem,
		"metadata":           role.Metadata,
		"created_at":         role.CreatedAt,
		"updated_at":         role.UpdatedAt,
		"permissions":        role.Permissions,
	}

	// Parse includes (comma-separated)
	includes := make(map[string]bool)
	for _, inc := range splitAndTrim(includeParam, ",") {
		includes[inc] = true
	}

	// Include users if requested
	if includes["users"] {
		users, err := h.roleService.GetRoleUsers(c.Request.Context(), tenantID.(domain.ID), roleID)
		if err == nil {
			response["users"] = users
			response["user_count"] = len(users)
		} else {
			response["users"] = []interface{}{}
			response["user_count"] = 0
		}
	}

	// Include permissions if requested (already included in role, but make explicit)
	if includes["permissions"] {
		permissions, err := h.roleService.GetRolePermissions(c.Request.Context(), tenantID.(domain.ID), roleID)
		if err == nil {
			response["permissions"] = permissions
			response["permissions_count"] = len(permissions)
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role retrieved successfully", response)
}

// splitAndTrim splits a string by separator and trims whitespace from each part
func splitAndTrim(s string, sep string) []string {
	if s == "" {
		return nil
	}
	parts := make([]string, 0)
	for _, part := range strings.Split(s, sep) {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return parts
}

// UpdateRole updates an existing role
func (h *RoleHandler) UpdateRole(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := domain.ParseID(roleIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID", nil)
		return
	}

	var req services.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get current user ID for audit trail
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.UpdatedBy = currentUserID.(domain.ID)

	role, err := h.roleService.UpdateRole(c.Request.Context(), roleID, req)
	if err != nil {
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, validationErr.Field, validationErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update role", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role updated successfully", role)
}

// DeleteRole deletes a role
func (h *RoleHandler) DeleteRole(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := domain.ParseID(roleIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID", nil)
		return
	}

	// Get current user ID for audit trail
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	err = h.roleService.DeleteRole(c.Request.Context(), roleID, currentUserID.(domain.ID))
	if err != nil {
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, validationErr.Field, validationErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to delete role", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role deleted successfully", nil)
}

// RoleWithUserCount is a response DTO that includes user and permission counts
type RoleWithUserCount struct {
	*userDomain.Role
	UserCount       int `json:"user_count"`
	PermissionCount int `json:"permission_count"`
}

// ListRoles lists roles for a tenant, filtered by current user's permissions
// Security: System roles are only visible to system administrators
// Authority: Users can only see roles at or below their organization level
func (h *RoleHandler) ListRoles(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Get current user ID for permission-based filtering
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	// Optional category filter
	category := c.Query("category")

	roles, err := h.roleService.ListRoles(c.Request.Context(), currentUserID.(domain.ID), tenantID.(domain.ID), category)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list roles", err)
		return
	}

	// Extract role IDs to fetch user counts
	roleIDs := make([]domain.ID, len(roles))
	for i, role := range roles {
		roleIDs[i] = role.ID
	}

	// Get user counts for all roles in a single query
	userCounts, err := h.roleService.GetRoleUserCounts(c.Request.Context(), tenantID.(domain.ID), roleIDs)
	if err != nil {
		// Log error but don't fail - return roles without counts
		userCounts = make(map[domain.ID]int)
	}

	// Get permission counts for all roles in a single query
	permissionCounts, err := h.roleService.GetRolePermissionCounts(c.Request.Context(), roleIDs)
	if err != nil {
		// Log error but don't fail - return roles without permission counts
		permissionCounts = make(map[domain.ID]int)
	}

	// Build response with user and permission counts
	rolesWithCounts := make([]RoleWithUserCount, len(roles))
	for i, role := range roles {
		rolesWithCounts[i] = RoleWithUserCount{
			Role:            role,
			UserCount:       userCounts[role.ID],
			PermissionCount: permissionCounts[role.ID],
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Roles retrieved successfully", gin.H{"roles": rolesWithCounts})
}

// AssignRole assigns a role to a user
func (h *RoleHandler) AssignRole(c *gin.Context) {
	var req services.AssignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get current user ID for audit trail
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}
	req.AssignedBy = currentUserID.(domain.ID)

	err := h.roleService.AssignRole(c.Request.Context(), req)
	if err != nil {
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, validationErr.Field, validationErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to assign role", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role assigned successfully", nil)
}

// RemoveRole removes a role from a user
func (h *RoleHandler) RemoveRole(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := domain.ParseID(userIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	roleIDStr := c.Param("role_id")
	roleID, err := domain.ParseID(roleIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID", nil)
		return
	}

	// Get current user ID for audit trail
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	err = h.roleService.RemoveRole(c.Request.Context(), userID, roleID, currentUserID.(domain.ID))
	if err != nil {
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, validationErr.Field, validationErr.Message, nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove role", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role removed successfully", nil)
}

// GetUserEffectivePermissions returns all effective permissions for a user
func (h *RoleHandler) GetUserEffectivePermissions(c *gin.Context) {
	// Read :id parameter (used for both /users/:id and /users/:id/permissions)
	userIDStr := c.Param("id")
	if userIDStr == "" {
		// Fallback to user_id for backwards compatibility with /role-assignments routes
		userIDStr = c.Param("user_id")
	}

	userID, err := domain.ParseID(userIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", nil)
		return
	}

	permissions, err := h.roleService.GetUserEffectivePermissions(c.Request.Context(), userID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get user permissions", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Permissions retrieved successfully", gin.H{"permissions": permissions})
}

// BulkAssignRoles assigns multiple roles to multiple users
func (h *RoleHandler) BulkAssignRoles(c *gin.Context) {
	type BulkAssignRequest struct {
		UserIDs      []string `json:"user_ids" binding:"required"`
		RoleIDs      []string `json:"role_ids" binding:"required"`
		SetAsPrimary bool     `json:"set_as_primary"`
	}

	var req BulkAssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
		return
	}

	// Get current user ID for audit trail
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	results := make([]map[string]interface{}, 0)

	// Process each user-role combination
	for _, userIDStr := range req.UserIDs {
		userID, err := domain.ParseID(userIDStr)
		if err != nil {
			results = append(results, map[string]interface{}{
				"user_id": userIDStr,
				"status":  "error",
				"error":   "Invalid user ID",
			})
			continue
		}

		userResults := make([]map[string]interface{}, 0)
		for _, roleIDStr := range req.RoleIDs {
			roleID, err := domain.ParseID(roleIDStr)
			if err != nil {
				userResults = append(userResults, map[string]interface{}{
					"role_id": roleIDStr,
					"status":  "error",
					"error":   "Invalid role ID",
				})
				continue
			}

			assignReq := services.AssignRoleRequest{
				UserID:       userID,
				RoleID:       roleID,
				SetAsPrimary: req.SetAsPrimary,
				AssignedBy:   currentUserID.(domain.ID),
			}

			err = h.roleService.AssignRole(c.Request.Context(), assignReq)
			if err != nil {
				userResults = append(userResults, map[string]interface{}{
					"role_id": roleIDStr,
					"status":  "error",
					"error":   err.Error(),
				})
			} else {
				userResults = append(userResults, map[string]interface{}{
					"role_id": roleIDStr,
					"status":  "success",
				})
			}
		}

		results = append(results, map[string]interface{}{
			"user_id": userIDStr,
			"roles":   userResults,
		})
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Bulk role assignment completed", gin.H{"results": results})
}

// GetRoleHierarchy returns the role hierarchy for a tenant (filtered by current user's permissions)
func (h *RoleHandler) GetRoleHierarchy(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Get current user ID for permission-based filtering
	currentUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	roles, err := h.roleService.ListRoles(c.Request.Context(), currentUserID.(domain.ID), tenantID.(domain.ID), "")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get roles", err)
		return
	}

	// Build hierarchy structure
	hierarchy := buildRoleHierarchy(roles)

	presentation.SendSuccessResponse(c, http.StatusOK, "Role hierarchy retrieved successfully", gin.H{"hierarchy": hierarchy})
}

// GetRoleUsers returns all users assigned to a specific role
func (h *RoleHandler) GetRoleUsers(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := domain.ParseID(roleIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID", nil)
		return
	}

	// Get tenant ID from context for security check
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Get users for this role
	users, err := h.roleService.GetRoleUsers(c.Request.Context(), tenantID.(domain.ID), roleID)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Role not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get role users", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role users retrieved successfully", gin.H{
		"users":       users,
		"total_count": len(users),
	})
}

// GetRolePermissions returns all permissions assigned to a specific role
func (h *RoleHandler) GetRolePermissions(c *gin.Context) {
	roleIDStr := c.Param("id")
	roleID, err := domain.ParseID(roleIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID", nil)
		return
	}

	// Get tenant ID from context for security check
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Get permissions for this role
	permissions, err := h.roleService.GetRolePermissions(c.Request.Context(), tenantID.(domain.ID), roleID)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Role not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get role permissions", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Role permissions retrieved successfully", gin.H{
		"permissions": permissions,
		"total_count": len(permissions),
	})
}

// Helper function to build role hierarchy
func buildRoleHierarchy(roles []*userDomain.Role) interface{} {
	// Create a map of role ID to role for quick lookup
	roleMap := make(map[domain.ID]*userDomain.Role)
	for _, role := range roles {
		roleMap[role.ID] = role
	}

	// Find root roles (no parent)
	rootRoles := make([]*userDomain.Role, 0)
	for _, role := range roles {
		if role.ParentRoleID == nil {
			rootRoles = append(rootRoles, role)
		}
	}

	// Build the tree structure
	type RoleNode struct {
		Role     *userDomain.Role `json:"role"`
		Children []*RoleNode      `json:"children,omitempty"`
	}

	var buildTree func(*userDomain.Role) *RoleNode
	buildTree = func(role *userDomain.Role) *RoleNode {
		node := &RoleNode{
			Role:     role,
			Children: make([]*RoleNode, 0),
		}

		// Find children
		for _, childRole := range roles {
			if childRole.ParentRoleID != nil && *childRole.ParentRoleID == role.ID {
				childNode := buildTree(childRole)
				node.Children = append(node.Children, childNode)
			}
		}

		return node
	}

	// Build trees for all root roles
	hierarchy := make([]*RoleNode, 0)
	for _, rootRole := range rootRoles {
		tree := buildTree(rootRole)
		hierarchy = append(hierarchy, tree)
	}

	return hierarchy
}
