package aggregators

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	financialQueries "maagi/internal/modules/financial/application/queries"
	rollupCmds "maagi/internal/modules/reporting/application/commands"
	reportingDomain "maagi/internal/modules/reporting/domain"
	"maagi/internal/shared/domain"
)

// ExpensesByBearerAggregator executes the expenses_by_bearer report type.
type ExpensesByBearerAggregator struct {
	sqlDB *sql.DB
}

// NewExpensesByBearerAggregator constructs the aggregator.
func NewExpensesByBearerAggregator(sqlDB *sql.DB) *ExpensesByBearerAggregator {
	return &ExpensesByBearerAggregator{sqlDB: sqlDB}
}

// Aggregate dispatches to rollup or detail mode.
func (a *ExpensesByBearerAggregator) Aggregate(
	ctx context.Context,
	cmd rollupCmds.SubmitAgencyRollupCommand,
) (interface{}, error) {
	params, ok := cmd.Params.(*rollupCmds.ExpensesByBearerParams)
	if !ok {
		return nil, fmt.Errorf("expenses_by_bearer aggregator: params must be *ExpensesByBearerParams")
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

type bearerYearCatKey struct {
	BearerType string
	BearerID   string
	Year       int
	Category   string
}

func (a *ExpensesByBearerAggregator) aggregateRollup(
	ctx context.Context,
	tenantID domain.ID,
	params *rollupCmds.ExpensesByBearerParams,
) (*reportingDomain.AgencyExpenseBearerRollup, error) {
	runner, err := resolveRunner(ctx, a.sqlDB)
	if err != nil {
		return nil, fmt.Errorf("expenses_by_bearer rollup: %w", err)
	}

	currency := "XOF"

	q := `
SELECT
    e.bearer_type,
    e.bearer_id::text,
    EXTRACT(YEAR FROM e.incurred_date)::int    AS year,
    COALESCE(e.category, '')                   AS category,
    SUM((e.total_amount->>'amount')::bigint)   AS amount
FROM financial.expenses e
WHERE e.tenant_id = $1
  AND ($2::date IS NULL OR e.incurred_date >= $2::date)
  AND ($3::date IS NULL OR e.incurred_date <= $3::date)
`
	args := []interface{}{
		tenantID.String(),
		nullableDate(params.StartDate),
		nullableDate(params.EndDate),
	}
	argIdx := 4

	if params.BearerType != "" {
		q += fmt.Sprintf(" AND e.bearer_type = $%d", argIdx)
		args = append(args, params.BearerType)
		argIdx++
	}
	if params.SourceType != "" {
		q += fmt.Sprintf(" AND e.source_type = $%d", argIdx)
		args = append(args, params.SourceType)
		argIdx++
	}
	if params.ImportJobID != nil {
		q += fmt.Sprintf(" AND e.source_id = $%d::uuid", argIdx)
		args = append(args, params.ImportJobID.String())
		argIdx++
	}
	if len(params.Category) > 0 {
		q += fmt.Sprintf(" AND e.category = ANY($%d::text[])", argIdx)
		args = append(args, statusArray(params.Category))
		argIdx++
	}
	_ = argIdx

	q += `
GROUP BY e.bearer_type, e.bearer_id, EXTRACT(YEAR FROM e.incurred_date), e.category
ORDER BY e.bearer_type, e.bearer_id, year, category`

	rows, err := runner.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("expenses_by_bearer rollup: query failed: %w", err)
	}
	defer rows.Close()

	type rawRow struct {
		BearerType string
		BearerID   string
		Year       int
		Category   string
		Amount     int64
	}

	// agg: bearerKey → (year,category) → amount
	type bearerKey struct {
		BearerType, BearerID string
	}
	type yearCatKey struct {
		Year     int
		Category string
	}
	bearerAggs := make(map[bearerKey]map[yearCatKey]int64)
	bearerTotals := make(map[bearerKey]int64)
	bearerTypeTotals := make(map[string]reportingDomain.BearerTypeTotal)

	var bearerKeys []bearerKey
	seen := make(map[bearerKey]struct{})

	for rows.Next() {
		var r rawRow
		if err := rows.Scan(&r.BearerType, &r.BearerID, &r.Year, &r.Category, &r.Amount); err != nil {
			return nil, fmt.Errorf("expenses_by_bearer rollup: scan failed: %w", err)
		}
		bk := bearerKey{r.BearerType, r.BearerID}
		if _, ok := seen[bk]; !ok {
			seen[bk] = struct{}{}
			bearerKeys = append(bearerKeys, bk)
			bearerAggs[bk] = make(map[yearCatKey]int64)
		}
		yk := yearCatKey{r.Year, r.Category}
		bearerAggs[bk][yk] += r.Amount
		bearerTotals[bk] += r.Amount

		bt := bearerTypeTotals[r.BearerType]
		bt.Amount += r.Amount
		bt.Count++
		bearerTypeTotals[r.BearerType] = bt
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("expenses_by_bearer rollup: rows error: %w", err)
	}

	// Collect unique bearer IDs per bearer_type for hydration.
	var ownerIDsHydrate, renterIDsHydrate []string
	for _, bk := range bearerKeys {
		switch bk.BearerType {
		case "owner":
			ownerIDsHydrate = append(ownerIDsHydrate, bk.BearerID)
		case "renter":
			renterIDsHydrate = append(renterIDsHydrate, bk.BearerID)
		}
	}
	ownerH, err := hydrateOwners(ctx, runner, tenantID, ownerIDsHydrate)
	if err != nil {
		return nil, err
	}
	renterH, err := hydrateRentersForBearer(ctx, runner, tenantID, renterIDsHydrate)
	if err != nil {
		return nil, err
	}

	bearers := make([]reportingDomain.BearerRollupRow, 0, len(bearerKeys))
	var totalExpenses int64

	for _, bk := range bearerKeys {
		bearerID, parseErr := domain.ParseID(bk.BearerID)
		if parseErr != nil && bk.BearerType != "agency" {
			continue
		}

		// Hydrate display name.
		var bearerName string
		switch bk.BearerType {
		case "owner":
			if h, ok := ownerH[bk.BearerID]; ok {
				bearerName = h.DisplayName
			}
		case "renter":
			if h, ok := renterH[bk.BearerID]; ok {
				bearerName = h.FirstName + " " + h.LastName
			}
		default:
			bearerName = bk.BearerType
		}

		// Build by_year_and_category slice.
		yearCats := bearerAggs[bk]
		var sortedYC []reportingDomain.BearerYearCategoryRow
		for yk, amt := range yearCats {
			sortedYC = append(sortedYC, reportingDomain.BearerYearCategoryRow{
				Year:     yk.Year,
				Category: yk.Category,
				Amount:   amt,
			})
		}
		sort.Slice(sortedYC, func(i, j int) bool {
			if sortedYC[i].Year != sortedYC[j].Year {
				return sortedYC[i].Year < sortedYC[j].Year
			}
			return sortedYC[i].Category < sortedYC[j].Category
		})

		total := bearerTotals[bk]
		totalExpenses += total

		// Build _links based on bearer_type.
		var links reportingDomain.BearerLinks
		switch bk.BearerType {
		case "owner":
			links = reportingDomain.BearerLinks{
				Bearer:   fmt.Sprintf("/api/v1/owners/%s", bk.BearerID),
				Expenses: fmt.Sprintf("/api/v1/expenses?bearer_type=owner&bearer_id=%s", bk.BearerID),
			}
		case "renter":
			links = reportingDomain.BearerLinks{
				Bearer:   fmt.Sprintf("/api/v1/rental/renters/%s", bk.BearerID),
				Expenses: fmt.Sprintf("/api/v1/expenses?bearer_type=renter&bearer_id=%s", bk.BearerID),
			}
		default:
			links = reportingDomain.BearerLinks{
				Bearer:   fmt.Sprintf("/api/v1/agency/%s", bk.BearerType),
				Expenses: fmt.Sprintf("/api/v1/expenses?bearer_type=%s", bk.BearerType),
			}
		}

		bearers = append(bearers, reportingDomain.BearerRollupRow{
			BearerType:        bk.BearerType,
			BearerID:          bearerID,
			BearerName:        bearerName,
			Total:             total,
			ByYearAndCategory: sortedYC,
			Links:             links,
		})
	}

	period := reportingDomain.RollupPeriod{
		StartDate: params.StartDate,
		EndDate:   params.EndDate,
	}
	if period.EndDate == "" {
		period.EndDate = time.Now().Format("2006-01-02")
	}

	return &reportingDomain.AgencyExpenseBearerRollup{
		Period:   period,
		Currency: currency,
		Totals: reportingDomain.ExpenseBearerTotals{
			TotalExpenses: totalExpenses,
			ByBearerType:  convertBearerTypeTotals(bearerTypeTotals),
		},
		Bearers: bearers,
	}, nil
}

// ---------------------------------------------------------------------------
// Detail mode
// ---------------------------------------------------------------------------

// ExpensesByBearerDetailResult is the paginated detail payload.
type ExpensesByBearerDetailResult struct {
	Rows       []reportingDomain.ExpenseDetailRow `json:"rows"`
	Page       int                                `json:"page"`
	PageSize   int                                `json:"page_size"`
	TotalRows  int64                              `json:"total_rows"`
	TotalPages int                                `json:"total_pages"`
}

func (a *ExpensesByBearerAggregator) aggregateDetail(
	ctx context.Context,
	tenantID domain.ID,
	params *rollupCmds.ExpensesByBearerParams,
) (*ExpensesByBearerDetailResult, error) {
	runner, err := resolveRunner(ctx, a.sqlDB)
	if err != nil {
		return nil, fmt.Errorf("expenses_by_bearer detail: %w", err)
	}

	// Build shared filter — converts rollup-worker params to the canonical
	// filter struct so the query semantics match the list endpoint exactly.
	f := financialQueries.ExpenseFilters{
		TenantID: tenantID,
		Category: params.Category,
	}
	if params.BearerType != "" {
		f.BearerType = &params.BearerType
	}
	if params.SourceType != "" {
		f.SourceType = &params.SourceType
	}
	if params.ImportJobID != nil {
		f.ImportJobID = params.ImportJobID
	}
	if params.StartDate != "" {
		f.StartDate = &params.StartDate
	}
	if params.EndDate != "" {
		f.EndDate = &params.EndDate
	}

	countQ, countArgs, buildErr := financialQueries.BuildExpenseCountSQL(f)
	if buildErr != nil {
		return nil, fmt.Errorf("expenses_by_bearer detail: %w", buildErr)
	}
	var totalRows int64
	if err := runner.QueryRowContext(ctx, countQ, countArgs...).Scan(&totalRows); err != nil {
		return nil, fmt.Errorf("expenses_by_bearer detail: count query failed: %w", err)
	}

	// Build data query with pagination.
	fPage := f
	fPage.Page = params.Page
	fPage.PageSize = params.PageSize

	dataQ, dataArgs, buildErr := financialQueries.BuildExpenseSelectSQL(fPage)
	if buildErr != nil {
		return nil, fmt.Errorf("expenses_by_bearer detail: %w", buildErr)
	}

	rows, err := runner.QueryContext(ctx, dataQ, dataArgs...)
	if err != nil {
		return nil, fmt.Errorf("expenses_by_bearer detail: data query failed: %w", err)
	}
	defer rows.Close()

	var detailRows []reportingDomain.ExpenseDetailRow
	for rows.Next() {
		var row reportingDomain.ExpenseDetailRow
		var (
			expID, bearerIDStr       string
			propIDNull, vendorIDNull sql.NullString
			srcIDNull, importJobNull sql.NullString
			bearerIDNull             sql.NullString
		)
		if err := rows.Scan(
			&expID,
			&row.BearerType,
			&bearerIDNull,
			&row.BearerLabel,
			&row.BearerName,
			&propIDNull,
			&vendorIDNull,
			&row.VendorName,
			&row.Category,
			&row.Description,
			&row.Amount,
			&row.TaxAmount,
			&row.TotalAmount,
			&row.Currency,
			&row.IncurredDate,
			&row.PaidDate,
			&row.Status,
			&row.SourceType,
			&srcIDNull,
			&importJobNull,
		); err != nil {
			return nil, fmt.Errorf("expenses_by_bearer detail: scan failed: %w", err)
		}
		_ = bearerIDStr
		row.ExpenseID, _ = domain.ParseID(expID)
		if bearerIDNull.Valid {
			bid, _ := domain.ParseID(bearerIDNull.String)
			row.BearerID = &bid
		}
		if propIDNull.Valid {
			pid, _ := domain.ParseID(propIDNull.String)
			row.PropertyID = &pid
		}
		if vendorIDNull.Valid {
			vid, _ := domain.ParseID(vendorIDNull.String)
			row.VendorID = &vid
		}
		if srcIDNull.Valid {
			sid, _ := domain.ParseID(srcIDNull.String)
			row.SourceID = &sid
		}
		if importJobNull.Valid {
			jid, _ := domain.ParseID(importJobNull.String)
			row.ImportJobID = &jid
		}
		row.Currency = row.Currency
		row.Currency = row.Currency
		row.Currency = row.Currency
		detailRows = append(detailRows, row)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("expenses_by_bearer detail: rows error: %w", err)
	}

	totalPages := int(totalRows)/params.PageSize + 1
	if totalRows%int64(params.PageSize) == 0 && totalRows > 0 {
		totalPages = int(totalRows) / params.PageSize
	}

	return &ExpensesByBearerDetailResult{
		Rows:       detailRows,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	}, nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

type renterHydrationForBearer struct {
	FirstName string
	LastName  string
}

func hydrateRentersForBearer(
	ctx context.Context,
	runner queryRunner,
	tenantID domain.ID,
	renterIDs []string,
) (map[string]renterHydrationForBearer, error) {
	result := make(map[string]renterHydrationForBearer, len(renterIDs))
	if len(renterIDs) == 0 {
		return result, nil
	}

	q := `
SELECT id::text, COALESCE(first_name, ''), COALESCE(last_name, '')
FROM rental.renters
WHERE id = ANY($1::uuid[]) AND tenant_id = $2::uuid`

	rows, err := runner.QueryContext(ctx, q, uuidArray(renterIDs), tenantID.String())
	if err != nil {
		return nil, fmt.Errorf("hydrateRentersForBearer: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, first, last string
		if err := rows.Scan(&id, &first, &last); err != nil {
			return nil, err
		}
		result[id] = renterHydrationForBearer{FirstName: first, LastName: last}
	}
	return result, rows.Err()
}

func convertBearerTypeTotals(in map[string]reportingDomain.BearerTypeTotal) map[string]reportingDomain.BearerTypeTotal {
	return in
}
