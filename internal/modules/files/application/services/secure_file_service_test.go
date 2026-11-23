package services

import (
	"bytes"
	"context"
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"

	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/domain"
	"maagi/internal/modules/files/infrastructure/storage"
	sharedDomain "maagi/internal/shared/domain"
)

// SecureFileServiceTestSuite provides comprehensive security testing
type SecureFileServiceTestSuite struct {
	suite.Suite
	service       *SecureFileService
	mockRepo      *MockFileRepository
	mockStorage   *MockS3StorageService
	mockValidator *MockValidationService
	pathGenerator *storage.SecurePathGenerator

	// Test data
	tenantA  sharedDomain.ID
	tenantB  sharedDomain.ID
	userA    sharedDomain.ID
	userB    sharedDomain.ID
	testFile []byte
}

func (suite *SecureFileServiceTestSuite) SetupTest() {
	// Initialize test data
	suite.tenantA = sharedDomain.NewID()
	suite.tenantB = sharedDomain.NewID()
	suite.userA = sharedDomain.NewID()
	suite.userB = sharedDomain.NewID()
	suite.testFile = []byte("test file content")

	// Initialize mocks
	suite.mockRepo = NewMockFileRepository()
	suite.mockStorage = &MockS3StorageService{}
	suite.mockValidator = &MockValidationService{}
	suite.pathGenerator = storage.NewSecurePathGenerator(&testFileLogger{})

	// Initialize service
	config := SecureFileServiceConfig{
		DefaultBucket:       "test-bucket",
		MaxFileSize:         10 * 1024 * 1024, // 10MB
		EnableVirusScanning: false,            // Disable for simpler testing
	}

	suite.service = NewSecureFileService(
		suite.mockRepo,
		suite.mockStorage,
		nil, // No image processor for basic tests
		suite.mockValidator,
		suite.pathGenerator,
		config,
		&testFileLogger{},
	)
}

func (suite *SecureFileServiceTestSuite) TestGetFileSecurely_CrossTenantAccessDenied() {
	// Create a file belonging to Tenant A
	fileA, err := domain.NewFile(
		"test.pdf",
		"test.pdf",
		1024,
		"application/pdf",
		suite.userA,
		suite.tenantA,
		domain.StorageProviderS3,
	)
	assert.NoError(suite.T(), err)

	// Save the file to mock repository
	err = suite.mockRepo.Create(context.Background(), fileA)
	assert.NoError(suite.T(), err)

	// Test: User from Tenant B tries to access file from Tenant A
	result, err := suite.service.GetFileSecurely(context.Background(), fileA.ID, suite.tenantB)

	// Should return not found error (not access denied to avoid information disclosure)
	assert.Error(suite.T(), err)
	assert.Nil(suite.T(), result)
	assert.IsType(suite.T(), &sharedDomain.NotFoundError{}, err)
}

func (suite *SecureFileServiceTestSuite) TestGetFileSecurely_SameTenantAccessAllowed() {
	// Create a file belonging to Tenant A
	fileA, err := domain.NewFile(
		"test.pdf",
		"test.pdf",
		1024,
		"application/pdf",
		suite.userA,
		suite.tenantA,
		domain.StorageProviderS3,
	)
	assert.NoError(suite.T(), err)

	// Save the file to mock repository
	err = suite.mockRepo.Create(context.Background(), fileA)
	assert.NoError(suite.T(), err)

	// Test: User from Tenant A accesses file from Tenant A
	result, err := suite.service.GetFileSecurely(context.Background(), fileA.ID, suite.tenantA)

	assert.NoError(suite.T(), err)
	assert.NotNil(suite.T(), result)
	assert.Equal(suite.T(), fileA.ID, result.ID)
	assert.Equal(suite.T(), suite.tenantA, result.TenantID)
}

func (suite *SecureFileServiceTestSuite) TestUploadFile_ValidationErrors() {
	tests := []struct {
		name          string
		request       SecureUploadRequest
		expectError   bool
		errorContains string
	}{
		{
			name: "Missing tenant ID",
			request: SecureUploadRequest{
				FileName:    "document.pdf",
				Content:     bytes.NewReader(suite.testFile),
				ContentType: "application/pdf",
				FileSize:    int64(len(suite.testFile)),
				Category:    domain.FileCategoryPropertyDocument,
				UploadedBy:  suite.userA,
				// TenantID missing
			},
			expectError:   true,
			errorContains: "tenant ID is required",
		},
		{
			name: "Missing uploader ID",
			request: SecureUploadRequest{
				FileName:    "document.pdf",
				Content:     bytes.NewReader(suite.testFile),
				ContentType: "application/pdf",
				FileSize:    int64(len(suite.testFile)),
				Category:    domain.FileCategoryPropertyDocument,
				TenantID:    suite.tenantA,
				// UploadedBy missing
			},
			expectError:   true,
			errorContains: "uploader ID is required",
		},
		{
			name: "File too large",
			request: SecureUploadRequest{
				FileName:    "large-file.pdf",
				Content:     bytes.NewReader(suite.testFile),
				ContentType: "application/pdf",
				FileSize:    20 * 1024 * 1024, // 20MB (exceeds 10MB limit)
				Category:    domain.FileCategoryPropertyDocument,
				UploadedBy:  suite.userA,
				TenantID:    suite.tenantA,
			},
			expectError:   true,
			errorContains: "file size exceeds maximum",
		},
		{
			name: "Empty filename",
			request: SecureUploadRequest{
				FileName:    "", // Empty filename
				Content:     bytes.NewReader(suite.testFile),
				ContentType: "application/pdf",
				FileSize:    int64(len(suite.testFile)),
				Category:    domain.FileCategoryPropertyDocument,
				UploadedBy:  suite.userA,
				TenantID:    suite.tenantA,
			},
			expectError:   true,
			errorContains: "file name is required",
		},
	}

	for _, tt := range tests {
		suite.T().Run(tt.name, func(t *testing.T) {
			_, err := suite.service.UploadFile(context.Background(), tt.request)

			if tt.expectError {
				assert.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func (suite *SecureFileServiceTestSuite) TestSecurePath_TenantIsolation() {
	// Test that paths generated for different tenants are isolated
	config1 := storage.PathConfig{
		TenantID: suite.tenantA.String(),
		UserID:   suite.userA.String(),
		Category: "documents",
		FileName: "test.pdf",
	}

	config2 := storage.PathConfig{
		TenantID: suite.tenantB.String(),
		UserID:   suite.userB.String(),
		Category: "documents",
		FileName: "test.pdf",
	}

	path1 := suite.pathGenerator.GenerateSecurePath(config1)
	path2 := suite.pathGenerator.GenerateSecurePath(config2)

	// Paths should be different
	assert.NotEqual(suite.T(), path1, path2)

	// Each path should contain its respective tenant ID
	assert.Contains(suite.T(), path1, suite.tenantA.String())
	assert.Contains(suite.T(), path2, suite.tenantB.String())

	// Path validation should enforce tenant boundaries
	assert.NoError(suite.T(), suite.pathGenerator.ValidateTenantPath(path1, suite.tenantA.String()))
	assert.Error(suite.T(), suite.pathGenerator.ValidateTenantPath(path1, suite.tenantB.String()))
	assert.NoError(suite.T(), suite.pathGenerator.ValidateTenantPath(path2, suite.tenantB.String()))
	assert.Error(suite.T(), suite.pathGenerator.ValidateTenantPath(path2, suite.tenantA.String()))
}

func TestSecureFileServiceTestSuite(t *testing.T) {
	suite.Run(t, new(SecureFileServiceTestSuite))
}

// Simple mock implementations
type MockS3StorageService struct {
	files map[string][]byte
}

func (m *MockS3StorageService) UploadFile(ctx context.Context, req interfaces.UploadRequest) (*interfaces.UploadResult, error) {
	if m.files == nil {
		m.files = make(map[string][]byte)
	}

	// Simple storage simulation
	return &interfaces.UploadResult{
		StoragePath: req.FileName,
		URL:         "https://storage.example.com/" + req.FileName,
		ETag:        "etag-123",
		Size:        req.FileSize,
	}, nil
}

func (m *MockS3StorageService) DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	return nil, nil
}

func (m *MockS3StorageService) DeleteFile(ctx context.Context, storagePath string) error {
	return nil
}

func (m *MockS3StorageService) GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error) {
	return "https://storage.example.com/presigned/" + storagePath, nil
}

func (m *MockS3StorageService) CopyFile(ctx context.Context, sourcePath, destPath string) error {
	return nil
}

func (m *MockS3StorageService) FileExists(ctx context.Context, storagePath string) (bool, error) {
	return false, nil
}

func (m *MockS3StorageService) GetFileInfo(ctx context.Context, storagePath string) (*interfaces.FileInfo, error) {
	return &interfaces.FileInfo{
		Name:         storagePath,
		Size:         1024,
		LastModified: time.Now(),
		ContentType:  "application/octet-stream",
		ETag:         "etag-123",
		Metadata:     make(map[string]string),
	}, nil
}

func (m *MockS3StorageService) ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error {
	return nil
}

type MockValidationService struct{}

func (m *MockValidationService) ValidateFile(ctx context.Context, req interfaces.FileValidationRequest) (*interfaces.FileValidationResult, error) {
	return &interfaces.FileValidationResult{
		IsValid:    true,
		Checksum:   "mock-checksum",
		ActualType: req.ContentType,
	}, nil
}

func (m *MockValidationService) ScanForVirus(ctx context.Context, fileData io.Reader) (*interfaces.VirusScanResult, error) {
	return &interfaces.VirusScanResult{
		IsClean: true,
	}, nil
}

func (m *MockValidationService) CalculateChecksum(ctx context.Context, fileData io.Reader) (string, error) {
	return "mock-checksum", nil
}

type testFileLogger struct{}

func (l *testFileLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *testFileLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *testFileLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *testFileLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *testFileLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *testFileLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }
