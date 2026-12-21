package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ctxWithQuery(q string) *gin.Context {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/properties?"+q, nil)
	return c
}

func TestParsePropertyListFilters_ReadsAllFilters(t *testing.T) {
	c := ctxWithQuery("type=villa&min_price=100&max_price=900&min_bedrooms=2&max_bedrooms=5&min_bathrooms=1&min_area=50.5&max_area=300&city=Abidjan&neighborhood=Cocody&sortBy=total_area&sortOrder=asc")
	cr, err := parsePropertyListFilters(c)
	require.NoError(t, err)
	require.NotNil(t, cr.PropertyType)
	assert.Equal(t, "villa", string(*cr.PropertyType))
	assert.Equal(t, int64(100), cr.MinPrice.Amount)
	assert.Equal(t, int64(900), cr.MaxPrice.Amount)
	assert.Equal(t, 2, *cr.MinBedrooms)
	assert.Equal(t, 5, *cr.MaxBedrooms)
	assert.Equal(t, 1, *cr.MinBathrooms)
	assert.Equal(t, 50.5, *cr.MinArea)
	assert.Equal(t, 300.0, *cr.MaxArea)
	assert.Equal(t, "Abidjan", *cr.City)
	assert.Equal(t, "Cocody", *cr.Neighborhood)
	assert.Equal(t, "total_area", cr.SortBy)
	assert.Equal(t, "asc", cr.SortOrder)
}

func TestParsePropertyListFilters_SnakeCaseSortAndNoFilters(t *testing.T) {
	cr, err := parsePropertyListFilters(ctxWithQuery("sort_by=title&sort_order=desc"))
	require.NoError(t, err)
	assert.Equal(t, "title", cr.SortBy)
	assert.Equal(t, "desc", cr.SortOrder)
	assert.Nil(t, cr.PropertyType)
	assert.Nil(t, cr.MinPrice)
}

func TestParsePropertyListFilters_RefusesBadNumbers(t *testing.T) {
	for _, q := range []string{"min_price=abc", "min_bedrooms=-1", "max_area=x", "min_bathrooms=1.5"} {
		_, err := parsePropertyListFilters(ctxWithQuery(q))
		assert.Error(t, err, q)
	}
}

func TestDraftIsAValidStatusFilter(t *testing.T) {
	assert.True(t, isValidPropertyStatus("draft"))
	assert.Contains(t, getValidPropertyStatusList(), "draft")
}
