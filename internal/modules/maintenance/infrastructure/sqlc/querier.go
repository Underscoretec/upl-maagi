// Package maintenancesqlc is the sanctioned entrypoint to the sqlc-generated
// maintenance queries. The generated code lives in the ./gen subpackage
// (maintenancedb); everything else in the codebase should reach it through the
// NewQuerier helper here, never by importing maintenancedb.New directly.
package maintenancesqlc

import (
	"github.com/jackc/pgx/v5"

	maintenancedb "maagi/internal/modules/maintenance/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = maintenancedb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a maintenance querier. Callers MUST
// pass a tx produced by database.InTenantTx / RunInTenantTx — those carry SET
// LOCAL ROLE + app.current_tenant_id, so the queries run under the same tenant
// isolation (all maintenance tables are FORCE ROW LEVEL SECURITY) as the retired
// raw-pgx path. Binding a querier to a bare pool or connection is deliberately
// not offered here: it would escape RLS.
func NewQuerier(tx pgx.Tx) *maintenancedb.Queries {
	return maintenancedb.New(tx)
}
