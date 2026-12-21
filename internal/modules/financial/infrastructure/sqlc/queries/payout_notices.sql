-- Payout notices sent to owners when their payout is Paid (financial.payout_notices).

-- name: RecordPayoutNotice :exec
-- One row per payout and channel: a redelivered notice is not recorded twice.
INSERT INTO financial.payout_notices (tenant_id, disbursement_id, owner_id, channel, sent_to, text, status, error)
VALUES (sqlc.arg(tenant_id), sqlc.arg(disbursement_id), sqlc.arg(owner_id), sqlc.arg(channel), sqlc.arg(sent_to),
        sqlc.arg(text), sqlc.arg(status), sqlc.narg(error))
ON CONFLICT (disbursement_id, channel) DO NOTHING;

-- name: ListPayoutNotices :many
SELECT channel, sent_to, text, status, COALESCE(error, '')::text AS error, created_at
FROM financial.payout_notices
WHERE tenant_id = sqlc.arg(tenant_id) AND disbursement_id = sqlc.arg(disbursement_id)
ORDER BY created_at, channel;
