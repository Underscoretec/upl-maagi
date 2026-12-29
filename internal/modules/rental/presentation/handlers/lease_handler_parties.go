package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/rental/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// AddLeaseParty adds a party to a lease
// @Summary Add a party to a lease
// @Description Add a renter as a party to a lease (co-renter, guarantor, etc.)
// @Tags Lease Parties
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param party body services.AddLeasePartyRequest true "Party data"
// @Success 201 {object} services.LeasePartyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Failure 409 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/parties [post]
func (h *LeaseHandler) AddLeaseParty(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	var req services.AddLeasePartyRequest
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

	response, err := h.leaseService.AddLeaseParty(c.Request.Context(), leaseID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		if errors.Is(err, services.ErrInvalidLeaseData) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "rental.lease.party_invalid", err.Error(), nil)
			return
		}
		statusCode := http.StatusInternalServerError
		message := "Failed to add party to lease"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrLeasePartyAlreadyExists:
			statusCode = http.StatusConflict
			message = "Renter is already a party to this lease"
		case services.ErrInvalidPartyRole:
			statusCode = http.StatusBadRequest
			message = "Invalid party role"
		case services.ErrUnauthorizedLeaseAccess:
			statusCode = http.StatusForbidden
			message = "Unauthorized access to lease"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusCreated, "Party added to lease successfully", response)
}

// GetLeaseParties retrieves all parties for a lease
// @Summary Get lease parties
// @Description Get all parties associated with a lease
// @Tags Lease Parties
// @Produce json
// @Param id path string true "Lease ID"
// @Success 200 {object} services.LeasePartiesResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/parties [get]
func (h *LeaseHandler) GetLeaseParties(c *gin.Context) {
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

	response, err := h.leaseService.GetLeaseParties(c.Request.Context(), leaseID, tenantIDParsed)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to get lease parties"

		if err == services.ErrLeaseNotFound {
			statusCode = http.StatusNotFound
			message = "Lease not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease parties retrieved successfully", response)
}

// UpdateLeaseParty updates a party on a lease
// @Summary Update a lease party
// @Description Update a party's details (role, signing status, etc.)
// @Tags Lease Parties
// @Accept json
// @Produce json
// @Param id path string true "Lease ID"
// @Param partyId path string true "Party ID"
// @Param party body services.UpdateLeasePartyRequest true "Updated party data"
// @Success 200 {object} services.LeasePartyResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/parties/{partyId} [patch]
func (h *LeaseHandler) UpdateLeaseParty(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	partyID, err := domain.ParseID(c.Param("party_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid party ID", err)
		return
	}

	var req services.UpdateLeasePartyRequest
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

	response, err := h.leaseService.UpdateLeaseParty(c.Request.Context(), leaseID, partyID, req, tenantIDParsed, userIDParsed)
	if err != nil {
		if errors.Is(err, services.ErrInvalidLeaseData) {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest, "rental.lease.party_invalid", err.Error(), nil)
			return
		}
		statusCode := http.StatusInternalServerError
		message := "Failed to update lease party"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrLeasePartyNotFound:
			statusCode = http.StatusNotFound
			message = "Party not found"
		case services.ErrInvalidPartyRole:
			statusCode = http.StatusBadRequest
			message = "Invalid party role"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease party updated successfully", response)
}

// RemoveLeaseParty removes a party from a lease
// @Summary Remove a party from a lease
// @Description Remove a party from a lease (soft delete - marks as inactive)
// @Tags Lease Parties
// @Produce json
// @Param id path string true "Lease ID"
// @Param partyId path string true "Party ID"
// @Param reason query string false "Reason for removal"
// @Success 200 {object} presentation.SuccessResponse
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 401 {object} presentation.APIErrorResponse
// @Failure 404 {object} presentation.APIErrorResponse
// @Security BearerAuth
// @Router /leases/{id}/parties/{partyId} [delete]
func (h *LeaseHandler) RemoveLeaseParty(c *gin.Context) {
	leaseID, err := domain.ParseID(c.Param("id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid lease ID", err)
		return
	}

	partyID, err := domain.ParseID(c.Param("party_id"))
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid party ID", err)
		return
	}

	reason := c.Query("reason")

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

	err = h.leaseService.RemoveLeaseParty(c.Request.Context(), leaseID, partyID, tenantIDParsed, userIDParsed, reason)
	if err != nil {
		statusCode := http.StatusInternalServerError
		message := "Failed to remove party from lease"

		switch err {
		case services.ErrLeaseNotFound:
			statusCode = http.StatusNotFound
			message = "Lease not found"
		case services.ErrLeasePartyNotFound:
			statusCode = http.StatusNotFound
			message = "Party not found"
		}

		presentation.SendErrorResponse(c, statusCode, message, err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Party removed from lease successfully", nil)
}
