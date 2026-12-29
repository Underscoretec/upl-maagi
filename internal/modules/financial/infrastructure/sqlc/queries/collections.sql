-- Collections workspace (F2a of the Finance remap) — a READ-ONLY view of
-- incoming payments (financial.payments) with a derived clearance-state label.
-- No new DB enum, no write path, no gate: clearance_state is computed in SQL
-- from financial.payments.status x payment_allocations presence, matching the
-- domain's existing vocabulary (domain.PaymentStatus, payment.go:107;
-- MetadataKeyNeedsReconciliation, payment.go:283). See collections_reader.go
-- for the exact state-machine-free derivation this mirrors in Go comments.
--
-- financial.payments IS, by construction, the incoming-money table: every
-- write path that inserts a row (PaymentService.InitiatePayment,
-- InvoicePaymentService.RecordInvoicePayment/RecordUnlinkedPayment) represents
-- money received FROM a renter/payer. Outgoing ad-hoc operations (vendor
-- payments, renter refunds — PaymentCenterService.RecordVendorPayment/
-- RecordRenterRefund) post directly to financial.transactions and never create
-- a financial.payments row, so no payment_type/payee filter is needed here to
-- exclude them.
--
-- property_unit resolution is best-effort and keyed off the payment's OWN
-- invoice_id (not a fan-out over all of its allocations): financial.payments
-- -> financial.invoices -> rental.leases -> property.properties/units. A
-- payment with no invoice_id (e.g. RecordUnlinkedPayment's flagged rows) or an
-- unresolved chain simply yields an empty property/unit — never an error, and
-- never a multiplied row (all joins below are to-one).
--
-- payer_name similarly best-effort: rental.renters by payer_id (the renter
-- PROFILE id — see memory project_invoice_client_id_is_renter_profile_id /
-- InvoicePaymentService.RecordInvoicePayment's `in.ClientID` ==
-- payment.PayerID), falling back through company_name, then payer_email, to
-- "" when nothing resolves (e.g. the generic PaymentService.InitiatePayment
-- placeholder-ID path).
--
-- clearance_state derivation (priority order, first match wins — see the
-- header comment on collections_reader.go for the full narrative on why
-- "received" and "flagged" collapse the way they do, and why "matched" and
-- "compensated" collapse into one terminal label in THIS increment):
--   1. flagged     — metadata->>'needs_reconciliation' = 'true' (the explicit
--                     IF-11 record+flag signal; payment.go:283).
--   2. in_transit  — status IN (pending, processing, on_hold): async method
--                     staged, not yet cleared (invoice_payment_service.go's
--                     shouldStageForClearance / PaymentStatusOnHold).
--   3. received    — status = completed AND allocated_amount <= 0, NOT
--                     flagged: money landed but has not been matched to an
--                     invoice yet (benign — e.g. the generic/legacy
--                     InitiatePayment path never correlates at all).
--   4. allocated   — status = completed AND 0 < allocated_amount < amount:
--                     partially applied across invoice(s).
--   5. matched     — status = completed AND allocated_amount >= amount: fully
--                     applied/settled. (This is also the practical stand-in
--                     for the mockup's "compensated" — a real cleared-funds /
--                     disbursable-to-owner distinction needs F2b's cleared-
--                     funds ledger, which this read-only increment does not
--                     build.)
--   6. else        — passes the raw payment status through unchanged
--                     (failed/cancelled/refunded/disputed/expired), so the UI
--                     never silently loses a terminal/error state.

-- name: ListCollectionsPayments :many
WITH base AS (
    SELECT
        p.id,
        COALESCE(rcpt.receipt_date, p.completed_at, p.processed_at, p.initiated_at, p.created_at)::timestamptz AS payment_date,
        COALESCE(
            NULLIF(TRIM(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')), ''),
            NULLIF(r.company_name, ''),
            NULLIF(p.payer_email, ''),
            ''
        )::text AS payer_name,
        COALESCE(CASE WHEN COALESCE(r.renter_type, 'individual') IN ('individual', 'individual_enterprise')
                       AND TRIM(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')) <> ''
                      THEN NULLIF(r.salutation, '') END, '')::text AS payer_salutation,
        COALESCE(prop.title, prop.property_code, '')::text AS property_title,
        COALESCE(u.unit_number, '')::text AS unit_number,
        COALESCE(p.payment_method, '')::text AS channel,
        COALESCE(p.external_reference, '')::text AS reference,
        COALESCE((p.amount_json->>'amount')::bigint, 0) AS amount,
        COALESCE(p.amount_json->>'currency', p.currency, 'XOF')::text AS currency,
        COALESCE(alloc.allocated_amount, 0)::bigint AS allocated_amount,
        p.status::text AS status,
        (CASE
            WHEN p.metadata->>'needs_reconciliation' = 'true' THEN 'flagged'
            WHEN p.status IN ('pending', 'processing', 'on_hold') THEN 'in_transit'
            WHEN p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) <= 0 THEN 'received'
            WHEN p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) < COALESCE((p.amount_json->>'amount')::bigint, 0) THEN 'allocated'
            WHEN p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) >= COALESCE((p.amount_json->>'amount')::bigint, 0) THEN 'matched'
            ELSE p.status
        END)::text AS clearance_state
    FROM financial.payments p
    LEFT JOIN rental.renters r ON r.id = p.payer_id AND r.tenant_id = p.tenant_id
    LEFT JOIN financial.invoices inv ON inv.id = p.invoice_id
    LEFT JOIN rental.leases l ON l.id = COALESCE(inv.lease_id, inv.contract_id) AND l.tenant_id = p.tenant_id
    LEFT JOIN property.properties prop ON prop.id = l.property_id
    LEFT JOIN property.units u ON u.id = l.unit_id
    LEFT JOIN LATERAL (
        SELECT SUM((pa.amount->>'amount')::bigint) AS allocated_amount
        FROM financial.payment_allocations pa
        WHERE pa.payment_id = p.id
    ) alloc ON true
    LEFT JOIN LATERAL (
        -- receipt_date: the renter_payment ledger leg's occurred_at — the REAL
        -- receipt date (what the statements/avis show), not the import-flattened
        -- payment timestamps. payment -> payment_allocations -> ledger_entries
        -- (source_type='payment_allocation', category='renter_payment'); MIN
        -- across a payment's allocations (one receipt event, one date). NULL for
        -- unlinked/pending payments with no posted leg -> payment_date falls
        -- back to the lifecycle timestamps.
        SELECT MIN(le.occurred_at) AS receipt_date
        FROM financial.payment_allocations pa_r
        JOIN financial.ledger_entries le
          ON le.source_type = 'payment_allocation'
         AND le.source_id = pa_r.id
         AND le.category = 'renter_payment'
         AND le.tenant_id = p.tenant_id
        WHERE pa_r.payment_id = p.id
    ) rcpt ON true
    WHERE p.tenant_id = sqlc.arg('tenant_id')
)
SELECT
    id, payment_date, payer_name, payer_salutation, property_title, unit_number, channel,
    reference, amount::bigint AS amount, currency, allocated_amount,
    GREATEST(amount - allocated_amount, 0)::bigint AS unallocated_amount,
    status, clearance_state
FROM base
WHERE (sqlc.narg('date_from')::timestamptz IS NULL OR payment_date >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR payment_date <= sqlc.narg('date_to'))
  AND (sqlc.narg('channel')::text IS NULL OR channel = sqlc.narg('channel'))
  AND (
        sqlc.narg('search')::text IS NULL
        OR app.search_key(payer_name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
      )
  AND (
        sqlc.narg('tab')::text IS NULL
        OR (sqlc.narg('tab') = 'reconciliation' AND clearance_state = 'flagged')
        OR (sqlc.narg('tab') = 'exceptions' AND (clearance_state = 'flagged' OR status IN ('failed', 'disputed')))
        OR (sqlc.narg('tab') = 'partial' AND clearance_state = 'allocated')
        OR (sqlc.narg('tab') = 'follow_up' AND clearance_state IN ('flagged', 'in_transit') AND payment_date < now() - interval '3 days')
        -- import_history is stubbed: financial.payments carries no persisted
        -- signal distinguishing a migration-imported row (AlreadyCleared is a
        -- service-call-time flag, never written to the row) from a normal
        -- front-desk manual receipt. Returns zero rows rather than guessing.
        -- See the report-back note for the FE contract this implies.
        OR (sqlc.narg('tab') = 'import_history' AND false)
      )
ORDER BY payment_date DESC
LIMIT sqlc.arg('lim') OFFSET sqlc.arg('off');

-- name: CountCollectionsPayments :one
-- Mirrors ListCollectionsPayments's filters exactly (same CTE), no pagination.
WITH base AS (
    SELECT
        p.id,
        COALESCE(rcpt.receipt_date, p.completed_at, p.processed_at, p.initiated_at, p.created_at)::timestamptz AS payment_date,
        COALESCE(
            NULLIF(TRIM(COALESCE(r.first_name, '') || ' ' || COALESCE(r.last_name, '')), ''),
            NULLIF(r.company_name, ''),
            NULLIF(p.payer_email, ''),
            ''
        )::text AS payer_name,
        COALESCE(p.payment_method, '')::text AS channel,
        COALESCE(p.external_reference, '')::text AS reference,
        COALESCE((p.amount_json->>'amount')::bigint, 0) AS amount,
        COALESCE(alloc.allocated_amount, 0)::bigint AS allocated_amount,
        p.status::text AS status,
        (CASE
            WHEN p.metadata->>'needs_reconciliation' = 'true' THEN 'flagged'
            WHEN p.status IN ('pending', 'processing', 'on_hold') THEN 'in_transit'
            WHEN p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) <= 0 THEN 'received'
            WHEN p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) < COALESCE((p.amount_json->>'amount')::bigint, 0) THEN 'allocated'
            WHEN p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) >= COALESCE((p.amount_json->>'amount')::bigint, 0) THEN 'matched'
            ELSE p.status
        END)::text AS clearance_state
    FROM financial.payments p
    LEFT JOIN rental.renters r ON r.id = p.payer_id AND r.tenant_id = p.tenant_id
    LEFT JOIN LATERAL (
        SELECT SUM((pa.amount->>'amount')::bigint) AS allocated_amount
        FROM financial.payment_allocations pa
        WHERE pa.payment_id = p.id
    ) alloc ON true
    LEFT JOIN LATERAL (
        -- receipt_date: the renter_payment ledger leg's occurred_at — the REAL
        -- receipt date (what the statements/avis show), not the import-flattened
        -- payment timestamps. payment -> payment_allocations -> ledger_entries
        -- (source_type='payment_allocation', category='renter_payment'); MIN
        -- across a payment's allocations (one receipt event, one date). NULL for
        -- unlinked/pending payments with no posted leg -> payment_date falls
        -- back to the lifecycle timestamps.
        SELECT MIN(le.occurred_at) AS receipt_date
        FROM financial.payment_allocations pa_r
        JOIN financial.ledger_entries le
          ON le.source_type = 'payment_allocation'
         AND le.source_id = pa_r.id
         AND le.category = 'renter_payment'
         AND le.tenant_id = p.tenant_id
        WHERE pa_r.payment_id = p.id
    ) rcpt ON true
    WHERE p.tenant_id = sqlc.arg('tenant_id')
)
SELECT COUNT(*) AS count
FROM base
WHERE (sqlc.narg('date_from')::timestamptz IS NULL OR payment_date >= sqlc.narg('date_from'))
  AND (sqlc.narg('date_to')::timestamptz IS NULL OR payment_date <= sqlc.narg('date_to'))
  AND (sqlc.narg('channel')::text IS NULL OR channel = sqlc.narg('channel'))
  AND (
        sqlc.narg('search')::text IS NULL
        OR app.search_key(payer_name) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
        OR app.search_key(reference) LIKE '%' || app.search_pattern(sqlc.narg('search')) || '%'
      )
  AND (
        sqlc.narg('tab')::text IS NULL
        OR (sqlc.narg('tab') = 'reconciliation' AND clearance_state = 'flagged')
        OR (sqlc.narg('tab') = 'exceptions' AND (clearance_state = 'flagged' OR status IN ('failed', 'disputed')))
        OR (sqlc.narg('tab') = 'partial' AND clearance_state = 'allocated')
        OR (sqlc.narg('tab') = 'follow_up' AND clearance_state IN ('flagged', 'in_transit') AND payment_date < now() - interval '3 days')
        OR (sqlc.narg('tab') = 'import_history' AND false)
      );

-- name: GetCollectionsKPIs :one
-- Header KPIs for the Collections workspace, one aggregation pass over
-- financial.payments (+ a per-row LATERAL allocation sum, same shape as the
-- list query above).
--
--   received_this_month — sum+count of status='completed' payments whose
--     payment_date falls in [period_from, period_to] (the caller resolves the
--     window — defaults to the current calendar month-to-date; see
--     collections_service.go).
--   in_transit           — sum+count of status IN (pending, processing,
--     on_hold), UNBOUNDED by the period: this is a current-queue snapshot,
--     not a historical total.
--   to_be_matched        — sum+count of the "flagged" derivation (explicit
--     needs_reconciliation metadata OR completed-but-unallocated),
--     UNBOUNDED: also a current-queue snapshot.
--   reconciled           — intentionally the SAME predicate as
--     received_this_month. Without a real bank-statement-matching feature
--     (reconciliation:manage, not built in this increment) "money received"
--     and "money reconciled" are indistinguishable from financial.payments
--     alone; this KPI is a placeholder label for that future distinction.
--   ready_to_pay         — APPROXIMATION ONLY (per the task's explicit scope
--     note): completed AND fully allocated (the row-level "matched" state),
--     UNBOUNDED. True disbursable/cleared-funds-per-owner accounting is F2b's
--     cleared-funds ledger — not built here.
SELECT
    COALESCE(SUM(CASE WHEN status = 'completed' AND payment_date BETWEEN sqlc.arg('period_from')::timestamptz AND sqlc.arg('period_to')::timestamptz THEN amount ELSE 0 END), 0)::bigint AS received_amount,
    COALESCE(SUM(CASE WHEN status = 'completed' AND payment_date BETWEEN sqlc.arg('period_from')::timestamptz AND sqlc.arg('period_to')::timestamptz THEN 1 ELSE 0 END), 0)::bigint AS received_count,

    COALESCE(SUM(CASE WHEN status IN ('pending', 'processing', 'on_hold') THEN amount ELSE 0 END), 0)::bigint AS in_transit_amount,
    COALESCE(SUM(CASE WHEN status IN ('pending', 'processing', 'on_hold') THEN 1 ELSE 0 END), 0)::bigint AS in_transit_count,

    COALESCE(SUM(CASE WHEN flagged THEN amount ELSE 0 END), 0)::bigint AS to_be_matched_amount,
    COALESCE(SUM(CASE WHEN flagged THEN 1 ELSE 0 END), 0)::bigint AS to_be_matched_count,

    COALESCE(SUM(CASE WHEN status = 'completed' AND payment_date BETWEEN sqlc.arg('period_from')::timestamptz AND sqlc.arg('period_to')::timestamptz THEN amount ELSE 0 END), 0)::bigint AS reconciled_amount,
    COALESCE(SUM(CASE WHEN status = 'completed' AND payment_date BETWEEN sqlc.arg('period_from')::timestamptz AND sqlc.arg('period_to')::timestamptz THEN 1 ELSE 0 END), 0)::bigint AS reconciled_count,

    COALESCE(SUM(CASE WHEN status = 'completed' AND allocated_amount >= amount THEN amount ELSE 0 END), 0)::bigint AS ready_to_pay_amount,
    COALESCE(SUM(CASE WHEN status = 'completed' AND allocated_amount >= amount THEN 1 ELSE 0 END), 0)::bigint AS ready_to_pay_count,

    COALESCE(MAX(currency), 'XOF')::text AS currency
FROM (
    SELECT
        p.status,
        COALESCE(rcpt.receipt_date, p.completed_at, p.processed_at, p.initiated_at, p.created_at)::timestamptz AS payment_date,
        COALESCE((p.amount_json->>'amount')::bigint, 0) AS amount,
        COALESCE(p.amount_json->>'currency', p.currency, 'XOF') AS currency,
        COALESCE(alloc.allocated_amount, 0)::bigint AS allocated_amount,
        (p.metadata->>'needs_reconciliation' = 'true'
            OR (p.status = 'completed' AND COALESCE(alloc.allocated_amount, 0) <= 0)
        ) AS flagged
    FROM financial.payments p
    LEFT JOIN LATERAL (
        SELECT SUM((pa.amount->>'amount')::bigint) AS allocated_amount
        FROM financial.payment_allocations pa
        WHERE pa.payment_id = p.id
    ) alloc ON true
    LEFT JOIN LATERAL (
        -- receipt_date: the renter_payment ledger leg's occurred_at — the REAL
        -- receipt date (what the statements/avis show), not the import-flattened
        -- payment timestamps. payment -> payment_allocations -> ledger_entries
        -- (source_type='payment_allocation', category='renter_payment'); MIN
        -- across a payment's allocations (one receipt event, one date). NULL for
        -- unlinked/pending payments with no posted leg -> payment_date falls
        -- back to the lifecycle timestamps.
        SELECT MIN(le.occurred_at) AS receipt_date
        FROM financial.payment_allocations pa_r
        JOIN financial.ledger_entries le
          ON le.source_type = 'payment_allocation'
         AND le.source_id = pa_r.id
         AND le.category = 'renter_payment'
         AND le.tenant_id = p.tenant_id
        WHERE pa_r.payment_id = p.id
    ) rcpt ON true
    WHERE p.tenant_id = sqlc.arg('tenant_id')
) kpi_base;
