-- owner.owner_financial_accounts — static CRUD (sqlc). No tenant_id/RLS; isolation
-- is application-level via owner_id. Shared by bank_account + owner_financial_account
-- repos. Nullable text columns are COALESCEd on read so sqlc emits plain strings.
-- Encrypted columns are bytea → []byte. Bound via database.InTenantTx (SET ROLE).

-- name: GetFinancialAccountByID :one
SELECT id, owner_id, account_name, account_type,
       COALESCE(bank_name,'') AS bank_name, COALESCE(account_number,'') AS account_number,
       COALESCE(iban,'') AS iban, COALESCE(swift_code,'') AS swift_code,
       COALESCE(routing_number,'') AS routing_number,
       COALESCE(is_primary,false) AS is_primary, COALESCE(is_active,true) AS is_active,
       COALESCE(currency,'XOF') AS currency, COALESCE(notes,'') AS notes,
       COALESCE(created_at, now()) AS created_at, COALESCE(updated_at, now()) AS updated_at,
       account_number_encrypted, iban_encrypted, swift_code_encrypted,
       routing_number_encrypted, encryption_key_version,
       COALESCE(data_encryption_status,'plaintext') AS data_encryption_status
FROM owner.owner_financial_accounts
WHERE id = $1;

-- name: GetPrimaryFinancialAccountByOwner :one
SELECT id, owner_id, account_name, account_type,
       COALESCE(bank_name,'') AS bank_name, COALESCE(account_number,'') AS account_number,
       COALESCE(iban,'') AS iban, COALESCE(swift_code,'') AS swift_code,
       COALESCE(routing_number,'') AS routing_number,
       COALESCE(is_primary,false) AS is_primary, COALESCE(is_active,true) AS is_active,
       COALESCE(currency,'XOF') AS currency, COALESCE(notes,'') AS notes,
       COALESCE(created_at, now()) AS created_at, COALESCE(updated_at, now()) AS updated_at,
       account_number_encrypted, iban_encrypted, swift_code_encrypted,
       routing_number_encrypted, encryption_key_version,
       COALESCE(data_encryption_status,'plaintext') AS data_encryption_status
FROM owner.owner_financial_accounts
WHERE owner_id = $1 AND COALESCE(is_primary,false) = true AND COALESCE(is_active,true) = true;

-- name: ListFinancialAccountsByOwner :many
SELECT id, owner_id, account_name, account_type,
       COALESCE(bank_name,'') AS bank_name, COALESCE(account_number,'') AS account_number,
       COALESCE(iban,'') AS iban, COALESCE(swift_code,'') AS swift_code,
       COALESCE(routing_number,'') AS routing_number,
       COALESCE(is_primary,false) AS is_primary, COALESCE(is_active,true) AS is_active,
       COALESCE(currency,'XOF') AS currency, COALESCE(notes,'') AS notes,
       COALESCE(created_at, now()) AS created_at, COALESCE(updated_at, now()) AS updated_at,
       account_number_encrypted, iban_encrypted, swift_code_encrypted,
       routing_number_encrypted, encryption_key_version,
       COALESCE(data_encryption_status,'plaintext') AS data_encryption_status
FROM owner.owner_financial_accounts
WHERE owner_id = $1 AND COALESCE(is_active,true) = true
ORDER BY is_primary DESC, created_at DESC;

-- name: CreateFinancialAccount :exec
INSERT INTO owner.owner_financial_accounts
    (id, owner_id, account_name, account_type, bank_name, account_number,
     iban, swift_code, routing_number, is_primary, is_active, currency, notes,
     created_at, updated_at, account_number_encrypted, iban_encrypted,
     swift_code_encrypted, routing_number_encrypted, encryption_key_version,
     data_encryption_status)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21);

-- name: UpdateFinancialAccount :exec
UPDATE owner.owner_financial_accounts SET
    owner_id=$2, account_name=$3, account_type=$4, bank_name=$5, account_number=$6,
    iban=$7, swift_code=$8, routing_number=$9, is_primary=$10, is_active=$11,
    currency=$12, notes=$13, updated_at=$14, account_number_encrypted=$15,
    iban_encrypted=$16, swift_code_encrypted=$17, routing_number_encrypted=$18,
    encryption_key_version=$19, data_encryption_status=$20
WHERE id=$1;

-- name: SoftDeleteFinancialAccount :exec
UPDATE owner.owner_financial_accounts SET is_active=false, updated_at=now() WHERE id=$1;

-- name: UnsetPrimaryFinancialAccountsByOwner :exec
UPDATE owner.owner_financial_accounts SET is_primary=false, updated_at=now() WHERE owner_id=$1;

-- name: SetPrimaryFinancialAccount :exec
UPDATE owner.owner_financial_accounts SET is_primary=true, updated_at=now() WHERE id=$1 AND owner_id=$2;

-- name: CountActiveFinancialAccountsByOwner :one
SELECT COUNT(*) FROM owner.owner_financial_accounts
WHERE owner_id=$1 AND COALESCE(is_active,true)=true;

-- name: CountActiveFinancialAccountsByNumber :one
SELECT COUNT(*) FROM owner.owner_financial_accounts
WHERE owner_id=$1 AND account_number=$2 AND COALESCE(is_active,true)=true;
