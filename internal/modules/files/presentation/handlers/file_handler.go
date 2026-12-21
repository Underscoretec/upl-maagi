package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/files/application/services"
	"maagi/internal/modules/files/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// FileHandler handles HTTP requests for file operations
type FileHandler struct {
	fileService *services.FileService
	logger      sharedDomain.Logger
}

// NewFileHandler creates a new file handler
func NewFileHandler(fileService *services.FileService, logger sharedDomain.Logger) *FileHandler {
	return &FileHandler{
		fileService: fileService,
		logger:      logger,
	}
}

// UploadFile handles file upload requests
func (h *FileHandler) UploadFile(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse multipart form
	err := c.Request.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "failed to parse form data", nil)
		return
	}

	// Get file from form
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file is required", nil)
		return
	}
	defer file.Close()

	// Parse request parameters
	category := c.PostForm("category")
	if category == "" {
		category = string(domain.FileCategoryOther)
	}

	entityType := c.PostForm("entity_type")
	var entityID *sharedDomain.ID
	if entityIDStr := c.PostForm("entity_id"); entityIDStr != "" {
		if parsedID, err := sharedDomain.ParseID(entityIDStr); err == nil {
			entityID = &parsedID
		} else {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid entity_id format", nil)
			return
		}
	}

	isPublic := c.PostForm("is_public") == "true"
	processImage := c.PostForm("process_image") == "true"
	bucketName := c.PostForm("bucket")

	// Create upload request
	req := services.UploadFileRequest{
		FileName:     header.Filename,
		Content:      file,
		ContentType:  header.Header.Get("Content-Type"),
		FileSize:     header.Size,
		Category:     domain.FileCategory(category),
		EntityType:   entityType,
		EntityID:     entityID,
		UploadedBy:   userClaims.UserID,
		TenantID:     userClaims.TenantID,
		IsPublic:     isPublic,
		BucketName:   bucketName,
		ProcessImage: processImage,
	}

	// Upload file
	result, err := h.fileService.UploadFile(c.Request.Context(), req)
	if err != nil {
		if validationErr, ok := err.(*sharedDomain.ValidationError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, validationErr.Error(), nil)
			return
		}

		if errors.Is(err, domain.ErrStorageQuotaExceeded) {
			presentation.SendErrorResponseWithCode(c, http.StatusRequestEntityTooLarge,
				"entitlement.storage_quota_exceeded", "Storage limit for your plan has been reached.", nil)
			return
		}

		h.logError("Failed to upload file", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to upload file", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "File uploaded successfully", map[string]interface{}{
		"file":          result.File,
		"thumbnail_url": result.ThumbnailURL,
	})
}

// GetFile retrieves a file by ID
func (h *FileHandler) GetFile(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := sharedDomain.ParseID(fileIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID", nil)
		return
	}

	// Get file
	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}

		h.logError("Failed to get file", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Check access permissions
	if file.TenantID != userClaims.TenantID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", map[string]interface{}{"file": file})
}

// GetFileURL gets a URL for accessing a file
func (h *FileHandler) GetFileURL(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := sharedDomain.ParseID(fileIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID", nil)
		return
	}

	// Parse expiry duration (default 1 hour)
	expiry := time.Hour
	if expiryStr := c.Query("expiry"); expiryStr != "" {
		if expiryMinutes, err := strconv.Atoi(expiryStr); err == nil {
			expiry = time.Duration(expiryMinutes) * time.Minute
		}
	}

	// Get file URL
	url, err := h.fileService.GetFileURL(c.Request.Context(), fileID, expiry)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}

		h.logError("Failed to get file URL", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to generate file URL", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", map[string]interface{}{
		"url":        url,
		"expires_in": int(expiry.Seconds()),
	})
}

// DeleteFile deletes a file
func (h *FileHandler) DeleteFile(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := sharedDomain.ParseID(fileIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID", nil)
		return
	}

	// First get the file to check permissions
	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}

		h.logError("Failed to get file for deletion", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Check access permissions
	if file.TenantID != userClaims.TenantID {
		presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
		return
	}

	// Only the uploader or admin can delete the file
	if file.UploadedBy != userClaims.UserID && !userClaims.HasRole("admin") {
		presentation.SendErrorResponse(c, http.StatusForbidden, "insufficient permissions to delete file", nil)
		return
	}

	// Delete file
	err = h.fileService.DeleteFile(c.Request.Context(), fileID)
	if err != nil {
		h.logError("Failed to delete file", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to delete file", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "File deleted successfully", nil)
}

// listFilesResponse is one page of the tenant's files and the total matching
// the search.
type listFilesResponse struct {
	Files  []*domain.File `json:"files"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

// ListFiles handles GET /api/v1/files: one page of the tenant's files (the
// documents hub), searched, filtered and sorted server-side.
//
//	limit, offset          page (limit at most 200, default 50)
//	q                      search on the name and the person, property and lease
//	type                   rent_notices, invoices, receipts, statements or other
//	                       (repeatable: any of them)
//	exclude_type           files that are none of these (repeatable)
//	entity_type, entity_id one entity's files
//	sort                   date (default), name or size
//	order                  desc (default) or asc
func (h *FileHandler) ListFiles(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	search := domain.FileSearch{
		Limit:                 50,
		Query:                 strings.TrimSpace(c.Query("q")),
		DocumentGroups:        c.QueryArray("type"),
		ExcludeDocumentGroups: c.QueryArray("exclude_type"),
		EntityType:            c.Query("entity_type"),
		SortBy:                c.DefaultQuery("sort", domain.FileSortDate),
		SortAsc:               c.Query("order") == "asc",
	}
	if !domain.ValidFileGroups(search.DocumentGroups) || !domain.ValidFileGroups(search.ExcludeDocumentGroups) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_file_type", "unknown document type", nil)
		return
	}
	if search.EntityType != "" {
		id, err := sharedDomain.ParseID(c.Query("entity_id"))
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid entity ID", nil)
			return
		}
		search.EntityID = id
	}
	if v, err := strconv.Atoi(c.Query("limit")); err == nil {
		search.Limit = v
	}
	if v, err := strconv.Atoi(c.Query("offset")); err == nil {
		search.Offset = v
	}

	files, total, err := h.fileService.SearchByTenant(c.Request.Context(), userClaims.TenantID, search)
	if err != nil {
		h.logError("Failed to list files", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to list files", nil)
		return
	}
	if files == nil {
		files = []*domain.File{}
	}
	if search.Limit <= 0 || search.Limit > 200 {
		search.Limit = 50
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Files retrieved successfully", listFilesResponse{
		Files: files, Total: total, Limit: search.Limit, Offset: max(search.Offset, 0),
	})
}

// GetFilesByEntity gets files associated with an entity
func (h *FileHandler) GetFilesByEntity(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse parameters
	entityType := c.Param("entity_type")
	entityIDStr := c.Param("entity_id")

	entityID, err := sharedDomain.ParseID(entityIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid entity ID", nil)
		return
	}

	// Get files
	files, err := h.fileService.GetFilesByEntity(c.Request.Context(), entityType, entityID, userClaims.TenantID)
	if err != nil {
		h.logError("Failed to get files by entity", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve files", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", map[string]interface{}{"files": files})
}

// GetUsageStats gets file usage statistics
func (h *FileHandler) GetUsageStats(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Only admins can view usage stats
	if !userClaims.HasRole("admin") {
		presentation.SendErrorResponse(c, http.StatusForbidden, "admin access required", nil)
		return
	}

	// Get usage stats
	stats, err := h.fileService.GetUsageStats(c.Request.Context(), userClaims.TenantID)
	if err != nil {
		h.logError("Failed to get usage stats", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve usage statistics", nil)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", map[string]interface{}{"stats": stats})
}

// DownloadFile streams a file for download
func (h *FileHandler) DownloadFile(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse file ID
	fileIDStr := c.Param("id")
	fileID, err := sharedDomain.ParseID(fileIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID", nil)
		return
	}

	// Get file
	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}

		h.logError("Failed to get file for download", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	// Check access permissions
	if file.TenantID != userClaims.TenantID && !file.IsPublic {
		presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
		return
	}

	// For public files or files within same tenant, redirect to the storage URL
	// In production, you might want to stream the file through your API for better control
	if file.IsPublic {
		c.Redirect(http.StatusFound, file.StorageURL)
		return
	}

	// For private files, generate a temporary URL
	url, err := h.fileService.GetFileURL(c.Request.Context(), fileID, 5*time.Minute)
	if err != nil {
		h.logError("Failed to generate download URL", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to generate download URL", nil)
		return
	}

	c.Redirect(http.StatusFound, url)
}

// ServeFileInline streams file content directly with Content-Disposition: inline.
// This avoids cross-origin issues when embedding files (e.g. PDF preview in iframes).
func (h *FileHandler) ServeFileInline(c *gin.Context) {
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	fileIDStr := c.Param("id")
	fileID, err := sharedDomain.ParseID(fileIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid file ID", nil)
		return
	}

	file, err := h.fileService.GetFile(c.Request.Context(), fileID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "file not found", nil)
			return
		}
		h.logError("Failed to get file for inline serving", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to retrieve file", nil)
		return
	}

	if file.TenantID != userClaims.TenantID && !file.IsPublic {
		presentation.SendErrorResponse(c, http.StatusForbidden, "access denied", nil)
		return
	}

	reader, err := h.fileService.DownloadFile(c.Request.Context(), fileID)
	if err != nil {
		h.logError("Failed to download file for inline serving", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "failed to download file", nil)
		return
	}
	defer reader.Close()

	displayName := file.OriginalName
	if displayName == "" {
		displayName = file.FileName
	}

	c.Header("Content-Type", file.ContentType)
	c.Header("Content-Disposition", fmt.Sprintf("inline; filename=\"%s\"", displayName))
	c.Header("Cache-Control", "private, max-age=300")
	c.Header("Transfer-Encoding", "chunked")
	// Allow same-origin iframe embedding for PDF preview (overrides global DENY)
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Content-Security-Policy", "frame-ancestors 'self'")
	c.Status(http.StatusOK)
	c.Writer.Flush()
	io.Copy(c.Writer, reader)
}

// BulkDeleteRequest represents the request body for bulk file deletion
type BulkDeleteRequest struct {
	FileIDs []string `json:"file_ids"`
}

// BulkDeleteResult represents the result of a single file deletion in a bulk operation
type BulkDeleteResult struct {
	FileID string `json:"file_id"`
	Error  string `json:"error"`
}

// BulkDeleteFiles deletes multiple files by their IDs
// DELETE /api/v1/files/bulk
func (h *FileHandler) BulkDeleteFiles(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	// Parse request body
	var req BulkDeleteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "invalid request body", err)
		return
	}

	// Validate: non-empty list
	if len(req.FileIDs) == 0 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file_ids must not be empty", nil)
		return
	}

	// Validate: max 100 items
	if len(req.FileIDs) > 100 {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "file_ids must not exceed 100 items", nil)
		return
	}

	deletedCount := 0
	failedCount := 0
	var errors []BulkDeleteResult

	for _, fileIDStr := range req.FileIDs {
		fileID, err := sharedDomain.ParseID(fileIDStr)
		if err != nil {
			failedCount++
			errors = append(errors, BulkDeleteResult{
				FileID: fileIDStr,
				Error:  "invalid file ID format",
			})
			continue
		}

		// Fetch file to verify it belongs to this tenant
		file, err := h.fileService.GetFile(c.Request.Context(), fileID)
		if err != nil {
			failedCount++
			if _, ok := err.(*sharedDomain.NotFoundError); ok {
				errors = append(errors, BulkDeleteResult{
					FileID: fileIDStr,
					Error:  "file not found",
				})
			} else {
				h.logError("Failed to retrieve file for bulk deletion", err)
				errors = append(errors, BulkDeleteResult{
					FileID: fileIDStr,
					Error:  "failed to retrieve file",
				})
			}
			continue
		}

		// Verify the file belongs to the authenticated tenant
		if file.TenantID != userClaims.TenantID {
			failedCount++
			errors = append(errors, BulkDeleteResult{
				FileID: fileIDStr,
				Error:  "access denied",
			})
			continue
		}

		// Delete the file
		if err := h.fileService.DeleteFile(c.Request.Context(), fileID); err != nil {
			failedCount++
			h.logError("Failed to delete file during bulk deletion", err)
			errors = append(errors, BulkDeleteResult{
				FileID: fileIDStr,
				Error:  "failed to delete file",
			})
			continue
		}

		deletedCount++
	}

	// Normalise the errors slice so JSON encodes as [] rather than null
	if errors == nil {
		errors = []BulkDeleteResult{}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Bulk delete completed", map[string]interface{}{
		"deleted": deletedCount,
		"failed":  failedCount,
		"errors":  errors,
	})
}

// logError logs an error with context
func (h *FileHandler) logError(message string, err error) {
	if h.logger != nil {
		h.logger.Error(message, sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}
