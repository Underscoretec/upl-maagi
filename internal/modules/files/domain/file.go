package domain

import (
	"mime"
	"path/filepath"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// File represents a managed file in the system
type File struct {
	domain.AggregateRoot

	// Basic File Information
	OriginalName string `json:"original_name"`
	FileName     string `json:"file_name"`
	FileSize     int64  `json:"file_size"`
	MimeType     string `json:"mime_type"`
	ContentType  string `json:"content_type"`

	// Storage Information
	StorageProvider StorageProvider `json:"storage_provider"`
	StoragePath     string          `json:"storage_path"`
	StorageURL      string          `json:"storage_url"`

	// S3-specific metadata
	BucketName string `json:"bucket_name,omitempty"`
	ObjectKey  string `json:"object_key,omitempty"`
	ETag       string `json:"etag,omitempty"`
	VersionID  string `json:"version_id,omitempty"`
	Region     string `json:"region,omitempty"`

	// File Metadata
	FileType     FileType     `json:"file_type"`
	FileCategory FileCategory `json:"file_category"`
	FileStatus   FileStatus   `json:"file_status"`

	// Image-specific metadata
	Width        *int    `json:"width,omitempty"`
	Height       *int    `json:"height,omitempty"`
	ThumbnailURL *string `json:"thumbnail_url,omitempty"`

	// Security and Access
	IsPublic  bool   `json:"is_public"`
	AccessKey string `json:"access_key,omitempty"`

	// Ownership and Context
	UploadedBy domain.ID  `json:"uploaded_by"`
	TenantID   domain.ID  `json:"tenant_id"`
	EntityType *string    `json:"entity_type,omitempty"` // property, user, etc.
	EntityID   *domain.ID `json:"entity_id,omitempty"`

	// Timestamps
	UploadedAt     time.Time  `json:"uploaded_at"`
	LastAccessedAt *time.Time `json:"last_accessed_at,omitempty"`
	ExpiresAt      *time.Time `json:"expires_at,omitempty"`

	// File Validation
	IsScanned  bool    `json:"is_scanned"`
	ScanResult *string `json:"scan_result,omitempty"`
	Checksum   string  `json:"checksum"`

	// Encryption metadata (for sensitive documents)
	IsEncrypted bool `json:"is_encrypted"`
	// InDocumentsHub: shown in the Documents Hub (generated document PDFs,
	// ZIP-imported documents, disbursement attachments). Set by the producer.
	InDocumentsHub       bool    `json:"in_documents_hub"`
	EncryptionIV         *string `json:"encryption_iv,omitempty"`          // Base64-encoded initialization vector
	EncryptionKeyVersion *int    `json:"encryption_key_version,omitempty"` // Key version used for encryption
	EncryptionAlgorithm  *string `json:"encryption_algorithm,omitempty"`   // e.g., "AES-256-CTR"
	OriginalFileSize     *int64  `json:"original_file_size,omitempty"`     // Size before encryption

	// Extensible metadata (e.g., entity context for document hub display)
	Metadata domain.JSONMap `json:"metadata,omitempty"`

	// Security Classification (for explicit user control)
	SecurityClassification SecurityClassification `json:"security_classification,omitempty"`
	ClassificationReason   *string                `json:"classification_reason,omitempty"`
	ClassificationSetBy    *domain.ID             `json:"classification_set_by,omitempty"`
	ClassificationSetAt    *time.Time             `json:"classification_set_at,omitempty"`
}

// FileType represents the type of file
type FileType string

const (
	FileTypeImage    FileType = "image"
	FileTypeDocument FileType = "document"
	FileTypeVideo    FileType = "video"
	FileTypeAudio    FileType = "audio"
	FileTypeOther    FileType = "other"
)

// FileCategory represents the business category of the file
type FileCategory string

const (
	FileCategoryPropertyImage      FileCategory = "property_image"
	FileCategoryPropertyDocument   FileCategory = "property_document"
	FileCategoryUserAvatar         FileCategory = "user_avatar"
	FileCategoryUserDocument       FileCategory = "user_document"
	FileCategoryContractDocument   FileCategory = "contract_document"
	FileCategoryFinancialDocument  FileCategory = "financial_document"
	FileCategoryMaintenancePhoto   FileCategory = "maintenance_photo"
	FileCategoryLegalDocument      FileCategory = "legal_document"
	FileCategoryTenantDocument     FileCategory = "tenant_document"
	FileCategoryOwnerDocument      FileCategory = "owner_document"
	FileCategoryPropertyInspection FileCategory = "property_inspection"
	FileCategoryLeaseDocument      FileCategory = "lease_document"
	FileCategoryMarketingMaterial  FileCategory = "marketing_material"
	FileCategoryOther              FileCategory = "other"

	// Backward compatibility aliases (map to existing database values)
	FileCategoryInvoiceDocument FileCategory = "financial_document" // Maps to financial_document
	FileCategoryListingMedia    FileCategory = "marketing_material" // Maps to marketing_material
)

// FileStatus represents the current status of a file
type FileStatus string

const (
	FileStatusActive     FileStatus = "active"
	FileStatusDeleted    FileStatus = "deleted"
	FileStatusProcessing FileStatus = "processing"
	FileStatusArchived   FileStatus = "archived"
)

// StorageProvider represents the storage backend
type StorageProvider string

const (
	StorageProviderS3    StorageProvider = "s3"
	StorageProviderLocal StorageProvider = "local"
)

// SecurityClassification represents the security level of a file
type SecurityClassification string

const (
	// SecurityClassificationAuto uses category-based auto-classification
	SecurityClassificationAuto SecurityClassification = "auto"
	// SecurityClassificationStandard for non-sensitive files
	SecurityClassificationStandard SecurityClassification = "standard"
	// SecurityClassificationSensitive for files containing PII or business-sensitive data
	SecurityClassificationSensitive SecurityClassification = "sensitive"
	// SecurityClassificationHighlySensitive for files containing critical data (passports, national IDs)
	SecurityClassificationHighlySensitive SecurityClassification = "highly_sensitive"
)

// NewFile creates a new file entity
func NewFile(originalName, fileName string, fileSize int64, mimeType string,
	uploadedBy, tenantID domain.ID, storageProvider StorageProvider) (*File, error) {

	if originalName == "" {
		return nil, domain.NewValidationError("original_name", "original file name is required")
	}

	if fileName == "" {
		return nil, domain.NewValidationError("file_name", "file name is required")
	}

	if fileSize <= 0 {
		return nil, domain.NewValidationError("file_size", "file size must be greater than 0")
	}

	if mimeType == "" {
		return nil, domain.NewValidationError("mime_type", "MIME type is required")
	}

	if uploadedBy.IsEmpty() {
		return nil, domain.NewValidationError("uploaded_by", "uploader ID is required")
	}

	if tenantID.IsEmpty() {
		return nil, domain.NewValidationError("tenant_id", "tenant ID is required")
	}

	// Determine file type based on MIME type
	fileType := determineFileType(mimeType)

	file := &File{
		AggregateRoot:   domain.NewAggregateRoot(domain.NewID(), tenantID, uploadedBy),
		OriginalName:    originalName,
		FileName:        fileName,
		FileSize:        fileSize,
		MimeType:        mimeType,
		ContentType:     mimeType,
		StorageProvider: storageProvider,
		FileType:        fileType,
		FileCategory:    FileCategoryOther,
		FileStatus:      FileStatusProcessing,
		IsPublic:        false,
		UploadedBy:      uploadedBy,
		TenantID:        tenantID,
		IsScanned:       false,
	}

	return file, nil
}

// UpdateStorageInfo updates the storage information after successful upload
func (f *File) UpdateStorageInfo(storagePath, storageURL string) error {
	if storagePath == "" {
		return domain.NewValidationError("storage_path", "storage path is required")
	}

	if storageURL == "" {
		return domain.NewValidationError("storage_url", "storage URL is required")
	}

	f.StoragePath = storagePath
	f.StorageURL = storageURL
	f.FileStatus = FileStatusActive
	f.IncrementVersion()

	return nil
}

// UpdateS3Info updates S3-specific metadata after successful upload
func (f *File) UpdateS3Info(bucketName, objectKey, etag, versionID, region string) error {
	if bucketName == "" {
		return domain.NewValidationError("bucket_name", "bucket name is required")
	}

	if objectKey == "" {
		return domain.NewValidationError("object_key", "object key is required")
	}

	f.BucketName = bucketName
	f.ObjectKey = objectKey
	f.ETag = etag
	f.VersionID = versionID
	f.Region = region
	f.IncrementVersion()

	return nil
}

// UpdateImageDimensions updates the image dimensions and thumbnail URL
func (f *File) UpdateImageDimensions(width, height int, thumbnailURL string) error {
	if f.FileType != FileTypeImage {
		return domain.NewDomainError("invalid_file_type", "file is not an image")
	}

	f.Width = &width
	f.Height = &height
	if thumbnailURL != "" {
		f.ThumbnailURL = &thumbnailURL
	}
	f.IncrementVersion()

	return nil
}

// SetCategory sets the file category and entity association
func (f *File) SetCategory(category FileCategory, entityType string, entityID domain.ID) error {
	f.FileCategory = category
	if entityType != "" {
		f.EntityType = &entityType
	}
	if !entityID.IsEmpty() {
		f.EntityID = &entityID
	}
	f.IncrementVersion()

	return nil
}

// MarkAsPublic marks the file as publicly accessible
func (f *File) MarkAsPublic() error {
	f.IsPublic = true
	f.IncrementVersion()
	return nil
}

// MarkAsPrivate marks the file as private with optional access key
func (f *File) MarkAsPrivate(accessKey string) error {
	f.IsPublic = false
	f.AccessKey = accessKey
	f.IncrementVersion()
	return nil
}

// UpdateScanResult updates the virus scan result
func (f *File) UpdateScanResult(scanResult string) error {
	f.IsScanned = true
	f.ScanResult = &scanResult
	f.IncrementVersion()

	// If scan found threats, mark the file as deleted
	// Check for actual threat indicators, not just the words "threat" or "virus"
	scanLower := strings.ToLower(scanResult)
	if strings.Contains(scanLower, "threat detected:") ||
		strings.Contains(scanLower, "clean=false") {
		f.FileStatus = FileStatusDeleted
	}

	return nil
}

// SetChecksum sets the file checksum
func (f *File) SetChecksum(checksum string) error {
	if checksum == "" {
		return domain.NewValidationError("checksum", "checksum cannot be empty")
	}

	f.Checksum = checksum
	f.IncrementVersion()
	return nil
}

// MarkAsDeleted marks the file as deleted
func (f *File) MarkAsDeleted() error {
	f.FileStatus = FileStatusDeleted
	f.IncrementVersion()
	return nil
}

// UpdateLastAccessed updates the last accessed timestamp
func (f *File) UpdateLastAccessed() error {
	now := time.Now()
	f.LastAccessedAt = &now
	return nil
}

// IsImage returns true if the file is an image
func (f *File) IsImage() bool {
	return f.FileType == FileTypeImage
}

// IsDocument returns true if the file is a document
func (f *File) IsDocument() bool {
	return f.FileType == FileTypeDocument
}

// IsActive returns true if the file is active
func (f *File) IsActive() bool {
	return f.FileStatus == FileStatusActive
}

// IsDeleted returns true if the file is deleted
func (f *File) IsDeleted() bool {
	return f.FileStatus == FileStatusDeleted
}

// GetExtension returns the file extension
func (f *File) GetExtension() string {
	return filepath.Ext(f.OriginalName)
}

// GetDisplayName returns a display-friendly name
func (f *File) GetDisplayName() string {
	if f.OriginalName != "" {
		return f.OriginalName
	}
	return f.FileName
}

// TableName returns the table name for GORM
func (File) TableName() string {
	return "storage.files"
}

// determineFileType determines the file type based on MIME type
func determineFileType(mimeType string) FileType {
	switch {
	case strings.HasPrefix(mimeType, "image/"):
		return FileTypeImage
	case strings.HasPrefix(mimeType, "video/"):
		return FileTypeVideo
	case strings.HasPrefix(mimeType, "audio/"):
		return FileTypeAudio
	case strings.Contains(mimeType, "pdf") ||
		strings.Contains(mimeType, "document") ||
		strings.Contains(mimeType, "text") ||
		strings.Contains(mimeType, "application/"):
		return FileTypeDocument
	default:
		return FileTypeOther
	}
}

// IsAllowedImageType checks if the MIME type is an allowed image type
func IsAllowedImageType(mimeType string) bool {
	allowedTypes := []string{
		"image/jpeg",
		"image/jpg",
		"image/png",
		"image/gif",
		"image/webp",
		"image/svg+xml",
	}

	for _, allowed := range allowedTypes {
		if mimeType == allowed {
			return true
		}
	}
	return false
}

// IsAllowedDocumentType checks if the MIME type is an allowed document type
func IsAllowedDocumentType(mimeType string) bool {
	allowedTypes := []string{
		"application/pdf",
		"application/msword",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		"application/vnd.ms-excel",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		"text/plain",
		"text/csv",
	}

	for _, allowed := range allowedTypes {
		if mimeType == allowed {
			return true
		}
	}
	return false
}

// GetMimeTypeFromExtension gets MIME type from file extension
func GetMimeTypeFromExtension(filename string) string {
	ext := filepath.Ext(filename)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		return "application/octet-stream"
	}
	return mimeType
}

// SetEncryptionMetadata sets the encryption metadata after encrypting the file
func (f *File) SetEncryptionMetadata(iv string, keyVersion int, algorithm string, originalSize int64) error {
	if iv == "" {
		return domain.NewValidationError("encryption_iv", "initialization vector is required")
	}

	if keyVersion <= 0 {
		return domain.NewValidationError("encryption_key_version", "key version must be positive")
	}

	if algorithm == "" {
		return domain.NewValidationError("encryption_algorithm", "encryption algorithm is required")
	}

	f.IsEncrypted = true
	f.EncryptionIV = &iv
	f.EncryptionKeyVersion = &keyVersion
	f.EncryptionAlgorithm = &algorithm
	f.OriginalFileSize = &originalSize
	f.IncrementVersion()

	return nil
}

// ClearEncryptionMetadata clears encryption metadata (e.g., after decryption for migration)
func (f *File) ClearEncryptionMetadata() {
	f.IsEncrypted = false
	f.EncryptionIV = nil
	f.EncryptionKeyVersion = nil
	f.EncryptionAlgorithm = nil
	f.OriginalFileSize = nil
	f.IncrementVersion()
}

// GetEncryptionMetadata returns the encryption metadata for decryption
func (f *File) GetEncryptionMetadata() (iv string, keyVersion int, algorithm string, originalSize int64, ok bool) {
	if !f.IsEncrypted || f.EncryptionIV == nil || f.EncryptionKeyVersion == nil {
		return "", 0, "", 0, false
	}

	iv = *f.EncryptionIV
	keyVersion = *f.EncryptionKeyVersion

	algorithm = "AES-256-CTR" // default
	if f.EncryptionAlgorithm != nil {
		algorithm = *f.EncryptionAlgorithm
	}

	originalSize = f.FileSize // default to current size
	if f.OriginalFileSize != nil {
		originalSize = *f.OriginalFileSize
	}

	return iv, keyVersion, algorithm, originalSize, true
}

// RequiresEncryption returns true if the file category requires encryption
func (f *File) RequiresEncryption() bool {
	sensitiveCategories := map[FileCategory]bool{
		FileCategoryOwnerDocument:     true,
		FileCategoryTenantDocument:    true,
		FileCategoryFinancialDocument: true,
		FileCategoryContractDocument:  true,
		FileCategoryLegalDocument:     true,
		FileCategoryUserDocument:      true,
		FileCategoryLeaseDocument:     true,
	}
	return sensitiveCategories[f.FileCategory]
}

// NeedsEncryption returns true if the file requires encryption but is not yet encrypted
func (f *File) NeedsEncryption() bool {
	return f.RequiresEncryption() && !f.IsEncrypted
}

// SetSecurityClassification sets an explicit security classification for the file
// This overrides the automatic category-based classification
func (f *File) SetSecurityClassification(classification SecurityClassification, reason string, setBy domain.ID) error {
	// Validate classification value
	validClassifications := map[SecurityClassification]bool{
		SecurityClassificationAuto:            true,
		SecurityClassificationStandard:        true,
		SecurityClassificationSensitive:       true,
		SecurityClassificationHighlySensitive: true,
	}

	if !validClassifications[classification] {
		return domain.NewValidationError("security_classification", "invalid security classification value")
	}

	f.SecurityClassification = classification

	if classification != SecurityClassificationAuto {
		now := time.Now()
		f.ClassificationReason = &reason
		f.ClassificationSetBy = &setBy
		f.ClassificationSetAt = &now
	} else {
		// Clear manual classification data when resetting to auto
		f.ClassificationReason = nil
		f.ClassificationSetBy = nil
		f.ClassificationSetAt = nil
	}

	f.IncrementVersion()
	return nil
}

// GetEffectiveSecurityClassification returns the effective security classification
// If the classification is 'auto', it derives it from the file category
func (f *File) GetEffectiveSecurityClassification() SecurityClassification {
	if f.SecurityClassification != "" && f.SecurityClassification != SecurityClassificationAuto {
		return f.SecurityClassification
	}

	// Auto-derive from category
	return f.deriveClassificationFromCategory()
}

// deriveClassificationFromCategory derives security classification from file category
func (f *File) deriveClassificationFromCategory() SecurityClassification {
	// Highly sensitive categories (identity documents)
	highlySensitiveCategories := map[FileCategory]bool{
		FileCategoryOwnerDocument:  true,
		FileCategoryTenantDocument: true,
		FileCategoryUserDocument:   true,
	}

	// Sensitive categories (financial/legal)
	sensitiveCategories := map[FileCategory]bool{
		FileCategoryFinancialDocument: true,
		FileCategoryContractDocument:  true,
		FileCategoryLegalDocument:     true,
		FileCategoryLeaseDocument:     true,
	}

	if highlySensitiveCategories[f.FileCategory] {
		return SecurityClassificationHighlySensitive
	}

	if sensitiveCategories[f.FileCategory] {
		return SecurityClassificationSensitive
	}

	return SecurityClassificationStandard
}

// RequiresEncryptionByClassification returns true if the effective classification requires encryption
func (f *File) RequiresEncryptionByClassification() bool {
	effectiveClass := f.GetEffectiveSecurityClassification()
	return effectiveClass == SecurityClassificationSensitive || effectiveClass == SecurityClassificationHighlySensitive
}

// IsManuallyClassified returns true if the file has a manual classification override
func (f *File) IsManuallyClassified() bool {
	return f.SecurityClassification != "" && f.SecurityClassification != SecurityClassificationAuto
}

// ResetToAutoClassification resets the security classification to auto (category-based)
func (f *File) ResetToAutoClassification() {
	f.SecurityClassification = SecurityClassificationAuto
	f.ClassificationReason = nil
	f.ClassificationSetBy = nil
	f.ClassificationSetAt = nil
	f.IncrementVersion()
}

// EncryptionFormatSelfDescribing marks a file stored as a self-describing
// encrypted blob (the import encryption: a 'MAAGIENC1' header carries the
// key version and IV), as opposed to the IV/key columns of the file row.
const EncryptionFormatSelfDescribing = "maagienc1"

// MarkSelfDescribingEncryption records that the stored blob is encrypted in
// the self-describing format; reading it needs the matching decryptor.
func (f *File) MarkSelfDescribingEncryption() {
	format := EncryptionFormatSelfDescribing
	f.IsEncrypted = true
	f.EncryptionAlgorithm = &format
}

// HasSelfDescribingEncryption reports whether the stored blob is encrypted in
// the self-describing format.
func (f *File) HasSelfDescribingEncryption() bool {
	return f.IsEncrypted && f.EncryptionAlgorithm != nil && *f.EncryptionAlgorithm == EncryptionFormatSelfDescribing
}
