package services_test

import (
	"context"
	"errors"
	"testing"

	docServices "maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockTemplateRepo tracks which method was called last so tests can assert routing.
type mockTemplateRepo struct {
	// canned responses
	findByIDResult    *domain.Template
	findByIDErr       error
	getDefaultResult  *domain.Template
	getDefaultErr     error
	getByVariantResult map[string]*domain.Template // keyed by variant
	getByVariantErr    map[string]error

	// call recording
	findByIDCalled    bool
	getDefaultCalled  bool
	getByVariantCalls []string // variants requested in order
}

func (r *mockTemplateRepo) Create(_ context.Context, _ *domain.Template) error { return nil }
func (r *mockTemplateRepo) Update(_ context.Context, _ *domain.Template) error { return nil }

func (r *mockTemplateRepo) FindByID(_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID) (*domain.Template, error) {
	r.findByIDCalled = true
	return r.findByIDResult, r.findByIDErr
}

func (r *mockTemplateRepo) List(_ context.Context, _ domain.TemplateFilter) ([]*domain.Template, int64, error) {
	return nil, 0, nil
}

func (r *mockTemplateRepo) GetDefault(_ context.Context, _ sharedDomain.ID, _ domain.DocumentType) (*domain.Template, error) {
	r.getDefaultCalled = true
	return r.getDefaultResult, r.getDefaultErr
}

func (r *mockTemplateRepo) GetByVariant(_ context.Context, _ sharedDomain.ID, _ domain.DocumentType, variant string) (*domain.Template, error) {
	r.getByVariantCalls = append(r.getByVariantCalls, variant)
	if r.getByVariantErr != nil {
		if err, ok := r.getByVariantErr[variant]; ok {
			return nil, err
		}
	}
	if r.getByVariantResult != nil {
		if tmpl, ok := r.getByVariantResult[variant]; ok {
			return tmpl, nil
		}
	}
	return nil, errors.New("variant not found")
}

func (r *mockTemplateRepo) SetAsDefault(_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID, _ sharedDomain.ID) error {
	return nil
}

func (r *mockTemplateRepo) Delete(_ context.Context, _ sharedDomain.ID, _ sharedDomain.ID) error {
	return nil
}

// mockBrandSettingsRepo returns a configurable brand settings record.
type mockBrandSettingsRepo struct {
	result *domain.BrandSettings
	err    error
}

func (r *mockBrandSettingsRepo) Create(_ context.Context, _ *domain.BrandSettings) error { return nil }
func (r *mockBrandSettingsRepo) Update(_ context.Context, _ *domain.BrandSettings) error { return nil }
func (r *mockBrandSettingsRepo) FindByTenantID(_ context.Context, _ sharedDomain.ID) (*domain.BrandSettings, error) {
	return r.result, r.err
}
func (r *mockBrandSettingsRepo) Delete(_ context.Context, _ sharedDomain.ID) error { return nil }

// newTestTemplate is a minimal valid Template for use in test return values.
func newTestTemplate(docType domain.DocumentType, variant string) *domain.Template {
	return &domain.Template{
		ID:           sharedDomain.NewID(),
		DocumentType: docType,
		Name:         "test-" + variant,
		Variant:      variant,
		IsActive:     true,
	}
}

// newTestBrandSettings builds a BrandSettings with optional stamp URL.
func newTestBrandSettings(tenantID sharedDomain.ID, stampURL string) *domain.BrandSettings {
	bs := domain.NewBrandSettings(tenantID)
	bs.StampURL = stampURL
	return bs
}

// buildService constructs a DocumentGenerationService wired with only the repos
// needed for getTemplate tests (no rendering/storage).
func buildService(tRepo domain.TemplateRepository, bRepo domain.BrandSettingsRepository) *docServices.DocumentGenerationService {
	// docRepo and versionRepo are not exercised in getTemplate tests; pass nil-safe mocks.
	return docServices.NewDocumentGenerationService(
		&mockDocumentRepo{},
		tRepo,
		nil,
		bRepo,
		nil,
		&mockStorageService{},
		"",
		&noopLogger{},
	)
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestGetTemplate_ExplicitTemplateID(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	tmplID := sharedDomain.NewID()

	expected := newTestTemplate(domain.TypeReceipt, "default")
	expected.ID = tmplID

	tRepo := &mockTemplateRepo{findByIDResult: expected}
	svc := buildService(tRepo, &mockBrandSettingsRepo{})

	// When TemplateID is set, FindByID must be called regardless of Variant or
	// document type — no other repo method should be touched.
	got, err := docServices.ExportGetTemplate(svc, ctx, docServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: domain.TypeReceipt,
		TemplateID:   &tmplID,
		Variant:      "stamped", // should be ignored when TemplateID is set
		Language:     "en",
		Data:         map[string]interface{}{},
		GeneratedBy:  sharedDomain.NewID(),
	})

	require.NoError(t, err)
	assert.Equal(t, tmplID, got.ID)
	assert.True(t, tRepo.findByIDCalled, "FindByID should have been called")
	assert.False(t, tRepo.getDefaultCalled, "GetDefault must not be called when TemplateID provided")
	assert.Empty(t, tRepo.getByVariantCalls, "GetByVariant must not be called when TemplateID provided")
}

func TestGetTemplate_ExplicitVariant(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	stampedTmpl := newTestTemplate(domain.TypeInvoice, "stamped")

	tRepo := &mockTemplateRepo{
		getByVariantResult: map[string]*domain.Template{
			"stamped": stampedTmpl,
		},
	}
	svc := buildService(tRepo, &mockBrandSettingsRepo{})

	got, err := docServices.ExportGetTemplate(svc, ctx, docServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: domain.TypeInvoice,
		Variant:      "stamped",
		Language:     "en",
		Data:         map[string]interface{}{},
		GeneratedBy:  sharedDomain.NewID(),
	})

	require.NoError(t, err)
	assert.Equal(t, stampedTmpl.ID, got.ID)
	assert.Contains(t, tRepo.getByVariantCalls, "stamped")
	assert.False(t, tRepo.getDefaultCalled, "GetDefault must not be called when variant resolves")
}

func TestGetTemplate_StampAutoDetect(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	stampedTmpl := newTestTemplate(domain.TypeReceipt, "stamped")

	tRepo := &mockTemplateRepo{
		getByVariantResult: map[string]*domain.Template{
			"stamped": stampedTmpl,
		},
	}
	bRepo := &mockBrandSettingsRepo{
		result: newTestBrandSettings(tenantID, "tenants/abc/stamp.png"),
	}
	svc := buildService(tRepo, bRepo)

	got, err := docServices.ExportGetTemplate(svc, ctx, docServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: domain.TypeReceipt,
		Language:     "en",
		Data:         map[string]interface{}{},
		GeneratedBy:  sharedDomain.NewID(),
	})

	require.NoError(t, err)
	assert.Equal(t, stampedTmpl.ID, got.ID, "should have selected stamped template")
	assert.Contains(t, tRepo.getByVariantCalls, "stamped")
	assert.False(t, tRepo.getDefaultCalled, "GetDefault must not be called when stamped variant found")
}

func TestGetTemplate_DefaultFallback(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	defaultTmpl := newTestTemplate(domain.TypeReceipt, "default")

	tRepo := &mockTemplateRepo{
		getDefaultResult: defaultTmpl,
		// No variant results configured — GetByVariant will return error
	}
	bRepo := &mockBrandSettingsRepo{
		// No stamp configured
		result: newTestBrandSettings(tenantID, ""),
	}
	svc := buildService(tRepo, bRepo)

	got, err := docServices.ExportGetTemplate(svc, ctx, docServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: domain.TypeReceipt,
		Language:     "en",
		Data:         map[string]interface{}{},
		GeneratedBy:  sharedDomain.NewID(),
	})

	require.NoError(t, err)
	assert.Equal(t, defaultTmpl.ID, got.ID, "should have fallen back to default template")
	assert.True(t, tRepo.getDefaultCalled, "GetDefault should have been called")
}

func TestGetTemplate_StampAutoDetect_NoStampedVariant_FallsBackToDefault(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()

	defaultTmpl := newTestTemplate(domain.TypeReceipt, "default")

	tRepo := &mockTemplateRepo{
		// GetByVariant("stamped") will return error (not found)
		getDefaultResult: defaultTmpl,
	}
	bRepo := &mockBrandSettingsRepo{
		// Stamp IS configured but no stamped template exists
		result: newTestBrandSettings(tenantID, "tenants/abc/stamp.png"),
	}
	svc := buildService(tRepo, bRepo)

	got, err := docServices.ExportGetTemplate(svc, ctx, docServices.GenerateDocumentRequest{
		TenantID:     tenantID,
		DocumentType: domain.TypeReceipt,
		Language:     "en",
		Data:         map[string]interface{}{},
		GeneratedBy:  sharedDomain.NewID(),
	})

	require.NoError(t, err)
	assert.Equal(t, defaultTmpl.ID, got.ID, "should fall back to default when stamped variant not found")
	assert.Contains(t, tRepo.getByVariantCalls, "stamped", "should have attempted stamped variant")
	assert.True(t, tRepo.getDefaultCalled, "should fall through to GetDefault")
}
