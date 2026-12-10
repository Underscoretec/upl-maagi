package commands

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// GenerateDocumentCommand represents a command to generate a document
type GenerateDocumentCommand struct {
	TenantID       sharedDomain.ID
	DocumentType   domain.DocumentType
	TemplateID     *sharedDomain.ID
	Title          string
	Description    string
	Language       string
	Data           map[string]interface{}
	EntityRef      *string // Optional - entity reference for data assembly (format: "type:uuid")
	RelatedEntity  string
	GeneratedBy    sharedDomain.ID
	CustomBranding *domain.BrandSettings
}

// GenerateDocumentResult represents the result of document generation
type GenerateDocumentResult struct {
	DocumentID     sharedDomain.ID
	DocumentNumber string
	PDFPath        string
	HTMLPreview    string
	// Revision is the document's revision this render produces (0 when
	// revisions aren't recorded).
	Revision int
	// Rendering: the PDF is still being prepared; the user is notified when
	// it is ready.
	Rendering bool
}

func resultOf(response *services.GenerateDocumentResponse) *GenerateDocumentResult {
	result := &GenerateDocumentResult{
		DocumentID:     response.Document.ID,
		DocumentNumber: response.Document.DocumentNumber,
		PDFPath:        response.PDFPath,
		HTMLPreview:    response.HTMLPreview,
		Rendering:      response.Rendering,
	}
	if response.Revision != nil {
		result.Revision = response.Revision.Revision
	}
	return result
}

// GenerateDocumentHandler handles document generation commands
type GenerateDocumentHandler struct {
	documentService *services.DocumentGenerationService
	logger          sharedDomain.Logger
}

// NewGenerateDocumentHandler creates a new handler
func NewGenerateDocumentHandler(
	documentService *services.DocumentGenerationService,
	logger sharedDomain.Logger,
) *GenerateDocumentHandler {
	return &GenerateDocumentHandler{
		documentService: documentService,
		logger:          logger,
	}
}

// Handle executes the generate document command
func (h *GenerateDocumentHandler) Handle(ctx context.Context, cmd GenerateDocumentCommand) (*GenerateDocumentResult, error) {
	h.logger.Info("Handling GenerateDocumentCommand",
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
		sharedDomain.Field{Key: "document_type", Value: cmd.DocumentType},
	)

	// Validate command
	if err := h.validateCommand(cmd); err != nil {
		return nil, fmt.Errorf("invalid command: %w", err)
	}

	// Convert to service request
	req := services.GenerateDocumentRequest{
		TenantID:       cmd.TenantID,
		DocumentType:   cmd.DocumentType,
		TemplateID:     cmd.TemplateID,
		Title:          cmd.Title,
		Description:    cmd.Description,
		Language:       cmd.Language,
		Data:           cmd.Data,
		EntityRef:      cmd.EntityRef,
		RelatedEntity:  cmd.RelatedEntity,
		GeneratedBy:    cmd.GeneratedBy,
		CustomBranding: cmd.CustomBranding,
		// A user waits on screen: render as a job, waiting a moment for it.
		RenderInJob: true,
	}

	// Execute service
	response, err := h.documentService.GenerateDocument(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to generate document: %w", err)
	}
	return resultOf(response), nil
}

func (h *GenerateDocumentHandler) validateCommand(cmd GenerateDocumentCommand) error {
	if cmd.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}

	if !cmd.DocumentType.IsValid() {
		return fmt.Errorf("invalid document_type: %s", cmd.DocumentType)
	}

	if cmd.Language == "" {
		return fmt.Errorf("language is required")
	}

	if cmd.Data == nil && (cmd.EntityRef == nil || *cmd.EntityRef == "") {
		return fmt.Errorf("data is required when entity_ref is not provided")
	}

	if cmd.GeneratedBy.IsEmpty() {
		return fmt.Errorf("generated_by is required")
	}

	return nil
}

// RegenerateDocumentCommand represents a command to regenerate a document
type RegenerateDocumentCommand struct {
	DocumentID sharedDomain.ID
	TenantID   sharedDomain.ID
}

// RegenerateDocumentHandler handles document regeneration commands
type RegenerateDocumentHandler struct {
	documentService *services.DocumentGenerationService
	logger          sharedDomain.Logger
}

// NewRegenerateDocumentHandler creates a new handler
func NewRegenerateDocumentHandler(
	documentService *services.DocumentGenerationService,
	logger sharedDomain.Logger,
) *RegenerateDocumentHandler {
	return &RegenerateDocumentHandler{
		documentService: documentService,
		logger:          logger,
	}
}

// Handle executes the regenerate document command
func (h *RegenerateDocumentHandler) Handle(ctx context.Context, cmd RegenerateDocumentCommand) (*GenerateDocumentResult, error) {
	h.logger.Info("Handling RegenerateDocumentCommand",
		sharedDomain.Field{Key: "document_id", Value: cmd.DocumentID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
	)

	if cmd.DocumentID.IsEmpty() || cmd.TenantID.IsEmpty() {
		return nil, fmt.Errorf("document_id and tenant_id are required")
	}

	response, err := h.documentService.RegenerateDocument(ctx, cmd.DocumentID, cmd.TenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to regenerate document: %w", err)
	}
	return resultOf(response), nil
}

// SendDocumentCommand represents a command to mark a document as sent
type SendDocumentCommand struct {
	DocumentID sharedDomain.ID
	TenantID   sharedDomain.ID
	Recipient  string
	SentBy     sharedDomain.ID
}

// SendDocumentHandler handles send document commands
type SendDocumentHandler struct {
	documentService *services.DocumentGenerationService
	logger          sharedDomain.Logger
}

// NewSendDocumentHandler creates a new handler
func NewSendDocumentHandler(
	documentService *services.DocumentGenerationService,
	logger sharedDomain.Logger,
) *SendDocumentHandler {
	return &SendDocumentHandler{
		documentService: documentService,
		logger:          logger,
	}
}

// Handle executes the send document command
func (h *SendDocumentHandler) Handle(ctx context.Context, cmd SendDocumentCommand) error {
	h.logger.Info("Handling SendDocumentCommand",
		sharedDomain.Field{Key: "document_id", Value: cmd.DocumentID.String()},
		sharedDomain.Field{Key: "recipient", Value: cmd.Recipient},
	)

	if cmd.DocumentID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.SentBy.IsEmpty() {
		return fmt.Errorf("document_id, tenant_id, and sent_by are required")
	}

	if cmd.Recipient == "" {
		return fmt.Errorf("recipient is required")
	}

	return h.documentService.SendDocument(ctx, cmd.DocumentID, cmd.TenantID, cmd.Recipient, cmd.SentBy)
}

// VoidDocumentCommand represents a command to void a document
type VoidDocumentCommand struct {
	DocumentID sharedDomain.ID
	TenantID   sharedDomain.ID
	VoidedBy   sharedDomain.ID
	Reason     string
}

// VoidDocumentHandler handles void document commands
type VoidDocumentHandler struct {
	documentService *services.DocumentGenerationService
	logger          sharedDomain.Logger
}

// NewVoidDocumentHandler creates a new handler
func NewVoidDocumentHandler(
	documentService *services.DocumentGenerationService,
	logger sharedDomain.Logger,
) *VoidDocumentHandler {
	return &VoidDocumentHandler{
		documentService: documentService,
		logger:          logger,
	}
}

// Handle executes the void document command
func (h *VoidDocumentHandler) Handle(ctx context.Context, cmd VoidDocumentCommand) error {
	h.logger.Info("Handling VoidDocumentCommand",
		sharedDomain.Field{Key: "document_id", Value: cmd.DocumentID.String()},
	)

	if cmd.DocumentID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.VoidedBy.IsEmpty() {
		return fmt.Errorf("document_id, tenant_id, and voided_by are required")
	}

	if cmd.Reason == "" {
		return fmt.Errorf("reason is required")
	}

	return h.documentService.VoidDocument(ctx, cmd.DocumentID, cmd.TenantID, cmd.VoidedBy, cmd.Reason)
}

// ArchiveDocumentCommand represents a command to archive a document
type ArchiveDocumentCommand struct {
	DocumentID sharedDomain.ID
	TenantID   sharedDomain.ID
	ArchivedBy sharedDomain.ID
}

// ArchiveDocumentHandler handles archive document commands
type ArchiveDocumentHandler struct {
	documentService *services.DocumentGenerationService
	logger          sharedDomain.Logger
}

// NewArchiveDocumentHandler creates a new handler
func NewArchiveDocumentHandler(
	documentService *services.DocumentGenerationService,
	logger sharedDomain.Logger,
) *ArchiveDocumentHandler {
	return &ArchiveDocumentHandler{
		documentService: documentService,
		logger:          logger,
	}
}

// Handle executes the archive document command
func (h *ArchiveDocumentHandler) Handle(ctx context.Context, cmd ArchiveDocumentCommand) error {
	h.logger.Info("Handling ArchiveDocumentCommand",
		sharedDomain.Field{Key: "document_id", Value: cmd.DocumentID.String()},
	)

	if cmd.DocumentID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.ArchivedBy.IsEmpty() {
		return fmt.Errorf("document_id, tenant_id, and archived_by are required")
	}

	return h.documentService.ArchiveDocument(ctx, cmd.DocumentID, cmd.TenantID, cmd.ArchivedBy)
}
