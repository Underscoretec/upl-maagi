package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/documents/domain"
	"maagi/internal/modules/documents/infrastructure/rendering"
	"maagi/internal/modules/files/application/interfaces"
	fileServices "maagi/internal/modules/files/application/services"
	notificationInterfaces "maagi/internal/modules/notifications/application/interfaces"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// TenantLanguageResolver returns the tenant's primary language code
// (e.g. "fr", "en") or an empty string if not set / lookup fails.
// Used by DocumentGenerationService to default options["language"] when
// the request doesn't specify one — bug #473 follow-up so receipt PDFs
// pick up the tenant's chosen locale rather than always defaulting to fr.
type TenantLanguageResolver interface {
	GetPrimaryLanguage(ctx context.Context, tenantID sharedDomain.ID) string
}

// DocumentGenerationService handles document generation
type DocumentGenerationService struct {
	documentRepo      domain.DocumentRepository
	revisionRepo      domain.DocumentRevisionRepository // Optional; records each render
	renderQueue       RevisionRenderQueue               // Optional; renders revisions as jobs
	interactiveWait   time.Duration                     // How long a user's request waits for its job
	waiters           *revisionWaiters
	renderNotifier    RenderNotifier // Optional; tells the requester when a job's render ends
	templateRepo      domain.TemplateRepository
	versionRepo       domain.TemplateVersionRepository
	brandSettingsRepo domain.BrandSettingsRepository
	renderingService  *rendering.RenderingService
	storageService    interfaces.StorageService
	storageBucket     string // S3 bucket for documents
	emailService      notificationInterfaces.EmailService
	fileService       *fileServices.FileService
	assemblerRegistry *AssemblerRegistry     // Entity-driven data assembly
	tenantLanguage    TenantLanguageResolver // Optional; resolves tenant primary language
	agencyDetails     AgencyDetailsProvider  // The `agency` template object (wired in init_modules)
	eventBus          sharedDomain.EventBus
	outboxStore       *outbox.OutboxStore
	tx                persistence.TxManager
	logger            sharedDomain.Logger
}

// NewDocumentGenerationService creates a new document generation service
func NewDocumentGenerationService(
	documentRepo domain.DocumentRepository,
	templateRepo domain.TemplateRepository,
	versionRepo domain.TemplateVersionRepository,
	brandSettingsRepo domain.BrandSettingsRepository,
	renderingService *rendering.RenderingService,
	storageService interfaces.StorageService,
	storageBucket string,
	logger sharedDomain.Logger,
) *DocumentGenerationService {
	return &DocumentGenerationService{
		documentRepo:      documentRepo,
		templateRepo:      templateRepo,
		versionRepo:       versionRepo,
		brandSettingsRepo: brandSettingsRepo,
		renderingService:  renderingService,
		storageService:    storageService,
		storageBucket:     storageBucket,
		logger:            logger,
	}
}

// SetEmailService wires the notification EmailService (optional).
// When not set, SendDocument will return an error indicating email delivery is unavailable.
func (s *DocumentGenerationService) SetEmailService(emailSvc notificationInterfaces.EmailService) {
	s.emailService = emailSvc
}

// SetFileService wires the Files service (optional).
// When set, generated PDFs are automatically registered in the Files module
// so they appear in the Documents Hub.
func (s *DocumentGenerationService) SetFileService(fileSvc *fileServices.FileService) {
	s.fileService = fileSvc
}

// SetAssemblerRegistry wires the data assembler registry (optional).
// When set, documents can be generated using entity_ref instead of explicit data.
func (s *DocumentGenerationService) SetAssemblerRegistry(registry *AssemblerRegistry) {
	s.assemblerRegistry = registry
}

// SetTenantLanguageResolver wires the optional tenant primary-language
// resolver. When set, requests without an explicit language fall back to
// the tenant's configured primary language before the assembler defaults
// to French. Bug #473 follow-up — closes the gap where receipt PDFs
// always rendered in French regardless of tenant locale.
func (s *DocumentGenerationService) SetTenantLanguageResolver(resolver TenantLanguageResolver) {
	s.tenantLanguage = resolver
}

// SetEventBus wires the event bus for publishing domain events (optional).
// Deprecated: Use SetOutboxStore for transactional event publishing.
func (s *DocumentGenerationService) SetEventBus(eventBus sharedDomain.EventBus) {
	s.eventBus = eventBus
}

// SetOutboxStore wires the outbox store + TxManager for transactional event
// publishing. The document write + outbox event are committed atomically inside
// TxManager.WithinTenantTx; the ctx-only repository and outbox enlist in the
// same pgx transaction it opens.
func (s *DocumentGenerationService) SetOutboxStore(store *outbox.OutboxStore, tx persistence.TxManager) {
	s.outboxStore = store
	s.tx = tx
}

// GenerateDocumentRequest contains data for document generation
type GenerateDocumentRequest struct {
	TenantID      sharedDomain.ID
	DocumentType  domain.DocumentType
	TemplateID    *sharedDomain.ID // Optional - uses default if not provided
	Title         string
	Description   string
	Language      string // 'en' or 'fr'
	Data          map[string]interface{}
	EntityRef     *string // Optional - entity reference for data assembly (format: "type:uuid")
	RelatedEntity string
	// NewVersion skips the related-entity dedupe: the caller produces a new version of a document that
	// legitimately recurs for the same entity (an agreed proforma version). Internal — never bound from JSON.
	NewVersion bool `json:"-"`
	// ReplaceExisting re-renders the document already generated for RelatedEntity in place: same
	// document and number, new HTML and PDF (e.g. a rent notice after a template or settings change).
	// Generates a new document when there is none. Internal — never bound from JSON.
	ReplaceExisting bool `json:"-"`
	// RenderInJob records the render as a job and waits up to the interactive
	// wait for it, for a user waiting on screen: the response then carries
	// the revision, still rendering when the wait ran out. Without a job
	// queue wired the render runs in the call. Internal — never bound from JSON.
	RenderInJob bool `json:"-"`
	// RenderInBackground records the render as a job and returns at once,
	// for events and batches where nobody waits: the job runs with the bulk
	// renders and the response's document is a draft until its PDF exists.
	// Without a job queue wired the render runs in the call. Internal.
	RenderInBackground bool `json:"-"`
	// DocumentNumber is the document's official number, issued by the
	// caller under the agency's numbering scheme (a rent notice's statement
	// number, an invoice number). It wins over an assembler's number and the
	// documents-module sequence. Internal — never bound from JSON.
	DocumentNumber string `json:"-"`
	GeneratedBy    sharedDomain.ID
	CustomBranding *domain.BrandSettings // Optional - override tenant branding
	Variant        string                `json:"variant,omitempty"` // Optional variant hint ("default", "stamped")
}

// GenerateDocumentResponse contains the generated document
type GenerateDocumentResponse struct {
	Document    *domain.Document
	PDFPath     string
	HTMLPreview string
	// Revision is the render this call recorded or joined, when revisions are
	// recorded.
	Revision *domain.DocumentRevision
	// Rendering: the PDF is still being prepared by its job. Document and
	// PDFPath then describe the document as it was before this render (no PDF
	// yet for a new document).
	Rendering bool
}

// Helper methods

func (s *DocumentGenerationService) validateGenerateRequest(req GenerateDocumentRequest) error {
	if !req.DocumentType.IsValid() {
		return fmt.Errorf("invalid document type: %s", req.DocumentType)
	}

	if req.Language == "" {
		return fmt.Errorf("language is required")
	}

	// Data can be nil when entity_ref is provided (assembler will populate it)
	if req.Data == nil && (req.EntityRef == nil || *req.EntityRef == "") {
		return fmt.Errorf("data is required when entity_ref is not provided")
	}

	return nil
}

func (s *DocumentGenerationService) getTemplate(ctx context.Context, req GenerateDocumentRequest) (*domain.Template, error) {
	// 1. Explicit TemplateID always wins
	if req.TemplateID != nil {
		return s.templateRepo.FindByID(ctx, *req.TemplateID, req.TenantID)
	}

	// 2. Explicit variant requested
	if req.Variant != "" {
		tmpl, err := s.templateRepo.GetByVariant(ctx, req.TenantID, req.DocumentType, req.Variant)
		if err == nil {
			return tmpl, nil
		}
		s.logger.Debug("Variant template not found, falling through to smart selection",
			sharedDomain.Field{Key: "variant", Value: req.Variant},
			sharedDomain.Field{Key: "document_type", Value: string(req.DocumentType)},
		)
	}

	// 3. Smart auto-detect: stamp-aware selection for receipts
	if req.DocumentType == domain.TypeReceipt {
		if s.tenantHasStamp(ctx, req.TenantID) {
			tmpl, err := s.templateRepo.GetByVariant(ctx, req.TenantID, req.DocumentType, "stamped")
			if err == nil {
				return tmpl, nil
			}
			// No stamped variant available, fall through to default
		}
	}

	// 4. Default template for document type
	return s.templateRepo.GetDefault(ctx, req.TenantID, req.DocumentType)
}

// tenantHasStamp checks if the tenant has uploaded a stamp image in their brand settings.
func (s *DocumentGenerationService) tenantHasStamp(ctx context.Context, tenantID sharedDomain.ID) bool {
	if s.brandSettingsRepo == nil {
		return false
	}
	brand, err := s.brandSettingsRepo.FindByTenantID(ctx, tenantID)
	if err != nil || brand == nil {
		return false
	}
	return brand.StampURL != ""
}

func (s *DocumentGenerationService) getBrandingSettings(ctx context.Context, req GenerateDocumentRequest) (*domain.BrandSettings, error) {
	if req.CustomBranding != nil {
		return req.CustomBranding, nil
	}

	branding, err := s.brandSettingsRepo.FindByTenantID(ctx, req.TenantID)
	if err != nil {
		// Return default branding if none found
		return domain.NewBrandSettings(req.TenantID), nil
	}

	return branding, nil
}

// generateDocumentNumber was previously responsible for building a string number.
// Number formatting is now handled by the domain via Document.GenerateDocumentNumber.
// This function is intentionally removed to avoid duplication and ensure consistency.

// getStringOrEmpty safely extracts a string value from a map[string]interface{}.
// Returns an empty string if the key is missing or the value is not a string.
func getStringOrEmpty(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
