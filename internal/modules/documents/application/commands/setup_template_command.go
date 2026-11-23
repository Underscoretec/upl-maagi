package commands

import (
	"context"
	"fmt"
	"strings"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// SetupTemplateCommand represents a command to set up a complete template
// This orchestrates: create-or-update template, create version, auto-publish,
// optional set-default, optional branding.
type SetupTemplateCommand struct {
	TenantID           sharedDomain.ID
	DocumentType       string   // String type for validation
	Name               string
	Description        string
	Category           string
	HTMLTemplate       string
	CSSContent         string
	SupportedLanguages []string
	BrandingJSON       string // Optional JSON string for branding
	SetDefault         bool   // If true, set this template as default
	CreatedBy          sharedDomain.ID
}

// SetupTemplateResult represents the result of template setup
type SetupTemplateResult struct {
	TemplateID    sharedDomain.ID
	VersionID     sharedDomain.ID
	VersionNumber int
}

// SetupTemplateHandler handles the complete template setup workflow
type SetupTemplateHandler struct {
	templateService *services.TemplateService
	brandService    *services.BrandManagementService
	logger          sharedDomain.Logger
}

// NewSetupTemplateHandler creates a new setup template handler
func NewSetupTemplateHandler(
	templateService *services.TemplateService,
	brandService *services.BrandManagementService,
	logger sharedDomain.Logger,
) *SetupTemplateHandler {
	return &SetupTemplateHandler{
		templateService: templateService,
		brandService:    brandService,
		logger:          logger,
	}
}

// Handle executes the complete template setup workflow
func (h *SetupTemplateHandler) Handle(ctx context.Context, cmd SetupTemplateCommand) (*SetupTemplateResult, error) {
	h.logger.Info("Handling SetupTemplateCommand",
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
		sharedDomain.Field{Key: "document_type", Value: cmd.DocumentType},
		sharedDomain.Field{Key: "name", Value: cmd.Name},
	)

	// Step 1: Validate command
	if err := h.validateCommand(cmd); err != nil {
		return nil, fmt.Errorf("invalid command: %w", err)
	}

	// Step 2: Validate document type
	docType := domain.DocumentType(cmd.DocumentType)
	if !docType.IsValid() {
		return nil, fmt.Errorf("invalid document_type: %s", cmd.DocumentType)
	}

	// Step 3: Create template using TemplateService
	createReq := services.CreateTemplateRequest{
		TenantID:           cmd.TenantID,
		DocumentType:       docType,
		Name:               cmd.Name,
		Description:        cmd.Description,
		Category:           cmd.Category,
		HTMLTemplate:       cmd.HTMLTemplate,
		CSSContent:         cmd.CSSContent,
		SupportedLanguages: cmd.SupportedLanguages,
		BasedOnTemplateID:  nil, // Not cloning from another template
		CreatedBy:          cmd.CreatedBy,
	}

	template, version, err := h.templateService.CreateTemplate(ctx, createReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	h.logger.Info("Template created",
		sharedDomain.Field{Key: "template_id", Value: template.ID.String()},
		sharedDomain.Field{Key: "version_id", Value: version.ID.String()},
	)

	// Step 4: Publish the initial version
	if err := h.templateService.PublishVersion(ctx, version.ID, cmd.TenantID, cmd.CreatedBy); err != nil {
		return nil, fmt.Errorf("failed to publish initial version: %w", err)
	}

	h.logger.Info("Template version published",
		sharedDomain.Field{Key: "version_id", Value: version.ID.String()},
	)

	// Step 5: Set as default if requested
	if cmd.SetDefault {
		if err := h.templateService.SetAsDefaultTemplate(ctx, template.ID, cmd.TenantID, cmd.CreatedBy); err != nil {
			return nil, fmt.Errorf("failed to set template as default: %w", err)
		}

		h.logger.Info("Template set as default",
			sharedDomain.Field{Key: "template_id", Value: template.ID.String()},
		)
	}

	// Step 6: Process branding if provided
	// NOTE: BrandingJSON is optional. If provided, it should be a valid JSON string.
	// For now, we log it but don't process it further as the branding service
	// expects structured data. This could be extended to parse JSON and apply branding.
	if cmd.BrandingJSON != "" {
		h.logger.Info("Branding JSON provided (not yet processed)",
			sharedDomain.Field{Key: "branding_length", Value: len(cmd.BrandingJSON)},
		)
		// Future implementation could parse JSON and call brandService.CreateOrUpdateBrandSettings
	}

	// Return result
	result := &SetupTemplateResult{
		TemplateID:    template.ID,
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
	}

	h.logger.Info("Template setup complete",
		sharedDomain.Field{Key: "template_id", Value: template.ID.String()},
		sharedDomain.Field{Key: "version_number", Value: version.VersionNumber},
	)

	return result, nil
}

// validateCommand validates the setup template command
func (h *SetupTemplateHandler) validateCommand(cmd SetupTemplateCommand) error {
	if cmd.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}

	if cmd.DocumentType == "" {
		return fmt.Errorf("document_type is required")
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

	// Validate supported languages if provided
	if len(cmd.SupportedLanguages) > 0 {
		for _, lang := range cmd.SupportedLanguages {
			lang = strings.TrimSpace(lang)
			if lang != "en" && lang != "fr" {
				return fmt.Errorf("unsupported language: %s (only 'en' and 'fr' are supported)", lang)
			}
		}
	}

	return nil
}
