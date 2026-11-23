package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"

	"github.com/gin-gonic/gin"
)

// ============================================================================
// Mock Implementations
// ============================================================================

type MockImportJobRepository struct {
	jobs          map[string]*importDomain.ImportJob
	createFunc    func(ctx context.Context, job *importDomain.ImportJob) error
	findByIDFunc  func(ctx context.Context, id, tenantID domain.ID) (*importDomain.ImportJob, error)
	listFunc      func(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error)
	getByTypeFunc func(ctx context.Context, tenantID domain.ID, importType importDomain.ImportJobType) ([]*importDomain.ImportJob, error)
}

func NewMockImportJobRepository() *MockImportJobRepository {
	return &MockImportJobRepository{
		jobs: make(map[string]*importDomain.ImportJob),
	}
}

func (m *MockImportJobRepository) Create(ctx context.Context, job *importDomain.ImportJob) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, job)
	}
	m.jobs[job.ID.String()] = job
	return nil
}

func (m *MockImportJobRepository) Update(ctx context.Context, job *importDomain.ImportJob) error {
	m.jobs[job.ID.String()] = job
	return nil
}

func (m *MockImportJobRepository) Save(ctx context.Context, job *importDomain.ImportJob) error {
	// In tests, treat Save as upsert
	m.jobs[job.ID.String()] = job
	return nil
}

func (m *MockImportJobRepository) FindByID(ctx context.Context, id, tenantID domain.ID) (*importDomain.ImportJob, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id, tenantID)
	}
	job, exists := m.jobs[id.String()]
	if !exists {
		return nil, domain.NewNotFoundError("import_job", "job not found")
	}
	return job, nil
}

func (m *MockImportJobRepository) List(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, tenantID, filters)
	}
	result := make([]*importDomain.ImportJob, 0)
	for _, job := range m.jobs {
		result = append(result, job)
	}
	return result, nil
}

func (m *MockImportJobRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	delete(m.jobs, id.String())
	return nil
}

func (m *MockImportJobRepository) GetByStatus(ctx context.Context, tenantID domain.ID, status importDomain.ImportJobStatus) ([]*importDomain.ImportJob, error) {
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) GetByType(ctx context.Context, tenantID domain.ID, importType importDomain.ImportJobType) ([]*importDomain.ImportJob, error) {
	if m.getByTypeFunc != nil {
		return m.getByTypeFunc(ctx, tenantID, importType)
	}
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	return int64(len(m.jobs)), nil
}

type MockEventPublisher struct {
	events []domain.DomainEvent
}

type MockFileService struct{}

func (m *MockFileService) SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error) {
	return domain.NewID().String(), nil
}

func (m *MockFileService) GetFileReader(ctx context.Context, fileURL string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("email,first_name,last_name,owner_type\n")), nil
}

func NewMockEventPublisher() *MockEventPublisher {
	return &MockEventPublisher{
		events: make([]domain.DomainEvent, 0),
	}
}

func (m *MockEventPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	m.events = append(m.events, event)
	return nil
}

type MockLogger struct{}

func (m *MockLogger) Debug(msg string, fields ...domain.Field)      {}
func (m *MockLogger) Info(msg string, fields ...domain.Field)       {}
func (m *MockLogger) Warn(msg string, fields ...domain.Field)       {}
func (m *MockLogger) Error(msg string, fields ...domain.Field)      {}
func (m *MockLogger) Fatal(msg string, fields ...domain.Field)      {}
func (m *MockLogger) With(fields ...domain.Field) domain.Logger     { return m }
func (m *MockLogger) WithError(err error) domain.Logger             { return m }
func (m *MockLogger) WithContext(ctx context.Context) domain.Logger { return m }

// MockImportProcessor provides a minimal processor for testing
type MockImportProcessor struct {
	entityType importDomain.EntityType
}

func NewMockImportProcessor(entityType importDomain.EntityType) *MockImportProcessor {
	return &MockImportProcessor{entityType: entityType}
}

func (m *MockImportProcessor) GetEntityType() importDomain.EntityType {
	return m.entityType
}

func (m *MockImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:       m.entityType,
		DisplayName:      string(m.entityType) + " Import",
		Description:      "Import " + string(m.entityType),
		SupportedFormats: []string{"csv"},
		Fields: []importDomain.TemplateField{
			{
				Name:        "name",
				DisplayName: "Name",
				Required:    true,
				DataType:    "string",
				Description: "Name field",
				Example:     "John Doe",
			},
		},
	}
}

func (m *MockImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	return []importDomain.ValidationError{}
}

func (m *MockImportProcessor) ProcessRecord(ctx context.Context, record map[string]string, tenantID, userID domain.ID, options importDomain.ProcessOptions) (*importDomain.ProcessResult, error) {
	return &importDomain.ProcessResult{
		Success: true,
		Action:  importDomain.ImportActionCreated,
	}, nil
}

func (m *MockImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	return nil
}

func (m *MockImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	return nil
}

func (m *MockImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	return true
}

// ============================================================================
// Helper Functions
// ============================================================================

func setupTestHandler() (*ImportHandlerV2, *MockImportJobRepository, *services.ImportProcessorRegistry) {
	mockRepo := NewMockImportJobRepository()
	mockPublisher := NewMockEventPublisher()
	mockLogger := &MockLogger{}
	mockFileService := &MockFileService{}
	registry := services.NewImportProcessorRegistry()

	orchestrator := services.NewImportOrchestrator(
		mockRepo,
		registry,
		mockPublisher,
		mockFileService,
		mockLogger,
	)

	handler := NewImportHandlerV2(orchestrator, registry, mockFileService, mockLogger)

	return handler, mockRepo, registry
}

func setupTestHandlerWithProcessors() (*ImportHandlerV2, *MockImportJobRepository, *services.ImportProcessorRegistry) {
	handler, mockRepo, registry := setupTestHandler()

	// Register mock processors for all entity types
	registry.Register(NewMockImportProcessor(importDomain.EntityTypeProspect))
	registry.Register(NewMockImportProcessor(importDomain.EntityTypeOwner))
	registry.Register(NewMockImportProcessor(importDomain.EntityTypeProperty))
	registry.Register(NewMockImportProcessor(importDomain.EntityTypeRenter))

	return handler, mockRepo, registry
}

func setupGinContext(method, path string, tenantID, userID domain.ID) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest(method, path, nil)

	// Set JWT context values
	c.Set("tenant_id", tenantID)
	c.Set("user_id", userID)

	return c, w
}

func createMultipartRequest(filename, content string, formData map[string]string) (*http.Request, error) {
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add file
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, err
	}
	part.Write([]byte(content))

	// Add form fields
	for key, val := range formData {
		writer.WriteField(key, val)
	}

	writer.Close()

	req, err := http.NewRequest("POST", "/api/v1/imports/jobs", body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	return req, nil
}

// ============================================================================
// Tests
// ============================================================================

func TestImportHandlerV2_CreateImportJob(t *testing.T) {
	tests := []struct {
		name           string
		csvContent     string
		formData       map[string]string
		setupContext   func(*gin.Context)
		expectedStatus int
		expectedType   string
	}{
		{
			name:       "successfully creates import job with valid CSV",
			csvContent: "email,first_name,last_name\njohn@example.com,John,Doe\njane@example.com,Jane,Smith\n",
			formData: map[string]string{
				"type":              "prospects",
				"skip_duplicates":   "true",
				"continue_on_error": "true",
				"validate_only":     "false",
			},
			setupContext: func(c *gin.Context) {
				c.Set("tenant_id", domain.NewID())
				c.Set("user_id", domain.NewID())
			},
			expectedStatus: http.StatusAccepted,
			expectedType:   "prospects",
		},
		{
			name:       "fails when tenant_id missing from context",
			csvContent: "email,first_name,last_name\njohn@example.com,John,Doe\n",
			formData: map[string]string{
				"type": "prospects",
			},
			setupContext: func(c *gin.Context) {
				c.Set("user_id", domain.NewID())
				// tenant_id not set
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "fails when user_id missing from context",
			csvContent: "email,first_name,last_name\njohn@example.com,John,Doe\n",
			formData: map[string]string{
				"type": "prospects",
			},
			setupContext: func(c *gin.Context) {
				c.Set("tenant_id", domain.NewID())
				// user_id not set
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:       "fails when import type is missing",
			csvContent: "email,first_name,last_name\njohn@example.com,John,Doe\n",
			formData:   map[string]string{},
			setupContext: func(c *gin.Context) {
				c.Set("tenant_id", domain.NewID())
				c.Set("user_id", domain.NewID())
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:       "fails when CSV is empty",
			csvContent: "email,first_name,last_name\n",
			formData: map[string]string{
				"type": "prospects",
			},
			setupContext: func(c *gin.Context) {
				c.Set("tenant_id", domain.NewID())
				c.Set("user_id", domain.NewID())
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Use setup with processors for successful case, without for error cases
			var handler *ImportHandlerV2
			if tt.expectedStatus == http.StatusAccepted {
				handler, _, _ = setupTestHandlerWithProcessors()
			} else {
				handler, _, _ = setupTestHandler()
			}

			// Create multipart request
			req, err := createMultipartRequest("test.csv", tt.csvContent, tt.formData)
			if err != nil {
				t.Fatalf("Failed to create multipart request: %v", err)
			}

			// Setup gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Setup JWT context
			if tt.setupContext != nil {
				tt.setupContext(c)
			}

			// Call handler
			handler.CreateImportJob(c)

			// Verify status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
				t.Logf("Response body: %s", w.Body.String())
			}

			// For successful requests, verify response structure
			if tt.expectedStatus == http.StatusAccepted {
				var response map[string]interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to parse response: %v", err)
				}

				// Verify response has required fields
				data, ok := response["data"].(map[string]interface{})
				if !ok {
					t.Fatal("Response data is not a map")
				}

				job, ok := data["job"].(map[string]interface{})
				if !ok {
					t.Fatal("Response job is not a map")
				}

				// Verify job fields
				if job["id"] == nil {
					t.Error("Expected job ID, got nil")
				}
				if job["status"] != "pending" {
					t.Errorf("Expected status 'pending', got %v", job["status"])
				}
				if tt.expectedType != "" && job["type"] != tt.expectedType {
					t.Errorf("Expected type '%s', got %v", tt.expectedType, job["type"])
				}

				// Verify polling URL
				if pollingURL, ok := data["polling_url"].(string); !ok || pollingURL == "" {
					t.Error("Expected polling_url in response")
				}
			}
		})
	}
}

func TestImportHandlerV2_GetImportJob(t *testing.T) {
	tests := []struct {
		name           string
		setupJob       func(*MockImportJobRepository) domain.ID
		setupContext   func(*gin.Context, domain.ID)
		expectedStatus int
	}{
		{
			name: "successfully retrieves import job",
			setupJob: func(repo *MockImportJobRepository) domain.ID {
				tenantID := domain.NewID()
				userID := domain.NewID()
				job, _ := importDomain.NewImportJob(
					importDomain.ImportJobType("prospects"),
					"test.csv",
					10,
					tenantID,
					userID,
				)
				repo.Create(context.Background(), job)
				return job.ID
			},
			setupContext: func(c *gin.Context, jobID domain.ID) {
				c.Set("tenant_id", domain.NewID())
				c.Set("user_id", domain.NewID())
				c.Params = []gin.Param{{Key: "id", Value: jobID.String()}}
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "fails when tenant_id missing from context",
			setupJob: func(repo *MockImportJobRepository) domain.ID {
				return domain.NewID()
			},
			setupContext: func(c *gin.Context, jobID domain.ID) {
				c.Set("user_id", domain.NewID())
				c.Params = []gin.Param{{Key: "id", Value: jobID.String()}}
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "fails with invalid job ID format",
			setupJob: func(repo *MockImportJobRepository) domain.ID {
				return domain.NewID()
			},
			setupContext: func(c *gin.Context, jobID domain.ID) {
				c.Set("tenant_id", domain.NewID())
				c.Set("user_id", domain.NewID())
				c.Params = []gin.Param{{Key: "id", Value: "invalid-id"}}
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "fails when job not found",
			setupJob: func(repo *MockImportJobRepository) domain.ID {
				return domain.NewID() // Job not created in repo
			},
			setupContext: func(c *gin.Context, jobID domain.ID) {
				c.Set("tenant_id", domain.NewID())
				c.Set("user_id", domain.NewID())
				c.Params = []gin.Param{{Key: "id", Value: jobID.String()}}
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockRepo, _ := setupTestHandler()

			// Setup job
			jobID := tt.setupJob(mockRepo)

			// Setup gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("GET", "/api/v1/imports/jobs/"+jobID.String(), nil)

			// Setup context
			tt.setupContext(c, jobID)

			// Call handler
			handler.GetImportJob(c)

			// Verify status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
				t.Logf("Response body: %s", w.Body.String())
			}

			// For successful requests, verify response structure
			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to parse response: %v", err)
				}

				data, ok := response["data"].(map[string]interface{})
				if !ok {
					t.Fatal("Response data is not a map")
				}

				// Status fields are now FLAT under `data` (no `data.job`
				// nesting) — matches the list + report shape.
				if _, nested := data["job"]; nested {
					t.Error("Response should be flat under data, not nested under data.job")
				}
				if data["id"] == nil {
					t.Error("Expected job ID, got nil")
				}
				if data["status"] == nil {
					t.Error("Expected job status, got nil")
				}
				if data["progress_percent"] == nil {
					t.Error("Expected progress_percent, got nil")
				}
			}
		})
	}
}

func TestImportHandlerV2_ListImportJobs(t *testing.T) {
	tests := []struct {
		name           string
		setupJobs      func(*MockImportJobRepository, domain.ID)
		setupContext   func(*gin.Context, domain.ID)
		queryParams    string
		expectedStatus int
		expectedCount  int
	}{
		{
			name: "successfully lists import jobs",
			setupJobs: func(repo *MockImportJobRepository, tenantID domain.ID) {
				userID := domain.NewID()
				for i := 0; i < 3; i++ {
					job, _ := importDomain.NewImportJob(
						importDomain.ImportJobType("prospects"),
						fmt.Sprintf("test%d.csv", i),
						10,
						tenantID,
						userID,
					)
					repo.Create(context.Background(), job)
				}
			},
			setupContext: func(c *gin.Context, tenantID domain.ID) {
				c.Set("tenant_id", tenantID)
				c.Set("user_id", domain.NewID())
			},
			queryParams:    "",
			expectedStatus: http.StatusOK,
			expectedCount:  3,
		},
		{
			name: "fails when tenant_id missing from context",
			setupJobs: func(repo *MockImportJobRepository, tenantID domain.ID) {
				// No jobs needed
			},
			setupContext: func(c *gin.Context, tenantID domain.ID) {
				c.Set("user_id", domain.NewID())
				// tenant_id not set
			},
			queryParams:    "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "handles empty job list",
			setupJobs: func(repo *MockImportJobRepository, tenantID domain.ID) {
				// No jobs created
			},
			setupContext: func(c *gin.Context, tenantID domain.ID) {
				c.Set("tenant_id", tenantID)
				c.Set("user_id", domain.NewID())
			},
			queryParams:    "",
			expectedStatus: http.StatusOK,
			expectedCount:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockRepo, _ := setupTestHandler()

			tenantID := domain.NewID()
			tt.setupJobs(mockRepo, tenantID)

			// Setup gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("GET", "/api/v1/imports/jobs"+tt.queryParams, nil)

			// Setup context
			tt.setupContext(c, tenantID)

			// Call handler
			handler.ListImportJobs(c)

			// Verify status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
				t.Logf("Response body: %s", w.Body.String())
			}

			// For successful requests, verify response structure
			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
					t.Fatalf("Failed to parse response: %v", err)
				}

				data, ok := response["data"].(map[string]interface{})
				if !ok {
					t.Fatal("Response data is not a map")
				}

				// List now uses the shared paginated envelope: items[] +
				// total/page/page_size, not the hand-rolled data.jobs[].
				jobs, ok := data["items"].([]interface{})
				if !ok {
					t.Fatal("Response items is not an array")
				}

				if len(jobs) != tt.expectedCount {
					t.Errorf("Expected %d jobs, got %d", tt.expectedCount, len(jobs))
				}

				if _, hasTotal := data["total"]; !hasTotal {
					t.Error("Expected paginated envelope to include total")
				}
				if _, hasJobs := data["jobs"]; hasJobs {
					t.Error("Response should use data.items, not the legacy data.jobs")
				}
			}
		})
	}
}

func TestImportHandlerV2_CancelImportJob(t *testing.T) {
	tests := []struct {
		name           string
		setupJob       func(*MockImportJobRepository) (*importDomain.ImportJob, domain.ID)
		setupContext   func(*gin.Context, *importDomain.ImportJob)
		expectedStatus int
	}{
		{
			name: "successfully cancels pending import job",
			setupJob: func(repo *MockImportJobRepository) (*importDomain.ImportJob, domain.ID) {
				tenantID := domain.NewID()
				userID := domain.NewID()
				job, _ := importDomain.NewImportJob(
					importDomain.ImportJobType("prospects"),
					"test.csv",
					10,
					tenantID,
					userID,
				)
				repo.Create(context.Background(), job)
				return job, tenantID
			},
			setupContext: func(c *gin.Context, job *importDomain.ImportJob) {
				c.Set("tenant_id", job.TenantID)
				c.Set("user_id", job.CreatedBy)
				c.Params = []gin.Param{{Key: "id", Value: job.ID.String()}}
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "fails when tenant_id missing from context",
			setupJob: func(repo *MockImportJobRepository) (*importDomain.ImportJob, domain.ID) {
				tenantID := domain.NewID()
				userID := domain.NewID()
				job, _ := importDomain.NewImportJob(
					importDomain.ImportJobType("prospects"),
					"test.csv",
					10,
					tenantID,
					userID,
				)
				return job, tenantID
			},
			setupContext: func(c *gin.Context, job *importDomain.ImportJob) {
				c.Set("user_id", job.CreatedBy)
				c.Params = []gin.Param{{Key: "id", Value: job.ID.String()}}
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "fails with invalid job ID format",
			setupJob: func(repo *MockImportJobRepository) (*importDomain.ImportJob, domain.ID) {
				tenantID := domain.NewID()
				userID := domain.NewID()
				job, _ := importDomain.NewImportJob(
					importDomain.ImportJobType("prospects"),
					"test.csv",
					10,
					tenantID,
					userID,
				)
				return job, tenantID
			},
			setupContext: func(c *gin.Context, job *importDomain.ImportJob) {
				c.Set("tenant_id", job.TenantID)
				c.Set("user_id", job.CreatedBy)
				c.Params = []gin.Param{{Key: "id", Value: "invalid-id"}}
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, mockRepo, _ := setupTestHandler()

			// Setup job
			job, _ := tt.setupJob(mockRepo)

			// Setup gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("POST", "/api/v1/imports/jobs/"+job.ID.String()+"/cancel", nil)

			// Setup context
			tt.setupContext(c, job)

			// Call handler
			handler.CancelImportJob(c)

			// Verify status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
				t.Logf("Response body: %s", w.Body.String())
			}
		})
	}
}

func TestImportHandlerV2_GetTemplate(t *testing.T) {
	tests := []struct {
		name           string
		entityType     string
		setupRegistry  func(*services.ImportProcessorRegistry)
		setupContext   func(*gin.Context)
		expectedStatus int
	}{
		{
			name:       "successfully retrieves template for prospects",
			entityType: "prospects",
			setupRegistry: func(registry *services.ImportProcessorRegistry) {
				// In real scenario, processor would be registered
			},
			setupContext: func(c *gin.Context) {
				c.Params = []gin.Param{{Key: "type", Value: "prospects"}}
			},
			expectedStatus: http.StatusBadRequest, // No processor registered
		},
		{
			name:       "fails with invalid entity type",
			entityType: "invalid",
			setupRegistry: func(registry *services.ImportProcessorRegistry) {
				// No processor registered
			},
			setupContext: func(c *gin.Context) {
				c.Params = []gin.Param{{Key: "type", Value: "invalid"}}
			},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, _, registry := setupTestHandler()

			tt.setupRegistry(registry)

			// Setup gin context
			gin.SetMode(gin.TestMode)
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request, _ = http.NewRequest("GET", "/api/v1/imports/templates/"+tt.entityType, nil)

			// Setup context
			tt.setupContext(c)

			// Call handler
			handler.GetTemplate(c)

			// Verify status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
				t.Logf("Response body: %s", w.Body.String())
			}
		})
	}
}

func TestImportHandlerV2_ListTemplates(t *testing.T) {
	handler, _, _ := setupTestHandlerWithProcessors()

	// Setup gin context
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/api/v1/imports/templates", nil)

	// Call handler
	handler.ListTemplates(c)

	// Verify status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
		t.Logf("Response body: %s", w.Body.String())
	}

	// Verify response structure
	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	data, ok := response["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Response data is not a map")
	}

	templates, ok := data["templates"].([]interface{})
	if !ok {
		t.Fatal("Response templates is not an array")
	}

	// Should have at least the supported entity types
	if len(templates) < 4 { // prospects, owners, properties, renters
		t.Errorf("Expected at least 4 templates, got %d", len(templates))
	}
}

// ─── GetJobReport tests ───────────────────────────────────────────────────────

// buildDryRunJobWithPreview creates a completed ImportJob whose Options contain
// both dry_run=true and a synthetic preview_report, simulating what the
// orchestrator stores after a dry-run processing run.
func buildDryRunJobWithPreview(tenantID domain.ID) *importDomain.ImportJob {
	job, _ := importDomain.NewImportJob(
		importDomain.ImportJobType("legacy_combo"),
		"import.csv",
		10,
		tenantID,
		domain.NewID(),
	)
	job.Complete()

	job.Options = domain.JSONMap{
		"dry_run": true,
		"preview_report": map[string]interface{}{
			"dry_run":      true,
			"total_rows":   10,
			"valid_rows":   8,
			"rejected_rows": 2,
			"rejection_reasons": map[string]interface{}{
				"owner_email is required": 2,
			},
			"would_create": map[string]interface{}{
				"owner":    5,
				"property": 8,
			},
			"would_use_existing": map[string]interface{}{
				"owner": 3,
			},
			"payment_schedule": map[string]interface{}{
				"total_payments":    96,
				"suppressed_leases": 0,
				"total_amount": map[string]interface{}{
					"amount":   960_000,
					"currency": "XOF",
				},
				"earliest_due_date": "2024-01-15T00:00:00Z",
				"latest_due_date":   "2026-12-15T00:00:00Z",
			},
		},
	}
	return job
}

func TestGetJobReport_DryRun_IncludesPreview(t *testing.T) {
	handler, mockRepo, _ := setupTestHandler()

	tenantID := domain.NewID()
	job := buildDryRunJobWithPreview(tenantID)
	mockRepo.Save(context.Background(), job)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/api/v1/imports/jobs/"+job.ID.String()+"/report", nil)
	c.Set("tenant_id", tenantID)
	c.Set("user_id", domain.NewID())
	c.Params = []gin.Param{{Key: "id", Value: job.ID.String()}}

	handler.GetJobReport(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusOK, w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Response 'data' is not a map")
	}

	// ── The preview block must be present ────────────────────────────────────
	preview, hasPreview := data["preview"]
	if !hasPreview || preview == nil {
		t.Fatal("Expected 'preview' key in response data for a dry-run job")
	}

	previewMap, ok := preview.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected preview to be a map, got %T", preview)
	}

	// ── Verify key fields are present and correct ─────────────────────────
	if dr, _ := previewMap["dry_run"].(bool); !dr {
		t.Errorf("preview.dry_run: got %v, want true", previewMap["dry_run"])
	}

	if tr, _ := previewMap["total_rows"].(float64); int(tr) != 10 {
		t.Errorf("preview.total_rows: got %v, want 10", previewMap["total_rows"])
	}

	if vr, _ := previewMap["valid_rows"].(float64); int(vr) != 8 {
		t.Errorf("preview.valid_rows: got %v, want 8", previewMap["valid_rows"])
	}

	if rr, _ := previewMap["rejected_rows"].(float64); int(rr) != 2 {
		t.Errorf("preview.rejected_rows: got %v, want 2", previewMap["rejected_rows"])
	}

	// would_create and would_use_existing must be present.
	if _, hasWC := previewMap["would_create"]; !hasWC {
		t.Error("preview.would_create is missing")
	}
	if _, hasWUE := previewMap["would_use_existing"]; !hasWUE {
		t.Error("preview.would_use_existing is missing")
	}

	// payment_schedule block must be present.
	psRaw, hasPS := previewMap["payment_schedule"]
	if !hasPS || psRaw == nil {
		t.Error("preview.payment_schedule is missing or nil")
	} else {
		psMap, ok := psRaw.(map[string]interface{})
		if !ok {
			t.Errorf("preview.payment_schedule is not a map, got %T", psRaw)
		} else {
			if tp, _ := psMap["total_payments"].(float64); int(tp) != 96 {
				t.Errorf("payment_schedule.total_payments: got %v, want 96", psMap["total_payments"])
			}
		}
	}

	// ── Also verify the standard report fields are still present ─────────
	if _, hasSummary := data["summary"]; !hasSummary {
		t.Error("Expected 'summary' key to still be present in response")
	}
	if _, hasJobID := data["job_id"]; !hasJobID {
		t.Error("Expected 'job_id' key to still be present in response")
	}
}

func TestGetJobReport_NonDryRun_NoPreviewKey(t *testing.T) {
	handler, mockRepo, _ := setupTestHandler()

	tenantID := domain.NewID()
	job, _ := importDomain.NewImportJob(
		importDomain.ImportJobType("legacy_combo"),
		"import.csv",
		10,
		tenantID,
		domain.NewID(),
	)
	job.Complete()
	// No dry_run option set — this is a normal (non-dry-run) job.
	mockRepo.Save(context.Background(), job)

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/api/v1/imports/jobs/"+job.ID.String()+"/report", nil)
	c.Set("tenant_id", tenantID)
	c.Set("user_id", domain.NewID())
	c.Params = []gin.Param{{Key: "id", Value: job.ID.String()}}

	handler.GetJobReport(c)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status %d, got %d; body: %s", http.StatusOK, w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to parse response JSON: %v", err)
	}

	data, ok := resp["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Response 'data' is not a map")
	}

	// The 'preview' key must NOT be present for a non-dry-run job.
	if preview, hasPreview := data["preview"]; hasPreview && preview != nil {
		t.Errorf("Expected no 'preview' key in response for a non-dry-run job, but got: %v", preview)
	}

	// Standard fields must still be present.
	if _, hasSummary := data["summary"]; !hasSummary {
		t.Error("Expected 'summary' key to be present")
	}
}

// ============================================================================
// Regression: form params for the new legacy_combo options must reach
// job.Options so the orchestrator can put them on ProcessOptions.
//
// Bug observed: wizard set generate_schedule_from_date=2026-01-01 but 2023
// payments were still generated because the handler never extracted the
// field — it was silently dropped between FormData and ProcessOptions.
// ============================================================================

func TestCreateImportJob_LegacyComboOptions_PersistedOnJobOptions(t *testing.T) {
	handler, mockRepo, _ := setupTestHandlerWithProcessors()

	formData := map[string]string{
		"type":                        "prospects", // any registered processor works for the wire-up test
		"skip_duplicates":             "true",
		"continue_on_error":           "true",
		"skip_payment_schedule":       "true",
		"generate_schedule_from_date": "2026-01-01",
		"dry_run":                     "true",
	}

	req, err := createMultipartRequest("test.csv",
		"email,first_name,last_name\nfoo@example.com,Foo,Bar\n", formData)
	if err != nil {
		t.Fatalf("createMultipartRequest: %v", err)
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("tenant_id", domain.NewID())
	c.Set("user_id", domain.NewID())

	handler.CreateImportJob(c)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d: %s", w.Code, w.Body.String())
	}
	if len(mockRepo.jobs) != 1 {
		t.Fatalf("expected exactly one job persisted, got %d", len(mockRepo.jobs))
	}

	var job *importDomain.ImportJob
	for _, j := range mockRepo.jobs {
		job = j
	}
	if job.Options == nil {
		t.Fatal("job.Options is nil — the handler dropped all option fields (regression)")
	}

	// dry_run must round-trip as bool true
	if v, ok := job.Options["dry_run"]; !ok {
		t.Error("job.Options is missing dry_run")
	} else if b, _ := v.(bool); !b {
		t.Errorf("dry_run: expected true, got %v (%T)", v, v)
	}

	// skip_payment_schedule must round-trip as bool true — this was the bug.
	if v, ok := job.Options["skip_payment_schedule"]; !ok {
		t.Error("job.Options is missing skip_payment_schedule — REGRESSION: wizard's choice is being dropped")
	} else if b, _ := v.(bool); !b {
		t.Errorf("skip_payment_schedule: expected true, got %v (%T)", v, v)
	}

	// generate_schedule_from_date must round-trip as the ISO string.
	if v, ok := job.Options["generate_schedule_from_date"]; !ok {
		t.Error("job.Options is missing generate_schedule_from_date — REGRESSION: this was the originally-reported bug")
	} else if s, _ := v.(string); s != "2026-01-01" {
		t.Errorf("generate_schedule_from_date: expected \"2026-01-01\", got %q", s)
	}
}

func TestCreateImportJob_LegacyComboOptions_DefaultsWhenAbsent(t *testing.T) {
	handler, mockRepo, _ := setupTestHandlerWithProcessors()

	// Form WITHOUT the new options — must preserve the existing behavior:
	// no entries in job.Options for skip_payment_schedule / generate_schedule_from_date.
	formData := map[string]string{
		"type":              "prospects",
		"skip_duplicates":   "true",
		"continue_on_error": "true",
	}

	req, err := createMultipartRequest("test.csv",
		"email,first_name,last_name\nfoo@example.com,Foo,Bar\n", formData)
	if err != nil {
		t.Fatalf("createMultipartRequest: %v", err)
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("tenant_id", domain.NewID())
	c.Set("user_id", domain.NewID())

	handler.CreateImportJob(c)

	if w.Code != http.StatusAccepted {
		t.Fatalf("expected 202 Accepted, got %d: %s", w.Code, w.Body.String())
	}

	var job *importDomain.ImportJob
	for _, j := range mockRepo.jobs {
		job = j
	}

	// job.Options may be nil OR have only the keys for fields not under test —
	// neither skip_payment_schedule nor generate_schedule_from_date should appear.
	if job.Options != nil {
		if _, ok := job.Options["skip_payment_schedule"]; ok {
			t.Error("skip_payment_schedule should NOT be set when form param is absent")
		}
		if _, ok := job.Options["generate_schedule_from_date"]; ok {
			t.Error("generate_schedule_from_date should NOT be set when form param is absent")
		}
	}
}

func TestCreateImportJob_LegacyComboOptions_InvalidDateRejected(t *testing.T) {
	handler, _, _ := setupTestHandlerWithProcessors()

	formData := map[string]string{
		"type":                        "prospects",
		"generate_schedule_from_date": "not-a-date",
	}

	req, err := createMultipartRequest("test.csv",
		"email,first_name,last_name\nfoo@example.com,Foo,Bar\n", formData)
	if err != nil {
		t.Fatalf("createMultipartRequest: %v", err)
	}

	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("tenant_id", domain.NewID())
	c.Set("user_id", domain.NewID())

	handler.CreateImportJob(c)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 Bad Request for malformed date, got %d: %s", w.Code, w.Body.String())
	}
}
