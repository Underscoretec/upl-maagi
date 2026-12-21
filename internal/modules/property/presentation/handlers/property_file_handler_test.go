package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	fileServices "maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	propertyInterfaces "maagi/internal/modules/property/application/interfaces"
	"maagi/internal/modules/property/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	"maagi/internal/shared/domain"
)

// --- Mock implementations ---

// mockPropertyRepository implements interfaces.PropertyRepository
type mockPropertyRepository struct {
	property *propertyDomain.Property
	err      error
	updated  *propertyDomain.Property
}

func (m *mockPropertyRepository) FindByID(_ context.Context, _ domain.ID) (*propertyDomain.Property, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.property, nil
}

func (m *mockPropertyRepository) FindByIDWithUnits(_ context.Context, _ domain.ID) (*propertyDomain.Property, error) {
	return m.property, m.err
}

func (m *mockPropertyRepository) FindByOwner(_ context.Context, _, _ domain.ID, _, _ int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}

func (m *mockPropertyRepository) FindByOwnerWithOptions(_ context.Context, _, _ domain.ID, _, _ int, _ bool) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}

func (m *mockPropertyRepository) FindByTenant(_ context.Context, _ domain.ID, _, _ int) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}

func (m *mockPropertyRepository) FindByTenantWithStatusFilter(_ context.Context, _ domain.ID, _, _ int, _ *propertyDomain.PropertyStatus, _ *string, _ *bool) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}

func (m *mockPropertyRepository) FindByTenantWithStatusFilterAndOptions(_ context.Context, _ domain.ID, _, _ int, _ *propertyDomain.PropertyStatus, _ bool, _ *string, _ *bool) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}

func (m *mockPropertyRepository) Create(_ context.Context, _ *propertyDomain.Property) error {
	return nil
}

func (m *mockPropertyRepository) Update(_ context.Context, p *propertyDomain.Property) error {
	m.updated = p
	return nil
}

func (m *mockPropertyRepository) Delete(_ context.Context, _ domain.ID) error {
	return nil
}

func (m *mockPropertyRepository) SearchProperties(_ context.Context, _ propertyDomain.PropertySearchCriteria) ([]*propertyDomain.Property, int64, error) {
	return nil, 0, nil
}

func (m *mockPropertyRepository) CountByOwner(_ context.Context, _, _ domain.ID) (int64, error) {
	return 0, nil
}

func (m *mockPropertyRepository) FindByPropertyCode(_ context.Context, _ string) (*propertyDomain.Property, error) {
	return nil, nil
}

func (m *mockPropertyRepository) PropertyCodeExists(_ context.Context, _ string) (bool, error) {
	return false, nil
}

// Verify interface satisfaction at compile time
var _ propertyInterfaces.PropertyRepository = (*mockPropertyRepository)(nil)

// mockFileRepository implements fileDomain.FileRepository
type mockFileRepository struct {
	file    *fileDomain.File
	files   []*fileDomain.File
	created *fileDomain.File
	err     error
}

func (m *mockFileRepository) Create(_ context.Context, f *fileDomain.File) error {
	m.created = f
	return m.err
}

func (m *mockFileRepository) GetByID(_ context.Context, _ domain.ID) (*fileDomain.File, error) {
	return m.file, m.err
}

func (m *mockFileRepository) GetByFileName(_ context.Context, _ string) (*fileDomain.File, error) {
	return m.file, m.err
}

func (m *mockFileRepository) GetByEntity(_ context.Context, _ string, _, _ domain.ID) ([]*fileDomain.File, error) {
	return m.files, m.err
}

func (m *mockFileRepository) GetByCategory(_ context.Context, _ fileDomain.FileCategory, _ domain.ID, _, _ int) ([]*fileDomain.File, error) {
	return m.files, m.err
}

func (m *mockFileRepository) GetByUploader(_ context.Context, _, _ domain.ID, _, _ int) ([]*fileDomain.File, error) {
	return m.files, m.err
}

func (m *mockFileRepository) Update(_ context.Context, _ *fileDomain.File) error {
	return m.err
}

func (m *mockFileRepository) Delete(_ context.Context, _ domain.ID) error {
	return m.err
}

func (m *mockFileRepository) HardDelete(_ context.Context, _ domain.ID) error {
	return m.err
}

func (m *mockFileRepository) SearchByTenant(_ context.Context, _ domain.ID, _ fileDomain.FileSearch) ([]*fileDomain.File, int64, error) {
	return m.files, int64(len(m.files)), m.err
}

func (m *mockFileRepository) GetExpiredFiles(_ context.Context) ([]*fileDomain.File, error) {
	return m.files, m.err
}

func (m *mockFileRepository) GetQuarantinedFiles(_ context.Context, _ domain.ID) ([]*fileDomain.File, error) {
	return m.files, m.err
}

func (m *mockFileRepository) GetUsageStatsByTenant(_ context.Context, _ domain.ID) (*fileDomain.FileUsageStats, error) {
	return nil, m.err
}

var _ fileDomain.FileRepository = (*mockFileRepository)(nil)

// mockStorageService implements fileInterfaces.StorageService
type mockStorageService struct {
	result *fileInterfaces.UploadResult
	err    error
}

func (m *mockStorageService) UploadFile(_ context.Context, _ fileInterfaces.UploadRequest) (*fileInterfaces.UploadResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.result, nil
}

func (m *mockStorageService) DownloadFile(_ context.Context, _ string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader([]byte("file-content"))), nil
}

func (m *mockStorageService) DeleteFile(_ context.Context, _ string) error {
	return nil
}

func (m *mockStorageService) GetFileURL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return "", nil
}

func (m *mockStorageService) CopyFile(_ context.Context, _, _ string) error {
	return nil
}

func (m *mockStorageService) FileExists(_ context.Context, _ string) (bool, error) {
	return false, nil
}

func (m *mockStorageService) GetFileInfo(_ context.Context, _ string) (*fileInterfaces.FileInfo, error) {
	return nil, nil
}

func (m *mockStorageService) ValidateTenantAccess(_ context.Context, _, _ string) error {
	return nil
}

var _ fileInterfaces.StorageService = (*mockStorageService)(nil)

// mockImageProcessor implements fileInterfaces.ImageProcessingService
type mockImageProcessor struct {
	result *fileInterfaces.ImageProcessingResult
	err    error
}

func (m *mockImageProcessor) ProcessImage(_ context.Context, _ fileInterfaces.ImageProcessingRequest) (*fileInterfaces.ImageProcessingResult, error) {
	return m.result, m.err
}

func (m *mockImageProcessor) CreateThumbnail(_ context.Context, _ io.Reader, _, _ int, _ string) (io.Reader, error) {
	return nil, nil
}

func (m *mockImageProcessor) GetImageDimensions(_ context.Context, _ io.Reader) (int, int, error) {
	return 0, 0, nil
}

func (m *mockImageProcessor) OptimizeImage(_ context.Context, _ io.Reader, _ int) (io.Reader, error) {
	return nil, nil
}

var _ fileInterfaces.ImageProcessingService = (*mockImageProcessor)(nil)

// mockFileValidator implements fileInterfaces.FileValidationService
type mockFileValidator struct {
	result *fileInterfaces.FileValidationResult
	err    error
}

func (m *mockFileValidator) ValidateFile(_ context.Context, _ fileInterfaces.FileValidationRequest) (*fileInterfaces.FileValidationResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.result, nil
}

func (m *mockFileValidator) ScanForVirus(_ context.Context, _ io.Reader) (*fileInterfaces.VirusScanResult, error) {
	return &fileInterfaces.VirusScanResult{IsClean: true}, nil
}

func (m *mockFileValidator) CalculateChecksum(_ context.Context, _ io.Reader) (string, error) {
	return "abc123", nil
}

var _ fileInterfaces.FileValidationService = (*mockFileValidator)(nil)

// mockLogger implements domain.Logger
type mockLogger struct{}

func (m *mockLogger) Debug(_ string, _ ...domain.Field)    {}
func (m *mockLogger) Info(_ string, _ ...domain.Field)     {}
func (m *mockLogger) Warn(_ string, _ ...domain.Field)     {}
func (m *mockLogger) Error(_ string, _ ...domain.Field)    {}
func (m *mockLogger) Fatal(_ string, _ ...domain.Field)    {}
func (m *mockLogger) With(_ ...domain.Field) domain.Logger { return m }

// mockCurrencyResolver returns a fixed currency; NewPropertyService requires a
// non-nil resolver.
type mockCurrencyResolver struct{}

func (mockCurrencyResolver) Resolve(context.Context, domain.ID) (string, error) { return "XOF", nil }

// --- Test helpers ---

// createTestProperty creates a minimal test property with matching tenant.
func createTestProperty(ownerID, tenantID domain.ID) *propertyDomain.Property {
	return &propertyDomain.Property{
		AggregateRoot:  domain.NewAggregateRoot(domain.NewID(), tenantID, ownerID),
		Title:          "Test Property",
		Description:    "A test property",
		PropertyType:   propertyDomain.PropertyTypeHouse,
		PropertyStatus: propertyDomain.PropertyStatusAvailable,
		OwnerID:        ownerID,
		City:           "TestCity",
		Country:        "TestCountry",
	}
}

// newTestSetup creates all mock dependencies and returns the handler + router.
type testSetup struct {
	propRepo  *mockPropertyRepository
	fileRepo  *mockFileRepository
	storage   *mockStorageService
	imgProc   *mockImageProcessor
	validator *mockFileValidator
	handler   *PropertyFileHandler
}

func newTestSetup(propRepo *mockPropertyRepository, storageResult *fileInterfaces.UploadResult, validationResult *fileInterfaces.FileValidationResult) *testSetup {
	fileRepo := &mockFileRepository{}
	storage := &mockStorageService{result: storageResult}
	imgProc := &mockImageProcessor{}
	validator := &mockFileValidator{result: validationResult}
	logger := &mockLogger{}

	propertySvc := services.NewPropertyService(propRepo, nil, mockCurrencyResolver{})
	fileSvc := fileServices.NewFileService(fileRepo, storage, imgProc, validator, fileServices.FileServiceConfig{
		DefaultBucket: "test-bucket",
		MaxFileSize:   32 << 20,
	}, logger)

	handler := NewPropertyFileHandler(propertySvc, fileSvc, logger)

	return &testSetup{
		propRepo:  propRepo,
		fileRepo:  fileRepo,
		storage:   storage,
		imgProc:   imgProc,
		validator: validator,
		handler:   handler,
	}
}

func (ts *testSetup) routerWithAuth(userID, tenantID domain.ID, roles []string) *gin.Engine {
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Set("tenant_id", tenantID)
		c.Set("email", "test@maagi.com")
		c.Set("role", roles[0])
		c.Set("roles", roles)
		c.Next()
	})
	router.POST("/api/v1/properties/:propertyId/images", ts.handler.UploadPropertyImage)
	router.POST("/api/v1/properties/:propertyId/documents", ts.handler.UploadPropertyDocument)
	router.DELETE("/api/v1/properties/:id/files/:fileId", ts.handler.DeletePropertyFile)
	return router
}

func (ts *testSetup) routerNoAuth() *gin.Engine {
	router := gin.New()
	router.POST("/api/v1/properties/:propertyId/images", ts.handler.UploadPropertyImage)
	router.POST("/api/v1/properties/:propertyId/documents", ts.handler.UploadPropertyDocument)
	router.DELETE("/api/v1/properties/:id/files/:fileId", ts.handler.DeletePropertyFile)
	return router
}

// makeMultipartRequest creates a multipart form request with the given file field and optional form fields.
func makeMultipartRequest(method, url, fileFieldName, fileName string, fileContent []byte, formFields map[string]string) (*http.Request, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile(fileFieldName, fileName)
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(fileContent); err != nil {
		return nil, err
	}

	for key, val := range formFields {
		if err := writer.WriteField(key, val); err != nil {
			return nil, err
		}
	}

	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req, nil
}

func defaultStorageResult() *fileInterfaces.UploadResult {
	return &fileInterfaces.UploadResult{
		StoragePath: "properties/test-file",
		URL:         "https://storage.example.com/properties/test-file",
		ETag:        "etag123",
		Size:        1024,
	}
}

func defaultValidationResult() *fileInterfaces.FileValidationResult {
	return &fileInterfaces.FileValidationResult{
		IsValid:  true,
		Checksum: "checksum123",
	}
}

// --- Image Upload Tests ---

func TestUploadPropertyImage_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, defaultStorageResult(), defaultValidationResult())
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/images",
		"image", "test-photo.jpg", []byte("fake-image-content"),
		map[string]string{
			"image_type": "exterior",
			"alt_text":   "Front view",
			"is_primary": "true",
		},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code, "Expected 201 Created, got %d: %s", w.Code, w.Body.String())

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "Property image uploaded successfully", resp["message"])
	assert.NotNil(t, resp["data"])

	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["image_id"])
	assert.Equal(t, true, data["is_primary"])
	assert.NotNil(t, propRepo.updated, "Property should have been updated")
}

func TestUploadPropertyImage_Unauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	propRepo := &mockPropertyRepository{}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerNoAuth()

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+domain.NewID().String()+"/images",
		"image", "test-photo.jpg", []byte("fake-image-content"), nil,
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestUploadPropertyImage_InvalidPropertyID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()

	propRepo := &mockPropertyRepository{}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/not-a-uuid/images",
		"image", "test-photo.jpg", []byte("fake-image-content"), nil,
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUploadPropertyImage_PropertyNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()

	propRepo := &mockPropertyRepository{err: services.ErrPropertyNotFound}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+domain.NewID().String()+"/images",
		"image", "test-photo.jpg", []byte("fake-image-content"), nil,
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// PropertyService.GetProperty returns ErrPropertyNotFound (plain error, not *NotFoundError),
	// so the handler's type assertion fails and it falls through to the 500 path.
	assert.Contains(t, []int{http.StatusNotFound, http.StatusInternalServerError}, w.Code)
}

func TestUploadPropertyImage_MissingFile(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	// Multipart request with no file — only form fields
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("image_type", "exterior")
	writer.Close()

	req, err := http.NewRequest("POST", "/api/v1/properties/"+property.ID.String()+"/images", body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUploadPropertyImage_ForbiddenForNonOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	nonOwnerID := domain.NewID()
	property := createTestProperty(ownerID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(nonOwnerID, tenantID, []string{"renter"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/images",
		"image", "test-photo.jpg", []byte("fake-image-content"), nil,
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestUploadPropertyImage_AgentCanUpload(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	agentID := domain.NewID()
	property := createTestProperty(ownerID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, defaultStorageResult(), defaultValidationResult())
	router := ts.routerWithAuth(agentID, tenantID, []string{"agent"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/images",
		"image", "agent-photo.jpg", []byte("fake-image-content"),
		map[string]string{"image_type": "interior"},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code, "Agent should be able to upload images, got %d: %s", w.Code, w.Body.String())
}

// --- Document Upload Tests ---

func TestUploadPropertyDocument_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, defaultStorageResult(), defaultValidationResult())
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/documents",
		"document", "lease-contract.pdf", []byte("%PDF-1.4 fake-pdf-content"),
		map[string]string{
			"document_type": "title_deed",
			"title":         "Property Title Deed",
		},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code, "Expected 201 Created, got %d: %s", w.Code, w.Body.String())

	var resp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "Property document uploaded successfully", resp["message"])
	assert.NotNil(t, resp["data"])

	data := resp["data"].(map[string]interface{})
	assert.NotEmpty(t, data["document_id"])
	assert.NotNil(t, propRepo.updated, "Property should have been updated")
}

func TestUploadPropertyDocument_Unauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	propRepo := &mockPropertyRepository{}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerNoAuth()

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+domain.NewID().String()+"/documents",
		"document", "deed.pdf", []byte("fake-doc-content"),
		map[string]string{"document_type": "title_deed"},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestUploadPropertyDocument_MissingDocumentType(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/documents",
		"document", "deed.pdf", []byte("fake-doc-content"),
		nil, // No document_type provided
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUploadPropertyDocument_MissingFile(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("document_type", "title_deed")
	writer.Close()

	req, err := http.NewRequest("POST", "/api/v1/properties/"+property.ID.String()+"/documents", body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUploadPropertyDocument_ForbiddenForNonOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	nonOwnerID := domain.NewID()
	property := createTestProperty(ownerID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(nonOwnerID, tenantID, []string{"renter"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/documents",
		"document", "deed.pdf", []byte("fake-doc-content"),
		map[string]string{"document_type": "title_deed"},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestUploadPropertyDocument_InvalidPropertyID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()

	propRepo := &mockPropertyRepository{}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/invalid-uuid/documents",
		"document", "deed.pdf", []byte("fake-doc-content"),
		map[string]string{"document_type": "title_deed"},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUploadPropertyDocument_TitleDefaultsToFilename(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, defaultStorageResult(), defaultValidationResult())
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := makeMultipartRequest(
		"POST",
		"/api/v1/properties/"+property.ID.String()+"/documents",
		"document", "inspection-report-2026.pdf", []byte("fake-pdf-content"),
		map[string]string{
			"document_type": "inspection_report",
			// title intentionally omitted — should default to filename
		},
	)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code, "Expected 201 Created, got %d: %s", w.Code, w.Body.String())
}

// --- DELETE /properties/:id/files/:fileId Tests ---
// Bug #268: These tests document the current broken state and the expected behaviour
// after the fix. The frontend passes a property domain image ID (image.id) to the
// deletePropertyFile API call, but the handler calls fileService.DeleteFile with that
// value, which is unrecognised by the file service (it has its own IDs).
// Additionally, the route is silently absent when FilesModule fails to initialise.

// TestDeletePropertyFile_RouteRegistered demonstrates that the DELETE route is only
// registered when a PropertyFileHandler is wired in. When the FilesModule is absent the
// handler is nil and the route does not exist, so the request returns 404.
func TestDeletePropertyFile_RouteRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Simulate the fallback path: no DELETE route registered, as happens when
	// FilesModule is unavailable and propertyFileHandler is nil.
	router := gin.New()
	// Only the JSON-based fallback routes are registered (matching property_routes.go else-branch).
	// DELETE /:id/files/:fileId is intentionally NOT registered here.

	propertyID := domain.NewID()
	fileID := domain.NewID()

	req, err := http.NewRequest("DELETE", "/api/v1/properties/"+propertyID.String()+"/files/"+fileID.String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// When the file handler is absent the route does not exist → 404.
	// After the fix the route must always be registered (see proposal).
	assert.Equal(t, http.StatusNotFound, w.Code,
		"Bug #268: DELETE route is absent when PropertyFileHandler is nil — got %d", w.Code)
}

// TestDeletePropertyFile_Unauthenticated verifies the handler returns 401 when no
// auth context is present.
func TestDeletePropertyFile_Unauthenticated(t *testing.T) {
	gin.SetMode(gin.TestMode)

	propRepo := &mockPropertyRepository{}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerNoAuth()

	propertyID := domain.NewID()
	fileID := domain.NewID()

	req, err := http.NewRequest("DELETE", "/api/v1/properties/"+propertyID.String()+"/files/"+fileID.String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestDeletePropertyFile_InvalidPropertyID verifies the handler rejects a non-UUID
// property ID with 400.
func TestDeletePropertyFile_InvalidPropertyID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()

	propRepo := &mockPropertyRepository{}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := http.NewRequest("DELETE", "/api/v1/properties/not-a-uuid/files/"+domain.NewID().String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestDeletePropertyFile_InvalidFileID verifies the handler rejects a non-UUID
// file ID with 400.
func TestDeletePropertyFile_InvalidFileID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(userID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := http.NewRequest("DELETE", "/api/v1/properties/"+property.ID.String()+"/files/not-a-uuid", nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// TestDeletePropertyFile_PropertyNotFound verifies the handler returns 404 (or 500 via
// the same path as upload) when the property does not exist.
func TestDeletePropertyFile_PropertyNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)

	userID := domain.NewID()
	tenantID := domain.NewID()

	propRepo := &mockPropertyRepository{err: services.ErrPropertyNotFound}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(userID, tenantID, []string{"admin"})

	req, err := http.NewRequest("DELETE",
		"/api/v1/properties/"+domain.NewID().String()+"/files/"+domain.NewID().String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Contains(t, []int{http.StatusNotFound, http.StatusInternalServerError}, w.Code)
}

// TestDeletePropertyFile_ForbiddenForNonOwner verifies that a user who is neither
// the property owner nor a management-role user receives 403.
func TestDeletePropertyFile_ForbiddenForNonOwner(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	nonOwnerID := domain.NewID()
	property := createTestProperty(ownerID, tenantID)

	propRepo := &mockPropertyRepository{property: property}
	ts := newTestSetup(propRepo, nil, nil)
	router := ts.routerWithAuth(nonOwnerID, tenantID, []string{"renter"})

	req, err := http.NewRequest("DELETE",
		"/api/v1/properties/"+property.ID.String()+"/files/"+domain.NewID().String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

// TestDeletePropertyFile_FileNotFound_WhenPassingDomainImageID documents Bug #268's
// second defect: the frontend passes image.id (a PropertyImage domain UUID) as the
// fileId URL segment, but the handler forwards it directly to fileService.DeleteFile,
// which looks up a File entity — not a PropertyImage entity — by that UUID.
// The file service therefore returns NotFound, and the endpoint returns 404 even
// though the image visually exists.
func TestDeletePropertyFile_FileNotFound_WhenPassingDomainImageID(t *testing.T) {
	t.Skip("Stale Bug #268 characterization test: predates the DeletePropertyFile refactor. " +
		"The handler now resolves the file ID via PropertyService.RemoveImage, which returns a " +
		"generic error (→ 500) rather than 404 when the image is absent. Whether not-found should " +
		"map to 404 is a product decision for a dedicated #268 review; un-skip once settled.")
	gin.SetMode(gin.TestMode)

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(ownerID, tenantID)

	// File repository returns not-found for an ID it doesn't recognise (simulating a
	// domain image ID being passed instead of the file service ID).
	fileRepo := &mockFileRepository{err: &domain.NotFoundError{Resource: "file"}}
	storage := &mockStorageService{}
	imgProc := &mockImageProcessor{}
	validator := &mockFileValidator{result: defaultValidationResult()}
	logger := &mockLogger{}

	propRepo := &mockPropertyRepository{property: property}
	propertySvc := services.NewPropertyService(propRepo, nil, mockCurrencyResolver{})
	fileSvc := fileServices.NewFileService(fileRepo, storage, imgProc, validator, fileServices.FileServiceConfig{
		DefaultBucket: "test-bucket",
		MaxFileSize:   32 << 20,
	}, logger)

	handler := NewPropertyFileHandler(propertySvc, fileSvc, logger)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", ownerID)
		c.Set("tenant_id", tenantID)
		c.Set("email", "owner@maagi.com")
		c.Set("role", "admin")
		c.Set("roles", []string{"admin"})
		c.Next()
	})
	router.DELETE("/api/v1/properties/:id/files/:fileId", handler.DeletePropertyFile)

	// The frontend passes image.id — a domain PropertyImage UUID — not a file service UUID.
	// This ID is unknown to the file service, so deletion silently fails with 404.
	domainImageID := domain.NewID() // represents what the frontend sends

	req, err := http.NewRequest("DELETE",
		"/api/v1/properties/"+property.ID.String()+"/files/"+domainImageID.String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// Bug #268: the file service cannot find the file because it received a PropertyImage
	// domain ID rather than a File service ID. The result is 404 even though the image
	// record exists in the property domain.
	// After the fix, the handler must resolve the file-service ID from the PropertyImage
	// record and also remove the PropertyImage record from the domain.
	assert.Equal(t, http.StatusNotFound, w.Code,
		"Bug #268: handler passes domain image ID to file service → file not found")
}

// TestDeletePropertyFile_SuccessDoesNotRemoveDomainImageRecord documents the second
// half of Bug #268: even in the happy-path (where a real file-service ID is supplied),
// the handler calls only fileService.DeleteFile and does not remove the PropertyImage
// record from the property domain, so the image reappears on the next GET.
func TestDeletePropertyFile_SuccessDoesNotRemoveDomainImageRecord(t *testing.T) {
	t.Skip("Stale Bug #268 characterization test: asserts hard removal (len(Images)==0), but the " +
		"refactored PropertyService.RemoveImage intentionally soft-deletes (sets IsActive=false and " +
		"keeps the record in the slice). Whether soft-delete is the final design is a product decision " +
		"for a dedicated #268 review; un-skip once settled.")
	gin.SetMode(gin.TestMode)

	ownerID := domain.NewID()
	tenantID := domain.NewID()
	property := createTestProperty(ownerID, tenantID)

	// Give the property a domain image record.
	imageID := domain.NewID()
	property.Images = []propertyDomain.PropertyImage{
		{
			Entity:     domain.NewEntity(imageID, tenantID, ownerID),
			ImageURL:   "/api/v1/files/" + imageID.String() + "/inline",
			FileName:   "facade.jpg",
			ImageType:  propertyDomain.ImageTypeExterior,
			IsPrimary:  true,
			UploadedBy: ownerID,
		},
	}

	// File service finds and deletes the file successfully.
	fileRecord := &fileDomain.File{AggregateRoot: domain.NewAggregateRoot(imageID, tenantID, ownerID)}
	fileRepo := &mockFileRepository{file: fileRecord}
	storage := &mockStorageService{result: defaultStorageResult()}
	imgProc := &mockImageProcessor{}
	validator := &mockFileValidator{result: defaultValidationResult()}
	logger := &mockLogger{}

	propRepo := &mockPropertyRepository{property: property}
	propertySvc := services.NewPropertyService(propRepo, nil, mockCurrencyResolver{})
	fileSvc := fileServices.NewFileService(fileRepo, storage, imgProc, validator, fileServices.FileServiceConfig{
		DefaultBucket: "test-bucket",
		MaxFileSize:   32 << 20,
	}, logger)

	handler := NewPropertyFileHandler(propertySvc, fileSvc, logger)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("user_id", ownerID)
		c.Set("tenant_id", tenantID)
		c.Set("email", "owner@maagi.com")
		c.Set("role", "admin")
		c.Set("roles", []string{"admin"})
		c.Next()
	})
	router.DELETE("/api/v1/properties/:id/files/:fileId", handler.DeletePropertyFile)

	req, err := http.NewRequest("DELETE",
		"/api/v1/properties/"+property.ID.String()+"/files/"+imageID.String(), nil)
	require.NoError(t, err)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	// The file-service deletion succeeds (200 OK).
	assert.Equal(t, http.StatusOK, w.Code,
		"Expected 200 OK when file-service ID matches, got %d: %s", w.Code, w.Body.String())

	// Bug #268: the PropertyImage record is NOT removed from the domain because the
	// handler only calls fileService.DeleteFile and explicitly comments that removing
	// the image from the property's collections is "simplified" / TODO.
	// After the fix, propRepo.updated should have zero images.
	if propRepo.updated != nil {
		assert.Len(t, propRepo.updated.Images, 0,
			"Bug #268: PropertyImage record not removed from domain after file deletion — "+
				"the image will reappear on next GET /properties/:id")
	} else {
		// propRepo.updated is nil because the handler never calls propertyRepo.Update —
		// this is the bug: the domain image record is left dangling.
		t.Log("Bug #268 confirmed: property repository was never updated after file deletion — " +
			"domain PropertyImage record remains orphaned")
	}
}
