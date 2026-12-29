package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeAuthorizationRepo struct {
	rows map[sharedDomain.ID]*domain.TaxAuthorization
}

func (f *fakeAuthorizationRepo) Insert(_ context.Context, a *domain.TaxAuthorization) error {
	for _, ex := range f.rows {
		if ex.TaxpayerProfileID == a.TaxpayerProfileID && ex.Live() {
			return domain.NewFiscalError(domain.ErrCodeAuthorizationExists, "exists")
		}
	}
	if f.rows == nil {
		f.rows = map[sharedDomain.ID]*domain.TaxAuthorization{}
	}
	cp := *a
	f.rows[a.ID] = &cp
	return nil
}
func (f *fakeAuthorizationRepo) Get(_ context.Context, _, id sharedDomain.ID) (*domain.TaxAuthorization, error) {
	if a, ok := f.rows[id]; ok {
		cp := *a
		return &cp, nil
	}
	return nil, nil
}
func (f *fakeAuthorizationRepo) Live(_ context.Context, _, profileID sharedDomain.ID) (*domain.TaxAuthorization, error) {
	for _, a := range f.rows {
		if a.TaxpayerProfileID == profileID && a.Live() {
			cp := *a
			return &cp, nil
		}
	}
	return nil, nil
}
func (f *fakeAuthorizationRepo) List(_ context.Context, _ sharedDomain.ID, profileID, ownerID *sharedDomain.ID) ([]domain.TaxAuthorization, error) {
	var out []domain.TaxAuthorization
	for _, a := range f.rows {
		if (profileID == nil || a.TaxpayerProfileID == *profileID) && (ownerID == nil || a.OwnerID == *ownerID) {
			out = append(out, *a)
		}
	}
	return out, nil
}
func (f *fakeAuthorizationRepo) UpdateStatus(_ context.Context, a *domain.TaxAuthorization) error {
	cp := *a
	f.rows[a.ID] = &cp
	return nil
}

type fakeDocNotifier struct{ sent []string }

func (n *fakeDocNotifier) NotifyAuthorizationProposed(_ context.Context, _, id sharedDomain.ID) error {
	n.sent = append(n.sent, "authorization:"+id.String())
	return nil
}

func (n *fakeDocNotifier) NotifyDocumentRequest(_ context.Context, _, requestID sharedDomain.ID, reminder bool) error {
	kind := "request"
	if reminder {
		kind = "reminder"
	}
	n.sent = append(n.sent, kind+":"+requestID.String())
	return nil
}

func ownerTestService(now time.Time) (*TaxDocumentService, *fakeDocumentRepo, *fakeAuthorizationRepo, *fakeDocNotifier) {
	repo := &fakeDocumentRepo{facts: documentFacts()}
	auths := &fakeAuthorizationRepo{}
	notifier := &fakeDocNotifier{}
	svc := NewTaxDocumentService(repo, ciKinds, passTx{}).WithAuthorizations(auths).WithOwnerRequests(notifier, nil)
	svc.now = func() time.Time { return now }
	return svc, repo, auths, notifier
}

func TestTaxAuthorization_CoversApprovedKindsInItsDates(t *testing.T) {
	kinds, err := domain.NormalizeAuthorizationKinds([]string{"receipt", " Notice ", "receipt"})
	require.NoError(t, err)
	assert.Equal(t, []string{"notice", "receipt"}, kinds)
	_, err = domain.NormalizeAuthorizationKinds([]string{"passport"})
	assert.ErrorContains(t, err, domain.ErrCodeAuthorizationInvalidKinds)
	_, err = domain.NormalizeAuthorizationKinds(nil)
	assert.ErrorContains(t, err, domain.ErrCodeAuthorizationInvalidKinds)

	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	a := &domain.TaxAuthorization{Kinds: kinds, Status: domain.AuthorizationProposed, ValidFrom: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), ValidTo: &end}
	day := time.Date(2026, 6, 1, 15, 0, 0, 0, time.UTC)
	assert.False(t, a.Covers("notice", day), "proposed, not approved yet")
	require.NoError(t, a.Approve(sharedDomain.NewID(), "203.0.113.9", day))
	assert.True(t, a.Covers("notice", day))
	assert.False(t, a.Covers("statement", day), "kind not ticked")
	assert.False(t, a.Covers("notice", time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)), "after its end")
	assert.ErrorContains(t, a.Approve(sharedDomain.NewID(), "", day), domain.ErrCodeAuthorizationNotProposed)
	require.NoError(t, a.Revoke(sharedDomain.NewID(), day))
	assert.False(t, a.Covers("notice", day))
	assert.ErrorContains(t, a.Revoke(sharedDomain.NewID(), day), domain.ErrCodeAuthorizationRevoked)
}

func TestTaxDocumentService_TaxOfficeNeedsTheOwnersAuthorization(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, repo, _, _ := ownerTestService(now)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	f := repo.facts
	statement := domain.StatementDocumentKey(2025)
	notice := domain.NoticeDocumentKey(f.Dossiers[1].DossierID)

	_, err := svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_at_office", Keys: []string{statement}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeDocumentAuthorizationRequired, "no authorization")

	// From the contract: approved at once, from the day it was signed; statements and receipts only.
	_, err = svc.CreateAuthorization(ctx, tenant, AuthorizationRequest{TaxpayerProfileID: f.ProfileID, Kinds: []string{"statement"}, Source: "contract"}, user)
	assert.ErrorContains(t, err, domain.ErrCodeAuthorizationInvalidDates, "the contract's signing date is required")
	signed := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	a, err := svc.CreateAuthorization(ctx, tenant, AuthorizationRequest{TaxpayerProfileID: f.ProfileID, Kinds: []string{"statement", "receipt"},
		Source: "contract", ContractSignedOn: &signed}, user)
	require.NoError(t, err)
	assert.Equal(t, domain.AuthorizationApproved, a.Status)
	assert.Equal(t, signed, a.ValidFrom)
	_, err = svc.CreateAuthorization(ctx, tenant, AuthorizationRequest{TaxpayerProfileID: f.ProfileID, Kinds: []string{"notice"}, Source: "owner_portal"}, user)
	assert.ErrorContains(t, err, domain.ErrCodeAuthorizationExists, "one live authorization per taxpayer")

	res, err := svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_at_office", Keys: []string{statement}}, user)
	require.NoError(t, err)
	require.NotNil(t, res.Authorization)
	assert.Equal(t, a.ID, res.Authorization.ID)
	_, err = svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_at_office", Keys: []string{notice}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeDocumentAuthorizationRequired, "notices are not covered")

	_, err = svc.RevokeAuthorization(ctx, tenant, a.ID, user)
	require.NoError(t, err)
	_, err = svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_at_office", Keys: []string{domain.StatementDocumentKey(2026) + "x"}}, user)
	assert.ErrorContains(t, err, domain.ErrCodeDocumentUnknown)
}

func TestTaxDocumentService_OwnerRequestAnswerSendBackAndReminder(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, repo, auths, notifier := ownerTestService(now)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	f := repo.facts
	receipt := domain.ReceiptDocumentKey("owner", f.Receipts[1].PaymentKey)
	statement := domain.StatementDocumentKey(2025)

	_, err := svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "send_back", Keys: []string{receipt}, Reason: "x"}, user)
	assert.ErrorContains(t, err, domain.ErrCodeDocumentNotAnswered, "nothing to send back yet")

	_, err = svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_from_owner", Keys: []string{receipt, statement}, Note: "Thanks"}, user)
	require.NoError(t, err, "asking the owner needs no authorization")
	require.Len(t, repo.requests, 1)
	reqID := repo.requests[0].ID
	assert.Equal(t, []string{"request:" + reqID.String()}, notifier.sent, "one message per request")

	// The owner portal: the two documents asked for.
	mine, err := svc.MyDocuments(ctx, tenant, f.OwnerID)
	require.NoError(t, err)
	require.Len(t, mine.Taxpayers, 1)
	assert.Len(t, mine.Taxpayers[0].Requested, 2)
	assert.NotEmpty(t, mine.Taxpayers[0].Held, "the documents the agency holds with their file")
	for _, d := range mine.Taxpayers[0].Held {
		assert.False(t, d.FileMissing)
	}

	file := sharedDomain.NewID()
	_, err = svc.AnswerMyDocument(ctx, tenant, sharedDomain.NewID(), OwnerAnswerRequest{TaxpayerProfileID: f.ProfileID, Key: receipt, Action: "upload", FileID: &file})
	assert.ErrorContains(t, err, domain.ErrCodeDocumentUnknown, "another owner cannot answer")
	_, err = svc.AnswerMyDocument(ctx, tenant, f.OwnerID, OwnerAnswerRequest{TaxpayerProfileID: f.ProfileID, Key: receipt, Action: "upload"})
	assert.ErrorContains(t, err, domain.ErrCodeCertificateFileRequired)
	_, err = svc.AnswerMyDocument(ctx, tenant, f.OwnerID, OwnerAnswerRequest{TaxpayerProfileID: f.ProfileID, Key: receipt, Action: "upload", FileID: &file})
	require.NoError(t, err)
	_, err = svc.AnswerMyDocument(ctx, tenant, f.OwnerID, OwnerAnswerRequest{TaxpayerProfileID: f.ProfileID, Key: statement, Action: "not_held"})
	assert.ErrorContains(t, err, domain.ErrCodeDocumentReasonRequired)

	docs, err := svc.Documents(ctx, tenant, f.ProfileID, 0)
	require.NoError(t, err)
	byKey := map[string]TaxDocumentResponse{}
	for _, d := range docs.Documents {
		byKey[d.Key] = d
	}
	assert.Equal(t, domain.DocumentReceived, byKey[receipt].Status)
	require.NotNil(t, byKey[receipt].OwnerFileID)
	assert.Equal(t, file, *byKey[receipt].OwnerFileID)

	// The tasks: one waiting (the statement), one to check (the receipt). The owner is named with their title.
	repo.facts.OwnerSalutation = "mr"
	tasks := NewTaxTaskService(nil, nil).WithDocuments(repo)
	tasks.now = func() time.Time { return now }
	specs, err := tasks.ownerDocumentTasks(ctx, tenant, now)
	require.NoError(t, err)
	got := map[string]int{}
	for _, s := range specs {
		got[s.Kind] = s.Params["document_count"].(int)
		assert.Equal(t, "mr", s.Params["owner_salutation"])
		assert.Contains(t, s.Title, "Mr Owner A")
	}
	assert.Equal(t, map[string]int{TaxTaskDocumentsFromOwner: 1, TaxTaskDocumentsToCheck: 1}, got)

	// Sent back: requested again with the reason, the owner's file dropped.
	res, err := svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "send_back", Keys: []string{receipt}, Reason: "unreadable"}, user)
	require.NoError(t, err)
	for _, d := range res.Documents {
		if d.Key == receipt {
			assert.Equal(t, domain.DocumentRequested, d.Status)
			assert.Equal(t, "unreadable", d.Reason)
			assert.Nil(t, d.OwnerFileID)
			assert.Equal(t, reqID, *d.RequestID, "still the same request")
		}
	}

	// Reminder: not before 7 days, then once.
	require.NoError(t, svc.RemindOwners(ctx, tenant))
	assert.Len(t, notifier.sent, 1)
	svc.now = func() time.Time { return now.Add(OwnerReminderAfter + time.Hour) }
	require.NoError(t, svc.RemindOwners(ctx, tenant))
	require.NoError(t, svc.RemindOwners(ctx, tenant))
	assert.Equal(t, []string{"request:" + reqID.String(), "reminder:" + reqID.String()}, notifier.sent)

	// The owner approves a proposed authorization in the portal; proposing it sends them the approval request.
	a, err := svc.CreateAuthorization(ctx, tenant, AuthorizationRequest{TaxpayerProfileID: f.ProfileID, Kinds: []string{"notice"}, Source: "owner_portal"}, user)
	require.NoError(t, err)
	assert.Equal(t, domain.AuthorizationProposed, a.Status)
	assert.Equal(t, "authorization:"+a.ID.String(), notifier.sent[len(notifier.sent)-1])
	_, err = svc.DecideMyAuthorization(ctx, tenant, sharedDomain.NewID(), a.ID, "approve", user, "")
	assert.ErrorContains(t, err, domain.ErrCodeAuthorizationNotFound, "not the owner's")
	ok, err := svc.DecideMyAuthorization(ctx, tenant, f.OwnerID, a.ID, "approve", user, "203.0.113.9")
	require.NoError(t, err)
	assert.Equal(t, domain.AuthorizationApproved, ok.Status)
	assert.Equal(t, "203.0.113.9", auths.rows[a.ID].ApprovedFrom)
}

func TestTaxDocumentService_OfficeVisitSheet(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, repo, _, _ := ownerTestService(now)
	tenant, user := sharedDomain.NewID(), sharedDomain.NewID()
	f := repo.facts
	f.Dossiers[1].AssetReference = "TF 1234"
	svc.WithAccountNumbers(func(_ context.Context, _, profileID, _ sharedDomain.ID, reason string) (string, error) {
		assert.Equal(t, "tax office visit sheet", reason)
		return "NCC-" + profileID.String()[:4], nil
	})
	signed := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.CreateAuthorization(ctx, tenant, AuthorizationRequest{TaxpayerProfileID: f.ProfileID, Kinds: []string{"notice", "statement"},
		Source: "contract", ContractSignedOn: &signed}, user)
	require.NoError(t, err)
	_, err = svc.UpdateDocuments(ctx, tenant, f.ProfileID, UpdateDocumentsRequest{Action: "request_at_office",
		Keys: []string{domain.NoticeDocumentKey(f.Dossiers[1].DossierID), domain.StatementDocumentKey(2025)}}, user)
	require.NoError(t, err)

	sheet, err := svc.OfficeVisit(ctx, tenant, "912", user)
	require.NoError(t, err)
	require.Len(t, sheet.Taxpayers, 1)
	tp := sheet.Taxpayers[0]
	assert.Equal(t, "NCC-"+f.ProfileID.String()[:4], tp.AccountNumber)
	require.Len(t, tp.Documents, 1, "the 2025 notice is at post 912")
	assert.NotNil(t, tp.Authorization)
	assert.Contains(t, []string{tp.Assets[0].Reference, tp.Assets[len(tp.Assets)-1].Reference}, "TF 1234")

	sheet, err = svc.OfficeVisit(ctx, tenant, "908", user)
	require.NoError(t, err)
	require.Len(t, sheet.Taxpayers, 1)
	assert.Len(t, sheet.Taxpayers[0].Documents, 1, "the statement goes to the taxpayer's post")
}

type fakeFileLinks struct{}

func (fakeFileLinks) FileURL(_ context.Context, fileID sharedDomain.ID, _ time.Duration) (string, error) {
	return "https://files.example.test/" + fileID.String(), nil
}

func TestTaxDocumentService_ContractAuthorizationSendsNoMessage(t *testing.T) {
	ctx := context.Background()
	svc, repo, _, notifier := ownerTestService(time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC))
	signed := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	_, err := svc.CreateAuthorization(ctx, sharedDomain.NewID(), AuthorizationRequest{TaxpayerProfileID: repo.facts.ProfileID, Kinds: []string{"notice"},
		Source: "contract", ContractSignedOn: &signed}, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Empty(t, notifier.sent, "already granted by the contract")
}

func TestTaxDocumentService_OwnerOpensHeldDocuments(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	svc, repo, _, _ := ownerTestService(now)
	tenant := sharedDomain.NewID()
	f := repo.facts
	statement := f.Statements[0].ID
	file := sharedDomain.NewID()
	repo.files = map[string]sharedDomain.ID{"statement:" + statement.String(): file}
	key := domain.StatementDocumentKey(2026)

	_, err := svc.MyDocumentFile(ctx, tenant, f.OwnerID, f.ProfileID, key)
	assert.ErrorContains(t, err, domain.ErrCodeDocumentFileNotFound, "no file links wired")
	svc.WithFileLinks(fakeFileLinks{})

	res, err := svc.MyDocumentFile(ctx, tenant, f.OwnerID, f.ProfileID, key)
	require.NoError(t, err)
	assert.Equal(t, "https://files.example.test/"+file.String(), res.URL)
	assert.Equal(t, now.Add(OwnerFileLinkExpiry), res.ExpiresAt)

	_, err = svc.MyDocumentFile(ctx, tenant, sharedDomain.NewID(), f.ProfileID, key)
	assert.ErrorContains(t, err, domain.ErrCodeDocumentFileNotFound, "another owner")
	_, err = svc.MyDocumentFile(ctx, tenant, f.OwnerID, f.ProfileID, domain.StatementDocumentKey(2025))
	assert.ErrorContains(t, err, domain.ErrCodeDocumentFileNotFound, "not held")
	_, err = svc.MyDocumentFile(ctx, tenant, f.OwnerID, f.ProfileID, domain.NoticeDocumentKey(f.Dossiers[0].DossierID))
	assert.ErrorContains(t, err, domain.ErrCodeDocumentFileNotFound, "held without a file")
}
