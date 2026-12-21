//go:build integration

package integration_tests

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialSvc "maagi/internal/modules/financial/application/services"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// Payout notices are recorded once per payout and channel, and only the agency sees its own.
func TestPayoutNoticeRepository_OncePerChannel(t *testing.T) {
	ctx := context.Background()
	tenantID, ownerID, actorID := sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID()
	dest := seedBankAccountDestination(t, tenantID, ownerID, actorID)
	defer cleanupDestination(t, tenantID, dest.ID)
	disb, err := buildDisbursementService(t).Create(ctx, financialSvc.CreateDisbursementRequest{
		PayeeType: "owner", PayeeID: ownerID, Amount: sharedDomain.Money{Amount: 517000, Currency: "XOF"},
		Method: "bank_transfer", DestinationID: &dest.ID,
	}, tenantID, actorID)
	require.NoError(t, err)
	defer cleanupDisbursement(t, tenantID, disb.ID)

	repo := financialRepos.NewPayoutNoticeRepository(sharedPilotPool)
	rec := financialSvc.PayoutNoticeRecord{TenantID: tenantID, OwnerID: ownerID, DisbursementID: disb.ID,
		Channel: "email", SentTo: "adjo@example.com", Text: "Versement de 517 000 F CFA effectué"}
	require.NoError(t, repo.RecordPayoutNotice(ctx, rec))
	require.NoError(t, repo.RecordPayoutNotice(ctx, rec), "a redelivered notice is ignored")
	require.NoError(t, repo.RecordPayoutNotice(ctx, financialSvc.PayoutNoticeRecord{TenantID: tenantID, OwnerID: ownerID,
		DisbursementID: disb.ID, Channel: "sms", SentTo: "+2250700000000", Text: "…", Failed: true, Error: "provider down"}))

	sent, err := repo.ListForDisbursement(ctx, tenantID, disb.ID)
	require.NoError(t, err)
	require.Len(t, sent, 2)
	byChannel := map[string]financialRepos.PayoutNoticeSent{}
	for _, s := range sent {
		byChannel[s.Channel] = s
	}
	assert.Equal(t, "sent", byChannel["email"].Status)
	assert.Equal(t, "failed", byChannel["sms"].Status)
	assert.Equal(t, "provider down", byChannel["sms"].Error)

	other, err := repo.ListForDisbursement(ctx, sharedDomain.NewID(), disb.ID)
	require.NoError(t, err)
	assert.Empty(t, other, "another agency sees nothing")
}
