package repositories

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	financialServices "maagi/internal/modules/financial/application/services"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// arrears_reader.go — READ-ONLY backing for the Arrears (Impayés) case queue.
// Aggregates overdue, still-outstanding invoices per RENTER (the recovery grain —
// a renter with several leases is one case) into one case row, scoped to a month
// window (invoices DUE in [month_start, month_end)). Hand-rolled pgx over the
// RLS-fenced pilot pool, same RunInTenantTx + RLS pattern as the sqlc readers.
//
// "Overdue & outstanding" = financial.invoices with due_date < now(),
// status IN ('sent','partial') and outstanding_amount > 0.
type ArrearsReader struct {
	pilotPool *pgxpool.Pool
}

// NewArrearsReader builds a reader over the RLS-fenced pilot pool.
func NewArrearsReader(pool *pgxpool.Pool) *ArrearsReader {
	return &ArrearsReader{pilotPool: pool}
}

// Param order (list): $1 tenant, $2 search, $3 month_start, $4 month_end, $5 limit, $6 offset.
const arrearsSelectSQL = `
    SELECT
        COALESCE(r.id::text, '')::text AS renter_id,
        COALESCE(
            NULLIF(TRIM(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')), ''),
            NULLIF(r.company_name, ''),
            ''
        )::text AS renter_name,
        COALESCE(MAX(CASE WHEN COALESCE(r.renter_type, 'individual') IN ('individual', 'individual_enterprise')
                           AND TRIM(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')) <> ''
                          THEN NULLIF(r.salutation, '') END), '')::text AS renter_salutation,
        COALESCE(MAX(prop.title), MAX(prop.property_code), '')::text AS property_title,
        COUNT(DISTINCT l.property_id)::bigint AS property_count,
        COALESCE(SUM((inv.outstanding_amount->>'amount')::bigint), 0)::bigint AS outstanding_amount,
        COALESCE(NULLIF(MAX(inv.outstanding_amount->>'currency'), ''), 'XOF')::text AS currency,
        COUNT(*)::bigint AS overdue_invoice_count,
        MIN(inv.due_date)::timestamptz AS oldest_due_date,
        -- Newest open promise for this renter (at most one lateral row, collapsed by MAX).
        MAX(ap.id::text) AS promise_id,
        MAX((ap.promised_amount->>'amount')::bigint) AS promise_amount,
        MAX(ap.promised_amount->>'currency') AS promise_currency,
        MAX(ap.promised_date)::date AS promise_date,
        MAX(ap.status) AS promise_status
    FROM financial.invoices inv
    JOIN rental.leases l ON l.id = COALESCE(inv.lease_id, inv.contract_id) AND l.tenant_id = inv.tenant_id
    LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = inv.tenant_id
    LEFT JOIN property.properties prop ON prop.id = l.property_id
    LEFT JOIN LATERAL (
        SELECT pp.id, pp.promised_amount, pp.promised_date, pp.status
        FROM financial.payment_promises pp
        WHERE pp.tenant_id = inv.tenant_id AND pp.renter_id = r.id
          AND pp.status IN ('pending', 'partially_kept')
        ORDER BY pp.promised_date ASC, pp.created_at DESC
        LIMIT 1
    ) ap ON true
    WHERE inv.tenant_id = $1::uuid
      AND inv.due_date < now()
      AND inv.due_date >= $3::timestamptz
      AND inv.due_date < $4::timestamptz
      AND inv.status IN ('sent', 'partial')
      AND (inv.outstanding_amount->>'amount')::bigint > 0
      AND (
            $2::text IS NULL
            OR app.search_key(r.first_name) LIKE '%' || app.search_pattern($2) || '%'
            OR app.search_key(r.last_name) LIKE '%' || app.search_pattern($2) || '%'
            OR app.search_key(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')) LIKE '%' || app.search_pattern($2) || '%'
            OR app.search_key(r.company_name) LIKE '%' || app.search_pattern($2) || '%'
            OR app.search_key(prop.title) LIKE '%' || app.search_pattern($2) || '%'
          )
    GROUP BY r.id, r.first_name, r.last_name, r.company_name
    HAVING COALESCE(SUM((inv.outstanding_amount->>'amount')::bigint), 0) > 0
    ORDER BY MIN(inv.due_date) ASC
    LIMIT $5 OFFSET $6`

// Param order (count): $1 tenant, $2 search, $3 month_start, $4 month_end.
const arrearsCountSQL = `
    SELECT COUNT(*) FROM (
        SELECT r.id
        FROM financial.invoices inv
        JOIN rental.leases l ON l.id = COALESCE(inv.lease_id, inv.contract_id) AND l.tenant_id = inv.tenant_id
        LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = inv.tenant_id
        LEFT JOIN property.properties prop ON prop.id = l.property_id
        WHERE inv.tenant_id = $1::uuid
          AND inv.due_date < now()
          AND inv.due_date >= $3::timestamptz
          AND inv.due_date < $4::timestamptz
          AND inv.status IN ('sent', 'partial')
          AND (inv.outstanding_amount->>'amount')::bigint > 0
          AND (
                $2::text IS NULL
                OR app.search_key(r.first_name) LIKE '%' || app.search_pattern($2) || '%'
                OR app.search_key(r.last_name) LIKE '%' || app.search_pattern($2) || '%'
                OR app.search_key(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')) LIKE '%' || app.search_pattern($2) || '%'
                OR app.search_key(r.company_name) LIKE '%' || app.search_pattern($2) || '%'
                OR app.search_key(prop.title) LIKE '%' || app.search_pattern($2) || '%'
              )
        GROUP BY r.id
        HAVING COALESCE(SUM((inv.outstanding_amount->>'amount')::bigint), 0) > 0
    ) cases`

// Param order (summary): $1 tenant, $2 month_start, $3 month_end. Groups per
// renter so tenants_concerned is a true distinct-renter count.
const arrearsSummarySQL = `
    SELECT
        COALESCE(SUM(per_renter.renter_outstanding), 0)::bigint AS total_outstanding,
        COALESCE(NULLIF(MAX(per_renter.currency), ''), 'XOF')::text AS currency,
        COUNT(*)::bigint AS tenants_concerned,
        COALESCE(AVG(per_renter.renter_outstanding), 0)::bigint AS avg_outstanding,
        COALESCE(AVG(per_renter.days_overdue), 0)::bigint AS avg_days_overdue,
        COUNT(*) FILTER (WHERE per_renter.days_overdue <= 7)::bigint AS d1_7,
        COUNT(*) FILTER (WHERE per_renter.days_overdue BETWEEN 8 AND 30)::bigint AS d8_30,
        COUNT(*) FILTER (WHERE per_renter.days_overdue BETWEEN 31 AND 60)::bigint AS d31_60,
        COUNT(*) FILTER (WHERE per_renter.days_overdue > 60)::bigint AS d60_plus
    FROM (
        SELECT
            r.id,
            SUM((inv.outstanding_amount->>'amount')::bigint) AS renter_outstanding,
            MAX(inv.outstanding_amount->>'currency') AS currency,
            GREATEST(EXTRACT(DAY FROM (now() - MIN(inv.due_date)))::int, 0) AS days_overdue
        FROM financial.invoices inv
        JOIN rental.leases l ON l.id = COALESCE(inv.lease_id, inv.contract_id) AND l.tenant_id = inv.tenant_id
        LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = inv.tenant_id
        WHERE inv.tenant_id = $1::uuid
          AND inv.due_date < now()
          AND inv.due_date >= $2::timestamptz
          AND inv.due_date < $3::timestamptz
          AND inv.status IN ('sent', 'partial')
          AND (inv.outstanding_amount->>'amount')::bigint > 0
        GROUP BY r.id
        HAVING COALESCE(SUM((inv.outstanding_amount->>'amount')::bigint), 0) > 0
    ) per_renter`

// scopedOutstandingSQL sums the still-unpaid invoice outstanding for a promise's
// scope: a specific invoice ($3), else a lease ($4), else all of a renter's
// invoices ($2). "Unpaid" = status IN (sent, partial) AND outstanding > 0 (no
// due-date filter — a promise is about clearing the owed balance, not only the
// overdue slice). Param order: $1 tenant, $2 renter_id, $3 invoice_id, $4 lease_id.
const scopedOutstandingSQL = `
    SELECT
        COALESCE(SUM((inv.outstanding_amount->>'amount')::bigint), 0)::bigint AS outstanding,
        COALESCE(NULLIF(MAX(inv.outstanding_amount->>'currency'), ''), 'XOF')::text AS currency
    FROM financial.invoices inv
    LEFT JOIN rental.leases l ON l.id = COALESCE(inv.lease_id, inv.contract_id) AND l.tenant_id = inv.tenant_id
    WHERE inv.tenant_id = $1::uuid
      AND inv.status IN ('sent', 'partial')
      AND (inv.outstanding_amount->>'amount')::bigint > 0
      AND ($3::uuid IS NULL OR inv.id = $3::uuid)
      AND ($4::uuid IS NULL OR l.id = $4::uuid)
      AND ($2::uuid IS NULL OR l.renter_id = $2::uuid)`

// GetScopedOutstanding returns the unpaid outstanding (minor units) + currency for
// a promise's scope. invoiceID/leaseID are optional; renterID is the fallback
// scope. Used both to snapshot outstanding_at_creation and by the daily sweep.
func (r *ArrearsReader) GetScopedOutstanding(ctx context.Context, tenantID, renterID sharedDomain.ID, leaseID, invoiceID *sharedDomain.ID) (int64, string, error) {
	userRole := database.UserRoleFromContext(ctx)
	var (
		outstanding int64
		currency    string
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, scopedOutstandingSQL,
				tenantID.String(), renterID.String(), idArg(invoiceID), idArg(leaseID),
			).Scan(&outstanding, &currency)
		})
	if err != nil {
		return 0, "", fmt.Errorf("scoped outstanding: %w", err)
	}
	return outstanding, currency, nil
}

// idArg maps a nullable domain ID pointer to a nullable string pgx arg.
func idArg(id *sharedDomain.ID) *string {
	if id == nil || id.IsEmpty() {
		return nil
	}
	s := id.String()
	return &s
}

// GetArrearsSummary returns the arrears cockpit header (KPIs + aging breakdown)
// for the month window [monthStart, monthEnd).
func (r *ArrearsReader) GetArrearsSummary(ctx context.Context, tenantID sharedDomain.ID, monthStart, monthEnd time.Time) (financialServices.ArrearsSummary, error) {
	userRole := database.UserRoleFromContext(ctx)

	var s financialServices.ArrearsSummary
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			var tenants, avgDays, d17, d830, d3160, d60 int64
			if scanErr := tx.QueryRow(ctx, arrearsSummarySQL, tenantID.String(), monthStart, monthEnd).Scan(
				&s.TotalOutstanding, &s.Currency, &tenants, &s.AvgOutstanding, &avgDays,
				&d17, &d830, &d3160, &d60,
			); scanErr != nil {
				return fmt.Errorf("arrears summary: %w", scanErr)
			}
			s.TenantsConcerned = int(tenants)
			s.AvgDaysOverdue = int(avgDays)
			s.Aging = financialServices.ArrearsAgingBuckets{
				D1To7: int(d17), D8To30: int(d830), D31To60: int(d3160), D60Plus: int(d60),
			}
			return nil
		})
	if err != nil {
		return financialServices.ArrearsSummary{}, err
	}
	return s, nil
}

// ListArrears returns a page of per-renter arrears cases plus the total matching
// count, scoped to the filter's month window.
func (r *ArrearsReader) ListArrears(ctx context.Context, tenantID sharedDomain.ID, filter financialServices.ArrearsFilter) ([]financialServices.ArrearsCase, int64, error) {
	userRole := database.UserRoleFromContext(ctx)

	var (
		cases []financialServices.ArrearsCase
		total int64
	)
	err := database.RunInTenantTx(ctx, r.pilotPool, tenantID.String(), userRole,
		func(ctx context.Context, tx pgx.Tx) error {
			if err := tx.QueryRow(ctx, arrearsCountSQL, tenantID.String(), filter.Search, filter.MonthStart, filter.MonthEnd).Scan(&total); err != nil {
				return fmt.Errorf("count arrears cases: %w", err)
			}

			rows, err := tx.Query(ctx, arrearsSelectSQL, tenantID.String(), filter.Search, filter.MonthStart, filter.MonthEnd, filter.Limit, filter.Offset)
			if err != nil {
				return fmt.Errorf("list arrears cases: %w", err)
			}
			defer rows.Close()

			now := time.Now()
			for rows.Next() {
				var c financialServices.ArrearsCase
				var overdueCount, propertyCount int64
				var oldestDue time.Time
				var (
					promiseID       *string
					promiseAmount   *int64
					promiseCurrency *string
					promiseDate     *time.Time
					promiseStatus   *string
				)
				if scanErr := rows.Scan(
					&c.RenterID, &c.RenterName, &c.RenterSalutation, &c.PropertyTitle, &propertyCount,
					&c.OutstandingAmount, &c.Currency, &overdueCount, &oldestDue,
					&promiseID, &promiseAmount, &promiseCurrency, &promiseDate, &promiseStatus,
				); scanErr != nil {
					return fmt.Errorf("scan arrears case: %w", scanErr)
				}
				c.PropertyCount = int(propertyCount)
				c.OverdueInvoiceCount = int(overdueCount)
				c.OldestDueDate = oldestDue
				if d := int(now.Sub(oldestDue).Hours() / 24); d > 0 {
					c.DaysOverdue = d
				}
				if promiseID != nil {
					ap := &financialServices.ArrearsCasePromise{ID: *promiseID}
					if promiseAmount != nil {
						ap.PromisedAmount = *promiseAmount
					}
					if promiseCurrency != nil {
						ap.Currency = *promiseCurrency
					}
					if promiseDate != nil {
						ap.PromisedDate = promiseDate.Format("2006-01-02")
					}
					if promiseStatus != nil {
						ap.Status = *promiseStatus
					}
					c.ActivePromise = ap
				}
				cases = append(cases, c)
			}
			return rows.Err()
		})
	if err != nil {
		return nil, 0, err
	}
	return cases, total, nil
}
