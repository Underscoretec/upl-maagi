package services

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

type capturingMailer struct {
	sent []StatementEmail
	err  error
}

func (m *capturingMailer) SendStatementEmail(_ context.Context, msg StatementEmail) error {
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, msg)
	return nil
}

func deliveryFixture(t *testing.T) (*OwnerStatementService, *MockFinancialRepository, *capturingMailer, domain.ID, domain.ID) {
	t.Helper()
	svc, financialRepo, ownerRepo, _, _ := setupStatementService()
	tenantID, ownerID := domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, ownerID)
	mailer := &capturingMailer{}
	svc.SetStatementMailer(mailer)
	svc.statementPDFLoader = func(context.Context, *ownerDomain.OwnerStatement) ([]byte, error) {
		return []byte("%PDF-statement"), nil
	}
	return svc, financialRepo, mailer, tenantID, ownerID
}

func TestDeliverStatement_EmailsTheFinalizedStatementThenMarksItSent(t *testing.T) {
	ctx := context.Background()
	svc, financialRepo, mailer, tenantID, ownerID := deliveryFixture(t)
	actor := domain.NewID()
	stmt := seedDraftStatement(financialRepo, tenantID, ownerID)
	_, err := svc.OpenForReview(ctx, stmt.ID, tenantID, actor)
	require.NoError(t, err)
	_, err = svc.FinalizeStatement(ctx, stmt.ID, tenantID, actor)
	require.NoError(t, err)

	status, err := svc.DeliverStatement(ctx, StatementDeliveryRequest{TenantID: tenantID, StatementID: stmt.ID, DeliveredBy: actor})
	require.NoError(t, err)
	assert.Equal(t, "john.doe@example.com", status.Recipient, "sent to the owner's address")
	require.Len(t, mailer.sent, 1)
	got := mailer.sent[0]
	assert.Equal(t, []byte("%PDF-statement"), got.PDF)
	assert.Equal(t, stmt.StatementNumber+".pdf", got.Filename)
	assert.False(t, got.Preview)

	saved, err := financialRepo.GetStatementByID(ctx, tenantID, stmt.ID)
	require.NoError(t, err)
	assert.Equal(t, ownerDomain.OwnerStatementStatusSent, saved.Status)

	// Sending again resends; the statement stays sent.
	_, err = svc.DeliverStatement(ctx, StatementDeliveryRequest{TenantID: tenantID, StatementID: stmt.ID, DeliveredBy: actor})
	require.NoError(t, err)
	assert.Len(t, mailer.sent, 2)
}

func TestDeliverStatement_Refusals(t *testing.T) {
	ctx := context.Background()
	svc, financialRepo, mailer, tenantID, ownerID := deliveryFixture(t)
	draft := seedDraftStatement(financialRepo, tenantID, ownerID)

	_, err := svc.DeliverStatement(ctx, StatementDeliveryRequest{TenantID: tenantID, StatementID: draft.ID})
	assert.True(t, errors.Is(err, ErrStatementNotReadyToSend), "a draft is not sent: %v", err)
	assert.Empty(t, mailer.sent)

	actor := domain.NewID()
	_, _ = svc.OpenForReview(ctx, draft.ID, tenantID, actor)
	_, _ = svc.FinalizeStatement(ctx, draft.ID, tenantID, actor)

	mailer.err = errors.New("smtp down")
	_, err = svc.DeliverStatement(ctx, StatementDeliveryRequest{TenantID: tenantID, StatementID: draft.ID, DeliveredBy: actor})
	require.Error(t, err)
	saved, _ := financialRepo.GetStatementByID(ctx, tenantID, draft.ID)
	assert.Equal(t, ownerDomain.OwnerStatementStatusFinalized, saved.Status, "a failed email leaves the statement ready to send")

	svc.SetStatementMailer(nil)
	_, err = svc.DeliverStatement(ctx, StatementDeliveryRequest{TenantID: tenantID, StatementID: draft.ID, DeliveredBy: actor})
	assert.True(t, errors.Is(err, ErrStatementDeliveryUnavailable), "no mailer fails loud: %v", err)
}
