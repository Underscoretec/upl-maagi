package services

import (
	"context"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
)

// SettlementPolicySettingsReader returns the L2 tenant override of the move-out
// settlement policy, read from tenant.organizations.settings.settlement_policy.
// Returns (nil, nil) — "this layer contributes nothing" — when the tenant has no
// override. Errors are reserved for genuine I/O / malformed-JSONB failures.
// Satisfied by the infra pgx reader (repositories.SettlementPolicySettingsReader).
type SettlementPolicySettingsReader interface {
	SettlementPolicySettings(ctx context.Context, tenantID sharedDomain.ID) (*domain.SettlementPolicy, error)
}

// SettlementPolicyResolver resolves the effective per-tenant SettlementPolicy via
// the shared customizations framework: L0 platform default (AGIRE) merged with an
// L2 tenant override. Construct once at bootstrap and reuse — stateless aside from
// the injected reader. Implements the RenterAccountService's settlementPolicyResolver
// port.
type SettlementPolicyResolver struct {
	reader SettlementPolicySettingsReader
	l0     *customizations.PlatformConfigProvider // L0 from config.platform_configs; nil = DefaultSettlementPolicy()
}

// SetL0Provider wires the DB-backed L0 provider (CFG.1c). Optional / nil-safe.
func (r *SettlementPolicyResolver) SetL0Provider(p *customizations.PlatformConfigProvider) { r.l0 = p }

// NewSettlementPolicyResolver builds the resolver. A nil reader is allowed — the
// resolver then always returns the platform default.
func NewSettlementPolicyResolver(reader SettlementPolicySettingsReader) *SettlementPolicyResolver {
	return &SettlementPolicyResolver{reader: reader}
}

// SettlementPolicyForTenant returns the effective policy for the tenant.
func (r *SettlementPolicyResolver) SettlementPolicyForTenant(ctx context.Context, tenantID sharedDomain.ID) (domain.SettlementPolicy, error) {
	l0Default, _ := customizations.ResolveL0(ctx, r.l0, "payments.settlement_policy", domain.DefaultSettlementPolicy())
	spec := customizations.Spec[domain.SettlementPolicy]{
		Name:    "payments.settlement_policy",
		Initial: l0Default, // L0 — config.platform_configs override else the Go floor
		Layers: []customizations.LayerFunc[domain.SettlementPolicy]{
			// L2 — tenant override (organizations.settings.settlement_policy).
			func(ctx context.Context) (*domain.SettlementPolicy, error) {
				if r.reader == nil {
					return nil, nil
				}
				return r.reader.SettlementPolicySettings(ctx, tenantID)
			},
		},
		// A tenant override specifies the complete policy → full replacement.
		Merge: func(_, override domain.SettlementPolicy) domain.SettlementPolicy {
			return override.Normalized()
		},
	}
	return customizations.Resolve(ctx, spec)
}
