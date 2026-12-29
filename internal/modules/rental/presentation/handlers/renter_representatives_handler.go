package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RenterRepresentativesHandler serves a renter's representatives (legal representative, authorized
// signatory, contact): GET/POST /renters/:id/representatives, PATCH/DELETE
// /renters/:id/representatives/:representative_id.
type RenterRepresentativesHandler struct {
	service *services.RenterRepresentativesService
}

// NewRenterRepresentativesHandler constructs the handler.
func NewRenterRepresentativesHandler(service *services.RenterRepresentativesService) *RenterRepresentativesHandler {
	return &RenterRepresentativesHandler{service: service}
}

// ids reads the tenant, user and renter ids (and the representative id when asked); it answers the error.
func (h *RenterRepresentativesHandler) ids(c *gin.Context, withRepresentative bool) (tenantID, userID, renterID, representativeID domain.ID, ok bool) {
	var err error
	if tenantID, err = presentation.ParseIDFromContext(c.MustGet("tenant_id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", err)
		return
	}
	if userID, err = presentation.ParseIDFromContext(c.MustGet("user_id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", err)
		return
	}
	if renterID, err = domain.ParseID(c.Param("id")); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid renter ID", err)
		return
	}
	if withRepresentative {
		if representativeID, err = domain.ParseID(c.Param("representative_id")); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid representative ID", err)
			return
		}
	}
	return tenantID, userID, renterID, representativeID, true
}

// fail answers a representative error: a coded 400 or 404, else 500.
func (h *RenterRepresentativesHandler) fail(c *gin.Context, err error) {
	var de *domain.DomainError
	if errors.As(err, &de) {
		status := http.StatusBadRequest
		if de.Type == rentalDomain.ErrCodeRenterRepresentativeNotFound {
			status = http.StatusNotFound
		}
		presentation.SendErrorResponseWithCode(c, status, de.Type, de.Message, nil)
		return
	}
	if strings.Contains(err.Error(), "not found") {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, rentalDomain.ErrCodeRenterRepresentativeNotFound, "renter not found", nil)
		return
	}
	presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to handle the representatives", err)
}

// List answers the renter's representatives.
func (h *RenterRepresentativesHandler) List(c *gin.Context) {
	tenantID, _, renterID, _, ok := h.ids(c, false)
	if !ok {
		return
	}
	reps, err := h.service.List(c.Request.Context(), tenantID, renterID)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Representatives retrieved", gin.H{"representatives": reps})
}

// Create records a representative.
func (h *RenterRepresentativesHandler) Create(c *gin.Context) {
	tenantID, userID, renterID, _, ok := h.ids(c, false)
	if !ok {
		return
	}
	var req services.RenterRepresentativeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	rep, err := h.service.Add(c.Request.Context(), tenantID, renterID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Representative recorded", rep)
}

// Patch changes a representative's fields, or verifies or rejects its authority ({"action": ...}).
func (h *RenterRepresentativesHandler) Patch(c *gin.Context) {
	tenantID, userID, renterID, repID, ok := h.ids(c, true)
	if !ok {
		return
	}
	var req services.RenterRepresentativeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	rep, err := h.service.Update(c.Request.Context(), tenantID, renterID, repID, userID, req)
	if err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Representative updated", rep)
}

// Delete removes a representative recorded by mistake.
func (h *RenterRepresentativesHandler) Delete(c *gin.Context) {
	tenantID, userID, renterID, repID, ok := h.ids(c, true)
	if !ok {
		return
	}
	if err := h.service.Remove(c.Request.Context(), tenantID, renterID, repID, userID); err != nil {
		h.fail(c, err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Representative removed", nil)
}
