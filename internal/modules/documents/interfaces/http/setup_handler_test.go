package http

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	sharedDomain "maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testLogger implements sharedDomain.Logger for tests (reuse pattern from document_handler_pay_test.go)
type testLogger struct{}

func (l *testLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *testLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *testLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *testLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *testLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *testLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

// TestSetupTemplate_MissingTenantID tests that missing tenant_id returns 401
func TestSetupTemplate_MissingTenantID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("document_type", "invoice")
	_ = writer.WriteField("name", "Test Template")
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request = req

	// No tenant_id set in context

	// Create handler (nil setupHandler is OK for this validation test)
	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
	assert.Equal(t, "Unauthorized", resp["error"])
}

// TestSetupTemplate_MissingUserID tests that missing user_id returns 401
func TestSetupTemplate_MissingUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("document_type", "invoice")
	_ = writer.WriteField("name", "Test Template")
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request = req

	// Set tenant_id but not user_id
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	c.Set("tenant_id", tenantID)

	// Create handler
	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
	assert.Equal(t, "Unauthorized", resp["error"])
}

// TestSetupTemplate_MissingTemplateFile tests that missing template file returns 400
func TestSetupTemplate_MissingTemplateFile(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create multipart form WITHOUT template file
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	_ = writer.WriteField("document_type", "invoice")
	_ = writer.WriteField("name", "Test Template")
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request = req

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	// Create handler
	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
	assert.Contains(t, resp, "message")
	assert.Equal(t, "Template file is required", resp["message"])
}

// TestSetupTemplate_MissingDocumentType tests that missing document_type returns 400
func TestSetupTemplate_MissingDocumentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create multipart form with file but NO document_type
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("template", "test.html")
	_, _ = part.Write([]byte("<html><body>Test</body></html>"))
	_ = writer.WriteField("name", "Test Template")
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request = req

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	// Create handler
	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
	assert.Equal(t, "document_type is required", resp["message"])
}

// TestSetupTemplate_MissingName tests that missing name returns 400
func TestSetupTemplate_MissingName(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create multipart form with file and document_type but NO name
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("template", "test.html")
	_, _ = part.Write([]byte("<html><body>Test</body></html>"))
	_ = writer.WriteField("document_type", "invoice")
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request = req

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	// Create handler
	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
	assert.Equal(t, "name is required", resp["message"])
}

// TestSetupTemplate_InvalidContentType tests invalid content type handling
func TestSetupTemplate_InvalidContentType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Send JSON instead of multipart form
	bodyData := map[string]interface{}{
		"document_type": "invoice",
		"name":          "Test Template",
	}
	b, _ := json.Marshal(bodyData)

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json") // Wrong content type
	c.Request = req

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	// Should fail at ParseMultipartForm
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
}

// TestRollbackTemplate_NilHandler tests that nil handler returns 501
func TestRollbackTemplate_NilHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	req := httptest.NewRequest("POST", "/api/v1/templates/00000000-0000-0000-0000-000000000010/rollback", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "00000000-0000-0000-0000-000000000010"}}

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	// Create handler with nil rollbackTemplateHandler
	templateHandler := &TemplateHandler{
		rollbackTemplateHandler: nil, // Not configured
		logger:                  &testLogger{},
	}

	templateHandler.RollbackTemplate(c)

	assert.Equal(t, http.StatusNotImplemented, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Contains(t, resp, "error")
	assert.Equal(t, "rollback handler not configured", resp["message"])
}

// TestSetupTemplate_ValidationOrderAuth tests that auth is validated first
// This test documents the validation order: tenant_id -> user_id -> multipart parsing -> field validation
func TestSetupTemplate_ValidationOrderAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create empty request
	req := httptest.NewRequest("POST", "/api/v1/documents/setup", nil)
	c.Request = req

	// No auth context set

	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	// Should fail at tenant_id check (first validation)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestSetupTemplate_ValidationOrderUserID tests user_id is checked after tenant_id
func TestSetupTemplate_ValidationOrderUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", nil)
	c.Request = req

	// Set only tenant_id
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	c.Set("tenant_id", tenantID)

	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	// Should fail at user_id check (second validation)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

// TestRollbackTemplate_ValidationOrderNilHandler tests that nil handler check happens first
func TestRollbackTemplate_ValidationOrderNilHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	req := httptest.NewRequest("POST", "/api/v1/templates/some-id/rollback", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "some-id"}}

	// No auth context set

	templateHandler := &TemplateHandler{
		rollbackTemplateHandler: nil,
		logger:                  &testLogger{},
	}

	templateHandler.RollbackTemplate(c)

	// Nil handler check happens before auth validation
	assert.Equal(t, http.StatusNotImplemented, w.Code)
}

// TestRollbackTemplate_InvalidTemplateID tests invalid UUID validation
func TestRollbackTemplate_InvalidTemplateID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	req := httptest.NewRequest("POST", "/api/v1/templates/invalid-uuid/rollback", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "invalid-uuid"}}

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	// Note: We still need the handler to be nil because otherwise we'd reach command execution
	templateHandler := &TemplateHandler{
		rollbackTemplateHandler: nil,
		logger:                  &testLogger{},
	}

	templateHandler.RollbackTemplate(c)

	// Nil check happens first, so we get 501 instead of 400
	assert.Equal(t, http.StatusNotImplemented, w.Code)
}

// TestRollbackTemplate_InvalidTargetVersionID tests invalid target_version_id in request body
func TestRollbackTemplate_InvalidTargetVersionID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create request with invalid target_version_id
	bodyData := map[string]interface{}{
		"target_version_id": "not-a-valid-uuid",
	}
	b, _ := json.Marshal(bodyData)

	req := httptest.NewRequest("POST", "/api/v1/templates/00000000-0000-0000-0000-000000000010/rollback", bytes.NewBuffer(b))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req
	c.Params = gin.Params{{Key: "id", Value: "00000000-0000-0000-0000-000000000010"}}

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	templateHandler := &TemplateHandler{
		rollbackTemplateHandler: nil,
		logger:                  &testLogger{},
	}

	templateHandler.RollbackTemplate(c)

	// Nil handler check happens before parsing request body
	assert.Equal(t, http.StatusNotImplemented, w.Code)
}

// TestSetupTemplate_ResponseStructure tests the response structure for validation errors
// This test documents that the response uses "error" and "message" fields
func TestSetupTemplate_ResponseStructure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	// Create request with missing required field
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, _ := writer.CreateFormFile("template", "test.html")
	_, _ = part.Write([]byte("<html><body>Test</body></html>"))
	// Missing both document_type and name
	writer.Close()

	req := httptest.NewRequest("POST", "/api/v1/documents/setup", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.Request = req

	// Set auth context
	tenantID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000001")
	userID := sharedDomain.MustParseID("00000000-0000-0000-0000-000000000002")
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	h := &SetupHandler{
		setupHandler: nil,
		logger:       &testLogger{},
	}

	h.SetupTemplate(c)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	// Verify response structure matches SendErrorResponse format
	assert.Contains(t, resp, "error")
	assert.Contains(t, resp, "message")
	assert.NotContains(t, resp, "success") // Error responses don't have success field
}
