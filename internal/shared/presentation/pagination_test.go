package presentation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPaginationParams_Defaults(t *testing.T) {
	tests := []struct {
		name         string
		input        PaginationParams
		expectedPage int
		expectedSize int
	}{
		{"zero values", PaginationParams{0, 0}, 1, 20},
		{"negative page", PaginationParams{-1, 10}, 1, 10},
		{"negative page_size", PaginationParams{1, -5}, 1, 20},
		{"over max page_size", PaginationParams{1, 200}, 1, 100},
		{"exactly max page_size", PaginationParams{1, 100}, 1, 100},
		{"valid values", PaginationParams{3, 50}, 3, 50},
		{"page 1 size 1", PaginationParams{1, 1}, 1, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pp := tt.input
			pp.Defaults()
			assert.Equal(t, tt.expectedPage, pp.Page)
			assert.Equal(t, tt.expectedSize, pp.PageSize)
		})
	}
}

func TestPaginationParams_Offset(t *testing.T) {
	tests := []struct {
		name     string
		page     int
		pageSize int
		expected int
	}{
		{"first page", 1, 20, 0},
		{"second page", 2, 20, 20},
		{"third page size 10", 3, 10, 20},
		{"page 5 size 50", 5, 50, 200},
		{"page 1 size 100", 1, 100, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pp := PaginationParams{Page: tt.page, PageSize: tt.pageSize}
			assert.Equal(t, tt.expected, pp.Offset())
		})
	}
}

func TestNewPaginatedData(t *testing.T) {
	tests := []struct {
		name        string
		total       int64
		page        int
		pageSize    int
		totalPages  int
		hasNext     bool
		hasPrevious bool
	}{
		{"first of many pages", 100, 1, 20, 5, true, false},
		{"last page", 100, 5, 20, 5, false, true},
		{"middle page", 100, 3, 20, 5, true, true},
		{"single page", 5, 1, 20, 1, false, false},
		{"empty result", 0, 1, 20, 0, false, false},
		{"exact boundary", 40, 2, 20, 2, false, true},
		{"one item over boundary", 41, 2, 20, 3, true, true},
		{"page_size equals total", 20, 1, 20, 1, false, false},
		{"single item", 1, 1, 20, 1, false, false},
		{"page_size of 1", 5, 3, 1, 5, true, true},
		{"zero page_size", 10, 1, 0, 0, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			items := []string{"a", "b"}
			pd := NewPaginatedData(items, tt.total, tt.page, tt.pageSize)

			assert.Equal(t, items, pd.Items)
			assert.Equal(t, tt.total, pd.Total)
			assert.Equal(t, tt.page, pd.Page)
			assert.Equal(t, tt.pageSize, pd.PageSize)
			assert.Equal(t, tt.totalPages, pd.TotalPages, "total_pages")
			assert.Equal(t, tt.hasNext, pd.HasNext, "has_next")
			assert.Equal(t, tt.hasPrevious, pd.HasPrevious, "has_previous")
		})
	}
}

func TestNewPaginatedData_NilItems(t *testing.T) {
	pd := NewPaginatedData(nil, 0, 1, 20)
	assert.Nil(t, pd.Items)
	assert.Equal(t, int64(0), pd.Total)
	assert.Equal(t, 0, pd.TotalPages)
	assert.False(t, pd.HasNext)
	assert.False(t, pd.HasPrevious)
}

func TestSendPaginatedResponse(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	items := []map[string]string{{"name": "Alice"}, {"name": "Bob"}}
	SendPaginatedResponse(c, "Users retrieved successfully", items, 25, 2, 10)

	assert.Equal(t, http.StatusOK, w.Code)

	var body map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &body)
	require.NoError(t, err)

	// Top-level wrapper
	assert.Equal(t, true, body["success"])
	assert.Equal(t, "Users retrieved successfully", body["message"])

	// Data envelope
	data, ok := body["data"].(map[string]interface{})
	require.True(t, ok, "data should be an object")

	assert.Equal(t, float64(25), data["total"])
	assert.Equal(t, float64(2), data["page"])
	assert.Equal(t, float64(10), data["page_size"])
	assert.Equal(t, float64(3), data["total_pages"])
	assert.Equal(t, true, data["has_next"])
	assert.Equal(t, true, data["has_previous"])

	// Items
	dataItems, ok := data["items"].([]interface{})
	require.True(t, ok)
	assert.Len(t, dataItems, 2)
}

func TestSendPaginatedResponse_EmptyList(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SendPaginatedResponse(c, "No results", []string{}, 0, 1, 20)

	var body map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &body)
	require.NoError(t, err)

	data := body["data"].(map[string]interface{})
	assert.Equal(t, float64(0), data["total"])
	assert.Equal(t, float64(0), data["total_pages"])
	assert.Equal(t, false, data["has_next"])
	assert.Equal(t, false, data["has_previous"])

	items := data["items"].([]interface{})
	assert.Len(t, items, 0)
}

func TestPaginatedDataJSON(t *testing.T) {
	pd := NewPaginatedData([]int{1, 2, 3}, 50, 3, 10)

	b, err := json.Marshal(pd)
	require.NoError(t, err)

	var m map[string]interface{}
	err = json.Unmarshal(b, &m)
	require.NoError(t, err)

	// Verify JSON field names are snake_case
	assert.Contains(t, m, "items")
	assert.Contains(t, m, "total")
	assert.Contains(t, m, "page")
	assert.Contains(t, m, "page_size")
	assert.Contains(t, m, "total_pages")
	assert.Contains(t, m, "has_next")
	assert.Contains(t, m, "has_previous")

	// No camelCase or PascalCase keys
	assert.NotContains(t, m, "PageSize")
	assert.NotContains(t, m, "pageSize")
	assert.NotContains(t, m, "TotalPages")
	assert.NotContains(t, m, "HasNext")
}
