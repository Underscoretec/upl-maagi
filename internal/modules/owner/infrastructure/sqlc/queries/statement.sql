-- owner.owner_statements — statement CRUD (sqlc). RLS-forced; bound via
-- database.RunInTenantTx / InTenantTx. Money columns (jsonb) → domain.Money;
-- status_history/metadata jsonb → json.RawMessage (column overrides). Only the
-- DTO-mapped 43 columns are read/written — the ~20 lifecycle columns
-- (opened_for_review_*, finalized_*, snapshot_line_items, supersedes_*, …) are
-- owned by the dedicated statement lifecycle writers and left to their DB defaults
-- here, matching the prior GORM path. Dynamic GetStatementsByOwner stays hand-pgx.

-- name: GetStatementByID :one
SELECT id, statement_number, statement_type, owner_id, owner_name,
       COALESCE(owner_email,'') AS owner_email,
       period_start_date, period_end_date, period_month, period_year,
       COALESCE(period_quarter,0) AS period_quarter,
       status, COALESCE(status_history,'[]'::jsonb) AS status_history,
       issued_date, due_date, sent_date, paid_date,
       payment_id, COALESCE(payment_method,'') AS payment_method,
       COALESCE(payment_reference,'') AS payment_reference,
       COALESCE(document_path,'') AS document_path, COALESCE(document_hash,'') AS document_hash,
       tax_management, COALESCE(tax_rate,0) AS tax_rate,
       COALESCE(notifications_sent,0) AS notifications_sent, last_notification_at,
       COALESCE(notes,'') AS notes, COALESCE(metadata,'{}'::jsonb) AS metadata,
       tenant_id, COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       created_by, updated_by, COALESCE(version,1) AS version,
       COALESCE(gross_rental_income,'{"amount":0,"currency":"XOF"}'::jsonb) AS gross_rental_income,
       COALESCE(total_expenses,'{"amount":0,"currency":"XOF"}'::jsonb) AS total_expenses,
       COALESCE(agency_commission,'{"amount":0,"currency":"XOF"}'::jsonb) AS agency_commission,
       COALESCE(net_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS net_amount,
       COALESCE(tax_withheld,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_withheld,
       COALESCE(amount_due,'{"amount":0,"currency":"XOF"}'::jsonb) AS amount_due,
       COALESCE(tax_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_amount
FROM owner.owner_statements
WHERE id = $1 AND tenant_id = $2 AND deleted_at IS NULL;

-- name: GetStatementsByPeriod :many
SELECT id, statement_number, statement_type, owner_id, owner_name,
       COALESCE(owner_email,'') AS owner_email,
       period_start_date, period_end_date, period_month, period_year,
       COALESCE(period_quarter,0) AS period_quarter,
       status, COALESCE(status_history,'[]'::jsonb) AS status_history,
       issued_date, due_date, sent_date, paid_date,
       payment_id, COALESCE(payment_method,'') AS payment_method,
       COALESCE(payment_reference,'') AS payment_reference,
       COALESCE(document_path,'') AS document_path, COALESCE(document_hash,'') AS document_hash,
       tax_management, COALESCE(tax_rate,0) AS tax_rate,
       COALESCE(notifications_sent,0) AS notifications_sent, last_notification_at,
       COALESCE(notes,'') AS notes, COALESCE(metadata,'{}'::jsonb) AS metadata,
       tenant_id, COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       created_by, updated_by, COALESCE(version,1) AS version,
       COALESCE(gross_rental_income,'{"amount":0,"currency":"XOF"}'::jsonb) AS gross_rental_income,
       COALESCE(total_expenses,'{"amount":0,"currency":"XOF"}'::jsonb) AS total_expenses,
       COALESCE(agency_commission,'{"amount":0,"currency":"XOF"}'::jsonb) AS agency_commission,
       COALESCE(net_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS net_amount,
       COALESCE(tax_withheld,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_withheld,
       COALESCE(amount_due,'{"amount":0,"currency":"XOF"}'::jsonb) AS amount_due,
       COALESCE(tax_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_amount
FROM owner.owner_statements
WHERE tenant_id = $1 AND period_month = $2 AND period_year = $3 AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: GetPendingStatements :many
SELECT id, statement_number, statement_type, owner_id, owner_name,
       COALESCE(owner_email,'') AS owner_email,
       period_start_date, period_end_date, period_month, period_year,
       COALESCE(period_quarter,0) AS period_quarter,
       status, COALESCE(status_history,'[]'::jsonb) AS status_history,
       issued_date, due_date, sent_date, paid_date,
       payment_id, COALESCE(payment_method,'') AS payment_method,
       COALESCE(payment_reference,'') AS payment_reference,
       COALESCE(document_path,'') AS document_path, COALESCE(document_hash,'') AS document_hash,
       tax_management, COALESCE(tax_rate,0) AS tax_rate,
       COALESCE(notifications_sent,0) AS notifications_sent, last_notification_at,
       COALESCE(notes,'') AS notes, COALESCE(metadata,'{}'::jsonb) AS metadata,
       tenant_id, COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       created_by, updated_by, COALESCE(version,1) AS version,
       COALESCE(gross_rental_income,'{"amount":0,"currency":"XOF"}'::jsonb) AS gross_rental_income,
       COALESCE(total_expenses,'{"amount":0,"currency":"XOF"}'::jsonb) AS total_expenses,
       COALESCE(agency_commission,'{"amount":0,"currency":"XOF"}'::jsonb) AS agency_commission,
       COALESCE(net_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS net_amount,
       COALESCE(tax_withheld,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_withheld,
       COALESCE(amount_due,'{"amount":0,"currency":"XOF"}'::jsonb) AS amount_due,
       COALESCE(tax_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_amount
FROM owner.owner_statements
WHERE tenant_id = $1 AND status IN ('issued','finalized','sent','viewed') AND deleted_at IS NULL
ORDER BY issued_date ASC;

-- name: CountStatementForOwner :one
SELECT COUNT(*) FROM owner.owner_statements
WHERE id = $1 AND tenant_id = $2 AND owner_id = $3 AND deleted_at IS NULL;

-- name: SoftDeleteStatement :execrows
UPDATE owner.owner_statements
SET deleted_at = now(), document_path = '', document_hash = ''
WHERE id = $1 AND tenant_id = $2 AND owner_id = $3 AND deleted_at IS NULL;

-- name: CreateStatement :exec
INSERT INTO owner.owner_statements (
    id, statement_number, statement_type, owner_id, owner_name, owner_email,
    period_start_date, period_end_date, period_month, period_year, period_quarter,
    status, status_history, issued_date, due_date, sent_date, paid_date,
    payment_id, payment_method, payment_reference, document_path, document_hash,
    tax_management, tax_rate, notifications_sent, last_notification_at, notes, metadata,
    tenant_id, created_at, updated_at, created_by, updated_by, version,
    gross_rental_income, total_expenses, agency_commission, net_amount, tax_withheld,
    amount_due, tax_amount, deleted_at
) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,
    $23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38,$39,$40,$41,$42);

-- name: UpdateStatement :execrows
UPDATE owner.owner_statements SET
    statement_number=$1, statement_type=$2, owner_id=$3, owner_name=$4, owner_email=$5,
    period_start_date=$6, period_end_date=$7, period_month=$8, period_year=$9, period_quarter=$10,
    status=$11, status_history=$12, issued_date=$13, due_date=$14, sent_date=$15, paid_date=$16,
    payment_id=$17, payment_method=$18, payment_reference=$19, document_path=$20, document_hash=$21,
    tax_management=$22, tax_rate=$23, notifications_sent=$24, last_notification_at=$25, notes=$26,
    metadata=$27, updated_at=$28, updated_by=$29, version=$30,
    gross_rental_income=$31, total_expenses=$32, agency_commission=$33, net_amount=$34,
    tax_withheld=$35, amount_due=$36, tax_amount=$37
WHERE id=$38 AND tenant_id=$39;

-- name: UpdateStatementDocumentPath :execrows
UPDATE owner.owner_statements SET document_path=$2, updated_at=now() WHERE id=$1;

-- name: CountStatementsByOwner :one
-- Optional filters via sqlc.narg (NULL ⇒ predicate passes). exclude_statuses is a
-- required text[] (pass '{}' for none — `<> ALL('{}')` matches every row). Amount
-- bounds compare the jsonb minor-unit value; callers pass minor units.
SELECT COUNT(*)
FROM owner.owner_statements
WHERE tenant_id = @tenant_id AND owner_id = @owner_id AND deleted_at IS NULL
  AND (sqlc.narg('statement_type')::text IS NULL OR statement_type = sqlc.narg('statement_type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (status <> ALL(@exclude_statuses::text[]))
  AND (sqlc.narg('period_end')::timestamptz IS NULL OR period_start_date <= sqlc.narg('period_end'))
  AND (sqlc.narg('period_start')::timestamptz IS NULL OR period_end_date >= sqlc.narg('period_start'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint <= sqlc.narg('max_amount'));

-- name: ListStatementsByOwner :many
-- Same optional filters as CountStatementsByOwner. ORDER BY is a whitelisted CASE
-- (sqlc/Postgres can't bind a sort column) with an @sort_desc direction flag; an
-- unrecognised @sort_by falls through to created_at DESC.
SELECT id, statement_number, statement_type, owner_id, owner_name,
       COALESCE(owner_email,'') AS owner_email,
       period_start_date, period_end_date, period_month, period_year,
       COALESCE(period_quarter,0) AS period_quarter,
       status, COALESCE(status_history,'[]'::jsonb) AS status_history,
       issued_date, due_date, sent_date, paid_date,
       payment_id, COALESCE(payment_method,'') AS payment_method,
       COALESCE(payment_reference,'') AS payment_reference,
       COALESCE(document_path,'') AS document_path, COALESCE(document_hash,'') AS document_hash,
       tax_management, COALESCE(tax_rate,0) AS tax_rate,
       COALESCE(notifications_sent,0) AS notifications_sent, last_notification_at,
       COALESCE(notes,'') AS notes, COALESCE(metadata,'{}'::jsonb) AS metadata,
       tenant_id, COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       created_by, updated_by, COALESCE(version,1) AS version,
       COALESCE(gross_rental_income,'{"amount":0,"currency":"XOF"}'::jsonb) AS gross_rental_income,
       COALESCE(total_expenses,'{"amount":0,"currency":"XOF"}'::jsonb) AS total_expenses,
       COALESCE(agency_commission,'{"amount":0,"currency":"XOF"}'::jsonb) AS agency_commission,
       COALESCE(net_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS net_amount,
       COALESCE(tax_withheld,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_withheld,
       COALESCE(amount_due,'{"amount":0,"currency":"XOF"}'::jsonb) AS amount_due,
       COALESCE(tax_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_amount
FROM owner.owner_statements
WHERE tenant_id = @tenant_id AND owner_id = @owner_id AND deleted_at IS NULL
  AND (sqlc.narg('statement_type')::text IS NULL OR statement_type = sqlc.narg('statement_type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (status <> ALL(@exclude_statuses::text[]))
  AND (sqlc.narg('period_end')::timestamptz IS NULL OR period_start_date <= sqlc.narg('period_end'))
  AND (sqlc.narg('period_start')::timestamptz IS NULL OR period_end_date >= sqlc.narg('period_start'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint <= sqlc.narg('max_amount'))
ORDER BY
  CASE WHEN @sort_by::text = 'issued_date'       AND @sort_desc::bool     THEN issued_date END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'issued_date'       AND NOT @sort_desc::bool THEN issued_date END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'due_date'          AND @sort_desc::bool     THEN due_date END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'due_date'          AND NOT @sort_desc::bool THEN due_date END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'period_start_date' AND @sort_desc::bool     THEN period_start_date END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'period_start_date' AND NOT @sort_desc::bool THEN period_start_date END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'updated_at'        AND @sort_desc::bool     THEN updated_at END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'updated_at'        AND NOT @sort_desc::bool THEN updated_at END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'created_at'        AND NOT @sort_desc::bool THEN created_at END ASC  NULLS LAST,
  created_at DESC
LIMIT @lim OFFSET @off;

-- name: CountStatementsByTenant :one
-- Tenant-wide sibling of CountStatementsByOwner (no owner_id predicate) — backs
-- the shared read-only statements.Source seam (statements.PartyOwner, tenant-wide
-- listing with no party_id filter). Same optional filters.
SELECT COUNT(*)
FROM owner.owner_statements
WHERE tenant_id = @tenant_id AND deleted_at IS NULL
  AND (sqlc.narg('statement_type')::text IS NULL OR statement_type = sqlc.narg('statement_type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (status <> ALL(@exclude_statuses::text[]))
  AND (sqlc.narg('period_end')::timestamptz IS NULL OR period_start_date <= sqlc.narg('period_end'))
  AND (sqlc.narg('period_start')::timestamptz IS NULL OR period_end_date >= sqlc.narg('period_start'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint <= sqlc.narg('max_amount'));

-- name: ListStatementsByTenant :many
-- Tenant-wide sibling of ListStatementsByOwner (no owner_id predicate) — backs
-- the shared read-only statements.Source seam. Same optional filters/sort as
-- ListStatementsByOwner.
SELECT id, statement_number, statement_type, owner_id, owner_name,
       COALESCE(owner_email,'') AS owner_email,
       period_start_date, period_end_date, period_month, period_year,
       COALESCE(period_quarter,0) AS period_quarter,
       status, COALESCE(status_history,'[]'::jsonb) AS status_history,
       issued_date, due_date, sent_date, paid_date,
       payment_id, COALESCE(payment_method,'') AS payment_method,
       COALESCE(payment_reference,'') AS payment_reference,
       COALESCE(document_path,'') AS document_path, COALESCE(document_hash,'') AS document_hash,
       tax_management, COALESCE(tax_rate,0) AS tax_rate,
       COALESCE(notifications_sent,0) AS notifications_sent, last_notification_at,
       COALESCE(notes,'') AS notes, COALESCE(metadata,'{}'::jsonb) AS metadata,
       tenant_id, COALESCE(created_at,now()) AS created_at, COALESCE(updated_at,now()) AS updated_at,
       created_by, updated_by, COALESCE(version,1) AS version,
       COALESCE(gross_rental_income,'{"amount":0,"currency":"XOF"}'::jsonb) AS gross_rental_income,
       COALESCE(total_expenses,'{"amount":0,"currency":"XOF"}'::jsonb) AS total_expenses,
       COALESCE(agency_commission,'{"amount":0,"currency":"XOF"}'::jsonb) AS agency_commission,
       COALESCE(net_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS net_amount,
       COALESCE(tax_withheld,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_withheld,
       COALESCE(amount_due,'{"amount":0,"currency":"XOF"}'::jsonb) AS amount_due,
       COALESCE(tax_amount,'{"amount":0,"currency":"XOF"}'::jsonb) AS tax_amount
FROM owner.owner_statements
WHERE tenant_id = @tenant_id AND deleted_at IS NULL
  AND (sqlc.narg('statement_type')::text IS NULL OR statement_type = sqlc.narg('statement_type'))
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status'))
  AND (status <> ALL(@exclude_statuses::text[]))
  AND (sqlc.narg('period_end')::timestamptz IS NULL OR period_start_date <= sqlc.narg('period_end'))
  AND (sqlc.narg('period_start')::timestamptz IS NULL OR period_end_date >= sqlc.narg('period_start'))
  AND (sqlc.narg('min_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint >= sqlc.narg('min_amount'))
  AND (sqlc.narg('max_amount')::bigint IS NULL OR (amount_due->>'amount')::bigint <= sqlc.narg('max_amount'))
ORDER BY
  CASE WHEN @sort_by::text = 'issued_date'       AND @sort_desc::bool     THEN issued_date END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'issued_date'       AND NOT @sort_desc::bool THEN issued_date END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'due_date'          AND @sort_desc::bool     THEN due_date END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'due_date'          AND NOT @sort_desc::bool THEN due_date END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'period_start_date' AND @sort_desc::bool     THEN period_start_date END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'period_start_date' AND NOT @sort_desc::bool THEN period_start_date END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'updated_at'        AND @sort_desc::bool     THEN updated_at END DESC NULLS LAST,
  CASE WHEN @sort_by::text = 'updated_at'        AND NOT @sort_desc::bool THEN updated_at END ASC  NULLS LAST,
  CASE WHEN @sort_by::text = 'created_at'        AND NOT @sort_desc::bool THEN created_at END ASC  NULLS LAST,
  created_at DESC
LIMIT @lim OFFSET @off;
