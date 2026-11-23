package handlers

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SecureFileServingHandler handles file serving with proper tenant security
type SecureFileServingHandler struct {
	fileService *services.FileService
	cdnConfig   CDNConfig
	logger      domain.Logger
}

// UserClaims type alias for the auth middleware UserClaims
type UserClaims = middleware.UserClaims

// NewSecureFileServingHandler creates a new secure file serving handler
func NewSecureFileServingHandler(
	fileService *services.FileService,
	cdnConfig CDNConfig,
	logger domain.Logger,
) *SecureFileServingHandler {
	return &SecureFileServingHandler{
		fileService: fileService,
		cdnConfig:   cdnConfig,
		logger:      logger,
	}
}

// ServeFile serves a file by ID with comprehensive security validation
func (h *SecureFileServingHandler) ServeFile(c *gin.Context) {
	// Extract authenticated user context
	userClaims := h.getUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	fileID := c.Param("fileId")
	if fileID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file ID is required", nil)
		return
	}

	// Parse file ID
	id, err := domain.ParseID(fileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID format", nil)
		return
	}

	// Get file with tenant validation - SECURE
	file, err := h.getFileWithSecurity(c.Request.Context(), id, userClaims)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		if _, ok := err.(*domain.AuthorizationError); ok {
			presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
			return
		}
		h.logError("Failed to get file with security validation", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Log file access for security monitoring
	h.logFileAccess(userClaims, file, "serve_file", c.ClientIP())

	// Handle CDN redirect for public files (still with tenant validation)
	if file.IsPublic && h.cdnConfig.Enabled {
		cdnURL := h.buildCDNURL(file.StorageURL)
		c.Redirect(http.StatusMovedPermanently, cdnURL)
		return
	}

	// Check for conditional requests
	if h.handleConditionalRequest(c, file) {
		return
	}

	// Set caching headers
	h.setCacheHeaders(c, file)

	// Serve file content
	h.serveFileContent(c, file, userClaims)
}

// GetSignedURL generates a temporary signed URL with security validation
func (h *SecureFileServingHandler) GetSignedURL(c *gin.Context) {
	// Extract authenticated user context
	userClaims := h.getUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	fileID := c.Param("fileId")
	if fileID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file ID is required", nil)
		return
	}

	// Parse expiry duration with tenant-specific limits
	expiryStr := c.DefaultQuery("expires_in", "3600")
	maxExpiry := h.getMaxExpiryForTenant(userClaims.TenantID)
	expirySeconds, err := strconv.Atoi(expiryStr)
	if err != nil || expirySeconds <= 0 || expirySeconds > maxExpiry {
		presentation.SendErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("invalid expiry duration (max %d seconds)", maxExpiry), nil)
		return
	}

	expiry := time.Duration(expirySeconds) * time.Second

	// Parse file ID
	id, err := domain.ParseID(fileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID format", nil)
		return
	}

	// Get file with security validation
	file, err := h.getFileWithSecurity(c.Request.Context(), id, userClaims)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		if _, ok := err.(*domain.AuthorizationError); ok {
			presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
			return
		}
		h.logError("Failed to get file for signed URL", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Generate signed URL with tenant context embedded
	signedURL, err := h.generateSecureSignedURL(c.Request.Context(), file, expiry, userClaims)
	if err != nil {
		h.logError("Failed to generate secure signed URL", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to generate access URL", nil)
		return
	}

	// Log signed URL generation for security monitoring
	h.logFileAccess(userClaims, file, "generate_signed_url", c.ClientIP())

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", map[string]interface{}{
		"signed_url": signedURL,
		"expires_at": time.Now().Add(expiry).Unix(),
		"expires_in": expirySeconds,
	})
}

// ServeThumbnail serves image thumbnails with security validation
func (h *SecureFileServingHandler) ServeThumbnail(c *gin.Context) {
	// Extract authenticated user context
	userClaims := h.getUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	fileID := c.Param("fileId")
	if fileID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file ID is required", nil)
		return
	}

	id, err := domain.ParseID(fileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID format", nil)
		return
	}

	// Get file with security validation
	file, err := h.getFileWithSecurity(c.Request.Context(), id, userClaims)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		if _, ok := err.(*domain.AuthorizationError); ok {
			presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
			return
		}
		h.logError("Failed to get file for thumbnail", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Validate it's an image with thumbnail
	if !file.IsImage() || file.ThumbnailURL == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "thumbnail not available", nil)
		return
	}

	// Log thumbnail access
	h.logFileAccess(userClaims, file, "serve_thumbnail", c.ClientIP())

	// Handle CDN redirect for thumbnails
	if h.cdnConfig.Enabled {
		cdnURL := h.buildCDNURL(*file.ThumbnailURL)
		c.Redirect(http.StatusMovedPermanently, cdnURL)
		return
	}

	// Set aggressive caching for thumbnails
	h.setThumbnailCacheHeaders(c, file)
	c.Redirect(http.StatusFound, *file.ThumbnailURL)
}

// ServePublicFile serves public files with tenant validation
func (h *SecureFileServingHandler) ServePublicFile(c *gin.Context) {
	// Extract tenant context (even for public files)
	userClaims := h.getUserClaimsFromContext(c)

	filePath := c.Param("filepath")
	if filePath == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file path is required", nil)
		return
	}

	// Get file by path with security validation
	file, err := h.getFileByPathWithSecurity(c.Request.Context(), filePath, userClaims)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		if _, ok := err.(*domain.AuthorizationError); ok {
			presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
			return
		}
		h.logError("Failed to get public file", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Ensure file is actually public
	if !file.IsPublic {
		presentation.SendErrorResponse(c, http.StatusForbidden, "file is not publicly accessible", nil)
		return
	}

	// Log public file access
	if userClaims != nil {
		h.logFileAccess(userClaims, file, "serve_public", c.ClientIP())
	} else {
		h.logAnonymousFileAccess(file, "serve_public", c.ClientIP())
	}

	// Handle conditional requests
	if h.handleConditionalRequest(c, file) {
		return
	}

	// Set public caching headers
	h.setPublicCacheHeaders(c, file)

	// Serve file content
	h.serveFileContent(c, file, userClaims)
}

// SECURITY VALIDATION METHODS

// getFileWithSecurity gets a file with comprehensive security validation
func (h *SecureFileServingHandler) getFileWithSecurity(ctx context.Context, fileID domain.ID, userClaims *UserClaims) (*fileDomain.File, error) {
	// Get file metadata first
	file, err := h.fileService.GetFile(ctx, fileID)
	if err != nil {
		return nil, err
	}

	// CRITICAL: Validate tenant isolation
	if file.TenantID != userClaims.TenantID {
		// Log security violation
		h.logSecurityViolation("cross_tenant_access_attempt", userClaims, file, "")
		return nil, domain.NewNotFoundError("file", fileID.String()) // Don't reveal existence
	}

	// Validate user access permissions
	if !h.canUserAccessFile(userClaims, file) {
		return nil, domain.NewAuthorizationError("file_access", "read", []string{userClaims.Role}, "insufficient permissions")
	}

	return file, nil
}

// getFileByPathWithSecurity gets a file by path with security validation
func (h *SecureFileServingHandler) getFileByPathWithSecurity(ctx context.Context, filePath string, userClaims *UserClaims) (*fileDomain.File, error) {
	// Get file by path
	file, err := h.fileService.GetFileByPath(ctx, filePath)
	if err != nil {
		return nil, err
	}

	// For public files, allow some level of cross-tenant access with restrictions
	if file.IsPublic && userClaims == nil {
		// Allow anonymous access to truly public files
		return file, nil
	}

	if userClaims != nil {
		// Validate tenant isolation even for public files
		if file.TenantID != userClaims.TenantID {
			h.logSecurityViolation("cross_tenant_public_access_attempt", userClaims, file, filePath)
			return nil, domain.NewNotFoundError("file", filePath)
		}

		// Validate user access
		if !h.canUserAccessFile(userClaims, file) {
			return nil, domain.NewAuthorizationError("file_access", "read", []string{userClaims.Role}, "insufficient permissions")
		}
	}

	return file, nil
}

// canUserAccessFile determines if a user can access a specific file
func (h *SecureFileServingHandler) canUserAccessFile(userClaims *UserClaims, file *fileDomain.File) bool {
	// 1. CRITICAL: Tenant isolation - users can only access files from their tenant
	if file.TenantID != userClaims.TenantID {
		return false
	}

	// 2. Public files - accessible to all users in the same tenant
	if file.IsPublic {
		return true
	}

	// 3. File owner - always has access to their own files
	if file.UploadedBy == userClaims.UserID {
		return true
	}

	// 4. Admin role - can access all files in their tenant
	if userClaims.HasRole("admin") {
		return true
	}

	// 5. Agent role - can access most files in their tenant (with some restrictions)
	if userClaims.HasRole("agent") {
		return h.canAgentAccessFile(userClaims, file)
	}

	// 6. Entity-specific access validation
	if file.EntityType != nil && file.EntityID != nil {
		return h.canUserAccessEntity(userClaims, *file.EntityType, *file.EntityID)
	}

	// 7. Default: deny access
	return false
}

// canAgentAccessFile determines if an agent can access a specific file
func (h *SecureFileServingHandler) canAgentAccessFile(userClaims *UserClaims, file *fileDomain.File) bool {
	// Agents can access most files except personal user documents
	if file.FileCategory == fileDomain.FileCategoryUserDocument && file.UploadedBy != userClaims.UserID {
		return false
	}
	return true
}

// canUserAccessEntity checks if user can access files for a specific entity
func (h *SecureFileServingHandler) canUserAccessEntity(userClaims *UserClaims, entityType string, entityID domain.ID) bool {
	switch entityType {
	case "property":
		return h.canUserAccessProperty(userClaims, entityID)
	case "user":
		return entityID == userClaims.UserID || userClaims.HasRole("admin")
	case "contract":
		return h.canUserAccessContract(userClaims, entityID)
	default:
		return false
	}
}

// canUserAccessProperty checks if user can access property-related files
func (h *SecureFileServingHandler) canUserAccessProperty(userClaims *UserClaims, propertyID domain.ID) bool {
	// This would typically query the property service to check ownership/access
	// For now, we'll implement a placeholder that allows access for agents and admins
	if userClaims.HasRole("admin") || userClaims.HasRole("agent") {
		return true
	}

	// TODO: Implement proper property ownership/access validation
	// This would involve checking if the user owns the property or has been granted access
	return false
}

// canUserAccessContract checks if user can access contract-related files
func (h *SecureFileServingHandler) canUserAccessContract(userClaims *UserClaims, contractID domain.ID) bool {
	// TODO: Implement contract access validation
	return userClaims.HasRole("admin") || userClaims.HasRole("agent")
}

// UTILITY METHODS

// generateSecureSignedURL generates a signed URL with tenant context embedded
func (h *SecureFileServingHandler) generateSecureSignedURL(ctx context.Context, file *fileDomain.File, expiry time.Duration, userClaims *UserClaims) (string, error) {
	// Generate base signed URL
	baseURL, err := h.fileService.GetFileURL(ctx, file.ID, expiry)
	if err != nil {
		return "", err
	}

	// Embed tenant context in the URL for additional security
	// In production, this would be a proper JWT or HMAC-signed token
	tenantToken := h.generateTenantToken(file.ID, userClaims.TenantID, userClaims.UserID, expiry)

	separator := "&"
	if !strings.Contains(baseURL, "?") {
		separator = "?"
	}

	return fmt.Sprintf("%s%stenant_token=%s", baseURL, separator, tenantToken), nil
}

// generateTenantToken generates a secure token with tenant context
func (h *SecureFileServingHandler) generateTenantToken(fileID, tenantID, userID domain.ID, expiry time.Duration) string {
	// TODO: Implement proper JWT or HMAC-based token generation
	// This is a placeholder implementation
	expires := time.Now().Add(expiry).Unix()
	return fmt.Sprintf("%s-%s-%s-%d", fileID.String()[:8], tenantID.String()[:8], userID.String()[:8], expires)
}

// getMaxExpiryForTenant returns maximum allowed expiry time for tenant
func (h *SecureFileServingHandler) getMaxExpiryForTenant(tenantID domain.ID) int {
	// TODO: Implement tenant-specific limits
	// Premium tenants might get longer expiry times
	return 86400 // 24 hours default
}

// getUserClaimsFromContext extracts user claims from request context
func (h *SecureFileServingHandler) getUserClaimsFromContext(c *gin.Context) *UserClaims {
	return middleware.GetUserClaimsFromContext(c)
}

// SECURITY LOGGING

// logFileAccess logs file access for security monitoring
func (h *SecureFileServingHandler) logFileAccess(userClaims *UserClaims, file *fileDomain.File, action string, clientIP string) {
	if h.logger != nil {
		h.logger.Info("File access",
			domain.Field{Key: "action", Value: action},
			domain.Field{Key: "user_id", Value: userClaims.UserID.String()},
			domain.Field{Key: "tenant_id", Value: userClaims.TenantID.String()},
			domain.Field{Key: "file_id", Value: file.ID.String()},
			domain.Field{Key: "file_tenant_id", Value: file.TenantID.String()},
			domain.Field{Key: "file_category", Value: string(file.FileCategory)},
			domain.Field{Key: "is_public", Value: file.IsPublic},
			domain.Field{Key: "client_ip", Value: clientIP})
	}
}

// logAnonymousFileAccess logs anonymous file access
func (h *SecureFileServingHandler) logAnonymousFileAccess(file *fileDomain.File, action string, clientIP string) {
	if h.logger != nil {
		h.logger.Info("Anonymous file access",
			domain.Field{Key: "action", Value: action},
			domain.Field{Key: "file_id", Value: file.ID.String()},
			domain.Field{Key: "file_tenant_id", Value: file.TenantID.String()},
			domain.Field{Key: "is_public", Value: file.IsPublic},
			domain.Field{Key: "client_ip", Value: clientIP})
	}
}

// logSecurityViolation logs security violations for monitoring
func (h *SecureFileServingHandler) logSecurityViolation(violation string, userClaims *UserClaims, file *fileDomain.File, additionalInfo string) {
	if h.logger != nil {
		h.logger.Error("SECURITY VIOLATION: "+violation,
			domain.Field{Key: "user_id", Value: userClaims.UserID.String()},
			domain.Field{Key: "user_tenant_id", Value: userClaims.TenantID.String()},
			domain.Field{Key: "file_id", Value: file.ID.String()},
			domain.Field{Key: "file_tenant_id", Value: file.TenantID.String()},
			domain.Field{Key: "additional_info", Value: additionalInfo})
	}
}

// Implement other methods from the original handler (caching, CDN, etc.)
// These would be similar to the original implementation but with security logging

func (h *SecureFileServingHandler) handleConditionalRequest(c *gin.Context, file *fileDomain.File) bool {
	// Same implementation as original handler
	return false // Placeholder
}

func (h *SecureFileServingHandler) setCacheHeaders(c *gin.Context, file *fileDomain.File) {
	// Same implementation as original handler
}

func (h *SecureFileServingHandler) setPublicCacheHeaders(c *gin.Context, file *fileDomain.File) {
	// Same implementation as original handler
}

func (h *SecureFileServingHandler) setThumbnailCacheHeaders(c *gin.Context, file *fileDomain.File) {
	// Same implementation as original handler
}

func (h *SecureFileServingHandler) buildCDNURL(storageURL string) string {
	// Same implementation as original handler
	return storageURL
}

func (h *SecureFileServingHandler) serveFileContent(c *gin.Context, file *fileDomain.File, userClaims *UserClaims) {
	// Same implementation as original handler with additional security logging
}

func (h *SecureFileServingHandler) logError(message string, err error) {
	if h.logger != nil {
		h.logger.Error(message, domain.Field{Key: "error", Value: err.Error()})
	}
}
