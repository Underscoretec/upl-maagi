-- Track C — Phase 1 reads: payments. RLS on the RunInTenantTx connection scopes
-- every row to the caller's tenant, so these queries carry no tenant_id
-- predicate by design — even where the GORM path adds a redundant tenant_id
-- filter on top (FindManualPaymentByReceiptRef). SELECT * so every query shares
-- the generated FinancialPayment model (one mapper). Only single-row,
-- fixed-predicate reads are migrated here — the paginated GetByTenant/GetByPayer/
-- GetByPayee/GetByStatus/GetByDateRange (COUNT + Order + Limit/Offset) and the
-- unpaginated-but-still-list GetByProperty/GetByContract/GetByInvoice/
-- GetPendingPayments/GetFailedPayments/GetRetryablePayments/GetExpiredPayments/
-- GetCommissionPayments stay on GORM.
--
-- PaymentRepository.GetByReference was removed outright: its query was
-- `Where("reference = ?", reference)`, but financial.payments has no
-- `reference` column at all (real columns are payment_number,
-- payment_reference, reference_number, external_reference,
-- processor_reference) -- a pre-existing schema/domain drift. It could only
-- ever error, and its only callers were not wired to any HTTP/gRPC handler.
--
-- Track C — aggregates wave: GetPaymentStats/GetPaymentVolumeByPeriod below.
-- Both take FIXED (tenant_id, from, to[, period]) predicates — no dynamic
-- filters — so they qualify for the sqlc read path. GORM's GetPaymentStats sums
-- the LEGACY `amount` numeric(15,2) column (× 100 for cents), not the
-- amount_json Money column — these queries do the same, matching the GORM raw
-- SQL exactly. GORM's GetPaymentStats issues two GROUP BY payment_type queries
-- (one aliased payment_method, one payment_type) that are byte-for-byte
-- identical in predicate and grouping; GetPaymentAmountsByType below runs it
-- once and the Go mapper populates both ByMethod and ByType from the same rows
-- — a consolidation, not a behaviour change, since the two GORM queries always
-- produce identical result sets. GetPaymentVolumeByPeriod's period switch
-- (day/week/month/default) is three fixed, known GROUP BY expressions (not
-- free-form dynamic SQL), so each is its own sqlc query, selected in Go the same
-- way GORM's switch picks the groupBy string.

-- name: GetPaymentStatsTotals :one
-- Mirrors GetPaymentStats' first aggregate query (totals). amount is the
-- legacy numeric(15,2) column; `amount * 100` matches the GORM raw SQL cast to
-- cents exactly.
SELECT
    COUNT(*)::bigint AS total_count,
    COALESCE(SUM(amount * 100), 0)::bigint AS total_amount,
    COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0)::bigint AS completed_count,
    COALESCE(SUM(CASE WHEN status = 'completed' THEN amount * 100 ELSE 0 END), 0)::bigint AS completed_amount,
    COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0)::bigint AS failed_count,
    COALESCE(SUM(CASE WHEN status = 'pending' THEN 1 ELSE 0 END), 0)::bigint AS pending_count
FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: GetPaymentAmountsByType :many
-- Mirrors GetPaymentStats' by-method/by-type breakdown query (the two GORM
-- queries are identical — see the file header note above). Completed payments
-- only, grouped by payment_type.
SELECT
    payment_type,
    COALESCE(SUM(amount * 100), 0)::bigint AS amount
FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
  AND status = 'completed'
GROUP BY payment_type;

-- name: GetPaymentVolumeByDay :many
-- Mirrors GetPaymentVolumeByPeriod's period="day" (and default) branch.
SELECT
    DATE(created_at) AS period,
    COALESCE(SUM(amount * 100), 0)::bigint AS amount,
    COUNT(*)::bigint AS count
FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
  AND status = 'completed'
GROUP BY DATE(created_at)
ORDER BY DATE(created_at);

-- name: GetPaymentVolumeByWeek :many
-- Mirrors GetPaymentVolumeByPeriod's period="week" branch. DATE_TRUNC's result
-- is explicitly cast to timestamptz: sqlc otherwise infers it as an INTERVAL,
-- not a timestamp.
SELECT
    DATE_TRUNC('week', created_at)::timestamptz AS period,
    COALESCE(SUM(amount * 100), 0)::bigint AS amount,
    COUNT(*)::bigint AS count
FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
  AND status = 'completed'
GROUP BY DATE_TRUNC('week', created_at)
ORDER BY DATE_TRUNC('week', created_at);

-- name: GetPaymentVolumeByMonth :many
-- Mirrors GetPaymentVolumeByPeriod's period="month" branch. DATE_TRUNC's
-- result is explicitly cast to timestamptz: sqlc otherwise infers it as an
-- INTERVAL, not a timestamp.
SELECT
    DATE_TRUNC('month', created_at)::timestamptz AS period,
    COALESCE(SUM(amount * 100), 0)::bigint AS amount,
    COUNT(*)::bigint AS count
FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
  AND status = 'completed'
GROUP BY DATE_TRUNC('month', created_at)
ORDER BY DATE_TRUNC('month', created_at);

-- name: GetPaymentByID :one
-- Mirrors PaymentRepository.GetByID (id lookup; RLS scopes tenant via the
-- ambient RunInTenantTx context, matching GORM's database.GetDB(ctx, r.db)).
SELECT * FROM financial.payments
WHERE id = $1;

-- name: GetPaymentByExternalReference :one
-- Mirrors GetByExternalReference: RLS scopes tenant, no explicit tenant_id
-- predicate, matching the GORM path exactly. ORDER BY id ASC LIMIT 1 matches
-- GORM's First(), which orders by primary key when no explicit Order() is set.
SELECT * FROM financial.payments
WHERE external_reference = sqlc.arg(external_reference)::text
ORDER BY id ASC
LIMIT 1;

-- name: FindManualPaymentByReceiptRef :one
-- Mirrors FindManualPaymentByReceiptRef: tenant + provider='manual' scoped probe
-- on the receipt reference, matching the uq_payments_manual_receipt partial
-- unique index (tenant_id, external_reference WHERE provider='manual'). ORDER BY
-- id ASC LIMIT 1 matches GORM's First().
SELECT * FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND external_reference = sqlc.arg(external_reference)::text
  AND provider = 'manual'
ORDER BY id ASC
LIMIT 1;

-- Final deferred-reads phase: the remaining paginated/list reads on
-- PaymentRepository. All carry a fixed WHERE + ORDER BY, matching the GORM
-- path's predicate and Order() call exactly, including its explicit
-- tenant_id = ? filter alongside the RLS-scoped connection (redundant, kept
-- for parity, same posture as FindManualPaymentByReceiptRef above).
--
-- GetRetryablePayments is NOT migrated (and not present below): its GORM
-- predicate is `retry_count < max_retries`, but financial.payments has no
-- max_retries column at all -- a pre-existing schema/domain drift (same class
-- as the already-removed GetByReference). It has no application-service
-- caller either. See payment_sqlc_reader.go's file header for the full note.

-- name: ListPaymentsByTenant :many
-- Mirrors GetByTenant's list half.
SELECT * FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPaymentsByTenant :one
-- Mirrors GetByTenant's count half.
SELECT COUNT(*) FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id);

-- name: ListPaymentsByPayer :many
-- Mirrors GetByPayer's list half.
SELECT * FROM financial.payments
WHERE payer_id = sqlc.arg(payer_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPaymentsByPayer :one
-- Mirrors GetByPayer's count half.
SELECT COUNT(*) FROM financial.payments
WHERE payer_id = sqlc.arg(payer_id) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListPaymentsByPayee :many
-- Mirrors GetByPayee's list half.
SELECT * FROM financial.payments
WHERE payee_id = sqlc.arg(payee_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPaymentsByPayee :one
-- Mirrors GetByPayee's count half.
SELECT COUNT(*) FROM financial.payments
WHERE payee_id = sqlc.arg(payee_id) AND tenant_id = sqlc.arg(tenant_id);

-- name: ListPaymentsByStatus :many
-- Mirrors GetByStatus's list half. status is compared as text, matching the
-- nullable varchar(50) column (same cast idiom as GetPaymentByExternalReference).
SELECT * FROM financial.payments
WHERE status = sqlc.arg(status)::text AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPaymentsByStatus :one
-- Mirrors GetByStatus's count half.
SELECT COUNT(*) FROM financial.payments
WHERE status = sqlc.arg(status)::text AND tenant_id = sqlc.arg(tenant_id);

-- name: ListPaymentsByDateRange :many
-- Mirrors GetByDateRange's list half.
SELECT * FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
ORDER BY created_at DESC
LIMIT sqlc.arg(lim) OFFSET sqlc.arg(off);

-- name: CountPaymentsByDateRange :one
-- Mirrors GetByDateRange's count half.
SELECT COUNT(*) FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz;

-- name: ListPaymentsByProperty :many
-- Mirrors GetByProperty (unpaginated list; no COUNT companion, matching the
-- domain interface's single-slice return).
SELECT * FROM financial.payments
WHERE property_id = sqlc.arg(property_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC;

-- name: ListPaymentsByContract :many
-- Mirrors GetByContract (unpaginated list).
SELECT * FROM financial.payments
WHERE contract_id = sqlc.arg(contract_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC;

-- name: ListPaymentsByInvoiceID :many
-- Mirrors GetByInvoice (unpaginated list). Named ListPaymentsByInvoiceID (not
-- ListPaymentsByInvoice) to avoid a generated-name clash risk with sqlc's own
-- naming of the invoice_id filter.
SELECT * FROM financial.payments
WHERE invoice_id = sqlc.arg(invoice_id) AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC;

-- name: ListPendingPayments :many
-- Mirrors GetPendingPayments: fixed status='pending', oldest first, Limit()
-- only (no Offset in the GORM signature).
SELECT * FROM financial.payments
WHERE status = 'pending' AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at ASC
LIMIT sqlc.arg(lim);

-- name: ListFailedPayments :many
-- Mirrors GetFailedPayments: fixed status='failed', newest first, Limit() only.
SELECT * FROM financial.payments
WHERE status = 'failed' AND tenant_id = sqlc.arg(tenant_id)
ORDER BY created_at DESC
LIMIT sqlc.arg(lim);

-- name: ListExpiredPayments :many
-- Mirrors GetExpiredPayments: fixed status='pending', expires_at < now. The
-- GORM path issues no ORDER BY at all (plain Find()); this query matches that
-- exactly (no ORDER BY added here either).
SELECT * FROM financial.payments
WHERE status = 'pending' AND tenant_id = sqlc.arg(tenant_id)
  AND expires_at < sqlc.arg(now)::timestamptz;

-- name: ListCommissionPayments :many
-- Mirrors GetCommissionPayments: fixed payment_type='commission', tenant +
-- date-range scoped, newest first.
SELECT * FROM financial.payments
WHERE tenant_id = sqlc.arg(tenant_id)
  AND payment_type = 'commission'
  AND created_at BETWEEN sqlc.arg(from_date)::timestamptz AND sqlc.arg(to_date)::timestamptz
ORDER BY created_at DESC;

-- name: ListRetryablePayments :many
-- Mirrors GetRetryablePayments: failed payments for the tenant that still have
-- retries left, oldest first. The GORM predicate was `retry_count < max_retries`,
-- but financial.payments has NO max_retries column (a pre-existing schema/domain
-- drift that made the GORM path error at runtime); this uses the schema default
-- max of 3 (see the max_retries DEFAULT 3 on the sibling tables). Dead method —
-- no application caller — kept only for interface completeness.
SELECT * FROM financial.payments
WHERE status = 'failed' AND tenant_id = sqlc.arg(tenant_id)
  AND retry_count < 3
ORDER BY created_at ASC;

-- name: CreatePayment :exec
-- Replicates PaymentRepository.Create's GORM INSERT column set exactly (the
-- gorm-tagged fields on domain.Payment; see paymentRowToDomain for the read
-- inverse). Columns with no domain field (reference_number,
-- processor_reference, processing_fee, notes, receipt_url, the legacy `amount`
-- numeric) are omitted — left to their DB defaults/NULL, exactly as GORM's
-- Create leaves them. PaymentReference persists to payment_number. payment_date
-- is the completion date (a backdated imported payment carries its receipt date),
-- else today as before; left to its now() default it showed the import run date.
INSERT INTO financial.payments (
    id, tenant_id, created_at, updated_at, created_by, updated_by, payment_date,
    payment_number, external_reference,
    amount_json, currency, description,
    payer_id, payee_id, payer_email, payer_phone,
    payment_method, provider, provider_details,
    status, status_history,
    initiated_at, processed_at, completed_at, expires_at,
    property_id, contract_id, invoice_id,
    payment_type, category, tags, metadata, payment_method_details,
    ip_address, user_agent, device_fingerprint, compliance_checks,
    error_code, error_message, failure_reason, retry_count, next_retry_at,
    collection_account_id
) VALUES (
    $1, $2, $3, $4, $5, $6, COALESCE($23, now())::date,
    $7, $8,
    $9, $10, $11,
    $12, $13, $14, $15,
    $16, $17, $18,
    $19, $20,
    $21, $22, $23, $24,
    $25, $26, $27,
    $28, $29, $30, $31, $32,
    $33, $34, $35, $36,
    $37, $38, $39, $40, $41,
    $42
);

-- name: UpdatePayment :execrows
-- Mirrors PaymentRepository.Update (GORM Save): rewrites every mutable mapped
-- column WHERE id. id/tenant_id/created_at/created_by are immutable audit and
-- deliberately not touched. RLS scopes the row to the ambient tenant.
UPDATE financial.payments SET
    payment_number = sqlc.arg(payment_number),
    external_reference = sqlc.arg(external_reference),
    amount_json = sqlc.arg(amount_json),
    currency = sqlc.arg(currency),
    description = sqlc.arg(description),
    payer_id = sqlc.arg(payer_id),
    payee_id = sqlc.arg(payee_id),
    payer_email = sqlc.arg(payer_email),
    payer_phone = sqlc.arg(payer_phone),
    payment_method = sqlc.arg(payment_method),
    provider = sqlc.arg(provider),
    provider_details = sqlc.arg(provider_details),
    status = sqlc.arg(status),
    status_history = sqlc.arg(status_history),
    initiated_at = sqlc.arg(initiated_at),
    processed_at = sqlc.arg(processed_at),
    completed_at = sqlc.arg(completed_at),
    expires_at = sqlc.arg(expires_at),
    property_id = sqlc.arg(property_id),
    contract_id = sqlc.arg(contract_id),
    invoice_id = sqlc.arg(invoice_id),
    payment_type = sqlc.arg(payment_type),
    category = sqlc.arg(category),
    tags = sqlc.arg(tags),
    metadata = sqlc.arg(metadata),
    payment_method_details = sqlc.arg(payment_method_details),
    ip_address = sqlc.arg(ip_address),
    user_agent = sqlc.arg(user_agent),
    device_fingerprint = sqlc.arg(device_fingerprint),
    compliance_checks = sqlc.arg(compliance_checks),
    error_code = sqlc.arg(error_code),
    error_message = sqlc.arg(error_message),
    failure_reason = sqlc.arg(failure_reason),
    retry_count = sqlc.arg(retry_count),
    next_retry_at = sqlc.arg(next_retry_at),
    updated_at = sqlc.arg(updated_at),
    updated_by = sqlc.arg(updated_by)
WHERE id = sqlc.arg(id);

-- name: DeletePayment :execrows
-- Mirrors PaymentRepository.Delete (hard delete by id; RLS scopes tenant).
DELETE FROM financial.payments WHERE id = sqlc.arg(id);

-- name: BulkUpdatePaymentStatus :execrows
-- Mirrors BulkUpdateStatus: set status (+ updated_at), and overwrite
-- failure_reason only when a non-empty reason is supplied. No live caller.
UPDATE financial.payments SET
    status = sqlc.arg(status),
    updated_at = now(),
    failure_reason = CASE WHEN sqlc.arg(reason)::text <> '' THEN sqlc.arg(reason)::text ELSE failure_reason END
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: BulkCancelPayments :execrows
-- Mirrors BulkCancel: cancel pending/processing payments, stamping
-- failure_reason + updated_at. The GORM path also set a cancelled_at column that
-- does NOT exist on financial.payments (pre-existing drift) — dropped here. No
-- live caller.
UPDATE financial.payments SET
    status = 'cancelled',
    failure_reason = sqlc.arg(reason),
    updated_at = now()
WHERE id = ANY(sqlc.arg(ids)::uuid[])
  AND status IN ('pending', 'processing');

-- name: DeleteOldPayments :execrows
-- Mirrors DeleteOldPayments: delete completed/failed/cancelled payments older
-- than the cutoff, capped at a limit. No live caller.
DELETE FROM financial.payments
WHERE id IN (
    SELECT id FROM financial.payments
    WHERE created_at < sqlc.arg(older_than)::timestamptz
      AND status IN ('completed', 'failed', 'cancelled')
    LIMIT sqlc.arg(row_limit)
);

-- name: ListPendingPaymentsByInvoice :many
-- Pending (awaiting-clearance) payments staged against an invoice. Surfaces the
-- "À l'encaissement" state on invoice-mode payment rows (and lets the operator
-- clear them). RLS scopes the tenant; invoice_id + status='pending' predicate.
SELECT * FROM financial.payments
WHERE invoice_id = sqlc.arg(invoice_id) AND status = 'pending'
ORDER BY created_at DESC;

-- name: ListLeaseAdvancePayments :many
-- Payments recorded on a lease without an invoice (advances): staged
-- awaiting clearance or completed. The lease payments tab lists them beside
-- the invoice rows. RLS scopes the tenant.
SELECT * FROM financial.payments
WHERE contract_id = sqlc.arg(lease_id)
  AND invoice_id IS NULL
  AND status IN ('pending', 'completed')
ORDER BY created_at DESC;

-- name: ListPaymentsByIDs :many
-- The payments behind a set of allocations, read in one round trip (the lease
-- payments tab shows who recorded each invoice's latest payment). RLS scopes
-- the tenant.
SELECT * FROM financial.payments
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: ListPaymentsByCollectionAccount :many
-- What one agency collection account received over a period, newest first,
-- with the settled invoice's number and payer name for matching statement
-- lines. Cancelled and failed payments are left out.
SELECT p.id, p.payment_number, p.payment_date, p.amount_json, p.currency,
       p.payment_method, p.status, p.external_reference, p.invoice_id,
       i.invoice_number, i.client_name,
       COALESCE(CASE WHEN COALESCE(rr.renter_type, 'individual') IN ('individual', 'individual_enterprise')
                     THEN NULLIF(rr.salutation, '') END, '')::text AS payer_salutation
FROM financial.payments p
LEFT JOIN financial.invoices i ON i.id = p.invoice_id
LEFT JOIN rental.renters rr ON rr.id = i.client_id AND rr.tenant_id = i.tenant_id
WHERE p.tenant_id = sqlc.arg(tenant_id)
  AND p.collection_account_id = sqlc.arg(collection_account_id)
  AND p.payment_date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
  AND p.status NOT IN ('cancelled', 'failed')
ORDER BY p.payment_date DESC, p.created_at DESC
LIMIT 1000;

