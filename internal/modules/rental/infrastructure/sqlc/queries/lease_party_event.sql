-- rental.lease_party_events — audit trail of lease-party changes. FORCE RLS;
-- bound via rentalsqlc.NewQuerier to a RunInTenantTx tx (tenant GUC scopes reads).

-- name: CreateLeasePartyEvent :exec
INSERT INTO rental.lease_party_events (
    id, tenant_id, lease_id, lease_party_id, renter_id, event_type,
    previous_role, new_role, previous_share, new_share, reason,
    performed_by, performed_at, metadata
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
);

-- name: ListLeasePartyEventsByLease :many
SELECT * FROM rental.lease_party_events
WHERE lease_id = $1 AND tenant_id = $2
ORDER BY performed_at DESC;

-- name: ListLeasePartyEventsByRenter :many
SELECT * FROM rental.lease_party_events
WHERE renter_id = $1 AND tenant_id = $2
ORDER BY performed_at DESC;
