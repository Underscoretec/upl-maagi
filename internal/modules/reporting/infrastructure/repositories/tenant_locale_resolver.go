package repositories

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// PgxTenantLocaleResolver is the production TenantLocaleResolver
// (services.TenantLocaleResolver): it reads
// tenant.organizations.localization->>'primary_language' through
// database.InTenantTx so the tenant RLS GUC is set (tenant.organizations has
// FORCE RLS, so a bare query returns zero rows) — enlisting in the caller's
// transaction when present, else opening its own tenant-scoped read tx. Returns
// "en" on any failure (the call site is a CSV export; a missing locale must not
// fail the export).
type PgxTenantLocaleResolver struct {
	pool *pgxpool.Pool
}

// NewPgxTenantLocaleResolver constructs a resolver backed by the RLS-fenced pool.
func NewPgxTenantLocaleResolver(pool *pgxpool.Pool) *PgxTenantLocaleResolver {
	return &PgxTenantLocaleResolver{pool: pool}
}

// Resolve queries the tenant's primary language, returning "en" on any failure.
func (r *PgxTenantLocaleResolver) Resolve(ctx context.Context, tenantID domain.ID) string {
	const fallback = "en"
	if r == nil || r.pool == nil || tenantID.IsEmpty() {
		return fallback
	}

	var lang string
	err := database.InTenantTx(ctx, r.pool, tenantID.String(), database.UserRoleFromContext(ctx),
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT COALESCE(NULLIF(localization->>'primary_language', ''), $1)
				 FROM tenant.organizations
				 WHERE id = $2::uuid AND deleted_at IS NULL
				 LIMIT 1`,
				fallback, tenantID.String(),
			).Scan(&lang)
		})
	if err != nil || lang == "" {
		return fallback
	}
	return lang
}
