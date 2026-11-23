// Package aggregators implements the per-type SQL aggregation logic for the
// agency-wide financial roll-up reports feature.
package aggregators

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	rentalQueries "maagi/internal/modules/rental/application/queries"
	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// RenterBalancesAggregator executes the renter_balances report type against
// the live database and returns either a rollup or a detail result.
type RenterBalancesAggregator struct {
	sqlDB *sql.DB
}

// NewRenterBalancesAggregator constructs the aggregator.
func NewRenterBalancesAggregator(sqlDB *sql.DB) *RenterBalancesAggregator {
	return &RenterBalancesAggregator{sqlDB: sqlDB}
}

// Aggregate dispatches to rollup or detail mode based on the command granularity.
func (a *RenterBalancesAggregator) Aggregate(
	ctx context.Context,
	cmd rollupCmds.SubmitAgencyRollupCommand,
) (interface{}, error) {
	params, ok := cmd.Params.(*rollupCmds.RenterBalancesParams)
	if !ok {
		return nil, fmt.Errorf("renter_balances aggregator: params must be *RenterBalancesParams")
	}

	switch cmd.Granularity {
	case reportingDomain.GranularityDetail:
		return a.aggregateDetail(ctx, cmd.TenantID, params)
	default:
		return a.aggregateRollup(ctx, cmd.TenantID, params)
	}
}

// ---------------------------------------------------------------------------
// Rollup mode
// ---------------------------------------------------------------------------

// renterLeaseYearRow is an intermediate scan target for one (renter, lease, year)
// aggregation tuple. The query groups by all three keys so the worker can build
// per-lease totals (used by the "expand-within-expand" UX and the per-lease CSV
// grain) and roll them up into per-renter totals in a single pass.
type renterLeaseYearRow struct {
	RenterID    string
	LeaseID     string
	LeaseNumber string
	Year        int
	Due         int64
	Paid        int64
	Outstanding int64
}

// renterHydration holds the display fields fetched from rental.renters.
// DisplayName resolves the user-facing label up-front so the row builder
// doesn't need to know about renter_type / company_name semantics.
type renterHydration struct {
	RenterCode  string
	DisplayName string
}

func (a *RenterBalancesAggregator) aggregateRollup(
	ctx context.Context,
	tenantID domain.ID,
	params *rollupCmds.RenterBalancesParams,
) (*reportingDomain.AgencyRenterBalanceRollup, error) {
	// Build the per-renter per-year aggregation query.
	// Arguments are bound positionally so user-supplied values can never be
	// interpolated into the SQL string (SQL injection safety).
	// Money lives in the JSONB amount_due / amount_paid columns; the legacy
	// numeric total_amount / paid_amount fields are 0 for this tenant's data.
	// See feedback_rent_payments_columns memory and dev DB inspection on 2026-05-09.
	// `balance` does not exist as a column; compute outstanding inline.
	query := `
SELECT
    l.renter_id::text                                                                                                      AS renter_id,
    l.id::text                                                                                                             AS lease_id,
    COALESCE(l.lease_number, '')                                                                                           AS lease_number,
    EXTRACT(YEAR FROM rp.due_date)::int                                                                                    AS year,
    COALESCE(SUM(((rp.amount_due->>'amount')::bigint)), 0)                                                                 AS due,
    COALESCE(SUM(((rp.amount_paid->>'amount')::bigint)), 0)                                                                AS paid,
    -- Bug #463: clamp per-row outstanding to >= 0 so renter credit (overpayment)
    -- does not subtract from arrears across other rows. Positive credit lives on
    -- the RenterAccount.Balance, not in this arrears aggregation.
    COALESCE(SUM(GREATEST(((rp.amount_due->>'amount')::bigint) - ((rp.amount_paid->>'amount')::bigint), 0)), 0)            AS outstanding
FROM rental.rent_payments rp
JOIN rental.leases l ON l.id = rp.lease_id
WHERE rp.tenant_id = $1
  AND l.renter_id IS NOT NULL
  -- IF-7: schedule-mode leases only; invoice-mode leases are sourced from the
  -- invoice ledger and merged in (per-lease exclusivity = no double count).
  AND l.billing_mode = 'schedule'
  AND ($2::date IS NULL OR rp.due_date >= $2::date)
  AND ($3::date IS NULL OR rp.due_date <= $3::date)
  AND ($4::uuid IS NULL OR rp.import_job_id = $4::uuid)
`
	args := []interface{}{
		tenantID.String(),
		nullableDate(params.StartDate),
		nullableDate(params.EndDate),
		nullableUUID(params.ImportJobID),
	}

	argIndex := 5

	// Optional filters added conditionally to keep $N bindings stable.
	if params.Source != "" {
		query += fmt.Sprintf(" AND rp.source = $%d", argIndex)
		args = append(args, params.Source)
		argIndex++
	}

	if len(params.Status) > 0 {
		query += fmt.Sprintf(" AND rp.status = ANY($%d::text[])", argIndex)
		args = append(args, statusArray(params.Status))
		argIndex++
	}

	if params.RenterID != nil {
		query += fmt.Sprintf(" AND l.renter_id = $%d::uuid", argIndex)
		args = append(args, params.RenterID.String())
		argIndex++
	}

	query += "\nGROUP BY l.renter_id, l.id, l.lease_number, EXTRACT(YEAR FROM rp.due_date)" +
		"\nORDER BY l.renter_id, l.lease_number, l.id, year"

	runner, err := resolveRunner(ctx, a.sqlDB)
	if err != nil {
		return nil, fmt.Errorf("renter_balances rollup: %w", err)
	}

	rows, err := runner.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("renter_balances rollup: query failed: %w", err)
	}
	defer rows.Close()

	// Collect raw (renter, lease, year) tuples.
	var rawRows []renterLeaseYearRow
	for rows.Next() {
		var r renterLeaseYearRow
		if err := rows.Scan(&r.RenterID, &r.LeaseID, &r.LeaseNumber, &r.Year, &r.Due, &r.Paid, &r.Outstanding); err != nil {
			return nil, fmt.Errorf("renter_balances rollup: scan failed: %w", err)
		}
		rawRows = append(rawRows, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("renter_balances rollup: rows iteration error: %w", err)
	}

	// IF-7 — merge invoice-mode leases' balances, sourced from the invoice
	// ledger. Each lease is in exactly one mode (IF-9), so appending the two
	// sources never double-counts. When invoice generation was never enabled,
	// every lease is schedule-mode and this returns no rows — the report is
	// unchanged.
	invoiceRows, err := a.collectInvoiceModeRows(ctx, runner, tenantID, params)
	if err != nil {
		return nil, fmt.Errorf("renter_balances rollup: invoice-mode source: %w", err)
	}
	rawRows = append(rawRows, invoiceRows...)

	// Determine currency from tenant settings — default to XOF per the proposal.
	currency := "XOF"

	// Build the per-renter aggregation in two layers: per-lease totals first,
	// then per-renter totals as sums of per-lease. The min_outstanding filter
	// is applied at the renter grain (matches the existing semantics — the UI
	// filter switch is "show only renters with outstanding balance").
	byRenter := rollupByRenterLease(rawRows)
	if params.MinOutstanding != nil && *params.MinOutstanding > 0 {
		byRenter = filterByMinOutstandingLease(byRenter, *params.MinOutstanding)
	}

	// Collect unique renter IDs for hydration.
	renterIDs := make([]string, 0, len(byRenter))
	for rid := range byRenter {
		renterIDs = append(renterIDs, rid)
	}
	sort.Strings(renterIDs)

	// Hydrate renter_code and renter_name from rental.renters.
	hydration, err := a.hydrateRenters(ctx, runner, tenantID, renterIDs)
	if err != nil {
		return nil, fmt.Errorf("renter_balances rollup: hydration failed: %w", err)
	}

	// Build result rows.
	renters := make([]reportingDomain.RenterRollupRow, 0, len(renterIDs))
	totals := reportingDomain.RenterBalanceTotals{}

	for _, renterIDStr := range renterIDs {
		agg := byRenter[renterIDStr]
		h := hydration[renterIDStr]

		renterID, parseErr := domain.ParseID(renterIDStr)
		if parseErr != nil {
			continue
		}

		row := reportingDomain.RenterRollupRow{
			RenterID:    renterID,
			RenterCode:  h.RenterCode,
			RenterName:  h.DisplayName,
			LeaseCount:  len(agg.leases),
			Leases:      agg.leases,
			TotalDue:    agg.totalDue,
			TotalPaid:   agg.totalPaid,
			Outstanding: agg.totalOutstanding,
			ByYear:      agg.byYear,
			Links: reportingDomain.RenterLinks{
				Renter:   fmt.Sprintf("/api/v1/rental/renters/%s", renterIDStr),
				Leases:   fmt.Sprintf("/api/v1/rental/leases?renter_id=%s", renterIDStr),
				Payments: fmt.Sprintf("/api/v1/accounts/renters/%s/ledger", renterIDStr),
			},
		}
		renters = append(renters, row)

		// Accumulate tenant-wide totals.
		totals.TotalDue += agg.totalDue
		totals.TotalPaid += agg.totalPaid
		totals.TotalOutstanding += agg.totalOutstanding
		totals.RenterCount++
	}

	// Build period display string.
	period := reportingDomain.RollupPeriod{
		StartDate: params.StartDate,
		EndDate:   params.EndDate,
	}
	if period.EndDate == "" {
		period.EndDate = time.Now().Format("2006-01-02")
	}

	return &reportingDomain.AgencyRenterBalanceRollup{
		Period:   period,
		Currency: currency,
		Totals:   totals,
		Renters:  renters,
	}, nil
}

// collectInvoiceModeRows sources per-(renter, lease, year) balances for
// invoice-mode leases from the invoice ledger (IF-7). Amounts are the full
// invoice figures (total / paid / outstanding): a go-forward lease's recurring
// invoices are rent-only, and a first invoice's deposit/fees are genuine renter
// obligations, so this reflects what the renter actually owes. NULL period_start
// (opening-balance invoices) buckets under the lease start year. The
// rent_payments-specific filters (source, status, import_job_id) do not apply to
// invoices and are intentionally not carried over.
func (a *RenterBalancesAggregator) collectInvoiceModeRows(
	ctx context.Context,
	runner queryRunner,
	tenantID domain.ID,
	params *rollupCmds.RenterBalancesParams,
) ([]renterLeaseYearRow, error) {
	query := `
SELECT
    l.renter_id::text                                                        AS renter_id,
    l.id::text                                                               AS lease_id,
    COALESCE(l.lease_number, '')                                             AS lease_number,
    EXTRACT(YEAR FROM COALESCE(i.period_start, l.start_date))::int           AS year,
    COALESCE(SUM((i.total_amount_json->>'amount')::bigint), 0)               AS due,
    COALESCE(SUM((i.paid_amount_json->>'amount')::bigint), 0)                AS paid,
    COALESCE(SUM(GREATEST((i.outstanding_amount->>'amount')::bigint, 0)), 0) AS outstanding
FROM financial.invoices i
JOIN rental.leases l ON l.id = i.lease_id
WHERE i.tenant_id = $1
  AND l.renter_id IS NOT NULL
  AND l.billing_mode = 'invoice'
  AND i.status NOT IN ('draft', 'cancelled')
  AND ($2::date IS NULL OR COALESCE(i.period_start, l.start_date) >= $2::date)
  AND ($3::date IS NULL OR COALESCE(i.period_start, l.start_date) <= $3::date)
`
	args := []interface{}{
		tenantID.String(),
		nullableDate(params.StartDate),
		nullableDate(params.EndDate),
	}
	if params.RenterID != nil {
		query += "  AND l.renter_id = $4::uuid\n"
		args = append(args, params.RenterID.String())
	}
	query += "GROUP BY l.renter_id, l.id, l.lease_number, EXTRACT(YEAR FROM COALESCE(i.period_start, l.start_date))"

	rows, err := runner.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var out []renterLeaseYearRow
	for rows.Next() {
		var r renterLeaseYearRow
		if err := rows.Scan(&r.RenterID, &r.LeaseID, &r.LeaseNumber, &r.Year, &r.Due, &r.Paid, &r.Outstanding); err != nil {
			return nil, fmt.Errorf("scan failed: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// invoiceDetailSelectColumns mirrors BuildRentPaymentSelectSQL's 19-column
// projection (same order, for UNION ALL) but sourced from a billed invoice:
// payment_id ← invoice id, balance ← outstanding, late_fee ← 0, source ←
// 'invoice', import_job_id ← NULL, status ← the invoice status.
const invoiceDetailSelectColumns = `SELECT
    i.id                                          AS payment_id,
    i.lease_id,
    COALESCE(l.lease_number, '')                  AS lease_number,
    l.renter_id                                   AS renter_id,
    COALESCE(r.renter_code, '')                   AS renter_code,
    COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '') AS renter_name,
    l.property_id,
    l.unit_id,
    i.period_start::text,
    i.period_end::text,
    i.due_date::text,
    COALESCE((i.total_amount_json->>'amount')::bigint, 0)          AS total_amount,
    COALESCE((i.paid_amount_json->>'amount')::bigint, 0)           AS paid_amount,
    COALESCE((i.outstanding_amount->>'amount')::bigint, 0)         AS balance,
    0::bigint                                                      AS late_fee,
    i.status,
    'invoice'                                                      AS source,
    NULL::uuid                                                     AS import_job_id,
    COALESCE(i.total_amount_json->>'currency', 'XOF')             AS currency`

// invoiceDetailFromWhere builds the FROM + WHERE for invoice-mode detail rows,
// with placeholders numbered from argStart (so it can be a UNION arm sharing an
// arg list). The rent_payments-specific filters (source, status, import_job_id)
// are intentionally not applied — they don't map to invoices.
func invoiceDetailFromWhere(tenantID domain.ID, params *rollupCmds.RenterBalancesParams, argStart int) (string, []any) {
	args := make([]any, 0, 4)
	i := argStart
	q := fmt.Sprintf(`
FROM financial.invoices i
JOIN rental.leases l ON l.id = i.lease_id
LEFT JOIN rental.renters r ON r.id = l.renter_id AND r.tenant_id = i.tenant_id
WHERE i.tenant_id = $%d
  AND l.renter_id IS NOT NULL
  AND l.billing_mode = 'invoice'
  AND i.status NOT IN ('draft', 'cancelled')`, i)
	args = append(args, tenantID.String())
	i++
	if params.StartDate != "" {
		q += fmt.Sprintf("\n  AND COALESCE(i.period_start, l.start_date) >= $%d::date", i)
		args = append(args, params.StartDate)
		i++
	}
	if params.EndDate != "" {
		q += fmt.Sprintf("\n  AND COALESCE(i.period_start, l.start_date) <= $%d::date", i)
		args = append(args, params.EndDate)
		i++
	}
	if params.RenterID != nil {
		q += fmt.Sprintf("\n  AND l.renter_id = $%d::uuid", i)
		args = append(args, params.RenterID.String())
	}
	return q, args
}

// ---------------------------------------------------------------------------
// Detail mode
// ---------------------------------------------------------------------------

// RenterBalanceDetailResult carries the paginated detail rows plus metadata.
type RenterBalanceDetailResult struct {
	Rows       []reportingDomain.RenterPaymentDetailRow `json:"rows"`
	Page       int                                      `json:"page"`
	PageSize   int                                      `json:"page_size"`
	TotalRows  int64                                    `json:"total_rows"`
	TotalPages int                                      `json:"total_pages"`
}

func (a *RenterBalancesAggregator) aggregateDetail(
	ctx context.Context,
	tenantID domain.ID,
	params *rollupCmds.RenterBalancesParams,
) (*RenterBalanceDetailResult, error) {
	runner, err := resolveRunner(ctx, a.sqlDB)
	if err != nil {
		return nil, fmt.Errorf("renter_balances detail: %w", err)
	}

	// Build shared filters — converts rollup-worker params to the canonical
	// filter struct so the query semantics are identical to the list endpoint.
	f := rentalQueries.RentPaymentFilters{
		TenantID:    tenantID,
		RenterID:    params.RenterID,
		ImportJobID: params.ImportJobID,
		Statuses:    params.Status,
	}
	if params.StartDate != "" {
		f.StartDate = &params.StartDate
	}
	if params.EndDate != "" {
		f.EndDate = &params.EndDate
	}
	if params.Source != "" {
		f.Source = &params.Source
	}

	// IF-7 — count both sources: schedule-mode leases from rent_payments,
	// invoice-mode leases from the invoice ledger. Per-lease exclusivity (IF-9)
	// means each lease is counted once, so the two counts sum without overlap.
	fSchedule := f
	fSchedule.BillingMode = "schedule"
	scheduleCountQuery, scheduleCountArgs, buildErr := rentalQueries.BuildRentPaymentCountSQL(fSchedule)
	if buildErr != nil {
		return nil, fmt.Errorf("renter_balances detail: %w", buildErr)
	}
	var scheduleCount int64
	if err := runner.QueryRowContext(ctx, scheduleCountQuery, scheduleCountArgs...).Scan(&scheduleCount); err != nil {
		return nil, fmt.Errorf("renter_balances detail: schedule count failed: %w", err)
	}

	invoiceFromWhere, invoiceCountArgs := invoiceDetailFromWhere(tenantID, params, 1)
	var invoiceCount int64
	if err := runner.QueryRowContext(ctx, "SELECT COUNT(*)"+invoiceFromWhere, invoiceCountArgs...).Scan(&invoiceCount); err != nil {
		return nil, fmt.Errorf("renter_balances detail: invoice count failed: %w", err)
	}
	totalRows := scheduleCount + invoiceCount

	// Data: UNION ALL both sources (each arm unpaginated — Page=0 omits the
	// inner LIMIT), then order + paginate over the combined set. The invoice
	// arm's placeholders continue after the schedule arm's, sharing one arg list.
	scheduleSQL, scheduleArgs, buildErr := rentalQueries.BuildRentPaymentSelectSQL(fSchedule)
	if buildErr != nil {
		return nil, fmt.Errorf("renter_balances detail: %w", buildErr)
	}
	invoiceWhere, invoiceArgs := invoiceDetailFromWhere(tenantID, params, len(scheduleArgs)+1)
	invoiceSQL := invoiceDetailSelectColumns + invoiceWhere

	allArgs := make([]any, 0, len(scheduleArgs)+len(invoiceArgs)+2)
	allArgs = append(allArgs, scheduleArgs...)
	allArgs = append(allArgs, invoiceArgs...)
	dataQuery := "SELECT * FROM (\n(" + scheduleSQL + ")\nUNION ALL\n(" + invoiceSQL + ")\n) c\nORDER BY renter_code, lease_id, due_date"
	if params.PageSize > 0 {
		page := params.Page
		if page < 1 {
			page = 1
		}
		dataQuery += fmt.Sprintf("\nLIMIT $%d OFFSET $%d", len(allArgs)+1, len(allArgs)+2)
		allArgs = append(allArgs, params.PageSize, (page-1)*params.PageSize)
	}

	rows, err := runner.QueryContext(ctx, dataQuery, allArgs...)
	if err != nil {
		return nil, fmt.Errorf("renter_balances detail: data query failed: %w", err)
	}
	defer rows.Close()

	var detailRows []reportingDomain.RenterPaymentDetailRow
	for rows.Next() {
		var row reportingDomain.RenterPaymentDetailRow
		var (
			paymentID, leaseID, renterID string
			propertyID, unitID           sql.NullString
			importJobID                  sql.NullString
			// period_start / period_end / due_date are nullable in the schema
			// (legacy rows imported before per-period bounds were captured); a
			// bare *string scan target panics on NULL, so use NullString and
			// surface the empty value to the caller.
			periodStart, periodEnd, dueDate sql.NullString
		)
		if err := rows.Scan(
			&paymentID,
			&leaseID,
			&row.LeaseNumber,
			&renterID,
			&row.RenterCode,
			&row.RenterName,
			&propertyID,
			&unitID,
			&periodStart,
			&periodEnd,
			&dueDate,
			&row.TotalAmount,
			&row.PaidAmount,
			&row.Balance,
			&row.LateFee,
			&row.Status,
			&row.Source,
			&importJobID,
			&row.Currency,
		); err != nil {
			return nil, fmt.Errorf("renter_balances detail: scan failed: %w", err)
		}

		row.PaymentID, _ = domain.ParseID(paymentID)
		row.LeaseID, _ = domain.ParseID(leaseID)
		row.RenterID, _ = domain.ParseID(renterID)
		row.PeriodStart = periodStart.String
		row.PeriodEnd = periodEnd.String
		row.DueDate = dueDate.String

		if propertyID.Valid {
			pid, _ := domain.ParseID(propertyID.String)
			row.PropertyID = &pid
		}
		if unitID.Valid {
			uid, _ := domain.ParseID(unitID.String)
			row.UnitID = &uid
		}
		if importJobID.Valid {
			jid, _ := domain.ParseID(importJobID.String)
			row.ImportJobID = &jid
		}

		// Set currency on money fields.
		row.Currency = row.Currency
		row.Currency = row.Currency
		row.Currency = row.Currency
		row.Currency = row.Currency

		detailRows = append(detailRows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("renter_balances detail: rows iteration error: %w", err)
	}

	totalPages := int(totalRows)/params.PageSize + 1
	if totalRows%int64(params.PageSize) == 0 && totalRows > 0 {
		totalPages = int(totalRows) / params.PageSize
	}

	return &RenterBalanceDetailResult{
		Rows:       detailRows,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	}, nil
}

// ---------------------------------------------------------------------------
// Internal helpers
// ---------------------------------------------------------------------------

// renterAgg accumulates per-renter totals plus a fully-aggregated per-lease
// breakdown. The per-renter year totals (byYear) are sums across leases.
type renterAgg struct {
	totalDue         int64
	totalPaid        int64
	totalOutstanding int64
	byYear           []reportingDomain.RenterYearRow
	leases           []reportingDomain.LeaseRollupRow
}

// leaseAccum is the working state used while folding raw (renter, lease, year)
// tuples into a LeaseRollupRow. Year rows are appended in scan order; the
// scan ORDER BY clause guarantees ascending year per lease.
type leaseAccum struct {
	leaseID          string
	leaseNumber      string
	totalDue         int64
	totalPaid        int64
	totalOutstanding int64
	byYear           []reportingDomain.RenterYearRow
}

// rollupByRenterLease folds (renter, lease, year) tuples into per-renter
// aggregates with a per-lease breakdown. The two-layer fold keeps a single
// pass over rawRows and avoids re-grouping work in the row builder.
func rollupByRenterLease(rawRows []renterLeaseYearRow) map[string]*renterAgg {
	// Intermediate map: renter_id -> ordered slice of leaseAccum + index lookup.
	type leaseBuckets struct {
		order []*leaseAccum
		index map[string]*leaseAccum
	}
	buckets := make(map[string]*leaseBuckets)

	for _, r := range rawRows {
		lb, ok := buckets[r.RenterID]
		if !ok {
			lb = &leaseBuckets{index: make(map[string]*leaseAccum)}
			buckets[r.RenterID] = lb
		}
		la, ok := lb.index[r.LeaseID]
		if !ok {
			la = &leaseAccum{leaseID: r.LeaseID, leaseNumber: r.LeaseNumber}
			lb.index[r.LeaseID] = la
			lb.order = append(lb.order, la)
		}
		la.totalDue += r.Due
		la.totalPaid += r.Paid
		la.totalOutstanding += r.Outstanding
		la.byYear = append(la.byYear, reportingDomain.RenterYearRow{
			Year:        r.Year,
			Due:         r.Due,
			Paid:        r.Paid,
			Outstanding: r.Outstanding,
		})
	}

	// Now build the renterAgg map: renter totals are sums across leases; the
	// renter's by_year is the union of every lease year row, summed per year.
	out := make(map[string]*renterAgg, len(buckets))
	for renterID, lb := range buckets {
		agg := &renterAgg{}
		yearTotals := make(map[int]*reportingDomain.RenterYearRow)

		for _, la := range lb.order {
			leaseID, parseErr := domain.ParseID(la.leaseID)
			if parseErr != nil {
				continue
			}
			agg.leases = append(agg.leases, reportingDomain.LeaseRollupRow{
				LeaseID:     leaseID,
				LeaseNumber: la.leaseNumber,
				TotalDue:    la.totalDue,
				TotalPaid:   la.totalPaid,
				Outstanding: la.totalOutstanding,
				ByYear:      la.byYear,
			})
			agg.totalDue += la.totalDue
			agg.totalPaid += la.totalPaid
			agg.totalOutstanding += la.totalOutstanding

			for _, yr := range la.byYear {
				ty, ok := yearTotals[yr.Year]
				if !ok {
					ty = &reportingDomain.RenterYearRow{Year: yr.Year}
					yearTotals[yr.Year] = ty
				}
				ty.Due += yr.Due
				ty.Paid += yr.Paid
				ty.Outstanding += yr.Outstanding
			}
		}

		// Emit by_year sorted ascending by year.
		years := make([]int, 0, len(yearTotals))
		for y := range yearTotals {
			years = append(years, y)
		}
		sort.Ints(years)
		for _, y := range years {
			agg.byYear = append(agg.byYear, *yearTotals[y])
		}

		out[renterID] = agg
	}
	return out
}

// filterByMinOutstandingLease drops renters whose aggregated outstanding falls
// below the threshold (matches the prior single-grain filter semantics).
func filterByMinOutstandingLease(m map[string]*renterAgg, minOutstanding int64) map[string]*renterAgg {
	out := make(map[string]*renterAgg, len(m))
	for k, v := range m {
		if v.totalOutstanding >= minOutstanding {
			out[k] = v
		}
	}
	return out
}

// hydrateRenters fetches renter_code and the user-facing display_name for the
// given renter IDs. Lease references no longer need a separate query — the
// rollup SQL already groups by lease_id and lease_number, so the worker has
// the per-lease facts in hand by the time hydration runs.
//
// Display name resolution: for company-type renters the agency books and
// statements are addressed to the legal entity, so the rollup must show
// company_name; fall back to first+last when company_name is blank (data
// quality safeguard — the schema doesn't enforce non-empty company_name).
func (a *RenterBalancesAggregator) hydrateRenters(
	ctx context.Context,
	runner queryRunner,
	tenantID domain.ID,
	renterIDs []string,
) (map[string]renterHydration, error) {
	result := make(map[string]renterHydration, len(renterIDs))
	if len(renterIDs) == 0 {
		return result, nil
	}

	infoQuery := `
SELECT
    r.id::text,
    COALESCE(r.renter_code, ''),
    CASE
        WHEN r.renter_type = 'company'
             AND COALESCE(NULLIF(TRIM(r.company_name), ''), '') <> ''
            THEN r.company_name
        ELSE TRIM(BOTH ' ' FROM COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, ''))
    END AS display_name
FROM rental.renters r
WHERE r.id = ANY($1::uuid[])
  AND r.tenant_id = $2::uuid`

	rows, err := runner.QueryContext(ctx, infoQuery, uuidArray(renterIDs), tenantID.String())
	if err != nil {
		return nil, fmt.Errorf("hydrateRenters: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, code, displayName string
		if err := rows.Scan(&id, &code, &displayName); err != nil {
			return nil, fmt.Errorf("hydrateRenters scan: %w", err)
		}
		result[id] = renterHydration{
			RenterCode:  code,
			DisplayName: displayName,
		}
	}
	return result, rows.Err()
}

// nullableDate converts an empty string to nil for SQL $N::date IS NULL checks.
func nullableDate(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// nullableUUID converts a nil *domain.ID to nil for SQL $N::uuid IS NULL checks.
func nullableUUID(id *domain.ID) interface{} {
	if id == nil {
		return nil
	}
	return id.String()
}

// statusArray converts []string to a PostgreSQL-compatible text array literal.
func statusArray(statuses []string) interface{} {
	if len(statuses) == 0 {
		return "{}"
	}
	return fmt.Sprintf("{%s}", joinStrings(statuses))
}

// uuidArray converts []string to a PostgreSQL-compatible uuid array literal.
func uuidArray(ids []string) interface{} {
	if len(ids) == 0 {
		return "{}"
	}
	return fmt.Sprintf("{%s}", joinStrings(ids))
}

func joinStrings(ss []string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}
