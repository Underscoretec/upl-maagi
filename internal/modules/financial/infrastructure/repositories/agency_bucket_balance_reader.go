package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// AgencyBucketBalanceReader projects a tenant's agency balances per bucket
// (Model B M2) directly from the ledger — the single source of truth. A bucket's
// balance is SUM(balanceDelta) over the tenant's agency legs tagged with that
// bucket, which is independent of how many agency_accounts rows exist: it is
// correct both before the row-collapse (legs spread across kind rows) and after
// (legs on the one canonical row), because agency_bucket partitions the legs.
//
// The signed-sum SQL mirrors balanceDelta for agency legs exactly:
//   - a pre-signed leg (amount < 0, the legacy Negate() path) contributes as-is;
//   - otherwise a credit adds, a debit (or anything else) subtracts.
//
// Verified behaviour-neutral on KCRA: this projection reproduces the former
// per-kind agency_accounts.balance to the cent (diff = 0 for cash / commission /
// deposit_liability).
type AgencyBucketBalanceReader struct {
	pilotPool *pgxpool.Pool
}

// NewAgencyBucketBalanceReader builds a reader over the RLS-fenced pool.
func NewAgencyBucketBalanceReader(pool *pgxpool.Pool) *AgencyBucketBalanceReader {
	return &AgencyBucketBalanceReader{pilotPool: pool}
}

// BucketBalances returns the tenant's agency balances broken down by bucket, in
// the given currency (balances are currency-homogeneous per tenant). Buckets
// with no legs read as zero.
func (r *AgencyBucketBalanceReader) BucketBalances(
	ctx context.Context,
	tenantID sharedDomain.ID,
	currency string,
) (domain.AgencyBalances, error) {
	if currency == "" {
		currency = "XOF"
	}
	balances := domain.NewAgencyBalances(currency)

	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			rows, qErr := tx.Query(ctx, `
				SELECT agency_bucket,
				       COALESCE(SUM(
				           CASE
				               WHEN (amount->>'amount')::bigint < 0 THEN (amount->>'amount')::bigint
				               WHEN entry_type = 'credit'          THEN (amount->>'amount')::bigint
				               ELSE -(amount->>'amount')::bigint
				           END), 0) AS delta
				FROM financial.ledger_entries
				WHERE tenant_id = $1
				  AND account_type = 'agency'
				  AND agency_bucket IS NOT NULL
				GROUP BY agency_bucket`,
				idToPgUUID(tenantID))
			if qErr != nil {
				return qErr
			}
			defer rows.Close()
			for rows.Next() {
				var bucket string
				var delta int64
				if scanErr := rows.Scan(&bucket, &delta); scanErr != nil {
					return scanErr
				}
				balances.Apply(domain.AgencyBucket(bucket), delta)
			}
			return rows.Err()
		})
	if err != nil {
		return domain.NewAgencyBalances(currency), err
	}
	return balances, nil
}

// TrustTotals returns what explains the trust cash beyond the bucket balances:
// the money in and out of the cash bucket to date, the owners' balances split by
// sign, and the owner opening balances (agency legs of source_type
// owner_opening_balance, which carry no bucket and no cash).
func (r *AgencyBucketBalanceReader) TrustTotals(ctx context.Context, tenantID sharedDomain.ID) (domain.AgencyTrustTotals, error) {
	var t domain.AgencyTrustTotals
	err := database.InTenantTx(ctx, r.pilotPool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			if qErr := tx.QueryRow(ctx, `
				WITH agency AS (
				  SELECT agency_bucket, category, source_type,
				         CASE
				             WHEN (amount->>'amount')::bigint < 0 THEN (amount->>'amount')::bigint
				             WHEN entry_type = 'credit'          THEN (amount->>'amount')::bigint
				             ELSE -(amount->>'amount')::bigint
				         END AS delta
				  FROM financial.ledger_entries
				  WHERE tenant_id = $1 AND account_type = 'agency'
				)
				SELECT
				  COALESCE(SUM(delta) FILTER (WHERE agency_bucket = 'cash' AND delta > 0), 0)::bigint,
				  COALESCE(-SUM(delta) FILTER (WHERE agency_bucket = 'cash' AND delta < 0
				                                 AND category = 'owner_period_payout'), 0)::bigint,
				  COALESCE(-SUM(delta) FILTER (WHERE agency_bucket = 'cash' AND delta < 0
				                                 AND category IS DISTINCT FROM 'owner_period_payout'), 0)::bigint,
				  COALESCE(SUM(delta) FILTER (WHERE source_type = 'owner_opening_balance'), 0)::bigint
				FROM agency`,
				idToPgUUID(tenantID)).Scan(&t.Collected, &t.PaidToOwners, &t.OtherPaidOut, &t.OwnerOpeningBalances); qErr != nil {
				return qErr
			}
			return tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(b) FILTER (WHERE b > 0), 0)::bigint,
				       COALESCE(SUM(b) FILTER (WHERE b < 0), 0)::bigint
				FROM (SELECT (balance->>'amount')::bigint AS b
				      FROM financial.owner_accounts WHERE tenant_id = $1) o`,
				idToPgUUID(tenantID)).Scan(&t.OwnersInCredit, &t.OwnersOwing)
		})
	if err != nil {
		return domain.AgencyTrustTotals{}, err
	}
	return t, nil
}
