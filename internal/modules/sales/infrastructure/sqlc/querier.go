// Package salessqlc is the sanctioned entrypoint to the sqlc-generated sales
// queries. The generated code lives in the ./gen subpackage (salesdb);
// everything else in the codebase should reach it through the NewQuerier helper
// here, never by importing salesdb.New directly.
package salessqlc

import (
	"github.com/jackc/pgx/v5"

	salesdb "maagi/internal/modules/sales/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = salesdb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a sales querier. Callers MUST pass a
// tx produced by database.InTenantTx / RunInTenantTx — those carry SET LOCAL
// ROLE + app.current_tenant_id, so the queries run under the same tenant
// isolation (all four sales tables are FORCE ROW LEVEL SECURITY) as the retired
// GORM path. Binding a querier to a bare pool or connection is deliberately not
// offered here: it would escape RLS.
func NewQuerier(tx pgx.Tx) *salesdb.Queries {
	return salesdb.New(tx)
}
