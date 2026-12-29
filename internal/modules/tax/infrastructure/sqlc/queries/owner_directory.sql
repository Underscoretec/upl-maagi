-- Owner directory (owner and renter onboarding redesign §3.8): the state of each owner's tax profile, for
-- the owners list's tax profile filter. RLS-forced; bound via the tenant tx.

-- name: ListOwnerTaxProfileStates :many
-- One row per owner with a tax profile: complete when the profile has a taxpayer category and a tax number.
SELECT owner_id, bool_or(taxpayer_type IS NOT NULL AND account_number_encrypted IS NOT NULL)::boolean AS complete
FROM tax.property_tax_accounts
WHERE tenant_id = $1 AND owner_id IS NOT NULL AND status <> 'closed'
GROUP BY owner_id;
