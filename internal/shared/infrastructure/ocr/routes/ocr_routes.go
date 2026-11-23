// Package routes registers the OCR API endpoints on the Gin router.
// Call RegisterOCRRoutes from the bootstrap/application wiring.
package routes

import (
	"github.com/gin-gonic/gin"

	ocrHTTP "maagi/internal/shared/infrastructure/ocr/http"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// RegisterOCRRoutes wires the four OCR endpoints into the existing router.
// All routes are guarded by AuthMiddleware (authentication required).
// Tenant context must be established by the caller's middleware chain before
// these handlers are invoked.
//
//	POST   /api/v1/ocr/jobs              Submit (async)       — requires ocr:write
//	GET    /api/v1/ocr/jobs/:id          Status + result      — requires ocr:read
//	POST   /api/v1/ocr/extract           Sync extraction      — requires ocr:write
//	GET    /api/v1/ocr/cache             Cache lookup         — requires ocr:read
func RegisterOCRRoutes(rg *gin.RouterGroup, handler *ocrHTTP.Handler) {
	ocr := rg.Group("/ocr")
	ocr.Use(sharedMiddleware.AuthMiddleware())
	ocr.Use(sharedMiddleware.TenantContextMiddleware())

	// Write operations
	ocr.POST("/jobs", handler.SubmitJob)
	ocr.POST("/extract", handler.ExtractSync)

	// Read operations
	ocr.GET("/jobs/:id", handler.GetJob)
	ocr.GET("/cache", handler.LookupCache)
}
