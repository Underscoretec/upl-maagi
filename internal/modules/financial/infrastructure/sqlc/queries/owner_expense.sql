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
       e.status                                             AS status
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
ORDER BY e.incurred_date ASC, e.created_at ASC;
