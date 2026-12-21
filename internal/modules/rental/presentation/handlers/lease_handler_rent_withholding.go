package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/presentation"
)

// RentWithholdingRuleResponse says whether the agency's country lets renters withhold the owner's tax from
// the rent, and on what terms.
type RentWithholdingRuleResponse struct {
	Available bool                              `json:"available"`
	Rule      *services.RentWithholdingRuleView `json:"rule,omitempty"`
}

// GetRentWithholdingRule returns the renter withholding rule in force on a day
// @Summary Renter withholding rule of the agency's country
// @Description Which renter types (and, when limited, lease types) may withhold the owner's tax instalment from the rent, the rates by owner category, the rent notice label and the proofs the renter gives. From the country pack, for the fiscal year of the date.
// @Tags Leases
// @Produce json
// @Param date query string false "Day the rule applies to, YYYY-MM-DD (default today)"
// @Success 200 {object} RentWithholdingRuleResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /api/v1/leases/withholding-rule [get]
func (h *LeaseHandler) GetRentWithholdingRule(c *gin.Context) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}
	tenantID, err := coerceID(tenantIDValue)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
		return
	}
	on := time.Now().UTC()
	if v := strings.TrimSpace(c.Query("date")); v != "" {
		d, pErr := time.Parse("2006-01-02", v)
		if pErr != nil {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "rental.lease.withholding_dates_invalid", "date must be YYYY-MM-DD", pErr)
			return
		}
		on = d
	}
	rule, err := h.leaseService.GetRentWithholdingRule(c.Request.Context(), tenantID, on)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to read the withholding rule", err)
		return
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "ok", RentWithholdingRuleResponse{Available: rule != nil, Rule: rule})
}
