package commands

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// CreateTemplateCommand represents a command to create a template
type CreateTemplateCommand struct {
	TenantID           sharedDomain.ID
	DocumentType       domain.DocumentType
	Name               string
	Description        string
	Category           string
	HTMLTemplate       string
	CSSContent         string
	SupportedLanguages []string
	BasedOnTemplateID  *sharedDomain.ID
	CreatedBy          sharedDomain.ID
}

// CreateTemplateResult represents the result of template creation
type CreateTemplateResult struct {
	TemplateID    sharedDomain.ID
	VersionID     sharedDomain.ID
	VersionNumber int
}

// CreateTemplateHandler handles template creation commands
type CreateTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewCreateTemplateHandler creates a new handler
func NewCreateTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *CreateTemplateHandler {
	return &CreateTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the create template command
func (h *CreateTemplateHandler) Handle(ctx context.Context, cmd CreateTemplateCommand) (*CreateTemplateResult, error) {
	h.logger.Info("Handling CreateTemplateCommand",
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
		sharedDomain.Field{Key: "name", Value: cmd.Name},
	)

	// Validate command
	if err := h.validateCommand(cmd); err != nil {
		return nil, fmt.Errorf("invalid command: %w", err)
	}

	// Convert to service request
	req := services.CreateTemplateRequest{
		TenantID:           cmd.TenantID,
		DocumentType:       cmd.DocumentType,
		Name:               cmd.Name,
		Description:        cmd.Description,
		Category:           cmd.Category,
		HTMLTemplate:       cmd.HTMLTemplate,
		CSSContent:         cmd.CSSContent,
		SupportedLanguages: cmd.SupportedLanguages,
		BasedOnTemplateID:  cmd.BasedOnTemplateID,
		CreatedBy:          cmd.CreatedBy,
	}

	// Execute service
	template, version, err := h.templateService.CreateTemplate(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	// Return result
	return &CreateTemplateResult{
		TemplateID:    template.ID,
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
	}, nil
}

func (h *CreateTemplateHandler) validateCommand(cmd CreateTemplateCommand) error {
	if cmd.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}

	if !cmd.DocumentType.IsValid() {
		return fmt.Errorf("invalid document_type: %s", cmd.DocumentType)
	}

	if cmd.Name == "" {
		return fmt.Errorf("name is required")
	}

	if cmd.HTMLTemplate == "" {
		return fmt.Errorf("html_template is required")
	}

	if cmd.CreatedBy.IsEmpty() {
		return fmt.Errorf("created_by is required")
	}

	return nil
}

// UpdateTemplateCommand represents a command to update a template
type UpdateTemplateCommand struct {
	TemplateID  sharedDomain.ID
	TenantID    sharedDomain.ID
	Name        *string
	Description *string
	Category    *string
	IsActive    *bool
	UpdatedBy   sharedDomain.ID
}

// UpdateTemplateHandler handles template update commands
type UpdateTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewUpdateTemplateHandler creates a new handler
func NewUpdateTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *UpdateTemplateHandler {
	return &UpdateTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the update template command
func (h *UpdateTemplateHandler) Handle(ctx context.Context, cmd UpdateTemplateCommand) error {
	h.logger.Info("Handling UpdateTemplateCommand",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
	)

	if cmd.TemplateID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.UpdatedBy.IsEmpty() {
		return fmt.Errorf("template_id, tenant_id, and updated_by are required")
	}

	req := services.UpdateTemplateRequest{
		TemplateID:  cmd.TemplateID,
		TenantID:    cmd.TenantID,
		Name:        cmd.Name,
		Description: cmd.Description,
		Category:    cmd.Category,
		IsActive:    cmd.IsActive,
		UpdatedBy:   cmd.UpdatedBy,
	}

	_, err := h.templateService.UpdateTemplate(ctx, req)
	return err
}

// PublishTemplateCommand represents a command to publish a template version
type PublishTemplateCommand struct {
	VersionID   sharedDomain.ID
	TenantID    sharedDomain.ID
	PublishedBy sharedDomain.ID
}

// PublishTemplateHandler handles template publish commands
type PublishTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewPublishTemplateHandler creates a new handler
func NewPublishTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *PublishTemplateHandler {
	return &PublishTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the publish template command
func (h *PublishTemplateHandler) Handle(ctx context.Context, cmd PublishTemplateCommand) error {
	h.logger.Info("Handling PublishTemplateCommand",
		sharedDomain.Field{Key: "version_id", Value: cmd.VersionID.String()},
	)

	if cmd.VersionID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.PublishedBy.IsEmpty() {
		return fmt.Errorf("version_id, tenant_id, and published_by are required")
	}

	return h.templateService.PublishVersion(ctx, cmd.VersionID, cmd.TenantID, cmd.PublishedBy)
}

// CreateTemplateVersionCommand represents a command to create a new template version
type CreateTemplateVersionCommand struct {
	TemplateID   sharedDomain.ID
	TenantID     sharedDomain.ID
	HTMLTemplate string
	CSSContent   string
	CreatedBy    sharedDomain.ID
}

// CreateTemplateVersionHandler handles template version creation commands
type CreateTemplateVersionHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewCreateTemplateVersionHandler creates a new handler
func NewCreateTemplateVersionHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *CreateTemplateVersionHandler {
	return &CreateTemplateVersionHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the create template version command
func (h *CreateTemplateVersionHandler) Handle(ctx context.Context, cmd CreateTemplateVersionCommand) (*CreateTemplateResult, error) {
	h.logger.Info("Handling CreateTemplateVersionCommand",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
	)

	if cmd.TemplateID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.CreatedBy.IsEmpty() {
		return nil, fmt.Errorf("template_id, tenant_id, and created_by are required")
	}

	if cmd.HTMLTemplate == "" {
		return nil, fmt.Errorf("html_template is required")
	}

	req := services.CreateNewVersionRequest{
		TemplateID:   cmd.TemplateID,
		TenantID:     cmd.TenantID,
		HTMLTemplate: cmd.HTMLTemplate,
		CSSContent:   cmd.CSSContent,
		CreatedBy:    cmd.CreatedBy,
	}

	version, err := h.templateService.CreateNewVersion(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to create template version: %w", err)
	}

	return &CreateTemplateResult{
		TemplateID:    version.TemplateID,
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
	}, nil
}

// SetDefaultTemplateCommand represents a command to set a template as default
type SetDefaultTemplateCommand struct {
	TemplateID sharedDomain.ID
	TenantID   sharedDomain.ID
	UpdatedBy  sharedDomain.ID
}

// SetDefaultTemplateHandler handles set default template commands
type SetDefaultTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewSetDefaultTemplateHandler creates a new handler
func NewSetDefaultTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *SetDefaultTemplateHandler {
	return &SetDefaultTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the set default template command
func (h *SetDefaultTemplateHandler) Handle(ctx context.Context, cmd SetDefaultTemplateCommand) error {
	h.logger.Info("Handling SetDefaultTemplateCommand",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
	)

	if cmd.TemplateID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.UpdatedBy.IsEmpty() {
		return fmt.Errorf("template_id, tenant_id, and updated_by are required")
	}

	return h.templateService.SetAsDefaultTemplate(ctx, cmd.TemplateID, cmd.TenantID, cmd.UpdatedBy)
}

// CloneTemplateCommand represents a command to clone a template
type CloneTemplateCommand struct {
	SourceTemplateID sharedDomain.ID
	TenantID         sharedDomain.ID
	NewName          string
	CreatedBy        sharedDomain.ID
}

// CloneTemplateHandler handles template cloning commands
type CloneTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewCloneTemplateHandler creates a new handler
func NewCloneTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *CloneTemplateHandler {
	return &CloneTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the clone template command
func (h *CloneTemplateHandler) Handle(ctx context.Context, cmd CloneTemplateCommand) (*CreateTemplateResult, error) {
	h.logger.Info("Handling CloneTemplateCommand",
		sharedDomain.Field{Key: "source_template_id", Value: cmd.SourceTemplateID.String()},
		sharedDomain.Field{Key: "new_name", Value: cmd.NewName},
	)

	if cmd.SourceTemplateID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.CreatedBy.IsEmpty() {
		return nil, fmt.Errorf("source_template_id, tenant_id, and created_by are required")
	}

	if cmd.NewName == "" {
		return nil, fmt.Errorf("new_name is required")
	}

	template, version, err := h.templateService.CloneTemplate(ctx, cmd.SourceTemplateID, cmd.TenantID, cmd.NewName, cmd.CreatedBy)
	if err != nil {
		return nil, fmt.Errorf("failed to clone template: %w", err)
	}

	return &CreateTemplateResult{
		TemplateID:    template.ID,
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
	}, nil
}

// DeleteTemplateCommand represents a command to delete a template
type DeleteTemplateCommand struct {
	TemplateID sharedDomain.ID
	TenantID   sharedDomain.ID
}

// DeleteTemplateHandler handles template deletion commands
type DeleteTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewDeleteTemplateHandler creates a new handler
func NewDeleteTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *DeleteTemplateHandler {
	return &DeleteTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the delete template command
func (h *DeleteTemplateHandler) Handle(ctx context.Context, cmd DeleteTemplateCommand) error {
	h.logger.Info("Handling DeleteTemplateCommand",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
	)

	if cmd.TemplateID.IsEmpty() || cmd.TenantID.IsEmpty() {
		return fmt.Errorf("template_id and tenant_id are required")
	}

	return h.templateService.DeleteTemplate(ctx, cmd.TemplateID, cmd.TenantID)
}
