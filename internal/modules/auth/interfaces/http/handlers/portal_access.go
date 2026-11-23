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
