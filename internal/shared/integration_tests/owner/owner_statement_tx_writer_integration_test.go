//go:build integration

package owner

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	repos "maagi/internal/modules/owner/infrastructure/repositories"
	shared "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// Exercises the Phase 3 tx_writer flip: OwnerStatementTxWriter now runs on the pgx
// pilot pool (InTenantTx) and flushes events via outbox.SaveEventCtx — the
// statement write + outbox row commit atomically in one pgx tx.

func newTxWriter(f *fixture) (*repos.OwnerStatementTxWriter, *repos.OwnerFinancialRepository) {
	repo := repos.NewOwnerFinancialRepository(f.pool)
	// OutboxStore's gorm handle is unused on the pgx path (SaveEventCtx routes to
	// SaveEventOnTx via the ambient pgx tx), so nil is fine here.
	tw := repos.NewOwnerStatementTxWriter(f.pool, repo, outbox.NewOutboxStorePgx(f.pool))
	return tw, repo
}

func countOutbox(t *testing.T, f *fixture, aggregateID shared.ID, eventType string) int {
	t.Helper()
	var n int
	err := database.RunInTenantTx(context.Background(), f.pool, f.tenA.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx,
				`SELECT COUNT(*) FROM messaging.event_outbox WHERE aggregate_id=$1 AND event_type=$2`,
				aggregateID.String(), eventType).Scan(&n)
		})
	require.NoError(t, err)
	return n
}

func TestStatementTxWriter_UpdateWithEvents(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Tx", "Owner", "", "tx@test.local", "")
	ctx := ctxFor(f.tenA)
	tw, repo := newTxWriter(f)

	stmt := newStatement(f, ownerID)
	require.NoError(t, repo.CreateStatementCtx(ctx, stmt))

	// Mutate + attach a domain event, then persist atomically.
	stmt.AmountDue = money(t, 4200)
	stmt.AddEvent(ownerDomain.NewOwnerStatementIssuedEvent(
		stmt.ID, ownerID, f.tenA, shared.NewID(),
		stmt.StatementNumber, stmt.StatementType, stmt.Period,
		money(t, 5000), money(t, 800), money(t, 500), money(t, 4200), money(t, 4200),
		time.Now().UTC(), time.Now().UTC().Add(24*time.Hour),
	))

	require.NoError(t, tw.UpdateStatementWithEvents(ctx, stmt))

	// statement update persisted
	_, amountDue, _, _ := readStatementMoney(t, f, stmt.ID)
	assert.Equal(t, stmt.AmountDue.Amount, amountDue.Amount)
	// outbox row written atomically
	assert.Equal(t, 1, countOutbox(t, f, stmt.ID, ownerDomain.OwnerStatementIssuedEventType))
	// events cleared on success
	assert.Empty(t, stmt.GetEvents())
}

func TestStatementTxWriter_UpdateDocumentPathBackground(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Doc", "Owner", "", "doc@test.local", "")
	ctx := ctxFor(f.tenA)
	tw, repo := newTxWriter(f)

	stmt := newStatement(f, ownerID)
	require.NoError(t, repo.CreateStatementCtx(ctx, stmt))

	require.NoError(t, tw.UpdateDocumentPathBackground(context.Background(), f.tenA, stmt.ID, "s3://docs/stmt.pdf"))

	var path string
	require.NoError(t, database.RunInTenantTx(context.Background(), f.pool, f.tenA.String(), "app_user",
		func(ctx context.Context, tx pgx.Tx) error {
			return tx.QueryRow(ctx, `SELECT document_path FROM owner.owner_statements WHERE id=$1`, stmt.ID.String()).Scan(&path)
		}))
	assert.Equal(t, "s3://docs/stmt.pdf", path)
}

func TestStatementTxWriter_PersistSupersede(t *testing.T) {
	f := newFixture(t)
	seedTenant(t, f, f.tenA)
	ownerID := seedOwner(t, f, f.tenA, "Sup", "Owner", "", "sup@test.local", "")
	ctx := ctxFor(f.tenA)
	tw, repo := newTxWriter(f)

	original := newStatement(f, ownerID)
	require.NoError(t, repo.CreateStatementCtx(ctx, original))

	revision := newStatement(f, ownerID)
	original.Notes = "superseded"

	require.NoError(t, tw.PersistSupersede(ctx, original, revision))

	// both persisted (original updated + revision created)
	_, _, _, origNumber := readStatementMoney(t, f, original.ID)
	assert.Equal(t, original.StatementNumber, origNumber)
	_, _, _, revNumber := readStatementMoney(t, f, revision.ID)
	assert.Equal(t, revision.StatementNumber, revNumber)
}
