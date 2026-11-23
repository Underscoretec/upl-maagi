package repositories

// tenant_repository_move_config.go — tenant-settings (L2) accessors for the
// move-in/move-out customizations: the inspection template and the restoration
// charge schedule (barème). Split from tenant_repository.go to keep that file
// under the god-file size budget (WS C).

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/customizations"
	"maagi/internal/shared/domain"
)

// GetMoveInspectionTemplateOverride returns the tenant's L2 override for the
// move-in/move-out inspection template, or an all-empty-section template (no
// error) when the tenant has no explicit override. Mirrors GetRenterDocumentCulture;
// consumed by MoveInspectionTemplateResolver via its narrow local port.
func (r *SqlcTenantRepository) GetMoveInspectionTemplateOverride(ctx context.Context, tenantID domain.ID) (customizations.MoveInspectionTemplate, error) {
	settings, err := r.getSettings(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return customizations.MoveInspectionTemplate{}, nil
	}
	if err != nil {
		return customizations.MoveInspectionTemplate{}, fmt.Errorf("failed to get move_inspection_template for tenant %s: %w", tenantID, err)
	}
	return settings.MoveInspectionTemplate, nil
}

// UpdateMoveInspectionTemplate writes the tenant's L2 inspection-template override
// (full-replace; the caller merges onto the current override first if needed).
// Mirrors UpdatePaymentMethodCatalog's mutateSettings pattern.
func (r *SqlcTenantRepository) UpdateMoveInspectionTemplate(ctx context.Context, tenantID domain.ID, tpl customizations.MoveInspectionTemplate) error {
	// CFG.3 composite #2: dual-write blob + config.tenant_settings["inspections.move_in.templates"].
	// suppressEcho=false — an empty override is still stored; the resolver treats it as "inherit"
	// (IsEmptyOverride), so it resolves correctly at the window and after the blob drop (3c).
	return r.mutateAndDualWriteComposite(ctx, tenantID, "inspections.move_in.templates", "inspections.move_in.templates", tpl, false)
}

// GetChargeScheduleOverride returns the tenant's L2 charge-schedule (barème)
// additions/overrides, or nil (no error) when none. Consumed by
// ChargeScheduleResolver via its narrow local port.
func (r *SqlcTenantRepository) GetChargeScheduleOverride(ctx context.Context, tenantID domain.ID) (customizations.ChargeSchedule, error) {
	settings, err := r.getSettings(ctx, tenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get charge_schedule for tenant %s: %w", tenantID, err)
	}
	return settings.ChargeSchedule, nil
}

// UpdateChargeSchedule writes the tenant's L2 charge-schedule (barème) override
// (versioned via mutateSettings).
func (r *SqlcTenantRepository) UpdateChargeSchedule(ctx context.Context, tenantID domain.ID, sched customizations.ChargeSchedule) error {
	// CFG.3 composite #3: dual-write blob + config.tenant_settings["billing.charge_schedule"].
	// suppressEcho=false — an empty override is stored; the resolver treats it as inherit
	// (l2FromTenant skips len 0), so it resolves at the window and after the blob drop (3c).
	return r.mutateAndDualWriteComposite(ctx, tenantID, "charge_schedule", "billing.charge_schedule", sched, false)
}
