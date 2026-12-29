package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OwnersWithoutAccountReader lists owners with an active engagement and no open
// ledger account, across agencies (financial.find_owners_without_account, a system
// read with no agency set).
type OwnersWithoutAccountReader struct{ pool *pgxpool.Pool }

// NewOwnersWithoutAccountReader builds the reader on the application pool.
func NewOwnersWithoutAccountReader(pool *pgxpool.Pool) *OwnersWithoutAccountReader {
	return &OwnersWithoutAccountReader{pool: pool}
}

// OwnersWithoutAccount returns up to limit owners, by agency then owner.
func (r *OwnersWithoutAccountReader) OwnersWithoutAccount(ctx context.Context, limit int) ([]services.TenantOwner, error) {
	var out []services.TenantOwner
	err := database.RunInSystemTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT tenant_id::text, owner_id::text FROM financial.find_owners_without_account($1)`, limit)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var tenant, owner string
			if err := rows.Scan(&tenant, &owner); err != nil {
				return err
			}
			t, err := sharedDomain.ParseID(tenant)
			if err != nil {
				return err
			}
			o, err := sharedDomain.ParseID(owner)
			if err != nil {
				return err
			}
			out = append(out, services.TenantOwner{TenantID: t, OwnerID: o})
		}
		return rows.Err()
	})
	return out, err
}
