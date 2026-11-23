package handlers

// LeaseSettlementHandler exposes the move-out final settlement (solde de tout compte),
// keyed by the move-out handover id:
//
//	GET  /api/v1/move-events/:id/settlement          — load or draft (deposit + outstanding)
//	PUT  /api/v1/move-events/:id/settlement          — save lines (utility + restoration)
//	POST /api/v1/move-events/:id/settlement/finalize — finalize + emit the settlement event

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// LeaseSettlementHandler handles the settlement endpoints.
type LeaseSettlementHandler struct {
	svc    *services.LeaseSettlementService
	logger sharedDomain.Logger
}

// NewLeaseSettlementHandler creates a new handler.
func NewLeaseSettlementHandler(svc *services.LeaseSettlementService, logger sharedDomain.Logger) *LeaseSettlementHandler {
	return &LeaseSettlementHandler{svc: svc, logger: logger}
}

func (h *LeaseSettlementHandler) ctx(c *gin.Context) (tenantID, actorID, moveEventID sharedDomain.ID, ok bool) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	tid, _ := v.(sharedDomain.ID)
	lid, err := sharedDomain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid move event id", nil)
		return sharedDomain.ID{}, sharedDomain.ID{}, sharedDomain.ID{}, false
	}
	var aid sharedDomain.ID
	if uv, ok2 := c.Get("user_id"); ok2 {
		if s, ok3 := uv.(string); ok3 {
			aid, _ = sharedDomain.ParseID(s)
		} else if id, ok4 := uv.(sharedDomain.ID); ok4 {
			aid = id
		}
	}
	return tid, aid, lid, true
}

func (h *LeaseSettlementHandler) mapError(c *gin.Context, op string, err error, tenantID sharedDomain.ID) {
	switch {
	case errors.Is(err, services.ErrNoMoveOut):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "no_move_out", "This lease has no move-out to settle", nil)
	case errors.Is(err, services.ErrSettlementNotFound):
		presentation.SendErrorResponseWithCode(c, http.StatusNotFound, "settlement_not_found", "Settlement not found", nil)
	case errors.Is(err, services.ErrSettlementFinalized):
		presentation.SendErrorResponseWithCode(c, http.StatusConflict, "settlement_finalized", "Settlement is finalized and cannot be edited", nil)
	case errors.Is(err, services.ErrRepairsUnavailable):
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "repairs_unavailable", "Repair creation is not available", nil)
	case errors.Is(err, services.ErrChargeStoreUnavailable):
		presentation.SendErrorResponseWithCode(c, http.StatusServiceUnavailable, "charge_store_unavailable", "Charge schedule editing is not available", nil)
	case errors.Is(err, services.ErrMoveValidation):
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", err.Error(), nil)
	default:
		h.logger.Error(op+" failed", sharedDomain.Field{Key: "error", Value: err.Error()}, sharedDomain.Field{Key: "tenant_id", Value: tenantID})
		presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "settlement_operation_failed", "Settlement operation failed", err)
	}
}

// GetChargeScheduleOverride returns the barème editor payload (effective + override).
func (h *LeaseSettlementHandler) GetChargeScheduleOverride(c *gin.Context) {
	tenantID, ok := h.tenantOnly(c)
	if !ok {
		return
	}
	result, err := h.svc.GetChargeScheduleEditor(c.Request.Context(), tenantID)
	if err != nil {
		h.mapError(c, "GetChargeScheduleOverride", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Charge schedule override", result)
}

// SaveChargeScheduleOverride persists the tenant's L2 barème.
func (h *LeaseSettlementHandler) SaveChargeScheduleOverride(c *gin.Context) {
	tenantID, ok := h.tenantOnly(c)
	if !ok {
		return
	}
	var req struct {
		Items []customizations.ChargeScheduleItem `json:"items"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	if err := h.svc.SaveChargeScheduleOverride(c.Request.Context(), tenantID, req.Items); err != nil {
		h.mapError(c, "SaveChargeScheduleOverride", err, tenantID)
		return
	}
	result, err := h.svc.GetChargeScheduleEditor(c.Request.Context(), tenantID)
	if err != nil {
		h.mapError(c, "SaveChargeScheduleOverride", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Charge schedule saved", result)
}

// ResetChargeScheduleOverride clears the tenant's L2 barème.
func (h *LeaseSettlementHandler) ResetChargeScheduleOverride(c *gin.Context) {
	tenantID, ok := h.tenantOnly(c)
	if !ok {
		return
	}
	if err := h.svc.ResetChargeScheduleOverride(c.Request.Context(), tenantID); err != nil {
		h.mapError(c, "ResetChargeScheduleOverride", err, tenantID)
		return
	}
	result, err := h.svc.GetChargeScheduleEditor(c.Request.Context(), tenantID)
	if err != nil {
		h.mapError(c, "ResetChargeScheduleOverride", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Charge schedule reset", result)
}

// tenantOnly extracts just the tenant id (for tenant-wide config endpoints).
func (h *LeaseSettlementHandler) tenantOnly(c *gin.Context) (sharedDomain.ID, bool) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return sharedDomain.ID{}, false
	}
	id, _ := v.(sharedDomain.ID)
	return id, true
}

// ChargeSchedule returns the resolved standard-charge schedule (barème) for pre-fill.
func (h *LeaseSettlementHandler) ChargeSchedule(c *gin.Context) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponseWithCode(c, http.StatusUnauthorized, "unauthorized", "Tenant ID not found in context", nil)
		return
	}
	tenantID, _ := v.(sharedDomain.ID)
	sched, err := h.svc.ChargeSchedule(c.Request.Context(), tenantID)
	if err != nil {
		h.mapError(c, "ChargeSchedule", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Charge schedule", sched)
}

// Get loads or drafts the settlement.
func (h *LeaseSettlementHandler) Get(c *gin.Context) {
	tenantID, actorID, moveEventID, ok := h.ctx(c)
	if !ok {
		return
	}
	result, err := h.svc.GetOrDraft(c.Request.Context(), tenantID, moveEventID, actorID)
	if err != nil {
		h.mapError(c, "GetSettlement", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement retrieved", result)
}

// Save persists the settlement lines.
func (h *LeaseSettlementHandler) Save(c *gin.Context) {
	tenantID, actorID, moveEventID, ok := h.ctx(c)
	if !ok {
		return
	}
	var req services.SaveSettlementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid request body", err)
		return
	}
	result, err := h.svc.Save(c.Request.Context(), tenantID, moveEventID, actorID, req)
	if err != nil {
		h.mapError(c, "SaveSettlement", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement saved", result)
}

// CreateRepair spins up a maintenance work order for a settlement line.
func (h *LeaseSettlementHandler) CreateRepair(c *gin.Context) {
	tenantID, actorID, moveEventID, ok := h.ctx(c)
	if !ok {
		return
	}
	lineID, err := sharedDomain.ParseID(c.Param("lineId"))
	if err != nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "validation_error", "Invalid line id", nil)
		return
	}
	result, err := h.svc.CreateRepairForLine(c.Request.Context(), tenantID, moveEventID, lineID, actorID)
	if err != nil {
		h.mapError(c, "CreateRepair", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Repair created", result)
}

// Finalize locks the settlement and emits the settlement event.
func (h *LeaseSettlementHandler) Finalize(c *gin.Context) {
	tenantID, actorID, moveEventID, ok := h.ctx(c)
	if !ok {
		return
	}
	result, err := h.svc.Finalize(c.Request.Context(), tenantID, moveEventID, actorID)
	if err != nil {
		h.mapError(c, "FinalizeSettlement", err, tenantID)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Settlement finalized", result)
}
