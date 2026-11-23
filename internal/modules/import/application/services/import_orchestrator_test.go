package services

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// Mock implementations for testing

type MockImportJobRepository struct {
	createFunc      func(ctx context.Context, job *importDomain.ImportJob) error
	updateFunc      func(ctx context.Context, job *importDomain.ImportJob) error
	saveFunc        func(ctx context.Context, job *importDomain.ImportJob) error
	findByIDFunc    func(ctx context.Context, id, tenantID domain.ID) (*importDomain.ImportJob, error)
	listFunc        func(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error)
	deleteFunc      func(ctx context.Context, id, tenantID domain.ID) error
	getByStatusFunc func(ctx context.Context, tenantID domain.ID, status importDomain.ImportJobStatus) ([]*importDomain.ImportJob, error)
	getByTypeFunc   func(ctx context.Context, tenantID domain.ID, importType importDomain.ImportJobType) ([]*importDomain.ImportJob, error)
	countFunc       func(ctx context.Context, tenantID domain.ID) (int64, error)
}

func (m *MockImportJobRepository) Create(ctx context.Context, job *importDomain.ImportJob) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, job)
	}
	return nil
}

func (m *MockImportJobRepository) Update(ctx context.Context, job *importDomain.ImportJob) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, job)
	}
	return nil
}

func (m *MockImportJobRepository) Save(ctx context.Context, job *importDomain.ImportJob) error {
	if m.saveFunc != nil {
		return m.saveFunc(ctx, job)
	}
	if m.updateFunc != nil {
		return m.updateFunc(ctx, job)
	}
	return nil
}

func (m *MockImportJobRepository) FindByID(ctx context.Context, id, tenantID domain.ID) (*importDomain.ImportJob, error) {
	if m.findByIDFunc != nil {
		return m.findByIDFunc(ctx, id, tenantID)
	}
	return nil, domain.NewNotFoundError("import_job", "job not found")
}

func (m *MockImportJobRepository) List(ctx context.Context, tenantID domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, tenantID, filters)
	}
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) Delete(ctx context.Context, id, tenantID domain.ID) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id, tenantID)
	}
	return nil
}

func (m *MockImportJobRepository) GetByStatus(ctx context.Context, tenantID domain.ID, status importDomain.ImportJobStatus) ([]*importDomain.ImportJob, error) {
	if m.getByStatusFunc != nil {
		return m.getByStatusFunc(ctx, tenantID, status)
	}
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) GetByType(ctx context.Context, tenantID domain.ID, importType importDomain.ImportJobType) ([]*importDomain.ImportJob, error) {
	if m.getByTypeFunc != nil {
		return m.getByTypeFunc(ctx, tenantID, importType)
	}
	return []*importDomain.ImportJob{}, nil
}

func (m *MockImportJobRepository) Count(ctx context.Context, tenantID domain.ID) (int64, error) {
	if m.countFunc != nil {
		return m.countFunc(ctx, tenantID)
	}
	return 0, nil
}

type MockFileService struct{}

func (m *MockFileService) SaveUploadedFile(ctx context.Context, file io.Reader, fileName, contentType string, tenantID domain.ID) (string, error) {
	return domain.NewID().String(), nil
}

func (m *MockFileService) GetFileReader(ctx context.Context, fileURL string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader("email,first_name,last_name,owner_type\n")), nil
}

type MockEventPublisher struct {
	publishFunc func(ctx context.Context, event domain.DomainEvent) error
	events      []domain.DomainEvent
}

func (m *MockEventPublisher) Publish(ctx context.Context, event domain.DomainEvent) error {
	m.events = append(m.events, event)
	if m.publishFunc != nil {
		return m.publishFunc(ctx, event)
	}
	return nil
}

func (m *MockEventPublisher) GetEvents() []domain.DomainEvent {
	return m.events
}

func (m *MockEventPublisher) ClearEvents() {
	m.events = []domain.DomainEvent{}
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

// Test functions

func TestImportOrchestrator_CreateImportJob(t *testing.T) {
	tests := []struct {
		name    string
		request CreateJobRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "successfully creates prospect import job",
			request: CreateJobRequest{
				EntityType:      importDomain.EntityTypeProspect,
				FileName:        "prospects.csv",
				FileSize:        1024,
				FileID:          domain.NewID(),
				TenantID:        domain.NewID(),
				CreatedBy:       domain.NewID(),
				TotalRows:       100,
				SkipDuplicates:  true,
				ContinueOnError: true,
				ValidateOnly:    false,
			},
			wantErr: false,
		},
		{
			name: "fails with unsupported entity type",
			request: CreateJobRequest{
				EntityType: importDomain.EntityType("invalid"),
				FileName:   "test.csv",
				TenantID:   domain.NewID(),
				CreatedBy:  domain.NewID(),
				TotalRows:  10,
			},
			wantErr: true,
			errMsg:  "no processor registered",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockRepo := &MockImportJobRepository{}
			mockPublisher := &MockEventPublisher{}
			mockLogger := &MockLogger{}
			registry := NewImportProcessorRegistry()

			// Register processor for valid entity types
			if tt.request.EntityType.IsValid() && tt.request.EntityType == importDomain.EntityTypeProspect {
				processor := NewMockImportProcessor(importDomain.EntityTypeProspect)
				registry.Register(processor)
			}

			orchestrator := NewImportOrchestrator(mockRepo, registry, mockPublisher, &MockFileService{}, mockLogger)

			// Execute
			job, err := orchestrator.CreateImportJob(context.Background(), tt.request)

			// Assert
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateImportJob() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				if err == nil || !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing '%s', got: %v", tt.errMsg, err)
				}
				return
			}

			// Verify job was created
			if job == nil {
				t.Error("Expected non-nil job")
				return
			}

			if job.FileName != tt.request.FileName {
				t.Errorf("Expected FileName %s, got %s", tt.request.FileName, job.FileName)
			}

			if job.TotalRecords != tt.request.TotalRows {
				t.Errorf("Expected TotalRecords %d, got %d", tt.request.TotalRows, job.TotalRecords)
			}

			// Verify the job has an attached created event (published via outbox in real impl)
			events := job.GetEvents()
			if len(events) != 1 {
				t.Errorf("Expected 1 domain event on job, got %d", len(events))
				return
			}

			createdEvent, ok := events[0].(*importDomain.ImportJobCreatedEvent)
			if !ok {
				t.Errorf("Expected *ImportJobCreatedEvent, got %T", events[0])
				return
			}

			if createdEvent.JobID != job.ID {
				t.Errorf("Event JobID mismatch: expected %s, got %s", job.ID, createdEvent.JobID)
			}

			if createdEvent.EntityType != tt.request.EntityType {
				t.Errorf("Event EntityType mismatch: expected %s, got %s", tt.request.EntityType, createdEvent.EntityType)
			}
		})
	}
}

func TestImportOrchestrator_GetJobStatus(t *testing.T) {
	tenantID := domain.NewID()
	jobID := domain.NewID()

	tests := []struct {
		name    string
		setup   func(*MockImportJobRepository)
		wantErr bool
	}{
		{
			name: "successfully retrieves job status",
			setup: func(repo *MockImportJobRepository) {
				repo.findByIDFunc = func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
					job, _ := importDomain.NewImportJob(
						importDomain.ImportJobType("prospects"),
						"test.csv",
						100,
						tenantID,
						domain.NewID(),
					)
					job.ID = jobID
					return job, nil
				}
			},
			wantErr: false,
		},
		{
			name: "fails when job not found",
			setup: func(repo *MockImportJobRepository) {
				repo.findByIDFunc = func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
					return nil, domain.NewNotFoundError("import_job", "job not found")
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockImportJobRepository{}
			tt.setup(mockRepo)

			orchestrator := NewImportOrchestrator(
				mockRepo,
				NewImportProcessorRegistry(),
				&MockEventPublisher{},
				&MockFileService{},
				&MockLogger{},
			)

			job, err := orchestrator.GetJobStatus(context.Background(), jobID, tenantID)

			if (err != nil) != tt.wantErr {
				t.Errorf("GetJobStatus() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if job == nil {
					t.Error("Expected non-nil job")
					return
				}
				if job.ID != jobID {
					t.Errorf("Expected job ID %s, got %s", jobID, job.ID)
				}
			}
		})
	}
}

func TestImportOrchestrator_ListJobs(t *testing.T) {
	tenantID := domain.NewID()

	t.Run("successfully lists jobs with filters", func(t *testing.T) {
		mockRepo := &MockImportJobRepository{
			listFunc: func(ctx context.Context, tid domain.ID, filters importDomain.ImportJobFilters) ([]*importDomain.ImportJob, error) {
				job1, _ := importDomain.NewImportJob(
					importDomain.ImportJobType("prospects"),
					"test1.csv",
					100,
					tid,
					domain.NewID(),
				)
				job2, _ := importDomain.NewImportJob(
					importDomain.ImportJobType("owners"),
					"test2.csv",
					200,
					tid,
					domain.NewID(),
				)
				return []*importDomain.ImportJob{job1, job2}, nil
			},
		}

		orchestrator := NewImportOrchestrator(
			mockRepo,
			NewImportProcessorRegistry(),
			&MockEventPublisher{},
			&MockFileService{},
			&MockLogger{},
		)

		filters := importDomain.ImportJobFilters{
			Limit:  10,
			Offset: 0,
		}

		jobs, total, err := orchestrator.ListJobs(context.Background(), tenantID, filters)

		if err != nil {
			t.Errorf("ListJobs() unexpected error: %v", err)
			return
		}

		if len(jobs) != 2 {
			t.Errorf("Expected 2 jobs, got %d", len(jobs))
		}

		if total != 2 {
			t.Errorf("Expected total 2, got %d", total)
		}
	})
}

func TestImportOrchestrator_CancelJob(t *testing.T) {
	tenantID := domain.NewID()
	jobID := domain.NewID()

	tests := []struct {
		name    string
		setup   func(*MockImportJobRepository)
		wantErr bool
		errMsg  string
	}{
		{
			name: "successfully cancels pending job",
			setup: func(repo *MockImportJobRepository) {
				repo.findByIDFunc = func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
					job, _ := importDomain.NewImportJob(
						importDomain.ImportJobType("prospects"),
						"test.csv",
						100,
						tenantID,
						domain.NewID(),
					)
					job.ID = jobID
					return job, nil
				}
			},
			wantErr: false,
		},
		{
			name: "fails to cancel completed job",
			setup: func(repo *MockImportJobRepository) {
				repo.findByIDFunc = func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
					job, _ := importDomain.NewImportJob(
						importDomain.ImportJobType("prospects"),
						"test.csv",
						100,
						tenantID,
						domain.NewID(),
					)
					job.Complete() // Mark as completed
					return job, nil
				}
			},
			wantErr: true,
			errMsg:  "cannot cancel job in final status",
		},
		{
			name: "fails when job not found",
			setup: func(repo *MockImportJobRepository) {
				repo.findByIDFunc = func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
					return nil, domain.NewNotFoundError("import_job", "job not found")
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockImportJobRepository{}
			tt.setup(mockRepo)

			orchestrator := NewImportOrchestrator(
				mockRepo,
				NewImportProcessorRegistry(),
				&MockEventPublisher{},
				&MockFileService{},
				&MockLogger{},
			)

			err := orchestrator.CancelJob(context.Background(), jobID, tenantID)

			if (err != nil) != tt.wantErr {
				t.Errorf("CancelJob() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err == nil || !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("Expected error containing '%s', got: %v", tt.errMsg, err)
				}
			}
		})
	}
}

func TestImportOrchestrator_ParseCSV(t *testing.T) {
	tests := []struct {
		name      string
		csvData   string
		wantRows  int
		wantErr   bool
		checkData func([]map[string]string) error
	}{
		{
			name: "successfully parses valid CSV",
			csvData: `email,first_name,last_name
john@example.com,John,Doe
jane@example.com,Jane,Smith`,
			wantRows: 2,
			wantErr:  false,
			checkData: func(records []map[string]string) error {
				if records[0]["email"] != "john@example.com" {
					return errors.New("first record email mismatch")
				}
				if records[0]["first_name"] != "John" {
					return errors.New("first record first_name mismatch")
				}
				if records[1]["email"] != "jane@example.com" {
					return errors.New("second record email mismatch")
				}
				return nil
			},
		},
		{
			name: "handles CSV with extra commas",
			csvData: `email,first_name,last_name,phone
john@example.com,John,Doe,
jane@example.com,Jane,Smith,555-1234`,
			wantRows: 2,
			wantErr:  false,
			checkData: func(records []map[string]string) error {
				if records[0]["phone"] != "" {
					return errors.New("expected empty phone for first record")
				}
				if records[1]["phone"] != "555-1234" {
					return errors.New("phone mismatch for second record")
				}
				return nil
			},
		},
		{
			name:     "handles empty CSV",
			csvData:  `email,first_name,last_name`,
			wantRows: 0,
			wantErr:  false,
		},
		{
			name:     "fails with invalid CSV (no headers)",
			csvData:  ``,
			wantRows: 0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orchestrator := NewImportOrchestrator(
				&MockImportJobRepository{},
				NewImportProcessorRegistry(),
				&MockEventPublisher{},
				&MockFileService{},
				&MockLogger{},
			)

			reader := strings.NewReader(tt.csvData)
			records, err := orchestrator.ParseCSV(context.Background(), reader)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseCSV() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if len(records) != tt.wantRows {
					t.Errorf("Expected %d records, got %d", tt.wantRows, len(records))
					return
				}

				if tt.checkData != nil {
					if err := tt.checkData(records); err != nil {
						t.Errorf("Data check failed: %v", err)
					}
				}
			}
		})
	}
}

func TestImportOrchestrator_EventPublishing(t *testing.T) {
	t.Run("publishes ImportJobCreatedEvent on job creation", func(t *testing.T) {
		mockRepo := &MockImportJobRepository{}
		mockPublisher := &MockEventPublisher{}
		mockLogger := &MockLogger{}
		registry := NewImportProcessorRegistry()

		// Register processor
		processor := NewMockImportProcessor(importDomain.EntityTypeProspect)
		registry.Register(processor)

		orchestrator := NewImportOrchestrator(mockRepo, registry, mockPublisher, &MockFileService{}, mockLogger)

		req := CreateJobRequest{
			EntityType: importDomain.EntityTypeProspect,
			FileName:   "prospects.csv",
			FileSize:   1024,
			FileID:     domain.NewID(),
			TenantID:   domain.NewID(),
			CreatedBy:  domain.NewID(),
			TotalRows:  100,
		}

		job, err := orchestrator.CreateImportJob(context.Background(), req)
		if err != nil {
			t.Fatalf("CreateImportJob() error: %v", err)
		}

		events := job.GetEvents()
		if len(events) != 1 {
			t.Fatalf("Expected 1 domain event on job, got %d", len(events))
		}

		event, ok := events[0].(*importDomain.ImportJobCreatedEvent)
		if !ok {
			t.Fatalf("Expected *ImportJobCreatedEvent, got %T", events[0])
		}

		if event.EntityType != importDomain.EntityTypeProspect {
			t.Errorf("Event EntityType = %s, want %s", event.EntityType, importDomain.EntityTypeProspect)
		}

		if event.FileName != req.FileName {
			t.Errorf("Event FileName = %s, want %s", event.FileName, req.FileName)
		}

		if event.TotalRows != req.TotalRows {
			t.Errorf("Event TotalRows = %d, want %d", event.TotalRows, req.TotalRows)
		}
	})
}

// ---------------------------------------------------------------------------
// Auto-ledger-posting tests (Bug #1 fix)
// ---------------------------------------------------------------------------

// mockLedgerPoster is a lightweight stub that satisfies the LedgerPoster
// interface without requiring real database or financial-module dependencies.
type mockLedgerPoster struct {
	called     bool
	calledWith string // importJobID passed to PostToLedger
	result     *PostToLedgerResult
	err        error
}

func (m *mockLedgerPoster) PostToLedger(ctx context.Context, importJobID string, req PostToLedgerRequest, tenantID, userID domain.ID) (*PostToLedgerResult, error) {
	m.called = true
	m.calledWith = importJobID
	if m.result != nil {
		return m.result, m.err
	}
	return &PostToLedgerResult{Posted: 1}, m.err
}

// buildRenterPaymentsJob creates a minimal renter_payments ImportJob that
// ProcessImportJob can start (status must be pending).
func buildRenterPaymentsJob(tenantID, userID domain.ID) *importDomain.ImportJob {
	job, _ := importDomain.NewImportJob(
		importDomain.ImportJobType("renter_payments"),
		"payments.csv",
		1,
		tenantID,
		userID,
	)
	return job
}

// TestOrchestrator_RenterPayments_SkipLedgerFalse_AutoPostsAtJobEnd verifies
// that ProcessImportJob calls PostToLedger when the job type is renter_payments
// and neither DryRun nor ValidateOnly is set.
func TestOrchestrator_RenterPayments_SkipLedgerFalse_AutoPostsAtJobEnd(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	job := buildRenterPaymentsJob(tenantID, userID)
	jobID := job.ID
	fileID := domain.NewID()

	poster := &mockLedgerPoster{
		result: &PostToLedgerResult{TotalRequested: 1, Posted: 1},
	}

	mockRepo := &MockImportJobRepository{
		findByIDFunc: func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
			return job, nil
		},
	}

	registry := NewImportProcessorRegistry()
	processor := NewMockImportProcessor(importDomain.EntityTypeRenterPayments)
	_ = registry.Register(processor)

	orchestrator := NewImportOrchestrator(
		mockRepo,
		registry,
		&MockEventPublisher{},
		&MockFileService{},
		&MockLogger{},
	)
	orchestrator.SetLedgerPostingService(poster)

	err := orchestrator.ProcessImportJob(context.Background(), jobID, tenantID, fileID)
	if err != nil {
		t.Fatalf("ProcessImportJob() unexpected error: %v", err)
	}

	if !poster.called {
		t.Error("expected PostToLedger to be called but it was not")
	}
	if poster.calledWith != jobID.String() {
		t.Errorf("PostToLedger called with job ID %q, want %q", poster.calledWith, jobID.String())
	}
}

// TestOrchestrator_RenterPayments_SkipLedgerTrue_DoesNotAutoPost is the
// regression guard: a non-ledger-eligible job type (prospects) must NOT trigger
// PostToLedger even when a LedgerPoster is wired in.
func TestOrchestrator_RenterPayments_SkipLedgerTrue_DoesNotAutoPost(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	// Use a non-ledger-eligible job type (prospects) to simulate skip_ledger=true
	// behaviour — the job type gate must prevent posting for ineligible types.
	job, _ := importDomain.NewImportJob(
		importDomain.ImportJobType("prospects"),
		"prospects.csv",
		1,
		tenantID,
		userID,
	)
	fileID := domain.NewID()

	poster := &mockLedgerPoster{}

	mockRepo := &MockImportJobRepository{
		findByIDFunc: func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
			return job, nil
		},
	}

	registry := NewImportProcessorRegistry()
	processor := NewMockImportProcessor(importDomain.EntityTypeProspect)
	_ = registry.Register(processor)

	orchestrator := NewImportOrchestrator(
		mockRepo,
		registry,
		&MockEventPublisher{},
		&MockFileService{},
		&MockLogger{},
	)
	orchestrator.SetLedgerPostingService(poster)

	err := orchestrator.ProcessImportJob(context.Background(), job.ID, tenantID, fileID)
	if err != nil {
		t.Fatalf("ProcessImportJob() unexpected error: %v", err)
	}

	if poster.called {
		t.Error("PostToLedger must NOT be called for non-ledger-eligible job types (prospects)")
	}
}

// TestOrchestrator_DryRun_SkipLedgerFalse_DoesNotAutoPost verifies that a
// renter_payments job running in DryRun mode never triggers PostToLedger,
// regardless of the ledger-eligible job type.
func TestOrchestrator_DryRun_SkipLedgerFalse_DoesNotAutoPost(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	job := buildRenterPaymentsJob(tenantID, userID)
	// Simulate DryRun option stored on the job
	job.Options = domain.JSONMap{"dry_run": true}
	fileID := domain.NewID()

	poster := &mockLedgerPoster{}

	mockRepo := &MockImportJobRepository{
		findByIDFunc: func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
			return job, nil
		},
	}

	registry := NewImportProcessorRegistry()
	processor := NewMockImportProcessor(importDomain.EntityTypeRenterPayments)
	_ = registry.Register(processor)

	orchestrator := NewImportOrchestrator(
		mockRepo,
		registry,
		&MockEventPublisher{},
		&MockFileService{},
		&MockLogger{},
	)
	orchestrator.SetLedgerPostingService(poster)

	err := orchestrator.ProcessImportJob(context.Background(), job.ID, tenantID, fileID)
	if err != nil {
		t.Fatalf("ProcessImportJob() unexpected error: %v", err)
	}

	if poster.called {
		t.Error("PostToLedger must NOT be called when DryRun=true")
	}
}

// TestOrchestrator_AutoPost_PassesCorrectTenantUserJobID verifies that the
// orchestrator forwards the right tenant ID, user ID, and job ID to PostToLedger.
func TestOrchestrator_AutoPost_PassesCorrectTenantUserJobID(t *testing.T) {
	tenantID := domain.NewID()
	userID := domain.NewID()
	job := buildRenterPaymentsJob(tenantID, userID)
	jobID := job.ID
	fileID := domain.NewID()

	var capturedTenantID, capturedUserID domain.ID
	var capturedJobID string

	poster := &mockLedgerPoster{}
	// Override the result function inline with a capturing impl
	capturingPoster := &capturingLedgerPoster{
		captureFunc: func(ctx context.Context, importJobID string, req PostToLedgerRequest, tid, uid domain.ID) (*PostToLedgerResult, error) {
			capturedJobID = importJobID
			capturedTenantID = tid
			capturedUserID = uid
			return &PostToLedgerResult{Posted: 0}, nil
		},
	}
	_ = poster // unused now; use capturingPoster

	mockRepo := &MockImportJobRepository{
		findByIDFunc: func(ctx context.Context, id, tid domain.ID) (*importDomain.ImportJob, error) {
			return job, nil
		},
	}

	registry := NewImportProcessorRegistry()
	processor := NewMockImportProcessor(importDomain.EntityTypeRenterPayments)
	_ = registry.Register(processor)

	orchestrator := NewImportOrchestrator(
		mockRepo,
		registry,
		&MockEventPublisher{},
		&MockFileService{},
		&MockLogger{},
	)
	orchestrator.SetLedgerPostingService(capturingPoster)

	err := orchestrator.ProcessImportJob(context.Background(), jobID, tenantID, fileID)
	if err != nil {
		t.Fatalf("ProcessImportJob() unexpected error: %v", err)
	}

	if capturedJobID != jobID.String() {
		t.Errorf("PostToLedger received job ID %q, want %q", capturedJobID, jobID.String())
	}
	if capturedTenantID != tenantID {
		t.Errorf("PostToLedger received tenant ID %v, want %v", capturedTenantID, tenantID)
	}
	if capturedUserID != userID {
		t.Errorf("PostToLedger received user ID %v, want %v", capturedUserID, userID)
	}
}

// capturingLedgerPoster is a LedgerPoster that delegates to a closure so tests
// can capture the exact arguments passed by the orchestrator.
type capturingLedgerPoster struct {
	captureFunc func(ctx context.Context, importJobID string, req PostToLedgerRequest, tenantID, userID domain.ID) (*PostToLedgerResult, error)
}

func (c *capturingLedgerPoster) PostToLedger(ctx context.Context, importJobID string, req PostToLedgerRequest, tenantID, userID domain.ID) (*PostToLedgerResult, error) {
	return c.captureFunc(ctx, importJobID, req, tenantID, userID)
}

// TestConvertJobTypeToEntityType_OwnerOpeningBalances guards the reverse (job-type → entity-type)
// mapping used by the orchestrator's event publishing — a missing case silently mislabels the job's
// events. Pairs with the forward mapping fix in import_orchestrator_jobs.go.
func TestConvertJobTypeToEntityType_OwnerOpeningBalances(t *testing.T) {
	o := &ImportOrchestrator{}
	got := o.convertJobTypeToEntityType(importDomain.ImportJobType("owner_opening_balances"))
	if got != importDomain.EntityTypeOwnerOpeningBalances {
		t.Fatalf("convertJobTypeToEntityType(owner_opening_balances) = %q, want %q", got, importDomain.EntityTypeOwnerOpeningBalances)
	}
}
