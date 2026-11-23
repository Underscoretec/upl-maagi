package modules

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// moveInspectionTemplateResolverPort is the narrow slice of
// tenantResolvers.MoveInspectionTemplateResolver the rental move-event service
// needs: the merged (platform → country-pack → tenant-override) inspection
// template for a tenant. Declared locally (same pattern as feeCatalogResolverPort)
// so this file doesn't import the tenant resolvers package just for the type.
//
// No value-mapping adapter is needed here — the resolver already returns the
// module-neutral customizations.MoveInspectionTemplate the rental service's own
// port speaks, so the concrete resolver is handed straight to
// MoveEventService.WithInspectionTemplateResolver.
type moveInspectionTemplateResolverPort interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID, furnished bool) (customizations.MoveInspectionTemplate, error)
}

// moveInspectionTemplateStorePort is the narrow read/write slice of the tenant
// repository the move-event service needs for the L2-override editor (increment
// 2b): read the raw tenant override, and persist it (versioned by the repo).
// Satisfied by *tenantRepos.SqlcTenantRepository.
type moveInspectionTemplateStorePort interface {
	GetMoveInspectionTemplateOverride(ctx context.Context, tenantID sharedDomain.ID) (customizations.MoveInspectionTemplate, error)
	UpdateMoveInspectionTemplate(ctx context.Context, tenantID sharedDomain.ID, tpl customizations.MoveInspectionTemplate) error
}

// chargeScheduleResolverPort is the narrow resolve slice of
// tenantResolvers.ChargeScheduleResolver the settlement workspace needs (the
// barème picker). Satisfied by the registered resolver.
type chargeScheduleResolverPort interface {
	Resolve(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error)
}

// chargeScheduleStorePort is the tenant repo's L2 charge-schedule read/write slice,
// backing the barème editor. Satisfied by *tenantRepos.SqlcTenantRepository.
type chargeScheduleStorePort interface {
	GetChargeScheduleOverride(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error)
	UpdateChargeSchedule(ctx context.Context, tenantID sharedDomain.ID, sched customizations.ChargeSchedule) error
}
