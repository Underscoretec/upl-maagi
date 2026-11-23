// Package taxsqlc is the sanctioned entrypoint to the sqlc-generated tax queries.
// The generated code lives in the ./gen subpackage (taxdb); everything else in the
// codebase should reach it through the NewQuerier helper here, never by importing
// taxdb.New directly.
//
// This mirrors the financial pilot's internal/modules/financial/infrastructure/
// sqlc/querier.go and the documents + tenant modules' querier.go — the template
// for per-module GORM removal.
package taxsqlc

import (
	"github.com/jackc/pgx/v5"

	taxdb "maagi/internal/modules/tax/infrastructure/sqlc/gen"
)

// Querier re-exports the generated interface so callers can depend on the
// abstraction without importing the gen package.
type Querier = taxdb.Querier

// NewQuerier binds the generated queries to an RLS-carrying pgx transaction.
//
// This is the ONLY sanctioned way to obtain a tax querier. Callers MUST pass a tx
// produced by database.RunInTenantTx / RunInSystemTx (or the ambient tx carried in
// ctx via database.PgxTxFromContext) — those carry SET LOCAL ROLE +
// app.current_tenant_id, so the queries run under the same tenant isolation as the
// retired GORM path. Binding a querier to a bare pool or connection is deliberately
// not offered here: it would escape RLS.
func NewQuerier(tx pgx.Tx) *taxdb.Queries {
	return taxdb.New(tx)
}
