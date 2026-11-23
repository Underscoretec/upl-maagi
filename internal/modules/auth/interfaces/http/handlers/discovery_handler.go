package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// DiscoveryHandler handles authentication method discovery HTTP requests
type DiscoveryHandler struct {
	discoveryService *services.DiscoveryService
}

// NewDiscoveryHandler creates a new discovery handler
func NewDiscoveryHandler(discoveryService *services.DiscoveryService) *DiscoveryHandler {
	return &DiscoveryHandler{
		discoveryService: discoveryService,
	}
}

// DiscoverAuthMethods handles POST /api/v1/auth/discover
// @Summary Discover authentication methods
// @Description Returns available authentication methods for an email or phone identifier.
// @Description This endpoint is designed to NOT reveal whether an account exists (security).
// @Tags auth
// @Accept json
// @Produce json
// @Param request body object{identifier=string} true "Discovery request with email or phone"
// @Success 200 {object} presentation.SuccessResponse{data=services.DiscoverResponse}
// @Failure 400 {object} presentation.APIErrorResponse
// @Failure 429 {object} presentation.APIErrorResponse
// @Router /api/v1/auth/discover [post]
func (h *DiscoveryHandler) DiscoverAuthMethods(c *gin.Context) {
	type DiscoverRequest struct {
		Identifier string `json:"identifier" binding:"required"`
	}

	var req DiscoverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request payload", err)
		return
	}

	// Validate identifier format
	if err := h.discoveryService.ValidateIdentifier(req.Identifier); err != nil {
		if validationErr, ok := err.(*domain.ValidationError); ok {
			presentation.SendErrorResponseWithCode(c, http.StatusBadRequest,
				"INVALID_IDENTIFIER", validationErr.Error(), nil)
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, err.Error(), err)
		return
	}

	// Discover available methods
	response, err := h.discoveryService.DiscoverMethods(c.Request.Context(), req.Identifier)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError,
			"Failed to discover authentication methods", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK,
		"Authentication methods discovered", response)
}
