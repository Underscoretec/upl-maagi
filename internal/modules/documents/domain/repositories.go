package domain

import (
	"context"

	"maagi/internal/shared/domain"
)

// DocumentRepository defines the interface for document persistence
type DocumentRepository interface {
	// Create creates a new document
	Create(ctx context.Context, document *Document) error

	// Update updates an existing document
	Update(ctx context.Context, document *Document) error

	// FindByID retrieves a document by ID
	FindByID(ctx context.Context, id domain.ID, tenantID domain.ID) (*Document, error)

	// FindByNumber retrieves a document by document number
	FindByNumber(ctx context.Context, documentNumber string, tenantID domain.ID) (*Document, error)

	// FindLatestByRelatedEntity returns the most-recent non-voided document for a
	// given (tenant, related_entity, document_type) tuple. Used by
	// DocumentGenerationService as an idempotency guard so callers that trigger
	// the same generation twice (sync HTTP path + async outbox handler for the
	// same business event) get back the existing document instead of producing
	// a duplicate row with a new sequence number.
	//
	// Returns (nil, nil) when no matching document exists — the lookup is
	// best-effort and any DB-level error is surfaced verbatim. The caller decides
	// whether to treat a non-nil result as "skip generation" or "regenerate".
	FindLatestByRelatedEntity(ctx context.Context, tenantID domain.ID, relatedEntity string, documentType DocumentType) (*Document, error)

	// List retrieves documents with filtering
	List(ctx context.Context, filter DocumentFilter) ([]*Document, int64, error)

	// Delete deletes a document
	Delete(ctx context.Context, id domain.ID, tenantID domain.ID) error

	// GetNextSequence gets the next sequence number for document numbering.
	// entityCode scopes the counter to a specific entity (e.g. "R-JJ99Z") and period
	// scopes it to a billing month in MM-YYYY format (e.g. "04-2026").
	// Pass empty strings for both to use the legacy global sequence per (tenant, type, year).
	GetNextSequence(ctx context.Context, tenantID domain.ID, documentType DocumentType, year int, entityCode string, period string) (int, error)
}

// TemplateRepository defines the interface for template persistence
type TemplateRepository interface {
	// Create creates a new template
	Create(ctx context.Context, template *Template) error

	// Update updates an existing template
	Update(ctx context.Context, template *Template) error

	// FindByID retrieves a template by ID
	FindByID(ctx context.Context, id domain.ID, tenantID domain.ID) (*Template, error)

	// List retrieves templates (includes system templates)
	List(ctx context.Context, filter TemplateFilter) ([]*Template, int64, error)

	// GetDefault gets the default template for a document type
	GetDefault(ctx context.Context, tenantID domain.ID, documentType DocumentType) (*Template, error)

	// GetByVariant gets a template by document type and variant.
	// Falls back to system template if no tenant-specific variant exists.
	GetByVariant(ctx context.Context, tenantID domain.ID, documentType DocumentType, variant string) (*Template, error)

	// SetAsDefault atomically sets a tenant template as the default for its document type.
	// Implementations must ensure only one tenant default exists per document type.
	SetAsDefault(ctx context.Context, templateID domain.ID, tenantID domain.ID, updatedBy domain.ID) error

	// Delete deletes a template
	Delete(ctx context.Context, id domain.ID, tenantID domain.ID) error
}

// TemplateVersionRepository defines the interface for template version persistence
type TemplateVersionRepository interface {
	// Create creates a new template version
	Create(ctx context.Context, version *TemplateVersion) error

	// Update updates an existing template version
	Update(ctx context.Context, version *TemplateVersion) error

	// FindByID retrieves a version by ID
	FindByID(ctx context.Context, id domain.ID) (*TemplateVersion, error)

	// FindByTemplateID retrieves all versions for a template
	FindByTemplateID(ctx context.Context, templateID domain.ID) ([]*TemplateVersion, error)

	// FindByTemplateAndVersion retrieves a specific version
	FindByTemplateAndVersion(ctx context.Context, templateID domain.ID, versionNumber int) (*TemplateVersion, error)

	// GetLatestPublished gets the latest published version
	GetLatestPublished(ctx context.Context, templateID domain.ID) (*TemplateVersion, error)

	// Delete deletes a template version
	Delete(ctx context.Context, id domain.ID) error
}

// BrandSettingsRepository defines the interface for brand settings persistence
type BrandSettingsRepository interface {
	// Create creates brand settings for a tenant
	Create(ctx context.Context, settings *BrandSettings) error

	// Update updates brand settings
	Update(ctx context.Context, settings *BrandSettings) error

	// FindByTenantID retrieves brand settings by tenant ID
	FindByTenantID(ctx context.Context, tenantID domain.ID) (*BrandSettings, error)

	// Delete deletes brand settings
	Delete(ctx context.Context, tenantID domain.ID) error
}

// TemplateVariableRepository defines the interface for template variable persistence
type TemplateVariableRepository interface {
	// Create creates a new template variable
	Create(ctx context.Context, variable *TemplateVariable) error

	// Update updates an existing template variable
	Update(ctx context.Context, variable *TemplateVariable) error

	// FindByID retrieves a variable by ID
	FindByID(ctx context.Context, id domain.ID) (*TemplateVariable, error)

	// FindByTemplateID retrieves all variables for a template
	FindByTemplateID(ctx context.Context, templateID domain.ID) ([]*TemplateVariable, error)

	// Delete deletes a template variable
	Delete(ctx context.Context, id domain.ID) error
}

// DocumentFilter represents document filtering criteria
type DocumentFilter struct {
	TenantID      domain.ID
	DocumentType  *DocumentType
	Status        *DocumentStatus
	DateFrom      *string
	DateTo        *string
	RelatedEntity *string
	SearchQuery   *string
	Limit         int
	Offset        int
	SortBy        string
	SortOrder     string
}

// TemplateFilter represents template filtering criteria
type TemplateFilter struct {
	TenantID     domain.ID
	DocumentType *DocumentType
	Category     *string
	IsActive     *bool
	IsDefault    *bool
	SearchQuery  *string
	Limit        int
	Offset       int
	SortBy       string
	SortOrder    string
}
