package handlers

import (
	"net/http"

	"maagi/internal/modules/tenant/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// SystemAdminHandler handles system admin migration HTTP requests
type SystemAdminHandler struct {
	migrationService *services.SystemAdminMigrationService
	logger           domain.Logger
}

// NewSystemAdminHandler creates a new system admin handler
func NewSystemAdminHandler(
	migrationService *services.SystemAdminMigrationService,
	logger domain.Logger,
) *SystemAdminHandler {
	return &SystemAdminHandler{
		migrationService: migrationService,
		logger:           logger,
	}
}

// MigrateSystemAdmins handles POST /api/v1/admin/migrate-system-admins
func (h *SystemAdminHandler) MigrateSystemAdmins(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user ID from authenticated context
	userIDStr, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Get user roles from context (set by auth middleware)
	rolesInterface, exists := c.Get("roles")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusForbidden, "insufficient permissions", nil)
		return
	}

	// Check if user has system admin role
	roles, ok := rolesInterface.([]string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "invalid role data", nil)
		return
	}

	hasSystemAdmin := false
	for _, role := range roles {
		if role == "System Admin" || role == "system_admin" {
			hasSystemAdmin = true
			break
		}
	}

	if !hasSystemAdmin {
		h.logger.Warn("Non-admin user attempted system admin migration",
			domain.Field{Key: "user_id", Value: userIDStr})
		presentation.SendErrorResponse(c, http.StatusForbidden, "only system administrators can perform this operation", nil)
		return
	}

	h.logger.Info("System admin migration requested",
		domain.Field{Key: "user_id", Value: userIDStr})

	// Execute migration
	result, err := h.migrationService.MigrateSystemAdmins(ctx)
	if err != nil {
		h.logger.Error("System admin migration failed",
			domain.Field{Key: "user_id", Value: userIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to migrate system admins", err)
		return
	}

	h.logger.Info("System admin migration completed successfully",
		domain.Field{Key: "user_id", Value: userIDStr},
		domain.Field{Key: "total", Value: result.TotalSystemAdmins},
		domain.Field{Key: "migrated", Value: result.MigratedCount},
		domain.Field{Key: "skipped", Value: result.SkippedCount},
		domain.Field{Key: "errors", Value: result.ErrorCount})

	presentation.SendSuccessResponse(c, http.StatusOK, "System admin migration completed", result)
}

// GetMigrationStatus handles GET /api/v1/admin/migration-status
func (h *SystemAdminHandler) GetMigrationStatus(c *gin.Context) {
	ctx := c.Request.Context()

	// Get user ID from authenticated context
	userIDStr, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Get user roles from context
	rolesInterface, exists := c.Get("roles")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusForbidden, "insufficient permissions", nil)
		return
	}

	// Check if user has system admin role
	roles, ok := rolesInterface.([]string)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "invalid role data", nil)
		return
	}

	hasSystemAdmin := false
	for _, role := range roles {
		if role == "System Admin" || role == "system_admin" {
			hasSystemAdmin = true
			break
		}
	}

	if !hasSystemAdmin {
		h.logger.Warn("Non-admin user attempted to check migration status",
			domain.Field{Key: "user_id", Value: userIDStr})
		presentation.SendErrorResponse(c, http.StatusForbidden, "only system administrators can view migration status", nil)
		return
	}

	// Get migration status
	status, err := h.migrationService.GetMigrationStatus(ctx)
	if err != nil {
		h.logger.Error("Failed to get migration status",
			domain.Field{Key: "user_id", Value: userIDStr},
			domain.Field{Key: "error", Value: err.Error()})

		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to get migration status", err)
		return
	}

	h.logger.Info("Migration status retrieved",
		domain.Field{Key: "user_id", Value: userIDStr},
		domain.Field{Key: "total", Value: status.TotalSystemAdmins},
		domain.Field{Key: "needs_migration", Value: status.NeedsMigration})

	presentation.SendSuccessResponse(c, http.StatusOK, "Migration status retrieved successfully", status)
}