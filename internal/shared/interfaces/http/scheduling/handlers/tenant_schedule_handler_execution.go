package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// RunNow triggers immediate execution of a specific schedule
// @Summary Run schedule now
// @Description Immediately executes the specified schedule once (bypassing cron) after verifying tenant ownership
// @Tags Schedules
// @Produce json
// @Security BearerAuth
// @Param id path string true "Schedule ID"
// @Success 202 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/{id}/run-now [post]
func (h *TenantScheduleHandler) RunNow(c *gin.Context) {
	// Ensure tenant context
	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}

	// Parse schedule ID
	scheduleID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest,
			"Invalid schedule ID", err)
		return
	}

	// Verify schedule belongs to tenant
	schedule, err := h.tenantScheduleRepo.FindByIDAndTenant(c.Request.Context(), scheduleID, tenantID.(domain.ID))
	if err != nil {
		if domainErr, ok := err.(*domain.DomainError); ok && domainErr.Type == "not_found" {
			presentation.SendErrorResponse(c, http.StatusNotFound,
				"Schedule not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to verify schedule", err)
		return
	}

	// Choose execution mode (force bypasses CanRun checks)
	force := c.Query("force") == "true"
	var execErr error
	if force {
		execErr = h.executor.ExecuteScheduleNow(schedule.ID)
	} else {
		// If not force, ensure schedule is eligible
		if !schedule.CanRun() {
			presentation.SendErrorResponse(c, http.StatusConflict,
				"Schedule cannot run now (not due or inactive). Append ?force=true to bypass for testing.", nil)
			return
		}
		execErr = h.executor.ExecuteSchedule(schedule.ID)
	}
	if execErr != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to trigger schedule execution", execErr)
		return
	}

	// Try to fetch latest execution to return ID
	latest, _ := h.executionRepo.FindLatestByScheduleID(c.Request.Context(), schedule.ID)

	response := map[string]interface{}{
		"schedule_id":  schedule.ID.String(),
		"status":       "queued",
		"triggered_at": time.Now().UTC(),
	}
	if latest != nil {
		response["execution_id"] = latest.ID.String()
	}

	h.logger.Info("RunNow triggered for schedule",
		domain.Field{Key: "schedule_id", Value: schedule.ID},
		domain.Field{Key: "tenant_id", Value: schedule.TenantID})

	presentation.SendSuccessResponse(c, http.StatusAccepted,
		"Schedule execution triggered", response)
}

// RunAllDue triggers execution for all due schedules for the current tenant
// @Summary Run all due schedules
// @Description Executes all tenant schedules that are due now. Use `?force=true` to bypass eligibility checks.
// @Tags Schedules
// @Produce json
// @Security BearerAuth
// @Param force query bool false "Force execution even if not due (testing)"
// @Success 202 {object} presentation.SuccessResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /api/v1/schedules/run-due [post]
func (h *TenantScheduleHandler) RunAllDue(c *gin.Context) {
	// Tenant context
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized,
			"Tenant not specified", nil)
		return
	}
	tenantID := tenantIDVal.(domain.ID)

	// Determine force mode
	force := c.Query("force") == "true"

	// Find due schedules (global) and filter by tenant
	now := time.Now()
	schedules, err := h.tenantScheduleRepo.FindActiveSchedulesDueForExecution(c.Request.Context(), now)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to find due schedules", err)
		return
	}

	triggered := 0
	skipped := 0
	failed := 0
	triggeredIDs := []string{}

	for _, s := range schedules {
		if s.TenantID != tenantID {
			continue
		}

		var execErr error
		if force {
			execErr = h.executor.ExecuteScheduleNow(s.ID)
		} else {
			if !s.CanRun() {
				skipped++
				continue
			}
			execErr = h.executor.ExecuteSchedule(s.ID)
		}

		if execErr != nil {
			failed++
			if h.logger != nil {
				h.logger.Warn("Failed to trigger due schedule",
					domain.Field{Key: "schedule_id", Value: s.ID.String()},
					domain.Field{Key: "error", Value: execErr.Error()})
			}
			continue
		}
		triggered++
		triggeredIDs = append(triggeredIDs, s.ID.String())
	}

	if h.logger != nil {
		h.logger.Info("RunAllDue completed",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "triggered", Value: triggered},
			domain.Field{Key: "skipped", Value: skipped},
			domain.Field{Key: "failed", Value: failed},
			domain.Field{Key: "force", Value: force})
	}

	presentation.SendSuccessResponse(c, http.StatusAccepted,
		"Triggered due schedules",
		map[string]interface{}{
			"triggered":     triggered,
			"skipped":       skipped,
			"failed":        failed,
			"force":         force,
			"triggered_ids": triggeredIDs,
			"evaluated_at":  time.Now().UTC(),
		},
	)
}
