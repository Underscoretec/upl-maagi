-- Tax installment sqlc queries (GORM-exit). tax.tax_installments is FORCE RLS; the
-- tenant-scoped queries run inside database.InTenantTx. Money columns (amount, paid_amount,
-- penalty_amount) are jsonb → the repo (un)marshals them to domain.Money inline. The domain
-- owns a subset of this wide table's columns; the rest keep their DB defaults (incl. the
-- deprecated split *_amount scalars). The business finders filter tenant_id directly (the
-- GORM path JOINed tax_accounts) and use the real payment_status / last_reminder_date columns
-- (the GORM path queried non-existent status / last_reminder columns). FindPendingDueWithin is
-- cross-tenant: it runs under RunInSystemTx and reads via the SECURITY DEFINER function
-- tax.list_pending_installments_due_within (the runtime app_user role is NOBYPASSRLS).

-- name: CreateTaxInstallment :exec
INSERT INTO tax.tax_installments (
    id, tenant_id, tax_account_id, installment_number, tax_year, due_date,
    amount, paid_amount, payment_status, payment_date, payment_reference, penalty_amount,
    notes, marked_due_at, created_at, updated_at, created_by, updated_by
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18
);

-- name: UpdateTaxInstallment :execrows
UPDATE tax.tax_installments SET
    tax_account_id = $2, installment_number = $3, tax_year = $4, due_date = $5,
    amount = $6, paid_amount = $7, payment_status = $8, payment_date = $9,
    payment_reference = $10, penalty_amount = $11, notes = $12, marked_due_at = $13,
    updated_by = $14, updated_at = NOW()
WHERE id = $1;

-- name: GetTaxInstallmentByID :one
SELECT * FROM tax.tax_installments WHERE id = $1;

-- name: DeleteTaxInstallment :execrows
DELETE FROM tax.tax_installments WHERE id = $1;

-- name: FindTaxInstallmentsByTaxAccountID :many
SELECT * FROM tax.tax_installments
WHERE tax_account_id = $1 ORDER BY tax_year DESC, quarter ASC;

-- name: FindTaxInstallmentsByTaxYear :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1 AND tax_year = $2 ORDER BY due_date ASC;

-- name: FindTaxInstallmentsByStatus :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1 AND payment_status = $2 ORDER BY due_date ASC;

-- name: FindOverdueTaxInstallments :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1
  AND (payment_status = 'overdue' OR (payment_status = 'pending' AND due_date < NOW()))
ORDER BY due_date ASC;

-- name: FindTaxInstallmentsDueSoon :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1 AND payment_status = 'pending'
  AND due_date <= $2 AND due_date >= $3
ORDER BY due_date ASC;

-- name: FindTaxInstallmentsNeedingReminders :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1
  AND payment_status IN ('pending', 'overdue')
  AND due_date <= $2
  AND (last_reminder_date IS NULL OR last_reminder_date <= $3)
ORDER BY due_date ASC;

-- name: FindPendingInstallmentsDueWithin :many
-- Cross-tenant: routed through the SECURITY DEFINER function (app_user is NOBYPASSRLS, and
-- tax_installments is FORCE RLS). Runs under RunInSystemTx (no tenant GUC).
SELECT * FROM tax.list_pending_installments_due_within($1);

-- name: FindInstallmentsForReminders :many
-- Cross-tenant (reminder scheduler): routed through the SECURITY DEFINER function under
-- RunInSystemTx. Returns SETOF tax.tax_installments so the repo reuses taxInstallmentToDomain.
SELECT * FROM tax.list_installments_for_reminders($1::text[], $2, $3);

-- name: ListPropertyTaxAccountsByIDs :many
-- Cross-tenant account resolution for a batch of ids (SECURITY DEFINER); the reader reads owner_id.
SELECT * FROM tax.list_property_tax_accounts_by_ids($1::uuid[]);

-- name: FindTenantInstallmentsDueInRange :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1 AND payment_status = ANY($2::text[])
  AND due_date >= $3 AND due_date < $4
ORDER BY due_date ASC;

-- name: FindTenantInstallmentsOverdue :many
SELECT * FROM tax.tax_installments
WHERE tenant_id = $1 AND payment_status = ANY($2::text[]) AND due_date < $3
ORDER BY due_date ASC;

-- name: FindTaxInstallmentsByAccountsAndYear :many
-- The installments of a set of tax accounts for one year (one page of the Declarations screen),
-- in the order the screen shows them: by quarter, then installment number and due date.
SELECT * FROM tax.tax_installments
WHERE tenant_id = sqlc.arg('tenant_id') AND tax_year = sqlc.arg('tax_year')::int
  AND tax_account_id = ANY(sqlc.arg('tax_account_ids')::uuid[])
ORDER BY tax_account_id, quarter NULLS LAST, installment_number, due_date, id;
