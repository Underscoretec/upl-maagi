package services

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/domain"
	"maagi/internal/modules/files/infrastructure/storage"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// EncryptedFileService extends SecureFileService with document encryption support
type EncryptedFileService struct {
	*SecureFileService
	documentEncryptor *encryption.DocumentEncryptor
	enableEncryption  bool
}

// EncryptedFileServiceConfig represents configuration for encrypted file service
type EncryptedFileServiceConfig struct {
	SecureFileServiceConfig
	EnableEncryption bool `json:"enable_encryption"`
}

// NewEncryptedFileService creates a new encrypted file service
func NewEncryptedFileService(
	fileRepo domain.FileRepository,
	storageService interfaces.StorageService,
	imageProcessor interfaces.ImageProcessingService,
	validator interfaces.FileValidationService,
	pathGenerator *storage.SecurePathGenerator,
	documentEncryptor *encryption.DocumentEncryptor,
	config EncryptedFileServiceConfig,
	logger sharedDomain.Logger,
) *EncryptedFileService {
	secureService := NewSecureFileService(
		fileRepo,
		storageService,
		imageProcessor,
		validator,
		pathGenerator,
		config.SecureFileServiceConfig,
		logger,
	)

	return &EncryptedFileService{
		SecureFileService: secureService,
		documentEncryptor: documentEncryptor,
		enableEncryption:  config.EnableEncryption,
	}
}

// UploadFileWithEncryption uploads a file with optional encryption for sensitive documents
func (s *EncryptedFileService) UploadFileWithEncryption(ctx context.Context, req SecureUploadRequest) (*SecureUploadResponse, error) {
	// Determine if encryption is needed based on category or explicit classification
	shouldEncrypt := s.shouldEncryptFile(req)

	if !shouldEncrypt {
		// Fall back to regular secure upload
		return s.UploadFile(ctx, req)
	}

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

	// 2b. Enforce the tenant's plan storage cap once for the encrypted path (the
	// inner uploadEncryptedContent does not reserve). Reserves the plaintext size;
	// the small ciphertext overhead is trued up by the reconcile-from-storage job.
	committed := false
	release, err := s.reserveStorage(ctx, req.TenantID, req.FileSize)
	if err != nil {
		return nil, err
	}
	defer release(&committed)

	// 3. Buffer original content
	originalBuffer := &bytes.Buffer{}
	if _, err := io.Copy(originalBuffer, req.Content); err != nil {
		return nil, fmt.Errorf("failed to buffer file content: %w", err)
	}
	originalContent := originalBuffer.Bytes()
	originalSize := int64(len(originalContent))

	// 4. Validate file content (on original content)
	validationResult, err := s.validateFileContent(ctx, originalContent, req)
	if err != nil {
		return nil, fmt.Errorf("file validation failed: %w", err)
	}

	if !validationResult.IsValid {
		return nil, sharedDomain.NewValidationError("file_content", validationResult.ErrorMessage)
	}

	// 5. Virus scan if enabled (on original content)
	var scanResult *SecurityScanResult
	if s.enableVirusScanning {
		scanResult, err = s.performVirusScan(ctx, originalContent)
		if err != nil {
			s.logger.Error("Virus scan failed",
				sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
				sharedDomain.Field{Key: "filename", Value: req.FileName},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}

		if scanResult != nil && !scanResult.IsClean {
			return nil, sharedDomain.NewValidationError("file_security",
				fmt.Sprintf("security threat detected: %s", scanResult.ThreatFound))
		}
	}

	// 6. Encrypt the content
	encryptedBuffer := &bytes.Buffer{}
	encryptionMetadata, _, err := s.documentEncryptor.EncryptToWriter(
		ctx,
		bytes.NewReader(originalContent),
		encryptedBuffer,
		originalSize,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt file: %w", err)
	}

	s.logger.Info("Document encrypted successfully",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "filename", Value: req.FileName},
		sharedDomain.Field{Key: "original_size", Value: originalSize},
		sharedDomain.Field{Key: "encrypted_size", Value: encryptedBuffer.Len()},
		sharedDomain.Field{Key: "key_version", Value: encryptionMetadata.KeyVersion},
	)

	// 7. Create modified request with encrypted content
	encryptedReq := SecureUploadRequest{
		FileName:     req.FileName,
		Content:      bytes.NewReader(encryptedBuffer.Bytes()),
		ContentType:  req.ContentType,
		FileSize:     int64(encryptedBuffer.Len()),
		Category:     req.Category,
		EntityType:   req.EntityType,
		EntityID:     req.EntityID,
		UploadedBy:   req.UploadedBy,
		TenantID:     req.TenantID,
		IsPublic:     req.IsPublic,
		BucketName:   req.BucketName,
		ProcessImage: false, // Don't process encrypted images
		Tags:         req.Tags,
	}

	// Add encryption metadata to tags
	if encryptedReq.Tags == nil {
		encryptedReq.Tags = make(map[string]string)
	}
	encryptedReq.Tags["encrypted"] = "true"
	encryptedReq.Tags["encryption_algorithm"] = encryptionMetadata.Algorithm

	// 8. Upload encrypted content using base service
	response, err := s.uploadEncryptedContent(ctx, encryptedReq, validationResult.Checksum, scanResult)
	if err != nil {
		return nil, err
	}

	// 9. Set encryption metadata on the file entity
	if err := response.File.SetEncryptionMetadata(
		encryptionMetadata.IV,
		encryptionMetadata.KeyVersion,
		encryptionMetadata.Algorithm,
		originalSize,
	); err != nil {
		s.logger.Error("Failed to set encryption metadata",
			sharedDomain.Field{Key: "file_id", Value: response.File.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	// Update checksum to be of original content (not encrypted)
	if err := response.File.SetChecksum(validationResult.Checksum); err != nil {
		s.logger.Warn("Failed to set original checksum",
			sharedDomain.Field{Key: "file_id", Value: response.File.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}

	// 10. Save file with encryption metadata
	if err := s.fileRepo.Update(ctx, response.File); err != nil {
		return nil, fmt.Errorf("failed to update file with encryption metadata: %w", err)
	}

	// File persisted — the reservation is now permanent.
	committed = true

	return response, nil
}

// uploadEncryptedContent handles the storage upload for encrypted content
func (s *EncryptedFileService) uploadEncryptedContent(
	ctx context.Context,
	req SecureUploadRequest,
	checksum string,
	scanResult *SecurityScanResult,
) (*SecureUploadResponse, error) {
	// This is a simplified version that directly uploads encrypted content
	// Reusing logic from SecureFileService.UploadFile but with pre-encrypted content

	contentBuffer := &bytes.Buffer{}
	if _, err := io.Copy(contentBuffer, req.Content); err != nil {
		return nil, fmt.Errorf("failed to buffer encrypted content: %w", err)
	}

	// Create file entity
	file, err := domain.NewFile(
		req.FileName,
		req.FileName,
		req.FileSize,
		req.ContentType,
		req.UploadedBy,
		req.TenantID,
		domain.StorageProviderS3,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create file entity: %w", err)
	}

	// Set file category and entity association
	if err := file.SetCategory(req.Category, req.EntityType, *req.EntityID); err != nil {
		return nil, fmt.Errorf("failed to set file category: %w", err)
	}

	// Generate secure storage path
	pathConfig := storage.PathConfig{
		TenantID:   req.TenantID.String(),
		UserID:     req.UploadedBy.String(),
		Category:   string(req.Category),
		EntityType: req.EntityType,
		FileName:   req.FileName,
		IsPublic:   req.IsPublic,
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

	// Prepare upload metadata
	uploadMetadata := map[string]string{
		"tenant_id":     req.TenantID.String(),
		"uploaded_by":   req.UploadedBy.String(),
		"category":      string(req.Category),
		"file_id":       file.ID.String(),
		"original_name": req.FileName,
		"checksum":      checksum,
		"encrypted":     "true",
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

	// Upload to storage
	bucketName := req.BucketName
	if bucketName == "" {
		bucketName = s.defaultBucket
	}

	acl := "private"
	if req.IsPublic {
		acl = "public-read"
	}

	uploadRequest := interfaces.UploadRequest{
		FileName:    storagePath,
		ContentType: req.ContentType,
		FileSize:    req.FileSize,
		Content:     bytes.NewReader(contentBuffer.Bytes()),
		BucketName:  bucketName,
		ACL:         acl,
		Metadata:    uploadMetadata,
	}

	uploadResult, err := s.storageService.UploadFile(ctx, uploadRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to upload file to storage: %w", err)
	}

	// Update file with storage information
	if err := file.UpdateStorageInfo(uploadResult.StoragePath, uploadResult.URL); err != nil {
		return nil, fmt.Errorf("failed to update storage info: %w", err)
	}

	// Update S3-specific metadata
	if err := file.UpdateS3Info(bucketName, storagePath, uploadResult.ETag, "", ""); err != nil {
		return nil, fmt.Errorf("failed to update S3 info: %w", err)
	}

	// Set checksum
	if err := file.SetChecksum(checksum); err != nil {
		return nil, fmt.Errorf("failed to set checksum: %w", err)
	}

	// Update scan result if performed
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

	// Save file to repository
	if err := s.fileRepo.Create(ctx, file); err != nil {
		// Try to cleanup uploaded file
		if cleanupErr := s.storageService.DeleteFile(ctx, uploadResult.StoragePath); cleanupErr != nil {
			s.logger.Error("Failed to cleanup file after database error",
				sharedDomain.Field{Key: "storage_path", Value: uploadResult.StoragePath},
				sharedDomain.Field{Key: "cleanup_error", Value: cleanupErr.Error()})
		}
		return nil, fmt.Errorf("failed to save file to repository: %w", err)
	}

	s.logger.Info("Encrypted file uploaded successfully",
		sharedDomain.Field{Key: "file_id", Value: file.ID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "filename", Value: req.FileName},
		sharedDomain.Field{Key: "size", Value: req.FileSize},
		sharedDomain.Field{Key: "storage_path", Value: uploadResult.StoragePath})

	return &SecureUploadResponse{
		File:         file,
		SecurityScan: scanResult,
	}, nil
}

// DownloadFileDecrypted downloads and decrypts a file if it's encrypted
func (s *EncryptedFileService) DownloadFileDecrypted(ctx context.Context, fileID, tenantID sharedDomain.ID) (io.ReadCloser, *domain.File, error) {
	// Get file metadata
	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		return nil, nil, err
	}

	// Validate tenant isolation
	if file.TenantID != tenantID {
		s.logger.Warn("Cross-tenant file access attempt",
			sharedDomain.Field{Key: "file_id", Value: fileID.String()},
			sharedDomain.Field{Key: "file_tenant", Value: file.TenantID.String()},
			sharedDomain.Field{Key: "requesting_tenant", Value: tenantID.String()})
		return nil, nil, sharedDomain.NewNotFoundError("file", fileID.String())
	}

	// Validate file is not deleted
	if file.IsDeleted() {
		return nil, nil, sharedDomain.NewNotFoundError("file", fileID.String())
	}

	// Download from storage
	reader, err := s.storageService.DownloadFile(ctx, file.StoragePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to download file from storage: %w", err)
	}

	// Check if file is encrypted
	if !file.IsEncrypted || s.documentEncryptor == nil {
		// Return as-is
		return reader, file, nil
	}

	// Get encryption metadata
	iv, keyVersion, algorithm, originalSize, ok := file.GetEncryptionMetadata()
	if !ok {
		s.logger.Warn("Encrypted file missing metadata",
			sharedDomain.Field{Key: "file_id", Value: fileID.String()})
		return reader, file, nil
	}

	// Create decryption metadata
	metadata := &encryption.DocumentEncryptionMetadata{
		IV:           iv,
		KeyVersion:   keyVersion,
		Algorithm:    algorithm,
		OriginalSize: originalSize,
	}

	// Decrypt the content
	decReader, err := s.documentEncryptor.DecryptDocument(ctx, reader, metadata)
	if err != nil {
		reader.Close()
		return nil, nil, fmt.Errorf("failed to decrypt file: %w", err)
	}

	s.logger.Info("File decrypted successfully",
		sharedDomain.Field{Key: "file_id", Value: fileID.String()},
		sharedDomain.Field{Key: "key_version", Value: keyVersion})

	// Wrap decrypted reader with closer
	return &decryptedReadCloser{
		Reader:         decReader,
		originalCloser: reader,
	}, file, nil
}

// GetFileSecurelyWithDecryption extends GetFileSecurely with decryption info
func (s *EncryptedFileService) GetFileSecurelyWithDecryption(ctx context.Context, fileID, tenantID sharedDomain.ID) (*domain.File, bool, error) {
	file, err := s.GetFileSecurely(ctx, fileID, tenantID)
	if err != nil {
		return nil, false, err
	}

	return file, file.IsEncrypted, nil
}

// decryptedReadCloser wraps a decrypted reader with the original closer
type decryptedReadCloser struct {
	io.Reader
	originalCloser io.Closer
}

func (d *decryptedReadCloser) Close() error {
	return d.originalCloser.Close()
}

// GetEncryptionStats returns encryption statistics
func (s *EncryptedFileService) GetEncryptionStats() *encryption.DocumentEncryptorStats {
	if s.documentEncryptor == nil {
		return nil
	}
	stats := s.documentEncryptor.GetStats()
	return &stats
}

// IsEncryptionEnabled returns whether encryption is enabled
func (s *EncryptedFileService) IsEncryptionEnabled() bool {
	return s.enableEncryption && s.documentEncryptor != nil
}

// shouldEncryptFile determines if a file should be encrypted based on category and classification
func (s *EncryptedFileService) shouldEncryptFile(req SecureUploadRequest) bool {
	if !s.enableEncryption || s.documentEncryptor == nil {
		return false
	}

	// Check if explicit security classification is provided (via tags)
	if classification, ok := req.Tags["security_classification"]; ok {
		switch domain.SecurityClassification(classification) {
		case domain.SecurityClassificationSensitive, domain.SecurityClassificationHighlySensitive:
			return true
		case domain.SecurityClassificationStandard:
			return false
			// For 'auto' or empty, fall through to category-based logic
		}
	}

	// Fall back to category-based encryption check
	return encryption.ShouldEncryptDocument(string(req.Category))
}

// UploadFileWithClassification uploads a file with explicit security classification
func (s *EncryptedFileService) UploadFileWithClassification(
	ctx context.Context,
	req SecureUploadRequest,
	classification domain.SecurityClassification,
	classificationReason string,
) (*SecureUploadResponse, error) {
	// Add classification to tags for processing
	if req.Tags == nil {
		req.Tags = make(map[string]string)
	}
	req.Tags["security_classification"] = string(classification)

	// Upload with encryption if needed
	response, err := s.UploadFileWithEncryption(ctx, req)
	if err != nil {
		return nil, err
	}

	// Set explicit security classification on the file
	if classification != domain.SecurityClassificationAuto {
		if err := response.File.SetSecurityClassification(classification, classificationReason, req.UploadedBy); err != nil {
			s.logger.Warn("Failed to set security classification",
				sharedDomain.Field{Key: "file_id", Value: response.File.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}

		// Update file in repository with classification
		if err := s.fileRepo.Update(ctx, response.File); err != nil {
			s.logger.Warn("Failed to update file with classification",
				sharedDomain.Field{Key: "file_id", Value: response.File.ID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()})
		}
	}

	return response, nil
}

// UpdateFileClassification updates the security classification of an existing file
func (s *EncryptedFileService) UpdateFileClassification(
	ctx context.Context,
	fileID, tenantID, updatedBy sharedDomain.ID,
	classification domain.SecurityClassification,
	reason string,
) (*domain.File, error) {
	// Get file securely
	file, err := s.GetFileSecurely(ctx, fileID, tenantID)
	if err != nil {
		return nil, err
	}

	// Update classification
	if err := file.SetSecurityClassification(classification, reason, updatedBy); err != nil {
		return nil, fmt.Errorf("failed to set security classification: %w", err)
	}

	// Check if file now requires encryption but isn't encrypted
	if file.RequiresEncryptionByClassification() && !file.IsEncrypted {
		s.logger.Info("File classification changed to sensitive, encryption may be required",
			sharedDomain.Field{Key: "file_id", Value: fileID.String()},
			sharedDomain.Field{Key: "classification", Value: string(classification)})
		// Note: Actual re-encryption would need to be handled by a separate background job
		// as it requires downloading, decrypting (if already encrypted), re-encrypting, and re-uploading
	}

	// Save updated file
	if err := s.fileRepo.Update(ctx, file); err != nil {
		return nil, fmt.Errorf("failed to update file: %w", err)
	}

	s.logger.Info("File classification updated",
		sharedDomain.Field{Key: "file_id", Value: fileID.String()},
		sharedDomain.Field{Key: "classification", Value: string(classification)},
		sharedDomain.Field{Key: "updated_by", Value: updatedBy.String()})

	return file, nil
}

// GetFilesRequiringEncryption returns files that need encryption based on their classification
func (s *EncryptedFileService) GetFilesRequiringEncryption(ctx context.Context, tenantID sharedDomain.ID, limit int) ([]*domain.File, error) {
	// This would typically use a repository method to find files where:
	// 1. security_classification in ('sensitive', 'highly_sensitive') AND is_encrypted = false
	// 2. OR security_classification = 'auto' AND file_category requires encryption AND is_encrypted = false
	//
	// For now, we'll return an empty slice as the actual implementation depends on repository support
	s.logger.Info("Scanning for files requiring encryption",
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
		sharedDomain.Field{Key: "limit", Value: limit})

	return []*domain.File{}, nil
}
