-- Disbursement batches with a funding plan (docs/proposals/agency/payments/owner-funds-before-payout.md §3.7).
--
-- A batch (financial.payment_batches, kind 'funding_plan') is a set of owner disbursements. Each row
-- records the part paid from the owner's own funds (a draft disbursement) and the part paid by an
-- agency advance (an owner advance request). The batch's progress is read from those records, so it
-- always matches the Payables tab and the Owner Advances screen.

-- name: CountDisbursementBatchesSince :one
SELECT COUNT(*)::int AS n
FROM financial.payment_batches
WHERE tenant_id = sqlc.arg(tenant_id)
  AND kind = 'funding_plan'
  AND created_at >= sqlc.arg(since)::timestamptz;

-- name: InsertDisbursementBatch :exec
INSERT INTO financial.payment_batches
    (id, tenant_id, kind, status, reference, notes, total_rows, created_by)
VALUES (sqlc.arg(id), sqlc.arg(tenant_id), 'funding_plan', 'pending', sqlc.arg(reference), sqlc.arg(notes),
        sqlc.arg(total_rows), sqlc.arg(created_by));

-- name: InsertDisbursementBatchRow :exec
INSERT INTO financial.payment_batch_rows
    (id, batch_id, tenant_id, owner_id, owner_name, state, amount_amount, amount_currency,
     from_funds_amount, advance_amount, method)
VALUES (sqlc.arg(id), sqlc.arg(batch_id), sqlc.arg(tenant_id), sqlc.arg(owner_id), sqlc.arg(owner_name), 'queued',
        sqlc.arg(amount), sqlc.arg(currency), sqlc.arg(from_funds_amount), sqlc.arg(advance_amount), sqlc.arg(method));

-- name: SettleDisbursementBatchRow :exec
-- Records what the row created (or why it could not be prepared).
UPDATE financial.payment_batch_rows
SET state = sqlc.arg(state),
    disbursement_id = sqlc.narg(disbursement_id),
    advance_id = sqlc.narg(advance_id),
    error_code = sqlc.narg(error_code),
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: SettleDisbursementBatch :exec
UPDATE financial.payment_batches
SET succeeded_rows = sqlc.arg(succeeded_rows),
    failed_rows = sqlc.arg(failed_rows),
    status = CASE WHEN sqlc.arg(succeeded_rows)::int = 0 THEN 'failed' ELSE 'completed' END,
    updated_at = now()
WHERE tenant_id = sqlc.arg(tenant_id) AND id = sqlc.arg(id);

-- name: ListDisbursementBatches :many
-- Newest first, with the funding totals and where each row's disbursement and advance stand.
SELECT
    b.id,
    b.reference,
    b.notes,
    b.created_at,
    b.created_by,
    COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), '')::text AS created_by_name,
    COUNT(r.id)::int AS rows_total,
    COUNT(r.id) FILTER (WHERE r.state = 'failed')::int AS rows_failed,
    COALESCE(SUM(r.from_funds_amount) FILTER (WHERE r.state <> 'failed'), 0)::bigint AS from_funds_total,
    COALESCE(SUM(r.advance_amount) FILTER (WHERE r.state <> 'failed'), 0)::bigint AS advance_total,
    COALESCE(MAX(r.amount_currency), 'XOF')::text AS currency,
    COUNT(r.id) FILTER (WHERE a.status = 'requested')::int AS rows_awaiting_approval,
    COUNT(r.id) FILTER (WHERE a.status = 'rejected')::int AS rows_advance_rejected,
    COUNT(r.id) FILTER (WHERE r.state <> 'failed'
        AND (r.disbursement_id IS NULL OR d.status = 'confirmed')
        AND (r.advance_id IS NULL OR a.status IN ('disbursed', 'partially_recouped', 'fully_recouped')
             -- a rejected advance leaves the funds part to pay on its own
             OR (a.status = 'rejected' AND r.disbursement_id IS NOT NULL)))::int AS rows_paid,
    COUNT(r.id) FILTER (WHERE d.status IN ('deposited', 'confirmed'))::int AS rows_sending,
    COUNT(r.id) FILTER (WHERE d.status IN ('cancelled', 'failed')
        OR (r.disbursement_id IS NULL AND a.status = 'rejected'))::int AS rows_stopped
FROM financial.payment_batches b
LEFT JOIN identity.users u ON u.id = b.created_by
LEFT JOIN financial.payment_batch_rows r ON r.batch_id = b.id AND r.tenant_id = b.tenant_id
LEFT JOIN financial.disbursement d ON d.id = r.disbursement_id AND d.tenant_id = r.tenant_id
LEFT JOIN financial.owner_advances a ON a.id = r.advance_id AND a.tenant_id = r.tenant_id
WHERE b.tenant_id = sqlc.arg(tenant_id)
  AND b.kind = 'funding_plan'
  AND (sqlc.narg(batch_id)::uuid IS NULL OR b.id = sqlc.narg(batch_id)::uuid)
GROUP BY b.id, b.reference, b.notes, b.created_at, b.created_by, u.first_name, u.last_name
ORDER BY b.created_at DESC
LIMIT sqlc.arg(row_limit);

-- name: ListDisbursementBatchRows :many
SELECT
    r.id,
    r.owner_id,
    r.owner_name,
    COALESCE(CASE WHEN COALESCE(NULLIF(o.owner_type, ''), 'individual') IN ('individual', 'individual_enterprise')
                  THEN NULLIF(o.salutation, '') END, '')::text AS owner_salutation,
    r.state,
    COALESCE(r.amount_amount, 0)::bigint AS amount,
    COALESCE(r.amount_currency, 'XOF')::text AS currency,
    r.from_funds_amount,
    r.advance_amount,
    r.method,
    r.disbursement_id,
    r.advance_id,
    COALESCE(r.error_code, '')::text AS error_code,
    COALESCE(d.status, '')::text AS disbursement_status,
    COALESCE(a.status, '')::text AS advance_status,
    -- Where the payment goes, for the sending instructions: the disbursement's destination, else the
    -- owner's default account for the method (an advance-only row has no disbursement). Labels only.
    COALESCE(NULLIF(d.destination_snapshot->>'label', ''),
             (SELECT pa.label FROM financial.party_accounts pa
              WHERE pa.tenant_id = r.tenant_id AND pa.holder_type = 'owner' AND pa.holder_id = r.owner_id
                AND pa.kind = r.method AND pa.active AND pa.deleted_at IS NULL
              ORDER BY pa.is_primary DESC, pa.created_at LIMIT 1),
             '')::text AS destination_label
FROM financial.payment_batch_rows r
LEFT JOIN owner.owners o ON o.id = r.owner_id AND o.tenant_id = r.tenant_id
LEFT JOIN financial.disbursement d ON d.id = r.disbursement_id AND d.tenant_id = r.tenant_id
LEFT JOIN financial.owner_advances a ON a.id = r.advance_id AND a.tenant_id = r.tenant_id
WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.batch_id = sqlc.arg(batch_id)
ORDER BY r.owner_name, r.id;

-- name: GetAgencyAdvanceFunds :one
-- Agency funds available for advances (§3.4): the agency's own money (the commission bucket of the
-- agency ledger), less what agency-funded advances still owe (paid out, not yet recovered: an
-- agency-funded advance posts nothing when paid), less advances approved but not yet paid. Advances
-- still waiting for approval are returned separately; they are not committed yet.
WITH own AS (
    SELECT COALESCE(SUM(CASE
               WHEN (le.amount->>'amount')::bigint < 0 THEN (le.amount->>'amount')::bigint
               WHEN le.entry_type = 'credit' THEN (le.amount->>'amount')::bigint
               ELSE -(le.amount->>'amount')::bigint END), 0)::bigint AS commission
    FROM financial.ledger_entries le
    WHERE le.tenant_id = sqlc.arg(tenant_id)
      AND le.account_type = 'agency'
      AND le.agency_bucket = 'commission'
), adv AS (
    SELECT
        COALESCE(SUM((oa.outstanding_amount->>'amount')::bigint)
            FILTER (WHERE oa.status IN ('disbursed', 'partially_recouped')), 0)::bigint AS outstanding,
        COALESCE(SUM((oa.principal_amount->>'amount')::bigint) FILTER (WHERE oa.status = 'approved'), 0)::bigint AS approved_unpaid,
        COALESCE(SUM((oa.principal_amount->>'amount')::bigint) FILTER (WHERE oa.status = 'requested'), 0)::bigint AS awaiting_approval
    FROM financial.owner_advances oa
    WHERE oa.tenant_id = sqlc.arg(tenant_id)
      AND oa.funding_source = 'agency_funds'
)
SELECT own.commission, adv.outstanding, adv.approved_unpaid, adv.awaiting_approval
FROM own, adv;

-- name: CountBatchRowsForAdvance :one
-- Whether an advance was requested by a batch row (it is then paid when the batch is sent).
SELECT COUNT(*)::int
FROM financial.payment_batch_rows r
WHERE r.tenant_id = sqlc.arg(tenant_id) AND r.advance_id = sqlc.arg(advance_id);

-- name: CountPendingBatchAdvancesForDisbursement :one
-- Batch rows whose disbursement still has an advance to send with it: such a disbursement is
-- sent from its batch, so the owner gets both parts together.
SELECT COUNT(*)::int
FROM financial.payment_batch_rows r
JOIN financial.owner_advances a ON a.id = r.advance_id AND a.tenant_id = r.tenant_id
WHERE r.tenant_id = sqlc.arg(tenant_id)
  AND r.disbursement_id = sqlc.arg(disbursement_id)
  AND a.status IN ('requested', 'approved');

-- name: ListDisbursementFunding :many
-- How each disbursement is funded beyond its payee type: the advance paid with it and the batch it
-- belongs to, for the Payables and History tabs.
SELECT d.id,
       d.payee_type,
       COALESCE(r.advance_amount, 0)::bigint AS advance_amount,
       COALESCE(a.status, '')::text AS advance_status,
       pb.id AS batch_id,
       COALESCE(pb.reference, '')::text AS batch_reference
FROM financial.disbursement d
LEFT JOIN financial.payment_batch_rows r ON r.disbursement_id = d.id AND r.tenant_id = d.tenant_id
LEFT JOIN financial.owner_advances a ON a.id = r.advance_id AND a.tenant_id = r.tenant_id
LEFT JOIN financial.payment_batches pb ON pb.id = r.batch_id AND pb.tenant_id = r.tenant_id
WHERE d.tenant_id = sqlc.arg(tenant_id) AND d.id = ANY(sqlc.arg(ids)::uuid[]);
