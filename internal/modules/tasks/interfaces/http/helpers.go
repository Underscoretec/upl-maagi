package http

import (
	"errors"
	"strconv"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
)

// extractTenantID extracts the tenant ID from the Gin context.
func extractTenantID(c *gin.Context) (sharedDomain.ID, error) {
	v, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, errors.New("tenant_id not found in context")
	}
	id, ok := v.(sharedDomain.ID)
	if !ok {
		return sharedDomain.ID{}, errors.New("invalid tenant_id in context")
	}
	return id, nil
}

// extractUserID extracts the authenticated user ID from the Gin context.
func extractUserID(c *gin.Context) (sharedDomain.ID, error) {
	v, exists := c.Get("user_id")
	if !exists {
		return sharedDomain.ID{}, errors.New("user_id not found in context")
	}
	id, ok := v.(sharedDomain.ID)
	if !ok {
		return sharedDomain.ID{}, errors.New("invalid user_id in context")
	}
	return id, nil
}

// parseIntQueryParam parses an integer query parameter with a default value.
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

// splitCSV splits a comma-separated query param, trimming whitespace and
// dropping empty entries.
func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// timeNow is a seam for tests to override "now" if ever needed; defaults to
// the real UTC clock.
var timeNow = func() time.Time { return time.Now().UTC() }
