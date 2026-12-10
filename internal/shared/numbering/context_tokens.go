package numbering

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"maagi/internal/shared/domain"
)

// DocumentRef identifies what a numbered document is about, so the context
// tokens ({LEASE_CODE}, {PROP_CODE}, {OWNER_CODE}) can be resolved. Any field
// may be zero; property/owner are derived from the lease when only the lease is
// known, and the owner from the property.
type DocumentRef struct {
	LeaseID    domain.ID
	PropertyID domain.ID
	OwnerID    domain.ID
}

// RowQuerier is the read capability the resolver needs. pgx.Tx satisfies it.
type RowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const contextTokensSQL = `
SELECT
  COALESCE(NULLIF(org.company_info->>'short_code', ''), ''),
  COALESCE(l.lease_number, ''),
  COALESCE(p.property_code, ''),
  COALESCE(ow.owner_code, '')
FROM (SELECT 1) one
LEFT JOIN tenant.organizations org ON org.id = $1::uuid
LEFT JOIN rental.leases l          ON l.id = $2::uuid AND l.tenant_id = $1::uuid
LEFT JOIN property.properties p    ON p.id = COALESCE($3::uuid, l.property_id) AND p.tenant_id = $1::uuid
LEFT JOIN owner.owners ow          ON ow.id = COALESCE($4::uuid, p.owner_id) AND ow.tenant_id = $1::uuid`

func nullableID(id domain.ID) any {
	if id.IsZero() {
		return nil
	}
	return id.String()
}

// ContextTokens resolves the agency/lease/property/owner context tokens for a
// document with one tenant-scoped read on q (a tenant tx, so RLS applies).
// TENANT_CODE is always non-empty (falls back to DefaultAgencyCode). Tokens the
// reference cannot supply are returned empty.
func ContextTokens(ctx context.Context, q RowQuerier, tenantID domain.ID, ref DocumentRef) (map[string]string, error) {
	var agency, lease, prop, owner string
	err := q.QueryRow(ctx, contextTokensSQL, tenantID.String(), nullableID(ref.LeaseID),
		nullableID(ref.PropertyID), nullableID(ref.OwnerID)).Scan(&agency, &lease, &prop, &owner)
	if err != nil && err != pgx.ErrNoRows {
		return nil, fmt.Errorf("resolve numbering context tokens: %w", err)
	}
	if agency == "" {
		agency = DefaultAgencyCode(tenantID)
	}
	return map[string]string{
		TokenTenantCode: agency,
		TokenLeaseCode:  lease,
		TokenPropCode:   prop,
		TokenProp:       prop,
		TokenOwnerCode:  owner,
	}, nil
}

// MergeTokens returns base overlaid with extra context tokens; entries already
// set (non-empty) in base win.
func MergeTokens(base, resolved map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(resolved))
	for k, v := range resolved {
		out[k] = v
	}
	for k, v := range base {
		if v != "" || out[k] == "" {
			out[k] = v
		}
	}
	return out
}

// AgencyCode reads just the agency's effective code (short_code or default).
func AgencyCode(ctx context.Context, q RowQuerier, tenantID domain.ID) (string, error) {
	t, err := ContextTokens(ctx, q, tenantID, DocumentRef{})
	if err != nil {
		return "", err
	}
	return t[TokenTenantCode], nil
}

// BuildTokens assembles the full token map a numberer passes to Generate: the
// numberer's own tokens (base, e.g. RENTER_CODE) overlaid on the resolved
// context tokens. TENANT_CODE is always supplied; the lease/property/owner
// tokens are filled from the first ref (when given).
func BuildTokens(ctx context.Context, q RowQuerier, tenantID domain.ID, base map[string]string, refs []DocumentRef) (map[string]string, error) {
	var ref DocumentRef
	if len(refs) > 0 {
		ref = refs[0]
	}
	resolved, err := ContextTokens(ctx, q, tenantID, ref)
	if err != nil {
		return nil, err
	}
	return MergeTokens(base, resolved), nil
}
