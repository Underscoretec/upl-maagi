package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"maagi/internal/modules/auth/interfaces/http/middleware"
	"maagi/internal/modules/files/application/interfaces"
	"maagi/internal/modules/files/application/services"
	fileDomain "maagi/internal/modules/files/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// ----------------------------------------------------------------------------
// Mock FileRepository (implements fileDomain.FileRepository)
// ----------------------------------------------------------------------------

type bulkDeleteMockRepo struct {
	mock.Mock
}

func (r *bulkDeleteMockRepo) Create(_ context.Context, _ *fileDomain.File) error { return nil }

func (r *bulkDeleteMockRepo) GetByID(ctx context.Context, id sharedDomain.ID) (*fileDomain.File, error) {
	args := r.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*fileDomain.File), args.Error(1)
}

func (r *bulkDeleteMockRepo) GetByFileName(_ context.Context, _ string) (*fileDomain.File, error) {
	return nil, nil
}

func (r *bulkDeleteMockRepo) GetByEntity(_ context.Context, _ string, _ sharedDomain.ID, _ sharedDomain.ID) ([]*fileDomain.File, error) {
	return nil, nil
}

func (r *bulkDeleteMockRepo) GetByCategory(_ context.Context, _ fileDomain.FileCategory, _ sharedDomain.ID, _, _ int) ([]*fileDomain.File, error) {
	return nil, nil
}

func (r *bulkDeleteMockRepo) GetByUploader(_ context.Context, _, _ sharedDomain.ID, _, _ int) ([]*fileDomain.File, error) {
	return nil, nil
}

func (r *bulkDeleteMockRepo) Update(_ context.Context, _ *fileDomain.File) error { return nil }

func (r *bulkDeleteMockRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	args := r.Called(ctx, id)
	return args.Error(0)
}

func (r *bulkDeleteMockRepo) HardDelete(_ context.Context, _ sharedDomain.ID) error { return nil }

func (r *bulkDeleteMockRepo) SearchByTenant(_ context.Context, _ sharedDomain.ID, _ fileDomain.FileSearch) ([]*fileDomain.File, int64, error) {
	return nil, 0, nil
}

func (r *bulkDeleteMockRepo) GetExpiredFiles(_ context.Context) ([]*fileDomain.File, error) {
	return nil, nil
}

func (r *bulkDeleteMockRepo) GetQuarantinedFiles(_ context.Context, _ sharedDomain.ID) ([]*fileDomain.File, error) {
	return nil, nil
}

func (r *bulkDeleteMockRepo) GetUsageStatsByTenant(_ context.Context, _ sharedDomain.ID) (*fileDomain.FileUsageStats, error) {
	return &fileDomain.FileUsageStats{}, nil
}

// ----------------------------------------------------------------------------
// Noop StorageService (implements interfaces.StorageService)
// ----------------------------------------------------------------------------

type noopStorage struct{}

func (s *noopStorage) UploadFile(_ context.Context, _ interfaces.UploadRequest) (*interfaces.UploadResult, error) {
	return &interfaces.UploadResult{StoragePath: "test/path", URL: "http://example.com/file"}, nil
}

func (s *noopStorage) DownloadFile(_ context.Context, _ string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}

func (s *noopStorage) DeleteFile(_ context.Context, _ string) error { return nil }

func (s *noopStorage) GetFileURL(_ context.Context, _ string, _ time.Duration) (string, error) {
	return "http://example.com/file", nil
}

func (s *noopStorage) CopyFile(_ context.Context, _, _ string) error { return nil }

func (s *noopStorage) FileExists(_ context.Context, _ string) (bool, error) { return true, nil }

func (s *noopStorage) GetFileInfo(_ context.Context, _ string) (*interfaces.FileInfo, error) {
	return &interfaces.FileInfo{}, nil
}

func (s *noopStorage) ValidateTenantAccess(_ context.Context, _ string, _ string) error { return nil }

// ----------------------------------------------------------------------------
// Noop FileValidationService (implements interfaces.FileValidationService)
// ----------------------------------------------------------------------------

type noopValidator struct{}

func (v *noopValidator) ValidateFile(_ context.Context, _ interfaces.FileValidationRequest) (*interfaces.FileValidationResult, error) {
	return &interfaces.FileValidationResult{IsValid: true}, nil
}

func (v *noopValidator) ScanForVirus(_ context.Context, _ io.Reader) (*interfaces.VirusScanResult, error) {
	return &interfaces.VirusScanResult{IsClean: true}, nil
}

func (v *noopValidator) CalculateChecksum(_ context.Context, _ io.Reader) (string, error) {
	return "abc123", nil
}

// ----------------------------------------------------------------------------
// Helpers
// ----------------------------------------------------------------------------

// buildFileHandlerForBulkDelete wires a *FileHandler backed by a mock repository.
func buildFileHandlerForBulkDelete(t *testing.T, repo *bulkDeleteMockRepo) *FileHandler {
	t.Helper()
	svc := services.NewFileService(
		repo,
		&noopStorage{},
		nil, // no image processor needed
		&noopValidator{},
		services.FileServiceConfig{DefaultBucket: "test", MaxFileSize: 100 << 20},
		nil, // no logger
	)
	return &FileHandler{
		fileService: svc,
		logger:      nil,
	}
}

// makeTestFile creates a minimal *fileDomain.File assigned to the given tenant.
func makeTestFile(fileID, tenantID, uploaderID sharedDomain.ID) *fileDomain.File {
	return &fileDomain.File{
		AggregateRoot: sharedDomain.AggregateRoot{
			Entity: sharedDomain.Entity{
				ID:        fileID,
				TenantID:  tenantID,
				CreatedBy: uploaderID,
				UpdatedBy: uploaderID,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		OriginalName: "test.pdf",
		FileName:     fileID.String() + ".pdf",
		FileSize:     1024,
		MimeType:     "application/pdf",
		ContentType:  "application/pdf",
		FileType:     fileDomain.FileTypeDocument,
		FileCategory: fileDomain.FileCategoryOther,
		FileStatus:   fileDomain.FileStatusActive,
		IsPublic:     false,
		UploadedBy:   uploaderID,
		TenantID:     tenantID,
		StoragePath:  "test/" + fileID.String() + ".pdf",
		StorageURL:   "http://example.com/" + fileID.String() + ".pdf",
	}
}

// setAuth injects the user claims that middleware.GetUserClaimsFromContext expects.
// GetUserClaimsFromContext requires user_id, tenant_id, email AND role to all be present.
func setAuth(c *gin.Context, tenantID, userID sharedDomain.ID) {
	c.Set("user_id", userID)
	c.Set("tenant_id", tenantID)
	c.Set("email", "test@example.com")
	c.Set("role", "user")
}

// jsonBody encodes file IDs as a {"file_ids": [...]} JSON body.
func jsonBody(t *testing.T, fileIDs []string) *bytes.Buffer {
	t.Helper()
	b, err := json.Marshal(map[string]interface{}{"file_ids": fileIDs})
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}
	return bytes.NewBuffer(b)
}

// decodeResponse unmarshals the standard MAAGI response envelope.
func decodeResponse(t *testing.T, body []byte) map[string]interface{} {
	t.Helper()
	var resp map[string]interface{}
	if err := json.Unmarshal(body, &resp); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	return resp
}

// dataField extracts the "data" sub-object from a decoded response.
func dataField(t *testing.T, resp map[string]interface{}) map[string]interface{} {
	t.Helper()
	d, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("response data field is not a map: %v", resp["data"])
	}
	return d
}

// Compile-time check: ensure middleware is importable in this package.
var _ = middleware.GetUserClaimsFromContext

// ----------------------------------------------------------------------------
// Tests
// ----------------------------------------------------------------------------

func TestBulkDeleteDocuments_AllSucceed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	fileID1 := sharedDomain.MustParseID("aaaaaaaa-0000-0000-0000-000000000001")
	fileID2 := sharedDomain.MustParseID("aaaaaaaa-0000-0000-0000-000000000002")
	fileID3 := sharedDomain.MustParseID("aaaaaaaa-0000-0000-0000-000000000003")

	repo := new(bulkDeleteMockRepo)
	repo.On("GetByID", mock.Anything, fileID1).Return(makeTestFile(fileID1, tenantID, userID), nil)
	repo.On("GetByID", mock.Anything, fileID2).Return(makeTestFile(fileID2, tenantID, userID), nil)
	repo.On("GetByID", mock.Anything, fileID3).Return(makeTestFile(fileID3, tenantID, userID), nil)
	repo.On("Delete", mock.Anything, fileID1).Return(nil)
	repo.On("Delete", mock.Anything, fileID2).Return(nil)
	repo.On("Delete", mock.Anything, fileID3).Return(nil)

	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantID, userID)
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		jsonBody(t, []string{fileID1.String(), fileID2.String(), fileID3.String()}),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeResponse(t, w.Body.Bytes())
	assert.Equal(t, true, resp["success"])
	data := dataField(t, resp)
	assert.Equal(t, float64(3), data["deleted"])
	assert.Equal(t, float64(0), data["failed"])
	assert.Empty(t, data["errors"])

	repo.AssertExpectations(t)
}

func TestBulkDeleteDocuments_EmptyList_Returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")

	repo := new(bulkDeleteMockRepo)
	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantID, userID)
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		jsonBody(t, []string{}),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	repo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestBulkDeleteDocuments_ExceedsMaxItems_Returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")

	repo := new(bulkDeleteMockRepo)
	h := buildFileHandlerForBulkDelete(t, repo)

	// 101 IDs exceeds the limit of 100
	ids := make([]string, 101)
	for i := range ids {
		ids[i] = sharedDomain.NewID().String()
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantID, userID)
	c.Request = httptest.NewRequest(http.MethodDelete, "/api/v1/files/bulk", jsonBody(t, ids))
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	repo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestBulkDeleteDocuments_CrossTenantFile_DeniedWithoutDeleting(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantA := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	tenantB := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000099")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	fileID := sharedDomain.MustParseID("bbbbbbbb-0000-0000-0000-000000000001")

	repo := new(bulkDeleteMockRepo)
	// File belongs to tenantB – repo returns it but handler must deny
	repo.On("GetByID", mock.Anything, fileID).Return(makeTestFile(fileID, tenantB, userID), nil)

	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantA, userID) // authenticated as tenantA
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		jsonBody(t, []string{fileID.String()}),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeResponse(t, w.Body.Bytes())
	data := dataField(t, resp)
	assert.Equal(t, float64(0), data["deleted"])
	assert.Equal(t, float64(1), data["failed"])

	errs := data["errors"].([]interface{})
	assert.Len(t, errs, 1)
	errEntry := errs[0].(map[string]interface{})
	assert.Equal(t, fileID.String(), errEntry["file_id"])
	assert.Equal(t, "access denied", errEntry["error"])

	// Delete must never be called for a cross-tenant file
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
	repo.AssertExpectations(t)
}

func TestBulkDeleteDocuments_FileNotFound_CountedAsFailed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	existingID := sharedDomain.MustParseID("cccccccc-0000-0000-0000-000000000001")
	missingID := sharedDomain.MustParseID("cccccccc-0000-0000-0000-000000000002")

	repo := new(bulkDeleteMockRepo)
	repo.On("GetByID", mock.Anything, existingID).Return(makeTestFile(existingID, tenantID, userID), nil)
	repo.On("GetByID", mock.Anything, missingID).Return(nil, sharedDomain.NewNotFoundError("file", missingID.String()))
	repo.On("Delete", mock.Anything, existingID).Return(nil)

	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantID, userID)
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		jsonBody(t, []string{existingID.String(), missingID.String()}),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeResponse(t, w.Body.Bytes())
	data := dataField(t, resp)
	assert.Equal(t, float64(1), data["deleted"])
	assert.Equal(t, float64(1), data["failed"])

	repo.AssertExpectations(t)
}

func TestBulkDeleteDocuments_Unauthenticated_Returns401(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repo := new(bulkDeleteMockRepo)
	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	// No auth context set
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		jsonBody(t, []string{sharedDomain.NewID().String()}),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	repo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestBulkDeleteDocuments_InvalidFileID_CountedAsFailed(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")

	repo := new(bulkDeleteMockRepo)
	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantID, userID)
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		jsonBody(t, []string{"not-a-valid-uuid"}),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusOK, w.Code)
	resp := decodeResponse(t, w.Body.Bytes())
	data := dataField(t, resp)
	assert.Equal(t, float64(0), data["deleted"])
	assert.Equal(t, float64(1), data["failed"])
	errs := data["errors"].([]interface{})
	assert.Len(t, errs, 1)
	errEntry := errs[0].(map[string]interface{})
	assert.Equal(t, "not-a-valid-uuid", errEntry["file_id"])

	repo.AssertNotCalled(t, "GetByID", mock.Anything, mock.Anything)
	repo.AssertNotCalled(t, "Delete", mock.Anything, mock.Anything)
}

func TestBulkDeleteDocuments_MalformedBody_Returns400(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")

	repo := new(bulkDeleteMockRepo)
	h := buildFileHandlerForBulkDelete(t, repo)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	setAuth(c, tenantID, userID)
	c.Request = httptest.NewRequest(
		http.MethodDelete, "/api/v1/files/bulk",
		bytes.NewBuffer([]byte("not valid json{")),
	)
	c.Request.Header.Set("Content-Type", "application/json")

	h.BulkDeleteFiles(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
