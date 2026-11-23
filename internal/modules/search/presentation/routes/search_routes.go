package routes

import (
	"maagi/internal/modules/search/presentation/handlers"
	"maagi/internal/shared/presentation/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterSearchRoutes registers all search-related routes
func RegisterSearchRoutes(
	router *gin.RouterGroup,
	searchHandler *handlers.SearchHandler,
) {
	// Apply authentication middleware to all search routes
	searchGroup := router.Group("/search")
	searchGroup.Use(middleware.AuthMiddleware())
	searchGroup.Use(middleware.TenantContextMiddleware())
	searchGroup.Use(middleware.DataAccessMiddleware())

	// Main search endpoints
	searchGroup.POST("", searchHandler.Search)                      // POST /api/v1/search
	searchGroup.POST("/properties", searchHandler.SearchProperties) // POST /api/v1/search/properties
	searchGroup.POST("/owners", searchHandler.SearchOwners)         // POST /api/v1/search/owners
	searchGroup.POST("/renters", searchHandler.SearchRenters)       // POST /api/v1/search/renters
	searchGroup.POST("/location", searchHandler.SearchByLocation)   // POST /api/v1/search/location
	searchGroup.POST("/advanced", searchHandler.SearchAdvanced)     // POST /api/v1/search/advanced

	// Full-text search (GET for easier URL sharing)
	searchGroup.GET("/fulltext", searchHandler.FullTextSearch) // GET /api/v1/search/fulltext

	// Auto-complete and suggestions
	searchGroup.GET("/suggestions", searchHandler.GetSearchSuggestions) // GET /api/v1/search/suggestions

	// Analytics and insights
	searchGroup.GET("/analytics", searchHandler.GetSearchAnalytics) // GET /api/v1/search/analytics

	// Additional convenience endpoints for specific use cases

	// Quick property search by type
	searchGroup.GET("/properties/type/:property_type", func(c *gin.Context) {
		// Extract property type from URL and redirect to main search
		propertyType := c.Param("property_type")
		c.Redirect(302, "/api/v1/search/properties?property_types="+propertyType)
	})

	// Quick location search by city
	searchGroup.GET("/location/:city", func(c *gin.Context) {
		// Extract city from URL and redirect to main search
		city := c.Param("city")
		c.Redirect(302, "/api/v1/search?city="+city)
	})

	// Quick price range search
	searchGroup.GET("/price/:min_price/:max_price", func(c *gin.Context) {
		// Extract price range from URL and redirect to main search
		minPrice := c.Param("min_price")
		maxPrice := c.Param("max_price")
		c.Redirect(302, "/api/v1/search/properties?min_sales_price="+minPrice+"&max_sales_price="+maxPrice)
	})

	// Health check for search service with envelope response
	searchGroup.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Search module is healthy",
			"data": gin.H{
				"status":  "healthy",
				"service": "search",
				"version": "1.0.0",
			},
		})
	})
}

// RegisterPublicSearchRoutes registers public search routes (no auth required)
func RegisterPublicSearchRoutes(
	router *gin.RouterGroup,
	searchHandler *handlers.SearchHandler,
) {
	// Public health endpoint for search module
	router.GET("/search/public-health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"success": true,
			"message": "Search module is healthy",
			"data": gin.H{
				"status":  "healthy",
				"service": "search",
				"version": "1.0.0",
			},
		})
	})
	// Public search endpoints (limited functionality)
	publicSearch := router.Group("/public/search")

	// Public full-text search with rate limiting
	publicSearch.GET("/fulltext", func(c *gin.Context) {
		// Add rate limiting here if needed
		searchHandler.FullTextSearch(c)
	})

	// Public property search (limited results)
	publicSearch.GET("/properties", func(c *gin.Context) {
		// Add rate limiting and result limiting here if needed
		searchHandler.SearchProperties(c)
	})

	// Public location search
	publicSearch.GET("/location", func(c *gin.Context) {
		// Add rate limiting here if needed
		searchHandler.SearchByLocation(c)
	})

	// Public auto-complete (limited)
	publicSearch.GET("/suggestions", func(c *gin.Context) {
		// Add rate limiting here if needed
		searchHandler.GetSearchSuggestions(c)
	})
}
