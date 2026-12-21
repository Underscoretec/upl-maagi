package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeBatchStore struct {
	draft    DisbursementBatchDraft
	settled  map[string]fakeSettledRow
	counts   [2]int
	existing int
	rows     []DisbursementBatchRow
}

type fakeSettledRow struct {
	state          string
	disbursementID *sharedDomain.ID
	advanceID      *sharedDomain.ID
	code           string
}

func (f *fakeBatchStore) CountBatchesSince(context.Context, sharedDomain.ID, time.Time) (int, error) {
	return f.existing, nil
}
func (f *fakeBatchStore) CreateBatch(_ context.Context, d DisbursementBatchDraft) error {
	f.draft = d
	return nil
}
func (f *fakeBatchStore) SettleRow(_ context.Context, _, rowID sharedDomain.ID, state string, dID, aID *sharedDomain.ID, code string) error {
	if f.settled == nil {
		f.settled = map[string]fakeSettledRow{}
	}
	f.settled[rowID.String()] = fakeSettledRow{state, dID, aID, code}
	return nil
}
func (f *fakeBatchStore) SettleBatch(_ context.Context, _, _ sharedDomain.ID, ok, failed int) error {
	f.counts = [2]int{ok, failed}
	return nil
}
func (f *fakeBatchStore) ListBatches(context.Context, sharedDomain.ID, *sharedDomain.ID, int) ([]DisbursementBatchRaw, error) {
	return []DisbursementBatchRaw{{ID: f.draft.ID.String(), Reference: f.draft.Reference, RowsTotal: len(f.draft.Rows)}}, nil
}
func (f *fakeBatchStore) ListRows(context.Context, sharedDomain.ID, sharedDomain.ID) ([]DisbursementBatchRow, error) {
	return f.rows, nil
}
func (f *fakeBatchStore) AgencyAdvanceFunds(context.Context, sharedDomain.ID) (AgencyAdvanceFundsRaw, error) {
	return AgencyAdvanceFundsRaw{Commission: 1_000_000, Outstanding: 200_000, ApprovedUnpaid: 50_000, AwaitingApproval: 75_000}, nil
}

type fakeBatchFunds struct{ owners []OwnerFundsSummary }

func (f fakeBatchFunds) List(context.Context, sharedDomain.ID, *time.Time) (*OwnerFundsList, error) {
	return &OwnerFundsList{Owners: f.owners}, nil
}

type fakeBatchDisbursements struct {
	got         []CreateDisbursementRequest
	refuse      map[string]error
	transitions []string // "<id>:<action>:<reference>"
	refuseMove  error
}

func (f *fakeBatchDisbursements) Transition(_ context.Context, id sharedDomain.ID, action TransitionAction, p TransitionPayload, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
	if f.refuseMove != nil {
		return nil, f.refuseMove
	}
	f.transitions = append(f.transitions, id.String()+":"+string(action)+":"+p.DepositReference)
	return &domain.Disbursement{ID: id}, nil
}

func (f *fakeBatchDisbursements) Create(_ context.Context, req CreateDisbursementRequest, _, _ sharedDomain.ID) (*domain.Disbursement, error) {
	f.got = append(f.got, req)
	if err := f.refuse[req.PayeeID.String()]; err != nil {
		return nil, err
	}
	return &domain.Disbursement{ID: sharedDomain.NewID()}, nil
}

type fakeBatchAdvances struct {
	got  []CreateOwnerAdvanceRequest
	sent []string
}

func (f *fakeBatchAdvances) SendApproved(_ context.Context, id, _, _ sharedDomain.ID) (*domain.OwnerAdvance, error) {
	f.sent = append(f.sent, id.String())
	return &domain.OwnerAdvance{ID: id}, nil
}

func (f *fakeBatchAdvances) Request(_ context.Context, req CreateOwnerAdvanceRequest, _, _ sharedDomain.ID) (*domain.OwnerAdvance, error) {
	f.got = append(f.got, req)
	return &domain.OwnerAdvance{ID: sharedDomain.NewID()}, nil
}

func batchOwner(id sharedDomain.ID, name string, balance, available int64) OwnerFundsSummary {
	return OwnerFundsSummary{OwnerID: id.String(), OwnerName: name, Currency: "XOF", Balance: balance, Available: available}
}

func newBatchFixture(owners ...OwnerFundsSummary) (*DisbursementBatchService, *fakeBatchStore, *fakeBatchDisbursements, *fakeBatchAdvances) {
	store := &fakeBatchStore{existing: 2}
	disb := &fakeBatchDisbursements{refuse: map[string]error{}}
	adv := &fakeBatchAdvances{}
	svc := NewDisbursementBatchService(store, fakeBatchFunds{owners: owners}, disb, adv)
	svc.now = func() time.Time { return time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC) }
	return svc, store, disb, adv
}

func TestDisbursementBatch_SplitsEachRowBetweenFundsAndAdvance(t *testing.T) {
	kone, aney := sharedDomain.NewID(), sharedDomain.NewID()
	svc, store, disb, adv := newBatchFixture(
		batchOwner(kone, "Aya Koné", 504_000, 504_000),
		batchOwner(aney, "Jean-Marc Aney", 324_000, 324_000),
	)

	_, err := svc.Create(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), CreateDisbursementBatchRequest{
		Rows: []DisbursementBatchRowInput{
			{OwnerID: kone, Amount: 504_000, Method: "bank_transfer"},
			{OwnerID: aney, Amount: 400_000, Advance: 76_000, Method: "mobile_money"},
		},
	})
	require.NoError(t, err)

	assert.Equal(t, "B20261207-03", store.draft.Reference, "third batch of the day")
	require.Len(t, store.draft.Rows, 2)
	assert.Equal(t, int64(504_000), store.draft.Rows[0].FromFunds)
	assert.Equal(t, int64(0), store.draft.Rows[0].Advance)
	assert.Equal(t, int64(324_000), store.draft.Rows[1].FromFunds)
	assert.Equal(t, int64(76_000), store.draft.Rows[1].Advance)

	require.Len(t, disb.got, 2)
	for _, req := range disb.got {
		assert.True(t, req.EnforceAvailable, "batch disbursements always check the owner's funds")
		assert.Equal(t, "owner", req.PayeeType)
	}
	assert.Equal(t, int64(324_000), disb.got[1].Amount.Amount)
	require.Len(t, adv.got, 1)
	assert.Equal(t, aney, adv.got[0].OwnerID)
	assert.Equal(t, int64(76_000), adv.got[0].PrincipalAmount.Amount)
	assert.Equal(t, domain.FundingAgencyFunds, adv.got[0].Terms.FundingSource)
	assert.GreaterOrEqual(t, len(adv.got[0].Reason), 20, "advance reasons need 20 characters")
	assert.Equal(t, [2]int{2, 0}, store.counts)
}

func TestDisbursementBatch_OwnerWithNothingAvailableIsAllAdvance(t *testing.T) {
	owner := sharedDomain.NewID()
	svc, store, disb, adv := newBatchFixture(batchOwner(owner, "Zero", 0, 0))

	_, err := svc.Create(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), CreateDisbursementBatchRequest{
		Rows: []DisbursementBatchRowInput{{OwnerID: owner, Amount: 100_000, Advance: 100_000, Method: "cash"}},
	})
	require.NoError(t, err)
	assert.Empty(t, disb.got)
	require.Len(t, adv.got, 1)
	row := store.settled[store.draft.Rows[0].ID.String()]
	assert.Nil(t, row.disbursementID)
	assert.NotNil(t, row.advanceID)
}

func TestDisbursementBatch_RefusedRowKeepsItsReasonAndRequestsNoAdvance(t *testing.T) {
	ok, short := sharedDomain.NewID(), sharedDomain.NewID()
	svc, store, disb, adv := newBatchFixture(
		batchOwner(ok, "Ok", 90_000, 90_000),
		batchOwner(short, "Short", 50_000, 50_000),
	)
	// Someone else drafted a disbursement for this owner in the meantime.
	disb.refuse[short.String()] = ErrInsufficientClearedFunds

	_, err := svc.Create(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), CreateDisbursementBatchRequest{
		Rows: []DisbursementBatchRowInput{
			{OwnerID: ok, Amount: 90_000, Method: "bank_transfer"},
			{OwnerID: short, Amount: 50_000, Method: "bank_transfer"},
		},
	})
	require.NoError(t, err)
	assert.Empty(t, adv.got, "no advance without its funds part")
	refused := store.settled[store.draft.Rows[1].ID.String()]
	assert.Equal(t, DisbursementBatchRowFailed, refused.state)
	assert.Equal(t, "insufficient_funds", refused.code)
	assert.Equal(t, [2]int{1, 1}, store.counts)
}

func TestDisbursementBatch_RefusesBadPlans(t *testing.T) {
	owner, owing := sharedDomain.NewID(), sharedDomain.NewID()
	svc, _, _, _ := newBatchFixture(batchOwner(owner, "A", 10, 10), batchOwner(owing, "B", -40_000, -40_000))
	cases := map[string][]DisbursementBatchRowInput{
		"batch_empty":             nil,
		"batch_duplicate_owner":   {{OwnerID: owner, Amount: 5, Method: "cash"}, {OwnerID: owner, Amount: 5, Method: "cash"}},
		"batch_invalid_amount":    {{OwnerID: owner, Amount: 0, Method: "cash"}},
		"batch_invalid_method":    {{OwnerID: owner, Amount: 5, Method: "barter"}},
		"batch_owner_not_found":   {{OwnerID: sharedDomain.NewID(), Amount: 5, Method: "cash"}},
		"batch_owner_owes_agency": {{OwnerID: owing, Amount: 5, Method: "cash"}},
		// Planned as fully paid from funds, but the owner now has only 10 available.
		"batch_funds_changed": {{OwnerID: owner, Amount: 500, Method: "cash"}},
	}
	for code, rows := range cases {
		_, err := svc.Create(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), CreateDisbursementBatchRequest{Rows: rows})
		var de *sharedDomain.DomainError
		require.ErrorAs(t, err, &de, code)
		assert.Equal(t, code, de.Type)
	}
}

func TestBuildDisbursementBatch_Status(t *testing.T) {
	cases := []struct {
		name string
		raw  DisbursementBatchRaw
		want string
	}{
		{"waiting for an advance", DisbursementBatchRaw{RowsTotal: 3, RowsAwaitingApproval: 1}, DisbursementBatchAwaitingApproval},
		{"prepared, nothing sent", DisbursementBatchRaw{RowsTotal: 3}, DisbursementBatchReady},
		{"some sent", DisbursementBatchRaw{RowsTotal: 3, RowsSending: 1}, DisbursementBatchSending},
		{"all paid", DisbursementBatchRaw{RowsTotal: 3, RowsPaid: 3}, DisbursementBatchCompleted},
		{"paid except a failed row", DisbursementBatchRaw{RowsTotal: 3, RowsFailed: 1, RowsPaid: 2}, DisbursementBatchCompleted},
		{"nothing prepared", DisbursementBatchRaw{RowsTotal: 2, RowsFailed: 2}, DisbursementBatchFailed},
		{"every row stopped", DisbursementBatchRaw{RowsTotal: 1, RowsStopped: 1}, DisbursementBatchCancelled},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, BuildDisbursementBatch(tc.raw).Status)
		})
	}
	assert.True(t, BuildDisbursementBatch(DisbursementBatchRaw{RowsTotal: 3, RowsFailed: 1, RowsPaid: 2}).HasIssues)
}

func TestDisbursementBatch_AgencyFunds(t *testing.T) {
	svc, _, _, _ := newBatchFixture()
	funds, err := svc.AgencyFunds(context.Background(), sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, int64(750_000), funds.Available)
	assert.Equal(t, int64(75_000), funds.AwaitingApproval)
}

func batchRow(name, disbursementStatus, advanceStatus string) DisbursementBatchRow {
	row := DisbursementBatchRow{ID: sharedDomain.NewID().String(), OwnerName: name, State: DisbursementBatchRowPrepared,
		DisbursementStatus: disbursementStatus, AdvanceStatus: advanceStatus}
	if disbursementStatus != "" {
		id := sharedDomain.NewID().String()
		row.DisbursementID = &id
	}
	if advanceStatus != "" {
		id := sharedDomain.NewID().String()
		row.AdvanceID = &id
	}
	return row
}

func TestDisbursementBatch_MarkSentPaysTheAdvanceWithTheOwnersFunds(t *testing.T) {
	svc, store, disb, adv := newBatchFixture()
	withAdvance := batchRow("Akpes", "pending_signature", "approved")
	fundsOnly := batchRow("Aney", "pending_signature", "")
	advanceOnly := batchRow("Zero", "", "approved")
	waiting := batchRow("Waits", "pending_signature", "requested")
	unsigned := batchRow("Unsigned", "draft", "")
	alreadySent := batchRow("Sent", "deposited", "disbursed")
	refused := batchRow("Refused", "", "")
	refused.State = DisbursementBatchRowFailed
	store.rows = []DisbursementBatchRow{withAdvance, fundsOnly, advanceOnly, waiting, unsigned, alreadySent, refused}

	res, err := svc.MarkSent(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		MarkDisbursementBatchSentRequest{Reference: " VIR-0712 "})
	require.NoError(t, err)

	assert.Equal(t, 3, res.Done)
	assert.ElementsMatch(t, []string{*withAdvance.AdvanceID, *advanceOnly.AdvanceID}, adv.sent)
	assert.ElementsMatch(t, []string{
		*withAdvance.DisbursementID + ":mark_deposited:VIR-0712",
		*fundsOnly.DisbursementID + ":mark_deposited:VIR-0712",
	}, disb.transitions)
	assert.Equal(t, []DisbursementBatchRowIssue{
		{RowID: waiting.ID, OwnerName: "Waits", Code: "advance_awaiting_approval"},
		{RowID: unsigned.ID, OwnerName: "Unsigned", Code: "signature_needed"},
	}, res.NotDone)
}

func TestDisbursementBatch_MarkSentNeedsAReferenceAndReportsRefusals(t *testing.T) {
	svc, store, disb, _ := newBatchFixture()
	row := batchRow("Akpes", "pending_signature", "")
	store.rows = []DisbursementBatchRow{row}

	_, err := svc.MarkSent(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), MarkDisbursementBatchSentRequest{})
	var de *sharedDomain.DomainError
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "batch_reference_required", de.Type)

	disb.refuseMove = sharedDomain.NewDomainError("owner_account_closed", "closed")
	res, err := svc.MarkSent(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(),
		MarkDisbursementBatchSentRequest{Reference: "CHQ 1182"})
	require.NoError(t, err)
	assert.Zero(t, res.Done)
	assert.Equal(t, "owner_account_closed", res.NotDone[0].Code)
}

func TestDisbursementBatch_RequestSignaturesOnlyMovesDrafts(t *testing.T) {
	svc, store, disb, _ := newBatchFixture()
	draft, signed := batchRow("A", "draft", "requested"), batchRow("B", "pending_signature", "")
	other := batchRow("C", "draft", "")
	store.rows = []DisbursementBatchRow{draft, signed, other}
	chosen, _ := sharedDomain.ParseID(draft.ID)

	res, err := svc.RequestSignatures(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), sharedDomain.NewID(), []sharedDomain.ID{chosen})
	require.NoError(t, err)
	assert.Equal(t, 1, res.Done)
	assert.Equal(t, []string{*draft.DisbursementID + ":request_signature:"}, disb.transitions)
}
