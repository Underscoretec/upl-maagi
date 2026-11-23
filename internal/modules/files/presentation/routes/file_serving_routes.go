package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/files/presentation/handlers"
)

// RegisterFileServingRoutes registers file serving routes
func RegisterFileServingRoutes(router *gin.RouterGroup, handler *handlers.FileServingHandler) {
	// File serving routes
	files := router.Group("/files")
	{
		// Serve file by ID with authentication
		files.GET("/:fileId", handler.ServeFile)

		// Get signed URL for private file access
		files.GET("/:fileId/signed-url", handler.GetSignedURL)

		// Serve thumbnail for images
		files.GET("/:fileId/thumbnail", handler.ServeThumbnail)
	}

	// Public file serving routes (no authentication required)
	public := router.Group("/public")
	{
		// Serve public files directly by path
		public.GET("/files/*filepath", handler.ServePublicFile)
	}

	// Static file serving for development (can be disabled in production when using CDN)
	static := router.Group("/static")
	{
		// Serve static files directly from filesystem
		static.GET("/files/*filepath", handler.ServePublicFile)
	}
}
