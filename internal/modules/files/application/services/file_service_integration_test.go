package services

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	fileDomain "maagi/internal/modules/files/domain"
	"maagi/internal/modules/files/infrastructure/storage"
	"maagi/internal/shared/domain"
)

type FileServiceIntegrationTestSuite struct {
	suite.Suite
	service    *FileService
	tempDir    string
	tenantID   domain.ID
	uploaderID domain.ID
	propertyID domain.ID
	logger     domain.Logger
}

func (suite *FileServiceIntegrationTestSuite) SetupSuite() {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "fileservice-test-")
	require.NoError(suite.T(), err)
	suite.tempDir = tempDir

	// Generate test IDs
	suite.tenantID = domain.NewID()
	suite.uploaderID = domain.NewID()
	suite.propertyID = domain.NewID()

	// Mock logger
	suite.logger = &mockLogger{}

	// Initialize mock repository
	fileRepo := NewMockFileRepository()

	// Initialize local storage
	storageConfig := storage.LocalStorageConfig{
		BasePath: suite.tempDir,
		BaseURL:  "http://localhost:8080/files",
	}

	localStorage, err := storage.NewLocalStorage(storageConfig, suite.logger)
	require.NoError(suite.T(), err)

	// Initialize image processor
	imageProcessor := storage.NewImageProcessor(suite.logger)

	// Initialize file validator
	validator := storage.NewFileValidator(storage.FileValidatorConfig{
		MaxFileSize:   10 * 1024 * 1024, // 10MB
		VirusScanning: false,
	}, suite.logger)

	// Initialize file service
	config := FileServiceConfig{
		DefaultBucket: "test-bucket",
		MaxFileSize:   10 * 1024 * 1024, // 10MB
	}

	suite.service = NewFileService(
		fileRepo,
		localStorage,
		imageProcessor,
		validator,
		config,
		suite.logger,
	)
}

func (suite *FileServiceIntegrationTestSuite) TearDownSuite() {
	if suite.tempDir != "" {
		os.RemoveAll(suite.tempDir)
	}
}

func (suite *FileServiceIntegrationTestSuite) TestUploadTextFile() {
	ctx := context.Background()
	testContent := "This is a test file content for integration testing"

	req := UploadFileRequest{
		FileName:     "test.txt",
		Content:      strings.NewReader(testContent),
		ContentType:  "text/plain",
		FileSize:     int64(len(testContent)),
		Category:     fileDomain.FileCategoryOther,
		EntityType:   "property",
		EntityID:     &suite.propertyID,
		UploadedBy:   suite.uploaderID,
		TenantID:     suite.tenantID,
		IsPublic:     false,
		ProcessImage: false,
	}

	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.File)
	assert.Empty(suite.T(), result.ThumbnailURL) // No thumbnail for text files

	// Verify file properties
	file := result.File
	assert.Equal(suite.T(), req.FileName, file.OriginalName)
	assert.NotEmpty(suite.T(), file.FileName)
	assert.Equal(suite.T(), req.FileSize, file.FileSize)
	assert.Equal(suite.T(), req.ContentType, file.MimeType)
	assert.Equal(suite.T(), req.Category, file.FileCategory)
	assert.Equal(suite.T(), req.UploadedBy, file.UploadedBy)
	assert.Equal(suite.T(), req.TenantID, file.TenantID)
	assert.Equal(suite.T(), fileDomain.FileTypeDocument, file.FileType)
	assert.Equal(suite.T(), fileDomain.FileStatusActive, file.FileStatus)
	assert.False(suite.T(), file.IsPublic)
	assert.NotEmpty(suite.T(), file.StorageURL)
	assert.NotEmpty(suite.T(), file.StoragePath)
}

func (suite *FileServiceIntegrationTestSuite) TestUploadImageFile() {
	ctx := context.Background()

	// Create a simple 1x1 PNG image (minimal valid PNG)
	pngData := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, // PNG signature
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52, // IHDR chunk
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, // 1x1 dimensions
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4, // 8-bit RGBA
		0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41, // IDAT chunk
		0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00, // compressed data
		0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00, // compressed data
		0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE, // IEND chunk
		0x42, 0x60, 0x82,
	}

	req := UploadFileRequest{
		FileName:     "test-image.png",
		Content:      strings.NewReader(string(pngData)),
		ContentType:  "image/png",
		FileSize:     int64(len(pngData)),
		Category:     fileDomain.FileCategoryPropertyImage,
		EntityType:   "property",
		EntityID:     &suite.propertyID,
		UploadedBy:   suite.uploaderID,
		TenantID:     suite.tenantID,
		IsPublic:     true,
		ProcessImage: true,
	}

	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.NotNil(suite.T(), result.File)

	// Verify file properties
	file := result.File
	assert.Equal(suite.T(), req.FileName, file.OriginalName)
	assert.Equal(suite.T(), req.FileSize, file.FileSize)
	assert.Equal(suite.T(), req.ContentType, file.MimeType)
	assert.Equal(suite.T(), fileDomain.FileCategoryPropertyImage, file.FileCategory)
	assert.Equal(suite.T(), fileDomain.FileTypeImage, file.FileType)
	assert.True(suite.T(), file.IsPublic)

	// Image should have dimensions set
	assert.NotNil(suite.T(), file.Width)
	assert.NotNil(suite.T(), file.Height)
}

func (suite *FileServiceIntegrationTestSuite) TestUploadFileValidation() {
	ctx := context.Background()

	tests := []struct {
		name        string
		req         UploadFileRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "empty filename",
			req: UploadFileRequest{
				FileName:   "",
				Content:    strings.NewReader("test"),
				FileSize:   4,
				UploadedBy: suite.uploaderID,
				TenantID:   suite.tenantID,
			},
			expectError: true,
			errorMsg:    "file name is required",
		},
		{
			name: "size mismatch",
			req: UploadFileRequest{
				FileName:   "test.txt",
				Content:    strings.NewReader("test"),
				FileSize:   10, // Wrong size
				UploadedBy: suite.uploaderID,
				TenantID:   suite.tenantID,
			},
			expectError: true,
			errorMsg:    "actual file size doesn't match reported size",
		},
		{
			name: "unsupported file type",
			req: UploadFileRequest{
				FileName:    "malware.exe",
				Content:     strings.NewReader("fake exe content"),
				ContentType: "application/octet-stream",
				FileSize:    16,
				Category:    fileDomain.FileCategoryPropertyDocument,
				UploadedBy:  suite.uploaderID,
				TenantID:    suite.tenantID,
			},
			expectError: true,
			errorMsg:    "is not allowed",
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			_, err := suite.service.UploadFile(ctx, tt.req)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func (suite *FileServiceIntegrationTestSuite) TestGetFile() {
	ctx := context.Background()
	testContent := "This is content for get file test"

	// First upload a file
	req := UploadFileRequest{
		FileName:   "get-test.txt",
		Content:    strings.NewReader(testContent),
		FileSize:   int64(len(testContent)),
		UploadedBy: suite.uploaderID,
		TenantID:   suite.tenantID,
	}

	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Get the file
	file, err := suite.service.GetFile(ctx, result.File.ID)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), result.File.ID, file.ID)
	assert.Equal(suite.T(), result.File.FileName, file.FileName)
	assert.NotNil(suite.T(), file.LastAccessedAt)
}

func (suite *FileServiceIntegrationTestSuite) TestGetFileURL() {
	ctx := context.Background()
	testContent := "This is content for URL test"

	// Upload a private file
	req := UploadFileRequest{
		FileName:   "url-test.txt",
		Content:    strings.NewReader(testContent),
		FileSize:   int64(len(testContent)),
		UploadedBy: suite.uploaderID,
		TenantID:   suite.tenantID,
		IsPublic:   false,
	}

	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Get URL for private file
	url, err := suite.service.GetFileURL(ctx, result.File.ID, 1*time.Hour)
	require.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), url)

	// Upload a public file
	req.IsPublic = true
	req.FileName = "public-test.txt"
	req.Content = strings.NewReader(testContent) // Create new reader

	result, err = suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Get URL for public file (should return storage URL directly)
	url, err = suite.service.GetFileURL(ctx, result.File.ID, 1*time.Hour)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), result.File.StorageURL, url)
}

func (suite *FileServiceIntegrationTestSuite) TestDeleteFile() {
	ctx := context.Background()
	testContent := "This content will be deleted"

	// Upload a file
	req := UploadFileRequest{
		FileName:   "delete-test.txt",
		Content:    strings.NewReader(testContent),
		FileSize:   int64(len(testContent)),
		UploadedBy: suite.uploaderID,
		TenantID:   suite.tenantID,
	}

	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Verify file exists
	file, err := suite.service.GetFile(ctx, result.File.ID)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), file)

	// Delete the file
	err = suite.service.DeleteFile(ctx, result.File.ID)
	require.NoError(suite.T(), err)

	// Verify file is marked as deleted
	file, err = suite.service.GetFile(ctx, result.File.ID)
	assert.Error(suite.T(), err) // Should not be found
}

func (suite *FileServiceIntegrationTestSuite) TestGetFilesByEntity() {
	ctx := context.Background()

	// Upload multiple files for the same entity
	files := []string{"entity-file1.txt", "entity-file2.txt", "entity-file3.txt"}
	uploadedFiles := make([]*UploadFileResponse, len(files))

	for i, fileName := range files {
		req := UploadFileRequest{
			FileName:   fileName,
			Content:    strings.NewReader("content of " + fileName),
			FileSize:   int64(len("content of " + fileName)),
			Category:   fileDomain.FileCategoryPropertyDocument,
			EntityType: "property",
			EntityID:   &suite.propertyID,
			UploadedBy: suite.uploaderID,
			TenantID:   suite.tenantID,
		}

		result, err := suite.service.UploadFile(ctx, req)
		require.NoError(suite.T(), err)
		uploadedFiles[i] = result
	}

	// Get files by entity
	entityFiles, err := suite.service.GetFilesByEntity(ctx, "property", suite.propertyID, suite.tenantID)
	require.NoError(suite.T(), err)
	assert.Len(suite.T(), entityFiles, 3)

	// Verify all files are returned
	foundFiles := make(map[string]bool)
	for _, file := range entityFiles {
		foundFiles[file.OriginalName] = true
	}

	for _, fileName := range files {
		assert.True(suite.T(), foundFiles[fileName], "File %s should be found", fileName)
	}
}

func (suite *FileServiceIntegrationTestSuite) TestStoragePathNoDuplicateBucket() {
	ctx := context.Background()
	testContent := "Storage path test content"
	bucketName := "test-bucket"

	req := UploadFileRequest{
		FileName:   "path-test.txt",
		Content:    strings.NewReader(testContent),
		FileSize:   int64(len(testContent)),
		BucketName: bucketName,
		UploadedBy: suite.uploaderID,
		TenantID:   suite.tenantID,
	}

	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	file := result.File
	assert.NotEmpty(suite.T(), file.StoragePath)

	// The bucket name should appear exactly once in the storage path
	// This was the bug: bucket was prepended twice creating "bucket/bucket/..."
	bucketCount := strings.Count(file.StoragePath, bucketName+"/")
	assert.Equal(suite.T(), 1, bucketCount,
		"Bucket name should appear exactly once in storage path, got: %s", file.StoragePath)

	// The path should start with the bucket name
	assert.True(suite.T(), strings.HasPrefix(file.StoragePath, bucketName+"/"),
		"Storage path should start with bucket name, got: %s", file.StoragePath)
}

func (suite *FileServiceIntegrationTestSuite) TestUploadDownloadRoundTrip() {
	ctx := context.Background()
	testContent := "Round trip test content for file download verification"

	req := UploadFileRequest{
		FileName:   "roundtrip-test.txt",
		Content:    strings.NewReader(testContent),
		FileSize:   int64(len(testContent)),
		UploadedBy: suite.uploaderID,
		TenantID:   suite.tenantID,
	}

	// Upload
	result, err := suite.service.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Download using the stored file ID
	reader, err := suite.service.DownloadFile(ctx, result.File.ID)
	require.NoError(suite.T(), err)
	defer reader.Close()

	// Verify content matches
	downloaded, err := io.ReadAll(reader)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), testContent, string(downloaded))
}

func (suite *FileServiceIntegrationTestSuite) TestStoragePathWithDifferentBuckets() {
	ctx := context.Background()

	buckets := []string{"maagi-files", "maagi-documents", "invoices"}

	for _, bucket := range buckets {
		suite.T().Run("bucket_"+bucket, func(t *testing.T) {
			content := "content for " + bucket
			req := UploadFileRequest{
				FileName:   "test-" + bucket + ".txt",
				Content:    strings.NewReader(content),
				FileSize:   int64(len(content)),
				BucketName: bucket,
				UploadedBy: suite.uploaderID,
				TenantID:   suite.tenantID,
			}

			result, err := suite.service.UploadFile(ctx, req)
			require.NoError(t, err)

			path := result.File.StoragePath
			// Must not contain doubled bucket prefix
			doubledPrefix := bucket + "/" + bucket + "/"
			assert.False(t, strings.Contains(path, doubledPrefix),
				"Storage path must not contain doubled bucket prefix, got: %s", path)

			// Must start with bucket
			assert.True(t, strings.HasPrefix(path, bucket+"/"),
				"Storage path should start with bucket name, got: %s", path)

			// Download should work
			reader, err := suite.service.DownloadFile(ctx, result.File.ID)
			require.NoError(t, err)
			defer reader.Close()

			downloaded, err := io.ReadAll(reader)
			require.NoError(t, err)
			assert.Equal(t, content, string(downloaded))
		})
	}
}

func TestFileServiceIntegrationTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping file service integration tests in short mode")
	}

	suite.Run(t, new(FileServiceIntegrationTestSuite))
}

// Mock logger for testing
type mockLogger struct{}

func (l *mockLogger) Debug(message string, fields ...domain.Field) {}
func (l *mockLogger) Info(message string, fields ...domain.Field)  {}
func (l *mockLogger) Warn(message string, fields ...domain.Field)  {}
func (l *mockLogger) Error(message string, fields ...domain.Field) {}
func (l *mockLogger) Fatal(message string, fields ...domain.Field) {}
func (l *mockLogger) With(fields ...domain.Field) domain.Logger    { return l }
