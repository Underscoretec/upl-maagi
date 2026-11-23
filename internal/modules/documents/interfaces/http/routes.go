package http

import (
	"net/http"

	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/presentation"

	"github.com/gin-gonic/gin"
)

// Router registers all HTTP routes for the documents module
type Router struct {
	documentHandler      *DocumentHandler
	templateHandler      *TemplateHandler
	brandSettingsHandler *BrandSettingsHandler
	setupHandler         *SetupHandler
	logger               sharedDomain.Logger
}

// NewRouter creates a new router
func NewRouter(
	documentHandler *DocumentHandler,
	templateHandler *TemplateHandler,
	brandSettingsHandler *BrandSettingsHandler,
	logger sharedDomain.Logger,
) *Router {
	return &Router{
		documentHandler:      documentHandler,
		templateHandler:      templateHandler,
		brandSettingsHandler: brandSettingsHandler,
		logger:               logger,
	}
}

// SetSetupHandler sets the setup handler (optional, wired after construction)
func (rt *Router) SetSetupHandler(handler *SetupHandler) {
	rt.setupHandler = handler
}

// documentsAliasSunset is the Sunset date advertised on the documents module's
// deprecated template endpoints. Headers are set via the shared
// presentation.Deprecated middleware.
const documentsAliasSunset = "2026-12-31"

// RegisterRoutes registers all routes for the documents module
func (rt *Router) RegisterRoutes(router *gin.RouterGroup) {
	// API v1 routes
	v1 := router.Group("/api/v1")

	// === Proposal C: Simplified API ===
	if rt.setupHandler != nil {
		v1.POST("/documents/setup", rt.setupHandler.SetupTemplate)
	}

	// Document routes
	v1.POST("/documents/generate", rt.documentHandler.GenerateDocument)
	v1.GET("/documents", rt.documentHandler.ListDocuments)
	v1.GET("/documents/:id", rt.documentHandler.GetDocument)
	v1.GET("/documents/by-number/:number", rt.documentHandler.GetDocumentByNumber)
	v1.GET("/documents/:id/download", rt.documentHandler.DownloadDocument)  // Redirects to pre-signed URL for download
	v1.GET("/documents/:id/content", rt.documentHandler.GetDocumentContent) // Streams the PDF inline (not a redirect, unlike /download)
	v1.POST("/documents/:id/regenerate", rt.documentHandler.RegenerateDocument)
	v1.POST("/documents/:id/send", rt.documentHandler.SendDocument)
	v1.POST("/documents/:id/archive", rt.documentHandler.ArchiveDocument)
	v1.POST("/documents/:id/void", rt.documentHandler.VoidDocument)

	// Template routes
	v1.POST("/templates", presentation.Deprecated(presentation.DeprecationInfo{Successor: "POST /api/v1/documents/setup", Sunset: documentsAliasSunset}), rt.templateHandler.CreateTemplate) // Deprecated: use setup
	v1.GET("/templates", rt.templateHandler.ListTemplates)
	v1.GET("/templates/:id", rt.templateHandler.GetTemplate)
	v1.PUT("/templates/:id", presentation.Deprecated(presentation.DeprecationInfo{Successor: "POST /api/v1/documents/setup", Sunset: documentsAliasSunset}), rt.templateHandler.UpdateTemplate) // Deprecated: re-upload via setup
	v1.DELETE("/templates/:id", rt.templateHandler.DeleteTemplate)
	v1.POST("/templates/:id/versions", rt.templateHandler.CreateTemplateVersion)
	v1.GET("/templates/:id/versions", rt.templateHandler.ListTemplateVersions)
	v1.GET("/templates/:id/versions/:versionId", rt.templateHandler.GetTemplateVersion)
	v1.POST("/templates/:id/versions/:versionId/publish", presentation.Deprecated(presentation.DeprecationInfo{Successor: "POST /api/v1/documents/setup", Sunset: documentsAliasSunset}), rt.templateHandler.PublishTemplate) // Deprecated: auto-publish in setup
	v1.POST("/templates/:id/set-default", presentation.Deprecated(presentation.DeprecationInfo{Successor: "POST /api/v1/documents/setup", Sunset: documentsAliasSunset}), rt.templateHandler.SetDefaultTemplate)              // Deprecated: set_default in setup
	v1.POST("/templates/:id/clone", rt.templateHandler.CloneTemplate)
	v1.POST("/templates/:id/preview", rt.templateHandler.PreviewTemplate)
	v1.GET("/templates/default/:documentType", rt.templateHandler.GetDefaultTemplate)

	// Rollback route
	v1.POST("/templates/:id/rollback", rt.templateHandler.RollbackTemplate)

	// Set active version route
	v1.PUT("/templates/:id/active-version", rt.templateHandler.SetActiveVersion)

	// Brand settings routes
	v1.GET("/brand-settings", rt.brandSettingsHandler.GetBrandSettings)
	v1.PUT("/brand-settings", rt.brandSettingsHandler.UpdateBrandSettings)
	v1.POST("/brand-settings/reset", rt.brandSettingsHandler.ResetBrandSettings)

	// Health check for deprecated endpoints
	v1.GET("/documents/deprecated-endpoints", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"deprecated": []gin.H{
				{"endpoint": "POST /templates", "alternative": "POST /documents/setup", "sunset": "2026-12-31"},
				{"endpoint": "PUT /templates/:id", "alternative": "POST /documents/setup", "sunset": "2026-12-31"},
				{"endpoint": "POST /templates/:id/versions/:versionId/publish", "alternative": "POST /documents/setup (auto-publish)", "sunset": "2026-12-31"},
				{"endpoint": "POST /templates/:id/set-default", "alternative": "POST /documents/setup (set_default=true)", "sunset": "2026-12-31"},
			},
		})
	})

	rt.logger.Info("Documents module HTTP routes registered (including Proposal C simplified API)")
}
