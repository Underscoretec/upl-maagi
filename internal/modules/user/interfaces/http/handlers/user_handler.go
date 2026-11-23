package handlers

import (
	"errors"
	"net/http"

	"maagi/internal/modules/user/application/interfaces"
	"maagi/internal/modules/user/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// UserHandler handles user management HTTP requests
type UserHandler struct {
	userService *services.UserService
	roleService interfaces.RoleManagementServiceInterface
	logger      domain.Logger
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService *services.UserService, roleService interfaces.RoleManagementServiceInterface, logger domain.Logger) *UserHandler {
	return &UserHandler{
		userService: userService,
		roleService: roleService,
		logger:      logger,
	}
}

// ListUsers handles the request to list all users with pagination
// @Summary List users
// @Description Get a paginated list of all users
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Page size" default(20)
// @Success 200 {object} presentation.PaginatedResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	// CRITICAL: Extract tenant_id from context (set by auth middleware)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found in context", nil)
		return
	}

	// Parse pagination parameters
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()

	// Check if this is a system administrator with cross-tenant access
	// System tenant ID: 00000000-0000-0000-0000-000000000001
	isSystemAdmin := tenantID.(domain.ID).String() == "00000000-0000-0000-0000-000000000001"

	var allUsers []*services.UserDTO
	var err error

	if isSystemAdmin {
		// System admins can see all users across all tenants
		h.logger.Info("System admin listing users (cross-tenant access)",
			domain.Field{Key: "tenant_id", Value: tenantID},
			domain.Field{Key: "page", Value: pp.Page},
			domain.Field{Key: "page_size", Value: pp.PageSize})

		allUsers, _, err = h.userService.ListUsers(c.Request.Context(), pp.PageSize, pp.Offset())
	} else {
		// SECURITY: Regular users only see users from their own tenant
		allUsers, err = h.userService.FindUsersByTenant(c.Request.Context(), tenantID.(domain.ID))
	}

	if err != nil {
		h.logger.Error("Failed to list users",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "tenant_id", Value: tenantID},
			domain.Field{Key: "is_system_admin", Value: isSystemAdmin},
			domain.Field{Key: "page", Value: pp.Page},
			domain.Field{Key: "page_size", Value: pp.PageSize})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve users", err)
		return
	}

	// Apply pagination to results (if not already paginated)
	total := int64(len(allUsers))

	// Calculate slice bounds for pagination (for tenant-scoped queries)
	var paginatedUsers []*services.UserDTO
	if isSystemAdmin {
		// Already paginated by the service
		paginatedUsers = allUsers
	} else {
		// Need to paginate tenant-scoped results
		start := pp.Offset()
		end := pp.Offset() + pp.PageSize
		if start > len(allUsers) {
			start = len(allUsers)
		}
		if end > len(allUsers) {
			end = len(allUsers)
		}
		paginatedUsers = allUsers[start:end]
	}

	presentation.SendPaginatedResponse(c, "Users retrieved successfully", paginatedUsers, total, pp.Page, pp.PageSize)
}

// GetUser handles the request to get a specific user by ID
// @Summary Get user by ID
// @Description Get a user's details by their ID
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	// CRITICAL: Extract tenant_id from context (set by auth middleware)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found in context", nil)
		return
	}

	idParam := c.Param("id")

	// Parse user ID
	userID, err := domain.ParseID(idParam)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid user ID format", err)
		return
	}

	// Get user from service
	user, err := h.userService.GetUser(c.Request.Context(), userID)
	if err != nil {
		var notFoundErr *domain.NotFoundError
		if errors.As(err, &notFoundErr) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", nil)
			return
		}

		h.logger.Error("Failed to get user",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: idParam})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve user", err)
		return
	}

	// SECURITY: Verify the user belongs to the same tenant (unless system admin)
	isSystemAdmin := tenantID.(domain.ID).String() == "00000000-0000-0000-0000-000000000001"

	if !isSystemAdmin && user.TenantID != tenantID.(domain.ID).String() {
		h.logger.Warn("Attempted cross-tenant user access",
			domain.Field{Key: "requested_user_id", Value: userID},
			domain.Field{Key: "user_tenant_id", Value: user.TenantID},
			domain.Field{Key: "requester_tenant_id", Value: tenantID})
		presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "User retrieved successfully", user)
}

// ChangePasswordRequest represents the request body for changing password
// @Description Request to change user password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required" example:"oldPassword123"`
	NewPassword     string `json:"new_password" binding:"required,min=6" example:"newSecurePassword456"`
}

// ChangePassword handles PUT /api/v1/users/:id/password
// @Summary Change user password
// @Description Changes the password for an authenticated user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body ChangePasswordRequest true "Current and new password"
// @Success 200 {object} presentation.Response "Password changed successfully"
// @Failure 400 {object} presentation.APIErrorResponse "Invalid request payload"
// @Failure 401 {object} presentation.APIErrorResponse "Unauthorized or incorrect current password"
// @Failure 403 {object} presentation.APIErrorResponse "Cannot change another user's password"
// @Failure 404 {object} presentation.APIErrorResponse "User not found"
// @Failure 500 {object} presentation.APIErrorResponse "Internal server error"
// @Security BearerAuth
// @Router /api/v1/users/{id}/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	// CRITICAL: Extract tenant_id and user_id from context (set by auth middleware)
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found in context", nil)
		return
	}

	authUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found in context", nil)
		return
	}

	idParam := c.Param("id")

	// Parse target user ID
	targetUserID, err := domain.ParseID(idParam)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid user ID format", err)
		return
	}

	// SECURITY: Users can only change their own password
	// Exception: System admins can change any password (future enhancement)
	authUserIDStr, ok := authUserID.(string)
	if !ok {
		// Try domain.ID type
		if authUserIDDomain, ok := authUserID.(domain.ID); ok {
			authUserIDStr = authUserIDDomain.String()
		} else {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Invalid user context", nil)
			return
		}
	}

	if authUserIDStr != targetUserID.String() {
		h.logger.Warn("Attempted to change another user's password",
			domain.Field{Key: "auth_user_id", Value: authUserIDStr},
			domain.Field{Key: "target_user_id", Value: targetUserID.String()})
		presentation.SendErrorResponse(c, http.StatusForbidden, "Cannot change another user's password", nil)
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate new password length
	if len(req.NewPassword) < 6 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "New password must be at least 6 characters", nil)
		return
	}

	// Call the service to change password
	serviceReq := services.ChangePasswordRequest{
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	}

	err = h.userService.ChangePassword(c.Request.Context(), targetUserID, serviceReq)
	if err != nil {
		// Check for specific error types
		var domainErr *domain.DomainError
		if errors.As(err, &domainErr) && domainErr.Type == "invalid_password" {
			presentation.SendErrorResponse(c, http.StatusUnauthorized, "Current password is incorrect", nil)
			return
		}

		var notFoundErr *domain.NotFoundError
		if errors.As(err, &notFoundErr) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", nil)
			return
		}

		h.logger.Error("Failed to change password",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: targetUserID.String()},
			domain.Field{Key: "tenant_id", Value: tenantID})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to change password", err)
		return
	}

	h.logger.Info("Password changed successfully",
		domain.Field{Key: "user_id", Value: targetUserID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID})

	presentation.SendSuccessResponse(c, http.StatusOK, "Password changed successfully", nil)
}

// UpdateUserRequest represents the request body for updating a user
type UpdateUserRequest struct {
	FirstName *string   `json:"first_name,omitempty"`
	LastName  *string   `json:"last_name,omitempty"`
	Phone     *string   `json:"phone,omitempty"`
	Status    *string   `json:"status,omitempty"`
	RoleIDs   []string  `json:"role_ids,omitempty"`
}

// UpdateUser handles PATCH /api/v1/users/:id
// @Summary Update user
// @Description Update user profile, status, and/or role assignments
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param request body UpdateUserRequest true "Fields to update"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /users/{id} [patch]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	// Extract tenant and auth user from context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found in context", nil)
		return
	}

	authUserID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found in context", nil)
		return
	}

	// Parse target user ID
	idParam := c.Param("id")
	targetUserID, err := domain.ParseID(idParam)
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_id", "Invalid user ID format", err)
		return
	}

	// Verify the target user exists and belongs to the same tenant
	existingUser, err := h.userService.GetUser(c.Request.Context(), targetUserID)
	if err != nil {
		var notFoundErr *domain.NotFoundError
		if errors.As(err, &notFoundErr) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve user", err)
		return
	}

	isSystemAdmin := tenantID.(domain.ID).String() == "00000000-0000-0000-0000-000000000001"
	if !isSystemAdmin && existingUser.TenantID != tenantID.(domain.ID).String() {
		presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", nil)
		return
	}

	// Parse request body
	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Update profile and status fields via UserService
	serviceReq := services.UpdateUserRequest{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Phone:     req.Phone,
		Status:    req.Status,
	}

	updatedUser, err := h.userService.UpdateUser(c.Request.Context(), targetUserID, serviceReq)
	if err != nil {
		var notFoundErr *domain.NotFoundError
		if errors.As(err, &notFoundErr) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "User not found", nil)
			return
		}
		var validationErr *domain.ValidationError
		if errors.As(err, &validationErr) {
			presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), nil)
			return
		}
		h.logger.Error("Failed to update user",
			domain.Field{Key: "error", Value: err.Error()},
			domain.Field{Key: "user_id", Value: idParam})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update user", err)
		return
	}

	// Handle role changes if role_ids provided
	if len(req.RoleIDs) > 0 {
		assignedBy, _ := authUserID.(domain.ID)

		// Build a set of desired role IDs
		desiredRoles := make(map[string]bool)
		for _, rid := range req.RoleIDs {
			desiredRoles[rid] = true
		}

		// Remove roles that are no longer desired
		for _, existingRole := range existingUser.Roles {
			if !desiredRoles[existingRole.ID] {
				parsedID, err := domain.ParseID(existingRole.ID)
				if err == nil {
					if err := h.roleService.RemoveRole(c.Request.Context(), targetUserID, parsedID, assignedBy); err != nil {
						h.logger.Error("Failed to remove role",
							domain.Field{Key: "error", Value: err.Error()},
							domain.Field{Key: "role_id", Value: existingRole.ID})
					}
				}
			}
		}

		// Assign new roles (skip already-assigned ones)
		existingRoleSet := make(map[string]bool)
		for _, existingRole := range existingUser.Roles {
			existingRoleSet[existingRole.ID] = true
		}

		for i, rid := range req.RoleIDs {
			if existingRoleSet[rid] {
				continue
			}
			roleID, err := domain.ParseID(rid)
			if err != nil {
				presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid role ID: "+rid, err)
				return
			}
			assignReq := services.AssignRoleRequest{
				UserID:       targetUserID,
				RoleID:       roleID,
				SetAsPrimary: i == 0,
				AssignedBy:   assignedBy,
			}
			if err := h.roleService.AssignRole(c.Request.Context(), assignReq); err != nil {
				h.logger.Error("Failed to assign role",
					domain.Field{Key: "error", Value: err.Error()},
					domain.Field{Key: "role_id", Value: rid})
				presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to assign role", err)
				return
			}
		}

		// Re-fetch user to get updated roles
		updatedUser, err = h.userService.GetUser(c.Request.Context(), targetUserID)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve updated user", err)
			return
		}
	}

	h.logger.Info("User updated successfully",
		domain.Field{Key: "user_id", Value: targetUserID.String()},
		domain.Field{Key: "tenant_id", Value: tenantID})

	presentation.SendSuccessResponse(c, http.StatusOK, "User updated successfully", updatedUser)
}
