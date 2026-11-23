package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// LeaseAmendmentHandler handles lease amendment endpoints
type LeaseAmendmentHandler struct {
	amendmentService *services.LeaseAmendmentService
}

// NewLeaseAmendmentHandler creates a new lease amendment handler
func NewLeaseAmendmentHandler(amendmentService *services.LeaseAmendmentService) *LeaseAmendmentHandler {
	return &LeaseAmendmentHandler{
		amendmentService: amendmentService,
	}
}

// CreateAmendmentRequest is the HTTP request body for creating an amendment
type CreateAmendmentHTTPRequest struct {
	AmendmentType string         `json:"amendment_type" binding:"required"`
	EffectiveDate string         `json:"effective_date" binding:"required"`
	Description   string         `json:"description" binding:"required"`
	NewRent       *domain.Money  `json:"new_rent,omitempty"`
	NewEndDate    *string        `json:"new_end_date,omitempty"`
	TermChanges   domain.JSONMap `json:"term_changes,omitempty"`
}

// UpdateAmendmentHTTPRequest is the HTTP request body for updating a draft amendment
type UpdateAmendmentHTTPRequest struct {
	Description       *string        `json:"description,omitempty"`
	EffectiveDate     *string        `json:"effective_date,omitempty"`
	NewRent           *domain.Money  `json:"new_rent,omitempty"`
	NewEndDate        *string        `json:"new_end_date,omitempty"`
	TermChanges       domain.JSONMap `json:"term_changes,omitempty"`
	SignedContractURL *string        `json:"signed_contract_url,omitempty"`
}

// ApproveAmendmentHTTPRequest is the HTTP request body for approving an amendment
type ApproveAmendmentHTTPRequest struct {
	SignedContractURL *string `json:"signed_contract_url,omitempty"`
}

// RejectAmendmentHTTPRequest is the HTTP request body for rejecting an amendment
type RejectAmendmentHTTPRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// CreateAmendment creates a new draft amendment for a lease
// @Summary Create lease amendment
// @Description Create a new amendment in draft status for an active lease
// @Tags Lease Amendments
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param request body CreateAmendmentHTTPRequest true "Amendment data"
// @Success 201 {object} rentalDomain.LeaseAmendment
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/amendments [post]
func (h *LeaseAmendmentHandler) CreateAmendment(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	var req CreateAmendmentHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	effectiveDate, err := time.Parse("2006-01-02", req.EffectiveDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid effective_date format, expected YYYY-MM-DD", err)
		return
	}

	var newEndDate *time.Time
	if req.NewEndDate != nil {
		parsed, err := time.Parse("2006-01-02", *req.NewEndDate)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid new_end_date format, expected YYYY-MM-DD", err)
			return
		}
		newEndDate = &parsed
	}

	svcReq := services.CreateAmendmentRequest{
		LeaseID:       leaseID,
		AmendmentType: rentalDomain.AmendmentType(req.AmendmentType),
		EffectiveDate: effectiveDate,
		Description:   req.Description,
		NewRent:       req.NewRent,
		NewEndDate:    newEndDate,
		TermChanges:   req.TermChanges,
	}

	amendment, err := h.amendmentService.CreateAmendment(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrLeaseNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrAmendmentLeaseNotActive) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Amendment created", amendment)
}

// ListAmendments lists all amendments for a lease
// @Summary List lease amendments
// @Description List all amendments for a specific lease
// @Tags Lease Amendments
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {array} rentalDomain.LeaseAmendment
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/amendments [get]
func (h *LeaseAmendmentHandler) ListAmendments(c *gin.Context) {
	leaseID, tenantID, _, err := h.extractContext(c)
	if err != nil {
		return
	}

	amendments, err := h.amendmentService.ListAmendments(c.Request.Context(), leaseID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list amendments", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Amendments retrieved", amendments)
}

// GetAmendment retrieves a single amendment
// @Summary Get lease amendment
// @Description Get a specific amendment by ID
// @Tags Lease Amendments
// @Produce json
// @Param id path string true "Lease ID"
// @Param amdId path string true "Amendment ID"
// @Success 200 {object} rentalDomain.LeaseAmendment
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/amendments/{amdId} [get]
func (h *LeaseAmendmentHandler) GetAmendment(c *gin.Context) {
	_, tenantID, _, err := h.extractContext(c)
	if err != nil {
		return
	}

	amdIDStr := c.Param("amendment_id")
	amdID, err := domain.ParseID(amdIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid amendment ID", err)
		return
	}

	amendment, err := h.amendmentService.GetAmendment(c.Request.Context(), amdID, tenantID)
	if err != nil {
		if errors.Is(err, services.ErrAmendmentNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Amendment not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get amendment", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Amendment retrieved", amendment)
}

// UpdateAmendment updates a draft amendment
// @Summary Update lease amendment
// @Description Update a draft amendment (only draft amendments can be updated)
// @Tags Lease Amendments
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param amdId path string true "Amendment ID"
// @Param request body UpdateAmendmentHTTPRequest true "Amendment update data"
// @Success 200 {object} rentalDomain.LeaseAmendment
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/amendments/{amdId} [patch]
func (h *LeaseAmendmentHandler) UpdateAmendment(c *gin.Context) {
	_, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	amdIDStr := c.Param("amendment_id")
	amdID, err := domain.ParseID(amdIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid amendment ID", err)
		return
	}

	var req UpdateAmendmentHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	svcReq := services.UpdateAmendmentRequest{
		Description:       req.Description,
		NewRent:           req.NewRent,
		TermChanges:       req.TermChanges,
		SignedContractURL: req.SignedContractURL,
	}

	if req.EffectiveDate != nil {
		parsed, err := time.Parse("2006-01-02", *req.EffectiveDate)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid effective_date format, expected YYYY-MM-DD", err)
			return
		}
		svcReq.EffectiveDate = &parsed
	}
	if req.NewEndDate != nil {
		parsed, err := time.Parse("2006-01-02", *req.NewEndDate)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid new_end_date format, expected YYYY-MM-DD", err)
			return
		}
		svcReq.NewEndDate = &parsed
	}

	amendment, err := h.amendmentService.UpdateAmendment(c.Request.Context(), amdID, tenantID, userID, svcReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrAmendmentNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrAmendmentNotEditable) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Amendment updated", amendment)
}

// ApproveAmendment approves an amendment and applies changes to the lease
// @Summary Approve lease amendment
// @Description Approve a pending amendment, applying its changes to the lease
// @Tags Lease Amendments
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param amdId path string true "Amendment ID"
// @Param request body ApproveAmendmentHTTPRequest false "Approval data"
// @Success 200 {object} rentalDomain.LeaseAmendment
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/amendments/{amdId}/approve [post]
func (h *LeaseAmendmentHandler) ApproveAmendment(c *gin.Context) {
	_, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	amdIDStr := c.Param("amendment_id")
	amdID, err := domain.ParseID(amdIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid amendment ID", err)
		return
	}

	var req ApproveAmendmentHTTPRequest
	_ = c.ShouldBindJSON(&req) // optional body

	svcReq := services.ApproveAmendmentRequest{
		SignedContractURL: req.SignedContractURL,
	}

	amendment, err := h.amendmentService.ApproveAmendment(c.Request.Context(), amdID, tenantID, userID, svcReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrAmendmentNotFound) || errors.Is(err, services.ErrLeaseNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrAmendmentLeaseNotActive) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Amendment approved and applied", amendment)
}

// RejectAmendment rejects an amendment
// @Summary Reject lease amendment
// @Description Reject a pending amendment with a reason
// @Tags Lease Amendments
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param amdId path string true "Amendment ID"
// @Param request body RejectAmendmentHTTPRequest true "Rejection data"
// @Success 200 {object} rentalDomain.LeaseAmendment
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/amendments/{amdId}/reject [post]
func (h *LeaseAmendmentHandler) RejectAmendment(c *gin.Context) {
	_, tenantID, userID, err := h.extractContext(c)
	if err != nil {
		return
	}

	amdIDStr := c.Param("amendment_id")
	amdID, err := domain.ParseID(amdIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid amendment ID", err)
		return
	}

	var req RejectAmendmentHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body: reason is required", err)
		return
	}

	svcReq := services.RejectAmendmentRequest{
		Reason: req.Reason,
	}

	amendment, err := h.amendmentService.RejectAmendment(c.Request.Context(), amdID, tenantID, userID, svcReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrAmendmentNotFound) {
			status = http.StatusNotFound
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Amendment rejected", amendment)
}

// extractContext extracts leaseID, tenantID, and userID from the gin context
func (h *LeaseAmendmentHandler) extractContext(c *gin.Context) (domain.ID, domain.ID, domain.ID, error) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	tenantIDVal, exists := c.Get("tenant_id")
	if !exists {
		err := fmt.Errorf("unauthorized")
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return domain.ID{}, domain.ID{}, domain.ID{}, err
	}

	var tenantID domain.ID
	switch v := tenantIDVal.(type) {
	case domain.ID:
		tenantID = v
	case string:
		tenantID, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return domain.ID{}, domain.ID{}, domain.ID{}, err
		}
	default:
		err := fmt.Errorf("bad_request")
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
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
