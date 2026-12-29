package modules

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"maagi/cmd/api/bootstrap"
	authMiddleware "maagi/internal/modules/auth/interfaces/http/middleware"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	fileServices "maagi/internal/modules/files/application/services"
	fileRepos "maagi/internal/modules/files/infrastructure/repositories"
	storage "maagi/internal/modules/files/infrastructure/storage"
	fileHandlers "maagi/internal/modules/files/presentation/handlers"
	fileRoutes "maagi/internal/modules/files/presentation/routes"
	svc "maagi/internal/shared/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// entitlementStorageAdapter adapts the shared EntitlementService to the files
// module's StorageReserver port, translating the quota-exceeded sentinel into
// ok=false so the file service can reject the upload with its own 413-mapped error.
type entitlementStorageAdapter struct{ es *svc.EntitlementService }

func (a *entitlementStorageAdapter) Reserve(ctx context.Context, tenantID sharedDomain.ID, n int64) (bool, error) {
	err := a.es.ReserveStorage(ctx, tenantID, n)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, svc.ErrStorageQuotaExceeded):
		return false, nil
	default:
		return false, err
	}
}

func (a *entitlementStorageAdapter) Release(ctx context.Context, tenantID sharedDomain.ID, n int64) error {
	return a.es.ReleaseStorage(ctx, tenantID, n)
}

// FilesModule handles file storage and management initialization
// Following the Hybrid Modular Bootstrapping pattern (Alternative 1+)
//
// Responsibilities:
// - Initialize file repository
// - Configure storage service (local/cloud)
// - Create file processing services (upload, download, image processing)
// - Register HTTP routes for file endpoints
type FilesModule struct {
	// Repository
	fileRepo *fileRepos.FileRepository

	// Infrastructure services
	storageService fileInterfaces.StorageService
	imageProcessor *storage.ImageProcessor
	fileValidator  *storage.FileValidator
	defaultBucket  string

	// Application service
	fileService *fileServices.FileService

	// Handlers
	fileHandler       *fileHandlers.FileHandler
	secureFileHandler *fileHandlers.SecureFileServingHandler
}

// NewFilesModule creates a new files module
func NewFilesModule() *FilesModule {
	return &FilesModule{}
}

// Name returns the module name for logging
func (m *FilesModule) Name() string {
	return "Files"
}

// initializeStorage configures the storage service (S3 or local storage)
// based on environment variables
func (m *FilesModule) initializeStorage(logger sharedDomain.Logger) error {
	s3AccessKey := os.Getenv("S3_ACCESS_KEY_ID")
	s3SecretKey := os.Getenv("S3_SECRET_ACCESS_KEY")

	if s3AccessKey != "" && s3SecretKey != "" {
		// S3 configuration detected - use S3 storage
		s3Config := storage.S3Config{
			Region:          getEnvOrDefault(os.Getenv("S3_REGION"), "garage"),
			Endpoint:        getEnvOrDefault(os.Getenv("S3_ENDPOINT"), "http://localhost:3902"),
			AccessKeyID:     s3AccessKey,
			SecretAccessKey: s3SecretKey,
			UseSSL:          os.Getenv("S3_USE_SSL") == "true",
			ForcePathStyle:  os.Getenv("S3_FORCE_PATH_STYLE") != "false",
			PublicEndpoint:  os.Getenv("S3_PUBLIC_ENDPOINT"),
			DisableACL:      os.Getenv("S3_DISABLE_ACL") == "true",
		}

		var err error
		m.storageService, err = storage.NewS3Storage(s3Config, logger)
		if err != nil {
			return fmt.Errorf("failed to initialize S3 storage: %w", err)
		}

		logger.Info("Storage service initialized (S3/Garage)")
		return nil
	}

	// Fallback to local storage
	localConfig := storage.LocalStorageConfig{
		BasePath: getEnvOrDefault(os.Getenv("LOCAL_STORAGE_PATH"), "./uploads"),
		BaseURL:  getEnvOrDefault(os.Getenv("LOCAL_STORAGE_URL"), "http://localhost:8080/uploads"),
	}

	var err error
	m.storageService, err = storage.NewLocalStorage(localConfig, logger)
	if err != nil {
		return fmt.Errorf("failed to initialize local storage: %w", err)
	}

	logger.Info("Storage service initialized (local storage)")
	return nil
}

// Startup initializes the files module with all dependencies
//
// Initialization flow:
// 1. Create file repository
// 2. Initialize storage service (S3 or local storage based on environment variables)
// 3. Create image processor and file validator (mock implementations for now)
// 4. Create file service
// 5. Create file handlers
// 6. Register services in ServiceRegistry
//
// NOTE: Routes are deferred to helper method
func (m *FilesModule) Startup(ctx context.Context, app *bootstrap.Application) error {
	app.Logger.Info("Starting Files module...")

	// === Phase 1: Initialize Repository ===
	app.Logger.Info("Initializing file repository...")

	m.fileRepo = fileRepos.NewFileRepository(app.PilotPgxPool, app.Logger)

	// Register repository
	app.RepositoryRegistry.MustRegister("files.file", m.fileRepo)

	app.Logger.Info("File repository registered successfully")

	// === Phase 2: Initialize Storage Service ===
	app.Logger.Info("Initializing storage service...")

	if err := m.initializeStorage(app.Logger); err != nil {
		return fmt.Errorf("failed to initialize storage: %w", err)
	}

	// === Phase 3: Initialize File Processing Services ===
	// TODO: Replace with actual implementations when available
	m.imageProcessor = storage.NewImageProcessor(app.Logger)
	m.fileValidator = storage.NewFileValidator(storage.FileValidatorConfig{
		MaxFileSize: 100 * 1024 * 1024, // 100MB
	}, app.Logger)

	app.Logger.Info("File processing services initialized")

	// === Phase 4: Initialize File Service ===
	fileServiceConfig := fileServices.FileServiceConfig{
		DefaultBucket: getEnvOrDefault(os.Getenv("S3_BUCKET_FILES"), "maagi-storage"),
		MaxFileSize:   100 * 1024 * 1024, // 100MB
	}

	// store default bucket for external access via adapter
	m.defaultBucket = fileServiceConfig.DefaultBucket

	m.fileService = fileServices.NewFileService(
		m.fileRepo,
		m.storageService,
		m.imageProcessor,
		m.fileValidator,
		fileServiceConfig,
		app.Logger,
	)

	// Set the pgx TxManager for background operations (virus scanning, etc.)
	// This lets the file service run its async updates under proper RLS context.
	m.fileService.SetTxManager(database.NewPgxTxManager(app.PilotPgxPool))

	// Wire subscription-plan storage enforcement (S3b). The EntitlementModule
	// (Priority 1) registers the service before this module's Startup, so uploads
	// reserve bytes against the tenant's plan cap and deletes release them.
	if es, err := bootstrap.GetService[*svc.EntitlementService](app, EntitlementServiceName); err == nil && es != nil {
		m.fileService.SetStorageReserver(&entitlementStorageAdapter{es: es})
		app.Logger.Info("File storage enforcement wired to EntitlementService")
	} else {
		app.Logger.Warn("EntitlementService unavailable — file storage quota enforcement disabled (fail-open)")
	}

	// Register service
	app.ServiceRegistry.MustRegister("files.fileService", m.fileService)

	app.Logger.Info("File service registered successfully")

	// === Phase 5: Initialize Handlers ===
	m.fileHandler = fileHandlers.NewFileHandler(m.fileService, app.Logger)

	cdnConfig := fileHandlers.CDNConfig{
		BaseURL: "http://localhost:8080",
		Enabled: false,
	}
	m.secureFileHandler = fileHandlers.NewSecureFileServingHandler(m.fileService, cdnConfig, app.Logger)

	// === Phase 6: HTTP Routes (Deferred) ===
	// NOTE: Route registration deferred to helper method (needs authMiddleware)

	// === Phase 7: Event Handlers (Placeholder) ===
	// NOTE: Files module may publish domain events for:
	// - FileUploaded
	// - FileDeleted
	// - ImageProcessed

	app.Logger.Info("Files module started successfully")
	app.Logger.Info(fmt.Sprintf("  - Repository: fileRepo"))
	app.Logger.Info(fmt.Sprintf("  - Services: fileService, storageService"))

	return nil
}

// RegisterRoutes sets up file routes
func (m *FilesModule) RegisterRoutes(app *bootstrap.Application, authMiddle *authMiddleware.AuthMiddleware) error {
	app.Logger.Info("Registering file HTTP routes...")

	fileRoutes.RegisterFileRoutes(app.Router, m.fileHandler, m.secureFileHandler, authMiddle)

	app.Logger.Info("File routes registered successfully")
	return nil
}

// GetFileService returns the file service for use by other modules
func (m *FilesModule) GetFileService() *fileServices.FileService {
	return m.fileService
}

// GetFileRepository returns the file repository
func (m *FilesModule) GetFileRepository() *fileRepos.FileRepository {
	return m.fileRepo
}

// GetStorageService returns a simple adapter that implements shared domain
// FileStorageService. Returns nil when the underlying storage backend has
// not yet been initialized (e.g., this module's Init was called but storage
// setup failed, or a consumer asks for the service during bootstrap before
// the Files module's storage is wired). Returning nil here lets callers do
// their own `== nil` check; previously this returned a non-nil adapter
// wrapping a nil inner field, which then panicked on first use (observed
// in ResultCleanupService.PurgeExpiredResults → adapter.Delete).
func (m *FilesModule) GetStorageService() sharedDomain.FileStorageService {
	if m.storageService == nil {
		return nil
	}
	// Create adapter on demand - lightweight wrapper
	return storage.NewFileStorageAdapter(m.storageService, m.defaultBucket)
}

// GetRawStorageService returns the underlying storage backend (S3 / Garage / Local)
// implementing the rich `fileInterfaces.StorageService` shape (UploadFile + GetFileURL
// with content-type + metadata). Use this when the consumer needs the rich shape;
// use `GetStorageService` for the simpler shared abstraction (Upload/Download/Delete).
//
// Callers MUST set `BucketName` on every UploadRequest — the raw service does not
// hold a default bucket. Pair this with GetDefaultBucket() or FileStorageAdapter,
// which sets the bucket on each request automatically.
func (m *FilesModule) GetRawStorageService() fileInterfaces.StorageService {
	return m.storageService
}

// GetDefaultBucket returns the bucket name configured for this tenant's file
// storage. Pair with GetRawStorageService() when uploading files via the rich
// fileInterfaces.StorageService shape so that Garage/S3 receives a non-empty
// bucket on PutObject.
func (m *FilesModule) GetDefaultBucket() string {
	return m.defaultBucket
}

// ===== Mock Implementations (TODO: Replace with actual implementations) =====

type mockImageProcessor struct{}

func (m *mockImageProcessor) ProcessImage(ctx context.Context, req fileInterfaces.ImageProcessingRequest) (*fileInterfaces.ImageProcessingResult, error) {
	return &fileInterfaces.ImageProcessingResult{
		Width:         800,
		Height:        600,
		ProcessedData: strings.NewReader("processed image data"),
		ThumbnailData: strings.NewReader("thumbnail data"),
		ThumbnailPath: "/mock/thumbnails/thumb.jpg",
	}, nil
}

func (m *mockImageProcessor) CreateThumbnail(ctx context.Context, imageData io.Reader, width, height int, format string) (io.Reader, error) {
	return strings.NewReader("thumbnail data"), nil
}

func (m *mockImageProcessor) GetImageDimensions(ctx context.Context, imageData io.Reader) (width int, height int, err error) {
	return 800, 600, nil
}

func (m *mockImageProcessor) OptimizeImage(ctx context.Context, imageData io.Reader, quality int) (io.Reader, error) {
	return strings.NewReader("optimized image data"), nil
}

type mockFileValidator struct{}

func (m *mockFileValidator) ValidateFile(ctx context.Context, req fileInterfaces.FileValidationRequest) (*fileInterfaces.FileValidationResult, error) {
	return &fileInterfaces.FileValidationResult{
		IsValid:      true,
		ErrorMessage: "",
		Checksum:     "mock-checksum",
		ActualType:   req.ContentType,
	}, nil
}

func (m *mockFileValidator) ScanForVirus(ctx context.Context, fileData io.Reader) (*fileInterfaces.VirusScanResult, error) {
	return &fileInterfaces.VirusScanResult{
		IsClean:     true,
		ThreatFound: "",
		ScanDetails: "Mock scan completed",
	}, nil
}

func (m *mockFileValidator) CalculateChecksum(ctx context.Context, fileData io.Reader) (string, error) {
	return "mock-checksum-123", nil
}
