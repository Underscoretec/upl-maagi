package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TemplateService handles template management
type TemplateService struct {
	templateRepo domain.TemplateRepository
	versionRepo  domain.TemplateVersionRepository
	logger       sharedDomain.Logger
}

// NewTemplateService creates a new template service
func NewTemplateService(
	templateRepo domain.TemplateRepository,
	versionRepo domain.TemplateVersionRepository,
	logger sharedDomain.Logger,
) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		versionRepo:  versionRepo,
		logger:       logger,
	}
}

// CreateTemplateRequest contains data for creating a template
type CreateTemplateRequest struct {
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

// CreateTemplate creates a new template with an initial draft version
func (s *TemplateService) CreateTemplate(
	ctx context.Context,
	req CreateTemplateRequest,
) (*domain.Template, *domain.TemplateVersion, error) {
	s.logger.Info("Creating template",
		sharedDomain.Field{Key: "tenant_id", Value: req.TenantID.String()},
		sharedDomain.Field{Key: "document_type", Value: req.DocumentType},
		sharedDomain.Field{Key: "name", Value: req.Name},
	)

	// Validate request
	if err := s.validateCreateTemplateRequest(req); err != nil {
		return nil, nil, fmt.Errorf("invalid request: %w", err)
	}

	// Create template entity
	template, err := domain.NewTemplate(
		req.TenantID,
		req.DocumentType,
		req.Name,
		req.Description,
		false, // Not a system template
		req.CreatedBy,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create template: %w", err)
	}

	template.Category = req.Category
	template.SupportedLanguages = req.SupportedLanguages
	// Ensure templates table content columns are populated
	template.HTMLTemplate = req.HTMLTemplate
	template.CSSContent = req.CSSContent

	if req.BasedOnTemplateID != nil {
		template.BasedOnTemplateID = req.BasedOnTemplateID
	}

	// Save template
	if err := s.templateRepo.Create(ctx, template); err != nil {
		return nil, nil, fmt.Errorf("failed to save template: %w", err)
	}

	// Create initial draft version (CSSContent set separately below)
	version, err := domain.NewTemplateVersion(
		template.ID,
		1,
		req.HTMLTemplate,
		req.CreatedBy,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create version: %w", err)
	}

	// Set CSS content separately if needed
	version.CSSContent = req.CSSContent

	if err := s.versionRepo.Create(ctx, version); err != nil {
		return nil, nil, fmt.Errorf("failed to create template version: %w", err)
	}

	s.logger.Info("Template created successfully",
		sharedDomain.Field{Key: "template_id", Value: template.ID.String()},
		sharedDomain.Field{Key: "version_number", Value: 1},
	)

	return template, version, nil
}

// UpdateTemplateRequest contains data for updating a template
type UpdateTemplateRequest struct {
	TemplateID  sharedDomain.ID
	TenantID    sharedDomain.ID
	Name        *string
	Description *string
	Category    *string
	IsActive    *bool
	UpdatedBy   sharedDomain.ID
}

// UpdateTemplate updates template metadata
func (s *TemplateService) UpdateTemplate(
	ctx context.Context,
	req UpdateTemplateRequest,
) (*domain.Template, error) {
	// Get template
	template, err := s.templateRepo.FindByID(ctx, req.TemplateID, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Check if system template and prevent modification
	if template.IsSystemTemplate {
		return nil, fmt.Errorf("cannot modify system templates")
	}

	// Update fields
	if req.Name != nil || req.Description != nil || req.Category != nil {
		name := template.Name
		if req.Name != nil {
			name = *req.Name
		}
		description := template.Description
		if req.Description != nil {
			description = *req.Description
		}
		category := template.Category
		if req.Category != nil {
			category = *req.Category
		}

		template.Update(name, description, category, req.UpdatedBy)
	}

	// Update active status
	if req.IsActive != nil {
		if *req.IsActive {
			if err := template.Activate(); err != nil {
				return nil, fmt.Errorf("failed to activate template: %w", err)
			}
		} else {
			if err := template.Deactivate(); err != nil {
				return nil, fmt.Errorf("failed to deactivate template: %w", err)
			}
		}
	}

	// Save
	if err := s.templateRepo.Update(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.Info("Template updated",
		sharedDomain.Field{Key: "template_id", Value: template.ID.String()},
	)

	return template, nil
}

// CreateNewVersionRequest contains data for creating a new template version
type CreateNewVersionRequest struct {
	TemplateID   sharedDomain.ID
	TenantID     sharedDomain.ID
	HTMLTemplate string
	CSSContent   string
	CreatedBy    sharedDomain.ID
}

// CreateNewVersion creates a new draft version of a template
func (s *TemplateService) CreateNewVersion(
	ctx context.Context,
	req CreateNewVersionRequest,
) (*domain.TemplateVersion, error) {
	// Get template
	template, err := s.templateRepo.FindByID(ctx, req.TemplateID, req.TenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Prevent creating versions for system templates
	if template.IsSystemTemplate {
		return nil, fmt.Errorf("cannot modify system templates")
	}

	// Get all versions to determine next version number
	versions, err := s.versionRepo.FindByTemplateID(ctx, req.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get versions: %w", err)
	}

	nextVersionNumber := len(versions) + 1

	// Create new version
	version, err := domain.NewTemplateVersion(
		req.TemplateID,
		nextVersionNumber,
		req.HTMLTemplate,
		req.CreatedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create version entity: %w", err)
	}

	// Set CSS content separately
	version.CSSContent = req.CSSContent

	if err := s.versionRepo.Create(ctx, version); err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	s.logger.Info("New template version created",
		sharedDomain.Field{Key: "template_id", Value: req.TemplateID.String()},
		sharedDomain.Field{Key: "version_number", Value: nextVersionNumber},
	)

	return version, nil
}

// PublishVersion publishes a template version
func (s *TemplateService) PublishVersion(
	ctx context.Context,
	versionID sharedDomain.ID,
	tenantID sharedDomain.ID,
	publishedBy sharedDomain.ID,
) error {
	// Get version
	version, err := s.versionRepo.FindByID(ctx, versionID)
	if err != nil {
		return fmt.Errorf("version not found: %w", err)
	}

	// Get template to check ownership
	template, err := s.templateRepo.FindByID(ctx, version.TemplateID, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	// Disallow publishing system template versions
	if template.IsSystemTemplate {
		return fmt.Errorf("cannot publish system template versions")
	}

	// Publish version
	version.Publish(publishedBy)

	if err := s.versionRepo.Update(ctx, version); err != nil {
		return fmt.Errorf("failed to publish version: %w", err)
	}

	// Update template's current version
	if err := template.SetActiveVersion(version.ID, version.VersionNumber, publishedBy); err != nil {
		return fmt.Errorf("failed to update template version: %w", err)
	}

	if err := s.templateRepo.Update(ctx, template); err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.Info("Template version published",
		sharedDomain.Field{Key: "template_id", Value: template.ID.String()},
		sharedDomain.Field{Key: "version_id", Value: versionID.String()},
		sharedDomain.Field{Key: "version_number", Value: version.VersionNumber},
	)

	return nil
}

// SetAsDefaultTemplate sets a template as the default for its document type
func (s *TemplateService) SetAsDefaultTemplate(
	ctx context.Context,
	templateID sharedDomain.ID,
	tenantID sharedDomain.ID,
	updatedBy sharedDomain.ID,
) error {
	template, err := s.templateRepo.FindByID(ctx, templateID, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	// Disallow changing system defaults via tenant context.
	if template.IsSystemTemplate {
		return fmt.Errorf("cannot set system template as default")
	}

	// Atomically enforce a single default per (tenant_id, document_type)
	if err := s.templateRepo.SetAsDefault(ctx, templateID, tenantID, updatedBy); err != nil {
		return fmt.Errorf("failed to set default template: %w", err)
	}

	s.logger.Info("Template set as default",
		sharedDomain.Field{Key: "template_id", Value: templateID.String()},
		sharedDomain.Field{Key: "document_type", Value: template.DocumentType},
	)

	return nil
}

// CloneTemplate creates a copy of an existing template
func (s *TemplateService) CloneTemplate(
	ctx context.Context,
	sourceTemplateID sharedDomain.ID,
	tenantID sharedDomain.ID,
	newName string,
	createdBy sharedDomain.ID,
) (*domain.Template, *domain.TemplateVersion, error) {
	// Get source template
	source, err := s.templateRepo.FindByID(ctx, sourceTemplateID, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("source template not found: %w", err)
	}

	// Get latest published version
	sourceVersion, err := s.versionRepo.GetLatestPublished(ctx, sourceTemplateID)
	if err != nil {
		return nil, nil, fmt.Errorf("no published version to clone: %w", err)
	}

	// Create new template
	req := CreateTemplateRequest{
		TenantID:           tenantID,
		DocumentType:       source.DocumentType,
		Name:               newName,
		Description:        fmt.Sprintf("Cloned from: %s", source.Name),
		Category:           source.Category,
		HTMLTemplate:       sourceVersion.HTMLTemplate,
		CSSContent:         sourceVersion.CSSContent,
		SupportedLanguages: source.SupportedLanguages,
		BasedOnTemplateID:  &sourceTemplateID,
		CreatedBy:          createdBy,
	}

	return s.CreateTemplate(ctx, req)
}

// DeleteTemplate soft deletes a template
func (s *TemplateService) DeleteTemplate(
	ctx context.Context,
	templateID sharedDomain.ID,
	tenantID sharedDomain.ID,
) error {
	template, err := s.templateRepo.FindByID(ctx, templateID, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	if template.IsSystemTemplate {
		return fmt.Errorf("cannot delete system templates")
	}

	if err := s.templateRepo.Delete(ctx, templateID, tenantID); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	s.logger.Info("Template deleted",
		sharedDomain.Field{Key: "template_id", Value: templateID.String()},
	)

	return nil
}

// RollbackTemplate rolls back a template to a previous version
func (s *TemplateService) RollbackTemplate(
	ctx context.Context,
	templateID sharedDomain.ID,
	tenantID sharedDomain.ID,
	targetVersionID *sharedDomain.ID,
	rolledBackBy sharedDomain.ID,
) (*domain.TemplateVersion, error) {
	// Get template to verify ownership and check if system template
	template, err := s.templateRepo.FindByID(ctx, templateID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Prevent rollback of system templates
	if template.IsSystemTemplate {
		return nil, fmt.Errorf("cannot rollback system templates")
	}

	// Get all versions for this template
	versions, err := s.versionRepo.FindByTemplateID(ctx, templateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template versions: %w", err)
	}

	if len(versions) == 0 {
		return nil, fmt.Errorf("no versions found for template")
	}

	var targetVersion *domain.TemplateVersion

	// If specific version ID is provided, find it
	if targetVersionID != nil {
		for _, v := range versions {
			if v.ID == *targetVersionID {
				targetVersion = v
				break
			}
		}
		if targetVersion == nil {
			return nil, fmt.Errorf("target version not found: %s", targetVersionID.String())
		}
	} else {
		// Find the previously published version
		// Sort versions by version_number desc and find the second published version
		var publishedVersions []*domain.TemplateVersion
		for _, v := range versions {
			if v.Status == domain.VersionPublished {
				publishedVersions = append(publishedVersions, v)
			}
		}

		if len(publishedVersions) < 2 {
			return nil, fmt.Errorf("no previous published version to rollback to")
		}

		// Sort by version number descending
		for i := 0; i < len(publishedVersions); i++ {
			for j := i + 1; j < len(publishedVersions); j++ {
				if publishedVersions[j].VersionNumber > publishedVersions[i].VersionNumber {
					publishedVersions[i], publishedVersions[j] = publishedVersions[j], publishedVersions[i]
				}
			}
		}

		// Get the second one (the one before current)
		targetVersion = publishedVersions[1]
	}

	// Re-point to the existing target version (no content copy)
	if err := template.SetActiveVersion(targetVersion.ID, targetVersion.VersionNumber, rolledBackBy); err != nil {
		return nil, fmt.Errorf("failed to set active version: %w", err)
	}

	if err := s.templateRepo.Update(ctx, template); err != nil {
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.Info("Template rolled back",
		sharedDomain.Field{Key: "template_id", Value: templateID.String()},
		sharedDomain.Field{Key: "target_version", Value: targetVersion.VersionNumber},
	)

	return targetVersion, nil
}

// SetActiveVersion sets a specific version as the active version for a template.
// This allows agencies to pick any published version to use for document generation.
func (s *TemplateService) SetActiveVersion(
	ctx context.Context,
	templateID sharedDomain.ID,
	versionID sharedDomain.ID,
	tenantID sharedDomain.ID,
	setBy sharedDomain.ID,
) error {
	// Get template
	template, err := s.templateRepo.FindByID(ctx, templateID, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	// Prevent modification of system templates
	if template.IsSystemTemplate {
		return fmt.Errorf("cannot modify system templates")
	}

	// Get the target version to verify it belongs to this template
	version, err := s.versionRepo.FindByID(ctx, versionID)
	if err != nil {
		return fmt.Errorf("version not found: %w", err)
	}

	if version.TemplateID != templateID {
		return fmt.Errorf("version does not belong to this template")
	}

	// Ensure the version is published
	if version.Status != domain.VersionPublished {
		return fmt.Errorf("only published versions can be set as active")
	}

	// Set as active version
	if err := template.SetActiveVersion(version.ID, version.VersionNumber, setBy); err != nil {
		return fmt.Errorf("failed to set active version: %w", err)
	}

	if err := s.templateRepo.Update(ctx, template); err != nil {
		return fmt.Errorf("failed to update template: %w", err)
	}

	s.logger.Info("Active version set",
		sharedDomain.Field{Key: "template_id", Value: templateID.String()},
		sharedDomain.Field{Key: "version_id", Value: versionID.String()},
		sharedDomain.Field{Key: "version_number", Value: version.VersionNumber},
	)

	return nil
}

// Helper methods

func (s *TemplateService) validateCreateTemplateRequest(req CreateTemplateRequest) error {
	if !req.DocumentType.IsValid() {
		return fmt.Errorf("invalid document type: %s", req.DocumentType)
	}

	if req.Name == "" {
		return fmt.Errorf("template name is required")
	}

	if req.HTMLTemplate == "" {
		return fmt.Errorf("HTML template is required")
	}

	return nil
}

func boolPtr(b bool) *bool {
	return &b
}
