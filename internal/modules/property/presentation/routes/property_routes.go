package routes

import (
	"github.com/gin-gonic/gin"

	authServices "maagi/internal/modules/auth/application/services"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/property/presentation/handlers"
	"maagi/internal/shared/config"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// propertySearchSunset is the Sunset advertised on the deprecated
// POST /properties/search, superseded by GET /properties (API item 9).
const propertySearchSunset = "Thu, 31 Dec 2026 00:00:00 GMT"

// propertyAliasSunset is the RFC 1123 Sunset date advertised on property's
// deprecated aliases during their grace period. Deprecation/removed responses
// use the shared presentation.Deprecated / presentation.Removed helpers.
const propertyAliasSunset = "Sun, 27 Apr 2026 00:00:00 GMT"

// noOpLogger is a simple no-op logger implementation
type noOpLogger struct{}

func (l *noOpLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *noOpLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *noOpLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *noOpLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *noOpLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *noOpLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// SetupPropertyRoutes sets up all property-related routes
// Following Pattern B: Handlers are passed as parameters (created by PropertyModule)
func SetupPropertyRoutes(
	r *gin.Engine,
	propertyHandler *handlers.PropertyHandler,
	listingHandler *handlers.ListingHandler,
	unitHandler *handlers.UnitHandler,
	cfg *config.Config,
	logger sharedDomain.Logger,
	authService *authServices.AuthService,
	authzService *authServices.AuthorizationService,
	propertyFileHandler ...*handlers.PropertyFileHandler,
) {
	// Initialize authentication middleware for permission checks (bug #88)
	authMiddle := authMiddleware.NewAuthMiddleware(authService, authzService)
	// Note: Handlers are now passed as parameters - no duplication!
	// gRPC bridging logic is kept here as it's transport-specific (HTTP routing layer)

	// Apply authentication and data access control middleware to all property routes
	api := r.Group("/api/v1")
	api.Use(sharedMiddleware.AuthMiddleware())
	api.Use(sharedMiddleware.TenantContextMiddleware())
	api.Use(sharedMiddleware.DataAccessMiddleware())

	// Property routes
	properties := api.Group("/properties")
	{
		properties.POST("", propertyHandler.CreateProperty)
		properties.GET("", propertyHandler.ListProperties)
		properties.GET("/stats", propertyHandler.GetPropertyStats)      // tenant-wide status counts; before /:id
		properties.GET("/export", propertyHandler.ExportPropertiesCSV) // Export must be before /:id to avoid conflict
		properties.GET("/:id", propertyHandler.GetProperty)
		properties.PUT("/:id", propertyHandler.UpdateProperty)
		properties.DELETE("/:id", propertyHandler.DeleteProperty)
		properties.PATCH("/:id/status", authMiddle.RequirePermission("properties", "approve"), propertyHandler.ChangePropertyStatus)
		// Deprecated: superseded by GET /properties?search=&status=&owner_id= (API
		// item 9). No client uses this POST. The GET list handler is bespoke
		// (role-routed + include=units + engagement/unit subquery filters), so a
		// full generic-query + pgx read migration is deferred; this retires the POST.
		properties.POST("/search",
			presentation.Deprecated(presentation.DeprecationInfo{
				Successor: "/api/v1/properties",
				Sunset:    propertySearchSunset,
				Message:   "Use GET /api/v1/properties with query params (e.g. ?search=villa&status=available&owner_id=...).",
			}),
			propertyHandler.SearchProperties)

		// Property documents and images
		// Use multipart file upload handlers when available, fallback to JSON-based handlers
		if len(propertyFileHandler) > 0 && propertyFileHandler[0] != nil {
			properties.POST("/:id/documents", propertyFileHandler[0].UploadPropertyDocument)
			properties.POST("/:id/images", propertyFileHandler[0].UploadPropertyImage)
			properties.GET("/:id/images/list", propertyFileHandler[0].GetPropertyImages)
			properties.GET("/:id/documents/list", propertyFileHandler[0].GetPropertyDocuments)
			properties.DELETE("/:id/files/:fileId", propertyFileHandler[0].DeletePropertyFile)
		} else {
			properties.POST("/:id/documents", propertyHandler.AddDocument)
			properties.POST("/:id/images", propertyHandler.AddImage)
			properties.DELETE("/:id/files/:fileId", propertyHandler.DeleteImage)
		}
		properties.PATCH("/:id/images/:image_id/primary", propertyHandler.SetPrimaryImage)

		// Property ownership
		properties.PATCH("/:id/transfer", propertyHandler.TransferOwnership)

		// Property code management
		properties.POST("/:id/codes/generate", propertyHandler.GeneratePropertyCode)
		properties.GET("/codes/:code/validate", propertyHandler.ValidatePropertyCode)
		properties.GET("/codes/:code", propertyHandler.FindPropertyByCode)
		properties.GET("/codes/formats", propertyHandler.GetPropertyCodeFormats)

		// Owner-specific routes (DEPRECATED - use /owners/:id/properties instead)
		properties.GET("/owner/:owner_id", presentation.Deprecated(presentation.DeprecationInfo{Successor: "GET /api/v1/owners/:id/properties", Sunset: propertyAliasSunset}), propertyHandler.ListPropertiesByOwner)
		properties.GET("/owner/:owner_id/stats", presentation.Deprecated(presentation.DeprecationInfo{Successor: "GET /api/v1/owners/:id/properties/stats", Sunset: propertyAliasSunset}), propertyHandler.GetPropertyOwnerStats)

		// Unit routes (nested under properties for multi-unit properties)
		properties.POST("/:id/units", unitHandler.CreateUnit)
		properties.POST("/:id/units/bulk", unitHandler.CreateBulkUnits) // Bulk creation endpoint
		properties.GET("/:id/units", unitHandler.GetUnitsByProperty)    // supports ?status= (supersedes /units/available)
		properties.GET("/:id/units/stats", unitHandler.GetUnitStatistics)
	}

	// Unit routes (standalone for direct unit access)
	units := api.Group("/units")
	{
		units.GET("", unitHandler.ListUnits) // tenant-wide; requires ?status= (portfolio drill-down)
		units.GET("/:id", unitHandler.GetUnit)
		units.PUT("/:id", unitHandler.UpdateUnit)
		units.DELETE("/:id", unitHandler.DeleteUnit)
		units.PATCH("/:id/status", unitHandler.UpdateUnitStatus)
	}

	// Sales listings, root /viewings, and /listings/:listing_id/viewings were
	// removed in Phase 4 (410 Gone, superseded by the sales module's
	// /api/v1/sales/* paths) and their registrations dropped in Phase 5 — they
	// now 404. The frontend uses only the canonical sales paths (salesApi.ts).
	// (/api/v1/listings/rentals was never consumed and was deleted outright.)

	// Note: Tax Management routes have been moved to the consolidated tax module
}
