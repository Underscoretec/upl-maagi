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

// OwnerDisbursementsAggregator executes the owner_disbursements report type.
type OwnerDisbursementsAggregator struct {
	sqlDB *sql.DB
}

// NewOwnerDisbursementsAggregator constructs the aggregator.
func NewOwnerDisbursementsAggregator(sqlDB *sql.DB) *OwnerDisbursementsAggregator {
	return &OwnerDisbursementsAggregator{sqlDB: sqlDB}
}

// Aggregate dispatches to rollup or detail mode.
func (a *OwnerDisbursementsAggregator) Aggregate(
	ctx context.Context,
	cmd rollupCmds.SubmitAgencyRollupCommand,
) (interface{}, error) {
	params, ok := cmd.Params.(*rollupCmds.OwnerDisbursementsParams)
	if !ok {
		return nil, fmt.Errorf("owner_disbursements aggregator: params must be *OwnerDisbursementsParams")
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

type ownerYearKey struct {
	OwnerID string
	Year    int
}

type ownerYearAgg struct {
	Disbursed        int64
	AdvanceCount     int
	LedgerDebitCount int
}

func (a *OwnerDisbursementsAggregator) aggregateRollup(
	ctx context.Context,
	tenantID domain.ID,
	params *rollupCmds.OwnerDisbursementsParams,
) (*reportingDomain.AgencyOwnerDisbursementRollup, error) {
	runner, err := resolveRunner(ctx, a.sqlDB)
	if err != nil {
		return nil, fmt.Errorf("owner_disbursements rollup: %w", err)
	}

	currency := "XOF"
	type rawRow struct {
		OwnerID          string
		Year             int
		Disbursed        int64
		AdvanceCount     int
		LedgerDebitCount int
	}
	var allRows []rawRow

	// --- advances_only source ---
	// owner_advances has tenant_id and owner_id directly — no need to join
	// owner_accounts (and there is no oa.owner_account_id column anyway; the
	// earlier proposal sketch assumed a relationship that doesn't exist).
	if params.Mode == "advances_only" || params.Mode == "all" {
		q := `
SELECT
    oa.owner_id::text                                          AS owner_id,
    EXTRACT(YEAR FROM oa.disbursed_at)::int                    AS year,
    SUM((oa.principal_amount->>'amount')::bigint)              AS disbursed,
    COUNT(*)                                                   AS advance_count,
    0                                                          AS ledger_debit_count
FROM financial.owner_advances oa
WHERE oa.tenant_id = $1
  AND oa.status IN ('disbursed','fully_recouped')
  AND ($2::date IS NULL OR oa.disbursed_at >= $2::date)
  AND ($3::date IS NULL OR oa.disbursed_at <= $3::date)
  AND ($4::uuid IS NULL OR oa.owner_id = $4::uuid)`
		args := []interface{}{
			tenantID.String(),
			nullableDate(params.StartDate),
			nullableDate(params.EndDate),
			nullableUUID(params.OwnerID),
		}
		if params.ImportJobID != nil {
			q += fmt.Sprintf(" AND oa.source_id = $%d::uuid", len(args)+1)
			args = append(args, params.ImportJobID.String())
		}
		q += "\nGROUP BY oa.owner_id, EXTRACT(YEAR FROM oa.disbursed_at)\nORDER BY oa.owner_id, year"

		rows, qErr := runner.QueryContext(ctx, q, args...)
		if qErr != nil {
			return nil, fmt.Errorf("owner_disbursements rollup (advances): %w", qErr)
		}
		for rows.Next() {
			var r rawRow
			if err := rows.Scan(&r.OwnerID, &r.Year, &r.Disbursed, &r.AdvanceCount, &r.LedgerDebitCount); err != nil {
				rows.Close()
				return nil, fmt.Errorf("owner_disbursements rollup (advances) scan: %w", err)
			}
			allRows = append(allRows, r)
		}
		rows.Close()
		if rows.Err() != nil {
			return nil, rows.Err()
		}
	}

	// --- ledger_only source ---
	if params.Mode == "ledger_only" || params.Mode == "all" {
		q := `
SELECT
    acc.owner_id::text                                         AS owner_id,
    EXTRACT(YEAR FROM le.occurred_at)::int                     AS year,
    SUM((le.amount->>'amount')::bigint)                        AS disbursed,
    0                                                          AS advance_count,
    COUNT(*)                                                   AS ledger_debit_count
FROM financial.ledger_entries le
JOIN financial.owner_accounts acc ON acc.id = le.account_id
WHERE le.tenant_id = $1
  AND le.account_type = 'owner'
  AND le.entry_type IN ('debit','payment')
  AND le.source_type <> 'owner_advance_disbursement'
  AND ($2::date IS NULL OR le.occurred_at >= $2::date)
  AND ($3::date IS NULL OR le.occurred_at <= $3::date)
  AND ($4::uuid IS NULL OR acc.owner_id = $4::uuid)
GROUP BY acc.owner_id, EXTRACT(YEAR FROM le.occurred_at)
ORDER BY acc.owner_id, year`
		args := []interface{}{
			tenantID.String(),
			nullableDate(params.StartDate),
			nullableDate(params.EndDate),
			nullableUUID(params.OwnerID),
		}
		rows, qErr := runner.QueryContext(ctx, q, args...)
		if qErr != nil {
			return nil, fmt.Errorf("owner_disbursements rollup (ledger): %w", qErr)
		}
		for rows.Next() {
			var r rawRow
			if err := rows.Scan(&r.OwnerID, &r.Year, &r.Disbursed, &r.AdvanceCount, &r.LedgerDebitCount); err != nil {
				rows.Close()
				return nil, fmt.Errorf("owner_disbursements rollup (ledger) scan: %w", err)
			}
			allRows = append(allRows, r)
		}
		rows.Close()
		if rows.Err() != nil {
			return nil, rows.Err()
		}
	}

	// Merge rows by (owner_id, year).
	merged := make(map[ownerYearKey]*ownerYearAgg)
	for _, r := range allRows {
		k := ownerYearKey{OwnerID: r.OwnerID, Year: r.Year}
		agg, ok := merged[k]
		if !ok {
			agg = &ownerYearAgg{}
			merged[k] = agg
		}
		agg.Disbursed += r.Disbursed
		agg.AdvanceCount += r.AdvanceCount
		agg.LedgerDebitCount += r.LedgerDebitCount
	}

	// Collect unique owner IDs (sorted for deterministic output).
	ownerIDSet := make(map[string]struct{})
	for k := range merged {
		ownerIDSet[k.OwnerID] = struct{}{}
	}
	ownerIDs := make([]string, 0, len(ownerIDSet))
	for id := range ownerIDSet {
		ownerIDs = append(ownerIDs, id)
	}
	sort.Strings(ownerIDs)

	// Hydrate owner display fields.
	ownerHydration, err := hydrateOwners(ctx, runner, tenantID, ownerIDs)
	if err != nil {
		return nil, fmt.Errorf("owner_disbursements rollup: hydration failed: %w", err)
	}

	owners := make([]reportingDomain.OwnerRollupRow, 0, len(ownerIDs))
	totals := reportingDomain.OwnerDisbursementTotals{
		TotalDisbursed: 0,
	}

	for _, ownerIDStr := range ownerIDs {
		// Collect and sort years for this owner.
		var years []int
		for k := range merged {
			if k.OwnerID == ownerIDStr {
				years = append(years, k.Year)
			}
		}
		sort.Ints(years)

		var ownerTotal int64
		byYear := make([]reportingDomain.OwnerYearRow, 0, len(years))
		for _, yr := range years {
			k := ownerYearKey{OwnerID: ownerIDStr, Year: yr}
			agg := merged[k]
			ownerTotal += agg.Disbursed
			byYear = append(byYear, reportingDomain.OwnerYearRow{
				Year:             yr,
				Disbursed:        agg.Disbursed,
				AdvanceCount:     agg.AdvanceCount,
				LedgerDebitCount: agg.LedgerDebitCount,
			})
		}

		ownerID, parseErr := domain.ParseID(ownerIDStr)
		if parseErr != nil {
			continue
		}

		h := ownerHydration[ownerIDStr]
		row := reportingDomain.OwnerRollupRow{
			OwnerID:        ownerID,
			OwnerCode:      h.Code,
			OwnerName:      h.DisplayName,
			OwnerSalutation: h.Salutation,
			PropertyCount:  h.PropertyCount,
			TotalDisbursed: ownerTotal,
			ByYear:         byYear,
			Links: reportingDomain.OwnerLinks{
				Owner:    fmt.Sprintf("/api/v1/owners/%s", ownerIDStr),
				Ledger:   fmt.Sprintf("/api/v1/accounts/owners/%s/ledger", ownerIDStr),
				Advances: fmt.Sprintf("/api/v1/owners/%s/advances", ownerIDStr),
			},
		}
		owners = append(owners, row)

		totals.TotalDisbursed += ownerTotal
		totals.OwnerCount++
	}

	period := reportingDomain.RollupPeriod{
		StartDate: params.StartDate,
		EndDate:   params.EndDate,
	}
	if period.EndDate == "" {
		period.EndDate = time.Now().Format("2006-01-02")
	}

	return &reportingDomain.AgencyOwnerDisbursementRollup{
		Period:   period,
		Currency: currency,
		Totals:   totals,
		Owners:   owners,
	}, nil
}

// ---------------------------------------------------------------------------
// Detail mode
// ---------------------------------------------------------------------------

// OwnerDisbursementDetailResult is the paginated detail payload.
type OwnerDisbursementDetailResult struct {
	Rows       []reportingDomain.OwnerDisbursementDetailRow `json:"rows"`
	Page       int                                          `json:"page"`
	PageSize   int                                          `json:"page_size"`
	TotalRows  int64                                        `json:"total_rows"`
	TotalPages int                                          `json:"total_pages"`
}

func (a *OwnerDisbursementsAggregator) aggregateDetail(
	ctx context.Context,
	tenantID domain.ID,
	params *rollupCmds.OwnerDisbursementsParams,
) (*OwnerDisbursementDetailResult, error) {
	runner, err := resolveRunner(ctx, a.sqlDB)
	if err != nil {
		return nil, fmt.Errorf("owner_disbursements detail: %w", err)
	}

	var allDetailRows []reportingDomain.OwnerDisbursementDetailRow
	var totalRows int64

	if params.Mode == "advances_only" || params.Mode == "all" {
		rows, count, qErr := a.queryAdvancesDetail(ctx, runner, tenantID, params)
		if qErr != nil {
			return nil, qErr
		}
		allDetailRows = append(allDetailRows, rows...)
		totalRows += count
	}

	if params.Mode == "ledger_only" || params.Mode == "all" {
		rows, count, qErr := a.queryLedgerDetail(ctx, runner, tenantID, params)
		if qErr != nil {
			return nil, qErr
		}
		allDetailRows = append(allDetailRows, rows...)
		totalRows += count
	}

	// Apply manual pagination since we may be merging two sources.
	offset := (params.Page - 1) * params.PageSize
	end := offset + params.PageSize
	if offset > len(allDetailRows) {
		offset = len(allDetailRows)
	}
	if end > len(allDetailRows) {
		end = len(allDetailRows)
	}
	page := allDetailRows[offset:end]

	// The ledger/advance detail SQL carries the owner's name but not their title:
	// read it for the owners on this page (a person's title; none for a company).
	pageOwnerIDs := make([]string, 0, len(page))
	seenOwner := make(map[string]bool, len(page))
	for _, r := range page {
		if id := r.OwnerID.String(); id != "" && !seenOwner[id] {
			seenOwner[id] = true
			pageOwnerIDs = append(pageOwnerIDs, id)
		}
	}
	if hyd, hErr := hydrateOwners(ctx, runner, tenantID, pageOwnerIDs); hErr == nil {
		for i := range page {
			page[i].OwnerSalutation = hyd[page[i].OwnerID.String()].Salutation
		}
	}

	totalPages := int(totalRows)/params.PageSize + 1
	if totalRows%int64(params.PageSize) == 0 && totalRows > 0 {
		totalPages = int(totalRows) / params.PageSize
	}

	return &OwnerDisbursementDetailResult{
		Rows:       page,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalRows:  totalRows,
		TotalPages: totalPages,
	}, nil
}

func (a *OwnerDisbursementsAggregator) queryAdvancesDetail(
	ctx context.Context,
	runner queryRunner,
	tenantID domain.ID,
	params *rollupCmds.OwnerDisbursementsParams,
) ([]reportingDomain.OwnerDisbursementDetailRow, int64, error) {
	// Build shared filter for the disbursed/fully_recouped advances query.
	f := financialQueries.OwnerAdvanceFilters{
		TenantID: tenantID,
		OwnerID:  params.OwnerID,
		Statuses: []string{"disbursed", "fully_recouped"},
	}
	if params.StartDate != "" {
		f.StartDate = &params.StartDate
	}
	if params.EndDate != "" {
		f.EndDate = &params.EndDate
	}
	if params.ImportJobID != nil {
		f.ImportJobID = params.ImportJobID
	}

	q, args, buildErr := financialQueries.BuildOwnerAdvanceSelectSQL(f)
	if buildErr != nil {
		return nil, 0, fmt.Errorf("owner_disbursements detail (advances): %w", buildErr)
	}

	rows, err := runner.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("owner_disbursements detail (advances): %w", err)
	}
	defer rows.Close()

	var result []reportingDomain.OwnerDisbursementDetailRow
	for rows.Next() {
		var row reportingDomain.OwnerDisbursementDetailRow
		var (
			recordID, ownerID, propertyID, txID, srcID string
			propertyIDNull, txIDNull, srcIDNull        sql.NullString
			importJobIDNull                            sql.NullString
		)
		_ = propertyID
		if err := rows.Scan(
			&recordID,
			&row.SourceTable,
			&ownerID,
			&row.OwnerCode,
			&row.OwnerName,
			&propertyIDNull,
			&row.OccurredAt,
			&row.Amount,
			&row.Currency,
			&row.Status,
			&row.EntryType,
			&txIDNull,
			&row.SourceType,
			&srcIDNull,
			&importJobIDNull,
		); err != nil {
			return nil, 0, fmt.Errorf("owner_disbursements detail (advances) scan: %w", err)
		}
		_ = txID
		_ = srcID
		row.RecordID, _ = domain.ParseID(recordID)
		row.OwnerID, _ = domain.ParseID(ownerID)
		if propertyIDNull.Valid {
			pid, _ := domain.ParseID(propertyIDNull.String)
			row.PropertyID = &pid
		}
		if txIDNull.Valid {
			tid, _ := domain.ParseID(txIDNull.String)
			row.TransactionID = &tid
		}
		if srcIDNull.Valid {
			sid, _ := domain.ParseID(srcIDNull.String)
			row.SourceID = &sid
		}
		if importJobIDNull.Valid {
			jid, _ := domain.ParseID(importJobIDNull.String)
			row.ImportJobID = &jid
		}
		row.Currency = row.Currency
		result = append(result, row)
	}
	return result, int64(len(result)), rows.Err()
}

func (a *OwnerDisbursementsAggregator) queryLedgerDetail(
	ctx context.Context,
	runner queryRunner,
	tenantID domain.ID,
	params *rollupCmds.OwnerDisbursementsParams,
) ([]reportingDomain.OwnerDisbursementDetailRow, int64, error) {
	// Build shared filter — matches the rollup worker's semantics exactly:
	// debit+payment entries, excluding owner_advance_disbursement source.
	f := financialQueries.OwnerLedgerFilters{
		TenantID:           tenantID,
		OwnerID:            params.OwnerID,
		EntryTypes:         []string{"debit", "payment"},
		ExcludeSourceTypes: []string{"owner_advance_disbursement"},
	}
	if params.StartDate != "" {
		f.StartDate = &params.StartDate
	}
	if params.EndDate != "" {
		f.EndDate = &params.EndDate
	}

	q, args, buildErr := financialQueries.BuildOwnerLedgerSelectSQL(f)
	if buildErr != nil {
		return nil, 0, fmt.Errorf("owner_disbursements detail (ledger): %w", buildErr)
	}

	rows, err := runner.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("owner_disbursements detail (ledger): %w", err)
	}
	defer rows.Close()

	var result []reportingDomain.OwnerDisbursementDetailRow
	for rows.Next() {
		var row reportingDomain.OwnerDisbursementDetailRow
		var (
			recordID, ownerID  string
			propIDNull, txNull sql.NullString
			srcIDNull          sql.NullString
			importJobIDNull    sql.NullString
		)
		if err := rows.Scan(
			&recordID,
			&row.SourceTable,
			&ownerID,
			&row.OwnerCode,
			&row.OwnerName,
			&propIDNull,
			&row.OccurredAt,
			&row.Amount,
			&row.Currency,
			&row.Status,
			&row.EntryType,
			&txNull,
			&row.SourceType,
			&srcIDNull,
			&importJobIDNull,
		); err != nil {
			return nil, 0, fmt.Errorf("owner_disbursements detail (ledger) scan: %w", err)
		}
		row.RecordID, _ = domain.ParseID(recordID)
		row.OwnerID, _ = domain.ParseID(ownerID)
		if propIDNull.Valid {
			pid, _ := domain.ParseID(propIDNull.String)
			row.PropertyID = &pid
		}
		if txNull.Valid {
			tid, _ := domain.ParseID(txNull.String)
			row.TransactionID = &tid
		}
		if srcIDNull.Valid {
			sid, _ := domain.ParseID(srcIDNull.String)
			row.SourceID = &sid
		}
		if importJobIDNull.Valid {
			jid, _ := domain.ParseID(importJobIDNull.String)
			row.ImportJobID = &jid
		}
		row.Currency = row.Currency
		result = append(result, row)
	}
	return result, int64(len(result)), rows.Err()
}

// ---------------------------------------------------------------------------
// Hydration helpers
// ---------------------------------------------------------------------------

type ownerHydration struct {
	Code          string
	DisplayName   string
	Salutation    string // title code of an individual owner; empty for a company
	PropertyCount int
}

func hydrateOwners(
	ctx context.Context,
	runner queryRunner,
	tenantID domain.ID,
	ownerIDs []string,
) (map[string]ownerHydration, error) {
	result := make(map[string]ownerHydration, len(ownerIDs))
	if len(ownerIDs) == 0 {
		return result, nil
	}

	// Schema notes:
	//   - owner.owners has owner_code (not "code"), owner_type, company_name,
	//     first_name, last_name. There is no display_name column.
	//   - The check constraint guarantees company_name for non-individual types
	//     and first/last for individuals; both branches are safe to coalesce.
	//   - property.properties (NOT property_management.properties — the schema
	//     is named "property" — see information_schema).
	//   - The property count must reflect properties STILL under the agency's
	//     management. property_status values like `terminated`, `sold`, and
	//     `inactive` mark properties that have left the agency's management;
	//     including them in the count overstates the owner's portfolio.
	q := `
SELECT
    o.id::text,
    COALESCE(o.owner_code, ''),
    CASE
        WHEN o.owner_type IN ('individual', 'individual_enterprise')
            THEN TRIM(BOTH ' ' FROM COALESCE(o.first_name, '') || ' ' || COALESCE(o.last_name, ''))
        ELSE COALESCE(o.company_name, '')
    END AS display_name,
    COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise') THEN NULLIF(o.salutation, '') END, '') AS salutation,
    COUNT(DISTINCT p.id) FILTER (
        WHERE p.id IS NOT NULL
          AND p.property_status NOT IN ('terminated', 'sold', 'inactive')
    ) AS property_count
FROM owner.owners o
LEFT JOIN property.properties p ON p.owner_id = o.id AND p.tenant_id = o.tenant_id
WHERE o.id = ANY($1::uuid[])
  AND o.tenant_id = $2::uuid
GROUP BY o.id, o.owner_code, o.owner_type, o.salutation, o.company_name, o.first_name, o.last_name`

	rows, err := runner.QueryContext(ctx, q, uuidArray(ownerIDs), tenantID.String())
	if err != nil {
		return nil, fmt.Errorf("hydrateOwners: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, code, displayName, salutation string
		var propCount int
		if err := rows.Scan(&id, &code, &displayName, &salutation, &propCount); err != nil {
			return nil, fmt.Errorf("hydrateOwners scan: %w", err)
		}
		result[id] = ownerHydration{
			Code:          code,
			DisplayName:   displayName,
			Salutation:    salutation,
			PropertyCount: propCount,
		}
	}
	return result, rows.Err()
}
