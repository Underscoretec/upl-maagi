package repositories

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/searchsql"
)

// findOpenByClientSQLC mirrors findOpenByClientGORM over the pilot pool.
func (r *InvoiceRepository) findOpenByClientSQLC(ctx context.Context, tenantID, clientID sharedDomain.ID) ([]*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.Invoice
	// InTenantTx (not RunInTenantTx): during an import the whole job runs in one
	// ambient tx, and the settle path must see invoices upserted earlier in that
	// same (uncommitted) tx. InTenantTx enlists in the ambient tx via a savepoint
	// when present, and falls back to a fresh tx for normal API reads.
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			rows, err := q.ListOpenInvoicesByClient(ctx, financialdb.ListOpenInvoicesByClientParams{
				TenantID: idToPgUUID(tenantID),
				ClientID: idToPgUUID(clientID),
			})
			if err != nil {
				return err
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find open invoices for client: %w", err)
	}
	return result, nil
}

func (r *InvoiceRepository) findOpenByClientAndLeaseSQLC(ctx context.Context, tenantID, clientID, leaseID sharedDomain.ID) ([]*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.Invoice
	// InTenantTx: see the findOpenByClientSQLC note — the import settle path must
	// observe invoices upserted earlier in the same ambient tx.
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			rows, err := q.ListOpenInvoicesByClientAndLease(ctx, financialdb.ListOpenInvoicesByClientAndLeaseParams{
				TenantID: idToPgUUID(tenantID),
				ClientID: idToPgUUID(clientID),
				LeaseID:  idToPgUUID(leaseID),
			})
			if err != nil {
				return err
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to find open invoices for client+lease: %w", err)
	}
	return result, nil
}

// listRecurringInvoicePeriodStartsSQLC mirrors
// listRecurringInvoicePeriodStartsGORM over the pilot pool. Tenant scoping
// comes from database.TenantFromContext(ctx) since the method carries no
// tenantID parameter, matching getByIDSQLC's convention.
func (r *InvoiceRepository) listRecurringInvoicePeriodStartsSQLC(ctx context.Context, leaseID sharedDomain.ID) ([]time.Time, error) {
	tenantID := database.TenantFromContext(ctx)
	userRole := database.UserRoleFromContext(ctx)

	result := make([]time.Time, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID, userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListRecurringInvoicePeriodStarts(ctx, idToPgUUID(leaseID))
			if err != nil {
				return err
			}
			for _, d := range rows {
				if d.Valid {
					result = append(result, d.Time)
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("list recurring invoice period starts: %w", err)
	}
	return result, nil
}

// latestRecurringInvoicesForTenantSQLC mirrors
// latestRecurringInvoicesForTenantGORM over the pilot pool.
func (r *InvoiceRepository) latestRecurringInvoicesForTenantSQLC(ctx context.Context, tenantID sharedDomain.ID) ([]LatestRecurringInvoiceRef, error) {
	userRole := database.UserRoleFromContext(ctx)

	result := make([]LatestRecurringInvoiceRef, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).ListLatestRecurringInvoicesForTenant(ctx, idToPgUUID(tenantID))
			if err != nil {
				return err
			}
			for _, row := range rows {
				result = append(result, LatestRecurringInvoiceRef{
					LeaseID:   pgUUIDToID(row.LeaseID),
					InvoiceID: pgUUIDToID(row.ID),
					Number:    row.InvoiceNumber,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("latest recurring invoices for tenant %s: %w", tenantID, err)
	}
	return result, nil
}

// getByTenantSQLC mirrors getByTenantGORM over the pilot pool.
func (r *InvoiceRepository) getByTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		result []*domain.Invoice
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountInvoicesByTenant(ctx, idToPgUUID(tenantID))
			if err != nil {
				return fmt.Errorf("count invoices: %w", err)
			}
			rows, err := q.ListInvoicesByTenant(ctx, financialdb.ListInvoicesByTenantParams{
				TenantID: idToPgUUID(tenantID), Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("get invoices: %w", err)
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// getBySearchSQLC pages invoices whose client_name OR invoice_number matches the
// (case-insensitive substring) query. Hand-written pgx (no sqlc query): a COUNT +
// a page of ids under one RLS tx, then each id hydrated via FindByID so the full
// row+items mapping is reused. Page-sized, so the per-id fetch is bounded.
func (r *InvoiceRepository) getBySearchSQLC(ctx context.Context, tenantID sharedDomain.ID, query string, limit, offset int) ([]*domain.Invoice, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	pattern := query

	var (
		ids   []sharedDomain.ID
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM financial.invoices
				 WHERE tenant_id = $1 AND `+searchsql.AnyContains([]string{"client_name", "invoice_number"}, "$2")+``,
				tenantID.String(), pattern).Scan(&total); err != nil {
				return fmt.Errorf("count search invoices: %w", err)
			}
			rows, err := tx.Query(ctx,
				`SELECT id::text FROM financial.invoices
				 WHERE tenant_id = $1 AND `+searchsql.AnyContains([]string{"client_name", "invoice_number"}, "$2")+`
				 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
				tenantID.String(), pattern, limit, offset)
			if err != nil {
				return fmt.Errorf("search invoices: %w", err)
			}
			defer rows.Close()
			for rows.Next() {
				var s string
				if err := rows.Scan(&s); err != nil {
					return err
				}
				if id, perr := sharedDomain.ParseID(s); perr == nil {
					ids = append(ids, id)
				}
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, err
	}

	result := make([]*domain.Invoice, 0, len(ids))
	for _, id := range ids {
		inv, ferr := r.FindByID(ctx, tenantID, id)
		if ferr != nil {
			return nil, 0, ferr
		}
		if inv != nil {
			result = append(result, inv)
		}
	}
	return result, total, nil
}

// getByClientSQLC mirrors getByClientGORM over the pilot pool.
func (r *InvoiceRepository) getByClientSQLC(ctx context.Context, clientID, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		result []*domain.Invoice
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountInvoicesByClient(ctx, financialdb.CountInvoicesByClientParams{
				ClientID: idToPgUUID(clientID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("count client invoices: %w", err)
			}
			rows, err := q.ListInvoicesByClient(ctx, financialdb.ListInvoicesByClientParams{
				ClientID: idToPgUUID(clientID), TenantID: idToPgUUID(tenantID),
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("get client invoices: %w", err)
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// getByStatusSQLC mirrors getByStatusGORM over the pilot pool.
func (r *InvoiceRepository) getByStatusSQLC(ctx context.Context, status domain.InvoiceStatus, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		result []*domain.Invoice
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountInvoicesByStatus(ctx, financialdb.CountInvoicesByStatusParams{
				Status: pgText(string(status)), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return fmt.Errorf("count invoices by status: %w", err)
			}
			rows, err := q.ListInvoicesByStatus(ctx, financialdb.ListInvoicesByStatusParams{
				Status: pgText(string(status)), TenantID: idToPgUUID(tenantID),
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("get invoices by status: %w", err)
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// getByDateRangeSQLC mirrors getByDateRangeGORM over the pilot pool.
func (r *InvoiceRepository) getByDateRangeSQLC(ctx context.Context, tenantID sharedDomain.ID, startDate, endDate time.Time, limit, offset int) ([]*domain.Invoice, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		result []*domain.Invoice
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountInvoicesByDateRange(ctx, financialdb.CountInvoicesByDateRangeParams{
				TenantID: idToPgUUID(tenantID), StartDate: pgTimestamptzFromTime(startDate), EndDate: pgTimestamptzFromTime(endDate),
			})
			if err != nil {
				return fmt.Errorf("count invoices by date range: %w", err)
			}
			rows, err := q.ListInvoicesByDateRange(ctx, financialdb.ListInvoicesByDateRangeParams{
				TenantID: idToPgUUID(tenantID), StartDate: pgTimestamptzFromTime(startDate), EndDate: pgTimestamptzFromTime(endDate),
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("get invoices by date range: %w", err)
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// getOverdueInvoicesSQLC mirrors getOverdueInvoicesGORM over the pilot pool.
// `now` is computed once in Go (not NOW() in SQL), matching the GORM body.
func (r *InvoiceRepository) getOverdueInvoicesSQLC(ctx context.Context, tenantID sharedDomain.ID, limit, offset int) ([]*domain.Invoice, int64, error) {
	userRole := database.UserRoleFromContext(ctx)
	now := time.Now().UTC()

	var (
		result []*domain.Invoice
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountOverdueInvoices(ctx, financialdb.CountOverdueInvoicesParams{
				TenantID: idToPgUUID(tenantID), Now: pgDateFromTime(now),
			})
			if err != nil {
				return fmt.Errorf("count overdue invoices: %w", err)
			}
			rows, err := q.ListOverdueInvoices(ctx, financialdb.ListOverdueInvoicesParams{
				TenantID: idToPgUUID(tenantID), Now: pgDateFromTime(now),
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("get overdue invoices: %w", err)
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// getByPropertySQLC mirrors getByPropertyGORM over the pilot pool (no
// pagination, no total — matches the GORM body).
func (r *InvoiceRepository) getByPropertySQLC(ctx context.Context, propertyID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.Invoice
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			rows, err := q.ListInvoicesByProperty(ctx, financialdb.ListInvoicesByPropertyParams{
				PropertyID: idToPgUUID(propertyID), TenantID: idToPgUUID(tenantID),
			})
			if err != nil {
				return err
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get invoices by property: %w", err)
	}
	return result, nil
}

// getByLeaseSQLC mirrors getByLeaseGORM over the pilot pool (no pagination,
// no total — matches the GORM body).
func (r *InvoiceRepository) getByLeaseSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*domain.Invoice, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result []*domain.Invoice
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			rows, err := q.ListInvoicesByLease(ctx, financialdb.ListInvoicesByLeaseParams{
				TenantID: idToPgUUID(tenantID), LeaseID: idToPgUUID(leaseID),
			})
			if err != nil {
				return err
			}
			result, err = attachInvoiceItemsOnTx(ctx, q, rows)
			return err
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get invoices by lease: %w", err)
	}
	return result, nil
}

// upcomingDueInvoicesForLeaseSQLC mirrors the GORM dueInvoices(...) fallback
// for UpcomingDueInvoicesForLease, running the static query that replaces the
// private raw-WHERE helper for this caller.
func (r *InvoiceRepository) upcomingDueInvoicesForLeaseSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID, today time.Time) ([]InvoiceDueRow, error) {
	userRole := database.UserRoleFromContext(ctx)

	result := make([]InvoiceDueRow, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).UpcomingDueInvoicesForLease(ctx, financialdb.UpcomingDueInvoicesForLeaseParams{
				TenantID: idToPgUUID(tenantID), LeaseID: idToPgUUID(leaseID), Today: pgDateFromTime(today),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				result = append(result, InvoiceDueRow{
					InvoiceID: pgUUIDToID(row.InvoiceID),
					LeaseID:   pgUUIDToID(row.LeaseID),
					DueDate:   row.DueDate.Time,
					Amount:    row.Amount,
					Currency:  row.Currency,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("due invoices for reminders: %w", err)
	}
	return result, nil
}

// overdueInvoicesForTenantSQLC mirrors the GORM dueInvoices(...) fallback for
// OverdueInvoicesForTenant, running the static query that replaces the
// private raw-WHERE helper for this caller.
func (r *InvoiceRepository) overdueInvoicesForTenantSQLC(ctx context.Context, tenantID sharedDomain.ID, today time.Time) ([]InvoiceDueRow, error) {
	userRole := database.UserRoleFromContext(ctx)

	result := make([]InvoiceDueRow, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).OverdueInvoicesForTenant(ctx, financialdb.OverdueInvoicesForTenantParams{
				TenantID: idToPgUUID(tenantID), Today: pgDateFromTime(today),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				result = append(result, InvoiceDueRow{
					InvoiceID: pgUUIDToID(row.InvoiceID),
					LeaseID:   pgUUIDToID(row.LeaseID),
					DueDate:   row.DueDate.Time,
					Amount:    row.Amount,
					Currency:  row.Currency,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("due invoices for reminders: %w", err)
	}
	return result, nil
}

// openInvoicesForLeaseBeforeSQLC mirrors openInvoicesForLeaseBeforeGORM over
// the pilot pool.
func (r *InvoiceRepository) openInvoicesForLeaseBeforeSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) ([]OpenInvoiceRef, error) {
	userRole := database.UserRoleFromContext(ctx)

	result := make([]OpenInvoiceRef, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).OpenInvoicesForLeaseBefore(ctx, financialdb.OpenInvoicesForLeaseBeforeParams{
				TenantID: idToPgUUID(tenantID), LeaseID: idToPgUUID(leaseID), BeforeDate: pgDateFromTime(before),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				result = append(result, OpenInvoiceRef{
					InvoiceID:     pgUUIDToID(row.ID),
					InvoiceNumber: row.InvoiceNumber,
					PeriodStart:   row.PeriodStart.Time,
					Outstanding:   row.Outstanding,
				})
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("open invoices for lease %s: %w", leaseID, err)
	}
	return result, nil
}

// renterNextDueInvoiceSQLC mirrors renterNextDueInvoiceGORM over the pilot
// pool. Returns (nil, nil) when the renter owes nothing, matching the GORM
// path's empty-slice-becomes-nil behaviour.
func (r *InvoiceRepository) renterNextDueInvoiceSQLC(ctx context.Context, renterID, tenantID sharedDomain.ID) (*RenterInvoicePaymentRow, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result *RenterInvoicePaymentRow
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).RenterNextDueInvoice(ctx, financialdb.RenterNextDueInvoiceParams{
				RenterID: idToPgUUID(renterID), TenantID: idToPgUUID(tenantID),
			})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			mapped := renterNextDueInvoiceRowToDomain(row)
			result = &mapped
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("renter next due invoice: %w", err)
	}
	return result, nil
}
