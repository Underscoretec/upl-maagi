package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/owner/application/services"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// OwnerRepresentativesHandler serves an owner's representatives (legal representative, authorized
// signatory, contact, payee): GET/POST /owners/:id/representatives, PATCH/DELETE
// /owners/:id/representatives/:representative_id.
type OwnerRepresentativesHandler struct {
	service *services.OwnerRepresentativesService
}

// NewOwnerRepresentativesHandler constructs the handler.
func NewOwnerRepresentativesHandler(service *services.OwnerRepresentativesService) *OwnerRepresentativesHandler {
	return &OwnerRepresentativesHandler{service: service}
}

// ids reads the tenant, user and owner ids (and the representative id when asked); it answers the error.
func (h *OwnerRepresentativesHandler) ids(c *gin.Context, withRepresentative bool) (tenantID, userID, ownerID, representativeID domain.ID, ok bool) {
	var err error
	if tenantID, err = presentation.ParseIDFromContext(c.MustGet("tenant_id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}
	if userID, err = presentation.ParseIDFromContext(c.MustGet("user_id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}
	if ownerID, err = domain.ParseID(c.Param("id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid owner ID", err)
		return
	}
	if withRepresentative {
		if representativeID, err = domain.ParseID(c.Param("representative_id")); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid representative ID", err)
			return
		}
	}
	return tenantID, userID, ownerID, representativeID, true
}

// fail answers a representative error: a coded 400 or 404, else 500.
func (h *OwnerRepresentativesHandler) fail(c *gin.Context, err error) {
	var de *domain.DomainError
	if errors.As(err, &de) {
		status := http.StatusBadRequest
		if de.Type == ownerDomain.ErrCodeRepresentativeNotFound {
			status = http.StatusNotFound
		}
		presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, nil)
		return
	}
	if strings.Contains(err.Error(), "not found") {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, ownerDomain.ErrCodeRepresentativeNotFound, "owner not found", nil)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to handle the representatives", err)
}

// List answers the owner's representatives.
func (h *OwnerRepresentativesHandler) List(c *gin.Context) {
	tenantID, _, ownerID, _, ok := h.ids(c, false)
	if !ok {
		return
	}
	reps, err := h.service.List(c.Request.Context(), tenantID, ownerID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Representatives retrieved", gin.H{"representatives": reps})
}

// Create records a representative.
func (h *OwnerRepresentativesHandler) Create(c *gin.Context) {
	tenantID, userID, ownerID, _, ok := h.ids(c, false)
	if !ok {
		return
	}
	var req services.RepresentativeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	rep, err := h.service.Add(c.Request.Context(), tenantID, ownerID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Representative recorded", rep)
}

// Patch changes a representative's fields, or verifies or rejects its authority ({"action": ...}).
func (h *OwnerRepresentativesHandler) Patch(c *gin.Context) {
	tenantID, userID, ownerID, repID, ok := h.ids(c, true)
	if !ok {
		return
	}
	var req services.RepresentativeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	rep, err := h.service.Update(c.Request.Context(), tenantID, ownerID, repID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Representative updated", rep)
}

// Delete removes a representative recorded by mistake.
func (h *OwnerRepresentativesHandler) Delete(c *gin.Context) {
	tenantID, userID, ownerID, repID, ok := h.ids(c, true)
	if !ok {
		return
	}
	if err := h.service.Remove(c.Request.Context(), tenantID, ownerID, repID, userID); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Representative removed", nil)
}
