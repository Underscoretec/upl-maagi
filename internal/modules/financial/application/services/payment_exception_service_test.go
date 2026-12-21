package services

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeExceptionStore struct {
	records     []PaymentException
	assignments map[string]PaymentExceptionState
	notes       map[string]string
	resolutions map[string]string
	failedSince time.Time
	assigned    map[string]string
	unassigned  []string
}

func (f *fakeExceptionStore) ListRecords(_ context.Context, _ sharedDomain.ID, failedSince time.Time) ([]PaymentException, error) {
	f.failedSince = failedSince
	return append([]PaymentException(nil), f.records...), nil
}
func (f *fakeExceptionStore) ListStates(context.Context, sharedDomain.ID) (map[string]PaymentExceptionState, error) {
	return f.assignments, nil
}
func (f *fakeExceptionStore) SetNote(_ context.Context, _ sharedDomain.ID, key, note string, _ sharedDomain.ID) error {
	if f.notes == nil {
		f.notes = map[string]string{}
	}
	f.notes[key] = note
	return nil
}
func (f *fakeExceptionStore) SetResolution(_ context.Context, _ sharedDomain.ID, key, resolution string, amount int64, _ sharedDomain.ID) error {
	if f.resolutions == nil {
		f.resolutions = map[string]string{}
	}
	f.resolutions[key] = fmt.Sprintf("%s@%d", resolution, amount)
	return nil
}
func (f *fakeExceptionStore) Assign(_ context.Context, _ sharedDomain.ID, key string, assignee, _ sharedDomain.ID) error {
	if f.assigned == nil {
		f.assigned = map[string]string{}
	}
	f.assigned[key] = assignee.String()
	return nil
}
func (f *fakeExceptionStore) Unassign(_ context.Context, _ sharedDomain.ID, key string) error {
	f.unassigned = append(f.unassigned, key)
	return nil
}

func TestPaymentExceptions_QueueCombinesRecordsAndOwnerFunds(t *testing.T) {
	older := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 12, 6, 9, 0, 0, 0, time.UTC)
	me := sharedDomain.NewID()
	store := &fakeExceptionStore{
		records: []PaymentException{
			{Kind: PaymentExceptionSignature, EntityID: "d1", PayeeName: "Aney", Amount: 324_000, Since: &newer},
			{Kind: PaymentExceptionAdvanceApproval, EntityID: "a1", PayeeName: "Akpes", Amount: 50_000, Since: &older},
		},
		assignments: map[string]PaymentExceptionState{"signature:d1": {AssigneeID: me.String(), AssigneeName: "Awa Traoré", Note: "Appelé le propriétaire"}},
	}
	funds := fakeBatchFunds{owners: []OwnerFundsSummary{
		{OwnerID: "o1", OwnerName: "Kouame", Currency: "XOF", Status: OwnerFundsStatusWaitingClearance, NotCleared: 240_000},
		{OwnerID: "o2", OwnerName: "Asquet", Currency: "XOF", Status: OwnerFundsStatusOwesAgency, Balance: -40_000},
		{OwnerID: "o3", OwnerName: "Ready", Currency: "XOF", Status: "ready", Available: 10},
	}}
	svc := NewPaymentExceptionService(store, funds)
	svc.now = func() time.Time { return time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC) }

	list, err := svc.List(context.Background(), sharedDomain.NewID(), PaymentExceptionFilter{})
	require.NoError(t, err)
	assert.Equal(t, time.Date(2026, 10, 8, 12, 0, 0, 0, time.UTC), store.failedSince, "failed payments stay 60 days")
	require.Len(t, list.Items, 4)
	assert.Equal(t, 4, list.Total)
	keys := []string{}
	for _, it := range list.Items {
		keys = append(keys, it.Key)
	}
	assert.Equal(t, []string{"advance_approval:a1", "signature:d1", "waiting_clearance:o1", "owes_agency:o2"}, keys, "oldest first, undated last")
	assert.Equal(t, int64(240_000), list.Items[2].Amount)
	assert.Equal(t, int64(40_000), list.Items[3].Amount, "what the owner owes, as a positive amount")
	require.NotNil(t, list.Items[1].AssigneeID)
	assert.Equal(t, "Awa Traoré", list.Items[1].AssigneeName)

	mine, err := svc.List(context.Background(), sharedDomain.NewID(), PaymentExceptionFilter{AssigneeID: &me})
	require.NoError(t, err)
	require.Len(t, mine.Items, 1)
	assert.Equal(t, 4, mine.Total, "counts cover the whole queue")
	assert.Equal(t, 1, mine.Counts[PaymentExceptionSignature])

	advances, err := svc.List(context.Background(), sharedDomain.NewID(), PaymentExceptionFilter{Kind: PaymentExceptionAdvanceApproval})
	require.NoError(t, err)
	assert.Len(t, advances.Items, 1)

	// Owners owing the agency or waiting for clearance are monitored, not work: kept out of the
	// action count, totalled apart.
	assert.Equal(t, PaymentExceptionGroupApproval, list.Items[0].Group)
	assert.Equal(t, PaymentExceptionGroupMonitoring, list.Items[3].Group)
	assert.Equal(t, 2, list.ActionTotal)
	assert.Equal(t, map[string]int{"approval": 2, "monitoring": 2}, list.GroupCounts)
	assert.Equal(t, int64(40_000), list.OwedTotal)
	monitoring, err := svc.List(context.Background(), sharedDomain.NewID(), PaymentExceptionFilter{Group: PaymentExceptionGroupMonitoring})
	require.NoError(t, err)
	assert.Len(t, monitoring.Items, 2)
}

func TestPaymentExceptionGroup(t *testing.T) {
	for kind, group := range map[string]string{
		PaymentExceptionAdvanceApproval: "approval", PaymentExceptionSignature: "approval",
		PaymentExceptionMissingBank: "exception", PaymentExceptionFailedPayment: "exception",
		PaymentExceptionWaitingClearance: "monitoring", PaymentExceptionOwesAgency: "monitoring",
	} {
		assert.Equal(t, group, PaymentExceptionGroup(kind), kind)
	}
}

func TestPaymentExceptions_Assign(t *testing.T) {
	store := &fakeExceptionStore{}
	svc := NewPaymentExceptionService(store, fakeBatchFunds{})
	who := sharedDomain.NewID()
	item := sharedDomain.NewID().String()

	require.NoError(t, svc.Assign(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), "signature:"+item, &who))
	assert.Equal(t, who.String(), store.assigned["signature:"+item])
	require.NoError(t, svc.Assign(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), "signature:"+item, nil))
	assert.Equal(t, []string{"signature:" + item}, store.unassigned)

	for _, bad := range []string{"signature", "bogus:" + item, "signature:not-an-id"} {
		err := svc.Assign(context.Background(), sharedDomain.NewID(), sharedDomain.NewID(), bad, &who)
		var de *sharedDomain.DomainError
		require.ErrorAs(t, err, &de, bad)
		assert.Equal(t, "invalid_exception_key", de.Type)
	}
}

func TestPaymentExceptions_NotesAndResolution(t *testing.T) {
	resolved := int64(40_000)
	changed := int64(10_000)
	item := sharedDomain.NewID().String()
	store := &fakeExceptionStore{
		records: []PaymentException{
			{Kind: PaymentExceptionFailedPayment, EntityID: item, Amount: 40_000},
			{Kind: PaymentExceptionMissingBank, EntityID: "d2", Amount: 10_000},
		},
		assignments: map[string]PaymentExceptionState{
			"failed_payment:" + item: {Resolution: PaymentExceptionResolved, ResolvedAmount: &resolved, ResolvedBy: "Awa"},
			"missing_bank:d2":        {Resolution: PaymentExceptionDismissed, ResolvedAmount: &changed},
		},
	}
	store.records[1].Amount = 12_000 // changed since it was dismissed: open again
	svc := NewPaymentExceptionService(store, fakeBatchFunds{})

	open, err := svc.List(context.Background(), sharedDomain.NewID(), PaymentExceptionFilter{})
	require.NoError(t, err)
	require.Len(t, open.Items, 1)
	assert.Equal(t, "missing_bank:d2", open.Items[0].Key)
	assert.Equal(t, 1, open.ClosedTotal)
	assert.Equal(t, 1, open.ActionTotal, "closed items are not counted")

	closed, err := svc.List(context.Background(), sharedDomain.NewID(), PaymentExceptionFilter{Closed: true})
	require.NoError(t, err)
	require.Len(t, closed.Items, 1)
	assert.Equal(t, PaymentExceptionResolved, closed.Items[0].Resolution)
}

func TestPaymentExceptions_ResolveAndNoteRules(t *testing.T) {
	item := sharedDomain.NewID().String()
	store := &fakeExceptionStore{records: []PaymentException{{Kind: PaymentExceptionFailedPayment, EntityID: item, Amount: 40_000}}}
	svc := NewPaymentExceptionService(store, fakeBatchFunds{})
	ctx, tenant, actor := context.Background(), sharedDomain.NewID(), sharedDomain.NewID()
	key := "failed_payment:" + item

	require.NoError(t, svc.Resolve(ctx, tenant, actor, key, PaymentExceptionDismissed))
	assert.Equal(t, "dismissed@40000", store.resolutions[key], "closed at the amount it has now")
	require.NoError(t, svc.Resolve(ctx, tenant, actor, key, ""))
	assert.Equal(t, "@0", store.resolutions[key], "reopened")

	var de *sharedDomain.DomainError
	err := svc.Resolve(ctx, tenant, actor, "failed_payment:"+sharedDomain.NewID().String(), PaymentExceptionResolved)
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "exception_not_open", de.Type)
	err = svc.Resolve(ctx, tenant, actor, key, "forgotten")
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "invalid_exception_resolution", de.Type)

	require.NoError(t, svc.Note(ctx, tenant, actor, key, "  Le virement a été rejeté, IBAN à vérifier  "))
	assert.Equal(t, "Le virement a été rejeté, IBAN à vérifier", store.notes[key])
	err = svc.Note(ctx, tenant, actor, key, strings.Repeat("x", 1001))
	require.ErrorAs(t, err, &de)
	assert.Equal(t, "exception_note_too_long", de.Type)
}
