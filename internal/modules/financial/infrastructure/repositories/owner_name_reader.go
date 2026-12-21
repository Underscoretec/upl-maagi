package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OwnerNameReader resolves owners' display names from their owner accounts, for
// lists that only carry owner ids (advances, lines under review).
type OwnerNameReader struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerNameReader builds the reader on the pilot pool.
func NewOwnerNameReader(pool *pgxpool.Pool) *OwnerNameReader {
	return &OwnerNameReader{pilotPool: pool}
}

// OwnerNames maps owner id → display name. Owners without an account are absent.
func (r *OwnerNameReader) OwnerNames(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	out := map[sharedDomain.ID]string{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, 0, len(ownerIDs))
	for _, id := range ownerIDs {
		ids = append(ids, idToPgUUID(id))
	}
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListOwnerNamesByOwnerIDs(ctx, financialdb.ListOwnerNamesByOwnerIDsParams{
				TenantID: idToPgUUID(tenantID),
				OwnerIds: ids,
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				if row.OwnerName.Valid && row.OwnerName.String != "" {
					out[pgUUIDToID(row.OwnerID)] = row.OwnerName.String
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to read owner names: %w", err)
	}
	return out, nil
}

// OwnerSalutations maps owner id → the person's title code. Companies, and
// owners without a title, are absent.
func (r *OwnerNameReader) OwnerSalutations(ctx context.Context, tenantID sharedDomain.ID, ownerIDs []sharedDomain.ID) (map[sharedDomain.ID]string, error) {
	out := map[sharedDomain.ID]string{}
	if len(ownerIDs) == 0 {
		return out, nil
	}
	ids := make([]pgtype.UUID, 0, len(ownerIDs))
	for _, id := range ownerIDs {
		ids = append(ids, idToPgUUID(id))
	}
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListOwnerSalutationsByIDs(ctx, financialdb.ListOwnerSalutationsByIDsParams{
				TenantID: idToPgUUID(tenantID), Ids: ids,
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				if row.Salutation != "" {
					out[pgUUIDToID(row.ID)] = row.Salutation
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to read owner salutations: %w", err)
	}
	return out, nil
}
