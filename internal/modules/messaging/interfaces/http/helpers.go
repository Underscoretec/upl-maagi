package http

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	sharedDomain "maagi/internal/shared/domain"
)

// extractTenantID extracts the tenant ID from the Gin context
func extractTenantID(c *gin.Context) (sharedDomain.ID, error) {
	tenantIDStr, exists := c.Get("tenant_id")
	if !exists {
		return sharedDomain.ID{}, fmt.Errorf("tenant_id not found in context")
	}

	tenantID, err := sharedDomain.ParseID(fmt.Sprintf("%v", tenantIDStr))
	if err != nil {
		return sharedDomain.ID{}, fmt.Errorf("invalid tenant_id: %w", err)
	}

	return tenantID, nil
}

// extractUserID extracts the user ID from the Gin context
func extractUserID(c *gin.Context) (sharedDomain.ID, error) {
	userIDStr, exists := c.Get("user_id")
	if !exists {
		return sharedDomain.ID{}, fmt.Errorf("user_id not found in context")
	}

	userID, err := sharedDomain.ParseID(fmt.Sprintf("%v", userIDStr))
	if err != nil {
		return sharedDomain.ID{}, fmt.Errorf("invalid user_id: %w", err)
	}

	return userID, nil
}

// parseIDParam parses an ID from a URL parameter
func parseIDParam(c *gin.Context, param string) (sharedDomain.ID, error) {
	idStr := c.Param(param)
	if idStr == "" {
		return sharedDomain.ID{}, fmt.Errorf("%s parameter is required", param)
	}

	id, err := sharedDomain.ParseID(idStr)
	if err != nil {
		return sharedDomain.ID{}, fmt.Errorf("invalid %s: %w", param, err)
	}

	return id, nil
}

// parseOptionalID parses an optional ID string, returning nil if empty
func parseOptionalID(idStr *string) (*sharedDomain.ID, error) {
	if idStr == nil || *idStr == "" {
		return nil, nil
	}

	id, err := sharedDomain.ParseID(*idStr)
	if err != nil {
		return nil, fmt.Errorf("invalid id: %w", err)
	}

	return &id, nil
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

// getPagination extracts pagination from query parameters
func getPagination(c *gin.Context) (page int, pageSize int) {
	page = parseIntQueryParam(c.Query("page"), 1)
	pageSize = parseIntQueryParam(c.Query("page_size"), 20)

	// Enforce limits
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	return page, pageSize
}

// calculateTotalPages calculates total pages from total items and page size
func calculateTotalPages(total int64, pageSize int) int {
	if pageSize <= 0 {
		return 0
	}
	pages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		pages++
	}
	return pages
}

// buildPaginationResponse builds a pagination response
func buildPaginationResponse(page, pageSize int, total int64) PaginationResponse {
	return PaginationResponse{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: calculateTotalPages(total, pageSize),
	}
}
