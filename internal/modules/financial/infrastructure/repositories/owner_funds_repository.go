package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/application/services"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// OwnerFundsRepository reads the owner funds read model (owner_funds.sql) on the
// RLS-fenced pilot pool. It implements services.OwnerFundsReader.
type OwnerFundsRepository struct {
	pilotPool *pgxpool.Pool
}

// NewOwnerFundsRepository builds the repository.
func NewOwnerFundsRepository(pilotPool *pgxpool.Pool) *OwnerFundsRepository {
	return &OwnerFundsRepository{pilotPool: pilotPool}
}

var _ services.OwnerFundsReader = (*OwnerFundsRepository)(nil)

func (r *OwnerFundsRepository) run(ctx context.Context, tenantID sharedDomain.ID, fn func(q financialdb.Querier) error) error {
	return database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return fn(financialsqlc.NewQuerier(tx))
		})
}

// ListOwnerFundsSummaries returns one row per open owner account (or the one owner asked for).
func (r *OwnerFundsRepository) ListOwnerFundsSummaries(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, asOf time.Time) ([]services.OwnerFundsRawSummary, error) {
	params := financialdb.ListOwnerFundsSummariesParams{
		TenantID: idToPgUUID(tenantID),
		AsOf:     pgTimestamptzFromTime(asOf),
	}
	if ownerID != nil {
		params.OwnerID = idToPgUUID(*ownerID)
	}
	var out []services.OwnerFundsRawSummary
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListOwnerFundsSummaries(ctx, params)
		if err != nil {
			return err
		}
		out = make([]services.OwnerFundsRawSummary, 0, len(rows))
		for _, row := range rows {
			out = append(out, services.OwnerFundsRawSummary{
				OwnerID:         fundsUUIDString(row.OwnerID),
				AccountID:       fundsUUIDString(row.AccountID),
				OwnerName:       row.OwnerName,
				OwnerSalutation: row.OwnerSalutation,
				OwnerCode:       row.OwnerCode,
				Currency:        row.Currency,
				HasPrimaryBank:  row.HasPrimaryBank,
				PeriodStart:     row.PeriodStart.Time.UTC(),
				BroughtForward:  row.BroughtForward,
				CollectedNet:    row.CollectedNet,
				Commission:      row.Commission,
				Adjustments:     row.Adjustments,
				PropertyCount:   int(row.PropertyCount),
				Debits:          row.Debits,
				Balance:         row.Balance,
				InProgress:      row.InProgress,
				NotCleared:      row.NotCleared,
				Deferred:        row.Deferred,
				TaxReserved:     row.TaxReserved,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list owner funds summaries: %w", err)
	}
	return out, nil
}

// ListOwnerFundsLines returns the owner's movements in the period.
func (r *OwnerFundsRepository) ListOwnerFundsLines(ctx context.Context, tenantID, accountID sharedDomain.ID, periodStart, asOf time.Time) ([]services.OwnerFundsLine, error) {
	var out []services.OwnerFundsLine
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListOwnerFundsLines(ctx, financialdb.ListOwnerFundsLinesParams{
			TenantID:    idToPgUUID(tenantID),
			AccountID:   idToPgUUID(accountID),
			PeriodStart: pgTimestamptzFromTime(periodStart),
			AsOf:        pgTimestamptzFromTime(asOf),
		})
		if err != nil {
			return err
		}
		out = make([]services.OwnerFundsLine, 0, len(rows))
		for _, row := range rows {
			out = append(out, services.OwnerFundsLine{
				ID:               fundsUUIDString(row.ID),
				OccurredAt:       row.OccurredAt.Time.UTC(),
				Category:         row.Category,
				Description:      row.Description,
				Amount:           row.SignedAmount,
				Commission:       row.Commission,
				RentPeriodStart:  fundsDatePtr(row.RentPeriodStart),
				RenterName:       row.RenterName,
				RenterSalutation: row.RenterSalutation,
				PropertyTitle:    row.PropertyTitle,
				UnitNumber:       row.UnitNumber,
				Method:           row.Method,
				ReceivedOn:       fundsDatePtr(row.ReceivedOn),
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list owner funds lines: %w", err)
	}
	return out, nil
}

// ListOwnerOpenDisbursements returns the owner's disbursements not yet sent on the as-of date.
func (r *OwnerFundsRepository) ListOwnerOpenDisbursements(ctx context.Context, tenantID, ownerID sharedDomain.ID, asOf time.Time) ([]services.OwnerFundsOpenDisbursement, error) {
	var out []services.OwnerFundsOpenDisbursement
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListOwnerOpenDisbursements(ctx, financialdb.ListOwnerOpenDisbursementsParams{
			TenantID: idToPgUUID(tenantID),
			OwnerID:  idToPgUUID(ownerID),
			AsOf:     pgTimestamptzFromTime(asOf),
		})
		if err != nil {
			return err
		}
		out = make([]services.OwnerFundsOpenDisbursement, 0, len(rows))
		for _, row := range rows {
			out = append(out, services.OwnerFundsOpenDisbursement{
				ID:        fundsUUIDString(row.ID),
				CreatedAt: row.CreatedAt.Time.UTC(),
				Status:    row.Status,
				Method:    row.Method,
				Remaining: row.Remaining,
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list owner open disbursements: %w", err)
	}
	return out, nil
}

// ListOwnerUnclearedPayments returns renter payments for the owner's properties waiting to clear on
// the as-of date.
func (r *OwnerFundsRepository) ListOwnerUnclearedPayments(ctx context.Context, tenantID, ownerID sharedDomain.ID, asOf time.Time) ([]services.OwnerFundsUnclearedPayment, error) {
	var out []services.OwnerFundsUnclearedPayment
	err := r.run(ctx, tenantID, func(q financialdb.Querier) error {
		rows, err := q.ListOwnerUnclearedPayments(ctx, financialdb.ListOwnerUnclearedPaymentsParams{
			TenantID: idToPgUUID(tenantID),
			OwnerID:  idToPgUUID(ownerID),
			AsOf:     pgTimestamptzFromTime(asOf),
		})
		if err != nil {
			return err
		}
		out = make([]services.OwnerFundsUnclearedPayment, 0, len(rows))
		for _, row := range rows {
			out = append(out, services.OwnerFundsUnclearedPayment{
				ID:               fundsUUIDString(row.ID),
				PaymentDate:      fundsDatePtr(row.PaymentDate),
				Method:           row.Method,
				Amount:           row.Amount,
				RenterName:       row.RenterName,
				RenterSalutation: row.RenterSalutation,
				PropertyTitle:    row.PropertyTitle,
				UnitNumber:       row.UnitNumber,
				RentPeriodStart:  fundsDatePtr(row.RentPeriodStart),
			})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list owner uncleared payments: %w", err)
	}
	return out, nil
}

func fundsUUIDString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	return uuid.UUID(u.Bytes).String()
}

func fundsDatePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time
	return &t
}
