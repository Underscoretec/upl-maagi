//go:build integration

package integration_tests

// Integration tests for the Bundle 5b-3 pgx flip of LedgerAdjustmentService's
// self-contained (Tier-A) write methods: Create (CreateOnTx) and the
// read-modify-write lifecycle methods Update / AttachDocument / Submit /
// Approve / SecondApprove / Reject (existing pgx read → mutate → UpdateOnTx).
// These drive a real write through database.RunInTenantTx over the
// package-shared pilot pool and read the persisted row back through the pgx
// read path, plus a NOT-FOUND guard for the writer's rows == 0 →
// ledger_adjustment_not_found_or_stale contract.
//
// Post / Reverse (dual-account + ledger entries + projector) stay on GORM and
// are covered separately by wave5_ledger_adjustment_alt_b_test.go.
//
// Run with: make test-integration

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/outbox"
)

// buildLedgerAdjustmentServicePgx wires a LedgerAdjustmentService for the pgx
// write path (Bundle 5b-3): the concrete repo is built over sharedPilotPool and
// wired as the LedgerAdjustmentPgxWriter, and the service is given the same pool
// via WithPilotPool. Both are mandatory to reach a successful write after the flip.
func buildLedgerAdjustmentServicePgx(t *testing.T, db *sql.DB) (*financialSvc.LedgerAdjustmentService, financialDomain.LedgerAdjustmentRepository) {
	t.Helper()
	adjRepo := financialRepos.NewLedgerAdjustmentRepository(sharedPilotPool)
	ledgerRepo := financialRepos.NewLedgerRepository(sharedPilotPool)
	renterAcctRepo := financialRepos.NewRenterAccountRepository(sharedPilotPool)
	ownerAcctRepo := financialRepos.NewOwnerAccountRepository(sharedPilotPool)
	agencyAcctRepo := financialRepos.NewAgencyAccountRepository(sharedPilotPool)
	vendorAcctRepo := financialRepos.NewVendorAccountRepository(sharedPilotPool)

	svc := financialSvc.NewLedgerAdjustmentService(
		adjRepo,
		ledgerRepo,
		renterAcctRepo,
		ownerAcctRepo,
		agencyAcctRepo,
		vendorAcctRepo,
		&noopEventBus{},
		&noopLogger{},
		outbox.NewOutboxStorePgx(sharedPilotPool),
	)
	svc.WithTxManager(database.NewPgxTxManager(sharedPilotPool)).
		WithLedgerAdjustmentPgxWriter(adjRepo.(*financialRepos.LedgerAdjustmentRepository)).
		WithLedgerPgxWriter(ledgerRepo.(*financialRepos.LedgerRepository)).
		WithRenterAccountPgxWriter(renterAcctRepo.(*financialRepos.RenterAccountRepository)).
		WithOwnerAccountPgxWriter(ownerAcctRepo.(*financialRepos.OwnerAccountRepository)).
		WithAgencyAccountPgxWriter(agencyAcctRepo.(*financialRepos.AgencyAccountRepository)).
		WithVendorAccountPgxWriter(vendorAcctRepo.(*financialRepos.VendorAccountRepository))
	return svc, adjRepo
}

func newAdjustmentRequest() financialSvc.CreateLedgerAdjustmentRequest {
	counterID := sharedDomain.NewID()
	counterType := "agency"
	return financialSvc.CreateLedgerAdjustmentRequest{
		TargetAccountID:         sharedDomain.NewID(),
		TargetAccountType:       "owner",
		CounterpartyAccountID:   &counterID,
		CounterpartyAccountType: &counterType,
		Amount:                  sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		EntryType:               string(financialDomain.LedgerEntryTypeCredit),
		Description:             "Correction for data entry error 2024",
		Reason:                  string(financialDomain.AdjustmentReasonDataEntryError),
	}
}

// TestLedgerAdjustment_PgxFlip_Create proves Create persists a draft adjustment
// with the full field set through the pgx write path.
func TestLedgerAdjustment_PgxFlip_Create(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildLedgerAdjustmentServicePgx(t, db)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	req := newAdjustmentRequest()

	adj, err := svc.Create(context.Background(), req, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, adj)
	defer dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID.String())

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adj.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row)

	assert.Equal(t, financialDomain.AdjustmentStatusDraft, row.Status)
	assert.Equal(t, req.TargetAccountID, row.TargetAccountID)
	assert.Equal(t, "owner", row.TargetAccountType)
	assert.Equal(t, int64(100_000), row.Amount.Amount)
	assert.Equal(t, financialDomain.LedgerEntryTypeCredit, row.EntryType)
	assert.Equal(t, req.Description, row.Description)
	assert.Equal(t, financialDomain.AdjustmentReasonDataEntryError, row.Reason)
	require.NotNil(t, row.CounterpartyAccountID)
	assert.Equal(t, *req.CounterpartyAccountID, *row.CounterpartyAccountID)
	assert.Equal(t, actorID, row.CreatedBy)
}

// TestLedgerAdjustment_PgxFlip_Update proves the read-modify-write Update flow
// persists the new description + amount through the pgx write path.
func TestLedgerAdjustment_PgxFlip_Update(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildLedgerAdjustmentServicePgx(t, db)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	adj, err := svc.Create(context.Background(), newAdjustmentRequest(), tenantID, actorID)
	require.NoError(t, err)
	defer dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID.String())

	newDesc := "Updated correction description for audit"
	newAmount := sharedDomain.NewMoneyFromMinorUnits(175_000, "XOF")
	updated, err := svc.Update(context.Background(), adj.ID, financialSvc.UpdateLedgerAdjustmentRequest{
		Description: &newDesc,
		Amount:      &newAmount,
	}, tenantID, actorID)
	require.NoError(t, err)
	require.NotNil(t, updated)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adj.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, newDesc, row.Description)
	assert.Equal(t, int64(175_000), row.Amount.Amount)
	assert.Equal(t, actorID, row.UpdatedBy)
}

// TestLedgerAdjustment_PgxFlip_AttachDocument proves AttachDocument persists the
// appended supporting-document ID through the pgx write path.
func TestLedgerAdjustment_PgxFlip_AttachDocument(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildLedgerAdjustmentServicePgx(t, db)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	adj, err := svc.Create(context.Background(), newAdjustmentRequest(), tenantID, actorID)
	require.NoError(t, err)
	defer dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID.String())

	docID := sharedDomain.NewID()
	_, err = svc.AttachDocument(context.Background(), adj.ID, docID, tenantID, actorID)
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adj.ID, tenantID)
	require.NoError(t, err)
	require.Len(t, row.SupportingDocumentIDs, 1)
	assert.Equal(t, docID, row.SupportingDocumentIDs[0])
}

// TestLedgerAdjustment_PgxFlip_SubmitApproveSecondApprove drives the full
// approval lifecycle through the flipped pgx write path and reads the persisted
// status back at each stage.
func TestLedgerAdjustment_PgxFlip_SubmitApproveSecondApprove(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildLedgerAdjustmentServicePgx(t, db)
	readCtx := func(tid sharedDomain.ID) context.Context {
		return database.ContextWithTenant(context.Background(), tid.String())
	}

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	approverID := sharedDomain.NewID()
	secondApproverID := sharedDomain.NewID()

	adj, err := svc.Create(context.Background(), newAdjustmentRequest(), tenantID, actorID)
	require.NoError(t, err)
	defer dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID.String())

	// A supporting document is required before Submit.
	_, err = svc.AttachDocument(context.Background(), adj.ID, sharedDomain.NewID(), tenantID, actorID)
	require.NoError(t, err)

	// Submit → pending_approval.
	_, err = svc.Submit(context.Background(), adj.ID, tenantID, actorID)
	require.NoError(t, err)
	row, err := repo.GetByID(readCtx(tenantID), adj.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdjustmentStatusPendingApproval, row.Status)

	// First approve → approved.
	_, err = svc.Approve(context.Background(), adj.ID, tenantID, approverID)
	require.NoError(t, err)
	row, err = repo.GetByID(readCtx(tenantID), adj.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdjustmentStatusApproved, row.Status)
	require.NotNil(t, row.ApprovedBy)
	assert.Equal(t, approverID, *row.ApprovedBy)

	// Second approve → second approver recorded.
	_, err = svc.SecondApprove(context.Background(), adj.ID, tenantID, secondApproverID)
	require.NoError(t, err)
	row, err = repo.GetByID(readCtx(tenantID), adj.ID, tenantID)
	require.NoError(t, err)
	require.NotNil(t, row.SecondApproverID)
	assert.Equal(t, secondApproverID, *row.SecondApproverID)
	assert.Equal(t, secondApproverID, row.UpdatedBy)
}

// TestLedgerAdjustment_PgxFlip_Reject proves the read-modify-write Reject flow
// persists the rejected status through the pgx write path.
func TestLedgerAdjustment_PgxFlip_Reject(t *testing.T) {
	db := openTransactionTestDB(t)
	svc, repo := buildLedgerAdjustmentServicePgx(t, db)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()
	rejecterID := sharedDomain.NewID()

	adj, err := svc.Create(context.Background(), newAdjustmentRequest(), tenantID, actorID)
	require.NoError(t, err)
	defer dbExec(db, "DELETE FROM financial.ledger_adjustments WHERE id = ?", adj.ID.String())

	_, err = svc.AttachDocument(context.Background(), adj.ID, sharedDomain.NewID(), tenantID, actorID)
	require.NoError(t, err)
	_, err = svc.Submit(context.Background(), adj.ID, tenantID, actorID)
	require.NoError(t, err)

	_, err = svc.Reject(context.Background(), adj.ID,
		financialSvc.RejectLedgerAdjustmentRequest{Reason: "Duplicate entry found in records"},
		tenantID, rejecterID)
	require.NoError(t, err)

	readCtx := database.ContextWithTenant(context.Background(), tenantID.String())
	row, err := repo.GetByID(readCtx, adj.ID, tenantID)
	require.NoError(t, err)
	assert.Equal(t, financialDomain.AdjustmentStatusRejected, row.Status)
	assert.Equal(t, rejecterID, row.UpdatedBy)
}

// TestLedgerAdjustment_PgxFlip_UpdateOnTx_NotFound proves the writer's UpdateOnTx
// returns ledger_adjustment_not_found_or_stale (rows == 0) when the row does not
// exist for the tenant — the contract the flipped read-modify-write paths rely on.
func TestLedgerAdjustment_PgxFlip_UpdateOnTx_NotFound(t *testing.T) {
	db := openTransactionTestDB(t)
	_, repo := buildLedgerAdjustmentServicePgx(t, db)
	writer, ok := repo.(*financialRepos.LedgerAdjustmentRepository)
	require.True(t, ok)

	tenantID := sharedDomain.NewID()
	actorID := sharedDomain.NewID()

	// Build a valid aggregate in memory but never persist it.
	adj, err := financialDomain.NewLedgerAdjustment(
		tenantID, actorID, sharedDomain.NewID(), "owner",
		sharedDomain.NewMoneyFromMinorUnits(100_000, "XOF"),
		financialDomain.LedgerEntryTypeCredit,
		"Adjustment that was never persisted to the DB",
		financialDomain.AdjustmentReasonDataEntryError,
	)
	require.NoError(t, err)

	err = database.RunInTenantTx(context.Background(), sharedPilotPool, tenantID.String(), "", func(txCtx context.Context, tx pgx.Tx) error {
		return writer.UpdateOnTx(txCtx, tx, adj)
	})
	require.Error(t, err)
	var domErr *sharedDomain.DomainError
	require.True(t, errors.As(err, &domErr), "expected a *sharedDomain.DomainError, got %T", err)
	assert.Equal(t, "ledger_adjustment_not_found_or_stale", domErr.Type)
}
