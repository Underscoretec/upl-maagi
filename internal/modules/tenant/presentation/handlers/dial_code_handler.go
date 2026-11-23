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

	"maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
)

// dialCodeResolver is the narrow port the handler depends on. Concrete
// implementation is resolvers.DialCodeResolver, wired in bootstrap.
type dialCodeResolver interface {
	Resolve(ctx context.Context, tenantID domain.ID) (string, error)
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

// dialCodeResponse is the wire shape (single field so the frontend can
// extend later — e.g. adding country iso2 — without a breaking change).
type dialCodeResponse struct {
	// DialCode is the E.164 dial code (e.g. "+225") or "" when no country
	// pack contributes. Empty is a valid response, not an error.
	DialCode string `json:"dial_code"`
}

// GetDialCode returns the tenant's default dial code.
// Route: GET /api/v1/customizations/dial-code
func (h *DialCodeHandler) GetDialCode(c *gin.Context) {
	tenantID, ok := extractTenantID(c)
	if !ok {
		return
	}

	dial, err := h.resolver.Resolve(c.Request.Context(), tenantID)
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

	presentation.SendSuccessResponse(c, http.StatusOK, "Default dial code resolved", dialCodeResponse{DialCode: dial})
}
