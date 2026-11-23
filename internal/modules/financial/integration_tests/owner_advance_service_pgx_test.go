//go:build integration

package integration_tests

// Integration tests for the Bundle 5b-3 pgx flip of OwnerAdvanceService's
// self-contained (Tier-A) write methods: Request (Create), Approve and Reject
// (existing pgx read → mutate → UpdateOnTx). These drive a real write through
// database.RunInTenantTx over the package-shared pilot pool and read the
// persisted row back through the pgx read path, plus a NOT-FOUND guard that
// exercises the writer's rows == 0 → advance_not_found_or_stale contract.
//
// Run with: make test-integration

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// countingEventBus records how many times Publish was called so the Bundle 5b-3
// Request path — which still publishes via the event bus (no outbox) outside the
// pgx tx — can be asserted.
type countingEventBus struct {
	published int
}

func (b *countingEventBus) Publish(_ context.Context, _ sharedDomain.DomainEvent) error {
	b.published++
	return nil
}
func (b *countingEventBus) Subscribe(_ string, _ sharedDomain.EventHandler) error { return nil }
func (b *countingEventBus) Close() error                                          { return nil }

// buildOwnerAdvanceServicePgx wires an OwnerAdvanceService for the pgx write
// path (Bundle 5b-3): the concrete repo is built over sharedPilotPool and wired
// as the OwnerAdvancePgxWriter, and the service is given the same pool via
// WithPilotPool. Both are mandatory to reach a successful write after the flip.
func buildOwnerAdvanceServicePgx(t *testing.T, db *sql.DB, bus sharedDomain.EventBus) (*financialSvc.OwnerAdvanceService, financialDomain.OwnerAdvanceRepository) {
	t.Helper()
	advanceRepo := financialRepos.NewOwnerAdvanceRepository(sharedPilotPool)
	recoupRepo := financialRepos.NewAdvanceRecoupmentEntryRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)

	svc := financialSvc.NewOwnerAdvanceService(
		advanceRepo,
		recoupRepo,
		ownerAcctRepo,
		agencyAcctRepo,
		ledgerRepo,
		bus,
		&noopLogger{},
		outbox.NewOutboxStorePgx(sharedPilotPool),
	)
	writer, ok := advanceRepo.(financialSvc.OwnerAdvancePgxWriter)
	require.True(t, ok, "OwnerAdvanceRepository must implement OwnerAdvancePgxWriter")
	svc.WithOwnerAdvancePgxWriter(writer).WithTxManager(database.NewPgxTxManager(sharedPilotPool))
	return svc, advanceRepo
}

func newAdvanceRequest(ownerID sharedDomain.ID) financialSvc.CreateOwnerAdvanceRequest {
	return financialSvc.CreateOwnerAdvanceRequest{
		OwnerID:         ownerID,
		PrincipalAmount: sharedDomain.NewMoneyFromMinorUnits(250_000, "XOF"),
		RecoupmentMode:  financialDomain.RecoupmentFull,
		Reason:          "Owner advance for urgent roof repair works",
	}
}

// TestOwnerAdvance_PgxFlip_Request proves Request persists a requested advance
// through the pgx write path and still publishes the domain event via the bus.
func TestOwnerAdvance_PgxFlip_Request(t *testing.T) {
	db := openTransactionTestDB(t)
	bus := &countingEventBus{}
	svc, repo := buildOwnerAdvanceServicePgx(t, db, bus)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	ownerID := sharedDomain.NewID()

	req := newAdvanceRequest(ownerID)
	adv, err := svc.Request(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, adv)
	defer dbExec(db, "DELETE FROM financial.owner_advances WHERE id = ?", adv.ID.String())

	// Read the row back through the pgx read path (tenant-scoped ctx).
	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adv.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)

	assert.Equal(t, financialDomain.AdvanceRequested, row.Status)
	assert.Equal(t, ownerID, row.OwnerID)
	assert.Equal(t, "XOF", row.Currency)
	assert.Equal(t, int64(250_000), row.PrincipalAmount.Amount)
	assert.Equal(t, int64(250_000), row.OutstandingAmount.Amount, "outstanding starts equal to principal")
	assert.Equal(t, financialDomain.RecoupmentFull, row.RecoupmentMode)
	assert.Equal(t, req.Reason, row.Reason)
	assert.Equal(t, actorID, row.CreatedBy)

	assert.Equal(t, 1, bus.published, "Request must publish exactly one domain event via the event bus")
}

// TestOwnerAdvance_PgxFlip_Approve proves the read-modify-write Approve flow
// persists the approved status + approver through the pgx write path.
func TestOwnerAdvance_PgxFlip_Approve(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAdvanceServicePgx(t, db, &countingEventBus{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()

	adv, err := svc.Request(context.Background(), newAdvanceRequest(sharedDomain.NewID()), tenantID, actorID)
	require.NoError(t, err)
	defer dbExec(db, "DELETE FROM financial.owner_advances WHERE id = ?", adv.ID.String())

	approved, err := svc.Approve(context.Background(), adv.ID, tenantID, approverID)
	require.NoError(t, err)
	require.NotNil(t, approved)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adv.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceApproved, row.Status)
	require.NotNil(t, row.ApprovedBy)
	assert.Equal(t, approverID, *row.ApprovedBy)
	require.NotNil(t, row.ApprovedAt)
	assert.Equal(t, approverID, row.UpdatedBy)
}

// TestOwnerAdvance_PgxFlip_Reject proves the read-modify-write Reject flow
// persists the rejected status through the pgx write path.
func TestOwnerAdvance_PgxFlip_Reject(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildOwnerAdvanceServicePgx(t, db, &countingEventBus{})

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	rejecterID := sharedDomain.NewID()

	adv, err := svc.Request(context.Background(), newAdvanceRequest(sharedDomain.NewID()), tenantID, actorID)
	require.NoError(t, err)
	defer dbExec(db, "DELETE FROM financial.owner_advances WHERE id = ?", adv.ID.String())

	rejected, err := svc.Reject(context.Background(), adv.ID,
		financialSvc.RejectOwnerAdvanceRequest{Reason: "Insufficient cash reserves"},
		tenantID, rejecterID)
	require.NoError(t, err)
	require.NotNil(t, rejected)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adv.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdvanceRejected, row.Status)
	assert.Equal(t, rejecterID, row.UpdatedBy)
}

// TestOwnerAdvance_PgxFlip_UpdateCtx_NotFound proves the writer's UpdateCtx
// returns advance_not_found_or_stale (rows == 0) when the row does not exist for
// the tenant — the contract the flipped Approve/Reject paths rely on. UpdateCtx
// opens its own tenant-scoped tx over the pilot pool (via database.InTenantTx).
func TestOwnerAdvance_PgxFlip_UpdateCtx_NotFound(t *testing.T) {
	db := openTransactionTestDB(t)
	_, repo := buildOwnerAdvanceServicePgx(t, db, &countingEventBus{})
	writer, ok := repo.(financialSvc.OwnerAdvancePgxWriter)
	require.True(t, ok)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Build a valid aggregate in memory but never persist it.
	adv, err := financialDomain.NewOwnerAdvance(
		sharedDomain.NewID(), nil,
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		nil, financialDomain.RecoupmentFull, nil, nil,
		"Advance that was never persisted to the database",
		"", nil, tenantID, actorID,
	)
	require.NoError(t, err)

	err = writer.UpdateCtx(context.Background(), adv)
	require.Error(t, err)
	var domErr *sharedDomain.DomainError
	require.True(t, errors.As(err, &domErr), "expected a *sharedDomain.DomainError, got %T", err)
	assert.Equal(t, "advance_not_found_or_stale", domErr.Type)
}
