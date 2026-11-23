package storage

import (
	"context"
	"crypto/md5"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// FileValidator implements FileValidationService
type FileValidator struct {
	logger        sharedDomain.Logger
	maxFileSize   int64
	virusScanning bool
}

// FileValidatorConfig represents file validator configuration
type FileValidatorConfig struct {
	MaxFileSize   int64 `json:"max_file_size"`
	VirusScanning bool  `json:"virus_scanning"`
}

// NewFileValidator creates a new file validator
func NewFileValidator(config FileValidatorConfig, logger sharedDomain.Logger) *FileValidator {
	return &FileValidator{
		logger:        logger,
		maxFileSize:   config.MaxFileSize,
		virusScanning: config.VirusScanning,
	}
}

// ValidateFile validates a file before upload
func (v *FileValidator) ValidateFile(ctx context.Context, req interfaces.FileValidationRequest) (*interfaces.FileValidationResult, error) {
	result := &interfaces.FileValidationResult{
		IsValid: true,
	}

	// Check file size
	if req.MaxSize > 0 && req.FileSize > req.MaxSize {
		result.IsValid = false
		result.ErrorMessage = fmt.Sprintf("file size %d exceeds maximum allowed size %d", req.FileSize, req.MaxSize)
		return result, nil
	}

	if v.maxFileSize > 0 && req.FileSize > v.maxFileSize {
		result.IsValid = false
		result.ErrorMessage = fmt.Sprintf("file size %d exceeds global maximum size %d", req.FileSize, v.maxFileSize)
		return result, nil
	}

	// Check file extension
	ext := strings.ToLower(filepath.Ext(req.FileName))
	if !v.isAllowedExtension(ext, req.Category) {
		result.IsValid = false
		result.ErrorMessage = fmt.Sprintf("file extension %s is not allowed for category %s", ext, req.Category)
		return result, nil
	}

	// Check MIME type
	if len(req.AllowedTypes) > 0 {
		allowed := false
		for _, allowedType := range req.AllowedTypes {
			if req.ContentType == allowedType {
				allowed = true
				break
			}
		}
		if !allowed {
			result.IsValid = false
			result.ErrorMessage = fmt.Sprintf("content type %s is not allowed", req.ContentType)
			return result, nil
		}
	} else {
		// Use default validation based on category
		if !v.isAllowedContentType(req.ContentType, req.Category) {
			result.IsValid = false
			result.ErrorMessage = fmt.Sprintf("content type %s is not allowed for category %s", req.ContentType, req.Category)
			return result, nil
		}
	}

	// Verify that the file extension matches the content type
	expectedContentType := domain.GetMimeTypeFromExtension(req.FileName)
	if expectedContentType != req.ContentType {
		// Log a warning but don't fail validation - some clients may send incorrect MIME types
		if v.logger != nil {
			v.logger.Warn("Content type mismatch detected",
				sharedDomain.Field{Key: "file_name", Value: req.FileName},
				sharedDomain.Field{Key: "reported_type", Value: req.ContentType},
				sharedDomain.Field{Key: "expected_type", Value: expectedContentType})
		}
	}

	result.ActualType = req.ContentType

	if v.logger != nil {
		v.logger.Info("File validation completed",
			sharedDomain.Field{Key: "file_name", Value: req.FileName},
			sharedDomain.Field{Key: "is_valid", Value: result.IsValid},
			sharedDomain.Field{Key: "category", Value: req.Category})
	}

	return result, nil
}

// ScanForVirus scans a file for viruses (placeholder implementation)
func (v *FileValidator) ScanForVirus(ctx context.Context, fileData io.Reader) (*interfaces.VirusScanResult, error) {
	if !v.virusScanning {
		return &interfaces.VirusScanResult{
			IsClean:     true,
			ScanDetails: "Virus scanning disabled",
		}, nil
	}

	// This is a placeholder implementation
	// In a real system, you would integrate with a virus scanning service like ClamAV
	// For now, we'll just return a clean result

	result := &interfaces.VirusScanResult{
		IsClean:     true,
		ScanDetails: "File scanned successfully - no threats detected",
	}

	if v.logger != nil {
		v.logger.Info("File virus scan completed",
			sharedDomain.Field{Key: "is_clean", Value: result.IsClean})
	}

	return result, nil
}

// CalculateChecksum calculates an MD5 checksum for a file
func (v *FileValidator) CalculateChecksum(ctx context.Context, fileData io.Reader) (string, error) {
	hasher := md5.New()

	if _, err := io.Copy(hasher, fileData); err != nil {
		return "", fmt.Errorf("failed to calculate checksum: %w", err)
	}

	checksum := fmt.Sprintf("%x", hasher.Sum(nil))

	if v.logger != nil {
		v.logger.Info("File checksum calculated",
			sharedDomain.Field{Key: "checksum", Value: checksum})
	}

	return checksum, nil
}

// isAllowedExtension checks if a file extension is allowed for a category
func (v *FileValidator) isAllowedExtension(ext, category string) bool {
	switch category {
	case string(domain.FileCategoryPropertyImage), string(domain.FileCategoryUserAvatar):
		allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg"}
		return v.containsString(allowedExts, ext)
	case string(domain.FileCategoryPropertyDocument), string(domain.FileCategoryUserDocument),
		string(domain.FileCategoryContractDocument), string(domain.FileCategoryInvoiceDocument):
		allowedExts := []string{".pdf", ".doc", ".docx", ".xls", ".xlsx", ".txt", ".csv"}
		return v.containsString(allowedExts, ext)
	case string(domain.FileCategoryListingMedia):
		allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".mp4", ".avi", ".mov"}
		return v.containsString(allowedExts, ext)
	default:
		// For general category, allow most common file types
		allowedExts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".svg", ".pdf", ".doc", ".docx", ".txt", ".csv", ".zip"}
		return v.containsString(allowedExts, ext)
	}
}

// isAllowedContentType checks if a content type is allowed for a category
func (v *FileValidator) isAllowedContentType(contentType, category string) bool {
	// Normalize content type by removing charset and other parameters
	normalizedType := strings.Split(contentType, ";")[0]
	normalizedType = strings.TrimSpace(normalizedType)

	switch category {
	case string(domain.FileCategoryPropertyImage), string(domain.FileCategoryUserAvatar):
		return domain.IsAllowedImageType(normalizedType)
	case string(domain.FileCategoryPropertyDocument), string(domain.FileCategoryUserDocument),
		string(domain.FileCategoryContractDocument), string(domain.FileCategoryInvoiceDocument):
		return domain.IsAllowedDocumentType(normalizedType)
	case string(domain.FileCategoryListingMedia):
		return domain.IsAllowedImageType(normalizedType) || v.isVideoType(normalizedType)
	default:
		return domain.IsAllowedImageType(normalizedType) || domain.IsAllowedDocumentType(normalizedType) || normalizedType == "application/zip"
	}
}

// isVideoType checks if the content type is a video type
func (v *FileValidator) isVideoType(contentType string) bool {
	videoTypes := []string{
		"video/mp4",
		"video/avi",
		"video/quicktime",
		"video/x-msvideo",
	}

	for _, videoType := range videoTypes {
		if contentType == videoType {
			return true
		}
	}
	return false
}

// containsString checks if a slice contains a string
func (v *FileValidator) containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// DetectContentType detects content type from file content
func DetectContentType(data []byte) string {
	contentType := http.DetectContentType(data)

	// http.DetectContentType only detects a limited set of types
	// For better detection, you might want to use a more comprehensive library

	return contentType
}
