package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	"maagi/internal/shared/scheduling"
)

// tenant_settings_generation.go — config reorg axis D: the Settings API for the
// two generation-schedule knobs (renter + owner). Read/patch the per-tenant
// override that seeds generation timing (absolute day-of-month vs relative
// lead-days). See docs/proposals/customizations/generation-scheduling-unification.md.

// generationScheduleDTO is the wire shape for one knob.
type generationScheduleDTO struct {
	Mode        string `json:"mode"`                   // "absolute" | "relative"
	AbsoluteDay int    `json:"absolute_day,omitempty"` // 1..28 (absolute mode)
	LeadDays    int    `json:"lead_days,omitempty"`    // 0..90 (relative mode)
}

func scheduleToDTO(s scheduling.GenerationSchedule) generationScheduleDTO {
	return generationScheduleDTO{
		Mode:        string(s.Mode),
		AbsoluteDay: s.AbsoluteDay,
		LeadDays:    s.LeadDays,
	}
}

func (d generationScheduleDTO) toSchedule() scheduling.GenerationSchedule {
	return scheduling.GenerationSchedule{
		Mode:        scheduling.GenerationScheduleMode(d.Mode),
		AbsoluteDay: d.AbsoluteDay,
		LeadDays:    d.LeadDays,
	}
}

// tenantIDFromContext extracts the gin-context tenant_id (set by auth middleware),
// writing the appropriate error response and returning ok=false on failure.
func (h *TenantSettingsHandler) tenantIDFromContext(c *gin.Context) (domain.ID, bool) {
	v, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return domain.ID{}, false
	}
	tenantID, ok := v.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return domain.ID{}, false
	}
	return tenantID, true
}

// UpdateGenerationSchedulesRequest patches the renter and/or owner schedule. A nil
// field leaves that knob unchanged; a present field replaces it (validated).
type UpdateGenerationSchedulesRequest struct {
	Renter *generationScheduleDTO `json:"renter_generation_schedule,omitempty"`
	Owner  *generationScheduleDTO `json:"owner_generation_schedule,omitempty"`
}

// GenerationSchedulesResponse returns the resolved current values of both knobs.
type GenerationSchedulesResponse struct {
	Renter generationScheduleDTO `json:"renter_generation_schedule"`
	Owner  generationScheduleDTO `json:"owner_generation_schedule"`
}

// GetGenerationSchedules handles GET /api/v1/tenants/current/generation-schedules.
// Returns the resolved (L0+L2) renter and owner generation schedules.
func (h *TenantSettingsHandler) GetGenerationSchedules(c *gin.Context) {
	tenantID, ok := h.tenantIDFromContext(c)
	if !ok {
		return
	}

	renter, err := h.repo.GetRenterGenerationSchedule(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to resolve renter_generation_schedule",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read generation schedules", err)
		return
	}
	owner, err := h.repo.GetOwnerGenerationSchedule(c.Request.Context(), tenantID)
	if err != nil {
		h.logger.Error("failed to resolve owner_generation_schedule",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read generation schedules", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Generation schedules retrieved successfully",
		GenerationSchedulesResponse{
			Renter: scheduleToDTO(renter),
			Owner:  scheduleToDTO(owner),
		})
}

// UpdateGenerationSchedules handles PATCH /api/v1/tenants/current/generation-schedules.
// Each supplied knob is validated (mode absolute|relative; absolute_day 1..28;
// lead_days 0..90) and persisted; omitted knobs are left unchanged. Returns the
// resolved current values.
func (h *TenantSettingsHandler) UpdateGenerationSchedules(c *gin.Context) {
	tenantID, ok := h.tenantIDFromContext(c)
	if !ok {
		return
	}

	var req UpdateGenerationSchedulesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}
	if req.Renter == nil && req.Owner == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
			"TENANT_GENERATION_SCHEDULE_EMPTY",
			"at least one of renter_generation_schedule or owner_generation_schedule must be supplied",
			nil)
		return
	}

	if req.Renter != nil {
		sched := req.Renter.toSchedule()
		if err := sched.Valid(); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"TENANT_INVALID_GENERATION_SCHEDULE", err.Error(), nil)
			return
		}
		if err := h.repo.UpdateRenterGenerationSchedule(c.Request.Context(), tenantID, &sched); err != nil {
			h.logger.Error("failed to update renter_generation_schedule",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update generation schedules", err)
			return
		}
	}
	if req.Owner != nil {
		sched := req.Owner.toSchedule()
		if err := sched.Valid(); err != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"TENANT_INVALID_GENERATION_SCHEDULE", err.Error(), nil)
			return
		}
		if err := h.repo.UpdateOwnerGenerationSchedule(c.Request.Context(), tenantID, &sched); err != nil {
			h.logger.Error("failed to update owner_generation_schedule",
				domain.Field{Key: "tenant_id", Value: tenantID.String()},
				domain.Field{Key: "error", Value: err.Error()})
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update generation schedules", err)
			return
		}
	}

	// Echo back the resolved current values.
	renter, _ := h.repo.GetRenterGenerationSchedule(c.Request.Context(), tenantID)
	owner, _ := h.repo.GetOwnerGenerationSchedule(c.Request.Context(), tenantID)
	presentation.SendSuccessResponse(c, http.StatusOK, "Generation schedules updated successfully",
		GenerationSchedulesResponse{
			Renter: scheduleToDTO(renter),
			Owner:  scheduleToDTO(owner),
		})
}
