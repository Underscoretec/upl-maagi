// Package financialsqlc is the sanctioned entrypoint to the sqlc-generated
// financial queries. The generated code lives in the ./gen subpackage
// (financialdb); everything else in the codebase should reach it through the
// NewQuerier helper here, never by importing financialdb.New directly.
package financialsqlc

import (
	"github.com/jackc/pgx/v5"

	financialdb "maagi/internal/modules/financial/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = financialdb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a financial querier. Callers MUST
// pass a tx produced by database.RunInTenantTx or database.RunInSystemTx — those
// carry SET LOCAL ROLE + app.current_tenant_id, so the queries run under the
// same tenant isolation as the GORM path. Binding a querier to a bare pool or
// connection is deliberately not offered here: it would escape RLS.
//
// (Mirrors the `querier(ctx)` helper described in the migration proposal §5.2;
// the future RLS-bypass lint should forbid financialdb.New anywhere but this
// file, so no code can obtain a non-RLS querier by accident.)
func NewQuerier(tx pgx.Tx) *financialdb.Queries {
	return financialdb.New(tx)
}
