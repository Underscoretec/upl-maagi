package http

import (
	"errors"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
)

// extractTenantID reads the tenant ID set in the gin context by
// AuthMiddleware/TenantContextMiddleware. Mirrors the identical helper used by
// internal/modules/tasks, internal/modules/documents and internal/modules/messaging.
func extractTenantID(c *gin.Context) (sharedDomain.ID, error) {
	v, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, errors.New("tenant_id not found in context")
	}
	switch id := v.(type) {
	case sharedDomain.ID:
		return id, nil
	case string:
		return sharedDomain.ParseID(id)
	default:
		return sharedDomain.ID{}, errors.New("invalid tenant_id in context")
	}
}
