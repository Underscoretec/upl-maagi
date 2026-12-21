package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// StorageReserver is the driver-free port the file service uses to enforce the
// tenant's subscription-plan storage cap. It is satisfied by an adapter over the
// shared EntitlementService (wired in bootstrap). Reserve is atomic/race-free at
// the implementation; ok=false means the reservation would exceed the cap.
type StorageReserver interface {
	// Reserve atomically reserves n bytes against the tenant's storage counter.
	// ok=false means the cap would be exceeded (no change made); err is reserved
	// for infrastructural failures.
	Reserve(ctx context.Context, tenantID sharedDomain.ID, n int64) (ok bool, err error)
	// Release returns n bytes to the tenant's counter (clamped at zero).
	Release(ctx context.Context, tenantID sharedDomain.ID, n int64) error
}

// FileService handles file management operations
type FileService struct {
	fileRepo       domain.FileRepository
	storageService interfaces.StorageService
	imageProcessor interfaces.ImageProcessingService
	validator      interfaces.FileValidationService
	logger         sharedDomain.Logger
	defaultBucket  string
	maxFileSize    int64
	tx             persistence.TxManager // Optional; RLS-scoped unit-of-work for background operations
	storage        StorageReserver       // Optional; nil disables plan storage enforcement (fail-open)
	blobDecryptor  BlobDecryptor         // Optional; reads import files stored encrypted
}

// FileServiceConfig represents file service configuration
type FileServiceConfig struct {
	DefaultBucket string `json:"default_bucket"`
	MaxFileSize   int64  `json:"max_file_size"`
}

// NewFileService creates a new file service
func NewFileService(
	fileRepo domain.FileRepository,
	storageService interfaces.StorageService,
	imageProcessor interfaces.ImageProcessingService,
	validator interfaces.FileValidationService,
	config FileServiceConfig,
	logger sharedDomain.Logger,
) *FileService {
	return &FileService{
		fileRepo:       fileRepo,
		storageService: storageService,
		imageProcessor: imageProcessor,
		validator:      validator,
		logger:         logger,
		defaultBucket:  config.DefaultBucket,
		maxFileSize:    config.MaxFileSize,
	}
}

// SetTxManager wires the RLS-scoped TxManager used for background operations
// (e.g. persisting virus-scan results). WithinTenantTx applies the tenant GUC +
// SET LOCAL ROLE, so the async fileRepo.Update runs under the correct tenant
// isolation. Replaces the former GORM SetRLSDatabase.
func (s *FileService) SetTxManager(tx persistence.TxManager) {
	s.tx = tx
}

// SetStorageReserver wires the subscription-plan storage enforcer. When set,
// UploadFile reserves each file's bytes before writing to storage (rejecting over
// the cap with domain.ErrStorageQuotaExceeded) and DeleteFile releases them. Left
// nil, storage enforcement is disabled and uploads behave as before.
func (s *FileService) SetStorageReserver(r StorageReserver) {
	s.storage = r
}

// UploadFileRequest represents a file upload request
type UploadFileRequest struct {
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
	Metadata     sharedDomain.JSONMap // Optional metadata (e.g., entity_context for document hub)
	// InDocumentsHub shows the file in the Documents Hub: generated document
	// PDFs, ZIP-imported documents, disbursement attachments. Off by default.
	InDocumentsHub bool
	// SelfDescribingEncryption: Content is already an encrypted blob in the
	// self-describing format (the import encryption); reads decrypt it.
	SelfDescribingEncryption bool
}

// UploadFileResponse represents a file upload response
type UploadFileResponse struct {
	File         *domain.File `json:"file"`
	ThumbnailURL string       `json:"thumbnail_url,omitempty"`
}

// UploadFile uploads a file and stores its metadata
func (s *FileService) UploadFile(ctx context.Context, req UploadFileRequest) (*UploadFileResponse, error) {
	if req.FileName == "" {
		return nil, sharedDomain.NewValidationError("file_name", "file name is required")
	}

	if req.ContentType == "" {
		req.ContentType = domain.GetMimeTypeFromExtension(req.FileName)
	}

	if req.BucketName == "" {
		req.BucketName = s.defaultBucket
	}

	// Validate the file
	validationReq := interfaces.FileValidationRequest{
		FileName:    req.FileName,
		ContentType: req.ContentType,
		FileSize:    req.FileSize,
		Category:    string(req.Category),
		MaxSize:     s.maxFileSize,
	}

	validationResult, err := s.validator.ValidateFile(ctx, validationReq)
	if err != nil {
		return nil, fmt.Errorf("failed to validate file: %w", err)
	}

	if !validationResult.IsValid {
		return nil, sharedDomain.NewValidationError("file", validationResult.ErrorMessage)
	}

	// Read file content into memory for processing
	var buf bytes.Buffer
	fileSize, err := io.Copy(&buf, req.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to read file content: %w", err)
	}

	if fileSize != req.FileSize {
		return nil, sharedDomain.NewValidationError("file_size", "actual file size doesn't match reported size")
	}

	// Enforce the tenant's subscription-plan storage cap BEFORE writing to storage.
	// The reserve is atomic/race-free; if it would exceed the cap we reject with a
	// 413-mapped domain error. Any failure after a successful reserve (storage
	// upload, metadata persist) releases the bytes via the deferred rollback below,
	// so a rejected/aborted upload never leaks counter space.
	committed := false
	if s.storage != nil && fileSize > 0 {
		ok, err := s.storage.Reserve(ctx, req.TenantID, fileSize)
		if err != nil {
			return nil, fmt.Errorf("failed to reserve storage quota: %w", err)
		}
		if !ok {
			return nil, domain.ErrStorageQuotaExceeded
		}
		defer func() {
			if !committed {
				if relErr := s.storage.Release(ctx, req.TenantID, fileSize); relErr != nil && s.logger != nil {
					s.logger.Error("Failed to release storage reservation after failed upload",
						sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
						sharedDomain.Field{Key: "bytes", Value: fileSize},
						sharedDomain.Field{Key: "error", Value: relErr.Error()})
				}
			}
		}()
	}

	// Calculate checksum
	checksum, err := s.validator.CalculateChecksum(ctx, bytes.NewReader(buf.Bytes()))
	if err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to calculate checksum", sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Generate unique filename for storage
	uniqueFileName := s.generateUniqueFileName(req.FileName)

	// Create file entity
	file, err := domain.NewFile(req.FileName, uniqueFileName, fileSize, req.ContentType,
		req.UploadedBy, req.TenantID, s.storageProvider())
	if err != nil {
		return nil, fmt.Errorf("failed to create file entity: %w", err)
	}

	// Set category and entity association. A file without an entity keeps
	// the category it was uploaded with.
	if req.EntityID != nil && req.EntityType != "" {
		if err := file.SetCategory(req.Category, req.EntityType, *req.EntityID); err != nil {
			return nil, fmt.Errorf("failed to set file category: %w", err)
		}
	} else if req.Category != "" {
		file.FileCategory = req.Category
	}
	file.InDocumentsHub = req.InDocumentsHub
	if req.SelfDescribingEncryption {
		file.MarkSelfDescribingEncryption()
	}

	// Set metadata if provided (e.g., entity_context for document hub display)
	if req.Metadata != nil {
		file.Metadata = req.Metadata
	}

	// Set checksum if calculated
	if checksum != "" {
		if err := file.SetChecksum(checksum); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to set checksum", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}

	// Set public access
	if req.IsPublic {
		if err := file.MarkAsPublic(); err != nil {
			return nil, fmt.Errorf("failed to mark file as public: %w", err)
		}
	}

	// Process image if it's an image file and processing is requested
	var processedContent io.Reader = bytes.NewReader(buf.Bytes())
	var thumbnailURL string

	if req.ProcessImage && file.IsImage() {
		processResult, err := s.imageProcessor.ProcessImage(ctx, interfaces.ImageProcessingRequest{
			OriginalData:    bytes.NewReader(buf.Bytes()),
			CreateThumbnail: true,
			ThumbnailWidth:  300,
			ThumbnailHeight: 300,
			OptimizeQuality: 85,
			OutputFormat:    "jpeg",
		})
		if err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to process image", sharedDomain.Field{Key: "error", Value: err.Error()})
			}
			// Continue with original image
		} else {
			// Update file with image dimensions
			if err := file.UpdateImageDimensions(processResult.Width, processResult.Height, ""); err != nil {
				if s.logger != nil {
					s.logger.Warn("Failed to update image dimensions", sharedDomain.Field{Key: "error", Value: err.Error()})
				}
			}

			// Use processed image
			processedContent = processResult.ProcessedData

			// Upload thumbnail if available
			if processResult.ThumbnailData != nil {
				thumbnailFileName := s.generateThumbnailFileName(file.FileName)
				thumbnailUploadReq := interfaces.UploadRequest{
					FileName:    thumbnailFileName,
					ContentType: "image/jpeg",
					FileSize:    -1, // We don't know the size
					Content:     processResult.ThumbnailData,
					BucketName:  req.BucketName,
					ACL:         "public-read",
				}

				thumbnailResult, err := s.storageService.UploadFile(ctx, thumbnailUploadReq)
				if err != nil {
					if s.logger != nil {
						s.logger.Warn("Failed to upload thumbnail", sharedDomain.Field{Key: "error", Value: err.Error()})
					}
				} else {
					thumbnailURL = thumbnailResult.URL
					if err := file.UpdateImageDimensions(processResult.Width, processResult.Height, thumbnailURL); err != nil {
						if s.logger != nil {
							s.logger.Warn("Failed to update thumbnail URL", sharedDomain.Field{Key: "error", Value: err.Error()})
						}
					}
				}
			}
		}
	}

	// Upload to storage
	acl := "private"
	if req.IsPublic {
		acl = "public-read"
	}

	// Sanitize original filename for S3 metadata (avoid signature issues with special chars)
	sanitizedOriginalName := s.sanitizeMetadataValue(req.FileName)

	uploadReq := interfaces.UploadRequest{
		FileName:    file.FileName,
		ContentType: req.ContentType,
		FileSize:    fileSize,
		Content:     processedContent,
		BucketName:  req.BucketName,
		ACL:         acl,
		Metadata: map[string]string{
			"tenant_id":     req.TenantID.String(),
			"uploaded_by":   req.UploadedBy.String(),
			"category":      string(req.Category),
			"original-name": sanitizedOriginalName,
		},
	}

	uploadResult, err := s.storageService.UploadFile(ctx, uploadReq)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to storage: %w", err)
	}

	// Update file with storage information
	// Storage backends already include the bucket in the returned path
	// (S3: "s3://bucket/key"), so use it directly
	storagePath := uploadResult.StoragePath
	if err := file.UpdateStorageInfo(storagePath, uploadResult.URL); err != nil {
		return nil, fmt.Errorf("failed to update storage info: %w", err)
	}

	// Save file metadata to database
	if err := s.fileRepo.Create(ctx, file); err != nil {
		// Try to cleanup uploaded file
		if deleteErr := s.storageService.DeleteFile(ctx, storagePath); deleteErr != nil {
			if s.logger != nil {
				s.logger.Error("Failed to cleanup uploaded file after database error",
					sharedDomain.Field{Key: "storage_path", Value: storagePath},
					sharedDomain.Field{Key: "delete_error", Value: deleteErr.Error()})
			}
		}
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
	}

	// Perform virus scan asynchronously with proper RLS context
	// Extract tenant info BEFORE spawning goroutine (context will be lost in goroutine)
	tenantID := file.TenantID.String()
	go func() {
		scanCtx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()

		s.performVirusScanWithRLS(scanCtx, file, tenantID)
	}()

	// Metadata persisted — the reservation is now permanent; stop the deferred release.
	committed = true

	if s.logger != nil {
		s.logger.Info("File uploaded successfully",
			sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
			sharedDomain.Field{Key: "file_name", Value: file.FileName},
			sharedDomain.Field{Key: "size", Value: fileSize})
	}

	return &UploadFileResponse{
		File:         file,
		ThumbnailURL: thumbnailURL,
	}, nil
}

// GetFile retrieves a file by ID
func (s *FileService) GetFile(ctx context.Context, fileID sharedDomain.ID) (*domain.File, error) {
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	// Update last accessed timestamp
	if err := file.UpdateLastAccessed(); err == nil {
		if updateErr := s.fileRepo.Update(ctx, file); updateErr != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to update last accessed time",
					sharedDomain.Field{Key: "file_id", Value: fileID.String()},
					sharedDomain.Field{Key: "error", Value: updateErr.Error()})
			}
		}
	}

	return file, nil
}

// GetFileURL gets a URL for accessing a file
func (s *FileService) GetFileURL(ctx context.Context, fileID sharedDomain.ID, expiry time.Duration) (string, error) {
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return "", err
	}

	if file.IsPublic {
		return file.StorageURL, nil
	}

	// An encrypted blob can't be served by the storage directly: the API
	// streams it decrypted (the inline route, authenticated by query token).
	if file.HasSelfDescribingEncryption() {
		return fmt.Sprintf("/api/v1/files/%s/inline", file.ID.String()), nil
	}

	// Generate presigned URL for private files
	return s.storageService.GetFileURL(ctx, file.StoragePath, expiry)
}

// DeleteFile deletes a file
func (s *FileService) DeleteFile(ctx context.Context, fileID sharedDomain.ID) error {
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return err
	}

	// Delete from storage
	if err := s.storageService.DeleteFile(ctx, file.StoragePath); err != nil {
		if s.logger != nil {
			s.logger.Warn("Failed to delete file from storage",
				sharedDomain.Field{Key: "file_id", Value: fileID.String()},
				sharedDomain.Field{Key: "storage_path", Value: file.StoragePath},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	// Delete thumbnail if exists
	if file.ThumbnailURL != nil && *file.ThumbnailURL != "" {
		// Extract thumbnail path and delete
		// This is simplified - in practice you'd need proper path parsing
	}

	// Mark as deleted in database
	if err := s.fileRepo.Delete(ctx, fileID); err != nil {
		return err
	}

	// Release the file's bytes back to the tenant's storage counter. Best-effort:
	// the row is already deleted, and the reconcile-from-storage safety-net job will
	// true-up any drift if this release is lost.
	if s.storage != nil && file.FileSize > 0 {
		if relErr := s.storage.Release(ctx, file.TenantID, file.FileSize); relErr != nil && s.logger != nil {
			s.logger.Error("Failed to release storage after file delete",
				sharedDomain.Field{Key: "file_id", Value: fileID.String()},
				sharedDomain.Field{Key: "tenant_id", Value: file.TenantID.String()},
				sharedDomain.Field{Key: "bytes", Value: file.FileSize},
				sharedDomain.Field{Key: "error", Value: relErr.Error()})
		}
	}

	return nil
}

// GetFilesByEntity gets files associated with an entity
func (s *FileService) GetFilesByEntity(ctx context.Context, entityType string, entityID, tenantID sharedDomain.ID) ([]*domain.File, error) {
	return s.fileRepo.GetByEntity(ctx, entityType, entityID, tenantID)
}

// SearchByTenant returns one page of a tenant's active files (at most 200, 50
// by default) and the total matching the search.
func (s *FileService) SearchByTenant(ctx context.Context, tenantID sharedDomain.ID, search domain.FileSearch) ([]*domain.File, int64, error) {
	if search.Limit <= 0 || search.Limit > 200 {
		search.Limit = 50
	}
	if search.Offset < 0 {
		search.Offset = 0
	}
	return s.fileRepo.SearchByTenant(ctx, tenantID, search)
}

// GetUsageStats gets file usage statistics for a tenant
func (s *FileService) GetUsageStats(ctx context.Context, tenantID sharedDomain.ID) (*domain.FileUsageStats, error) {
	return s.fileRepo.GetUsageStatsByTenant(ctx, tenantID)
}

// DownloadFile downloads a file's content by file ID
func (s *FileService) DownloadFile(ctx context.Context, fileID sharedDomain.ID) (io.ReadCloser, error) {
	// Get file metadata
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return nil, err
	}

	// DEBUG: Log file details
	if s.logger != nil {
		s.logger.Info("DownloadFile - File details",
			sharedDomain.Field{Key: "file_id", Value: fileID.String()},
			sharedDomain.Field{Key: "storage_path", Value: file.StoragePath},
			sharedDomain.Field{Key: "storage_provider", Value: string(file.StorageProvider)},
			sharedDomain.Field{Key: "file_name", Value: file.FileName})
	}

	// Download from storage
	reader, err := s.storageService.DownloadFile(ctx, file.StoragePath)
	if err != nil {
		return nil, fmt.Errorf("failed to download file from storage: %w", err)
	}
	if file.HasSelfDescribingEncryption() {
		if s.blobDecryptor == nil {
			_ = reader.Close()
			return nil, fmt.Errorf("file %s is encrypted and no decryptor is configured", fileID)
		}
		if reader, err = s.blobDecryptor(ctx, reader); err != nil {
			return nil, fmt.Errorf("failed to decrypt file: %w", err)
		}
	}

	// Update last accessed timestamp synchronously (fast operation, no need for goroutine)
	// This ensures we have proper RLS context for the update
	if err := file.UpdateLastAccessed(); err == nil {
		if updateErr := s.fileRepo.Update(ctx, file); updateErr != nil && s.logger != nil {
			s.logger.Warn("Failed to update last accessed time",
				sharedDomain.Field{Key: "file_id", Value: fileID.String()},
				sharedDomain.Field{Key: "error", Value: updateErr.Error()})
		}
	}

	return reader, nil
}

// GetFileByPath gets a file by its storage path
func (s *FileService) GetFileByPath(ctx context.Context, storagePath string) (*domain.File, error) {
	// This would require an additional method in the repository interface
	// For now, we'll search by filename (this is a simplification)
	// In a production system, you'd want to add a GetByStoragePath method to the repository

	// Extract filename from path
	parts := strings.Split(storagePath, "/")
	fileName := parts[len(parts)-1]

	file, err := s.fileRepo.GetByFileName(ctx, fileName)
	if err != nil {
		return nil, err
	}

	return file, nil
}

// performVirusScanWithRLS performs virus scanning with proper RLS tenant context.
// This is used for background operations that run outside of HTTP request context.
func (s *FileService) performVirusScanWithRLS(ctx context.Context, file *domain.File, tenantID string) {
	// Download file content for scanning (storage doesn't need RLS)
	reader, err := s.storageService.DownloadFile(ctx, file.StoragePath)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to download file for virus scan",
				sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return
	}
	defer reader.Close()

	// Perform virus scan
	scanResult, err := s.validator.ScanForVirus(ctx, reader)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to perform virus scan",
				sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return
	}

	// Update scan result on the file entity
	scanDetails := scanResult.ScanDetails
	if !scanResult.IsClean {
		scanDetails = fmt.Sprintf("THREAT DETECTED: %s - %s", scanResult.ThreatFound, scanResult.ScanDetails)
	}

	if err := file.UpdateScanResult(scanDetails); err != nil {
		if s.logger != nil {
			s.logger.Error("Failed to update scan result",
				sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
		return
	}

	// Update in database with proper RLS context via the TxManager unit-of-work.
	if s.tx != nil {
		err := s.tx.WithinTenantTx(ctx, tenantID, func(txCtx context.Context) error {
			return s.fileRepo.Update(txCtx, file)
		})
		if err != nil && s.logger != nil {
			s.logger.Error("Failed to save scan result (RLS context)",
				sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	} else {
		// Fallback: try without an explicit unit-of-work (the ctx-only repo still
		// opens its own tenant-scoped tx from the file's tenant).
		if err := s.fileRepo.Update(ctx, file); err != nil {
			if s.logger != nil {
				s.logger.Warn("Failed to save scan result (no TxManager configured)",
					sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
					sharedDomain.Field{Key: "error", Value: err.Error()})
			}
		}
	}
}

// performVirusScan performs virus scanning on a file (deprecated - use performVirusScanWithRLS)
func (s *FileService) performVirusScan(ctx context.Context, file *domain.File) {
	s.performVirusScanWithRLS(ctx, file, file.TenantID.String())
}

// generateUniqueFileName generates a unique filename for storage
func (s *FileService) generateUniqueFileName(originalFileName string) string {
	id := sharedDomain.NewID()
	ext := ""
	if dotIndex := strings.LastIndex(originalFileName, "."); dotIndex != -1 {
		ext = originalFileName[dotIndex:]
	}
	return fmt.Sprintf("%s%s", id.String(), ext)
}

// generateThumbnailFileName generates a filename for a thumbnail
func (s *FileService) generateThumbnailFileName(originalFileName string) string {
	id := sharedDomain.NewID()
	return fmt.Sprintf("thumb_%s.jpg", id.String())
}

// sanitizeMetadataValue sanitizes a string for use in S3 metadata
// S3 metadata values must be ASCII and some S3-compatible services (like Garage)
// may have issues with certain characters in signature calculation
func (s *FileService) sanitizeMetadataValue(value string) string {
	// Replace non-ASCII and problematic characters
	var result strings.Builder
	for _, char := range value {
		// Allow basic ASCII alphanumeric, spaces, and common punctuation
		if (char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == ' ' || char == '-' || char == '_' || char == '.' {
			result.WriteRune(char)
		} else {
			result.WriteRune('_')
		}
	}
	return result.String()
}

// storageProvider names the backend the files are stored in, as the storage
// service reports it (S3 when it doesn't say).
func (s *FileService) storageProvider() domain.StorageProvider {
	if named, ok := s.storageService.(interface{ ProviderName() string }); ok {
		return domain.StorageProvider(named.ProviderName())
	}
	return domain.StorageProviderS3
}

// BlobDecryptor reads a self-describing encrypted blob back to plaintext (a
// blob without the encryption header is returned as it is).
type BlobDecryptor func(ctx context.Context, r io.ReadCloser) (io.ReadCloser, error)

// SetBlobDecryptor wires the decryptor for files stored encrypted in the
// self-describing format (import files).
func (s *FileService) SetBlobDecryptor(d BlobDecryptor) {
	s.blobDecryptor = d
}
