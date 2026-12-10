// Package handlers — dial_code_handler.go
//
// HTTP handler for GET /api/v1/customizations/dial-code — returns the
// tenant's default E.164 dial code as resolved by DialCodeResolver.
//
// Kept separate from CustomizationsHandler because the concerns are
// distinct (dial-code resolution vs. financial-group data resolution)
// and the port shape is different. Same pattern as UISchemaHandler.
//
// Empty string is a valid response (HTTP 200 with dial_code=""), not
// an error. The frontend PhoneInput's country picker interprets it as
// "no default; the picker starts at 'International' and requires the
// user to type full E.164". Silently 500-ing on missing L1 would
// obscure legitimate untenanted deployments; hardcoded fallback would
// re-introduce the phone-mangler bug item #1 fixed.
package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/tenant/application/resolvers"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// dialCodeResolver is the narrow port the handler depends on. Concrete
// implementation is resolvers.DialCodeResolver, wired in bootstrap.
type dialCodeResolver interface {
	ResolvePhoneDefaults(ctx context.Context, tenantID domain.ID) (resolvers.PhoneDefaults, error)
	PlatformPhoneDefaults(ctx context.Context) resolvers.PhoneDefaults
}

// DialCodeHandler serves the dial-code read endpoint.
type DialCodeHandler struct {
	resolver dialCodeResolver
}

// NewDialCodeHandler constructs the handler. Fail-loud on nil so
// bootstrap wiring bugs surface at startup, not at first request.
func NewDialCodeHandler(resolver dialCodeResolver) *DialCodeHandler {
	if resolver == nil {
		panic("handlers.NewDialCodeHandler: resolver is required")
	}
	return &DialCodeHandler{resolver: resolver}
}

// GetDialCode returns the tenant's default dial code.
// Route: GET /api/v1/customizations/dial-code
func (h *DialCodeHandler) GetDialCode(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	defaults, err := h.resolver.ResolvePhoneDefaults(c.Request.Context(), tenantID)
	if err != nil {
		presentation.SendErrorResponseWithCode(
			c,
			http.StatusInternalServerError,
			"CUSTOMIZATIONS_DIAL_CODE_RESOLVE_FAILED",
			"Failed to resolve default dial code",
			err,
		)
		return
	}

	presentation.SendSuccessResponse(c, http.StatusOK, "Default dial code resolved", defaults)
}

// GetPublicPhoneDefaults returns the platform's phone defaults for screens
// shown before sign-in (the dial code and preferred countries; no agency).
// Route: GET /api/v1/phone-defaults (public)
func (h *DialCodeHandler) GetPublicPhoneDefaults(c *gin.Context) {
	presentation.SendSuccessResponse(c, http.StatusOK, "Phone defaults resolved", h.resolver.PlatformPhoneDefaults(c.Request.Context()))
}
