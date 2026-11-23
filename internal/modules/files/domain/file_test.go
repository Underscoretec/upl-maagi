package domain

import (
	"testing"
	"time"

	"maagi/internal/shared/domain"
)

func TestNewFile(t *testing.T) {
	uploaderID := domain.NewID()
	tenantID := domain.NewID()

	tests := []struct {
		name            string
		originalName    string
		fileName        string
		fileSize        int64
		mimeType        string
		uploadedBy      domain.ID
		tenantID        domain.ID
		storageProvider StorageProvider
		wantErr         bool
		errField        string
	}{
		{
			name:            "Valid file creation",
			originalName:    "test.jpg",
			fileName:        "unique-test.jpg",
			fileSize:        1024,
			mimeType:        "image/jpeg",
			uploadedBy:      uploaderID,
			tenantID:        tenantID,
			storageProvider: StorageProviderMinIO,
			wantErr:         false,
		},
		{
			name:            "Empty original name",
			originalName:    "",
			fileName:        "unique-test.jpg",
			fileSize:        1024,
			mimeType:        "image/jpeg",
			uploadedBy:      uploaderID,
			tenantID:        tenantID,
			storageProvider: StorageProviderMinIO,
			wantErr:         true,
			errField:        "original_name",
		},
		{
			name:            "Empty file name",
			originalName:    "test.jpg",
			fileName:        "",
			fileSize:        1024,
			mimeType:        "image/jpeg",
			uploadedBy:      uploaderID,
			tenantID:        tenantID,
			storageProvider: StorageProviderMinIO,
			wantErr:         true,
			errField:        "file_name",
		},
		{
			name:            "Zero file size",
			originalName:    "test.jpg",
			fileName:        "unique-test.jpg",
			fileSize:        0,
			mimeType:        "image/jpeg",
			uploadedBy:      uploaderID,
			tenantID:        tenantID,
			storageProvider: StorageProviderMinIO,
			wantErr:         true,
			errField:        "file_size",
		},
		{
			name:            "Empty MIME type",
			originalName:    "test.jpg",
			fileName:        "unique-test.jpg",
			fileSize:        1024,
			mimeType:        "",
			uploadedBy:      uploaderID,
			tenantID:        tenantID,
			storageProvider: StorageProviderMinIO,
			wantErr:         true,
			errField:        "mime_type",
		},
		{
			name:            "Empty uploader ID",
			originalName:    "test.jpg",
			fileName:        "unique-test.jpg",
			fileSize:        1024,
			mimeType:        "image/jpeg",
			uploadedBy:      domain.ID{},
			tenantID:        tenantID,
			storageProvider: StorageProviderMinIO,
			wantErr:         true,
			errField:        "uploaded_by",
		},
		{
			name:            "Empty tenant ID",
			originalName:    "test.jpg",
			fileName:        "unique-test.jpg",
			fileSize:        1024,
			mimeType:        "image/jpeg",
			uploadedBy:      uploaderID,
			tenantID:        domain.ID{},
			storageProvider: StorageProviderMinIO,
			wantErr:         true,
			errField:        "tenant_id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := NewFile(
				tt.originalName,
				tt.fileName,
				tt.fileSize,
				tt.mimeType,
				tt.uploadedBy,
				tt.tenantID,
				tt.storageProvider,
			)

			if tt.wantErr {
				if err == nil {
					t.Errorf("NewFile() expected error but got none")
					return
				}

				if validationErr, ok := err.(*domain.ValidationError); ok {
					if validationErr.Field != tt.errField {
						t.Errorf("NewFile() error field = %v, want %v", validationErr.Field, tt.errField)
					}
				} else {
					t.Errorf("NewFile() expected ValidationError, got %T", err)
				}
				return
			}

			if err != nil {
				t.Errorf("NewFile() unexpected error = %v", err)
				return
			}

			if file.OriginalName != tt.originalName {
				t.Errorf("File.OriginalName = %v, want %v", file.OriginalName, tt.originalName)
			}
			if file.FileName != tt.fileName {
				t.Errorf("File.FileName = %v, want %v", file.FileName, tt.fileName)
			}
			if file.FileSize != tt.fileSize {
				t.Errorf("File.FileSize = %v, want %v", file.FileSize, tt.fileSize)
			}
			if file.MimeType != tt.mimeType {
				t.Errorf("File.MimeType = %v, want %v", file.MimeType, tt.mimeType)
			}
			if file.UploadedBy != tt.uploadedBy {
				t.Errorf("File.UploadedBy = %v, want %v", file.UploadedBy, tt.uploadedBy)
			}
			if file.TenantID != tt.tenantID {
				t.Errorf("File.TenantID = %v, want %v", file.TenantID, tt.tenantID)
			}
			if file.StorageProvider != tt.storageProvider {
				t.Errorf("File.StorageProvider = %v, want %v", file.StorageProvider, tt.storageProvider)
			}
			if file.FileStatus != FileStatusProcessing {
				t.Errorf("File.FileStatus = %v, want %v", file.FileStatus, FileStatusProcessing)
			}
			if file.FileCategory != FileCategoryOther {
				t.Errorf("File.FileCategory = %v, want %v", file.FileCategory, FileCategoryOther)
			}
		})
	}
}

func TestFile_UpdateStorageInfo(t *testing.T) {
	file := createTestFile(t)

	tests := []struct {
		name        string
		storagePath string
		storageURL  string
		wantErr     bool
		errField    string
	}{
		{
			name:        "Valid storage info",
			storagePath: "bucket/path/to/file.jpg",
			storageURL:  "https://storage.example.com/bucket/path/to/file.jpg",
			wantErr:     false,
		},
		{
			name:        "Empty storage path",
			storagePath: "",
			storageURL:  "https://storage.example.com/bucket/path/to/file.jpg",
			wantErr:     true,
			errField:    "storage_path",
		},
		{
			name:        "Empty storage URL",
			storagePath: "bucket/path/to/file.jpg",
			storageURL:  "",
			wantErr:     true,
			errField:    "storage_url",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset file status
			file.FileStatus = FileStatusProcessing

			err := file.UpdateStorageInfo(tt.storagePath, tt.storageURL)

			if tt.wantErr {
				if err == nil {
					t.Errorf("UpdateStorageInfo() expected error but got none")
					return
				}

				if validationErr, ok := err.(*domain.ValidationError); ok {
					if validationErr.Field != tt.errField {
						t.Errorf("UpdateStorageInfo() error field = %v, want %v", validationErr.Field, tt.errField)
					}
				} else {
					t.Errorf("UpdateStorageInfo() expected ValidationError, got %T", err)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateStorageInfo() unexpected error = %v", err)
				return
			}

			if file.StoragePath != tt.storagePath {
				t.Errorf("File.StoragePath = %v, want %v", file.StoragePath, tt.storagePath)
			}
			if file.StorageURL != tt.storageURL {
				t.Errorf("File.StorageURL = %v, want %v", file.StorageURL, tt.storageURL)
			}
			if file.FileStatus != FileStatusActive {
				t.Errorf("File.FileStatus = %v, want %v", file.FileStatus, FileStatusActive)
			}
		})
	}
}

func TestFile_UpdateImageDimensions(t *testing.T) {
	file := createTestFile(t)

	// Make it an image file
	file.FileType = FileTypeImage
	file.MimeType = "image/jpeg"

	err := file.UpdateImageDimensions(1920, 1080, "https://storage.example.com/thumb.jpg")
	if err != nil {
		t.Errorf("UpdateImageDimensions() unexpected error = %v", err)
		return
	}

	if file.Width == nil || *file.Width != 1920 {
		t.Errorf("File.Width = %v, want %v", file.Width, 1920)
	}
	if file.Height == nil || *file.Height != 1080 {
		t.Errorf("File.Height = %v, want %v", file.Height, 1080)
	}
	if file.ThumbnailURL == nil || *file.ThumbnailURL != "https://storage.example.com/thumb.jpg" {
		t.Errorf("File.ThumbnailURL = %v, want %v", file.ThumbnailURL, "https://storage.example.com/thumb.jpg")
	}

	// Test with non-image file
	nonImageFile := createTestFile(t)
	nonImageFile.FileType = FileTypeDocument

	err = nonImageFile.UpdateImageDimensions(1920, 1080, "")
	if err == nil {
		t.Errorf("UpdateImageDimensions() expected error for non-image file")
	}
}

func TestFile_SetCategory(t *testing.T) {
	file := createTestFile(t)
	entityID := domain.NewID()

	err := file.SetCategory(FileCategoryPropertyImage, "property", entityID)
	if err != nil {
		t.Errorf("SetCategory() unexpected error = %v", err)
		return
	}

	if file.FileCategory != FileCategoryPropertyImage {
		t.Errorf("File.FileCategory = %v, want %v", file.FileCategory, FileCategoryPropertyImage)
	}
	if file.EntityType == nil || *file.EntityType != "property" {
		t.Errorf("File.EntityType = %v, want %v", file.EntityType, "property")
	}
	if file.EntityID == nil || *file.EntityID != entityID {
		t.Errorf("File.EntityID = %v, want %v", file.EntityID, entityID)
	}
}

func TestFile_MarkAsPublic(t *testing.T) {
	file := createTestFile(t)

	if file.IsPublic {
		t.Errorf("File.IsPublic should start as false")
	}

	err := file.MarkAsPublic()
	if err != nil {
		t.Errorf("MarkAsPublic() unexpected error = %v", err)
		return
	}

	if !file.IsPublic {
		t.Errorf("File.IsPublic = %v, want %v", file.IsPublic, true)
	}
}

func TestFile_MarkAsDeleted(t *testing.T) {
	file := createTestFile(t)

	err := file.MarkAsDeleted()
	if err != nil {
		t.Errorf("MarkAsDeleted() unexpected error = %v", err)
		return
	}

	if file.FileStatus != FileStatusDeleted {
		t.Errorf("File.FileStatus = %v, want %v", file.FileStatus, FileStatusDeleted)
	}
}

func TestFile_UpdateLastAccessed(t *testing.T) {
	file := createTestFile(t)

	before := time.Now()
	err := file.UpdateLastAccessed()
	after := time.Now()

	if err != nil {
		t.Errorf("UpdateLastAccessed() unexpected error = %v", err)
		return
	}

	if file.LastAccessedAt == nil {
		t.Errorf("File.LastAccessedAt should not be nil")
		return
	}

	if file.LastAccessedAt.Before(before) || file.LastAccessedAt.After(after) {
		t.Errorf("File.LastAccessedAt = %v, want between %v and %v",
			file.LastAccessedAt, before, after)
	}
}

func TestFile_IsImage(t *testing.T) {
	file := createTestFile(t)

	// Test non-image file
	file.FileType = FileTypeDocument
	if file.IsImage() {
		t.Errorf("IsImage() = true for document file")
	}

	// Test image file
	file.FileType = FileTypeImage
	if !file.IsImage() {
		t.Errorf("IsImage() = false for image file")
	}
}

func TestFile_GetExtension(t *testing.T) {
	tests := []struct {
		name         string
		originalName string
		want         string
	}{
		{"JPEG file", "test.jpg", ".jpg"},
		{"PNG file", "image.png", ".png"},
		{"No extension", "readme", ""},
		{"Multiple dots", "file.tar.gz", ".gz"},
		{"Dot at start", ".gitignore", ".gitignore"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := createTestFile(t)
			file.OriginalName = tt.originalName

			got := file.GetExtension()
			if got != tt.want {
				t.Errorf("GetExtension() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetermineFileType(t *testing.T) {
	tests := []struct {
		name     string
		mimeType string
		want     FileType
	}{
		{"Image JPEG", "image/jpeg", FileTypeImage},
		{"Image PNG", "image/png", FileTypeImage},
		{"Video MP4", "video/mp4", FileTypeVideo},
		{"Audio MP3", "audio/mp3", FileTypeAudio},
		{"PDF", "application/pdf", FileTypeDocument},
		{"Word Doc", "application/msword", FileTypeDocument},
		{"Plain text", "text/plain", FileTypeDocument},
		{"Unknown", "application/unknown", FileTypeDocument},
		{"Empty", "", FileTypeOther},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := determineFileType(tt.mimeType)
			if got != tt.want {
				t.Errorf("determineFileType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsAllowedImageType(t *testing.T) {
	tests := []struct {
		name     string
		mimeType string
		want     bool
	}{
		{"JPEG", "image/jpeg", true},
		{"JPG", "image/jpg", true},
		{"PNG", "image/png", true},
		{"GIF", "image/gif", true},
		{"WebP", "image/webp", true},
		{"SVG", "image/svg+xml", true},
		{"TIFF", "image/tiff", false},
		{"BMP", "image/bmp", false},
		{"PDF", "application/pdf", false},
		{"Empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAllowedImageType(tt.mimeType)
			if got != tt.want {
				t.Errorf("IsAllowedImageType() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsAllowedDocumentType(t *testing.T) {
	tests := []struct {
		name     string
		mimeType string
		want     bool
	}{
		{"PDF", "application/pdf", true},
		{"Word Doc", "application/msword", true},
		{"Word DocX", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", true},
		{"Excel", "application/vnd.ms-excel", true},
		{"Excel XLSX", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", true},
		{"Plain Text", "text/plain", true},
		{"CSV", "text/csv", true},
		{"Image", "image/jpeg", false},
		{"Video", "video/mp4", false},
		{"Empty", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAllowedDocumentType(tt.mimeType)
			if got != tt.want {
				t.Errorf("IsAllowedDocumentType() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper function to create a test file
func createTestFile(t *testing.T) *File {
	file, err := NewFile(
		"test.jpg",
		"unique-test.jpg",
		1024,
		"image/jpeg",
		domain.NewID(),
		domain.NewID(),
		StorageProviderMinIO,
	)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	return file
}
