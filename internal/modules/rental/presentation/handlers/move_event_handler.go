package handlers

// MoveEventHandler exposes the Move-ins/Move-outs operations workspace endpoints:
//
//	GET    /api/v1/move-events                      — List (queue)
//	POST   /api/v1/move-events                      — Create (schedule)
//	GET    /api/v1/move-events/:id                  — Detail (+ artifacts)
//	PATCH  /api/v1/move-events/:id                  — Update (edit | start | complete_inspection | complete | cancel)
//	PUT    /api/v1/move-events/:id/condition-report — Save condition report
//	POST   /api/v1/move-events/:id/meter-readings   — Record a meter reading
//	POST   /api/v1/move-events/:id/keys             — Record a key handover/return

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// MoveEventHandler handles the move-in/move-out endpoints.
type MoveEventHandler struct {
	svc    *services.MoveEventService
	logger sharedDomain.Logger
}

// NewMoveEventHandler creates a new MoveEventHandler.
func NewMoveEventHandler(svc *services.MoveEventService, logger sharedDomain.Logger) *MoveEventHandler {
	return &MoveEventHandler{svc: svc, logger: logger}
}

func (h *MoveEventHandler) tenantID(c *gin.Context) (sharedDomain.ID, bool) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return sharedDomain.ID{}, false
	}
	id, ok := v.(sharedDomain.ID)
	if !ok {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Invalid tenant context", nil)
		return sharedDomain.ID{}, false
	}
	return id, true
}

func (h *MoveEventHandler) actorID(c *gin.Context) sharedDomain.ID {
	if v, ok := c.Get("user_id"); ok {
		if s, ok := v.(string); ok {
			if id, err := sharedDomain.ParseID(s); err == nil {
				return id
			}
		}
		if id, ok := v.(sharedDomain.ID); ok {
			return id
		}
	}
	return sharedDomain.ID{}
}

func (h *MoveEventHandler) mapError(c *gin.Context, op string, err error, tenantID sharedDomain.ID) {
	if errors.Is(err, services.ErrMoveEventNotFound) {
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "move_event_not_found", "Move event not found", nil)
		return
	}
	if errors.Is(err, services.ErrMoveValidation) {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", err.Error(), nil)
		return
	}
	h.logger.Error(op+" failed",
		sharedDomain.Field{Key: "error", Value: err.Error()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID},
	)
	presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "move_event_operation_failed", "Move event operation failed", err)
}

// List returns the move-in/move-out queue.
// @Router /move-events [get]
func (h *MoveEventHandler) List(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var pp presentation.PaginationParams
	_ = c.ShouldBindQuery(&pp)
	pp.Defaults()
	result, err := h.svc.List(c.Request.Context(), tenantID,
		c.Query("direction"), c.Query("status"), c.Query("lease_id"), c.Query("from"), c.Query("to"),
		pp.Page, pp.PageSize)
	if err != nil {
		h.mapError(c, "ListMoveEvents", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Move events retrieved", result)
}

// Summary returns the workspace KPI counts.
// @Router /move-events/summary [get]
func (h *MoveEventHandler) Summary(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	result, err := h.svc.Summary(c.Request.Context(), tenantID)
	if err != nil {
		h.mapError(c, "MoveEventSummary", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Move event summary", result)
}

// InspectionTemplate returns the configurable condition-report checklist (rooms,
// items, condition scale, meters) the inspection UI renders.
// @Router /move-events/inspection-template [get]
func (h *MoveEventHandler) InspectionTemplate(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	furnished := c.Query("furnished") == "true"
	tpl := h.svc.ResolveInspectionTemplate(c.Request.Context(), tenantID, furnished)
	presentation.SendSuccessResponse(c, http.StatusOK, "Inspection template", tpl)
}

// GetInspectionTemplateOverride returns the editor payload (effective + raw L2
// override + platform default) for the tenant self-service template editor.
// @Router /move-events/inspection-template/override [get]
func (h *MoveEventHandler) GetInspectionTemplateOverride(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	furnished := c.Query("furnished") == "true"
	result, err := h.svc.GetInspectionTemplateEditor(c.Request.Context(), tenantID, furnished)
	if err != nil {
		h.mapTemplateError(c, "GetInspectionTemplateOverride", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Inspection template override", result)
}

// SaveInspectionTemplateOverride persists the tenant's L2 template override.
// @Router /move-events/inspection-template/override [put]
func (h *MoveEventHandler) SaveInspectionTemplateOverride(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req customizations.MoveInspectionTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	if err := h.svc.SaveInspectionTemplateOverride(c.Request.Context(), tenantID, req); err != nil {
		h.mapTemplateError(c, "SaveInspectionTemplateOverride", err, tenantID)
		return
	}
	result, err := h.svc.GetInspectionTemplateEditor(c.Request.Context(), tenantID, req.Furnished)
	if err != nil {
		h.mapTemplateError(c, "SaveInspectionTemplateOverride", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Inspection template override saved", result)
}

// ResetInspectionTemplateOverride clears the tenant's L2 template override.
// @Router /move-events/inspection-template/override [delete]
func (h *MoveEventHandler) ResetInspectionTemplateOverride(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	if err := h.svc.ResetInspectionTemplateOverride(c.Request.Context(), tenantID); err != nil {
		h.mapTemplateError(c, "ResetInspectionTemplateOverride", err, tenantID)
		return
	}
	result, err := h.svc.GetInspectionTemplateEditor(c.Request.Context(), tenantID, c.Query("furnished") == "true")
	if err != nil {
		h.mapTemplateError(c, "ResetInspectionTemplateOverride", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Inspection template override reset", result)
}

// mapTemplateError maps the store-unavailable case to 503 and otherwise defers.
func (h *MoveEventHandler) mapTemplateError(c *gin.Context, op string, err error, tenantID sharedDomain.ID) {
	if errors.Is(err, services.ErrInspectionTemplateStoreUnavailable) {
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "template_store_unavailable", "Inspection template editing is not available", nil)
		return
	}
	h.mapError(c, op, err, tenantID)
}

// Create schedules a handover.
// @Router /move-events [post]
func (h *MoveEventHandler) Create(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.CreateMoveEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.Create(c.Request.Context(), tenantID, h.actorID(c), req)
	if err != nil {
		h.mapError(c, "CreateMoveEvent", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Move event scheduled", result)
}

// Get returns a handover with its artifacts.
// @Router /move-events/{id} [get]
func (h *MoveEventHandler) Get(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	result, err := h.svc.Get(c.Request.Context(), tenantID, c.Param("id"))
	if err != nil {
		h.mapError(c, "GetMoveEvent", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Move event retrieved", result)
}

// Update edits a handover or advances its lifecycle.
// @Router /move-events/{id} [patch]
func (h *MoveEventHandler) Update(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.UpdateMoveEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.Update(c.Request.Context(), tenantID, h.actorID(c), c.Param("id"), req)
	if err != nil {
		h.mapError(c, "UpdateMoveEvent", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Move event updated", result)
}

// SaveConditionReport upserts the entry/exit condition report.
// @Router /move-events/{id}/condition-report [put]
func (h *MoveEventHandler) SaveConditionReport(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.SaveConditionReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.SaveConditionReport(c.Request.Context(), tenantID, h.actorID(c), c.Param("id"), req)
	if err != nil {
		h.mapError(c, "SaveConditionReport", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Condition report saved", result)
}

// SignConditionReport records a party's (renter|agency) signature.
// @Router /move-events/{id}/condition-report/sign [post]
func (h *MoveEventHandler) SignConditionReport(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.SignConditionReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.SignConditionReport(c.Request.Context(), tenantID, h.actorID(c), c.Param("id"), req)
	if err != nil {
		h.mapError(c, "SignConditionReport", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Condition report signed", result)
}

// AddMeterReading records a meter reading.
// @Router /move-events/{id}/meter-readings [post]
func (h *MoveEventHandler) AddMeterReading(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.MeterReadingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.AddMeterReading(c.Request.Context(), tenantID, h.actorID(c), c.Param("id"), req)
	if err != nil {
		h.mapError(c, "AddMeterReading", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Meter reading recorded", result)
}

// AddKeyCustody records a key handover/return.
// @Router /move-events/{id}/keys [post]
func (h *MoveEventHandler) AddKeyCustody(c *gin.Context) {
	tenantID, ok := h.tenantID(c)
	if !ok {
		return
	}
	var req services.KeyCustodyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.AddKeyCustody(c.Request.Context(), tenantID, h.actorID(c), c.Param("id"), req)
	if err != nil {
		h.mapError(c, "AddKeyCustody", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusCreated, "Key custody recorded", result)
}
