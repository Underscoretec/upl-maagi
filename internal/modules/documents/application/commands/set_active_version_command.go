package commands

import (
	"context"
	"fmt"

	"maagi/internal/modules/documents/application/services"
	sharedDomain "maagi/internal/shared/domain"
)

// SetActiveVersionCommand contains data for setting a template's active version
type SetActiveVersionCommand struct {
	TemplateID sharedDomain.ID
	VersionID  sharedDomain.ID
	TenantID   sharedDomain.ID
	SetBy      sharedDomain.ID
}

// SetActiveVersionHandler handles set active version commands
type SetActiveVersionHandler struct {
	templateService *services.TemplateService
	logger          sharedDomain.Logger
}

// NewSetActiveVersionHandler creates a new handler
func NewSetActiveVersionHandler(
	templateService *services.TemplateService,
	logger sharedDomain.Logger,
) *SetActiveVersionHandler {
	return &SetActiveVersionHandler{
		templateService: templateService,
		logger:          logger,
	}
}

// Handle executes the set active version command
func (h *SetActiveVersionHandler) Handle(ctx context.Context, cmd SetActiveVersionCommand) error {
	h.logger.Info("Handling SetActiveVersionCommand",
		sharedDomain.Field{Key: "template_id", Value: cmd.TemplateID.String()},
		sharedDomain.Field{Key: "version_id", Value: cmd.VersionID.String()},
	)

	if cmd.TemplateID.IsEmpty() || cmd.VersionID.IsEmpty() || cmd.TenantID.IsEmpty() || cmd.SetBy.IsEmpty() {
		return fmt.Errorf("template_id, version_id, tenant_id, and set_by are required")
	}

	return h.templateService.SetActiveVersion(ctx, cmd.TemplateID, cmd.VersionID, cmd.TenantID, cmd.SetBy)
}
