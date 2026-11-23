// Package propertysqlc is the sanctioned entrypoint to the sqlc-generated property
// queries. The generated code lives in the ./gen subpackage (propertydb);
// everything else should reach it through the NewQuerier helper here, never by
// importing propertydb.New directly.
package propertysqlc

import (
	"github.com/jackc/pgx/v5"

	propertydb "maagi/internal/modules/property/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = propertydb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a property querier. Callers MUST pass
// a tx produced by database.InTenantTx / RunInTenantTx (which carry SET LOCAL ROLE
// + app.current_tenant_id so the queries run under the same tenant isolation —
// property tables are FORCE ROW LEVEL SECURITY — as the retired GORM path).
// Binding a querier to a bare pool or connection is deliberately not offered: it
// would escape RLS.
func NewQuerier(tx pgx.Tx) *propertydb.Queries {
	return propertydb.New(tx)
}
