package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

func TestStatementMonth_ListsEveryActiveOwnerAndSendsOnlyReadyStatements(t *testing.T) {
	ctx := context.Background()
	svc, repo, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	ready, held, none := domain.NewID(), domain.NewID(), domain.NewID()
	for _, id := range []domain.ID{ready, held, none} {
		o := createTestOwner(ownerRepo, tenantID, id)
		if id == ready {
			code := "P-AB12C"
			o.OwnerCode = &code
		}
	}
	svc.SetReviewRules(fixedRules{DefaultReviewRules}, fakeAttention{})
	mailer := &capturingMailer{}
	svc.SetStatementMailer(mailer)
	svc.statementPDFLoader = func(context.Context, *ownerDomain.OwnerStatement) ([]byte, error) { return []byte("%PDF"), nil }

	actor := domain.NewID()
	_, err := svc.SettleGeneratedStatement(ctx, seedStatementWithNet(repo, tenantID, ready, 450_000), actor)
	require.NoError(t, err)
	_, err = svc.SettleGeneratedStatement(ctx, seedStatementWithNet(repo, tenantID, held, -1), actor)
	require.NoError(t, err)

	overview, err := svc.StatementMonth(ctx, tenantID, "2026-04")
	require.NoError(t, err)
	require.Len(t, overview.Owners, 3, "every active owner, with or without a statement")
	byOwner := map[string]OwnerMonthRow{}
	for _, row := range overview.Owners {
		byOwner[row.OwnerID] = row
	}
	assert.Nil(t, byOwner[none.String()].Statement)
	assert.Equal(t, "P-AB12C", byOwner[ready.String()].OwnerCode, "the owner's code, to show and search by")
	assert.Empty(t, byOwner[none.String()].OwnerCode)
	assert.Equal(t, string(ownerDomain.OwnerStatementStatusFinalized), byOwner[ready.String()].Statement.Status)
	heldRow := byOwner[held.String()].Statement
	assert.Equal(t, string(ownerDomain.OwnerStatementStatusPendingReview), heldRow.Status)
	assert.Equal(t, ReviewReasonOwnerOwes, heldRow.ReviewReasons[0].Code)

	run, err := svc.SendReadyStatements(ctx, tenantID, "2026-04", actor)
	require.NoError(t, err)
	assert.Equal(t, StatementSendRun{Sent: 1}, run, "only the ready statement goes out")
	require.Len(t, mailer.sent, 1)

	_, err = svc.StatementMonth(ctx, tenantID, "April")
	assert.ErrorIs(t, err, ErrStatementMonthInvalid)
}

func TestStatementMonth_RowCarriesSalutationOfAPersonOnly(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerRepo, _, _ := setupStatementService()
	tenantID := domain.NewID()
	person, represented, untitled := domain.NewID(), domain.NewID(), domain.NewID()
	createTestOwner(ownerRepo, tenantID, person).Salutation = "mr"
	company := createTestOwner(ownerRepo, tenantID, represented)
	company.OwnerType = string(ownerDomain.OwnerTypeCompany)
	company.CompanyName = "SCI Kncig"
	company.Salutation = "mrs" // a represented owner's title is not printed on its name
	createTestOwner(ownerRepo, tenantID, untitled)

	overview, err := svc.StatementMonth(ctx, tenantID, "2026-04")
	require.NoError(t, err)
	byOwner := map[string]OwnerMonthRow{}
	for _, row := range overview.Owners {
		byOwner[row.OwnerID] = row
	}
	assert.Equal(t, "mr", byOwner[person.String()].Salutation)
	assert.Empty(t, byOwner[represented.String()].Salutation)
	assert.Empty(t, byOwner[untitled.String()].Salutation)
}
