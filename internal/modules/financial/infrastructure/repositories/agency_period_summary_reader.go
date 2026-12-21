package repositories

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// AgencyPeriodSummaryReader computes the agency-tab period aggregates
// (commission earned and operating outflow) from the ledger — the
// agency commission_revenue account's entries over [from, to], tenant-scoped
// via RLS. It lets AgencyPeriodSummaryService stay driver-free. Reads through
// database.InTenantTx so it enlists in the caller's unit-of-work when one is
// present, else opens its own tenant-scoped tx (which sets the RLS tenant GUC).
//
// Why the ledger and not financial.transactions: invoice-first tenants post
// commission as commission_income ledger entries, not rent_collection
// transactions, so the former transactions query returned 0 for them (#1172).
// The ledger is the system of record for the balance the tab already shows, so
// summing its entries keeps the period cards consistent with Net Balance.
type AgencyPeriodSummaryReader struct {
	pilotPool *pgxpool.Pool
}

// NewAgencyPeriodSummaryReader builds a reader over the RLS-fenced pool.
func NewAgencyPeriodSummaryReader(pool *pgxpool.Pool) *AgencyPeriodSummaryReader {
	return &AgencyPeriodSummaryReader{pilotPool: pool}
}

// AgencyPeriodTotals returns, for the tenant over [from, to] (inclusive), from
// the agency commission_revenue account's ledger entries by occurred_at:
//   - commissionEarned: SUM of commission credit entries (category commission_income)
//   - feesEarned:       SUM of fee-revenue credit entries (category fee_revenue)
//   - operatingOutflow: SUM of the absolute value of debit entries (opex)
//   - currency: the commission account's balance currency (defaults to XOF)
//
// Commission and fees are the agency's two revenue streams and both post as
// credits to the commission_revenue account (B-collect-2), so the former
// "sum all positive = commission" conflated them. They are split by category
// here so the tab can surface each distinctly; their sum still equals the total
// credited revenue (commission counts every positive entry that is not
// fee_revenue, so an unexpected credit category is never silently dropped).
//
// Scoping to the commission_revenue account's id naturally excludes the Model B
// cash account's trust_cash_in / owner_period_payout entries, which share
// account_type='agency' but belong to the trust-cash position, not the P&L.
func (r *AgencyPeriodSummaryReader) AgencyPeriodTotals(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (commissionEarned int64, feesEarned int64, operatingOutflow int64, currency string, err error) {
	currency = "XOF" // KCRA ledger default when no commission account exists yet

	err = database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			// Sum the commission-bucket agency legs in [from, to] (M2: the
			// bucket, not the former per-kind account_id, scopes the P&L). Positive
			// (credit) amounts are revenue, split commission vs fee by category;
			// negative (debit) amounts are operating outflow. No commission-bucket
			// legs → zero rows → 0/0/0.
			scanErr := tx.QueryRow(ctx, `
				SELECT
				  COALESCE(SUM((amount->>'amount')::bigint)
				           FILTER (WHERE (amount->>'amount')::bigint > 0
				                     AND category IS DISTINCT FROM 'fee_revenue'), 0) AS commission_earned,
				  COALESCE(SUM((amount->>'amount')::bigint)
				           FILTER (WHERE (amount->>'amount')::bigint > 0
				                     AND category = 'fee_revenue'), 0) AS fees_earned,
				  COALESCE(SUM(-(amount->>'amount')::bigint)
				           FILTER (WHERE (amount->>'amount')::bigint < 0), 0) AS operating_outflow
				FROM financial.ledger_entries
				WHERE tenant_id = $1
				  AND account_type = 'agency'
				  AND agency_bucket = 'commission'
				  AND occurred_at BETWEEN $2 AND $3`,
				idToPgUUID(tenantID), from, to).
				Scan(&commissionEarned, &feesEarned, &operatingOutflow)
			if scanErr != nil {
				return scanErr
			}

			// Currency from the commission account's balance (independent of
			// whether the period had any entries). Absent account → keep XOF.
			var cur string
			curErr := tx.QueryRow(ctx, `
				SELECT COALESCE(balance->>'currency', '')
				FROM financial.agency_accounts
				WHERE tenant_id = $1 AND kind = $2
				LIMIT 1`,
				idToPgUUID(tenantID), string(domain.AgencyAccountKindCommissionRevenue)).Scan(&cur)
			if curErr != nil && !errors.Is(curErr, pgx.ErrNoRows) {
				return curErr
			}
			if cur != "" {
				currency = cur
			}
			return nil
		})
	if err != nil {
		return 0, 0, 0, "", err
	}
	return commissionEarned, feesEarned, operatingOutflow, currency, nil
}

// cashBucketDelta is an agency leg's effect on its bucket, the same fold
// AgencyBucketBalanceReader uses, so the cash flow ties to the trust cash card.
const cashBucketDelta = `CASE
	WHEN (amount->>'amount')::bigint < 0 THEN (amount->>'amount')::bigint
	WHEN entry_type = 'credit'          THEN (amount->>'amount')::bigint
	ELSE -(amount->>'amount')::bigint
END`

// AgencyCashFlow returns the movement of the agency's trust cash (the cash bucket)
// over [from, to] by occurred_at: the cash held before from, the money in and out
// per category, and the cash held at to.
func (r *AgencyPeriodSummaryReader) AgencyCashFlow(
	ctx context.Context,
	tenantID sharedDomain.ID,
	from, to time.Time,
) (domain.AgencyCashFlow, error) {
	flow := domain.AgencyCashFlow{MoneyIn: []domain.AgencyCashFlowLine{}, MoneyOut: []domain.AgencyCashFlowLine{}}
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, `
				WITH cash AS (
				  SELECT category, occurred_at, `+cashBucketDelta+` AS delta
				  FROM financial.ledger_entries
				  WHERE tenant_id = $1
				    AND account_type = 'agency'
				    AND agency_bucket = 'cash'
				    AND occurred_at <= $3
				)
				SELECT 'opening' AS side, '' AS category, COALESCE(SUM(delta), 0)::bigint
				FROM cash WHERE occurred_at < $2
				UNION ALL
				SELECT CASE WHEN delta >= 0 THEN 'in' ELSE 'out' END, COALESCE(category, ''), SUM(delta)::bigint
				FROM cash WHERE occurred_at >= $2
				GROUP BY 1, 2`,
				idToPgUUID(tenantID), from, to)
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				var side, category string
				var sum int64
				if scanErr := rows.Scan(&side, &category, &sum); scanErr != nil {
					return scanErr
				}
				switch side {
				case "opening":
					flow.OpeningCash = sum
				case "in":
					flow.MoneyIn = append(flow.MoneyIn, domain.AgencyCashFlowLine{Category: category, Amount: sum})
				default:
					flow.MoneyOut = append(flow.MoneyOut, domain.AgencyCashFlowLine{Category: category, Amount: -sum})
				}
			}
			return rows.Err()
		})
	if err != nil {
		return domain.AgencyCashFlow{}, err
	}
	byAmount := func(lines []domain.AgencyCashFlowLine) func(i, j int) bool {
		return func(i, j int) bool { return lines[i].Amount > lines[j].Amount }
	}
	sort.Slice(flow.MoneyIn, byAmount(flow.MoneyIn))
	sort.Slice(flow.MoneyOut, byAmount(flow.MoneyOut))
	flow.ClosingCash = flow.OpeningCash
	for _, l := range flow.MoneyIn {
		flow.ClosingCash += l.Amount
	}
	for _, l := range flow.MoneyOut {
		flow.ClosingCash -= l.Amount
	}
	return flow, nil
}
