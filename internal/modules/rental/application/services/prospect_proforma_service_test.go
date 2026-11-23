package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// memProformaRepo is an in-memory ProspectProformaRepository.
type memProformaRepo struct {
	rows map[domain.ID]*rentalDomain.ProspectProforma
}

func newMemProformaRepo() *memProformaRepo {
	return &memProformaRepo{rows: map[domain.ID]*rentalDomain.ProspectProforma{}}
}

func (r *memProformaRepo) History(_ context.Context, _, prospectID domain.ID) ([]*rentalDomain.ProspectProforma, error) {
	out := []*rentalDomain.ProspectProforma{}
	for _, p := range r.rows {
		if p.ProspectID == prospectID {
			cp := *p
			out = append(out, &cp)
		}
	}
	for i := 1; i < len(out); i++ { // newest first
		for j := i; j > 0 && out[j].Version > out[j-1].Version; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

func (r *memProformaRepo) Current(ctx context.Context, t, p domain.ID) (*rentalDomain.ProspectProforma, error) {
	h, _ := r.History(ctx, t, p)
	if len(h) == 0 {
		return nil, nil
	}
	return h[0], nil
}

func (r *memProformaRepo) Save(_ context.Context, p *rentalDomain.ProspectProforma) error {
	cp := *p
	r.rows[p.ID] = &cp
	return nil
}

func (r *memProformaRepo) ListOverdue(_ context.Context, tenantID domain.ID, now, draftIdleSince time.Time) ([]*rentalDomain.ProspectProforma, error) {
	out := []*rentalDomain.ProspectProforma{}
	for _, p := range r.rows {
		sent := p.Status == rentalDomain.ProformaStatusIssued || p.Status == rentalDomain.ProformaStatusPendingApproval
		lapsed := sent && p.ValidUntil != nil && p.ValidUntil.Before(now)
		idle := p.Status == rentalDomain.ProformaStatusDraft && p.UpdatedAt.Before(draftIdleSince)
		if p.TenantID == tenantID && (lapsed || idle) {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}

type fakeSnapshot struct{ calls int }

func (f *fakeSnapshot) ComposeLeaseProforma(context.Context, domain.ID, domain.ID) (json.RawMessage, int64, string, error) {
	f.calls++
	return json.RawMessage(`{"lines":[],"total_minor":832500}`), 832500, "XOF", nil
}

type fakeAgreedDocs struct{ calls int }

func (f *fakeAgreedDocs) GenerateAgreedProforma(context.Context, domain.ID, domain.ID, domain.ID) error {
	f.calls++
	return nil
}

type fakeApproval struct{ required bool }

func (f fakeApproval) EvaluateApproval(context.Context, domain.ID, domain.ID) (ProformaApprovalEvaluation, error) {
	diff := json.RawMessage(nil)
	if f.required {
		diff = json.RawMessage(`[{"section":"each_period","code":"rent","default":150000,"proposed":130000}]`)
	}
	return ProformaApprovalEvaluation{Required: f.required, Mode: "any_change", Diff: diff}, nil
}

func proformaFixture(t *testing.T, approval ProformaApprovalEvaluator) (*ProspectService, *memProformaRepo, *fakeSnapshot, *fakeAgreedDocs, domain.ID, domain.ID, domain.ID) {
	t.Helper()
	tenantID, prospectID, userID := domain.NewID(), domain.NewID(), domain.NewID()
	leaseID := domain.NewID()
	prospects := &MockProspectRepository{}
	prospects.On("GetByIDWithTenant", mock.Anything, prospectID, tenantID).Return(&rentalDomain.Prospect{
		ID: prospectID, TenantID: tenantID, Status: rentalDomain.ProspectStatusApproved, LeaseID: &leaseID,
	}, nil)
	repo, snap, docs := newMemProformaRepo(), &fakeSnapshot{}, &fakeAgreedDocs{}
	s := &ProspectService{prospectRepo: prospects}
	s.SetProformaDependencies(repo, snap, docs, approval)
	require.NoError(t, repo.Save(context.Background(), rentalDomain.NewProspectProforma(tenantID, prospectID, leaseID, 1, userID, time.Now())))
	return s, repo, snap, docs, tenantID, prospectID, userID
}

func act(t *testing.T, s *ProspectService, tid, pid, uid domain.ID, req ProformaActionRequest) *ProformaView {
	t.Helper()
	v, err := s.ActOnProforma(context.Background(), tid, pid, uid, req)
	require.NoError(t, err, "action %s", req.Action)
	return v
}

func TestProforma_IssueAccept_NoApproval_AgreedAndPDF(t *testing.T) {
	s, _, snap, docs, tid, pid, uid := proformaFixture(t, nil)

	v := act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	assert.Equal(t, rentalDomain.ProformaStatusIssued, v.Current.Status)
	assert.Equal(t, 1, snap.calls, "snapshot composed at issue")
	require.NotNil(t, v.Current.TotalMinor)
	assert.Equal(t, int64(832500), *v.Current.TotalMinor)
	assert.Zero(t, docs.calls, "no PDF before agreement")

	v = act(t, s, tid, pid, uid, ProformaActionRequest{Action: "accept"})
	assert.Equal(t, rentalDomain.ProformaStatusAgreed, v.Current.Status)
	assert.Equal(t, 1, docs.calls, "the proforma PDF is produced on agreement")
}

func TestProforma_AcceptWithApproval_PendingWithoutPDF(t *testing.T) {
	s, _, _, docs, tid, pid, uid := proformaFixture(t, fakeApproval{required: true})
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})

	_, err := s.ActOnProforma(context.Background(), tid, pid, uid, ProformaActionRequest{Action: "accept"})
	var de *domain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, rentalDomain.ErrCodeProformaJustification, de.Type)

	v := act(t, s, tid, pid, uid, ProformaActionRequest{Action: "accept", Justification: "3 months up front"})
	assert.Equal(t, rentalDomain.ProformaStatusPendingApproval, v.Current.Status)
	assert.Zero(t, docs.calls, "no PDF while waiting for the agency owner")
}

func TestProforma_Revise_OpensNextDraftVersion(t *testing.T) {
	s, _, _, _, tid, pid, uid := proformaFixture(t, nil)
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	v := act(t, s, tid, pid, uid, ProformaActionRequest{Action: "revise"})
	require.Len(t, v.History, 2)
	assert.Equal(t, 2, v.Current.Version)
	assert.Equal(t, rentalDomain.ProformaStatusDraft, v.Current.Status)
	assert.Equal(t, rentalDomain.ProformaStatusSuperseded, v.History[1].Status)
	assert.Equal(t, v.History[1].LeaseID, v.Current.LeaseID, "same draft lease")
}

func TestProforma_Extend(t *testing.T) {
	s, _, _, _, tid, pid, uid := proformaFixture(t, nil)
	v := act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	later := v.Current.ValidUntil.AddDate(0, 0, 7)
	v = act(t, s, tid, pid, uid, ProformaActionRequest{Action: "extend", ValidUntil: &later, Reason: "salary on the 30th"})
	assert.True(t, v.Current.ValidUntil.Equal(later))
	assert.Equal(t, 1, v.Current.Version, "extending keeps the version")
}

func TestProforma_SaveTerms_LockedOnceIssued(t *testing.T) {
	s, _, _, _, tid, pid, uid := proformaFixture(t, nil)
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	_, err := s.SaveProformaTerms(context.Background(), tid, pid, uid, CreateLeaseRequest{})
	var de *domain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, rentalDomain.ErrCodeProformaTermsLocked, de.Type)
}

func TestAgreedProformaLease_GatesCreateLease(t *testing.T) {
	s, _, _, _, tid, pid, uid := proformaFixture(t, nil)
	prospect, _ := s.prospectRepo.GetByIDWithTenant(context.Background(), pid, tid)

	_, ok, err := s.agreedProformaLease(context.Background(), prospect, tid)
	var de *domain.DomainError
	require.True(t, errors.As(err, &de), "a draft proforma blocks create_lease")
	assert.Equal(t, rentalDomain.ErrCodeProformaNotAgreed, de.Type)
	assert.False(t, ok)

	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "accept"})
	leaseID, ok, err := s.agreedProformaLease(context.Background(), prospect, tid)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, *prospect.LeaseID, leaseID, "create_lease finalizes the agreed draft lease")

	noProforma := &ProspectService{}
	noProforma.SetProformaDependencies(newMemProformaRepo(), nil, nil, nil)
	_, ok, err = noProforma.agreedProformaLease(context.Background(), prospect, tid)
	require.NoError(t, err)
	assert.False(t, ok, "no proforma → legacy create_lease path")
}

func TestProforma_OwnerApproves_AgreedWithPDF(t *testing.T) {
	s, _, _, docs, tid, pid, uid := proformaFixture(t, fakeApproval{required: true})
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	v := act(t, s, tid, pid, uid, ProformaActionRequest{Action: "accept", Justification: "matches market"})
	require.NotNil(t, v.Current.Approval)
	assert.JSONEq(t, `[{"section":"each_period","code":"rent","default":150000,"proposed":130000}]`, string(v.Current.Approval.Diff),
		"the approver sees what differs")

	owner := domain.NewID()
	v, err := s.DecideProformaApproval(context.Background(), tid, pid, 1, owner, ProformaDecisionRequest{Decision: "approved"})
	require.NoError(t, err)
	assert.Equal(t, rentalDomain.ProformaStatusAgreed, v.Current.Status)
	assert.Equal(t, owner, *v.Current.Approval.DecidedBy)
	assert.Equal(t, 1, docs.calls, "PDF on agreement")
}

func TestProforma_OwnerRejects_NoteRequired_NextDraft(t *testing.T) {
	s, _, _, docs, tid, pid, uid := proformaFixture(t, fakeApproval{required: true})
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "issue"})
	act(t, s, tid, pid, uid, ProformaActionRequest{Action: "accept", Justification: "why"})

	_, err := s.DecideProformaApproval(context.Background(), tid, pid, 1, uid, ProformaDecisionRequest{Decision: "rejected"})
	var de *domain.DomainError
	require.True(t, errors.As(err, &de))
	assert.Equal(t, "APPROVAL_NOTE_REQUIRED", de.Type)

	v, err := s.DecideProformaApproval(context.Background(), tid, pid, 1, uid, ProformaDecisionRequest{Decision: "rejected", Note: "rent floor is 135 000"})
	require.NoError(t, err)
	assert.Equal(t, 2, v.Current.Version)
	assert.Equal(t, rentalDomain.ProformaStatusDraft, v.Current.Status)
	assert.Equal(t, "rent floor is 135 000", v.History[1].Note)
	assert.Zero(t, docs.calls)

	_, err = s.DecideProformaApproval(context.Background(), tid, pid, 1, uid, ProformaDecisionRequest{Decision: "approved"})
	require.True(t, errors.As(err, &de), "a superseded version cannot be decided")
}

type ctxCapturingProformaDocs struct{ err error }

func (d *ctxCapturingProformaDocs) GenerateAgreedProforma(ctx context.Context, _, _, _ domain.ID) error {
	d.err = ctx.Err()
	return nil
}

// The agreed proforma's PDF is produced after the agreement is saved: a client that disconnects (a
// cancelled request) must not cancel it.
func TestOnProformaAgreed_SurvivesCancelledRequest(t *testing.T) {
	docs := &ctxCapturingProformaDocs{}
	s := &ProspectService{proformaDocs: docs}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.onProformaAgreed(ctx, domain.NewID(), domain.NewID(), domain.NewID())
	if docs.err != nil {
		t.Fatalf("PDF generation got a cancelled context: %v", docs.err)
	}
}

type fixedValidity int

func (d fixedValidity) ProformaValidityDays(context.Context, domain.ID) int { return int(d) }

// expiryFixture: an approved prospect linked to its draft lease (no lease service: the lease cancel itself
// is LeaseService.CancelLease, tested there), with prospect saves recorded.
func expiryFixture(t *testing.T) (*ProspectService, *memProformaRepo, *rentalDomain.Prospect, domain.ID, domain.ID) {
	t.Helper()
	tenantID, userID, leaseID := domain.NewID(), domain.NewID(), domain.NewID()
	prospect := &rentalDomain.Prospect{ID: domain.NewID(), TenantID: tenantID, Status: rentalDomain.ProspectStatusApproved, LeaseID: &leaseID}
	prospects := &MockProspectRepository{}
	prospects.On("GetByIDWithTenant", mock.Anything, prospect.ID, tenantID).Return(prospect, nil)
	prospects.On("Save", mock.Anything, prospect).Return(nil)
	repo := newMemProformaRepo()
	s := &ProspectService{prospectRepo: prospects}
	s.SetProformaDependencies(repo, &fakeSnapshot{}, &fakeAgreedDocs{}, nil)
	require.NoError(t, repo.Save(context.Background(), rentalDomain.NewProspectProforma(tenantID, prospect.ID, leaseID, 1, userID, time.Now())))
	return s, repo, prospect, tenantID, userID
}

func TestProforma_IssueUsesTheTenantValidity(t *testing.T) {
	s, _, prospect, tid, uid := expiryFixture(t)
	s.SetProformaValidityResolver(fixedValidity(7))
	v := act(t, s, tid, prospect.ID, uid, ProformaActionRequest{Action: "issue"})
	require.NotNil(t, v.Current.ValidUntil)
	assert.WithinDuration(t, time.Now().UTC().AddDate(0, 0, 7), *v.Current.ValidUntil, time.Minute)
}

func TestProforma_WithdrawReleasesTheDraftLease(t *testing.T) {
	s, _, prospect, tid, uid := expiryFixture(t)
	act(t, s, tid, prospect.ID, uid, ProformaActionRequest{Action: "issue"})
	v := act(t, s, tid, prospect.ID, uid, ProformaActionRequest{Action: "withdraw"})
	assert.Equal(t, rentalDomain.ProformaStatusWithdrawn, v.Current.Status)
	assert.Nil(t, prospect.LeaseID, "the draft lease is unlinked so the next save starts a fresh one")
}

func TestExpireOverdueProformas_ExpiresOnlyLapsedVersionsOnce(t *testing.T) {
	s, repo, prospect, tid, uid := expiryFixture(t)
	s.SetProformaValidityResolver(fixedValidity(15))
	act(t, s, tid, prospect.ID, uid, ProformaActionRequest{Action: "issue"})
	ctx := context.Background()

	res, err := s.ExpireOverdueProformas(ctx, tid, time.Now().UTC().AddDate(0, 0, 14))
	require.NoError(t, err)
	assert.Zero(t, res.Expired, "still valid on day 14")
	require.NotNil(t, prospect.LeaseID)

	res, err = s.ExpireOverdueProformas(ctx, tid, time.Now().UTC().AddDate(0, 0, 16))
	require.NoError(t, err)
	assert.Equal(t, 1, res.Expired)
	cur, _ := repo.Current(ctx, tid, prospect.ID)
	assert.Equal(t, rentalDomain.ProformaStatusExpired, cur.Status)
	assert.Nil(t, prospect.LeaseID, "the unit's draft lease is released")

	res, err = s.ExpireOverdueProformas(ctx, tid, time.Now().UTC().AddDate(0, 0, 17))
	require.NoError(t, err)
	assert.Zero(t, res.Expired, "idempotent: an expired version is not listed again")
}

func TestExpireOverdueProformas_PendingApprovalExpiresToo(t *testing.T) {
	s, repo, prospect, tid, uid := expiryFixture(t)
	s.SetProformaDependencies(repo, &fakeSnapshot{}, &fakeAgreedDocs{}, fakeApproval{required: true})
	act(t, s, tid, prospect.ID, uid, ProformaActionRequest{Action: "issue"})
	act(t, s, tid, prospect.ID, uid, ProformaActionRequest{Action: "accept", Justification: "larger deposit"})

	res, err := s.ExpireOverdueProformas(context.Background(), tid, time.Now().UTC().AddDate(0, 1, 0))
	require.NoError(t, err)
	assert.Equal(t, 1, res.Expired, "an approval left undecided past the validity lapses (it leaves the owner's queue)")
}

type fakeTenantLister []domain.ID

func (f fakeTenantLister) ListActiveTenantIDs(context.Context) ([]domain.ID, error) { return f, nil }

type recordingExpirer struct{ tenantsInCtx []string }

func (r *recordingExpirer) ExpireOverdueProformas(ctx context.Context, tenantID domain.ID, _ time.Time) (ProformaExpiryResult, error) {
	r.tenantsInCtx = append(r.tenantsInCtx, database.TenantFromContext(ctx))
	return ProformaExpiryResult{Expired: 1}, nil
}

func TestProformaExpirySweep_VisitsEachTenantInItsOwnContext(t *testing.T) {
	a, b := domain.NewID(), domain.NewID()
	exp := &recordingExpirer{}
	res, err := NewProformaExpirySweepService(fakeTenantLister{a, b}, exp).SweepAllTenants(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, res.TenantsSwept)
	assert.Equal(t, 2, res.Expired)
	assert.Equal(t, []string{a.String(), b.String()}, exp.tenantsInCtx)
}

func TestExpireOverdueProformas_UnsentDraftLapsesAfterTheValidityWithoutChanges(t *testing.T) {
	s, repo, prospect, tid, _ := expiryFixture(t) // a saved draft (never sent) holding its draft lease
	s.SetProformaValidityResolver(fixedValidity(15))
	ctx := context.Background()

	res, err := s.ExpireOverdueProformas(ctx, tid, time.Now().UTC().AddDate(0, 0, 14))
	require.NoError(t, err)
	assert.Zero(t, res.Expired, "a draft touched 14 days ago is still open")

	res, err = s.ExpireOverdueProformas(ctx, tid, time.Now().UTC().AddDate(0, 0, 16))
	require.NoError(t, err)
	assert.Equal(t, 1, res.Expired)
	cur, _ := repo.Current(ctx, tid, prospect.ID)
	assert.Equal(t, rentalDomain.ProformaStatusExpired, cur.Status)
	require.NotNil(t, cur.ValidUntil, "records when it lapsed")
	assert.Nil(t, prospect.LeaseID, "the unit's draft lease is released")
}

func TestProformaView_CarriesTheValidity(t *testing.T) {
	s, _, prospect, tid, _ := expiryFixture(t)
	s.SetProformaValidityResolver(fixedValidity(10))
	v, err := s.GetProforma(context.Background(), tid, prospect.ID)
	require.NoError(t, err)
	assert.Equal(t, 10, v.ValidityDays)
}
