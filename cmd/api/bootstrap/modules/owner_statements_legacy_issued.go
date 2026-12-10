package modules

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	ownerServices "maagi/internal/modules/owner/application/services"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// owner_statements_legacy_issued.go — settles owner statements that generation
// left in the legacy status 'issued'. Generation used to set 'issued', which
// the review step refuses, so no statement was ever finalized (ready to send)
// or held for review with its reasons. Runs once at startup: each such
// statement never sent returns to draft and the review rules settle it.
// Nothing is sent. A no-op once none is left.

func settleLegacyIssuedStatements(ctx context.Context, superPool *pgxpool.Pool, statements *ownerServices.OwnerStatementService, logger domain.Logger) {
	if superPool == nil || statements == nil {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	rows, err := superPool.Query(ctx, `
		SELECT s.id::text, s.tenant_id::text, s.statement_number
		FROM owner.owner_statements s
		WHERE s.status = 'issued' AND s.deleted_at IS NULL
		  AND s.sent_at IS NULL AND s.sent_date IS NULL
		ORDER BY s.tenant_id, s.period_year, s.period_month`)
	if err != nil {
		logger.Error("Legacy issued statements: could not list them", domain.Field{Key: "error", Value: err.Error()})
		return
	}
	type statement struct{ id, tenantID, number string }
	var pending []statement
	for rows.Next() {
		var st statement
		if err := rows.Scan(&st.id, &st.tenantID, &st.number); err == nil {
			pending = append(pending, st)
		}
	}
	rows.Close()
	if len(pending) == 0 {
		return
	}

	actorID := domain.MustParseID(domain.SystemUserID)
	for _, st := range pending {
		statementID, err := domain.ParseID(st.id)
		if err != nil {
			continue
		}
		tenantID, err := domain.ParseID(st.tenantID)
		if err != nil {
			continue
		}
		// Each repository call runs in its own tenant-scoped transaction, as on
		// the generate route: the review step re-reads the statement, so the
		// return to draft must be committed first (not one shared transaction).
		var status string
		settled, err := statements.SettleLegacyIssuedStatement(database.ContextWithTenant(ctx, st.tenantID), tenantID, statementID, actorID)
		if settled != nil {
			status = string(settled.Status)
		}
		if err != nil {
			logger.Error("Legacy issued statements: statement not settled",
				domain.Field{Key: "tenant_id", Value: st.tenantID},
				domain.Field{Key: "statement_number", Value: st.number},
				domain.Field{Key: "status", Value: status},
				domain.Field{Key: "error", Value: err.Error()})
			continue
		}
		logger.Warn("Legacy issued statements: statement settled by the review rules",
			domain.Field{Key: "tenant_id", Value: st.tenantID},
			domain.Field{Key: "statement_number", Value: st.number},
			domain.Field{Key: "status", Value: status})
	}
}
