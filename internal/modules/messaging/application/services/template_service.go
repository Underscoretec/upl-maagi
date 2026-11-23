package services

import (
	"context"
	"fmt"

	"maagi/internal/modules/messaging/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// TemplateService provides business logic for message template operations
type TemplateService struct {
	templateRepo domain.TemplateRepository
	eventBus     sharedDomain.EventBus
}

// NewTemplateService creates a new template service
func NewTemplateService(
	templateRepo domain.TemplateRepository,
	eventBus sharedDomain.EventBus,
) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
		eventBus:     eventBus,
	}
}

// CreateTemplateInput contains the input for creating a template
type CreateTemplateInput struct {
	TenantID    sharedDomain.ID
	CreatedBy   sharedDomain.ID
	Name        string
	Category    domain.TemplateCategory
	Content     string
	Subject     string
	Description string
	ContentType domain.TemplateContentType
	Tags        []string
	Variables   []domain.TemplateVariable
}

// CreateTemplate creates a new message template
func (s *TemplateService) CreateTemplate(ctx context.Context, input CreateTemplateInput) (*domain.Template, error) {
	// Check for duplicate slug
	tpl, _ := domain.NewTemplate(input.TenantID, input.CreatedBy, input.Name, input.Category, input.Content)
	exists, err := s.templateRepo.SlugExists(ctx, tpl.Slug, input.TenantID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to check slug: %w", err)
	}
	if exists {
		return nil, sharedDomain.NewDomainError("slug_exists", "A template with this name already exists")
	}

	// Create the template
	tpl, err = domain.NewTemplate(input.TenantID, input.CreatedBy, input.Name, input.Category, input.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	// Set optional fields
	if input.Subject != "" {
		tpl.SetSubject(input.Subject, input.CreatedBy)
	}

	if input.Description != "" {
		tpl.Description = input.Description
	}

	if input.ContentType != "" {
		if err := tpl.SetContentType(input.ContentType, input.CreatedBy); err != nil {
			return nil, fmt.Errorf("failed to set content type: %w", err)
		}
	}

	// Add tags
	for _, tag := range input.Tags {
		tpl.AddTag(tag)
	}

	// Add variable definitions (overrides auto-extracted ones)
	for _, v := range input.Variables {
		tpl.AddVariable(v)
	}

	// Save the template
	if err := s.templateRepo.Create(ctx, tpl); err != nil {
		return nil, fmt.Errorf("failed to save template: %w", err)
	}

	// Publish domain events
	if s.eventBus != nil {
		for _, event := range tpl.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}
	tpl.ClearEvents()

	return tpl, nil
}

// GetTemplate retrieves a template by ID
func (s *TemplateService) GetTemplate(ctx context.Context, id, tenantID sharedDomain.ID) (*domain.Template, error) {
	tpl, err := s.templateRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}
	return tpl, nil
}

// GetTemplateBySlug retrieves a template by slug
func (s *TemplateService) GetTemplateBySlug(ctx context.Context, slug string, tenantID sharedDomain.ID) (*domain.Template, error) {
	tpl, err := s.templateRepo.GetBySlug(ctx, slug, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}
	return tpl, nil
}

// ListTemplates retrieves templates with filters
func (s *TemplateService) ListTemplates(ctx context.Context, tenantID sharedDomain.ID, filters domain.TemplateFilters) ([]domain.Template, int64, error) {
	templates, total, err := s.templateRepo.List(ctx, tenantID, filters)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list templates: %w", err)
	}
	return templates, total, nil
}

// UpdateTemplateInput contains the input for updating a template
type UpdateTemplateInput struct {
	ID          sharedDomain.ID
	TenantID    sharedDomain.ID
	UpdatedBy   sharedDomain.ID
	Name        *string
	Content     *string
	Subject     *string
	Description *string
	ContentType *domain.TemplateContentType
	Tags        []string
	Variables   []domain.TemplateVariable
}

// UpdateTemplate updates an existing template
func (s *TemplateService) UpdateTemplate(ctx context.Context, input UpdateTemplateInput) (*domain.Template, error) {
	tpl, err := s.templateRepo.GetByID(ctx, input.ID, input.TenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Check if system template
	if tpl.IsSystem {
		return nil, sharedDomain.NewDomainError("cannot_modify_system", "System templates cannot be modified")
	}

	// Update name if provided
	if input.Name != nil {
		// Check for duplicate slug if name is changing
		newSlug := *input.Name // Will be converted to slug
		if err := tpl.UpdateName(*input.Name, input.UpdatedBy); err != nil {
			return nil, fmt.Errorf("failed to update name: %w", err)
		}
		// Check slug uniqueness
		exists, err := s.templateRepo.SlugExists(ctx, tpl.Slug, input.TenantID, &input.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to check slug: %w", err)
		}
		if exists {
			return nil, sharedDomain.NewDomainError("slug_exists", fmt.Sprintf("A template with slug '%s' already exists", newSlug))
		}
	}

	// Update content if provided
	if input.Content != nil {
		if err := tpl.UpdateContent(*input.Content, input.UpdatedBy); err != nil {
			return nil, fmt.Errorf("failed to update content: %w", err)
		}
	}

	// Update subject if provided
	if input.Subject != nil {
		tpl.SetSubject(*input.Subject, input.UpdatedBy)
	}

	// Update description if provided
	if input.Description != nil {
		tpl.Description = *input.Description
	}

	// Update content type if provided
	if input.ContentType != nil {
		if err := tpl.SetContentType(*input.ContentType, input.UpdatedBy); err != nil {
			return nil, fmt.Errorf("failed to set content type: %w", err)
		}
	}

	// Update tags if provided
	if input.Tags != nil {
		// Clear existing tags and add new ones
		tpl.Tags = nil
		for _, tag := range input.Tags {
			tpl.AddTag(tag)
		}
	}

	// Update variables if provided
	if input.Variables != nil {
		tpl.Variables = nil
		for _, v := range input.Variables {
			tpl.AddVariable(v)
		}
	}

	tpl.UpdatedBy = input.UpdatedBy
	if err := s.templateRepo.Update(ctx, tpl); err != nil {
		return nil, fmt.Errorf("failed to save template: %w", err)
	}

	// Publish domain events
	if s.eventBus != nil {
		for _, event := range tpl.GetEvents() {
			if err := s.eventBus.Publish(ctx, event); err != nil {
				// Log error but don't fail
			}
		}
	}
	tpl.ClearEvents()

	return tpl, nil
}

// DeleteTemplate soft-deletes a template
func (s *TemplateService) DeleteTemplate(ctx context.Context, id, tenantID sharedDomain.ID) error {
	// Check if it's a system template
	tpl, err := s.templateRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	if tpl.IsSystem {
		return sharedDomain.NewDomainError("cannot_delete_system", "System templates cannot be deleted")
	}

	if err := s.templateRepo.Delete(ctx, id, tenantID); err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	return nil
}

// ActivateTemplate activates a template
func (s *TemplateService) ActivateTemplate(ctx context.Context, id, tenantID, userID sharedDomain.ID) error {
	tpl, err := s.templateRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	tpl.Activate(userID)
	if err := s.templateRepo.Update(ctx, tpl); err != nil {
		return fmt.Errorf("failed to save template: %w", err)
	}

	return nil
}

// DeactivateTemplate deactivates a template
func (s *TemplateService) DeactivateTemplate(ctx context.Context, id, tenantID, userID sharedDomain.ID) error {
	tpl, err := s.templateRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return fmt.Errorf("template not found: %w", err)
	}

	if tpl.IsSystem {
		return sharedDomain.NewDomainError("cannot_deactivate_system", "System templates cannot be deactivated")
	}

	tpl.Deactivate(userID)
	if err := s.templateRepo.Update(ctx, tpl); err != nil {
		return fmt.Errorf("failed to save template: %w", err)
	}

	return nil
}

// RenderTemplateInput contains the input for rendering a template
type RenderTemplateInput struct {
	TemplateID sharedDomain.ID
	TenantID   sharedDomain.ID
	Variables  map[string]string
}

// RenderTemplateOutput contains the output of rendering a template
type RenderTemplateOutput struct {
	Subject string
	Content string
}

// RenderTemplate renders a template with provided variables
func (s *TemplateService) RenderTemplate(ctx context.Context, input RenderTemplateInput) (*RenderTemplateOutput, error) {
	tpl, err := s.templateRepo.GetByID(ctx, input.TemplateID, input.TenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	if !tpl.IsActive {
		return nil, sharedDomain.NewDomainError("template_inactive", "Template is not active")
	}

	// Render content
	content, err := tpl.Render(input.Variables)
	if err != nil {
		return nil, fmt.Errorf("failed to render content: %w", err)
	}

	// Render subject
	subject := tpl.RenderSubject(input.Variables)

	// Increment usage count
	if err := s.templateRepo.IncrementUsage(ctx, input.TemplateID); err != nil {
		// Log error but don't fail
	}

	return &RenderTemplateOutput{
		Subject: subject,
		Content: content,
	}, nil
}

// RenderTemplateBySlug renders a template by slug with provided variables
func (s *TemplateService) RenderTemplateBySlug(ctx context.Context, slug string, tenantID sharedDomain.ID, variables map[string]string) (*RenderTemplateOutput, error) {
	tpl, err := s.templateRepo.GetBySlug(ctx, slug, tenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	return s.RenderTemplate(ctx, RenderTemplateInput{
		TemplateID: tpl.ID,
		TenantID:   tenantID,
		Variables:  variables,
	})
}

// GetTemplatesByCategory retrieves templates by category
func (s *TemplateService) GetTemplatesByCategory(ctx context.Context, tenantID sharedDomain.ID, category domain.TemplateCategory) ([]domain.Template, error) {
	templates, err := s.templateRepo.GetByCategory(ctx, tenantID, category)
	if err != nil {
		return nil, fmt.Errorf("failed to get templates: %w", err)
	}
	return templates, nil
}

// GetActiveTemplates retrieves all active templates
func (s *TemplateService) GetActiveTemplates(ctx context.Context, tenantID sharedDomain.ID) ([]domain.Template, error) {
	templates, err := s.templateRepo.GetActive(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to get templates: %w", err)
	}
	return templates, nil
}

// DuplicateTemplate creates a copy of an existing template
func (s *TemplateService) DuplicateTemplate(ctx context.Context, id, tenantID, createdBy sharedDomain.ID, newName string) (*domain.Template, error) {
	// Get original template
	original, err := s.templateRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	// Create input for new template
	input := CreateTemplateInput{
		TenantID:    tenantID,
		CreatedBy:   createdBy,
		Name:        newName,
		Category:    original.Category,
		Content:     original.Content,
		Subject:     original.Subject,
		Description: original.Description,
		ContentType: original.ContentType,
		Tags:        original.Tags,
		Variables:   original.Variables,
	}

	return s.CreateTemplate(ctx, input)
}

// ValidateTemplateVariables validates that all required variables are provided
func (s *TemplateService) ValidateTemplateVariables(ctx context.Context, id, tenantID sharedDomain.ID, variables map[string]string) ([]string, error) {
	tpl, err := s.templateRepo.GetByID(ctx, id, tenantID)
	if err != nil {
		return nil, fmt.Errorf("template not found: %w", err)
	}

	var missing []string
	for _, v := range tpl.Variables {
		if v.Required {
			if _, ok := variables[v.Name]; !ok {
				missing = append(missing, v.Name)
			}
		}
	}

	return missing, nil
}
