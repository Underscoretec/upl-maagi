package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/shared/domain"
)

type StorageIntegrationTestSuite struct {
	suite.Suite
	localStorage *LocalStorage
	tempDir      string
	testBucket   string
	logger       domain.Logger
}

func (suite *StorageIntegrationTestSuite) SetupSuite() {
	// Create temporary directory
	tempDir, err := os.MkdirTemp("", "storage-test-")
	require.NoError(suite.T(), err)
	suite.tempDir = tempDir
	suite.testBucket = "test-bucket"

	// Mock logger
	suite.logger = &mockLogger{}

	// Initialize local storage
	config := LocalStorageConfig{
		BasePath: suite.tempDir,
		BaseURL:  "http://localhost:8080/files",
	}

	localStorage, err := NewLocalStorage(config, suite.logger)
	require.NoError(suite.T(), err)
	suite.localStorage = localStorage
}

func (suite *StorageIntegrationTestSuite) TearDownSuite() {
	if suite.tempDir != "" {
		os.RemoveAll(suite.tempDir)
	}
}

func (suite *StorageIntegrationTestSuite) SetupTest() {
	// Clean up any test files
	bucketPath := filepath.Join(suite.tempDir, suite.testBucket)
	if _, err := os.Stat(bucketPath); err == nil {
		os.RemoveAll(bucketPath)
	}
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_UploadFile() {
	ctx := context.Background()
	testContent := "This is a test file content"

	req := interfaces.UploadRequest{
		FileName:    "test.txt",
		ContentType: "text/plain",
		FileSize:    int64(len(testContent)),
		Content:     strings.NewReader(testContent),
		BucketName:  suite.testBucket,
		ACL:         "public-read",
		Metadata: map[string]string{
			"test-key": "test-value",
		},
	}

	result, err := suite.localStorage.UploadFile(ctx, req)
	require.NoError(suite.T(), err)
	assert.NotEmpty(suite.T(), result.StoragePath)
	assert.NotEmpty(suite.T(), result.URL)
	assert.Equal(suite.T(), int64(len(testContent)), result.Size)
	assert.NotEmpty(suite.T(), result.ETag)

	// Verify file was actually created
	fullPath := filepath.Join(suite.tempDir, result.StoragePath)
	assert.FileExists(suite.T(), fullPath)

	// Verify content
	content, err := os.ReadFile(fullPath)
	require.NoError(suite.T(), err)
	assert.Equal(suite.T(), testContent, string(content))
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_DownloadFile() {
	ctx := context.Background()
	testContent := "This is a test file for download"

	// First upload a file
	req := interfaces.UploadRequest{
		FileName:    "download-test.txt",
		ContentType: "text/plain",
		FileSize:    int64(len(testContent)),
		Content:     strings.NewReader(testContent),
		BucketName:  suite.testBucket,
	}

	result, err := suite.localStorage.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Now download it
	reader, err := suite.localStorage.DownloadFile(ctx, result.StoragePath)
	require.NoError(suite.T(), err)
	defer reader.Close()

	// Read content
	var buf bytes.Buffer
	_, err = buf.ReadFrom(reader)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), testContent, buf.String())
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_DeleteFile() {
	ctx := context.Background()
	testContent := "This file will be deleted"

	// First upload a file
	req := interfaces.UploadRequest{
		FileName:    "delete-test.txt",
		ContentType: "text/plain",
		FileSize:    int64(len(testContent)),
		Content:     strings.NewReader(testContent),
		BucketName:  suite.testBucket,
	}

	result, err := suite.localStorage.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Verify file exists
	fullPath := filepath.Join(suite.tempDir, result.StoragePath)
	assert.FileExists(suite.T(), fullPath)

	// Delete file
	err = suite.localStorage.DeleteFile(ctx, result.StoragePath)
	require.NoError(suite.T(), err)

	// Verify file is gone
	assert.NoFileExists(suite.T(), fullPath)
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_FileExists() {
	ctx := context.Background()
	testContent := "File existence test"

	// Test non-existent file
	exists, err := suite.localStorage.FileExists(ctx, "non-existent/file.txt")
	require.NoError(suite.T(), err)
	assert.False(suite.T(), exists)

	// Upload a file
	req := interfaces.UploadRequest{
		FileName:    "exists-test.txt",
		ContentType: "text/plain",
		FileSize:    int64(len(testContent)),
		Content:     strings.NewReader(testContent),
		BucketName:  suite.testBucket,
	}

	result, err := suite.localStorage.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Check that it exists
	exists, err = suite.localStorage.FileExists(ctx, result.StoragePath)
	require.NoError(suite.T(), err)
	assert.True(suite.T(), exists)
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_GetFileInfo() {
	ctx := context.Background()
	testContent := "File info test content"

	// Upload a file
	req := interfaces.UploadRequest{
		FileName:    "info-test.txt",
		ContentType: "text/plain",
		FileSize:    int64(len(testContent)),
		Content:     strings.NewReader(testContent),
		BucketName:  suite.testBucket,
	}

	result, err := suite.localStorage.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Get file info
	info, err := suite.localStorage.GetFileInfo(ctx, result.StoragePath)
	require.NoError(suite.T(), err)

	// The filename in storage is UUID-based, so check for the correct extension
	assert.Contains(suite.T(), info.Name, ".txt")
	assert.Equal(suite.T(), int64(len(testContent)), info.Size)
	assert.NotZero(suite.T(), info.LastModified)
	assert.NotEmpty(suite.T(), info.ETag)
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_CopyFile() {
	ctx := context.Background()
	testContent := "File copy test content"

	// Upload a file
	req := interfaces.UploadRequest{
		FileName:    "original.txt",
		ContentType: "text/plain",
		FileSize:    int64(len(testContent)),
		Content:     strings.NewReader(testContent),
		BucketName:  suite.testBucket,
	}

	result, err := suite.localStorage.UploadFile(ctx, req)
	require.NoError(suite.T(), err)

	// Copy the file
	destPath := suite.testBucket + "/copy.txt"
	err = suite.localStorage.CopyFile(ctx, result.StoragePath, destPath)
	require.NoError(suite.T(), err)

	// Verify both files exist
	fullOriginalPath := filepath.Join(suite.tempDir, result.StoragePath)
	fullCopyPath := filepath.Join(suite.tempDir, destPath)

	assert.FileExists(suite.T(), fullOriginalPath)
	assert.FileExists(suite.T(), fullCopyPath)

	// Verify content is the same
	originalContent, err := os.ReadFile(fullOriginalPath)
	require.NoError(suite.T(), err)

	copyContent, err := os.ReadFile(fullCopyPath)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), originalContent, copyContent)
}

func (suite *StorageIntegrationTestSuite) TestLocalStorage_GetFileURL() {
	ctx := context.Background()
	storagePath := "test-bucket/path/to/file.txt"
	expiry := 1 * time.Hour

	url, err := suite.localStorage.GetFileURL(ctx, storagePath, expiry)
	require.NoError(suite.T(), err)

	expectedURL := "http://localhost:8080/files/test-bucket/path/to/file.txt"
	assert.Equal(suite.T(), expectedURL, url)
}

func TestStorageIntegrationTestSuite(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping storage integration tests in short mode")
	}

	suite.Run(t, new(StorageIntegrationTestSuite))
}

// Mock logger for testing
type mockLogger struct{}

func (l *mockLogger) Debug(message string, fields ...domain.Field) {}
func (l *mockLogger) Info(message string, fields ...domain.Field)  {}
func (l *mockLogger) Warn(message string, fields ...domain.Field)  {}
func (l *mockLogger) Error(message string, fields ...domain.Field) {}
func (l *mockLogger) Fatal(message string, fields ...domain.Field) {}
func (l *mockLogger) With(fields ...domain.Field) domain.Logger    { return l }
