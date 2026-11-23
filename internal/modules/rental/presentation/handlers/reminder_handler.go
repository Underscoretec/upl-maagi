package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/presentation"
)

// ReminderHandler handles manual reminder trigger endpoints
type ReminderHandler struct {
	reminderService *services.ReminderService
}

// NewReminderHandler creates a new reminder handler
func NewReminderHandler(reminderService *services.ReminderService) *ReminderHandler {
	return &ReminderHandler{
		reminderService: reminderService,
	}
}

// ProcessRemindersRequest is the request body for triggering reminders
type ProcessRemindersRequest struct {
	// Types to process. If empty, all types are processed.
	// Valid values: "rent_due", "overdue", "lease_expiry"
	Types []string `json:"types,omitempty"`
}

// ProcessReminders manually triggers reminder processing for the current tenant.
// @Summary Process rent reminders
// @Description Manually trigger rent due, overdue, and/or lease expiry reminders for the current tenant
// @Tags Reminders
// @Accept json
// @Produce json
// @Param request body ProcessRemindersRequest false "Reminder types to process"
// @Success 200 {object} presentation.APISuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /reminders/process [post]
func (h *ReminderHandler) ProcessReminders(c *gin.Context) {
	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant context required", fmt.Errorf("unauthorized"))
		return
	}
	tenantID, err := presentation.ParseIDFromContext(tenantIDVal)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}

	var req ProcessRemindersRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
			return
		}
	}

	// Default: process all types
	typesToProcess := req.Types
	if len(typesToProcess) == 0 {
		typesToProcess = []string{"rent_due", "overdue", "lease_expiry"}
	}

	results := make(map[string]string)

	for _, t := range typesToProcess {
		switch t {
		case "rent_due":
			if err := h.reminderService.ProcessRentDueReminders(c.Request.Context(), tenantID); err != nil {
				results["rent_due"] = "error: " + err.Error()
			} else {
				results["rent_due"] = "processed"
			}
		case "overdue":
			if err := h.reminderService.ProcessOverdueReminders(c.Request.Context(), tenantID); err != nil {
				results["overdue"] = "error: " + err.Error()
			} else {
				results["overdue"] = "processed"
			}
		case "lease_expiry":
			if err := h.reminderService.ProcessLeaseExpiryReminders(c.Request.Context(), tenantID); err != nil {
				results["lease_expiry"] = "error: " + err.Error()
			} else {
				results["lease_expiry"] = "processed"
			}
		default:
			results[t] = "unknown reminder type"
		}
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Reminders processed", results)
}
