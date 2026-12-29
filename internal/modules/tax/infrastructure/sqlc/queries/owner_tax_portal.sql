-- owner_tax_portal.sql — what the owner portal reads about the owner's own tax files and receipts (property tax
-- redesign P0.4d, R6). Every query takes the owner id the caller resolved from the portal user (never from the
-- request) and filters on it. The tables are FORCE RLS; every query also filters on tenant_id.

-- name: ListOwnerPortalDossiers :many
-- The ids of the owner's tax files (the owner is the file's taxpayer), newest fiscal year first, for one fiscal year
-- when given.
SELECT d.id, fy.fiscal_year::int AS fiscal_year
FROM tax.annual_dossiers d
JOIN tax.fiscal_years fy ON fy.id = d.fiscal_year_id AND fy.tenant_id = d.tenant_id
JOIN tax.taxable_assets ta ON ta.id = d.taxable_asset_id AND ta.tenant_id = d.tenant_id
WHERE d.tenant_id = sqlc.arg('tenant_id')
  AND d.taxpayer_owner_id = sqlc.arg('owner_id')
  AND (sqlc.narg('fiscal_year')::int IS NULL OR fy.fiscal_year = sqlc.narg('fiscal_year')::int)
ORDER BY fy.fiscal_year DESC, ta.label, d.id;

-- name: GetOwnerVerifiedReceiptFile :one
-- The file of a VERIFIED receipt that proves at least one payment of the owner (an allocation made for the owner, or a
-- payment on one of the owner's tax files). Nothing for any other receipt: a receipt that is not verified, has no
-- file, or proves only other owners' payments is not found.
SELECT r.id, r.file_id, r.number
FROM tax.tax_receipts r
WHERE r.tenant_id = sqlc.arg('tenant_id') AND r.id = sqlc.arg('receipt_id')
  AND r.status = 'verified' AND r.file_id IS NOT NULL
  AND EXISTS (
      SELECT 1
      FROM tax.tax_receipt_lines l
      LEFT JOIN tax.tax_payment_allocations a ON a.id = l.allocation_id AND a.tenant_id = l.tenant_id
      LEFT JOIN tax.tax_payments p ON p.id = l.payment_id AND p.tenant_id = l.tenant_id
      LEFT JOIN tax.annual_dossiers d ON d.id = p.dossier_id AND d.tenant_id = l.tenant_id
      WHERE l.tenant_id = r.tenant_id AND l.receipt_id = r.id
        AND COALESCE(a.owner_id, d.taxpayer_owner_id) = sqlc.arg('owner_id')
  );
