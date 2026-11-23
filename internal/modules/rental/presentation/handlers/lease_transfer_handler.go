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

// LeaseTransferHandler handles lease transfer endpoints
type LeaseTransferHandler struct {
	transferService *services.LeaseTransferService
}

// NewLeaseTransferHandler creates a new lease transfer handler
func NewLeaseTransferHandler(transferService *services.LeaseTransferService) *LeaseTransferHandler {
	return &LeaseTransferHandler{
		transferService: transferService,
	}
}

// CreateTransferHTTPRequest is the HTTP request body for creating a transfer
type CreateTransferHTTPRequest struct {
	ToRenterID     string        `json:"to_renter_id" binding:"required"`
	TransferType   string        `json:"transfer_type" binding:"required"`
	EffectiveDate  string        `json:"effective_date" binding:"required"`
	Description    string        `json:"description" binding:"required"`
	DepositAction  string        `json:"deposit_action,omitempty"`
	NewMonthlyRent *domain.Money `json:"new_monthly_rent,omitempty"`
	TransferFee    *domain.Money `json:"transfer_fee,omitempty"`
}

// UpdateTransferHTTPRequest is the HTTP request body for updating a draft transfer
type UpdateTransferHTTPRequest struct {
	Description       *string       `json:"description,omitempty"`
	EffectiveDate     *string       `json:"effective_date,omitempty"`
	DepositAction     *string       `json:"deposit_action,omitempty"`
	NewMonthlyRent    *domain.Money `json:"new_monthly_rent,omitempty"`
	TransferFee       *domain.Money `json:"transfer_fee,omitempty"`
	SignedContractURL *string       `json:"signed_contract_url,omitempty"`
}

// RejectTransferHTTPRequest is the HTTP request body for rejecting a transfer
type RejectTransferHTTPRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// CreateTransfer creates a new draft transfer for a lease
// @Summary Create lease transfer
// @Description Create a new transfer in draft status for an active lease
// @Tags Lease Transfers
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param request body CreateTransferHTTPRequest true "Transfer data"
// @Success 201 {object} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers [post]
func (h *LeaseTransferHandler) CreateTransfer(c *gin.Context) {
	leaseID, tenantID, userID, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	var req CreateTransferHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	toRenterID, err := domain.ParseID(req.ToRenterID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid to_renter_id", err)
		return
	}

	effectiveDate, err := time.Parse("2006-01-02", req.EffectiveDate)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid effective_date format, expected YYYY-MM-DD", err)
		return
	}

	svcReq := services.CreateTransferRequest{
		LeaseID:        leaseID,
		ToRenterID:     toRenterID,
		TransferType:   rentalDomain.TransferType(req.TransferType),
		EffectiveDate:  effectiveDate,
		Description:    req.Description,
		DepositAction:  rentalDomain.DepositAction(req.DepositAction),
		NewMonthlyRent: req.NewMonthlyRent,
		TransferFee:    req.TransferFee,
	}

	transfer, err := h.transferService.CreateTransfer(c.Request.Context(), svcReq, tenantID, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrLeaseNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrTransferLeaseNotActive) || errors.Is(err, services.ErrTransferSameRenter) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Transfer created", transfer)
}

// ListTransfers lists all transfers for a lease
// @Summary List lease transfers
// @Description List all transfers for a specific lease
// @Tags Lease Transfers
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {array} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers [get]
func (h *LeaseTransferHandler) ListTransfers(c *gin.Context) {
	leaseID, tenantID, _, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	transfers, err := h.transferService.ListTransfers(c.Request.Context(), leaseID, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to list transfers", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transfers retrieved", transfers)
}

// GetTransfer retrieves a single transfer
// @Summary Get lease transfer
// @Description Get a specific transfer by ID
// @Tags Lease Transfers
// @Produce json
// @Param id path string true "Lease ID"
// @Param transferId path string true "Transfer ID"
// @Success 200 {object} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers/{transferId} [get]
func (h *LeaseTransferHandler) GetTransfer(c *gin.Context) {
	_, tenantID, _, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	transferIDStr := c.Param("transfer_id")
	transferID, err := domain.ParseID(transferIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transfer ID", err)
		return
	}

	transfer, err := h.transferService.GetTransfer(c.Request.Context(), transferID, tenantID)
	if err != nil {
		if errors.Is(err, services.ErrTransferNotFound) {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Transfer not found", err)
			return
		}
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get transfer", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transfer retrieved", transfer)
}

// UpdateTransfer updates a draft transfer
// @Summary Update lease transfer
// @Description Update a draft transfer (only draft transfers can be updated)
// @Tags Lease Transfers
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param transferId path string true "Transfer ID"
// @Param request body UpdateTransferHTTPRequest true "Transfer update data"
// @Success 200 {object} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers/{transferId} [patch]
func (h *LeaseTransferHandler) UpdateTransfer(c *gin.Context) {
	_, tenantID, userID, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	transferIDStr := c.Param("transfer_id")
	transferID, err := domain.ParseID(transferIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transfer ID", err)
		return
	}

	var req UpdateTransferHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	svcReq := services.UpdateTransferRequest{
		Description:       req.Description,
		NewMonthlyRent:    req.NewMonthlyRent,
		TransferFee:       req.TransferFee,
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
	if req.DepositAction != nil {
		action := rentalDomain.DepositAction(*req.DepositAction)
		svcReq.DepositAction = &action
	}

	transfer, err := h.transferService.UpdateTransfer(c.Request.Context(), transferID, tenantID, userID, svcReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrTransferNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrTransferNotEditable) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transfer updated", transfer)
}

// ApproveTransfer approves a transfer and applies changes to the lease
// @Summary Approve lease transfer
// @Description Approve a pending transfer, applying renter change to the lease
// @Tags Lease Transfers
// @Produce json
// @Param id path string true "Lease ID"
// @Param transferId path string true "Transfer ID"
// @Success 200 {object} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers/{transferId}/approve [post]
func (h *LeaseTransferHandler) ApproveTransfer(c *gin.Context) {
	_, tenantID, userID, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	transferIDStr := c.Param("transfer_id")
	transferID, err := domain.ParseID(transferIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transfer ID", err)
		return
	}

	transfer, err := h.transferService.ApproveTransfer(c.Request.Context(), transferID, tenantID, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrTransferNotFound) || errors.Is(err, services.ErrLeaseNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, services.ErrTransferLeaseNotActive) {
			status = http.StatusBadRequest
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transfer approved and applied", transfer)
}

// RejectTransfer rejects a transfer
// @Summary Reject lease transfer
// @Description Reject a pending transfer with a reason
// @Tags Lease Transfers
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param transferId path string true "Transfer ID"
// @Param request body RejectTransferHTTPRequest true "Rejection data"
// @Success 200 {object} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers/{transferId}/reject [post]
func (h *LeaseTransferHandler) RejectTransfer(c *gin.Context) {
	_, tenantID, userID, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	transferIDStr := c.Param("transfer_id")
	transferID, err := domain.ParseID(transferIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transfer ID", err)
		return
	}

	var req RejectTransferHTTPRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body: reason is required", err)
		return
	}

	svcReq := services.RejectTransferRequest{
		Reason: req.Reason,
	}

	transfer, err := h.transferService.RejectTransfer(c.Request.Context(), transferID, tenantID, userID, svcReq)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrTransferNotFound) {
			status = http.StatusNotFound
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transfer rejected", transfer)
}

// CancelTransfer cancels a transfer
// @Summary Cancel lease transfer
// @Description Cancel a draft, pending, or approved transfer
// @Tags Lease Transfers
// @Produce json
// @Param id path string true "Lease ID"
// @Param transferId path string true "Transfer ID"
// @Success 200 {object} rentalDomain.LeaseTransfer
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/transfers/{transferId}/cancel [post]
func (h *LeaseTransferHandler) CancelTransfer(c *gin.Context) {
	_, tenantID, userID, err := h.extractLeaseContext(c)
	if err != nil {
		return
	}

	transferIDStr := c.Param("transfer_id")
	transferID, err := domain.ParseID(transferIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid transfer ID", err)
		return
	}

	transfer, err := h.transferService.CancelTransfer(c.Request.Context(), transferID, tenantID, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, services.ErrTransferNotFound) {
			status = http.StatusNotFound
		}
		presentation.SendErrorResponse(c, status, err.Error(), err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Transfer cancelled", transfer)
}

// extractLeaseContext extracts leaseID, tenantID, and userID from the gin context
func (h *LeaseTransferHandler) extractLeaseContext(c *gin.Context) (domain.ID, domain.ID, domain.ID, error) {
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
