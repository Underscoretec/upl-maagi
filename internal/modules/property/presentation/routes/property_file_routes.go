package routes

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	fileServices "maagi/internal/modules/files/application/services"
	fileRepo "maagi/internal/modules/files/infrastructure/repositories"
	fileStorage "maagi/internal/modules/files/infrastructure/storage"
	"maagi/internal/modules/property/application/services"
	"maagi/internal/modules/property/infrastructure/repositories"
	"maagi/internal/modules/property/presentation/handlers"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/presentation/middleware"
)

// FileRouteConfig represents configuration for file routes
type FileRouteConfig struct {
	StorageProvider string      `json:"storage_provider"` // "local", "minio", "s3"
	StorageConfig   interface{} `json:"storage_config"`
	MaxFileSize     int64       `json:"max_file_size"`
	DefaultBucket   string      `json:"default_bucket"`
}

// SetupPropertyFileRoutes sets up file upload routes for properties.
//
// currencyResolver is required by the underlying PropertyService — pass
// the one published under "tenant.currencyResolver" in the service
// registry. This route setup is not currently wired into production
// bootstrap; adding it will need the same registry-lookup as the
// property module's Startup.
func SetupPropertyFileRoutes(r *gin.Engine, pilotPool *pgxpool.Pool, config FileRouteConfig, logger sharedDomain.Logger, currencyResolver services.CurrencyResolver) error {
	// Initialize repositories
	propertyRepo := repositories.NewPropertyRepository(pilotPool)
	fileRepository := fileRepo.NewFileRepository(pilotPool, logger)

	// Initialize property service
	propertyService := services.NewPropertyService(propertyRepo, nil, currencyResolver) // nil KPI tracker for file routes

	// Initialize storage service based on configuration
	var storageService fileInterfaces.StorageService
	var err error

	switch config.StorageProvider {
	case "local":
		if storageConfig, ok := config.StorageConfig.(fileStorage.LocalStorageConfig); ok {
			storageService, err = fileStorage.NewLocalStorage(storageConfig, logger)
		} else {
			return fmt.Errorf("invalid local storage configuration")
		}
	case "minio":
		if storageConfig, ok := config.StorageConfig.(fileStorage.MinIOConfig); ok {
			storageService, err = fileStorage.NewMinIOStorage(storageConfig, logger)
		} else {
			return fmt.Errorf("invalid MinIO storage configuration")
		}
	default:
		return fmt.Errorf("unsupported storage provider: %s", config.StorageProvider)
	}

	if err != nil {
		return fmt.Errorf("failed to initialize storage service: %w", err)
	}

	// Initialize file processing services
	imageProcessor := fileStorage.NewImageProcessor(logger)
	fileValidator := fileStorage.NewFileValidator(fileStorage.FileValidatorConfig{
		MaxFileSize:   config.MaxFileSize,
		VirusScanning: false, // Disable for now
	}, logger)

	// Initialize file service
	fileServiceConfig := fileServices.FileServiceConfig{
		DefaultBucket: config.DefaultBucket,
		MaxFileSize:   config.MaxFileSize,
	}
	fileService := fileServices.NewFileService(
		fileRepository,
		storageService,
		imageProcessor,
		fileValidator,
		fileServiceConfig,
		logger,
	)

	// Set the pgx TxManager for background operations (virus scanning, etc.)
	fileService.SetTxManager(database.NewPgxTxManager(pilotPool))

	// Initialize property file handler
	propertyFileHandler := handlers.NewPropertyFileHandler(propertyService, fileService, logger)

	// Apply authentication middleware
	api := r.Group("/api/v1")
	api.Use(middleware.AuthMiddleware())
	api.Use(middleware.TenantContextMiddleware())

	// Property file routes
	properties := api.Group("/properties")
	{
		// Image upload and management
		properties.POST("/:propertyId/images", propertyFileHandler.UploadPropertyImage)
		properties.GET("/:propertyId/images", propertyFileHandler.GetPropertyImages)
		properties.DELETE("/:propertyId/files/:fileId", propertyFileHandler.DeletePropertyFile)

		// Document upload and management
		properties.POST("/:propertyId/documents", propertyFileHandler.UploadPropertyDocument)
		properties.GET("/:propertyId/documents", propertyFileHandler.GetPropertyDocuments)
	}

	return nil
}
