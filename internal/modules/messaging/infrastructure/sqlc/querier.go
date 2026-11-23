package messagingsqlc

import (
	"github.com/jackc/pgx/v5"

	messagingdb "maagi/internal/modules/messaging/infrastructure/sqlc/gen"
)

// Querier is the generated query interface, re-exported for callers.
type Querier = messagingdb.Querier

// NewQuerier binds the generated queries to a pgx transaction (always a tx from
// database.InTenantTx, so RLS scopes every row).
func NewQuerier(tx pgx.Tx) *messagingdb.Queries {
	return messagingdb.New(tx)
}
