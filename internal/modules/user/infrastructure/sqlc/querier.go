// Package usersqlc is the sanctioned entrypoint to the sqlc-generated user
// queries. The generated code lives in the ./gen subpackage (userdb); everything
// else in the codebase should reach it through the NewQuerier helper here, never
// by importing userdb.New directly.
package usersqlc

import (
	"github.com/jackc/pgx/v5"

	userdb "maagi/internal/modules/user/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = userdb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a user querier. Callers MUST pass a
// tx produced by database.InTenantTx / RunInTenantTx — which carry SET LOCAL
// ROLE + app.current_tenant_id so the queries run under the same tenant
// isolation (all eight user tables are FORCE ROW LEVEL SECURITY) as the retired
// GORM/raw-pgx path — or database.RunInSystemTx for the SECURITY DEFINER
// cross-tenant lookups (app.find_permission_by_slug,
// identity.lookup_activation_code / lookup_invitation_tenant /
// find_user_memberships_by_email), which are safe pre-tenant-context because the
// function itself is the isolation boundary. Binding a querier to a bare pool or
// connection is deliberately not offered here: it would escape RLS.
func NewQuerier(tx pgx.Tx) *userdb.Queries {
	return userdb.New(tx)
}
