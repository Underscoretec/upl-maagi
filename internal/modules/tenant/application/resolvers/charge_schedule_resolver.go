// Package resolvers — charge_schedule_resolver.go
//
// ChargeScheduleResolver resolves the standard-charge schedule (barème) for a
// tenant: L0 platform default (empty) → L1 country pack → L2 tenant override,
// merged BY CODE (tenant items add onto / override the pack's). Mirrors
// FeeCatalogResolver (the other by-code resolver).
package resolvers

import (
	"context"

	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// ChargeScheduleL2Reader exposes the tenant L2 override read.
type ChargeScheduleL2Reader interface {
	GetChargeScheduleOverride(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error)
}

// ChargeScheduleL1Reader exposes the country-pack (L1) contribution. Satisfied by
// *PostgresCountryPackReader.
type ChargeScheduleL1Reader interface {
	GetChargeScheduleForTenant(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error)
}

// ChargeScheduleResolver resolves the effective charge schedule for a tenant.
type ChargeScheduleResolver struct {
	tenant ChargeScheduleL2Reader
	pack   ChargeScheduleL1Reader
	l0     *customizations.PlatformConfigProvider // L0 from config.platform_configs; nil = DefaultChargeSchedule()
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *ChargeScheduleResolver) SetL0Provider(p *customizations.PlatformConfigProvider) { r.l0 = p }

// NewChargeScheduleResolver constructs the resolver (either reader may be nil).
func NewChargeScheduleResolver(tenant ChargeScheduleL2Reader, pack ChargeScheduleL1Reader) *ChargeScheduleResolver {
	return &ChargeScheduleResolver{tenant: tenant, pack: pack}
}

// Resolve walks L0 → L1 → L2 and returns the merged schedule.
func (r *ChargeScheduleResolver) Resolve(ctx context.Context, tenantID sharedDomain.ID) (customizations.ChargeSchedule, error) {
	initial, _ := customizations.ResolveL0(ctx, r.l0, "billing.charge_schedule", customizations.DefaultChargeSchedule())
	return customizations.Resolve(ctx, customizations.Spec[customizations.ChargeSchedule]{
		Initial: initial,
		Layers: []customizations.LayerFunc[customizations.ChargeSchedule]{
			r.l1FromPack(tenantID),
			r.l2FromTenant(tenantID),
		},
		Merge: customizations.MergeChargeScheduleByCode,
		Name:  "billing.charge_schedule",
	})
}

func (r *ChargeScheduleResolver) l1FromPack(tenantID sharedDomain.ID) customizations.LayerFunc[customizations.ChargeSchedule] {
	return func(ctx context.Context) (*customizations.ChargeSchedule, error) {
		if r.pack == nil {
			return nil, nil
		}
		sched, err := r.pack.GetChargeScheduleForTenant(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(sched) == 0 {
			return nil, nil
		}
		return &sched, nil
	}
}

func (r *ChargeScheduleResolver) l2FromTenant(tenantID sharedDomain.ID) customizations.LayerFunc[customizations.ChargeSchedule] {
	return func(ctx context.Context) (*customizations.ChargeSchedule, error) {
		if r.tenant == nil {
			return nil, nil
		}
		sched, err := r.tenant.GetChargeScheduleOverride(ctx, tenantID)
		if err != nil {
			return nil, err
		}
		if len(sched) == 0 {
			return nil, nil
		}
		return &sched, nil
	}
}
