package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AddDocument adds a document to a property
// @Summary Add property document
// @Description Add a document to a property
// @Tags Properties
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param document body services.AddDocumentRequest true "Document data"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id}/documents [post]
func (h *PropertyHandler) AddDocument(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req services.AddDocumentRequest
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

	response, err := h.propertyService.AddDocument(c.Request.Context(), propertyID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add document", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Document added successfully", response)
}

// AddImage adds an image to a property
// @Summary Add property image
// @Description Add an image to a property
// @Tags Properties
// @Accept json
// @Produce json
// @Param id path string true "Property ID"
// @Param image body services.AddImageRequest true "Image data"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id}/images [post]
func (h *PropertyHandler) AddImage(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	var req services.AddImageRequest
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

	response, err := h.propertyService.AddImage(c.Request.Context(), propertyID, req, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to add image", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Image added successfully", response)
}

// SetPrimaryImage sets an image as the primary image
// @Summary Set primary property image
// @Description Set an image as the primary image for a property
// @Tags Properties
// @Produce json
// @Param id path string true "Property ID"
// @Param image_id path string true "Image ID"
// @Success 200 {object} services.PropertyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 403 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /properties/{id}/images/{image_id}/primary [patch]
func (h *PropertyHandler) SetPrimaryImage(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	imageID, err := domain.ParseID(c.Param("image_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid image ID", err)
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

	response, err := h.propertyService.SetPrimaryImage(c.Request.Context(), propertyID, imageID, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to set primary image", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Primary image set successfully", response)
}

// DeleteImage soft-deletes a property image record.
// This is the fallback handler used when the file service (S3) is not configured.
// It only performs the domain soft-delete; no S3 cleanup is attempted.
func (h *PropertyHandler) DeleteImage(c *gin.Context) {
	propertyID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid property ID", err)
		return
	}

	imageID, err := domain.ParseID(c.Param("fileId"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid image ID", err)
		return
	}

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
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
		return
	}

	tenantIDParsed, err := presentation.ParseIDFromContext(tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	_, err = h.propertyService.RemoveImage(c.Request.Context(), propertyID, imageID, userIDParsed, tenantIDParsed)
	if err != nil {
		if err == services.ErrPropertyNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Property not found", err)
			return
		}
		if err == services.ErrUnauthorizedAccess {
			presentation.SendErrorResponse(c, http.StatusForbidden, "Access denied", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to remove image", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Image deleted successfully", nil)
}
