// Package rentalsqlc is the sanctioned entrypoint to the sqlc-generated rental
// queries. The generated code lives in the ./gen subpackage (rentaldb);
// everything else in the codebase should reach it through the NewQuerier helper
// here, never by importing rentaldb.New directly.
package rentalsqlc

import (
	"github.com/jackc/pgx/v5"

	rentaldb "maagi/internal/modules/rental/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = rentaldb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a rental querier. Callers MUST pass a
// tx produced by database.InTenantTx / RunInTenantTx — which carry SET LOCAL ROLE
// + app.current_tenant_id so the queries run under the same tenant isolation (all
// rental tables are FORCE ROW LEVEL SECURITY) as the retired GORM path — or
// database.RunInSystemTx for the SECURITY DEFINER cross-tenant lookups
// (rental.lookup_invitation_tenant). Binding a querier to a bare pool or
// connection is deliberately not offered here: it would escape RLS.
func NewQuerier(tx pgx.Tx) *rentaldb.Queries {
	return rentaldb.New(tx)
}
