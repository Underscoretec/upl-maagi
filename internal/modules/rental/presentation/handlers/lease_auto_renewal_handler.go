package handlers

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// LeaseAutoRenewalHandler handles auto-renewal opt-out endpoints
type LeaseAutoRenewalHandler struct {
	autoRenewalService *services.LeaseAutoRenewalService
}

// NewLeaseAutoRenewalHandler creates a new auto-renewal handler
func NewLeaseAutoRenewalHandler(autoRenewalService *services.LeaseAutoRenewalService) *LeaseAutoRenewalHandler {
	return &LeaseAutoRenewalHandler{
		autoRenewalService: autoRenewalService,
	}
}

// OptOutRenewalHTTPRequest is the HTTP request body for opting out of auto-renewal
type OptOutRenewalHTTPRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// OptOutRenewal opts a lease out of auto-renewal
// @Summary Opt out of auto-renewal
// @Description Disable auto-renewal for an active lease. Can be called by renter or agency.
// @Tags Lease Auto-Renewal
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param request body OptOutRenewalHTTPRequest true "Opt-out reason"
// @Success 200 {object} presentation.APISuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/opt-out-renewal [post]
func (h *LeaseAutoRenewalHandler) OptOutRenewal(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var req OptOutRenewalHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body: reason is required", err)
		return
	}

	svcReq := services.OptOutRenewalRequest{
		Reason: req.Reason,
	}

	err = h.autoRenewalService.OptOutRenewal(c.Request.Context(), leaseID, tenantID, userID, svcReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrLeaseNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrAutoRenewalNotEnabled) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Auto-renewal disabled", nil)
}

// extractContext extracts leaseID, tenantID, and userID from the gin context
func (h *LeaseAutoRenewalHandler) extractContext(c *gin.Context) (domain.ID, domain.ID, domain.ID, error) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		err := fmt.Errorf("unauthorized")
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Organization not found", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	var tenantID domain.ID
	switch v := tenantIDVal.(type) {
	case domain.ID:
		tenantID = v
	case string:
		tenantID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid organization ID", err)
			return domain.ID{}, domain.ID{}, domain.ID{}, err
		}
	default:
		err := fmt.Errorf("bad_request")
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid organization ID format", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	userIDVal, exists := c.Get("user_id")
	if !exists {
		err := fmt.Errorf("unauthorized")
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not found", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	var userID domain.ID
	switch v := userIDVal.(type) {
	case domain.ID:
		userID = v
	case string:
		userID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return domain.ID{}, domain.ID{}, domain.ID{}, err
		}
	default:
		err := fmt.Errorf("bad_request")
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	return leaseID, tenantID, userID, nil
}
