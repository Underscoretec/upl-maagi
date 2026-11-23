package repositories

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	financialDomain "maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// SettlementPolicySettingsReader reads the L2 tenant override of the move-out
// settlement policy from tenant.organizations.settings.settlement_policy (JSONB),
// tenant-scoped via RLS. It keeps the (driver-free) RenterAccountService /
// SettlementPolicyResolver off a GORM handle. Returns (nil, nil) when the tenant
// has no override — "this layer contributes nothing" in the customizations
// resolver — so the platform default (AGIRE) stands.
type SettlementPolicySettingsReader struct {
	pilotPool *pgxpool.Pool
}

// NewSettlementPolicySettingsReader builds the reader over the RLS-fenced pool.
func NewSettlementPolicySettingsReader(pool *pgxpool.Pool) *SettlementPolicySettingsReader {
	return &SettlementPolicySettingsReader{pilotPool: pool}
}

// SettlementPolicySettings returns the tenant's settlement-policy override, or (nil, nil)
// when none is configured — so the platform default (AGIRE) stands.
//
// CFG.5c+3c: the tenant (L2) settlement_policy was a DEAD read — nothing ever wrote it (no
// writer, no applyKnob case, no TenantSettings field; the generic PATCH /config can't set
// it), so the blob value was always absent and the reader always fell through to the L0
// default. With the organizations.settings blob dropped there is no L2 source to read, and
// none is homed (confirmed 0 tenants carry it via the pre-drop audit). This returns
// (nil, nil) so SettlementPolicyResolver resolves the L0 payments.settlement_policy default.
func (r *SettlementPolicySettingsReader) SettlementPolicySettings(_ context.Context, _ sharedDomain.ID) (*financialDomain.SettlementPolicy, error) {
	return nil, nil
}
