-- party_accounts: the accounts of the agency, owners, vendors, renters and the
-- tax authority. RLS on the RunInTenantTx connection scopes every row to the
-- caller's tenant, so these queries carry no tenant_id predicate (writes add
-- it as a belt-and-braces WHERE). SELECT * so every read shares the
-- FinancialPartyAccount model (one mapper).

-- name: GetPartyAccountByID :one
SELECT * FROM financial.party_accounts
WHERE id = $1;

-- name: ListActivePartyAccountsByHolder :many
-- All active accounts of one holder, in display order.
SELECT * FROM financial.party_accounts
WHERE holder_type = $1 AND holder_id = $2 AND active = true
ORDER BY sort_order ASC, created_at ASC;

-- name: ListActivePartyAccountsByHolders :many
-- All active accounts of several holders of one type (vendor lists).
SELECT * FROM financial.party_accounts
WHERE holder_type = sqlc.arg(holder_type) AND holder_id = ANY(sqlc.arg(holder_ids)::uuid[]) AND active = true
ORDER BY holder_id, sort_order ASC, created_at ASC;

-- name: GetPrimaryPartyAccountForHolder :one
-- The active default account of a holder for one kind (bank, Mobile Money…).
SELECT * FROM financial.party_accounts
WHERE holder_type = $1 AND holder_id = $2 AND kind = $3 AND is_primary = true AND active = true;

-- name: CreatePartyAccount :exec
INSERT INTO financial.party_accounts (
    id, tenant_id, created_at, updated_at, created_by, updated_by,
    holder_type, holder_id, holder_name,
    kind, details, sensitive_details, encryption_key_version,
    purposes, bank_id,
    is_primary, label, currency, show_on_documents, sort_order, notes,
    active,
    verified, verified_at, verified_by, verification_method,
    deleted_by, deleted_at
) VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9,
    $10, $11, $12, $13,
    $14, $15,
    $16, $17, $18, $19, $20, $21,
    $22,
    $23, $24, $25, $26,
    $27, $28
);

-- name: UpdatePartyAccount :execrows
-- Every mutable column (id/tenant_id/created_at/created_by are immutable).
-- SoftDelete reuses this query after the aggregate's SoftDelete transition.
UPDATE financial.party_accounts
SET
    updated_at = $3, updated_by = $4,
    holder_type = $5, holder_id = $6, holder_name = $7,
    kind = $8, details = $9, sensitive_details = $10, encryption_key_version = $11,
    purposes = $12, bank_id = $13,
    is_primary = $14, label = $15, currency = $16, show_on_documents = $17, sort_order = $18, notes = $19,
    active = $20,
    verified = $21, verified_at = $22, verified_by = $23, verification_method = $24,
    deleted_by = $25, deleted_at = $26
WHERE id = $1 AND tenant_id = $2;

-- name: CreatePartyAccountChange :exec
-- One row of an account's change history (append-only). tenant_id is checked
-- by RLS (WITH CHECK) on top of the caller passing it.
INSERT INTO financial.party_account_changes (
    id, tenant_id, party_account_id, action, changed_by, changed_at, changes
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
);

-- name: ListPartyAccountChanges :many
-- An account's change history, newest first, with the name of who made each
-- change ('' when unknown, e.g. the system user).
SELECT c.id, c.tenant_id, c.party_account_id, c.action, c.changed_by, c.changed_at, c.changes,
       COALESCE(NULLIF(TRIM(CONCAT_WS(' ', u.first_name, u.last_name)), ''), '')::text AS changed_by_name
FROM financial.party_account_changes c
LEFT JOIN identity.users u ON u.id = c.changed_by
WHERE c.party_account_id = $1
ORDER BY c.changed_at DESC, c.id DESC;

-- name: ListPartyAccountNumberChanges :many
-- When each account's number last changed after it was created: the latest
-- 'updated' row whose changes touch a number field (account number, IBAN,
-- SWIFT, routing number, RIB key, mobile money phone). Accounts whose number
-- never changed have no row.
SELECT party_account_id, MAX(changed_at)::timestamptz AS number_changed_at
FROM financial.party_account_changes
WHERE party_account_id = ANY(sqlc.arg(account_ids)::uuid[])
  AND action = 'updated'
  AND changes ?| sqlc.arg(number_keys)::text[]
GROUP BY party_account_id;
