-- Owner directory (owner and renter onboarding redesign §3.8): owners with a payout account, for the owners
-- list's payout account filter. RLS-forced; bound via the tenant tx.

-- name: ListOwnersWithPayoutAccount :many
SELECT DISTINCT holder_id
FROM financial.party_accounts
WHERE tenant_id = $1 AND holder_type = 'owner' AND deleted_at IS NULL AND 'payout' = ANY(purposes);
