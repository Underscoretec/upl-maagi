package http

import (
	"net/http"

	documentsServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// AutomationSettingsHandler handles HTTP requests for document automation settings
type AutomationSettingsHandler struct {
	service *documentsServices.AutomationSettingsService
	logger  sharedDomain.Logger
}

// NewAutomationSettingsHandler creates a new automation settings handler
func NewAutomationSettingsHandler(
	service *documentsServices.AutomationSettingsService,
	logger sharedDomain.Logger,
) *AutomationSettingsHandler {
	return &AutomationSettingsHandler{
		service: service,
		logger:  logger,
	}
}

// UpdateAutomationSettingsRequest represents the HTTP request for updating automation settings
type UpdateAutomationSettingsRequest struct {
	AutoReceiptOnPayment         bool              `json:"auto_receipt_on_payment"`
	AutoSendReceiptToRenter      bool              `json:"auto_send_receipt_to_renter"`
	AutoInvoiceOnLeaseActivation bool              `json:"auto_invoice_on_lease_activation"`
	AutoOverdueNotice            bool              `json:"auto_overdue_notice"`
	OverdueNoticeDelayDays       int               `json:"overdue_notice_delay_days"`
	DefaultDocumentLanguage      string            `json:"default_document_language"`
	TemplatePreferences          map[string]string `json:"template_preferences,omitempty"`
}

// GetAutomationSettings handles GET /api/v1/documents/automation-settings
func (h *AutomationSettingsHandler) GetAutomationSettings(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	settings, err := h.service.GetSettings(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get automation settings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Automation settings retrieved successfully", settings)
}

// UpdateAutomationSettings handles PUT /api/v1/documents/automation-settings
func (h *AutomationSettingsHandler) UpdateAutomationSettings(c *gin.Context) {
	tenantID, err := extractTenantID(c)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Unauthorized", err)
		return
	}

	var req UpdateAutomationSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	updates := &domain.DocumentAutomationSettings{
		AutoReceiptOnPayment:         req.AutoReceiptOnPayment,
		AutoSendReceiptToRenter:      req.AutoSendReceiptToRenter,
		AutoInvoiceOnLeaseActivation: req.AutoInvoiceOnLeaseActivation,
		AutoOverdueNotice:            req.AutoOverdueNotice,
		OverdueNoticeDelayDays:       req.OverdueNoticeDelayDays,
		DefaultDocumentLanguage:      req.DefaultDocumentLanguage,
		TemplatePreferences:          req.TemplatePreferences,
	}

	result, err := h.service.UpdateSettings(c.Request.Context(), tenantID, updates)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to update automation settings", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Automation settings updated successfully", result)
}
