package queries

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	sharedDomain "maagi/internal/shared/domain"
)

// GetTemplateQuery represents a query to get a single template
type GetTemplateQuery struct {
	TemplateID sharedDomain.ID
	TenantID   sharedDomain.ID
}

// GetTemplateQueryHandler handles template retrieval queries
type GetTemplateQueryHandler struct {
	templateRepo domain.TemplateRepository
	logger       sharedDomain.Logger
}

// NewGetTemplateQueryHandler creates a new handler
func NewGetTemplateQueryHandler(
	templateRepo domain.TemplateRepository,
	logger sharedDomain.Logger,
) *GetTemplateQueryHandler {
	return &GetTemplateQueryHandler{
		templateRepo: templateRepo,
		logger:       logger,
	}
}

// Handle executes the get template query
func (h *GetTemplateQueryHandler) Handle(ctx context.Context, query GetTemplateQuery) (*domain.Template, error) {
	if query.TemplateID.IsEmpty() || query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("template_id and tenant_id are required")
	}

	template, err := h.templateRepo.FindByID(ctx, query.TemplateID, query.TenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	return template, nil
}

// ListTemplatesQuery represents a query to list templates with filtering
type ListTemplatesQuery struct {
	TenantID     sharedDomain.ID
	DocumentType *domain.DocumentType
	Category     *string
	IsActive     *bool
	IsDefault    *bool
	SearchQuery  *string
	Limit        int
	Offset       int
	SortBy       string
	SortOrder    string
}

// ListTemplatesResult represents the result of a list templates query
type ListTemplatesResult struct {
	Templates  []*domain.Template
	TotalCount int64
	Limit      int
	Offset     int
}

// ListTemplatesQueryHandler handles template listing queries
type ListTemplatesQueryHandler struct {
	templateRepo domain.TemplateRepository
	logger       sharedDomain.Logger
}

// NewListTemplatesQueryHandler creates a new handler
func NewListTemplatesQueryHandler(
	templateRepo domain.TemplateRepository,
	logger sharedDomain.Logger,
) *ListTemplatesQueryHandler {
	return &ListTemplatesQueryHandler{
		templateRepo: templateRepo,
		logger:       logger,
	}
}

// Handle executes the list templates query
func (h *ListTemplatesQueryHandler) Handle(ctx context.Context, query ListTemplatesQuery) (*ListTemplatesResult, error) {
	if query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant_id is required")
	}

	// Set defaults
	if query.Limit <= 0 {
		query.Limit = 20
	}
	if query.Limit > 100 {
		query.Limit = 100
	}
	if query.SortBy == "" {
		query.SortBy = "name"
	}
	if query.SortOrder == "" {
		query.SortOrder = "ASC"
	}

	// Build filter
	filter := domain.TemplateFilter{
		TenantID:     query.TenantID,
		DocumentType: query.DocumentType,
		Category:     query.Category,
		IsActive:     query.IsActive,
		IsDefault:    query.IsDefault,
		SearchQuery:  query.SearchQuery,
		Limit:        query.Limit,
		Offset:       query.Offset,
		SortBy:       query.SortBy,
		SortOrder:    query.SortOrder,
	}

	// Execute query
	templates, totalCount, err := h.templateRepo.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return &ListTemplatesResult{
		Templates:  templates,
		TotalCount: totalCount,
		Limit:      query.Limit,
		Offset:     query.Offset,
	}, nil
}

// GetTemplateVersionQuery represents a query to get a template version
type GetTemplateVersionQuery struct {
	VersionID sharedDomain.ID
}

// GetTemplateVersionQueryHandler handles template version retrieval queries
type GetTemplateVersionQueryHandler struct {
	versionRepo domain.TemplateVersionRepository
	logger      sharedDomain.Logger
}

// NewGetTemplateVersionQueryHandler creates a new handler
func NewGetTemplateVersionQueryHandler(
	versionRepo domain.TemplateVersionRepository,
	logger sharedDomain.Logger,
) *GetTemplateVersionQueryHandler {
	return &GetTemplateVersionQueryHandler{
		versionRepo: versionRepo,
		logger:      logger,
	}
}

// Handle executes the get template version query
func (h *GetTemplateVersionQueryHandler) Handle(ctx context.Context, query GetTemplateVersionQuery) (*domain.TemplateVersion, error) {
	if query.VersionID.IsEmpty() {
		return nil, fmt.Errorf("version_id is required")
	}

	version, err := h.versionRepo.FindByID(ctx, query.VersionID)
	if err != nil {
		return nil, fmt.Errorf("template version not found: %w", err)
	}

	return version, nil
}

// ListTemplateVersionsQuery represents a query to list versions of a template
type ListTemplateVersionsQuery struct {
	TemplateID sharedDomain.ID
}

// ListTemplateVersionsQueryHandler handles template version listing queries
type ListTemplateVersionsQueryHandler struct {
	versionRepo domain.TemplateVersionRepository
	logger      sharedDomain.Logger
}

// NewListTemplateVersionsQueryHandler creates a new handler
func NewListTemplateVersionsQueryHandler(
	versionRepo domain.TemplateVersionRepository,
	logger sharedDomain.Logger,
) *ListTemplateVersionsQueryHandler {
	return &ListTemplateVersionsQueryHandler{
		versionRepo: versionRepo,
		logger:      logger,
	}
}

// Handle executes the list template versions query
func (h *ListTemplateVersionsQueryHandler) Handle(ctx context.Context, query ListTemplateVersionsQuery) ([]*domain.TemplateVersion, error) {
	if query.TemplateID.IsEmpty() {
		return nil, fmt.Errorf("template_id is required")
	}

	versions, err := h.versionRepo.FindByTemplateID(ctx, query.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("failed to list template versions: %w", err)
	}

	return versions, nil
}

// PreviewTemplateQuery represents a query to preview a template with sample data
type PreviewTemplateQuery struct {
	TemplateID sharedDomain.ID
	TenantID   sharedDomain.ID
	SampleData map[string]interface{}
	Language   string
}

// PreviewTemplateResult represents the result of a template preview
type PreviewTemplateResult struct {
	HTMLPreview string                 `json:"html_preview"`
	Template    *domain.Template        `json:"template"`
	Version     *domain.TemplateVersion `json:"version"`
}

// PreviewTemplateQueryHandler handles template preview queries
type PreviewTemplateQueryHandler struct {
	templateRepo      domain.TemplateRepository
	versionRepo       domain.TemplateVersionRepository
	brandSettingsRepo domain.BrandSettingsRepository
	renderingService  *rendering.RenderingService
	logger            sharedDomain.Logger
}

// NewPreviewTemplateQueryHandler creates a new handler
func NewPreviewTemplateQueryHandler(
	templateRepo domain.TemplateRepository,
	versionRepo domain.TemplateVersionRepository,
	brandSettingsRepo domain.BrandSettingsRepository,
	renderingService *rendering.RenderingService,
	logger sharedDomain.Logger,
) *PreviewTemplateQueryHandler {
	return &PreviewTemplateQueryHandler{
		templateRepo:      templateRepo,
		versionRepo:       versionRepo,
		brandSettingsRepo: brandSettingsRepo,
		renderingService:  renderingService,
		logger:            logger,
	}
}

// Handle executes the preview template query
func (h *PreviewTemplateQueryHandler) Handle(ctx context.Context, query PreviewTemplateQuery) (*PreviewTemplateResult, error) {
	if query.TemplateID.IsEmpty() || query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("template_id and tenant_id are required")
	}

	// Get template
	template, err := h.templateRepo.FindByID(ctx, query.TemplateID, query.TenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Get latest published version (or draft if no published version exists)
	version, err := h.versionRepo.GetLatestPublished(ctx, query.TemplateID)
	if err != nil {
		// Try to get any version
		versions, err := h.versionRepo.FindByTemplateID(ctx, query.TemplateID)
		if err != nil || len(versions) == 0 {
			return nil, fmt.Errorf("no template version found")
		}
		version = versions[len(versions)-1] // Get latest version
	}

	// Get branding
	branding, err := h.brandSettingsRepo.FindByTenantID(ctx, query.TenantID)
	if err != nil {
		branding = domain.NewBrandSettings(query.TenantID)
	}

	// Set default language if not provided
	language := query.Language
	if language == "" {
		language = "en"
	}

	// Generate preview
	htmlPreview, err := h.renderingService.PreviewTemplate(
		ctx,
		version.RenderableHTML(),
		query.SampleData,
		branding,
		language,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to generate preview: %w", err)
	}

	return &PreviewTemplateResult{
		HTMLPreview: htmlPreview,
		Template:    template,
		Version:     version,
	}, nil
}

// GetDefaultTemplateQuery represents a query to get the default template for a document type
type GetDefaultTemplateQuery struct {
	TenantID     sharedDomain.ID
	DocumentType domain.DocumentType
}

// GetDefaultTemplateQueryHandler handles default template retrieval queries
type GetDefaultTemplateQueryHandler struct {
	templateRepo domain.TemplateRepository
	logger       sharedDomain.Logger
}

// NewGetDefaultTemplateQueryHandler creates a new handler
func NewGetDefaultTemplateQueryHandler(
	templateRepo domain.TemplateRepository,
	logger sharedDomain.Logger,
) *GetDefaultTemplateQueryHandler {
	return &GetDefaultTemplateQueryHandler{
		templateRepo: templateRepo,
		logger:       logger,
	}
}

// Handle executes the get default template query
func (h *GetDefaultTemplateQueryHandler) Handle(ctx context.Context, query GetDefaultTemplateQuery) (*domain.Template, error) {
	if query.TenantID.IsEmpty() {
		return nil, fmt.Errorf("tenant_id is required")
	}

	if !query.DocumentType.IsValid() {
		return nil, fmt.Errorf("invalid document_type: %s", query.DocumentType)
	}

	template, err := h.templateRepo.GetDefault(ctx, query.TenantID, query.DocumentType)
	if err != nil {
		return nil, fmt.Errorf("default template not found: %w", err)
	}

	return template, nil
}
