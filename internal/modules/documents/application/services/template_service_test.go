package services

import (
	"context"
	"testing"
	"time"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// --- Mock Logger ---

type mockLogger struct{}

func (m *mockLogger) Debug(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Info(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Warn(msg string, fields ...sharedDomain.Field)  {}
func (m *mockLogger) Error(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) Fatal(msg string, fields ...sharedDomain.Field) {}
func (m *mockLogger) With(fields ...sharedDomain.Field) sharedDomain.Logger {
	return m
}

// --- Mock TemplateRepository ---

type mockTemplateRepo struct {
	templates map[string]*domain.Template
	// track calls
	updatedTemplates []*domain.Template
}

func newMockTemplateRepo() *mockTemplateRepo {
	return &mockTemplateRepo{
		templates: make(map[string]*domain.Template),
	}
}

func (r *mockTemplateRepo) Create(ctx context.Context, template *domain.Template) error {
	r.templates[template.ID.String()] = template
	return nil
}

func (r *mockTemplateRepo) Update(ctx context.Context, template *domain.Template) error {
	r.templates[template.ID.String()] = template
	r.updatedTemplates = append(r.updatedTemplates, template)
	return nil
}

func (r *mockTemplateRepo) FindByID(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) (*domain.Template, error) {
	t, ok := r.templates[id.String()]
	if !ok {
		return nil, sharedDomain.NewNotFoundError("template", id.String())
	}
	return t, nil
}

func (r *mockTemplateRepo) List(ctx context.Context, filter domain.TemplateFilter) ([]*domain.Template, int64, error) {
	return nil, 0, nil
}

func (r *mockTemplateRepo) GetDefault(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType) (*domain.Template, error) {
	return nil, sharedDomain.NewNotFoundError("template", string(documentType))
}

func (r *mockTemplateRepo) GetByVariant(ctx context.Context, tenantID sharedDomain.ID, documentType domain.DocumentType, variant string) (*domain.Template, error) {
	return nil, sharedDomain.NewNotFoundError("template", string(documentType)+"/"+variant)
}

func (r *mockTemplateRepo) SetAsDefault(ctx context.Context, templateID sharedDomain.ID, tenantID sharedDomain.ID, updatedBy sharedDomain.ID) error {
	return nil
}

func (r *mockTemplateRepo) Delete(ctx context.Context, id sharedDomain.ID, tenantID sharedDomain.ID) error {
	delete(r.templates, id.String())
	return nil
}

// --- Mock TemplateVersionRepository ---

type mockVersionRepo struct {
	versions map[string]*domain.TemplateVersion
}

func newMockVersionRepo() *mockVersionRepo {
	return &mockVersionRepo{
		versions: make(map[string]*domain.TemplateVersion),
	}
}

func (r *mockVersionRepo) Create(ctx context.Context, version *domain.TemplateVersion) error {
	r.versions[version.ID.String()] = version
	return nil
}

func (r *mockVersionRepo) Update(ctx context.Context, version *domain.TemplateVersion) error {
	r.versions[version.ID.String()] = version
	return nil
}

func (r *mockVersionRepo) FindByID(ctx context.Context, id sharedDomain.ID) (*domain.TemplateVersion, error) {
	v, ok := r.versions[id.String()]
	if !ok {
		return nil, sharedDomain.NewNotFoundError("version", id.String())
	}
	return v, nil
}

func (r *mockVersionRepo) FindByTemplateID(ctx context.Context, templateID sharedDomain.ID) ([]*domain.TemplateVersion, error) {
	var result []*domain.TemplateVersion
	for _, v := range r.versions {
		if v.TemplateID == templateID {
			result = append(result, v)
		}
	}
	return result, nil
}

func (r *mockVersionRepo) FindByTemplateAndVersion(ctx context.Context, templateID sharedDomain.ID, versionNumber int) (*domain.TemplateVersion, error) {
	for _, v := range r.versions {
		if v.TemplateID == templateID && v.VersionNumber == versionNumber {
			return v, nil
		}
	}
	return nil, sharedDomain.NewNotFoundError("version", "not found")
}

func (r *mockVersionRepo) GetLatestPublished(ctx context.Context, templateID sharedDomain.ID) (*domain.TemplateVersion, error) {
	var latest *domain.TemplateVersion
	for _, v := range r.versions {
		if v.TemplateID == templateID && v.Status == domain.VersionPublished {
			if latest == nil || v.VersionNumber > latest.VersionNumber {
				latest = v
			}
		}
	}
	if latest == nil {
		return nil, sharedDomain.NewNotFoundError("version", templateID.String())
	}
	return latest, nil
}

func (r *mockVersionRepo) Delete(ctx context.Context, id sharedDomain.ID) error {
	delete(r.versions, id.String())
	return nil
}

// --- Test helpers ---

func makeTenantTemplate(t *testing.T, tenantID sharedDomain.ID) (*domain.Template, sharedDomain.ID) {
	t.Helper()
	createdBy := sharedDomain.NewID()
	tmpl, err := domain.NewTemplate(tenantID, domain.TypeInvoice, "Test Template", "desc", false, createdBy)
	if err != nil {
		t.Fatalf("failed to create template: %v", err)
	}
	return tmpl, createdBy
}

func makePublishedVersion(templateID sharedDomain.ID, versionNumber int) *domain.TemplateVersion {
	now := time.Now()
	createdBy := sharedDomain.NewID()
	v := &domain.TemplateVersion{
		ID:            sharedDomain.NewID(),
		TemplateID:    templateID,
		VersionNumber: versionNumber,
		HTMLTemplate:  "<p>v{{ versionNumber }}</p>",
		Status:        domain.VersionPublished,
		PublishedAt:   &now,
		PublishedBy:   createdBy,
		CreatedAt:     now,
		CreatedBy:     createdBy,
	}
	return v
}

func makeDraftVersion(templateID sharedDomain.ID, versionNumber int) *domain.TemplateVersion {
	now := time.Now()
	createdBy := sharedDomain.NewID()
	return &domain.TemplateVersion{
		ID:            sharedDomain.NewID(),
		TemplateID:    templateID,
		VersionNumber: versionNumber,
		HTMLTemplate:  "<p>draft</p>",
		Status:        domain.VersionDraft,
		CreatedAt:     now,
		CreatedBy:     createdBy,
	}
}

// --- Tests ---

// TestSetActiveVersion_HappyPath: sets active version correctly
func TestSetActiveVersion_HappyPath(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	templateRepo := newMockTemplateRepo()
	versionRepo := newMockVersionRepo()
	svc := NewTemplateService(templateRepo, versionRepo, &mockLogger{})

	tmpl, _ := makeTenantTemplate(t, tenantID)
	templateRepo.templates[tmpl.ID.String()] = tmpl

	v := makePublishedVersion(tmpl.ID, 1)
	versionRepo.versions[v.ID.String()] = v

	err := svc.SetActiveVersion(ctx, tmpl.ID, v.ID, tenantID, userID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	updated := templateRepo.templates[tmpl.ID.String()]
	if updated.CurrentVersionID == nil {
		t.Fatal("expected CurrentVersionID to be set")
	}
	if *updated.CurrentVersionID != v.ID {
		t.Errorf("expected CurrentVersionID %s, got %s", v.ID, *updated.CurrentVersionID)
	}
	if updated.VersionNumber != v.VersionNumber {
		t.Errorf("expected VersionNumber %d, got %d", v.VersionNumber, updated.VersionNumber)
	}
}

// TestSetActiveVersion_RejectsSystemTemplate: system templates cannot be modified
func TestSetActiveVersion_RejectsSystemTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	templateRepo := newMockTemplateRepo()
	versionRepo := newMockVersionRepo()
	svc := NewTemplateService(templateRepo, versionRepo, &mockLogger{})

	// Build a system template manually (NewTemplate validates tenantID so we set it directly)
	tmpl := &domain.Template{
		ID:               sharedDomain.NewID(),
		TenantID:         tenantID,
		DocumentType:     domain.TypeInvoice,
		Name:             "System Template",
		IsSystemTemplate: true,
		IsActive:         true,
	}
	templateRepo.templates[tmpl.ID.String()] = tmpl

	v := makePublishedVersion(tmpl.ID, 1)
	versionRepo.versions[v.ID.String()] = v

	err := svc.SetActiveVersion(ctx, tmpl.ID, v.ID, tenantID, userID)
	if err == nil {
		t.Fatal("expected error for system template, got nil")
	}
}

// TestSetActiveVersion_RejectsVersionFromDifferentTemplate
func TestSetActiveVersion_RejectsVersionFromDifferentTemplate(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	templateRepo := newMockTemplateRepo()
	versionRepo := newMockVersionRepo()
	svc := NewTemplateService(templateRepo, versionRepo, &mockLogger{})

	tmpl, _ := makeTenantTemplate(t, tenantID)
	templateRepo.templates[tmpl.ID.String()] = tmpl

	// Version belongs to a different template
	otherTemplateID := sharedDomain.NewID()
	v := makePublishedVersion(otherTemplateID, 1)
	versionRepo.versions[v.ID.String()] = v

	err := svc.SetActiveVersion(ctx, tmpl.ID, v.ID, tenantID, userID)
	if err == nil {
		t.Fatal("expected error for version from different template, got nil")
	}
}

// TestSetActiveVersion_RejectsUnpublishedVersion
func TestSetActiveVersion_RejectsUnpublishedVersion(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	templateRepo := newMockTemplateRepo()
	versionRepo := newMockVersionRepo()
	svc := NewTemplateService(templateRepo, versionRepo, &mockLogger{})

	tmpl, _ := makeTenantTemplate(t, tenantID)
	templateRepo.templates[tmpl.ID.String()] = tmpl

	draft := makeDraftVersion(tmpl.ID, 1)
	versionRepo.versions[draft.ID.String()] = draft

	err := svc.SetActiveVersion(ctx, tmpl.ID, draft.ID, tenantID, userID)
	if err == nil {
		t.Fatal("expected error for unpublished version, got nil")
	}
}

// TestRollbackTemplate_RePointsToTargetVersion: rollback re-points CurrentVersionID to target, no new version
func TestRollbackTemplate_RePointsToTargetVersion(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	templateRepo := newMockTemplateRepo()
	versionRepo := newMockVersionRepo()
	svc := NewTemplateService(templateRepo, versionRepo, &mockLogger{})

	tmpl, _ := makeTenantTemplate(t, tenantID)

	v1 := makePublishedVersion(tmpl.ID, 1)
	v2 := makePublishedVersion(tmpl.ID, 2)

	// Set current version to v2
	tmpl.CurrentVersionID = &v2.ID
	tmpl.VersionNumber = 2

	templateRepo.templates[tmpl.ID.String()] = tmpl
	versionRepo.versions[v1.ID.String()] = v1
	versionRepo.versions[v2.ID.String()] = v2

	// Rollback to v1 specifically
	result, err := svc.RollbackTemplate(ctx, tmpl.ID, tenantID, &v1.ID, userID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result.ID != v1.ID {
		t.Errorf("expected returned version ID %s, got %s", v1.ID, result.ID)
	}

	updated := templateRepo.templates[tmpl.ID.String()]
	if updated.CurrentVersionID == nil || *updated.CurrentVersionID != v1.ID {
		t.Errorf("expected CurrentVersionID %s after rollback", v1.ID)
	}

	// Verify no new version was created — total versions should still be 2
	all, _ := versionRepo.FindByTemplateID(ctx, tmpl.ID)
	if len(all) != 2 {
		t.Errorf("expected 2 versions after rollback (no new version created), got %d", len(all))
	}
}

// TestPublishVersion_UsesSetActiveVersionWithCorrectVersionNumber
func TestPublishVersion_UsesSetActiveVersionWithCorrectVersionNumber(t *testing.T) {
	ctx := context.Background()
	tenantID := sharedDomain.NewID()
	userID := sharedDomain.NewID()

	templateRepo := newMockTemplateRepo()
	versionRepo := newMockVersionRepo()
	svc := NewTemplateService(templateRepo, versionRepo, &mockLogger{})

	tmpl, _ := makeTenantTemplate(t, tenantID)
	templateRepo.templates[tmpl.ID.String()] = tmpl

	// Create a draft version with version number 3
	draft := makeDraftVersion(tmpl.ID, 3)
	versionRepo.versions[draft.ID.String()] = draft

	err := svc.PublishVersion(ctx, draft.ID, tenantID, userID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify the template's VersionNumber was set to 3 (not incremented blindly)
	updated := templateRepo.templates[tmpl.ID.String()]
	if updated.VersionNumber != 3 {
		t.Errorf("expected VersionNumber 3, got %d", updated.VersionNumber)
	}
	if updated.CurrentVersionID == nil || *updated.CurrentVersionID != draft.ID {
		t.Errorf("expected CurrentVersionID %s", draft.ID)
	}

	// Verify the version was published
	publishedVersion := versionRepo.versions[draft.ID.String()]
	if publishedVersion.Status != domain.VersionPublished {
		t.Errorf("expected version status published, got %s", publishedVersion.Status)
	}
}
