package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	fileServices "maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// PropertyFileHandler handles file operations for properties
type PropertyFileHandler struct {
	propertyService *services.PropertyService
	fileService     *fileServices.FileService
	logger          sharedDomain.Logger
}

// NewPropertyFileHandler creates a new property file handler
func NewPropertyFileHandler(
	propertyService *services.PropertyService,
	fileService *fileServices.FileService,
	logger sharedDomain.Logger,
) *PropertyFileHandler {
	return &PropertyFileHandler{
		propertyService: propertyService,
		fileService:     fileService,
		logger:          logger,
	}
}

// canManagePropertyFiles checks if the user has an agency/management role that allows property file operations.
// Agency admins, managers, property managers, and system admins can manage any property's files.
func canManagePropertyFiles(claims *middleware.UserClaims) bool {
	// Agency owner and agency admin share full agency rights (single definition in
	// shared/domain). Checked against every role the caller holds, by slug or name.
	if sharedDomain.IsAgencyAdminRole(claims.Role) {
		return true
	}
	for _, r := range claims.Roles {
		if sharedDomain.IsAgencyAdminRole(r) {
			return true
		}
	}

	managementRoles := []string{
		// Role names (as stored in JWT)
		"Agency Admin", "Agency Administrator", "Agency Manager",
		"Property Manager", "Agency Property Manager",
		"System Admin", "System Administrator",
		// Role slugs (fallback)
		"agency_admin", "agency_administrator", "agency_manager",
		"property_manager", "system_admin",
		// Legacy short names
		"admin", "agent", "manager",
	}
	for _, role := range managementRoles {
		if claims.HasRole(role) {
			return true
		}
	}
	return false
}

// UploadPropertyImage handles property image upload
func (h *PropertyFileHandler) UploadPropertyImage(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Parse property ID
	propertyIDStr := c.Param("id")
	if propertyIDStr == "" {
		propertyIDStr = c.Param("propertyId")
	}
	propertyID, err := sharedDomain.ParseID(propertyIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// Verify property exists and user has access
	propertyResponse, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		h.logError("Failed to get property", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve property", err)
		return
	}

	property := propertyResponse.Property
	// Check property access permissions (owner or agency/management role)
	if property.OwnerID != userClaims.UserID && !canManagePropertyFiles(userClaims) {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Insufficient permissions", nil)
		return
	}

	// Parse multipart form
	err = c.Request.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to parse form data", err)
		return
	}

	// Get file from form
	file, header, err := c.Request.FormFile("image")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Image file is required", err)
		return
	}
	defer file.Close()

	// Parse optional parameters
	isPrimary := c.PostForm("is_primary") == "true"
	altText := c.PostForm("alt_text")

	// Upload file
	uploadReq := fileServices.UploadFileRequest{
		FileName:     header.Filename,
		Content:      file,
		ContentType:  header.Header.Get("Content-Type"),
		FileSize:     header.Size,
		Category:     fileDomain.FileCategoryPropertyImage,
		EntityType:   "property",
		EntityID:     &propertyID,
		UploadedBy:   userClaims.UserID,
		TenantID:     userClaims.TenantID,
		IsPublic:     true, // Property images are typically public
		ProcessImage: true, // Enable image processing and thumbnail generation
	}

	fileResult, err := h.fileService.UploadFile(c.Request.Context(), uploadReq)
	if err != nil {
		if validationErr, ok := err.(*sharedDomain.ValidationError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, validationErr.Error(), validationErr)
			return
		}
		h.logError("Failed to upload property image", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to upload image", err)
		return
	}

	// Persist property image record via service (fetches property, adds image, saves atomically)
	imageTypeStr := c.PostForm("image_type")
	if imageTypeStr == "" {
		imageTypeStr = "other"
	}

	// Use the API inline endpoint as the image URL so browsers can access it directly
	imageURL := fmt.Sprintf("/api/v1/files/%s/inline", fileResult.File.ID)

	addImageReq := services.AddImageRequest{
		ImageType:    propertyDomain.ImageTypeFromString(imageTypeStr),
		Title:        altText,
		FileName:     header.Filename,
		ImageURL:     imageURL,
		ThumbnailURL: fileResult.ThumbnailURL,
		FileSize:     header.Size,
		FileID:       &fileResult.File.ID,
	}

	addResponse, err := h.propertyService.AddImage(c.Request.Context(), propertyID, addImageReq, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		// Try to cleanup uploaded file
		if deleteErr := h.fileService.DeleteFile(c.Request.Context(), fileResult.File.ID); deleteErr != nil {
			h.logError("Failed to cleanup file after property image creation error", deleteErr)
		}
		h.logError("Failed to add image to property", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add image to property", err)
		return
	}

	// Find the newly added image (last in the list)
	var imageID sharedDomain.ID
	if len(addResponse.Property.Images) > 0 {
		imageID = addResponse.Property.Images[len(addResponse.Property.Images)-1].ID
	}

	// If this should be the primary image, update property
	if isPrimary && !imageID.IsZero() {
		if _, err := h.propertyService.SetPrimaryImage(c.Request.Context(), propertyID, imageID, userClaims.UserID, userClaims.TenantID); err != nil {
			h.logError("Failed to set primary image", err)
			// Continue anyway - the image was added successfully
		}
	}

	responseData := map[string]interface{}{
		"file":          fileResult.File,
		"thumbnail_url": fileResult.ThumbnailURL,
		"image_id":      imageID,
		"is_primary":    isPrimary,
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Property image uploaded successfully", responseData)
}

// UploadPropertyDocument handles property document upload
func (h *PropertyFileHandler) UploadPropertyDocument(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Parse property ID
	propertyIDStr := c.Param("id")
	if propertyIDStr == "" {
		propertyIDStr = c.Param("propertyId")
	}
	propertyID, err := sharedDomain.ParseID(propertyIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// Verify property exists and user has access
	propertyResponse, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		h.logError("Failed to get property", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve property", err)
		return
	}

	property := propertyResponse.Property
	// Check property access permissions
	if property.OwnerID != userClaims.UserID && !canManagePropertyFiles(userClaims) {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Insufficient permissions", nil)
		return
	}

	// Parse multipart form
	err = c.Request.ParseMultipartForm(32 << 20) // 32MB max
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Failed to parse form data", err)
		return
	}

	// Get file from form
	file, header, err := c.Request.FormFile("document")
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Document file is required", err)
		return
	}
	defer file.Close()

	// Parse required parameters
	documentTypeStr := c.PostForm("document_type")
	if documentTypeStr == "" {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Document type is required", nil)
		return
	}

	title := c.PostForm("title")
	if title == "" {
		title = header.Filename
	}

	// Upload file
	uploadReq := fileServices.UploadFileRequest{
		FileName:     header.Filename,
		Content:      file,
		ContentType:  header.Header.Get("Content-Type"),
		FileSize:     header.Size,
		Category:     fileDomain.FileCategoryPropertyDocument,
		EntityType:   "property",
		EntityID:     &propertyID,
		UploadedBy:   userClaims.UserID,
		TenantID:     userClaims.TenantID,
		IsPublic:     false, // Documents are typically private
		ProcessImage: false,
	}

	fileResult, err := h.fileService.UploadFile(c.Request.Context(), uploadReq)
	if err != nil {
		if validationErr, ok := err.(*sharedDomain.ValidationError); ok {
			presentation.SendErrorResponse(c, http.StatusBadRequest, validationErr.Error(), validationErr)
			return
		}
		h.logError("Failed to upload property document", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to upload document", err)
		return
	}

	// Persist property document record via service (fetches property, adds document, saves atomically)
	// Use the API inline endpoint as the file URL so browsers can access it
	fileURL := fmt.Sprintf("/api/v1/files/%s/inline", fileResult.File.ID)

	addDocReq := services.AddDocumentRequest{
		DocumentType: propertyDomain.DocumentTypeFromString(documentTypeStr),
		Title:        title,
		FileName:     header.Filename,
		FileURL:      fileURL,
		FileSize:     header.Size,
		MimeType:     header.Header.Get("Content-Type"),
	}

	addResponse, err := h.propertyService.AddDocument(c.Request.Context(), propertyID, addDocReq, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		// Try to cleanup uploaded file
		if deleteErr := h.fileService.DeleteFile(c.Request.Context(), fileResult.File.ID); deleteErr != nil {
			h.logError("Failed to cleanup file after property document creation error", deleteErr)
		}
		h.logError("Failed to add document to property", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add document to property", err)
		return
	}

	// Find the newly added document (last in the list)
	var documentID sharedDomain.ID
	if len(addResponse.Property.Documents) > 0 {
		documentID = addResponse.Property.Documents[len(addResponse.Property.Documents)-1].ID
	}

	responseData := map[string]interface{}{
		"file":        fileResult.File,
		"document_id": documentID,
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Property document uploaded successfully", responseData)
}

// GetPropertyImages gets all images for a property
func (h *PropertyFileHandler) GetPropertyImages(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Parse property ID
	propertyIDStr := c.Param("id")
	if propertyIDStr == "" {
		propertyIDStr = c.Param("propertyId")
	}
	propertyID, err := sharedDomain.ParseID(propertyIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// Get images from file service
	images, err := h.fileService.GetFilesByEntity(c.Request.Context(), "property", propertyID, userClaims.TenantID)
	if err != nil {
		h.logError("Failed to get property images", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve images", err)
		return
	}

	// Filter for images only
	var imageFiles []*fileDomain.File
	for _, file := range images {
		if file.FileCategory == fileDomain.FileCategoryPropertyImage && file.IsImage() {
			imageFiles = append(imageFiles, file)
		}
	}

	responseData := map[string]interface{}{
		"images": imageFiles,
		"count":  len(imageFiles),
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Images retrieved successfully", responseData)
}

// GetPropertyDocuments gets all documents for a property
func (h *PropertyFileHandler) GetPropertyDocuments(c *gin.Context) {
	// Get authenticated user from context
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Parse property ID
	propertyIDStr := c.Param("id")
	if propertyIDStr == "" {
		propertyIDStr = c.Param("propertyId")
	}
	propertyID, err := sharedDomain.ParseID(propertyIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// Verify property access
	propertyResponse, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		h.logError("Failed to get property", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve property", err)
		return
	}

	property := propertyResponse.Property
	// Check access permissions - documents are more restricted
	if property.OwnerID != userClaims.UserID && !canManagePropertyFiles(userClaims) {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Insufficient permissions to view documents", nil)
		return
	}

	// Get documents from file service
	documents, err := h.fileService.GetFilesByEntity(c.Request.Context(), "property", propertyID, userClaims.TenantID)
	if err != nil {
		h.logError("Failed to get property documents", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve documents", err)
		return
	}

	// Filter for documents only
	var documentFiles []*fileDomain.File
	for _, file := range documents {
		if file.FileCategory == fileDomain.FileCategoryPropertyDocument && file.IsDocument() {
			documentFiles = append(documentFiles, file)
		}
	}

	responseData := map[string]interface{}{
		"documents": documentFiles,
		"count":     len(documentFiles),
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Documents retrieved successfully", responseData)
}

// DeletePropertyFile deletes a property image using a hybrid sync+async approach:
//  1. Soft-deletes the PropertyImage domain record immediately (is_active = false).
//  2. Returns 200 to the client right away.
//  3. Fires off a non-blocking goroutine to clean up the S3 file via fileService.
func (h *PropertyFileHandler) DeletePropertyFile(c *gin.Context) {
	// Parse property ID
	propertyIDStr := c.Param("id")
	if propertyIDStr == "" {
		propertyIDStr = c.Param("propertyId")
	}
	propertyID, err := sharedDomain.ParseID(propertyIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	// Parse image ID (URL param is named fileId for backward compat)
	imageID, err := sharedDomain.ParseID(c.Param("fileId"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid image ID", err)
		return
	}

	// Auth
	userClaims := middleware.GetUserClaimsFromContext(c)
	if userClaims == nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Authentication required", nil)
		return
	}

	// Verify property exists and user has access
	propertyResponse, err := h.propertyService.GetProperty(c.Request.Context(), propertyID, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		if _, ok := err.(*sharedDomain.NotFoundError); ok {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		h.logError("Failed to get property", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve property", err)
		return
	}

	property := propertyResponse.Property
	if property.OwnerID != userClaims.UserID && !canManagePropertyFiles(userClaims) {
		presentation.SendErrorResponse(c, http.StatusForbidden, "Insufficient permissions", nil)
		return
	}

	// Soft-delete the domain image record; retrieve the stored fileID for S3 cleanup
	fileID, err := h.propertyService.RemoveImage(c.Request.Context(), propertyID, imageID, userClaims.UserID, userClaims.TenantID)
	if err != nil {
		h.logError("Failed to remove image", err)
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove image", err)
		return
	}

	// Async S3 cleanup — non-blocking, user gets an immediate 200 response
	if fileID != nil && h.fileService != nil {
		go func(fID sharedDomain.ID) {
			if delErr := h.fileService.DeleteFile(context.Background(), fID); delErr != nil {
				if h.logger != nil {
					h.logger.Warn("Async file cleanup failed (file may be orphaned)",
						sharedDomain.Field{Key: "file_id", Value: fID.String()},
						sharedDomain.Field{Key: "error", Value: delErr.Error()})
				}
			}
		}(*fileID)
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Image deleted successfully", nil)
}

// logError logs an error with context
func (h *PropertyFileHandler) logError(message string, err error) {
	if h.logger != nil {
		h.logger.Error(message, sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}
