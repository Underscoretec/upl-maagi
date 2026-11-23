package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/domain"
	"maagi/internal/modules/files/infrastructure/storage"
	sharedDomain "maagi/internal/shared/domain"
)

// SecureFileService handles file management operations with enhanced security
type SecureFileService struct {
	fileRepo            domain.FileRepository
	storageService      interfaces.StorageService
	imageProcessor      interfaces.ImageProcessingService
	validator           interfaces.FileValidationService
	pathGenerator       *storage.SecurePathGenerator
	logger              sharedDomain.Logger
	defaultBucket       string
	maxFileSize         int64
	enableVirusScanning bool
	storage             StorageReserver // Optional; nil disables plan storage enforcement (fail-open)
}

// SetStorageReserver wires the subscription-plan storage enforcer onto the secure
// (and, via embedding, encrypted) upload path. When set, uploads reserve the file's
// bytes before writing and release them if the write fails. See FileService.SetStorageReserver.
func (s *SecureFileService) SetStorageReserver(r StorageReserver) {
	s.storage = r
}

// reserveStorage reserves n bytes for the tenant and returns a release function to
// call on failure (and a committed flag the caller sets on success). Shared by the
// secure + encrypted upload paths. A nil reserver or n<=0 is a no-op.
func (s *SecureFileService) reserveStorage(ctx context.Context, tenantID sharedDomain.ID, n int64) (release func(committed *bool), err error) {
	noop := func(*bool) {}
	if s.storage == nil || n <= 0 {
		return noop, nil
	}
	ok, err := s.storage.Reserve(ctx, tenantID, n)
	if err != nil {
		return noop, fmt.Errorf("failed to reserve storage quota: %w", err)
	}
	if !ok {
		return noop, domain.ErrStorageQuotaExceeded
	}
	return func(committed *bool) {
		if committed != nil && *committed {
			return
		}
		if relErr := s.storage.Release(ctx, tenantID, n); relErr != nil && s.logger != nil {
			s.logger.Error("Failed to release storage reservation after failed upload",
				sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
				sharedDomain.Field{Key: "bytes", Value: n},
				sharedDomain.Field{Key: "error", Value: relErr.Error()})
		}
	}, nil
}

// SecureFileServiceConfig represents secure file service configuration
type SecureFileServiceConfig struct {
	DefaultBucket       string `json:"default_bucket"`
	MaxFileSize         int64  `json:"max_file_size"`
	EnableVirusScanning bool   `json:"enable_virus_scanning"`
}

// NewSecureFileService creates a new secure file service
func NewSecureFileService(
	fileRepo domain.FileRepository,
	storageService interfaces.StorageService,
	imageProcessor interfaces.ImageProcessingService,
	validator interfaces.FileValidationService,
	pathGenerator *storage.SecurePathGenerator,
	config SecureFileServiceConfig,
	logger sharedDomain.Logger,
) *SecureFileService {
	return &SecureFileService{
		fileRepo:            fileRepo,
		storageService:      storageService,
		imageProcessor:      imageProcessor,
		validator:           validator,
		pathGenerator:       pathGenerator,
		logger:              logger,
		defaultBucket:       config.DefaultBucket,
		maxFileSize:         config.MaxFileSize,
		enableVirusScanning: config.EnableVirusScanning,
	}
}

// SecureUploadRequest represents a secure file upload request
type SecureUploadRequest struct {
	FileName     string
	Content      io.Reader
	ContentType  string
	FileSize     int64
	Category     domain.FileCategory
	EntityType   string
	EntityID     *sharedDomain.ID
	UploadedBy   sharedDomain.ID
	TenantID     sharedDomain.ID
	IsPublic     bool
	BucketName   string
	ProcessImage bool
	Tags         map[string]string
}

// SecureUploadResponse represents a secure file upload response
type SecureUploadResponse struct {
	File         *domain.File        `json:"file"`
	ThumbnailURL string              `json:"thumbnail_url,omitempty"`
	PresignedURL string              `json:"presigned_url,omitempty"`
	SecurityScan *SecurityScanResult `json:"security_scan,omitempty"`
}

// SecurityScanResult represents security scan results
type SecurityScanResult struct {
	IsClean       bool      `json:"is_clean"`
	ThreatFound   string    `json:"threat_found,omitempty"`
	ScanTimestamp time.Time `json:"scan_timestamp"`
	ScanProvider  string    `json:"scan_provider"`
}

// UploadFile uploads a file with comprehensive security validation
func (s *SecureFileService) UploadFile(ctx context.Context, req SecureUploadRequest) (*SecureUploadResponse, error) {
	// 1. Validate tenant context
	if req.TenantID.IsEmpty() {
		return nil, sharedDomain.NewValidationError("tenant_id", "tenant ID is required")
	}

	if req.UploadedBy.IsEmpty() {
		return nil, sharedDomain.NewValidationError("uploaded_by", "uploader ID is required")
	}

	// 2. Validate file request
	if err := s.validateUploadRequest(req); err != nil {
		return nil, err
	}

	// 2b. Enforce the tenant's subscription-plan storage cap before writing. The
	// reserve is atomic/race-free; released by the deferred rollback if any later
	// step fails, kept permanent once the metadata row is committed.
	committed := false
	release, err := s.reserveStorage(ctx, req.TenantID, req.FileSize)
	if err != nil {
		return nil, err
	}
	defer release(&committed)

	// 3. Buffer content for multiple operations (virus scan, validation, upload)
	contentBuffer := &bytes.Buffer{}
	if _, err := io.Copy(contentBuffer, req.Content); err != nil {
		return nil, fmt.Errorf("failed to buffer file content: %w", err)
	}

	// 4. Validate file content
	validationResult, err := s.validateFileContent(ctx, contentBuffer.Bytes(), req)
	if err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	if !validationResult.IsValid {
		return nil, sharedDomain.NewValidationError("file_content", validationResult.ErrorMessage)
	}

	// 5. Virus scan if enabled
	var scanResult *SecurityScanResult
	if s.enableVirusScanning {
		scanResult, err = s.performVirusScan(ctx, contentBuffer.Bytes())
		if err != nil {
			s.logger.Error("Virus scan failed",
				sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
				sharedDomain.Field{Key: "filename", Value: req.FileName},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			// Continue with upload but log the failure
		}

		if scanResult != nil && !scanResult.IsClean {
			return nil, sharedDomain.NewValidationError("file_security",
				fmt.Sprintf("security threat detected: %s", scanResult.ThreatFound))
		}
	}

	// 6. Create file entity
	file, err := domain.NewFile(
		req.FileName,
		req.FileName, // Will be updated with secure path
		req.FileSize,
		req.ContentType,
		req.UploadedBy,
		req.TenantID,
		domain.StorageProviderS3,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create file entity: %w", err)
	}

	// 7. Set file category and entity association
	if err := file.SetCategory(req.Category, req.EntityType, *req.EntityID); err != nil {
		return nil, fmt.Errorf("failed to set file category: %w", err)
	}

	// 8. Set public/private access
	if req.IsPublic {
		if err := file.MarkAsPublic(); err != nil {
			return nil, fmt.Errorf("failed to mark file as public: %w", err)
		}
	}

	// 9. Generate secure storage path
	pathConfig := storage.PathConfig{
		TenantID:   req.TenantID.String(),
		UserID:     req.UploadedBy.String(),
		Category:   string(req.Category),
		EntityType: req.EntityType,
		FileName:   req.FileName,
		IsPublic:   req.IsPublic,
		Timestamp:  time.Now().UTC(),
	}

	if req.EntityID != nil {
		pathConfig.EntityID = req.EntityID.String()
	}

	var storagePath string
	if req.IsPublic {
		storagePath = s.pathGenerator.GeneratePublicPath(pathConfig)
	} else {
		storagePath = s.pathGenerator.GenerateSecurePath(pathConfig)
	}

	// 10. Prepare upload metadata
	uploadMetadata := map[string]string{
		"tenant_id":     req.TenantID.String(),
		"uploaded_by":   req.UploadedBy.String(),
		"category":      string(req.Category),
		"file_id":       file.ID.String(),
		"original_name": req.FileName,
		"checksum":      validationResult.Checksum,
	}

	if req.EntityType != "" {
		uploadMetadata["entity_type"] = req.EntityType
	}
	if req.EntityID != nil {
		uploadMetadata["entity_id"] = req.EntityID.String()
	}

	// Add custom tags
	for key, value := range req.Tags {
		uploadMetadata["tag_"+key] = value
	}

	// 11. Upload to storage
	bucketName := req.BucketName
	if bucketName == "" {
		bucketName = s.defaultBucket
	}

	uploadRequest := interfaces.UploadRequest{
		FileName:    storagePath,
		ContentType: req.ContentType,
		FileSize:    req.FileSize,
		Content:     bytes.NewReader(contentBuffer.Bytes()),
		BucketName:  bucketName,
		ACL:         s.getACLForFile(req.IsPublic),
		Metadata:    uploadMetadata,
	}

	uploadResult, err := s.storageService.UploadFile(ctx, uploadRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to storage: %w", err)
	}

	// 12. Update file with storage information
	if err := file.UpdateStorageInfo(uploadResult.StoragePath, uploadResult.URL); err != nil {
		return nil, fmt.Errorf("failed to update storage info: %w", err)
	}

	// Update S3-specific metadata if available
	if err := file.UpdateS3Info(bucketName, storagePath, uploadResult.ETag, "", ""); err != nil {
		return nil, fmt.Errorf("failed to update S3 info: %w", err)
	}

	// 13. Set checksum
	if err := file.SetChecksum(validationResult.Checksum); err != nil {
		return nil, fmt.Errorf("failed to set checksum: %w", err)
	}

	// 14. Update scan result if performed
	if scanResult != nil {
		scanResultStr := fmt.Sprintf("clean=true,provider=%s", scanResult.ScanProvider)
		if !scanResult.IsClean {
			scanResultStr = fmt.Sprintf("clean=false,threat=%s,provider=%s",
				scanResult.ThreatFound, scanResult.ScanProvider)
		}
		if err := file.UpdateScanResult(scanResultStr); err != nil {
			return nil, fmt.Errorf("failed to update scan result: %w", err)
		}
	}

	// 15. Process image if required
	var thumbnailURL string
	if req.ProcessImage && file.IsImage() {
		thumbnailURL, err = s.processImageFile(ctx, contentBuffer.Bytes(), file)
		if err != nil {
			s.logger.Warn("Failed to process image",
				sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
			// Continue without thumbnail
		}
	}

	// 16. Save file to repository
	if err := s.fileRepo.Create(ctx, file); err != nil {
		// Try to cleanup uploaded file
		if cleanupErr := s.storageService.DeleteFile(ctx, uploadResult.StoragePath); cleanupErr != nil {
			s.logger.Error("Failed to cleanup file after database error",
				sharedDomain.Field{Key: "storage_path", Value: uploadResult.StoragePath},
				sharedDomain.Field{Key: "cleanup_error", Value: cleanupErr.Error()})
		}
		return nil, fmt.Errorf("failed to save file to repository: %w", err)
	}

	// 17. Generate presigned URL for immediate access (if needed)
	var presignedURL string
	if !req.IsPublic {
		presignedURL, err = s.storageService.GetFileURL(ctx, uploadResult.StoragePath, 24*time.Hour)
		if err != nil {
			s.logger.Warn("Failed to generate presigned URL",
				sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Metadata persisted — the reservation is now permanent.
	committed = true

	// 18. Log successful upload
	s.logger.Info("File uploaded successfully",
		sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "filename", Value: req.FileName},
		sharedDomain.Field{Key: "size", Value: req.FileSize},
		sharedDomain.Field{Key: "storage_path", Value: uploadResult.StoragePath})

	return &SecureUploadResponse{
		File:         file,
		ThumbnailURL: thumbnailURL,
		PresignedURL: presignedURL,
		SecurityScan: scanResult,
	}, nil
}

// GetFileSecurely retrieves a file with comprehensive security validation
func (s *SecureFileService) GetFileSecurely(ctx context.Context, fileID sharedDomain.ID, tenantID sharedDomain.ID) (*domain.File, error) {
	// 1. Get file from repository
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	// 2. CRITICAL: Validate tenant isolation
	if file.TenantID != tenantID {
		s.logger.Warn("Cross-tenant file access attempt",
			sharedDomain.Field{Key: "file_id", Value: fileID.String()},
			sharedDomain.Field{Key: "file_tenant", Value: file.TenantID.String()},
			sharedDomain.Field{Key: "requesting_tenant", Value: tenantID.String()})
		return nil, sharedDomain.NewNotFoundError("file", fileID.String())
	}

	// 3. Validate file is not deleted (including files deleted due to threats)
	if file.IsDeleted() {
		return nil, sharedDomain.NewNotFoundError("file", fileID.String())
	}

	// 4. Update last accessed timestamp
	if err := file.UpdateLastAccessed(); err != nil {
		s.logger.Warn("Failed to update last accessed time",
			sharedDomain.Field{Key: "file_id", Value: fileID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	return file, nil
}

// validateUploadRequest validates the upload request
func (s *SecureFileService) validateUploadRequest(req SecureUploadRequest) error {
	if req.FileName == "" {
		return sharedDomain.NewValidationError("file_name", "file name is required")
	}

	if req.FileSize <= 0 {
		return sharedDomain.NewValidationError("file_size", "file size must be greater than 0")
	}

	if req.FileSize > s.maxFileSize {
		return sharedDomain.NewValidationError("file_size",
			fmt.Sprintf("file size exceeds maximum allowed size of %d bytes", s.maxFileSize))
	}

	if req.ContentType == "" {
		req.ContentType = domain.GetMimeTypeFromExtension(req.FileName)
	}

	return nil
}

// validateFileContent validates file content using the validation service
func (s *SecureFileService) validateFileContent(ctx context.Context, content []byte, req SecureUploadRequest) (*interfaces.FileValidationResult, error) {
	validationReq := interfaces.FileValidationRequest{
		FileName:    req.FileName,
		ContentType: req.ContentType,
		FileSize:    req.FileSize,
		Category:    string(req.Category),
		MaxSize:     s.maxFileSize,
	}

	return s.validator.ValidateFile(ctx, validationReq)
}

// performVirusScan performs virus scanning if enabled
func (s *SecureFileService) performVirusScan(ctx context.Context, content []byte) (*SecurityScanResult, error) {
	contentReader := bytes.NewReader(content)
	virusScanResult, err := s.validator.ScanForVirus(ctx, contentReader)
	if err != nil {
		return nil, err
	}

	return &SecurityScanResult{
		IsClean:       virusScanResult.IsClean,
		ThreatFound:   virusScanResult.ThreatFound,
		ScanTimestamp: time.Now().UTC(),
		ScanProvider:  "internal", // or get from scan result
	}, nil
}

// processImageFile processes an image file (thumbnails, dimensions, etc.)
func (s *SecureFileService) processImageFile(ctx context.Context, content []byte, file *domain.File) (string, error) {
	if s.imageProcessor == nil {
		return "", nil
	}

	contentReader := bytes.NewReader(content)

	// Get image dimensions
	width, height, err := s.imageProcessor.GetImageDimensions(ctx, contentReader)
	if err != nil {
		return "", fmt.Errorf("failed to get image dimensions: %w", err)
	}

	// Update file with dimensions
	if err := file.UpdateImageDimensions(width, height, ""); err != nil {
		return "", fmt.Errorf("failed to update image dimensions: %w", err)
	}

	// Create thumbnail
	contentReader = bytes.NewReader(content) // Reset reader
	thumbnailReader, err := s.imageProcessor.CreateThumbnail(ctx, contentReader, 200, 200, "jpeg")
	if err != nil {
		return "", fmt.Errorf("failed to create thumbnail: %w", err)
	}

	// Generate thumbnail path
	thumbnailPath := s.pathGenerator.GenerateThumbnailPath(file.StoragePath, "200x200")

	// Upload thumbnail
	thumbnailBuffer := &bytes.Buffer{}
	if _, err := io.Copy(thumbnailBuffer, thumbnailReader); err != nil {
		return "", fmt.Errorf("failed to buffer thumbnail: %w", err)
	}

	uploadRequest := interfaces.UploadRequest{
		FileName:    thumbnailPath,
		ContentType: "image/jpeg",
		FileSize:    int64(thumbnailBuffer.Len()),
		Content:     thumbnailBuffer,
		BucketName:  file.BucketName,
		ACL:         s.getACLForFile(file.IsPublic),
		Metadata: map[string]string{
			"tenant_id":     file.TenantID.String(),
			"original_file": file.ID.String(),
			"thumbnail":     "true",
			"size":          "200x200",
		},
	}

	uploadResult, err := s.storageService.UploadFile(ctx, uploadRequest)
	if err != nil {
		return "", fmt.Errorf("failed to upload thumbnail: %w", err)
	}

	return uploadResult.URL, nil
}

// getACLForFile returns appropriate ACL based on file visibility
func (s *SecureFileService) getACLForFile(isPublic bool) string {
	if isPublic {
		return "public-read"
	}
	return "private"
}
