package http

import (
	"errors"
	"strconv"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
)

// extractTenantID extracts the tenant ID from the Gin context
func extractTenantID(c *gin.Context) (sharedDomain.ID, error) {
	tenantIDValue, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, errors.New("tenant_id not found in context")
	}

	tenantIDStr, ok := tenantIDValue.(sharedDomain.ID)
	if !ok {
		return sharedDomain.ID{}, errors.New("invalid tenant_id in context")
	}

	return tenantIDStr, nil
}

// extractUserID extracts the user ID from the Gin context
func extractUserID(c *gin.Context) (sharedDomain.ID, error) {
	userIDValue, exists := c.Get("user_id")
	if !exists {
		return sharedDomain.ID{}, errors.New("user_id not found in context")
	}

	userIDStr, ok := userIDValue.(sharedDomain.ID)
	if !ok {
		return sharedDomain.ID{}, errors.New("invalid user_id in context")
	}

	return userIDStr, nil
}

// parseIntQueryParam parses an integer query parameter with a default value
func parseIntQueryParam(value string, defaultValue int) int {
	if value == "" {
		return defaultValue
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return defaultValue
	}

	return parsed
}
