package routes

import (
	"github.com/gin-gonic/gin"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/files/presentation/handlers"
	sharedMiddleware "maagi/internal/shared/presentation/middleware"
)

// RegisterFileRoutes registers all file-related routes
func RegisterFileRoutes(router *gin.Engine, fileHandler *handlers.FileHandler, secureFileHandler *handlers.SecureFileServingHandler, authMiddleware *middleware.AuthMiddleware) {
	v1 := router.Group("/api/v1")

	// File management routes (require authentication)
	files := v1.Group("/files")
	files.Use(authMiddleware.RequireAuth())
	files.Use(sharedMiddleware.TenantContextMiddleware())
	files.Use(sharedMiddleware.DataAccessMiddleware())
	{
		// File upload
		files.POST("", fileHandler.UploadFile)

		// List all files for the current tenant
		files.GET("", fileHandler.ListFiles)

		// Get file metadata
		files.GET("/:id", fileHandler.GetFile)

		// Get file access URL
		files.GET("/:id/url", fileHandler.GetFileURL)

		// Download file
		files.GET("/:id/download", fileHandler.DownloadFile)

		// Bulk delete files
		files.DELETE("/bulk", fileHandler.BulkDeleteFiles)

		// Delete file
		files.DELETE("/:id", fileHandler.DeleteFile)

		// Get files by entity (e.g., property, user)
		files.GET("/entity/:entity_type/:entity_id", fileHandler.GetFilesByEntity)

		// Get usage statistics (admin only)
		files.GET("/stats/usage", fileHandler.GetUsageStats)
	}

	// Inline file preview — uses query parameter token because iframes cannot send
	// Authorization headers. Separate group so it uses RequireAuthWithQueryToken.
	fileInline := v1.Group("/files")
	fileInline.Use(authMiddleware.RequireAuthWithQueryToken())
	fileInline.Use(sharedMiddleware.TenantContextMiddleware())
	{
		fileInline.GET("/:id/inline", fileHandler.ServeFileInline)
	}

	// Property-specific file routes are handled by the property module to avoid conflicts

	// Secure file serving routes (require authentication and tenant validation)
	secureFiles := v1.Group("/secure/files")
	secureFiles.Use(authMiddleware.RequireAuth())
	secureFiles.Use(sharedMiddleware.TenantContextMiddleware())
	{
		// Secure file serving with comprehensive security validation
		secureFiles.GET("/:fileId", secureFileHandler.ServeFile)
		secureFiles.GET("/:fileId/thumbnail", secureFileHandler.ServeThumbnail)

		// Signed URL generation for temporary access
		secureFiles.POST("/:fileId/signed-url", secureFileHandler.GetSignedURL)
	}

	// Public file access (no authentication required, but still tenant-aware)
	public := v1.Group("/public/files")
	{
		// Public file serving by path
		public.GET("/*filepath", secureFileHandler.ServePublicFile)
	}
}
