package services_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	docServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/require"
)

type noopLogger struct{}

func (l *noopLogger) Debug(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Info(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Warn(msg string, fields ...sharedDomain.Field)         {}
func (l *noopLogger) Error(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) Fatal(msg string, fields ...sharedDomain.Field)        {}
func (l *noopLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger { return l }

type mockDocumentRepo struct {
	doc          *domain.Document
	updatedDoc   *domain.Document
	updateCalled bool
}

func (r *mockDocumentRepo) Create(ctx context.Context, document *domain.Document) error { return nil }

func (r *mockDocumentRepo) Update(ctx context.Context, document *domain.Document) error {
	r.updateCalled = true
	r.updatedDoc = document
	return nil
}

func (r *mockDocumentRepo) FindByID(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*domain.Document, error) {
	if r.doc == nil {
		return nil, errors.New("not found")
	}
	return r.doc, nil
}

func (r *mockDocumentRepo) FindByNumber(ctx context.Context, documentNumber string, tenantID sharedDomain.ID) (*domain.Document, error) {
	return nil, errors.New("not implemented")
}

func (r *mockDocumentRepo) FindLatestByRelatedEntity(ctx context.Context, tenantID sharedDomain.ID, relatedEntity string, documentType domain.DocumentType) (*domain.Document, error) {
	return nil, nil
}

func (r *mockDocumentRepo) List(ctx context.Context, filter domain.DocumentFilter) ([]*domain.Document, int64, error) {
	return nil, 0, nil
}

func (r *mockDocumentRepo) Delete(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) error {
	return nil
}

func (r *mockDocumentRepo) GetNextSequence(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType, year int, entityCode string, period string) (int, error) {
	return 1, nil
}

type mockStorageService struct {
	validatedPath   string
	validatedTenant string
	urlPath         string
	urlExpiry       time.Duration
	url             string
}

func (s *mockStorageService) UploadFile(ctx context.Context, req fileInterfaces.UploadRequest) (*fileInterfaces.UploadResult, error) {
	return nil, errors.New("not implemented")
}

func (s *mockStorageService) DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}

func (s *mockStorageService) DeleteFile(ctx context.Context, storagePath string) error { return nil }

func (s *mockStorageService) GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error) {
	s.urlPath = storagePath
	s.urlExpiry = expiry
	if s.url == "" {
		return "https://example.invalid/presigned", nil
	}
	return s.url, nil
}

func (s *mockStorageService) CopyFile(ctx context.Context, sourcePath, destPath string) error {
	return nil
}

func (s *mockStorageService) FileExists(ctx context.Context, storagePath string) (bool, error) {
	return true, nil
}

func (s *mockStorageService) GetFileInfo(ctx context.Context, storagePath string) (*fileInterfaces.FileInfo, error) {
	return &fileInterfaces.FileInfo{Name: "file.pdf"}, nil
}

func (s *mockStorageService) ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error {
	s.validatedPath = storagePath
	s.validatedTenant = tenantID
	return nil
}

type mockEmailService struct {
	sendCalled bool
	lastReq    notificationInterfaces.EmailRequest
	sendErr    error
}

func (m *mockEmailService) SendEmail(ctx context.Context, req notificationInterfaces.EmailRequest) (*notificationInterfaces.EmailResponse, error) {
	m.sendCalled = true
	m.lastReq = req
	if m.sendErr != nil {
		return nil, m.sendErr
	}
	return &notificationInterfaces.EmailResponse{MessageID: "msg-1", Status: "sent", Provider: "test"}, nil
}

func (m *mockEmailService) SendBulkEmail(ctx context.Context, requests []notificationInterfaces.EmailRequest) ([]*notificationInterfaces.EmailResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *mockEmailService) SendTemplatedEmail(ctx context.Context, req notificationInterfaces.TemplatedEmailRequest) (*notificationInterfaces.EmailResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *mockEmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error) {
	return nil, errors.New("not implemented")
}

func (m *mockEmailService) LoadTemplate(templateID, templateContent string) error { return nil }
func (m *mockEmailService) LoadEmbeddedTemplates() error                          { return nil }
func (m *mockEmailService) LoadDefaultTemplates() error                           { return nil }

func (m *mockEmailService) GetDeliveryStatus(ctx context.Context, messageID string) (*notificationInterfaces.EmailDeliveryStatus, error) {
	return nil, errors.New("not implemented")
}

func (m *mockEmailService) ValidateEmail(ctx context.Context, email string) (*notificationInterfaces.EmailValidation, error) {
	return &notificationInterfaces.EmailValidation{Email: email, IsValid: true}, nil
}

func TestSendDocument_SendsEmailAndMarksSent(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "Test Invoice", "en", "invoice:1", userID)
	require.NoError(t, err)
	doc.ID = docID
	doc.DocumentNumber = "INV-TEST-001"
	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv.pdf", 123))

	repo := &mockDocumentRepo{doc: doc}
	storageSvc := &mockStorageService{url: "https://example.invalid/doc.pdf"}
	emailSvc := &mockEmailService{}

	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})
	svc.SetEmailService(emailSvc)

	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)
	require.NoError(t, err)
	require.True(t, emailSvc.sendCalled)
	require.True(t, repo.updateCalled)
	require.Equal(t, domain.StatusSent, repo.updatedDoc.Status)
	require.NotNil(t, repo.updatedDoc.SentAt)
	require.Equal(t, "recipient@example.com", emailSvc.lastReq.To)
	require.Contains(t, emailSvc.lastReq.Subject, "INV-TEST-001")
	require.Contains(t, emailSvc.lastReq.Body, "https://example.invalid/doc.pdf")
	require.Equal(t, tenantID.String(), storageSvc.validatedTenant)
	require.Equal(t, doc.PDFPath, storageSvc.validatedPath)
}

func TestSendDocument_SubjectFallbackWhenTitleBlank(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "   ", "en", "invoice:1", userID)
	require.NoError(t, err)
	doc.ID = docID
	doc.DocumentNumber = "INV-TEST-002"
	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv2.pdf", 123))

	repo := &mockDocumentRepo{doc: doc}
	storageSvc := &mockStorageService{url: "https://example.invalid/doc2.pdf"}
	emailSvc := &mockEmailService{}

	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})
	svc.SetEmailService(emailSvc)

	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)
	require.NoError(t, err)
	require.True(t, emailSvc.sendCalled)
	require.Equal(t, "Document INV-TEST-002", emailSvc.lastReq.Subject)
	require.Contains(t, emailSvc.lastReq.Body, "INV-TEST-002")
	require.Contains(t, emailSvc.lastReq.Body, "https://example.invalid/doc2.pdf")
}

func TestSendDocument_EmailServiceMissing(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "Test Invoice", "en", "invoice:1", userID)
	require.NoError(t, err)
	doc.ID = docID
	doc.DocumentNumber = "INV-TEST-001"
	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv.pdf", 123))

	repo := &mockDocumentRepo{doc: doc}
	storageSvc := &mockStorageService{}

	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})

	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)
	require.Error(t, err)
	require.False(t, repo.updateCalled)
}

func TestSendDocument_SendEmailFailure_DoesNotMarkSent(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()
	docID := sharedDomain.NewID()

	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "Test Invoice", "en", "invoice:1", userID)
	require.NoError(t, err)
	doc.ID = docID
	doc.DocumentNumber = "INV-TEST-001"
	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv.pdf", 123))

	repo := &mockDocumentRepo{doc: doc}
	storageSvc := &mockStorageService{}
	emailSvc := &mockEmailService{sendErr: errors.New("smtp down")}

	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})
	svc.SetEmailService(emailSvc)

	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)
	require.Error(t, err)
	require.True(t, emailSvc.sendCalled)
	require.False(t, repo.updateCalled)
	require.Equal(t, domain.StatusGenerated, repo.doc.Status)
}
