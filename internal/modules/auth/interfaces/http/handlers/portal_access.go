package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/application/services"
	"maagi/internal/shared/presentation"
)

// sendPortalNotAvailable answers a sign-in refused because the account only holds external personas
// with no route grants (today: vendors, whose portal is planned). Returns false for any other error.
func sendPortalNotAvailable(c *gin.Context, err error) bool {
	if !errors.Is(err, services.ErrPortalNotAvailable) {
		return false
	}
	presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "portal_not_available",
		"Access for your account type is not available yet. Please contact the agency.", err)
	return true
}

// sendTenantNotActive answers 403 with the tenant_suspended / tenant_inactive code when
// sign-in was refused because the user's organization is suspended or deactivated; the
// client signs the user out and shows the message. Returns false for any other error.
func sendTenantNotActive(c *gin.Context, err error) bool {
	switch {
	case errors.Is(err, services.ErrTenantSuspended):
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_suspended",
			"Your organization's account has been suspended. Please contact your administrator.", err)
	case errors.Is(err, services.ErrTenantInactive):
		presentation.SendErrorResponseWithCode(c, http.StatusForbidden, "tenant_inactive",
			"Your organization's account has been deactivated. Please contact support.", err)
	default:
		return false
	}
	return true
}
