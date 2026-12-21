package repositories

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// TenantLoginReader performs the RLS-bypassing (SECURITY DEFINER) lookups the
// login flow needs before any tenant context is established. Login runs on a
// public endpoint with no tenant-context middleware, so it cannot rely on the
// RLS-scoped repositories; these SECURITY DEFINER functions return active-tenant
// data across tenants. It runs on the superuser pgx pool via RunInSuperTx
// (GORM-exit Phase 2b) — the SECURITY DEFINER functions bypass RLS regardless,
// and this keeps AuthenticationService free of a persistence driver.
type TenantLoginReader struct {
	pool   *pgxpool.Pool
	logger domain.Logger
}

// NewTenantLoginReader builds the reader over the superuser pgx pool used
// elsewhere in bootstrap for RLS-bypassing lookups.
func NewTenantLoginReader(pool *pgxpool.Pool, logger domain.Logger) *TenantLoginReader {
	return &TenantLoginReader{pool: pool, logger: logger}
}

// MembershipTenantIDs returns every tenant ID the SECURITY DEFINER function
// find_user_memberships_by_email reports for the email. The caller filters out
// tenants it already knows about.
func (r *TenantLoginReader) MembershipTenantIDs(ctx context.Context, email string) ([]domain.ID, error) {
	var ids []domain.ID
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		rows, e := tx.Query(ctx, "SELECT tenant_id FROM identity.find_user_memberships_by_email($1)", email)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var tid pgtype.UUID
			if e := rows.Scan(&tid); e != nil {
				return e
			}
			ids = append(ids, pgUUIDToID(tid))
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// LookupActiveTenantName resolves an active tenant's name via the SECURITY
// DEFINER function tenant.lookup_tenant_name. It returns (name, true) on
// success, ("", true) if the function ran but the tenant is inactive/not found,
// or ("", false) if the function doesn't exist or a DB error occurred (the
// caller should fall back to the tenant repository).
func (r *TenantLoginReader) LookupActiveTenantName(ctx context.Context, tenantID domain.ID) (string, bool) {
	var name pgtype.Text
	err := runInSuperTx(ctx, r.pool, func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT tenant.lookup_tenant_name($1)", idToPgUUID(tenantID)).Scan(&name)
	})
	if err != nil {
		r.logger.Warn("Failed to lookup tenant name via SECURITY DEFINER function",
			domain.Field{Key: "tenant_id", Value: tenantID.String()},
			domain.Field{Key: "error", Value: err.Error()})
		return "", false // function may not exist — caller should fallback
	}
	if !name.Valid || name.String == "" {
		return "", true // function ran successfully but tenant is inactive/not found
	}
	return name.String, true
}

// TenantStatus reads a tenant's status before sign-in (no tenant context yet):
// the read runs scoped to that tenant, as the request middleware's status read
// does. An unknown tenant answers "".
func (r *TenantLoginReader) TenantStatus(ctx context.Context, tenantID domain.ID) (string, error) {
	var status pgtype.Text
	err := database.RunInTenantTx(ctx, r.pool, tenantID.String(), "", func(ctx context.Context, tx pgx.Tx) error {
		return tx.QueryRow(ctx, "SELECT status FROM tenant.organizations WHERE id = $1", idToPgUUID(tenantID)).Scan(&status)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return status.String, nil
}
