-- Final deferred-reads phase: OwnerExpenseReader.ListByOwnerInPeriod.
--
-- Tenant-scoped via database.RunInTenantTx (SET LOCAL ROLE + app.current_tenant_id).
-- RLS scopes BOTH financial.expenses and property.properties to the caller's
-- tenant — both tables carry the same tenant_isolation policy keyed off
-- app.current_tenant() (see migration 20260312000004_migrate_rls_policies_to_helpers.sql),
-- so this query carries no explicit tenant_id predicate on either table, even
-- though the GORM path adds a redundant e.tenant_id = ? / p.tenant_id = ? filter
-- on top of the ambient RLS-scoped connection.
--
-- Fixed-shape read (owner_id + period bounds are the only variables — no
-- optional filters), mirroring ownerExpenseProjection's computed columns
-- exactly: incurred_date pre-formatted DD/MM/YYYY, total_amount pulled out of
-- the jsonb amount, property_id cast to text (NULL-safe).

-- name: ListOwnerExpensesInPeriod :many
-- Owner expenses plus advance recoveries for the period (see the UNION below).
--
-- id / property_id are selected as their raw physical uuid columns (not cast
-- to ::text) so sqlc's nullability inference stays accurate — property_id is
-- a nullable uuid column, and casting a nullable column through an expression
-- can cause sqlc's static analyzer to lose the NULL-ability and infer a
-- non-nullable Go string instead of pgtype.UUID/pgtype.Text. The Go mapper
-- (owner_expense_reader_sqlc_reader.go) does the ::text-equivalent
-- stringification with the shared pgUUIDToID / pgUUIDToStringPtr helpers.
-- total_amount is COALESCEd against an explicit ::bigint literal (not the
-- bare integer literal 0) so sqlc infers int64 instead of falling back to
-- interface{} when the two COALESCE branches' types are ambiguous to its
-- static analyzer.
SELECT e.id                                               AS id,
       e.property_id                                      AS property_id,
       COALESCE(e.vendor_name, '')                        AS vendor_name,
       COALESCE(e.category, '')                            AS category,
       COALESCE(e.description, '')                        AS description,
       TO_CHAR(e.incurred_date, 'DD/MM/YYYY')              AS incurred_date,
       (COALESCE((e.total_amount->>'amount')::BIGINT, 0::BIGINT))::BIGINT AS total_amount,
       e.status                                             AS status,
       e.purpose                                            AS purpose,
       COALESCE(e.funded_by, '')                            AS funded_by,
       COALESCE(e.channel, '')                              AS channel,
       COALESCE(e.channel_detail, '')                       AS channel_detail,
       COALESCE(e.recipient_name, '')                       AS recipient_name,
       e.incurred_date::date                                AS sort_date
FROM   financial.expenses e
WHERE  e.status IN ('approved', 'paid')
  AND  e.incurred_date BETWEEN sqlc.arg('period_start')::timestamptz AND sqlc.arg('period_end')::timestamptz
  AND (
        (e.bearer_type = 'owner' AND e.bearer_id = sqlc.arg('owner_id'))
     OR e.property_id IN (
            SELECT p.id
            FROM   property.properties p
            WHERE  p.owner_id = sqlc.arg('owner_id')
        )
  )
UNION ALL
-- Advance recoveries in the period are taken from the owner's share like a
-- cost, so the statement's payable subtracts them (purpose advance_recovery).
SELECT r.id                                               AS id,
       a.property_id                                      AS property_id,
       ''                                                 AS vendor_name,
       'advance_recovery'                                 AS category,
       ('Advance recovered — ' || a.reason)               AS description,
       TO_CHAR(r.recouped_at, 'DD/MM/YYYY')                AS incurred_date,
       (COALESCE((r.amount->>'amount')::BIGINT, 0::BIGINT))::BIGINT AS total_amount,
       'paid'                                             AS status,
       'advance_recovery'                                 AS purpose,
       a.funding_source::text                             AS funded_by,
       ''                                                 AS channel,
       ''                                                 AS channel_detail,
       ''                                                 AS recipient_name,
       r.recouped_at::date                                AS sort_date
FROM   financial.owner_advance_recoupments r
JOIN   financial.owner_advances a ON a.id = r.advance_id
WHERE  a.owner_id = sqlc.arg('owner_id')
  AND  r.recouped_at BETWEEN sqlc.arg('period_start')::timestamptz AND sqlc.arg('period_end')::timestamptz
UNION ALL
-- Money set aside for (or released from) the owner's property tax, one line per movement: the owner's
-- available-funds leg of the pair (owner_bucket IS NULL). A set-aside is a deduction (positive), a release
-- gives the money back (negative). The description carries the plan version.
SELECT le.id                                              AS id,
       le.property_id                                     AS property_id,
       ''                                                 AS vendor_name,
       'tax_reserve'                                      AS category,
       le.description                                     AS description,
       TO_CHAR(le.occurred_at, 'DD/MM/YYYY')               AS incurred_date,
       (-(le.amount->>'amount')::BIGINT)::BIGINT          AS total_amount,
       'paid'                                             AS status,
       'reserve_held'                                     AS purpose,
       ''                                                 AS funded_by,
       ''                                                 AS channel,
       ''                                                 AS channel_detail,
       ''                                                 AS recipient_name,
       le.occurred_at::date                               AS sort_date
FROM   financial.ledger_entries le
JOIN   financial.owner_accounts oa ON oa.id = le.account_id AND oa.tenant_id = le.tenant_id
WHERE  oa.owner_id = sqlc.arg('owner_id')
  AND  le.account_type = 'owner'
  AND  le.owner_bucket IS NULL
  AND  le.category IN ('owner_tax_reserve', 'owner_tax_reserve_release')
  AND  le.occurred_at BETWEEN sqlc.arg('period_start')::timestamptz AND sqlc.arg('period_end')::timestamptz
ORDER BY sort_date ASC, id ASC;
