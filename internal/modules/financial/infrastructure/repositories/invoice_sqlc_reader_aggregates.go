package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"maagi/internal/modules/financial/domain"
	financialsqlc "maagi/internal/modules/financial/infrastructure/sqlc"
	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// getInvoiceStatsSQLC mirrors getInvoiceStatsGORM over the pilot pool,
// merging the GORM path's Count + Select into a single query (both share the
// identical WHERE clause, so one round trip produces the same result).
// CollectionRate/AvgPaymentTime are computed in Go exactly as the GORM path
// does.
func (r *InvoiceRepository) getInvoiceStatsSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (*domain.InvoiceStats, error) {
	userRole := database.UserRoleFromContext(ctx)
	stats := &domain.InvoiceStats{
		TenantID: tenantID,
		Period:   fmt.Sprintf("%s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
	}

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).GetInvoiceStats(ctx, financialdb.GetInvoiceStatsParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return err
			}
			stats.TotalInvoices = row.TotalInvoices
			stats.TotalAmount = sharedDomain.Money{Amount: row.TotalAmount, Currency: "XOF"} // Default currency, matching GORM
			stats.PaidAmount = sharedDomain.Money{Amount: row.PaidAmount, Currency: "XOF"}
			stats.OutstandingAmount = sharedDomain.Money{Amount: row.OutstandingAmount, Currency: "XOF"}
			stats.OverdueAmount = sharedDomain.Money{Amount: row.OverdueAmount, Currency: "XOF"}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to aggregate invoice amounts: %w", err)
	}

	if stats.TotalAmount.Amount > 0 {
		stats.CollectionRate = float64(stats.PaidAmount.Amount) / float64(stats.TotalAmount.Amount) * 100
	}
	stats.AvgPaymentTime = 14 // Default to 14 days, matching GORM

	return stats, nil
}

// CollectionStatsByDueWindow returns the billed total and paid amount (minor
// units) across the tenant's billed invoices whose due_date falls in [from, to)
// — the basis for the Home/Overview "rent collection" rate. Keyed on due_date
// (rent *due* in the window), NOT created_at, so the figure reads as
// "of rent due this period, how much is collected" rather than being skewed by
// when invoices happened to be generated. Drafts and cancelled invoices are
// excluded. Reuses the same jsonb ->>'amount' extraction as GetInvoiceStats.
func (r *InvoiceRepository) CollectionStatsByDueWindow(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (paidMinor, totalMinor int64, err error) {
	userRole := database.UserRoleFromContext(ctx)
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `
				SELECT
				    COALESCE(SUM((total_amount_json->>'amount')::bigint), 0)::bigint AS total_amount,
				    COALESCE(SUM((paid_amount_json->>'amount')::bigint), 0)::bigint AS paid_amount
				FROM financial.invoices
				WHERE tenant_id = $1
				  AND status NOT IN ('draft', 'cancelled')
				  AND due_date >= $2 AND due_date < $3`,
				idToPgUUID(tenantID), pgTimestamptzFromTime(from), pgTimestamptzFromTime(to),
			).Scan(&totalMinor, &paidMinor)
		})
	if err != nil {
		return 0, 0, fmt.Errorf("collection stats by due window: %w", err)
	}
	return paidMinor, totalMinor, nil
}

// outstandingByLeaseSQLC mirrors outstandingByLeaseGORM over the pilot pool.
func (r *InvoiceRepository) outstandingByLeaseSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID) (sharedDomain.Money, error) {
	userRole := database.UserRoleFromContext(ctx)

	var result sharedDomain.Money
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).OutstandingByLease(ctx, financialdb.OutstandingByLeaseParams{
				TenantID: idToPgUUID(tenantID),
				LeaseID:  idToPgUUID(leaseID),
			})
			if err != nil {
				return err
			}
			result = sharedDomain.NewMoneyFromMinorUnits(row.Total, row.Currency)
			return nil
		})
	if err != nil {
		return sharedDomain.Money{}, fmt.Errorf("outstanding by lease %s: %w", leaseID, err)
	}
	return result, nil
}

// outstandingByLeasesSQLC mirrors outstandingByLeaseSQLC, batched over a set
// of leases in one query (N+1 fix for the renter-statements List() seam — see
// RenterStatementSource). A lease absent from the result map has zero billed
// invoices; the caller defaults it to zero, exactly as outstandingByLeaseSQLC
// would for that lease alone.
func (r *InvoiceRepository) outstandingByLeasesSQLC(ctx context.Context, tenantID sharedDomain.ID, leaseIDs []sharedDomain.ID) (map[string]sharedDomain.Money, error) {
	result := make(map[string]sharedDomain.Money, len(leaseIDs))
	if len(leaseIDs) == 0 {
		return result, nil
	}
	userRole := database.UserRoleFromContext(ctx)

	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).OutstandingByLeases(ctx, financialdb.OutstandingByLeasesParams{
				TenantID: idToPgUUID(tenantID),
				LeaseIds: idsToPgUUIDs(leaseIDs),
			})
			if err != nil {
				return err
			}
			for _, row := range rows {
				id := pgUUIDToID(row.LeaseID)
				result[id.String()] = sharedDomain.NewMoneyFromMinorUnits(row.Total, row.Currency)
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("outstanding by leases: %w", err)
	}
	return result, nil
}

// arrearsForLeaseBeforeSQLC mirrors arrearsForLeaseBeforeGORM over the pilot
// pool.
func (r *InvoiceRepository) arrearsForLeaseBeforeSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) (LeaseArrearsBefore, error) {
	userRole := database.UserRoleFromContext(ctx)

	var out LeaseArrearsBefore
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).ArrearsForLeaseBefore(ctx, financialdb.ArrearsForLeaseBeforeParams{
				TenantID:   idToPgUUID(tenantID),
				LeaseID:    idToPgUUID(leaseID),
				BeforeDate: pgDateFromTime(before),
			})
			if err != nil {
				return err
			}
			out.Amount = row.Total
			out.Count = int(row.Cnt)
			if fp := pgDateToTimePtr(row.FirstPeriod); fp != nil {
				out.FirstPeriod = *fp
			}
			if lp := pgDateToTimePtr(row.LastPeriod); lp != nil {
				out.LastPeriod = *lp
			}
			return nil
		})
	if err != nil {
		return LeaseArrearsBefore{}, fmt.Errorf("arrears for lease %s: %w", leaseID, err)
	}
	return out, nil
}

// leaseInvoiceSummaryFiguresForLeaseSQLC mirrors
// leaseInvoiceSummaryFiguresForLeaseGORM over the pilot pool.
func (r *InvoiceRepository) leaseInvoiceSummaryFiguresForLeaseSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd, asOf time.Time) (LeaseInvoiceSummaryFigures, error) {
	userRole := database.UserRoleFromContext(ctx)

	var out LeaseInvoiceSummaryFigures
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			row, err := financialsqlc.NewQuerier(tx).LeaseInvoiceSummaryFiguresForLease(ctx, financialdb.LeaseInvoiceSummaryFiguresForLeaseParams{
				TenantID:    idToPgUUID(tenantID),
				LeaseID:     idToPgUUID(leaseID),
				PeriodStart: pgDateFromTime(periodStart),
				PeriodEnd:   pgDateFromTime(periodEnd),
				AsOf:        pgDateFromTime(asOf),
			})
			if err != nil {
				return err
			}
			out = LeaseInvoiceSummaryFigures{
				Billed:          row.Billed,
				Collected:       row.Collected,
				BilledToDate:    row.BilledToDate,
				CollectedToDate: row.CollectedToDate,
				ArrearsDue:      row.ArrearsDue,
				ScheduledAhead:  row.ScheduledAhead,
				Expected:        int(row.Expected),
				Received:        int(row.Received),
				Overdue:         int(row.Overdue),
			}
			return nil
		})
	if err != nil {
		return LeaseInvoiceSummaryFigures{}, fmt.Errorf("lease invoice summary figures for lease %s: %w", leaseID, err)
	}
	return out, nil
}

// Commissionable-recovered SQL fragments (2c) — shared by the single-period and
// batched owner-statement readers so the eligibility rule lives in ONE place.
//
// commissionableItemsJoin aggregates each invoice's commissionable vs all-line
// totals; the eligibility CASE mirrors domain.IsCommissionEligibleItem exactly
// (rent/prepaid eligible; deposit/fee/…/tax excluded; blank-kind → category
// fallback). commissionableScaledSum scales each allocation by its invoice's
// commissionable fraction (fraction 1 when the invoice has no items).
const commissionableItemsJoin = `
	LEFT JOIN (
	    SELECT ii.invoice_id,
	        SUM((ii.total_price->>'amount')::bigint) AS all_total,
	        SUM((ii.total_price->>'amount')::bigint) FILTER (WHERE
	            CASE
	                WHEN ii.kind IN ('rent','prepaid_rent') THEN true
	                WHEN ii.kind IN ('deposit','fee','discount','penalty','credit','tax','commission','rent_withholding') THEN false
	                WHEN lower(coalesce(ii.category,'')) LIKE '%deposit%'
	                     OR lower(coalesce(ii.category,'')) LIKE '%fee%' THEN false
	                ELSE true
	            END
	        ) AS commissionable_total
	    FROM financial.invoice_items ii
	    GROUP BY ii.invoice_id
	) it ON it.invoice_id = i.id`

const commissionableScaledSum = `COALESCE(SUM(
	    ((a.amount->>'amount')::bigint)::numeric
	    * CASE WHEN it.all_total > 0
	           THEN it.commissionable_total::numeric / it.all_total::numeric
	           ELSE 1 END
	), 0)::bigint`

// ownerStatementFiguresForLeaseSQLC mirrors ownerStatementFiguresForLeaseGORM
// over the pilot pool. Arrears reuses the exported ArrearsForLeaseBefore
// (which does its own pilotPool dispatch, exactly as the GORM body calls the
// exported method rather than its own GORM-only sibling); the billed/unpaid
// and recovered figures run as two queries in one shared tx.
func (r *InvoiceRepository) ownerStatementFiguresForLeaseSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart, periodEnd time.Time) (OwnerStatementLeaseFigures, error) {
	var out OwnerStatementLeaseFigures

	arr, err := r.ArrearsForLeaseBefore(ctx, leaseID, tenantID, periodStart)
	if err != nil {
		return out, err
	}
	out.Arrears = arr.Amount

	userRole := database.UserRoleFromContext(ctx)
	err = database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			billed, err := q.OwnerStatementBilledFiguresForLease(ctx, financialdb.OwnerStatementBilledFiguresForLeaseParams{
				TenantID:    idToPgUUID(tenantID),
				LeaseID:     idToPgUUID(leaseID),
				PeriodStart: pgDateFromTime(periodStart),
				PeriodEnd:   pgDateFromTime(periodEnd),
			})
			if err != nil {
				return fmt.Errorf("owner-statement billed figures for lease %s: %w", leaseID, err)
			}
			out.RentDue = billed.RentDue
			out.Unpaid = billed.Unpaid

			withheld, err := q.OwnerStatementWithheldForLease(ctx, financialdb.OwnerStatementWithheldForLeaseParams{
				TenantID:    idToPgUUID(tenantID),
				LeaseID:     idToPgUUID(leaseID),
				PeriodStart: pgDateFromTime(periodStart),
				PeriodEnd:   pgDateFromTime(periodEnd),
			})
			if err != nil {
				return fmt.Errorf("owner-statement withheld for lease %s: %w", leaseID, err)
			}
			out.Withheld = withheld

			recovered, err := q.OwnerStatementRecoveredForLease(ctx, financialdb.OwnerStatementRecoveredForLeaseParams{
				TenantID:    idToPgUUID(tenantID),
				LeaseID:     idToPgUUID(leaseID),
				PeriodStart: pgTimestamptzFromTime(periodStart),
				PeriodEnd:   pgTimestamptzFromTime(periodEnd),
			})
			if err != nil {
				return fmt.Errorf("owner-statement recovered figure for lease %s: %w", leaseID, err)
			}
			out.Recovered = recovered

			// Commissionable-recovered (2c): each allocation scaled by its
			// invoice's commissionable fraction (rent/prepaid ÷ all lines). Raw
			// query on the same tx — the eligibility CASE mirrors
			// domain.IsCommissionEligibleItem (incl. the blank-kind category
			// fallback). An invoice with no items defaults to fraction 1 (fully
			// commissionable), matching the legacy recovered×rate behaviour.
			if err := tx.QueryRow(ctx, `
				SELECT `+commissionableScaledSum+` AS commissionable_recovered
				FROM financial.payment_allocations a
				JOIN financial.invoices i ON i.id = a.invoice_id`+commissionableItemsJoin+`
				WHERE i.tenant_id = $1
				  AND (i.lease_id = $2 OR i.contract_id = $2)
				  AND a.applied_at >= $3
				  AND a.applied_at <= $4`,
				idToPgUUID(tenantID), idToPgUUID(leaseID),
				pgTimestamptzFromTime(periodStart), pgTimestamptzFromTime(periodEnd),
			).Scan(&out.CommissionableRecovered); err != nil {
				return fmt.Errorf("owner-statement commissionable-recovered for lease %s: %w", leaseID, err)
			}

			// Posted commission (§8): Σ of the agency_commission ledger legs keyed
			// by the period's settlement allocations. LegCount>0 means commission
			// WAS booked for this period (even if 0), so the statement sums the
			// posted figure; 0 means none was posted (legacy / pre-conversion) and
			// the caller re-computes.
			pc, err := q.OwnerStatementPostedCommissionForLease(ctx, financialdb.OwnerStatementPostedCommissionForLeaseParams{
				TenantID:    idToPgUUID(tenantID),
				LeaseID:     idToPgUUID(leaseID),
				PeriodStart: pgTimestamptzFromTime(periodStart),
				PeriodEnd:   pgTimestamptzFromTime(periodEnd),
			})
			if err != nil {
				return fmt.Errorf("owner-statement posted-commission for lease %s: %w", leaseID, err)
			}
			out.PostedCommission = pc.PostedCommission
			out.HasPostedCommission = pc.LegCount > 0
			return nil
		})
	if err != nil {
		return OwnerStatementLeaseFigures{}, err
	}
	return out, nil
}

// invoiceModeTenantTotalsForPeriodSQLC mirrors
// invoiceModeTenantTotalsForPeriodGORM over the pilot pool: two queries
// (billed/outstanding, then collected) in one shared tx.
func (r *InvoiceRepository) invoiceModeTenantTotalsForPeriodSQLC(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (InvoiceModeTenantTotals, error) {
	userRole := database.UserRoleFromContext(ctx)

	var out InvoiceModeTenantTotals
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)

			billed, err := q.InvoiceModeTenantBilledTotals(ctx, financialdb.InvoiceModeTenantBilledTotalsParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgDateFromTime(from),
				ToDate:   pgDateFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("invoice-mode tenant billed totals: %w", err)
			}
			out.Billed = billed.Billed
			out.Outstanding = billed.Outstanding

			collected, err := q.InvoiceModeTenantCollectedTotal(ctx, financialdb.InvoiceModeTenantCollectedTotalParams{
				TenantID: idToPgUUID(tenantID),
				FromDate: pgTimestamptzFromTime(from),
				ToDate:   pgTimestamptzFromTime(to),
			})
			if err != nil {
				return fmt.Errorf("invoice-mode tenant collected totals: %w", err)
			}
			out.Collected = collected
			return nil
		})
	if err != nil {
		return InvoiceModeTenantTotals{}, err
	}
	return out, nil
}

// agencyInvoicePaymentsSQLC mirrors agencyInvoicePaymentsGORM over the pilot
// pool. The GORM `filter` switch (all/overdue/pending/due_range) decomposes
// into independent optional predicates bound as nargs: "overdue" sets
// due_before=today and require_outstanding=true, "pending" sets
// due_after_or_eq=today and require_outstanding=true, "due_range" sets
// due_range_from/to, and "all" leaves every narg NULL and
// require_outstanding false (a no-op filter, matching the GORM switch's "all"
// branch). Unknown filters are rejected in Go before any query runs, matching
// the GORM body's early-return (same error string, no DB round trip either
// way).
func (r *InvoiceRepository) agencyInvoicePaymentsSQLC(ctx context.Context, tenantID sharedDomain.ID, filter string, from, to time.Time, limit, offset int) ([]AgencyInvoicePaymentRow, int64, error) {
	var (
		dueBefore, dueAfterOrEq, dueRangeFrom, dueRangeTo pgtype.Timestamptz
		requireOutstanding                                bool
	)
	switch filter {
	case "overdue":
		dueBefore = pgTimestamptzFromTime(time.Now().UTC())
		requireOutstanding = true
	case "pending":
		dueAfterOrEq = pgTimestamptzFromTime(time.Now().UTC())
		requireOutstanding = true
	case "due_range":
		dueRangeFrom = pgTimestamptzFromTime(from)
		dueRangeTo = pgTimestamptzFromTime(to)
	case "all":
		// every narg stays NULL, requireOutstanding stays false: no-op filter.
	default:
		return nil, 0, fmt.Errorf("agency invoice payments: unknown filter %q", filter)
	}

	userRole := database.UserRoleFromContext(ctx)
	var (
		result []AgencyInvoicePaymentRow
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountAgencyInvoicePayments(ctx, financialdb.CountAgencyInvoicePaymentsParams{
				TenantID: idToPgUUID(tenantID), DueBefore: dueBefore, DueAfterOrEq: dueAfterOrEq,
				RequireOutstanding: requireOutstanding, DueRangeFrom: dueRangeFrom, DueRangeTo: dueRangeTo,
			})
			if err != nil {
				return fmt.Errorf("count agency invoice payments: %w", err)
			}
			rows, err := q.ListAgencyInvoicePayments(ctx, financialdb.ListAgencyInvoicePaymentsParams{
				TenantID: idToPgUUID(tenantID), DueBefore: dueBefore, DueAfterOrEq: dueAfterOrEq,
				RequireOutstanding: requireOutstanding, DueRangeFrom: dueRangeFrom, DueRangeTo: dueRangeTo,
				Off: int32(offset), Lim: int32(limit),
			})
			if err != nil {
				return fmt.Errorf("list agency invoice payments: %w", err)
			}
			result = make([]AgencyInvoicePaymentRow, 0, len(rows))
			for _, row := range rows {
				result = append(result, AgencyInvoicePaymentRow{
					InvoiceID:   pgUUIDToID(row.InvoiceID),
					LeaseID:     pgUUIDToID(row.LeaseID),
					DueDate:     row.DueDate.Time,
					TotalAmount: row.TotalAmount,
					Outstanding: row.Outstanding,
					Currency:    row.Currency,
					Status:      row.Status.String,
				})
			}
			return nil
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// renterInvoicePaymentsSQLC mirrors renterInvoicePaymentsGORM over the pilot
// pool. year/leaseID/status each ride an independent sqlc.narg: a zero year,
// a nil/empty leaseID, or a status outside {paid,overdue,partial,pending} all
// map to a NULL narg (filter disabled), matching the GORM body's `if year > 0`,
// `if leaseID != nil && !leaseID.IsEmpty()`, and status switch-with-no-default
// exactly (an unrecognised status string is silently ignored, not rejected).
func (r *InvoiceRepository) renterInvoicePaymentsSQLC(ctx context.Context, renterID, tenantID sharedDomain.ID, year int, leaseID *sharedDomain.ID, status string, limit, offset int) ([]RenterInvoicePaymentRow, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	yearArg := pgtype.Int4{}
	if year > 0 {
		yearArg = pgInt4(year)
	}
	leaseArg := pgtype.UUID{}
	if leaseID != nil && !leaseID.IsEmpty() {
		leaseArg = idToPgUUID(*leaseID)
	}
	statusArg := pgtype.Text{}
	switch status {
	case "paid", "overdue", "partial", "pending":
		statusArg = pgText(status)
	}

	var (
		result []RenterInvoicePaymentRow
		total  int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			var err error
			total, err = q.CountRenterInvoicePayments(ctx, financialdb.CountRenterInvoicePaymentsParams{
				RenterID: idToPgUUID(renterID), TenantID: idToPgUUID(tenantID),
				Year: yearArg, LeaseID: leaseArg, Status: statusArg,
			})
			if err != nil {
				return fmt.Errorf("count renter invoice payments: %w", err)
			}
			rows, err := q.ListRenterInvoicePayments(ctx, financialdb.ListRenterInvoicePaymentsParams{
				RenterID: idToPgUUID(renterID), TenantID: idToPgUUID(tenantID),
				Year: yearArg, LeaseID: leaseArg, Status: statusArg,
				Lim: int32(limit), Off: int32(offset),
			})
			if err != nil {
				return fmt.Errorf("list renter invoice payments: %w", err)
			}
			result = make([]RenterInvoicePaymentRow, 0, len(rows))
			for _, row := range rows {
				result = append(result, listRenterInvoicePaymentRowToDomain(row))
			}
			return nil
		})
	if err != nil {
		return nil, 0, err
	}
	return result, total, nil
}

// getRevenueByPeriodSQLC backs GetRevenueByPeriod with a CORRECTED
// implementation, not a bug-for-bug port of getRevenueByPeriodGORM. The GORM
// body queries the unqualified "invoices" table (missing the "financial."
// schema prefix — it would resolve against whatever schema happens to be
// first on the connection's search_path, not necessarily financial) and SUMs
// the legacy plain-numeric total_amount column into a domain.RevenueData.Amount
// field typed sharedDomain.Money, whose Scan() expects a JSON-shaped value, not
// a bare numeric — scanning a raw numeric into it fails. Both bugs are
// confirmed dead: `grep -rn "GetRevenueByPeriod"` outside this file/tests turns
// up only two MockInvoiceRepository stubs satisfying the interface — zero
// production callers exercise the real GORM body. Since there is no working
// behaviour to faithfully preserve, this sqlc path uses financial.invoices and
// extracts the Money-shaped total_amount_json column the same way every other
// invoice aggregate in this file does, making it the first actually-working
// implementation; getRevenueByPeriodGORM is left untouched (still broken) as
// the fallback when the pilot is off, per the "GORM logic untouched" rule.
func (r *InvoiceRepository) getRevenueByPeriodSQLC(ctx context.Context, tenantID sharedDomain.ID, period string, from, to time.Time) ([]*domain.RevenueData, error) {
	userRole := database.UserRoleFromContext(ctx)

	result := make([]*domain.RevenueData, 0)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			q := financialsqlc.NewQuerier(tx)
			switch period {
			case "week":
				rows, err := q.InvoiceRevenueByWeek(ctx, financialdb.InvoiceRevenueByWeekParams{
					TenantID: idToPgUUID(tenantID), FromDate: pgTimestamptzFromTime(from), ToDate: pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					result = append(result, &domain.RevenueData{
						Period: row.Period,
						Amount: sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
						Count:  row.Count,
					})
				}
			case "month":
				rows, err := q.InvoiceRevenueByMonth(ctx, financialdb.InvoiceRevenueByMonthParams{
					TenantID: idToPgUUID(tenantID), FromDate: pgTimestamptzFromTime(from), ToDate: pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					result = append(result, &domain.RevenueData{
						Period: row.Period,
						Amount: sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
						Count:  row.Count,
					})
				}
			default: // "day" and any unrecognised period, matching the GORM switch's default
				rows, err := q.InvoiceRevenueByDay(ctx, financialdb.InvoiceRevenueByDayParams{
					TenantID: idToPgUUID(tenantID), FromDate: pgTimestamptzFromTime(from), ToDate: pgTimestamptzFromTime(to),
				})
				if err != nil {
					return err
				}
				for _, row := range rows {
					result = append(result, &domain.RevenueData{
						Period: row.Period,
						Amount: sharedDomain.Money{Amount: row.Amount, Currency: "XOF"},
						Count:  row.Count,
					})
				}
			}
			return nil
		})
	if err != nil {
		return nil, fmt.Errorf("failed to get revenue by period: %w", err)
	}
	return result, nil
}

// ownerStatementFiguresForLeaseMonthsSQLC returns all 12 months of a lease's
// owner-statement figures in a single round-trip (the batched equivalent of 12×
// ownerStatementFiguresForLeaseSQLC). Each month's figures match the per-period
// query for that month: rent_due/unpaid from invoices billed in the month,
// recovered from allocations applied in the month, arrears = still-outstanding
// invoices whose period starts before the month. Index 0 = January.
func (r *InvoiceRepository) ownerStatementFiguresForLeaseMonthsSQLC(ctx context.Context, leaseID, tenantID sharedDomain.ID, year int) ([12]OwnerStatementLeaseFigures, error) {
	var out [12]OwnerStatementLeaseFigures
	userRole := database.UserRoleFromContext(ctx)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			rows, err := financialsqlc.NewQuerier(tx).OwnerStatementMonthlyFiguresForLease(ctx, financialdb.OwnerStatementMonthlyFiguresForLeaseParams{
				TenantID: idToPgUUID(tenantID),
				LeaseID:  idToPgUUID(leaseID),
				Year:     int32(year),
			})
			if err != nil {
				return fmt.Errorf("owner-statement monthly figures for lease %s: %w", leaseID, err)
			}
			for _, row := range rows {
				m := int(row.Month)
				if m < 1 || m > 12 {
					continue
				}
				out[m-1] = OwnerStatementLeaseFigures{
					Arrears:   row.Arrears,
					RentDue:   row.RentDue,
					Recovered: row.Recovered,
					Unpaid:    row.Unpaid,
				}
			}

			// Commissionable-recovered per month (2c) — same bucketing as the
			// monthly `recovered` CTE (date_trunc month on applied_at, same year
			// window), scaled by each invoice's commissionable fraction.
			crRows, err := tx.Query(ctx, `
				SELECT EXTRACT(MONTH FROM date_trunc('month', a.applied_at))::int AS month,
				       `+commissionableScaledSum+` AS commissionable_recovered
				FROM financial.payment_allocations a
				JOIN financial.invoices i ON i.id = a.invoice_id`+commissionableItemsJoin+`
				WHERE i.tenant_id = $1
				  AND (i.lease_id = $2 OR i.contract_id = $2)
				  AND a.applied_at >= make_date($3::int, 1, 1)
				  AND a.applied_at <  make_date($3::int + 1, 1, 1)
				GROUP BY date_trunc('month', a.applied_at)`,
				idToPgUUID(tenantID), idToPgUUID(leaseID), int32(year))
			if err != nil {
				return fmt.Errorf("owner-statement monthly commissionable-recovered for lease %s: %w", leaseID, err)
			}
			defer crRows.Close()
			for crRows.Next() {
				var m int
				var cr int64
				if err := crRows.Scan(&m, &cr); err != nil {
					return fmt.Errorf("scan monthly commissionable-recovered: %w", err)
				}
				if m >= 1 && m <= 12 {
					out[m-1].CommissionableRecovered = cr
				}
			}
			if err := crRows.Err(); err != nil {
				return err
			}

			// Renter withholding per month, on the invoices billed in the month.
			wRows, err := financialsqlc.NewQuerier(tx).OwnerStatementMonthlyWithheldForLease(ctx, financialdb.OwnerStatementMonthlyWithheldForLeaseParams{
				TenantID: idToPgUUID(tenantID),
				LeaseID:  idToPgUUID(leaseID),
				Year:     int32(year),
			})
			if err != nil {
				return fmt.Errorf("owner-statement monthly withheld for lease %s: %w", leaseID, err)
			}
			for _, row := range wRows {
				if m := int(row.Month); m >= 1 && m <= 12 {
					out[m-1].Withheld = row.Withheld
				}
			}

			// Posted commission per month (§8) — same monthly bucketing on
			// applied_at, summing the agency_commission legs keyed by the month's
			// allocations. A row's presence (any leg) sets HasPostedCommission for
			// that month so the caller sums the posted figure rather than re-compute.
			pcRows, err := financialsqlc.NewQuerier(tx).OwnerStatementMonthlyPostedCommissionForLease(ctx, financialdb.OwnerStatementMonthlyPostedCommissionForLeaseParams{
				TenantID: idToPgUUID(tenantID),
				LeaseID:  idToPgUUID(leaseID),
				Year:     int32(year),
			})
			if err != nil {
				return fmt.Errorf("owner-statement monthly posted-commission for lease %s: %w", leaseID, err)
			}
			for _, row := range pcRows {
				m := int(row.Month)
				if m >= 1 && m <= 12 {
					out[m-1].PostedCommission = row.PostedCommission
					out[m-1].HasPostedCommission = row.LegCount > 0
				}
			}
			return nil
		})
	if err != nil {
		return [12]OwnerStatementLeaseFigures{}, err
	}
	return out, nil
}
