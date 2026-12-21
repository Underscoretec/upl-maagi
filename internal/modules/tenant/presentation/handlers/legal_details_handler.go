package handlers

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tenant/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

type legalDetailsSaver interface {
	Save(ctx context.Context, tenantID domain.ID, values map[string]any) (*services.TenantDTO, error)
}

// LegalDetailsHandler serves PUT /tenants/current/legal-details.
type LegalDetailsHandler struct {
	service legalDetailsSaver
}

func NewLegalDetailsHandler(service legalDetailsSaver) *LegalDetailsHandler {
	if service == nil {
		panic("handlers.NewLegalDetailsHandler: service is required")
	}
	return &LegalDetailsHandler{service: service}
}

// Save replaces the current agency's legal details. The body holds the values
// keyed by the field keys of the country's business_registration form.
// 422 legal_details_invalid lists the rejected fields ({field, code}); 422
// legal_details_unavailable means the country has no such form yet.
func (h *LegalDetailsHandler) Save(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}
	var req struct {
		Values map[string]any `json:"values"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Values == nil {
		presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "invalid_request", "Invalid request payload", err)
		return
	}

	tenant, err := h.service.Save(c.Request.Context(), tenantID, req.Values)
	if err != nil {
		var invalid *services.LegalDetailsInvalidError
		switch {
		case errors.As(err, &invalid):
			presentation.SendErrorResponseWithDetails(c, http.StatusUnprocessableEntity, "legal_details_invalid",
				"Some legal details are missing or invalid", map[string]any{"fields": invalid.Fields})
		case errors.Is(err, services.ErrLegalDetailsUnavailable):
			presentation.SendErrorResponseWithCode(c, http.StatusUnprocessableEntity, "legal_details_unavailable",
				"Legal details are not available for this country yet", nil)
		default:
			presentation.SendErrorResponseWithCode(c, http.StatusInternalServerError, "legal_details_save_failed",
				"Failed to save legal details", err)
		}
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Legal details updated", tenant)
}
