package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	fileInterfaces "maagi/internal/modules/files/application/interfaces"
	sharedDomain "maagi/internal/shared/domain"
)

// Revisions: each render of a document records what produced its PDF, renders
// once, and a render again adds a revision instead of replacing the PDF.

type revFakePDFEngine struct{ calls int }

func (e *revFakePDFEngine) GeneratePDF(_ context.Context, html string, _ rendering.PDFGenerationOptions) ([]byte, error) {
	e.calls++
	// %PDF magic plus padding: the converter's validation wants a plausible size.
	return append([]byte("%PDF-1.7 "+html), bytes.Repeat([]byte(" "), 2048)...), nil
}
func (e *revFakePDFEngine) ValidatePDF([]byte) error { return nil }
func (e *revFakePDFEngine) Cleanup() error           { return nil }

type revFakeStorage struct{ uploads []string }

func (s *revFakeStorage) UploadFile(_ context.Context, req fileInterfaces.UploadRequest) (*fileInterfaces.UploadResult, error) {
	path := fmt.Sprintf("s3://docs/%d_%s", len(s.uploads)+1, req.FileName)
	s.uploads = append(s.uploads, path)
	return &fileInterfaces.UploadResult{StoragePath: path}, nil
}
func (s *revFakeStorage) DownloadFile(context.Context, string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader(nil)), nil
}
func (s *revFakeStorage) DeleteFile(context.Context, string) error { return nil }
func (s *revFakeStorage) GetFileURL(context.Context, string, time.Duration) (string, error) {
	return "", nil
}
func (s *revFakeStorage) CopyFile(context.Context, string, string) error { return nil }
func (s *revFakeStorage) FileExists(context.Context, string) (bool, error) {
	return true, nil
}
func (s *revFakeStorage) GetFileInfo(context.Context, string) (*fileInterfaces.FileInfo, error) {
	return &fileInterfaces.FileInfo{}, nil
}
func (s *revFakeStorage) ValidateTenantAccess(context.Context, string, string) error { return nil }

type revFakeDocRepo struct {
	mu       sync.Mutex
	created  *domain.Document
	updated  *domain.Document
	existing *domain.Document
}

func (r *revFakeDocRepo) Create(_ context.Context, d *domain.Document) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *d
	r.created = &c
	return nil
}
func (r *revFakeDocRepo) Update(_ context.Context, d *domain.Document) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	c := *d
	r.updated = &c
	return nil
}

// FindByID returns a copy of the latest stored state of the document.
func (r *revFakeDocRepo) FindByID(_ context.Context, id, _ sharedDomain.ID) (*domain.Document, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, d := range []*domain.Document{r.updated, r.created, r.existing} {
		if d != nil && d.ID == id {
			c := *d
			return &c, nil
		}
	}
	return nil, errors.New("not found")
}
func (r *revFakeDocRepo) FindByNumber(context.Context, string, sharedDomain.ID) (*domain.Document, error) {
	return nil, errors.New("not used")
}
func (r *revFakeDocRepo) FindLatestByRelatedEntity(context.Context, sharedDomain.ID, string, domain.DocumentType) (*domain.Document, error) {
	return r.existing, nil
}
func (r *revFakeDocRepo) List(context.Context, domain.DocumentFilter) ([]*domain.Document, int64, error) {
	return nil, 0, nil
}
func (r *revFakeDocRepo) Delete(context.Context, sharedDomain.ID, sharedDomain.ID) error { return nil }
func (r *revFakeDocRepo) GetNextSequence(context.Context, sharedDomain.ID, domain.DocumentType, int, string, string) (int, error) {
	return 7, nil
}

type revFakeTemplateRepo struct{ tmpl *domain.Template }

func (r *revFakeTemplateRepo) Create(context.Context, *domain.Template) error { return nil }
func (r *revFakeTemplateRepo) Update(context.Context, *domain.Template) error { return nil }
func (r *revFakeTemplateRepo) FindByID(context.Context, sharedDomain.ID, sharedDomain.ID) (*domain.Template, error) {
	return r.tmpl, nil
}
func (r *revFakeTemplateRepo) List(context.Context, domain.TemplateFilter) ([]*domain.Template, int64, error) {
	return nil, 0, nil
}
func (r *revFakeTemplateRepo) GetDefault(context.Context, sharedDomain.ID, domain.DocumentType) (*domain.Template, error) {
	return r.tmpl, nil
}
func (r *revFakeTemplateRepo) GetByVariant(context.Context, sharedDomain.ID, domain.DocumentType, string) (*domain.Template, error) {
	return r.tmpl, nil
}
func (r *revFakeTemplateRepo) SetAsDefault(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID) error {
	return nil
}
func (r *revFakeTemplateRepo) Delete(context.Context, sharedDomain.ID, sharedDomain.ID) error {
	return nil
}

type revFakeBrandRepo struct{ settings *domain.BrandSettings }

func (r *revFakeBrandRepo) Create(context.Context, *domain.BrandSettings) error { return nil }
func (r *revFakeBrandRepo) Update(context.Context, *domain.BrandSettings) error { return nil }
func (r *revFakeBrandRepo) FindByTenantID(context.Context, sharedDomain.ID) (*domain.BrandSettings, error) {
	return r.settings, nil
}
func (r *revFakeBrandRepo) Delete(context.Context, sharedDomain.ID) error { return nil }

type revFakeRevisionRepo struct {
	mu   sync.Mutex
	revs []*domain.DocumentRevision
}

func (r *revFakeRevisionRepo) Create(_ context.Context, rev *domain.DocumentRevision) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.revs {
		if e.DocumentID == rev.DocumentID && e.Revision == rev.Revision {
			return errors.New("duplicate revision")
		}
	}
	c := *rev
	r.revs = append(r.revs, &c)
	return nil
}
func (r *revFakeRevisionRepo) ListByDocument(_ context.Context, _, documentID sharedDomain.ID) ([]*domain.DocumentRevision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domain.DocumentRevision
	for i := len(r.revs) - 1; i >= 0; i-- {
		if r.revs[i].DocumentID == documentID {
			c := *r.revs[i]
			out = append(out, &c)
		}
	}
	return out, nil
}
func (r *revFakeRevisionRepo) Get(_ context.Context, _, id sharedDomain.ID) (*domain.DocumentRevision, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, e := range r.revs {
		if e.ID == id {
			c := *e
			return &c, nil
		}
	}
	return nil, nil
}
func (r *revFakeRevisionRepo) Finish(_ context.Context, rev *domain.DocumentRevision) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, e := range r.revs {
		if e.ID == rev.ID {
			if e.Status != domain.RevisionRendering {
				return false, nil
			}
			c := *rev
			r.revs[i] = &c
			return true, nil
		}
	}
	return false, nil
}

// all returns the recorded revisions, oldest first.
func (r *revFakeRevisionRepo) all() []*domain.DocumentRevision {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domain.DocumentRevision, len(r.revs))
	for i, e := range r.revs {
		c := *e
		out[i] = &c
	}
	return out
}
func (r *revFakeRevisionRepo) Latest(ctx context.Context, tenantID, documentID sharedDomain.ID) (*domain.DocumentRevision, error) {
	list, _ := r.ListByDocument(ctx, tenantID, documentID)
	if len(list) == 0 {
		return nil, nil
	}
	return list[0], nil
}

type revFixture struct {
	svc       *DocumentGenerationService
	engine    *revFakePDFEngine
	storage   *revFakeStorage
	docs      *revFakeDocRepo
	revisions *revFakeRevisionRepo
	tmpl      *domain.Template
	version   *domain.TemplateVersion
	tenantID  sharedDomain.ID
	brand     *domain.BrandSettings
}

func newRevFixture(t *testing.T) *revFixture {
	t.Helper()
	tenantID := sharedDomain.NewID()
	tmplID, versionID := sharedDomain.NewID(), sharedDomain.NewID()
	f := &revFixture{
		engine:    &revFakePDFEngine{},
		storage:   &revFakeStorage{},
		docs:      &revFakeDocRepo{},
		revisions: &revFakeRevisionRepo{},
		tenantID:  tenantID,
		tmpl:      &domain.Template{ID: tmplID, TenantID: tenantID, CurrentVersionID: &versionID},
		version: &domain.TemplateVersion{
			ID: versionID, TemplateID: tmplID, VersionNumber: 3, Status: domain.VersionPublished,
			HTMLTemplate: "<p>Rent {{data.amount}} for {{data.period}}</p>",
		},
		brand: domain.NewBrandSettings(tenantID),
	}
	versions := newMockVersionRepo()
	versions.versions[versionID.String()] = f.version
	logger := &mockLogger{}
	f.svc = NewDocumentGenerationService(f.docs, &revFakeTemplateRepo{tmpl: f.tmpl}, versions,
		&revFakeBrandRepo{settings: f.brand}, rendering.NewRenderingServiceWithEngine(f.engine, logger),
		f.storage, "docs", logger)
	f.svc.SetRevisionRepository(f.revisions)
	return f
}

func (f *revFixture) request(data map[string]interface{}) GenerateDocumentRequest {
	return GenerateDocumentRequest{
		TenantID:      f.tenantID,
		DocumentType:  domain.TypeInvoice,
		Title:         "Rent notice",
		Language:      "fr",
		Data:          data,
		RelatedEntity: "rental_invoice:" + sharedDomain.NewID().String(),
		GeneratedBy:   sharedDomain.NewID(),
	}
}

func TestGenerateDocument_RendersOnceAndRecordsFirstRevision(t *testing.T) {
	f := newRevFixture(t)
	req := f.request(map[string]interface{}{"amount": "150 000", "period": "2026-12"})

	resp, err := f.svc.GenerateDocument(context.Background(), req)
	require.NoError(t, err)

	assert.Equal(t, 1, f.engine.calls, "one PDF render per generation")
	require.Len(t, f.storage.uploads, 1)
	assert.Contains(t, resp.HTMLPreview, "Rent 150 000 for 2026-12", "the stored HTML is the HTML the PDF was made from")

	require.Len(t, f.revisions.revs, 1)
	rev := f.revisions.revs[0]
	assert.Equal(t, 1, rev.Revision)
	assert.Equal(t, domain.RevisionFirstIssue, rev.Reason)
	assert.Equal(t, domain.RevisionReady, rev.Status)
	assert.Equal(t, resp.Document.ID, rev.DocumentID)
	assert.Equal(t, f.version.ID, *rev.TemplateVersionID)
	assert.Equal(t, 3, rev.TemplateVersion)
	assert.Equal(t, domain.TemplateEngineHTML, rev.Engine)
	assert.Equal(t, resp.PDFPath, rev.PDFPath)
	assert.Len(t, rev.PDFSHA256, 64)
	assert.NotEmpty(t, rev.BrandingHash)
	assert.Equal(t, req.GeneratedBy, *rev.CreatedBy)

	var input renderInput
	require.NoError(t, json.Unmarshal(rev.RenderInput, &input))
	assert.Equal(t, "150 000", input.Data["amount"])
	assert.Equal(t, "fr", input.Language)
	assert.Equal(t, resp.Document.DocumentNumber, input.Metadata["document_number"])

	assert.Equal(t, 1, f.docs.created.CurrentRevision)
}

func TestGenerateDocument_ReplaceExisting_AddsRevisionAndKeepsEarlierPDF(t *testing.T) {
	f := newRevFixture(t)
	first, err := f.svc.GenerateDocument(context.Background(), f.request(map[string]interface{}{"amount": "100", "period": "2026-11"}))
	require.NoError(t, err)
	doc := first.Document
	require.NoError(t, doc.MarkAsSent())
	f.docs.existing = doc

	req := f.request(map[string]interface{}{"amount": "120", "period": "2026-11"})
	req.RelatedEntity = doc.RelatedEntity
	req.ReplaceExisting = true
	second, err := f.svc.GenerateDocument(context.Background(), req)
	require.NoError(t, err)

	require.Len(t, f.revisions.revs, 2)
	assert.Equal(t, 2, f.revisions.revs[1].Revision)
	assert.Equal(t, domain.RevisionRegenerate, f.revisions.revs[1].Reason)
	assert.NotEqual(t, f.revisions.revs[0].PDFPath, f.revisions.revs[1].PDFPath, "the earlier PDF is kept under its own key")
	assert.Equal(t, 2, second.Document.CurrentRevision)
	assert.Equal(t, doc.DocumentNumber, second.Document.DocumentNumber)
	assert.Equal(t, domain.StatusSent, f.docs.updated.Status, "a sent document stays sent")
}

func TestGenerateDocument_ReplaceExisting_RecordsPDFIssuedBeforeRevisions(t *testing.T) {
	f := newRevFixture(t)
	legacy, err := domain.NewDocument(f.tenantID, domain.TypeInvoice, f.tmpl.ID, 2, "Rent notice", "fr", "rental_invoice:x", sharedDomain.NewID())
	require.NoError(t, err)
	legacy.DocumentNumber = "AVIS-2026-0001"
	require.NoError(t, legacy.SetContent("<p>old</p>", "s3://docs/old.pdf", 4096))
	f.docs.existing = legacy

	req := f.request(map[string]interface{}{"amount": "1", "period": "2026-10"})
	req.RelatedEntity = legacy.RelatedEntity
	req.ReplaceExisting = true
	_, err = f.svc.GenerateDocument(context.Background(), req)
	require.NoError(t, err)

	require.Len(t, f.revisions.revs, 2)
	old, next := f.revisions.revs[0], f.revisions.revs[1]
	assert.Equal(t, 1, old.Revision)
	assert.Equal(t, domain.RevisionExisting, old.Reason)
	assert.Equal(t, "s3://docs/old.pdf", old.PDFPath)
	assert.Equal(t, 2, old.TemplateVersion)
	assert.Empty(t, old.RenderInput)
	assert.Equal(t, 2, next.Revision)
	assert.Equal(t, 2, legacy.CurrentRevision)
}

func TestRegenerateDocument_UsesRecordedInput(t *testing.T) {
	f := newRevFixture(t)
	first, err := f.svc.GenerateDocument(context.Background(), f.request(map[string]interface{}{"amount": "300", "period": "2026-09"}))
	require.NoError(t, err)
	f.docs.existing = first.Document

	resp, err := f.svc.RegenerateDocument(context.Background(), first.Document.ID, f.tenantID)
	require.NoError(t, err)

	assert.Contains(t, resp.HTMLPreview, "Rent 300 for 2026-09", "regenerated from the data the first render recorded")
	require.Len(t, f.revisions.revs, 2)
	assert.Equal(t, domain.RevisionRegenerate, f.revisions.revs[1].Reason)
}

func TestRegenerateDocument_WithoutRecordedInput(t *testing.T) {
	f := newRevFixture(t)
	legacy, err := domain.NewDocument(f.tenantID, domain.TypeInvoice, f.tmpl.ID, 1, "Old", "fr", "", sharedDomain.NewID())
	require.NoError(t, err)
	require.NoError(t, legacy.SetContent("<p>old</p>", "s3://docs/old.pdf", 10))
	f.docs.existing = legacy

	_, err = f.svc.RegenerateDocument(context.Background(), legacy.ID, f.tenantID)
	assert.ErrorIs(t, err, domain.ErrRegenerateNeedsInput)
	assert.Zero(t, f.engine.calls)
	assert.Empty(t, f.revisions.revs)
}

func TestRenderInput_KeepsBrandingStoragePathsNotEmbeddedImages(t *testing.T) {
	f := newRevFixture(t)
	f.brand.LogoURL = "s3://docs/logo.png"
	_, err := f.svc.GenerateDocument(context.Background(), f.request(map[string]interface{}{"amount": "1", "period": "x"}))
	require.NoError(t, err)

	input := string(f.revisions.revs[0].RenderInput)
	assert.Contains(t, input, "s3://docs/logo.png")
	assert.False(t, strings.Contains(input, "data:image"), "embedded images are not stored in the input")
}
