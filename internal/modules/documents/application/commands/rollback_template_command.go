package commands

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// RollbackTemplateCommand contains data for rolling back a template to a previous version
type RollbackTemplateCommand struct {
	TemplateID      sharedDomain.ID
	TenantID        sharedDomain.ID
	TargetVersionID *sharedDomain.ID // Optional: specific version to rollback to. If nil, use previous published.
	RolledBackBy    sharedDomain.ID
}

// RollbackTemplateResult contains the result of a rollback operation
type RollbackTemplateResult struct {
	VersionID     sharedDomain.ID
	VersionNumber int
}

// RollbackTemplateHandler handles template rollback commands
type RollbackTemplateHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewRollbackTemplateHandler creates a new rollback template handler
func NewRollbackTemplateHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *RollbackTemplateHandler {
	return &RollbackTemplateHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the rollback template command
func (h *RollbackTemplateHandler) Handle(ctx context.Context, cmd RollbackTemplateCommand) (*RollbackTemplateResult, error) {
	h.logger.Info("Handling RollbackTemplateCommand",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: cmd.TenantID.String()},
	)

	// Validate command
	if err := h.validateCommand(cmd); err != nil {
		return nil, fmt.Errorf("invalid command: %w", err)
	}

	// Call template service to perform rollback
	version, err := h.templateService.RollbackTemplate(
		ctx,
		cmd.TemplateID,
		cmd.TenantID,
		cmd.TargetVersionID,
		cmd.RolledBackBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to rollback template: %w", err)
	}

	h.logger.Info("Template rollback completed",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
		sharedDomain.Field{Key: "new_version_id", Value: version.ID.String()},
		sharedDomain.Field{Key: "version_number", Value: version.VersionNumber},
	)

	return &RollbackTemplateResult{
		VersionID:     version.ID,
		VersionNumber: version.VersionNumber,
	}, nil
}

// validateCommand validates the rollback template command
func (h *RollbackTemplateHandler) validateCommand(cmd RollbackTemplateCommand) error {
	if cmd.TemplateID.IsEmpty() {
		return fmt.Errorf("template_id is required")
	}

	if cmd.TenantID.IsEmpty() {
		return fmt.Errorf("tenant_id is required")
	}

	if cmd.RolledBackBy.IsEmpty() {
		return fmt.Errorf("rolled_back_by is required")
	}

	return nil
}
