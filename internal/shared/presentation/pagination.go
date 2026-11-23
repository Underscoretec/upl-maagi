package presentation

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// PaginationParams binds and validates pagination query parameters.
// Usage:
//
//	var pp presentation.PaginationParams
//	if err := c.ShouldBindQuery(&pp); err != nil { ... }
//	pp.Defaults()
//	items, total, err := svc.List(ctx, pp.PageSize, pp.Offset())
//	presentation.SendPaginatedResponse(c, "Items retrieved", items, total, pp.Page, pp.PageSize)
type PaginationParams struct {
	Page     int `form:"page"`
	PageSize int `form:"page_size"`
}

// Defaults fills zero/negative values with safe defaults and caps the maximum.
func (p *PaginationParams) Defaults() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 20
	}
	if p.PageSize > 100 {
		p.PageSize = 100
	}
}

// Offset returns the SQL OFFSET for the current page.
func (p PaginationParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// PaginatedData is the standard pagination envelope placed inside the `data` field
// of a SuccessResponse.
type PaginatedData struct {
	Items       interface{} `json:"items"`
	Total       int64       `json:"total"`
	Page        int         `json:"page"`
	PageSize    int         `json:"page_size"`
	TotalPages  int         `json:"total_pages"`
	HasNext     bool        `json:"has_next"`
	HasPrevious bool        `json:"has_previous"`
}

// NewPaginatedData builds a PaginatedData, computing total_pages, has_next, and has_previous.
func NewPaginatedData(items interface{}, total int64, page, pageSize int) PaginatedData {
	totalPages := 0
	if pageSize > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
	}
	return PaginatedData{
		Items:       items,
		Total:       total,
		Page:        page,
		PageSize:    pageSize,
		TotalPages:  totalPages,
		HasNext:     page < totalPages,
		HasPrevious: page > 1,
	}
}

// SendPaginatedResponse is the standard helper every list handler should call.
// It wraps the items + pagination metadata inside the standard SuccessResponse.
func SendPaginatedResponse(c *gin.Context, message string, items interface{}, total int64, page, pageSize int) {
	SendSuccessResponse(c, http.StatusOK, message, NewPaginatedData(items, total, page, pageSize))
}
