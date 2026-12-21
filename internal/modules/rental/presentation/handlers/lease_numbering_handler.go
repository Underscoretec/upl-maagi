package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/modules/rental/presentation/dto"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/numbering"
	"maagi/internal/shared/presentation"
)

// LeaseNumberingHandler handles HTTP requests for the tenant lease numbering scheme feature.
type LeaseNumberingHandler struct {
	svc *rentalServices.LeaseNumberingService
}

// NewLeaseNumberingHandler creates a new LeaseNumberingHandler.
func NewLeaseNumberingHandler(svc *rentalServices.LeaseNumberingService) *LeaseNumberingHandler {
	return &LeaseNumberingHandler{svc: svc}
}

// extractTenantID is a helper that reads tenant_id from the gin context and
// converts it to a domain.ID.  It writes the appropriate error response and
// returns (zero-value, false) when the value is absent or malformed.
func (h *LeaseNumberingHandler) extractTenantID(c *gin.Context) (domain.ID, bool) {
	val, exists := c.Get("tenant_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "Tenant ID not found in context", nil)
		return domain.ID{}, false
	}
	switch v := val.(type) {
	case domain.ID:
		return v, true
	case string:
		id, err := domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID format", err)
			return domain.ID{}, false
		}
		return id, true
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid tenant ID type", nil)
		return domain.ID{}, false
	}
}

// extractUserID is a helper that reads user_id from the gin context.
func (h *LeaseNumberingHandler) extractUserID(c *gin.Context) (domain.ID, bool) {
	val, exists := c.Get("user_id")
	if !exists {
		presentation.SendErrorResponse(c, http.StatusUnauthorized, "User ID not found in context", nil)
		return domain.ID{}, false
	}
	switch v := val.(type) {
	case domain.ID:
		return v, true
	case string:
		id, err := domain.ParseID(v)
		if err != nil {
			presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID format", err)
			return domain.ID{}, false
		}
		return id, true
	default:
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Invalid user ID type", nil)
		return domain.ID{}, false
	}
}

// schemeToResponse converts a domain scheme to the DTO response.
// The optional samples slice is attached when provided (active scheme endpoint).
func schemeToResponse(scheme *rentalDomain.LeaseNumberingScheme, confirmed bool, samples []string) dto.LeaseNumberingSchemeResponse {
	resp := dto.LeaseNumberingSchemeResponse{
		ID:            scheme.ID.String(),
		Template:      scheme.Template,
		Prefix:        scheme.Prefix,
		SeqResetMode:  string(scheme.SeqResetMode),
		SeqPadding:    scheme.SeqPadding,
		EffectiveFrom: scheme.EffectiveFrom.Format("2006-01-02T15:04:05Z07:00"),
		Confirmed:     confirmed,
		Samples:       samples,
	}
	for _, t := range numbering.AvailableTokens(numbering.DocumentTypeLease) {
		resp.AvailableTokens = append(resp.AvailableTokens, dto.NumberingTokenResponse{Token: t.Token, Context: t.Context, AppliesTo: t.AppliesTo})
	}
	if scheme.ReplacedAt != nil {
		s := scheme.ReplacedAt.Format("2006-01-02T15:04:05Z07:00")
		resp.ReplacedAt = &s
	}
	return resp
}

// GetActiveScheme returns the tenant's active numbering scheme together with
// three preview samples generated from that scheme's configuration.
//
// @Summary      Get active lease numbering scheme
// @Description  Returns the current (active) lease numbering scheme for the authenticated tenant, including three example lease numbers.
// @Tags         Lease Numbering
// @Produce      json
// @Success      200  {object}  presentation.SuccessResponse{data=dto.LeaseNumberingSchemeResponse}
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-numbering [get]
func (h *LeaseNumberingHandler) GetActiveScheme(c *gin.Context) {
	tenantID, ok := h.extractTenantID(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()

	scheme, err := h.svc.GetActiveScheme(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to load active lease numbering scheme", err)
		return
	}

	confirmed, err := h.svc.IsSchemeConfirmed(ctx, tenantID)
	if err != nil {
		// Non-fatal: default to false.
		confirmed = false
	}

	// Generate 3 preview samples from the active scheme so the caller can
	// display them in the UI without an extra round-trip.
	samples, _, previewErr := h.svc.PreviewScheme(
		ctx,
		tenantID,
		scheme.Template,
		scheme.Prefix,
		scheme.SeqResetMode,
		scheme.SeqPadding,
		1,
	)
	if previewErr != nil {
		// Non-fatal: return the scheme without samples rather than erroring.
		samples = nil
	}

	resp := schemeToResponse(scheme, confirmed, samples)
	presentation.SendSuccessResponse(c, http.StatusOK, "Active lease numbering scheme retrieved", resp)
}

// UpdateScheme replaces the tenant's active lease numbering scheme.
//
// @Summary      Update lease numbering scheme
// @Description  Archives the current scheme and replaces it with the provided configuration. Resets the confirmation flag.
// @Tags         Lease Numbering
// @Accept       json
// @Produce      json
// @Param        body  body      dto.UpdateLeaseNumberingRequest  true  "New scheme configuration"
// @Success      200   {object}  presentation.SuccessResponse{data=dto.LeaseNumberingSchemeResponse}
// @Failure      400   {object}  presentation.APIErrorResponse
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-numbering [put]
func (h *LeaseNumberingHandler) UpdateScheme(c *gin.Context) {
	tenantID, ok := h.extractTenantID(c)
	if !ok {
		return
	}
	userID, ok := h.extractUserID(c)
	if !ok {
		return
	}

	var req dto.UpdateLeaseNumberingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	ctx := c.Request.Context()

	newScheme, err := h.svc.UpdateScheme(
		ctx,
		tenantID,
		userID,
		req.Template,
		req.Prefix,
		rentalDomain.SequenceResetMode(req.SeqResetMode),
		req.SeqPadding,
		req.StartingNumber,
	)
	if err != nil {
		if presentation.SendNumberingTokenError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Failed to update lease numbering scheme: %s", err.Error()), err)
		return
	}

	resp := schemeToResponse(newScheme, false, nil)
	presentation.SendSuccessResponse(c, http.StatusOK, "Lease numbering scheme updated successfully", resp)
}

// GetSchemeHistory returns all past and present numbering schemes for the tenant.
//
// @Summary      Get lease numbering scheme history
// @Description  Returns all lease numbering scheme versions for the authenticated tenant, newest first.
// @Tags         Lease Numbering
// @Produce      json
// @Success      200  {object}  presentation.SuccessResponse{data=[]dto.LeaseNumberingSchemeResponse}
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-numbering/history [get]
func (h *LeaseNumberingHandler) GetSchemeHistory(c *gin.Context) {
	tenantID, ok := h.extractTenantID(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()

	schemes, err := h.svc.GetSchemeHistory(ctx, tenantID)
	if err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve lease numbering scheme history", err)
		return
	}

	confirmed, err := h.svc.IsSchemeConfirmed(ctx, tenantID)
	if err != nil {
		confirmed = false
	}

	responses := make([]dto.LeaseNumberingSchemeResponse, 0, len(schemes))
	for _, s := range schemes {
		// Confirmed flag only applies to the active (non-replaced) scheme.
		schemeConfirmed := confirmed && s.ReplacedAt == nil
		responses = append(responses, schemeToResponse(s, schemeConfirmed, nil))
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease numbering scheme history retrieved", responses)
}

// PreviewScheme generates three sample lease numbers for a proposed configuration
// and checks for collisions against existing lease numbers.
//
// @Summary      Preview a lease numbering scheme
// @Description  Generates sample lease numbers for the given configuration without persisting anything. Also reports conflicts with existing numbers.
// @Tags         Lease Numbering
// @Accept       json
// @Produce      json
// @Param        body  body      dto.PreviewLeaseNumberingRequest  true  "Scheme configuration to preview"
// @Success      200   {object}  presentation.SuccessResponse{data=dto.PreviewLeaseNumberingResponse}
// @Failure      400   {object}  presentation.APIErrorResponse
// @Failure      401   {object}  presentation.APIErrorResponse
// @Failure      500   {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-numbering/preview [post]
func (h *LeaseNumberingHandler) PreviewScheme(c *gin.Context) {
	tenantID, ok := h.extractTenantID(c)
	if !ok {
		return
	}

	var req dto.PreviewLeaseNumberingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		presentation.SendErrorResponse(c, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	ctx := c.Request.Context()

	samples, conflicts, err := h.svc.PreviewScheme(
		ctx,
		tenantID,
		req.Template,
		req.Prefix,
		rentalDomain.SequenceResetMode(req.SeqResetMode),
		req.SeqPadding,
		req.StartingNumber,
	)
	if err != nil {
		if presentation.SendNumberingTokenError(c, err) {
			return
		}
		presentation.SendErrorResponse(c, http.StatusBadRequest, fmt.Sprintf("Failed to generate lease numbering preview: %s", err.Error()), err)
		return
	}

	// Ensure JSON arrays are never null.
	if samples == nil {
		samples = []string{}
	}
	if conflicts == nil {
		conflicts = []string{}
	}

	resp := dto.PreviewLeaseNumberingResponse{
		Samples:   samples,
		Conflicts: conflicts,
	}
	presentation.SendSuccessResponse(c, http.StatusOK, "Lease numbering preview generated", resp)
}

// ConfirmScheme marks the tenant's current lease numbering scheme as confirmed.
// This must be called after reviewing the preview before proceeding with import.
//
// @Summary      Confirm the active lease numbering scheme
// @Description  Sets the lease_numbering_confirmed flag to true for the authenticated tenant.
// @Tags         Lease Numbering
// @Produce      json
// @Success      200  {object}  presentation.SuccessResponse
// @Failure      401  {object}  presentation.APIErrorResponse
// @Failure      500  {object}  presentation.APIErrorResponse
// @Security     BearerAuth
// @Router       /tenants/current/lease-numbering/confirm [post]
func (h *LeaseNumberingHandler) ConfirmScheme(c *gin.Context) {
	tenantID, ok := h.extractTenantID(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()

	if err := h.svc.ConfirmScheme(ctx, tenantID); err != nil {
		presentation.SendErrorResponse(c, http.StatusInternalServerError, "Failed to confirm lease numbering scheme", err)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Lease numbering scheme confirmed", nil)
}
