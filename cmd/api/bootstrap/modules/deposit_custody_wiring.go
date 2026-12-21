package modules

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantResolvers "maagi/internal/modules/tenant/application/resolvers"
	tenantRepos "maagi/internal/modules/tenant/infrastructure/repositories"
	"maagi/internal/shared/customizations"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// depositCustodyKey is the knob naming who holds a new lease's deposit.
const depositCustodyKey = "leasing.deposit_custody_default"

// depositCustodyPackReader reads the country pack's default deposit holder.
type depositCustodyPackReader interface {
	GetDepositCustodyForTenant(ctx context.Context, tenantID sharedDomain.ID) (string, error)
}

// depositCustodyDefaultAdapter implements rentalServices.DepositCustodyDefaultResolver:
// the agency's override (L2), else the country default (L1), else the platform default (L0).
type depositCustodyDefaultAdapter struct {
	snap configSnapshotReader
	pack depositCustodyPackReader
}

var (
	_ rentalServices.DepositCustodyDefaultResolver = depositCustodyDefaultAdapter{}
	_ configSnapshotReader                         = (*tenantRepos.SqlcTenantRepository)(nil)
	_ depositCustodyPackReader                     = (*tenantResolvers.PostgresCountryPackReader)(nil)
)

func (a depositCustodyDefaultAdapter) DefaultDepositCustody(ctx context.Context, tenantID sharedDomain.ID) (rentalDomain.DepositCustody, error) {
	if a.snap != nil {
		snap, err := a.snap.GetConfigLayerSnapshot(ctx, tenantID)
		if err != nil {
			return "", err
		}
		if v, ok := snap.Override(depositCustodyKey); ok {
			if s, ok := v.(string); ok && s != "" {
				return rentalDomain.DepositCustody(s), nil
			}
		}
	}
	if a.pack != nil {
		v, err := a.pack.GetDepositCustodyForTenant(ctx, tenantID)
		if err != nil {
			return "", err
		}
		if v != "" {
			return rentalDomain.DepositCustody(v), nil
		}
	}
	if d, ok := customizations.Def(depositCustodyKey); ok {
		if s, ok := d.Default.(string); ok {
			return rentalDomain.DepositCustody(s), nil
		}
	}
	return rentalDomain.DepositHeldByAgency, nil
}

// leaseDepositCustodyReader implements financialServices.LeaseDepositCustodyReader
// over rental.leases, so the financial module needs no rental-domain import.
type leaseDepositCustodyReader struct{ pool *pgxpool.Pool }

var _ financialServices.LeaseDepositCustodyReader = leaseDepositCustodyReader{}

func (r leaseDepositCustodyReader) LeaseDepositCustody(ctx context.Context, leaseID, tenantID sharedDomain.ID) (string, error) {
	var custody string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT deposit_custody FROM rental.leases WHERE id = $1`, leaseID.String()).Scan(&custody)
		})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return custody, err
}
