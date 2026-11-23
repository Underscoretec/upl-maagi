package handlers

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// FileServiceInterface defines the interface for file service operations
type FileServiceInterface interface {
	GetFile(ctx context.Context, fileID domain.ID) (*fileDomain.File, error)
	DownloadFile(ctx context.Context, fileID domain.ID) (io.ReadCloser, error)
	GetFileByPath(ctx context.Context, storagePath string) (*fileDomain.File, error)
	GetFileURL(ctx context.Context, fileID domain.ID, expiry time.Duration) (string, error)
}

// FileServiceAdapter adapts the concrete FileService to the interface
type FileServiceAdapter struct {
	service *services.FileService
}

// NewFileServiceAdapter creates a new adapter for FileService
func NewFileServiceAdapter(service *services.FileService) FileServiceInterface {
	return &FileServiceAdapter{service: service}
}

func (a *FileServiceAdapter) GetFile(ctx context.Context, fileID domain.ID) (*fileDomain.File, error) {
	return a.service.GetFile(ctx, fileID)
}

func (a *FileServiceAdapter) DownloadFile(ctx context.Context, fileID domain.ID) (io.ReadCloser, error) {
	return a.service.DownloadFile(ctx, fileID)
}

func (a *FileServiceAdapter) GetFileByPath(ctx context.Context, storagePath string) (*fileDomain.File, error) {
	return a.service.GetFileByPath(ctx, storagePath)
}

func (a *FileServiceAdapter) GetFileURL(ctx context.Context, fileID domain.ID, expiry time.Duration) (string, error) {
	return a.service.GetFileURL(ctx, fileID, expiry)
}

// FileServingHandler handles file serving operations with CDN support
type FileServingHandler struct {
	fileService FileServiceInterface
	cdnConfig   CDNConfig
	logger      domain.Logger
}

// CDNConfig represents CDN configuration
type CDNConfig struct {
	Enabled     bool   `json:"enabled"`
	BaseURL     string `json:"base_url"`      // e.g., "https://cdn.maagi.com"
	PublicPath  string `json:"public_path"`   // e.g., "/files"
	CacheMaxAge int    `json:"cache_max_age"` // Cache max age in seconds
}

// NewFileServingHandler creates a new file serving handler
func NewFileServingHandler(
	fileService FileServiceInterface,
	cdnConfig CDNConfig,
	logger domain.Logger,
) *FileServingHandler {
	return &FileServingHandler{
		fileService: fileService,
		cdnConfig:   cdnConfig,
		logger:      logger,
	}
}

// ServeFile serves a file by ID with proper caching headers and CDN support
func (h *FileServingHandler) ServeFile(c *gin.Context) {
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

	// Get file metadata
	file, err := h.fileService.GetFile(c.Request.Context(), id)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		h.logError("Failed to get file metadata", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Check if file is public or user has access
	if !file.IsPublic {
		// For private files, check authentication and permissions
		if !h.checkFileAccess(c, file) {
			return
		}
	}

	// Handle CDN redirect for public files
	if file.IsPublic && h.cdnConfig.Enabled {
		cdnURL := h.buildCDNURL(file.StorageURL)
		c.Redirect(http.StatusMovedPermanently, cdnURL)
		return
	}

	// Check for conditional requests (ETag, If-Modified-Since)
	if h.handleConditionalRequest(c, file) {
		return
	}

	// Set caching headers
	h.setCacheHeaders(c, file)

	// Get file content
	fileReader, err := h.fileService.DownloadFile(c.Request.Context(), file.ID)
	if err != nil {
		h.logError("Failed to download file content", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file content", nil)
		return
	}
	defer fileReader.Close()

	// Set response headers
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", file.OriginalName))
	c.Header("Transfer-Encoding", "chunked")

	// Stream the file content
	c.Status(http.StatusOK)
	c.Writer.Flush()
	io.Copy(c.Writer, fileReader)
}

// ServePublicFile serves public files directly with CDN support
func (h *FileServingHandler) ServePublicFile(c *gin.Context) {
	// Extract file path from URL
	filePath := c.Param("filepath")
	if filePath == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file path is required", nil)
		return
	}

	// Get file by storage path
	file, err := h.fileService.GetFileByPath(c.Request.Context(), filePath)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		h.logError("Failed to get file by path", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Ensure file is public
	if !file.IsPublic {
		presentation.SendErrorResponse(c, http.StatusForbidden, "file is not publicly accessible", nil)
		return
	}

	// Handle conditional requests
	if h.handleConditionalRequest(c, file) {
		return
	}

	// Set caching headers for public files (longer cache)
	h.setPublicCacheHeaders(c, file)

	// Get and serve file content
	h.serveFileContent(c, file)
}

// GetSignedURL generates a temporary signed URL for private file access
func (h *FileServingHandler) GetSignedURL(c *gin.Context) {
	fileID := c.Param("fileId")
	if fileID == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file ID is required", nil)
		return
	}

	// Parse expiry duration (default: 1 hour)
	expiryStr := c.DefaultQuery("expires_in", "3600") // 1 hour default
	expirySeconds, err := strconv.Atoi(expiryStr)
	if err != nil || expirySeconds <= 0 || expirySeconds > 86400 { // Max 24 hours
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid expiry duration (max 86400 seconds)", nil)
		return
	}

	expiry := time.Duration(expirySeconds) * time.Second

	// Parse file ID
	id, err := domain.ParseID(fileID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID format", nil)
		return
	}

	// Get file metadata
	file, err := h.fileService.GetFile(c.Request.Context(), id)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		h.logError("Failed to get file metadata", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Check access permissions
	if !h.checkFileAccess(c, file) {
		return
	}

	// Generate signed URL
	signedURL, err := h.fileService.GetFileURL(c.Request.Context(), file.ID, expiry)
	if err != nil {
		h.logError("Failed to generate signed URL", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to generate access URL", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", map[string]interface{}{
		"signed_url": signedURL,
		"expires_at": time.Now().Add(expiry).Unix(),
		"expires_in": expirySeconds,
	})
}

// ServeThumbnail serves image thumbnails with CDN support
func (h *FileServingHandler) ServeThumbnail(c *gin.Context) {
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

	// Get file metadata
	file, err := h.fileService.GetFile(c.Request.Context(), id)
	if err != nil {
		if _, ok := err.(*domain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		h.logError("Failed to get file metadata", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Ensure it's an image with a thumbnail
	if !file.IsImage() || file.ThumbnailURL == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "thumbnail not available", nil)
		return
	}

	// Check access permissions
	if !file.IsPublic && !h.checkFileAccess(c, file) {
		return
	}

	// Handle CDN redirect for public thumbnails
	if file.IsPublic && h.cdnConfig.Enabled {
		cdnURL := h.buildCDNURL(*file.ThumbnailURL)
		c.Redirect(http.StatusMovedPermanently, cdnURL)
		return
	}

	// Set aggressive caching for thumbnails
	h.setThumbnailCacheHeaders(c, file)

	// Redirect to thumbnail URL (for now - could serve directly in future)
	c.Redirect(http.StatusFound, *file.ThumbnailURL)
}

// checkFileAccess checks if the current user has access to the file
func (h *FileServingHandler) checkFileAccess(c *gin.Context, file *fileDomain.File) bool {
	// If file is public, allow access
	if file.IsPublic {
		return true
	}

	// Check for signed URL token
	token := c.Query("token")
	if token != "" {
		// Validate signed URL token (implement token validation logic)
		if h.validateSignedToken(token, file.ID.String()) {
			return true
		}
	}

	// Check for authenticated user (this would need to be implemented based on your auth system)
	// For now, just check if Authorization header exists
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return false
	}

	// TODO: Implement proper user authentication and authorization check
	// This would involve checking if the user has permission to access this specific file
	// based on tenant ID, ownership, or role-based permissions

	return true // Placeholder - implement proper access control
}

// handleConditionalRequest handles conditional requests (ETag, If-Modified-Since)
func (h *FileServingHandler) handleConditionalRequest(c *gin.Context, file *fileDomain.File) bool {
	// Generate ETag based on file ID and modified time
	etag := fmt.Sprintf(`"%s-%d"`, file.ID.String(), file.UpdatedAt.Unix())

	// Check If-None-Match header
	if match := c.GetHeader("If-None-Match"); match != "" {
		if match == etag {
			c.Header("ETag", etag)
			c.Status(http.StatusNotModified)
			return true
		}
	}

	// Check If-Modified-Since header
	if modifiedSince := c.GetHeader("If-Modified-Since"); modifiedSince != "" {
		if t, err := time.Parse(time.RFC1123, modifiedSince); err == nil {
			if file.UpdatedAt.Before(t) || file.UpdatedAt.Equal(t) {
				c.Status(http.StatusNotModified)
				return true
			}
		}
	}

	return false
}

// setCacheHeaders sets appropriate caching headers
func (h *FileServingHandler) setCacheHeaders(c *gin.Context, file *fileDomain.File) {
	etag := fmt.Sprintf(`"%s-%d"`, file.ID.String(), file.UpdatedAt.Unix())
	c.Header("ETag", etag)
	c.Header("Last-Modified", file.UpdatedAt.Format(time.RFC1123))

	// Set cache control based on file publicity
	if file.IsPublic {
		c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", h.cdnConfig.CacheMaxAge))
	} else {
		c.Header("Cache-Control", "private, max-age=300") // 5 minutes for private files
	}
}

// setPublicCacheHeaders sets aggressive caching headers for public files
func (h *FileServingHandler) setPublicCacheHeaders(c *gin.Context, file *fileDomain.File) {
	etag := fmt.Sprintf(`"%s-%d"`, file.ID.String(), file.UpdatedAt.Unix())
	c.Header("ETag", etag)
	c.Header("Last-Modified", file.UpdatedAt.Format(time.RFC1123))
	c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d, immutable", h.cdnConfig.CacheMaxAge))

	// Set expiry date
	expires := time.Now().Add(time.Duration(h.cdnConfig.CacheMaxAge) * time.Second)
	c.Header("Expires", expires.Format(time.RFC1123))
}

// setThumbnailCacheHeaders sets very aggressive caching for thumbnails
func (h *FileServingHandler) setThumbnailCacheHeaders(c *gin.Context, file *fileDomain.File) {
	etag := fmt.Sprintf(`"thumb-%s-%d"`, file.ID.String(), file.UpdatedAt.Unix())
	c.Header("ETag", etag)
	c.Header("Last-Modified", file.UpdatedAt.Format(time.RFC1123))
	c.Header("Cache-Control", "public, max-age=31536000, immutable") // 1 year

	expires := time.Now().Add(365 * 24 * time.Hour) // 1 year
	c.Header("Expires", expires.Format(time.RFC1123))
}

// buildCDNURL builds a CDN URL for a storage URL
func (h *FileServingHandler) buildCDNURL(storageURL string) string {
	if !h.cdnConfig.Enabled || h.cdnConfig.BaseURL == "" {
		return storageURL
	}

	// Extract the file path from storage URL
	// This assumes storage URLs follow a pattern like: /files/bucket/path/file.ext
	if strings.Contains(storageURL, h.cdnConfig.PublicPath) {
		// Replace the base with CDN base
		return strings.Replace(storageURL, h.cdnConfig.PublicPath, h.cdnConfig.BaseURL+h.cdnConfig.PublicPath, 1)
	}

	return storageURL
}

// serveFileContent serves the actual file content
func (h *FileServingHandler) serveFileContent(c *gin.Context, file *fileDomain.File) {
	// Get file content
	fileReader, err := h.fileService.DownloadFile(c.Request.Context(), file.ID)
	if err != nil {
		h.logError("Failed to download file content", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file content", nil)
		return
	}
	defer fileReader.Close()

	// Set response headers
	c.Header("Content-Type", file.MimeType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", file.OriginalName))
	c.Header("Transfer-Encoding", "chunked")

	// Stream the file content
	c.Status(http.StatusOK)
	c.Writer.Flush()
	io.Copy(c.Writer, fileReader)
}

// validateSignedToken validates a signed URL token
func (h *FileServingHandler) validateSignedToken(token, fileID string) bool {
	// TODO: Implement proper JWT or HMAC-based token validation
	// This is a placeholder implementation
	return len(token) > 10 // Basic validation
}

// logError logs an error with context
func (h *FileServingHandler) logError(message string, err error) {
	if h.logger != nil {
		h.logger.Error(message, domain.Field{Key: "error", Value: err.Error()})
	}
}
