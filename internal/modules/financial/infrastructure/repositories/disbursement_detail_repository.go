package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// DisbursementDetailRepository reads a disbursement's ledger entries and owner statement
// (disbursement_detail.sql). It implements services.DisbursementDetailReader.
type DisbursementDetailRepository struct {
	pilotPool *pgxpool.Pool
}

// NewDisbursementDetailRepository builds the repository.
func NewDisbursementDetailRepository(pilotPool *pgxpool.Pool) *DisbursementDetailRepository {
	return &DisbursementDetailRepository{pilotPool: pilotPool}
}

var _ services.DisbursementDetailReader = (*DisbursementDetailRepository)(nil)

func (r *DisbursementDetailRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q financialdb.Querier) error) error {
	return database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(financialsqlc.NewQuerier(tx))
		})
}

// LedgerEntries returns the legs the disbursement and its partial payments posted.
func (r *DisbursementDetailRepository) LedgerEntries(ctx context.Context, tenantID, disbursementID sharedDomain.ID) ([]services.DisbursementLedgerEntry, error) {
	out := []services.DisbursementLedgerEntry{}
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListDisbursementLedgerEntries(ctx, financialdb.ListDisbursementLedgerEntriesParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID),
		})
		if err != nil {
			return err
		}
		for _, row := range rows {
			out = append(out, services.DisbursementLedgerEntry{
				AccountType: row.AccountType, EntryType: row.EntryType, Category: row.Category,
				AgencyBucket: row.AgencyBucket, Amount: row.Amount, Currency: row.Currency,
				OccurredAt: row.OccurredAt.Time.UTC(),
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("disbursement ledger entries: %w", err)
	}
	return out, nil
}

// OwnerStatement returns the owner statement the payout is on, or nil.
func (r *DisbursementDetailRepository) OwnerStatement(ctx context.Context, tenantID, disbursementID sharedDomain.ID) (*services.DisbursementOwnerStatement, error) {
	var out *services.DisbursementOwnerStatement
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.GetDisbursementOwnerStatement(ctx, financialdb.GetDisbursementOwnerStatementParams{
			TenantID: idToPgUUID(tenantID), DisbursementID: idToPgUUID(disbursementID),
		})
		if err != nil || len(rows) == 0 {
			return err
		}
		row := rows[0]
		out = &services.DisbursementOwnerStatement{ID: fundsUUIDString(row.ID), StatementNumber: row.StatementNumber, Status: row.Status}
		if row.PeriodStartDate.Valid {
			t := row.PeriodStartDate.Time.UTC()
			out.PeriodStart = &t
		}
		if row.PeriodEndDate.Valid {
			t := row.PeriodEndDate.Time.UTC()
			out.PeriodEnd = &t
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("disbursement owner statement: %w", err)
	}
	return out, nil
}
