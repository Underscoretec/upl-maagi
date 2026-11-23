package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// SignLease signs a lease
// @Summary Sign lease
// @Description Mark a lease as signed with contract URL
// @Tags Leases
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param signRequest body services.SignLeaseRequest true "Sign lease data"
// @Success 200 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/sign [post]
func (h *LeaseHandler) SignLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req services.SignLeaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.SignLease(c.Request.Context(), leaseID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to sign lease"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrLeaseAlreadySigned:
			statusCode = http.StatusConflict
			message = "Lease is already signed"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// ActivateLease activates a signed lease
// @Summary Activate lease
// @Description Activate a signed lease
// @Tags Leases
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/activate [post]
func (h *LeaseHandler) ActivateLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.ActivateLease(c.Request.Context(), leaseID, tenantIDParsed, userIDParsed)
	if err != nil {
		// Check for first-payment gate error first (most specific match).
		// TODO(phase-3): frontend maps LEASE_FIRST_PAYMENT_NOT_COLLECTED to
		//   leases.activation.errors.firstPaymentRequired (EN)
		//   baux.activation.erreurs.premierPaiementRequis    (FR)
		if errors.Is(err, rentalDomain.ErrLeaseFirstPaymentNotCollected) {
			presentation.SendErrorResponseWithCode(c, http.StatusConflict,
				"LEASE_FIRST_PAYMENT_NOT_COLLECTED",
				"Lease activation blocked by uncollected first payment", err)
			return
		}

		statusCode := http.StatusInternalServerError
		message := "Failed to activate lease"

		switch {
		case errors.Is(err, services.ErrLeaseNotFound):
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case errors.Is(err, services.ErrInvalidLeaseTransition):
			statusCode = http.StatusBadRequest
			message = "Cannot activate lease in current state"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// TerminateLease terminates an active lease
// @Summary Terminate lease
// @Description Terminate an active lease
// @Tags Leases
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param terminateRequest body services.TerminateLeaseRequest true "Terminate lease data"
// @Success 200 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/terminate [post]
func (h *LeaseHandler) TerminateLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req services.TerminateLeaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.TerminateLease(c.Request.Context(), leaseID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to terminate lease"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrLeaseAlreadyTerminated:
			statusCode = http.StatusConflict
			message = "Lease is already terminated"
		case services.ErrLeaseNotActive:
			statusCode = http.StatusBadRequest
			message = "Lease is not active"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// CancelLease cancels a draft or pending lease
// @Summary Cancel lease
// @Description Cancel a draft or pending lease before it becomes active
// @Tags Leases
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param cancelRequest body services.CancelLeaseRequest true "Cancel lease data"
// @Success 200 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/cancel [post]
func (h *LeaseHandler) CancelLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req services.CancelLeaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.CancelLease(c.Request.Context(), leaseID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to cancel lease"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrInvalidLeaseTransition:
			statusCode = http.StatusBadRequest
			message = "Only draft or pending leases can be cancelled"
		}

		// Check for domain validation error
		if err.Error() != "" && statusCode == http.StatusInternalServerError {
			// If it's a status transition error from domain
			statusCode = http.StatusBadRequest
			message = err.Error()
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease cancelled successfully", response)
}

// RenewLease renews an expiring lease
// @Summary Renew lease
// @Description Renew an expiring lease with new terms
// @Tags Leases
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param renewRequest body services.RenewLeaseRequest true "Renew lease data"
// @Success 200 {object} services.LeaseResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/renew [post]
func (h *LeaseHandler) RenewLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req services.RenewLeaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.RenewLease(c.Request.Context(), leaseID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to renew lease"

		if err == services.ErrLeaseNotFound {
			statusCode = http.StatusNotFound
			message = "Lease not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Operation completed successfully", response)
}

// BulkUpdateLeaseStatus updates the status of multiple leases at once
// @Summary Bulk update lease status
// @Description Update the status of multiple leases in a single operation. The
// @Description response status reflects the aggregate outcome: 200 when every
// @Description item succeeded, 207 Multi-Status when results are mixed, 400
// @Description when every item failed. The body shape (success_count /
// @Description failure_count / per-item results) is identical in all three cases.
// @Tags Leases
// @Accept json
// @Produce json
// @Param request body services.BulkUpdateStatusRequest true "Bulk update request"
// @Success 200 {object} services.BulkUpdateStatusResponse "All items succeeded"
// @Success 207 {object} services.BulkUpdateStatusResponse "Mixed — at least one success and at least one failure"
// @Failure 400 {object} services.BulkUpdateStatusResponse "Every item failed — body still carries per-item errors"
// @Failure 401 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/bulk/status [post]
func (h *LeaseHandler) BulkUpdateLeaseStatus(c *gin.Context) {
	var req services.BulkUpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Get user context
	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID - can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		var err error
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID - can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		var err error
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.BulkUpdateStatus(c.Request.Context(), req, tenantIDParsed, userIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to bulk update leases", err)
		return
	}

	// Aggregate-outcome HTTP status. Without this the outer envelope's
	// success:true was lying to monitoring even when every item failed
	// (F2 in temporal-io-pilot/FOLLOW-UPS.md).
	presentation.SendBulkResponse(c,
		response.SuccessCount, response.FailureCount,
		"Bulk status update completed",
		"Bulk status update completed with partial failures",
		"Bulk status update — every item failed; see data.results[]",
		"LEASE_BULK_ALL_FAILED",
		response,
	)
}

// ValidateLease validates a lease
// @Summary Validate a lease
// @Description Validate a lease and return errors and warnings
// @Tags Leases
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {object} services.LeaseValidationResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/validate [post]
func (h *LeaseHandler) ValidateLease(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	response, err := h.leaseService.ValidateLease(c.Request.Context(), leaseID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to validate lease"

		if err == services.ErrLeaseNotFound {
			statusCode = http.StatusNotFound
			message = "Lease not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease validation completed", response)
}

// GetLeaseAvailableTransitions returns the list of workflow actions available for the
// lease's current status.
// @Summary Get available lease transitions
// @Description List the workflow actions that can be applied to a lease given its current status and the tenant's effective workflow configuration.
// @Tags Leases
// @Produce json
// @Security BearerAuth
// @Param id path string true "Lease ID"
// @Success 200 {object} presentation.SuccessResponse{data=map[string]interface{}}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /leases/{id}/transitions [get]
func (h *LeaseHandler) GetLeaseAvailableTransitions(c *gin.Context) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	tenantIDParsed, ok := tenantID.(domain.ID)
	if !ok {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	lease, err := h.leaseService.GetLease(c.Request.Context(), leaseID, tenantIDParsed)
	if err != nil {
		if err == services.ErrLeaseNotFound {
			presentation.SendErrorResponse(c, http.StatusNotFound, "Lease not found", err)
		} else {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve lease", err)
		}
		return
	}

	transitions, err := h.leaseService.GetAvailableTransitions(c.Request.Context(), lease.Lease.Status, tenantIDParsed)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to get available transitions", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Available transitions retrieved successfully", gin.H{
		"current_status":    lease.Lease.Status,
		"workflow_type":     "lease_lifecycle",
		"available_actions": transitions,
	})
}

// TransitionLease performs a unified status transition on a lease using the
// config-driven workflow engine.
// @Summary Transition lease status
// @Description Perform a workflow-driven status transition on a lease. Use GET /{id}/transitions to discover which actions are currently available.
// @Tags Leases
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Lease ID"
// @Param request body services.TransitionLeaseRequest true "Transition request"
// @Success 200 {object} presentation.SuccessResponse{data=rentalDomain.Lease}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse "Action not available for current status"
// @Failure 500 {object} presentation.APIErrorResponse
// @Router /leases/{id}/transition [post]
func (h *LeaseHandler) TransitionLease(c *gin.Context) {
	leaseIDStr := c.Param("id")
	leaseID, err := domain.ParseID(leaseIDStr)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req services.TransitionLeaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	userID, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User not authenticated", nil)
		return
	}

	tenantID, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant not found", nil)
		return
	}

	// Handle userID — can be either string or domain.ID depending on middleware
	var userIDParsed domain.ID
	switch v := userID.(type) {
	case domain.ID:
		userIDParsed = v
	case string:
		userIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid user ID format", nil)
		return
	}

	// Handle tenantID — can be either string or domain.ID depending on middleware
	var tenantIDParsed domain.ID
	switch v := tenantID.(type) {
	case domain.ID:
		tenantIDParsed = v
	case string:
		tenantIDParsed, err = domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID", err)
			return
		}
	default:
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid tenant ID format", nil)
		return
	}

	result, err := h.leaseService.TransitionLease(c.Request.Context(), leaseID, tenantIDParsed, userIDParsed, req)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to transition lease"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrLeaseTransitionActionNotAvailable:
			statusCode = http.StatusConflict
			message = err.Error()
		case services.ErrInvalidLeaseData:
			statusCode = http.StatusBadRequest
			message = err.Error()
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease transitioned successfully", result)
}
