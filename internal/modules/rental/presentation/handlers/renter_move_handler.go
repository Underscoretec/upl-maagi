package handlers

// RenterMoveHandler exposes the renter-portal view of the move-in/move-out exit
// inspection, so a renter can record and sign their own état des lieux:
//
//	GET  /api/v1/renters/me/move-events                      — the renter's own handovers
//	GET  /api/v1/renters/me/move-events/:id                  — detail (+ artifacts)
//	PUT  /api/v1/renters/me/move-events/:id/condition-report — record the inspection
//	POST /api/v1/renters/me/move-events/:id/condition-report/sign — sign (as renter)
//
// Own-scoped (persona-gated, NOT permission-gated): the current renter is resolved
// from the JWT, and every operation asserts the move event is on one of the
// renter's own leases — mirroring the renter-portal contract.

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RenterMoveHandler handles the renter-portal move-event endpoints.
type RenterMoveHandler struct {
	svc        *services.MoveEventService
	renterRepo rentalDomain.RenterProfileRepository
	logger     sharedDomain.Logger
}

// NewRenterMoveHandler creates a new RenterMoveHandler.
func NewRenterMoveHandler(svc *services.MoveEventService, renterRepo rentalDomain.RenterProfileRepository, logger sharedDomain.Logger) *RenterMoveHandler {
	return &RenterMoveHandler{svc: svc, renterRepo: renterRepo, logger: logger}
}

// resolveRenter maps the authenticated user to their renter profile id (+ tenant).
func (h *RenterMoveHandler) resolveRenter(c *gin.Context) (renterID, tenantID sharedDomain.ID, ok bool) {
	tenantID, err := getTenantIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context missing", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	userID, err := getUserIDFromContext(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	profile, err := h.renterRepo.GetByUserID(c.Request.Context(), userID, tenantID)
	if err != nil || profile == nil {
		presentation.SendErrorResponse(c, http.StatusNotFound, "No renter account linked to this user", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	return profile.ID, tenantID, true
}

func (h *RenterMoveHandler) mapError(c *gin.Context, op string, err error, tenantID sharedDomain.ID) {
	switch {
	case errors.Is(err, services.ErrMoveEventNotFound), errors.Is(err, services.ErrMoveEventForbidden):
		// Do not distinguish "not found" from "not yours" to a renter.
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "move_event_not_found", "Move event not found", nil)
	case errors.Is(err, services.ErrMoveValidation):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", err.Error(), nil)
	default:
		h.logger.Error(op+" failed", sharedDomain.Field{Key: "error", Value: err.Error()}, sharedDomain.Field{Key: "tenant_id", Value: tenantID})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "move_event_operation_failed", "Move event operation failed", err)
	}
}

// InspectionTemplate returns the resolved inspection template so the renter can
// render the checklist (tenant-wide config; no ownership needed beyond me-resolution).
func (h *RenterMoveHandler) InspectionTemplate(c *gin.Context) {
	_, tenantID, ok := h.resolveRenter(c)
	if !ok {
		return
	}
	furnished := c.Query("furnished") == "true"
	tpl := h.svc.ResolveInspectionTemplate(c.Request.Context(), tenantID, furnished)
	presentation.SendSuccessResponse(c, http.StatusOK, "Inspection template", tpl)
}

// List returns the renter's own handovers.
func (h *RenterMoveHandler) List(c *gin.Context) {
	renterID, tenantID, ok := h.resolveRenter(c)
	if !ok {
		return
	}
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()
	result, err := h.svc.ListForRenter(c.Request.Context(), tenantID, renterID, c.Query("direction"), c.Query("status"), pp.Page, pp.PageSize)
	if err != nil {
		h.mapError(c, "RenterListMoveEvents", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Move events retrieved", result)
}

// Get returns one of the renter's own handovers with its artifacts.
func (h *RenterMoveHandler) Get(c *gin.Context) {
	renterID, tenantID, ok := h.resolveRenter(c)
	if !ok {
		return
	}
	result, err := h.svc.GetForRenter(c.Request.Context(), tenantID, renterID, c.Param("id"))
	if err != nil {
		h.mapError(c, "RenterGetMoveEvent", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Move event retrieved", result)
}

// SaveConditionReport records the renter's own inspection.
func (h *RenterMoveHandler) SaveConditionReport(c *gin.Context) {
	renterID, tenantID, ok := h.resolveRenter(c)
	if !ok {
		return
	}
	var req services.SaveConditionReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.SaveConditionReportForRenter(c.Request.Context(), tenantID, renterID, renterID, c.Param("id"), req)
	if err != nil {
		h.mapError(c, "RenterSaveConditionReport", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Condition report saved", result)
}

// SignConditionReport records the renter's own signature.
func (h *RenterMoveHandler) SignConditionReport(c *gin.Context) {
	renterID, tenantID, ok := h.resolveRenter(c)
	if !ok {
		return
	}
	var req services.SignConditionReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.SignConditionReportForRenter(c.Request.Context(), tenantID, renterID, renterID, c.Param("id"), req)
	if err != nil {
		h.mapError(c, "RenterSignConditionReport", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Condition report signed", result)
}
