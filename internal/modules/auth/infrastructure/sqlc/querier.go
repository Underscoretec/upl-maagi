// Package authsqlc is the sanctioned entrypoint to the sqlc-generated auth
// queries. The generated code lives in the ./gen subpackage (authdb); everything
// else in the codebase should reach it through the NewQuerier helper here, never
// by importing authdb.New directly.
package authsqlc

import (
	"github.com/jackc/pgx/v5"

	authdb "maagi/internal/modules/auth/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = authdb.Querier

// NewQuerier binds the generated queries to a pgx transaction.
//
// This is the ONLY sanctioned way to obtain an auth querier. Callers MUST pass a
// tx produced by database.RunInSuperTx — which runs on the SUPERUSER pool
// (SuperPgxPool) and issues NEITHER SET ROLE NOR a tenant GUC, so it bypasses
// RLS exactly like the retired GORM SuperDB connection these repos used.
//
// This is deliberate: the auth-owned lookups (login, session creation, password
// reset, magic links, passkeys, authorization audit, permission cache) all run
// BEFORE any tenant/auth context exists, so an RLS-subject tx would scope them to
// a NULL tenant and return zero rows. Binding a querier to the RLS-fenced app
// pool (via RunInTenantTx / RunInSystemTx) is therefore NOT what these repos
// want — unlike the financial/user pilots, whose queriers carry tenant RLS.
func NewQuerier(tx pgx.Tx) *authdb.Queries {
	return authdb.New(tx)
}
