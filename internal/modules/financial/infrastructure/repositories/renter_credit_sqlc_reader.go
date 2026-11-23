package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// renter_credit_sqlc_reader.go holds the sqlc/pgx READ implementation for
// RenterCreditRepository.BalanceByClient — a NEW seam; this repository had no
// sqlc reader before this file. Kept separate from the GORM implementation in
// renter_credit_repository.go so the GORM path can be deleted as one file
// when the reads flag is retired.
//
// AddCredit (write) stays on GORM.

// balanceByClientSQLC mirrors balanceByClientGORM over the pilot pool. The
// result is built directly from the row (not via
// sharedDomain.NewMoneyFromMinorUnits, which would coerce an empty currency
// to "XOF") so a client with no entries reads as the exact zero-value
// sharedDomain.Money{} the GORM in-app loop returns.
func (r *RenterCreditRepository) balanceByClientSQLC(ctx context.Context, tenantID, clientID sharedDomain.ID) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result sharedDomain.Money
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).SumRenterCreditByClient(ctx, financialdb.SumRenterCreditByClientParams{
				TenantID: idToPgUUID(tenantID),
				ClientID: idToPgUUID(clientID),
			})
			if err != nil {
				return err
			}
			result = sharedDomain.Money{Amount: row.Total, Currency: row.Currency}
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, err
	}
	return result, nil
}

// listByClientSQLC returns the client's credit movements oldest-first via a
// hand-rolled pgx read (the table is append-only and had no sqlc list query;
// mirrors AgencyBucketBalanceReader's raw-query style). amount is a Money-shaped
// jsonb column — extract amount/currency in SQL, same idiom as the balance sum.
func (r *RenterCreditRepository) listByClientSQLC(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]domain.RenterCreditEntry, error) {
	userRole := database.UserRoleFromContext(ctx)
	var out []domain.RenterCreditEntry
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, `
				SELECT id::text,
				       (amount->>'amount')::bigint,
				       COALESCE(amount->>'currency', ''),
				       COALESCE(reason, ''),
				       source_payment_id::text,
				       created_at
				FROM financial.renter_credit_entries
				WHERE tenant_id = $1::uuid AND client_id = $2::uuid
				ORDER BY created_at ASC, id ASC`,
				tenantID.String(), clientID.String())
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				var idStr, currency, reason string
				var amt int64
				var srcStr *string
				var createdAt time.Time
				if sErr := rows.Scan(&idStr, &amt, &currency, &reason, &srcStr, &createdAt); sErr != nil {
					return sErr
				}
				entry := domain.RenterCreditEntry{
					ClientID: clientID,
					Amount:   sharedDomain.Money{Amount: amt, Currency: currency},
					Reason:   reason,
				}
				if id, pErr := sharedDomain.ParseID(idStr); pErr == nil {
					entry.ID = id
				}
				entry.TenantID = tenantID
				entry.CreatedAt = createdAt
				if srcStr != nil && *srcStr != "" {
					if sid, pErr := sharedDomain.ParseID(*srcStr); pErr == nil {
						entry.SourcePaymentID = &sid
					}
				}
				out = append(out, entry)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, fmt.Errorf("list renter credit by client: %w", err)
	}
	return out, nil
}
