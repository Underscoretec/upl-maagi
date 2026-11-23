//go:build ignore
// +build ignore

package ignore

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






































































































































































}	require.Equal(t, domain.StatusGenerated, repo.doc.Status)	require.False(t, repo.updateCalled)	require.True(t, emailSvc.sendCalled)	require.Error(t, err)	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)	svc.SetEmailService(emailSvc)	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})	emailSvc := &mockEmailService{sendErr: errors.New("smtp down")}	storageSvc := &mockStorageService{}	repo := &mockDocumentRepo{doc: doc}	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv.pdf", 123))	doc.DocumentNumber = "INV-TEST-001"	doc.ID = docID	require.NoError(t, err)	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "Test Invoice", "en", "invoice:1", userID)	docID := sharedDomain.NewID()	userID := sharedDomain.NewID()	tenantID := sharedDomain.NewID()	ctx := context.Background()func TestSendDocument_SendEmailFailure_DoesNotMarkSent(t *testing.T) {}	require.False(t, repo.updateCalled)	require.Error(t, err)	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})	storageSvc := &mockStorageService{}	repo := &mockDocumentRepo{doc: doc}	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv.pdf", 123))	doc.DocumentNumber = "INV-TEST-001"	doc.ID = docID	require.NoError(t, err)	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "Test Invoice", "en", "invoice:1", userID)	docID := sharedDomain.NewID()	userID := sharedDomain.NewID()	tenantID := sharedDomain.NewID()	ctx := context.Background()func TestSendDocument_EmailServiceMissing(t *testing.T) {}	require.Equal(t, doc.PDFPath, storageSvc.validatedPath)	require.Equal(t, tenantID.String(), storageSvc.validatedTenant)	require.Contains(t, emailSvc.lastReq.Body, "https://example.invalid/doc.pdf")	require.Contains(t, emailSvc.lastReq.Subject, "INV-TEST-001")	require.Equal(t, "recipient@example.com", emailSvc.lastReq.To)	require.NotNil(t, repo.updatedDoc.SentAt)	require.Equal(t, domain.StatusSent, repo.updatedDoc.Status)	require.True(t, repo.updateCalled)	require.True(t, emailSvc.sendCalled)	require.NoError(t, err)	err = svc.SendDocument(ctx, docID, tenantID, "recipient@example.com", userID)	svc.SetEmailService(emailSvc)	svc := docServices.NewDocumentGenerationService(repo, nil, nil, nil, nil, storageSvc, "", &noopLogger{})	emailSvc := &mockiled()	storageSvc := &mockStorageService{url: "https://example.invalid/doc.pdf"}	repo := &mockDocumentRepo{doc: doc}	require.NoError(t, doc.SetContent("<html></html>", "s3://bucket/tenants/"+tenantID.String()+"/documents/inv.pdf", 123))	doc.DocumentNumber = "INV-TEST-001"	doc.ID = docID	require.NoError(t, err)	doc, err := domain.NewDocument(tenantID, domain.TypeInvoice, sharedDomain.NewID(), 1, "Test Invoice", "en", "invoice:1", userID)	docID := sharedDomain.NewID()	userID := sharedDomain.NewID()	tenantID := sharedDomain.NewID()	ctx := context.Background()func TestSendDocument_SendsEmailAndMarksSent(t *testing.T) {}	return &notificationInterfaces.EmailValidation{Email: email, IsValid: true}, nilfunc (m *mockEmailService) ValidateEmail(ctx context.Context, email string) (*notificationInterfaces.EmailValidation, error) {}	return nil, errors.New("not implemented")func (m *mockEmailService) GetDeliveryStatus(ctx context.Context, messageID string) (*notificationInterfaces.EmailDeliveryStatus, error) {func (m *mockEmailService) LoadEmbeddedTemplates() error                          { return nil }
func (m *mockEmailService) LoadDefaultTemplates() error                          { return nil }func (m *mockEmailService) LoadTemplate(templateID, templateContent string) error { return nil }}	return nil, errors.New("not implemented")func (m *mockEmailService) SendLocalizedTemplatedEmail(ctx context.Context, baseTemplateID string, language string, subject string, to string, data map[string]interface{}) (*notificationInterfaces.EmailResponse, error) {}	return nil, errors.New("not implemented")func (m *mockEmailService) SendTemplatedEmail(ctx context.Context, req notificationInterfaces.TemplatedEmailRequest) (*notificationInterfaces.EmailResponse, error) {}	return nil, errors.New("not implemented")func (m *mockEmailService) SendBulkEmail(ctx context.Context, requests []notificationInterfaces.EmailRequest) ([]*notificationInterfaces.EmailResponse, error) {}	return &notificationInterfaces.EmailResponse{MessageID: "msg-1", Status: "sent", Provider: "test"}, nil	}		return nil, m.sendErr	if m.sendErr != nil {	m.lastReq = req	m.sendCalled = truefunc (m *mockEmailService) SendEmail(ctx context.Context, req notificationInterfaces.EmailRequest) (*notificationInterfaces.EmailResponse, error) {}	sendErr    error	lastReq    notificationInterfaces.EmailRequest	sendCalled booltype mockEmailService struct {}	return nil	s.validatedTenant = tenantID	s.validatedPath = storagePathfunc (s *mockStorageService) ValidateTenantAccess(ctx context.Context, storagePath string, tenantID string) error {}	return &fileInterfaces.FileInfo{Name: "file.pdf"}, nilfunc (s *mockStorageService) GetFileInfo(ctx context.Context, storagePath string) (*fileInterfaces.FileInfo, error) {func (s *mockStorageService) FileExists(ctx context.Context, storagePath string) (bool, error) { return true, nil }func (s *mockStorageService) CopyFile(ctx context.Context, sourcePath, destPath string) error { return nil }}	return s.url, nil	}		return "https://example.invalid/presigned", nil	if s.url == "" {	s.urlExpiry = expiry	s.urlPath = storagePathfunc (s *mockStorageService) GetFileURL(ctx context.Context, storagePath string, expiry time.Duration) (string, error) {func (s *mockStorageService) DeleteFile(ctx context.Context, storagePath string) error { return nil }}	return io.NopCloser(bytes.NewReader(nil)), nilfunc (s *mockStorageService) DownloadFile(ctx context.Context, storagePath string) (io.ReadCloser, error) {}	return nil, errors.New("not implemented")func (s *mockStorageService) UploadFile(ctx context.Context, req fileInterfaces.UploadRequest) (*fileInterfaces.UploadResult, error) {}	url            string	urlExpiry      time.Duration	urlPath        string	validatedTenant string	validatedPath  stringtype mockStorageService struct {}	return 1, nilfunc (r *mockDocumentRepo) GetNextSequence(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType, year int) (int, error) {func (r *mockDocumentRepo) Delete(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) error { return nil }}	return nil, 0, nilfunc (r *mockDocumentRepo) List(ctx context.Context, filter domain.DocumentFilter) ([]*domain.Document, int64, error) {}	return nil, errors.New("not implemented")func (r *mockDocumentRepo) FindByNumber(ctx context.Context, documentNumber string, tenantID sharedDomain.ID) (*domain.Document, error) {}	return r.doc, nil	}		return nil, errors.New("not found")	if r.doc == nil {func (r *mockDocumentRepo) FindByID(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*domain.Document, error) {}	return nil	r.updatedDoc = document	r.updateCalled = true