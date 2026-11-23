package statements

import (
	"context"
	"errors"
	"testing"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// fakeSource is a minimal in-memory statements.Source for Reader unit tests.
type fakeSource struct {
	partyType PartyType
	listFn    func(ctx context.Context, tenantID sharedDomain.ID, f Filter) (Page, error)
	getFn     func(ctx context.Context, tenantID, statementID sharedDomain.ID) (*Statement, error)
	listCalls int
	getCalls  int
}

func (f *fakeSource) PartyType() PartyType { return f.partyType }

func (f *fakeSource) List(ctx context.Context, tenantID sharedDomain.ID, filt Filter) (Page, error) {
	f.listCalls++
	if f.listFn != nil {
		return f.listFn(ctx, tenantID, filt)
	}
	return Page{}, nil
}

func (f *fakeSource) Get(ctx context.Context, tenantID, statementID sharedDomain.ID) (*Statement, error) {
	f.getCalls++
	if f.getFn != nil {
		return f.getFn(ctx, tenantID, statementID)
	}
	return nil, nil
}

func statementWithPeriodEnd(id string, partyType PartyType, periodEnd time.Time) Statement {
	end := periodEnd
	return Statement{
		ID:        id,
		PartyType: partyType,
		PeriodEnd: &end,
	}
}

func TestReader_List_WithPartyType_DelegatesToOneSource(t *testing.T) {
	tenantID := sharedDomain.NewID()

	owner := &fakeSource{
		partyType: PartyOwner,
		listFn: func(_ context.Context, _ sharedDomain.ID, _ Filter) (Page, error) {
			return Page{Statements: []Statement{{ID: "owner-1"}}, TotalCount: 1}, nil
		},
	}
	renter := &fakeSource{
		partyType: PartyRenter,
		listFn: func(_ context.Context, _ sharedDomain.ID, _ Filter) (Page, error) {
			t.Fatal("renter source should not be called when filter restricts to owner")
			return Page{}, nil
		},
	}

	r := NewReader(owner, renter)

	pt := PartyOwner
	page, err := r.List(context.Background(), tenantID, Filter{PartyType: &pt})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if owner.listCalls != 1 {
		t.Errorf("expected owner source List called once, got %d", owner.listCalls)
	}
	if renter.listCalls != 0 {
		t.Errorf("expected renter source List not called, got %d", renter.listCalls)
	}
	if len(page.Statements) != 1 || page.Statements[0].ID != "owner-1" {
		t.Errorf("unexpected page contents: %+v", page)
	}
}

func TestReader_List_WithPartyType_UnknownSource_Errors(t *testing.T) {
	owner := &fakeSource{partyType: PartyOwner}
	r := NewReader(owner)

	pt := PartyRenter
	_, err := r.List(context.Background(), sharedDomain.NewID(), Filter{PartyType: &pt})
	if err == nil {
		t.Fatal("expected error for unregistered party type, got nil")
	}
}

func TestReader_List_NoPartyType_MergesSortedNewestFirstWithPaging(t *testing.T) {
	tenantID := sharedDomain.NewID()
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	owner := &fakeSource{
		partyType: PartyOwner,
		listFn: func(_ context.Context, _ sharedDomain.ID, f Filter) (Page, error) {
			// Caller must zero Limit/Offset before fanning out to each source.
			if f.Limit != 0 || f.Offset != 0 {
				t.Errorf("expected zeroed limit/offset passed to source, got limit=%d offset=%d", f.Limit, f.Offset)
			}
			return Page{
				Statements: []Statement{
					statementWithPeriodEnd("owner-oldest", PartyOwner, base),
					statementWithPeriodEnd("owner-newest", PartyOwner, base.AddDate(0, 0, 10)),
				},
				TotalCount: 2,
			}, nil
		},
	}
	renter := &fakeSource{
		partyType: PartyRenter,
		listFn: func(_ context.Context, _ sharedDomain.ID, _ Filter) (Page, error) {
			return Page{
				Statements: []Statement{
					statementWithPeriodEnd("renter-middle", PartyRenter, base.AddDate(0, 0, 5)),
				},
				TotalCount: 1,
			}, nil
		},
	}

	r := NewReader(owner, renter)

	// Merged order (newest period_end first): owner-newest, renter-middle, owner-oldest.
	page, err := r.List(context.Background(), tenantID, Filter{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page.TotalCount != 3 {
		t.Errorf("expected total count 3 (summed across sources), got %d", page.TotalCount)
	}
	wantOrder := []string{"owner-newest", "renter-middle", "owner-oldest"}
	if len(page.Statements) != len(wantOrder) {
		t.Fatalf("expected %d statements, got %d: %+v", len(wantOrder), len(page.Statements), page.Statements)
	}
	for i, id := range wantOrder {
		if page.Statements[i].ID != id {
			t.Errorf("position %d: expected %q, got %q", i, id, page.Statements[i].ID)
		}
	}

	// Now page across the merged set: limit=1, offset=1 should return just "renter-middle".
	page2, err := r.List(context.Background(), tenantID, Filter{Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(page2.Statements) != 1 || page2.Statements[0].ID != "renter-middle" {
		t.Errorf("expected single statement 'renter-middle' at offset 1, got %+v", page2.Statements)
	}
	if page2.TotalCount != 3 {
		t.Errorf("expected total count to remain the full merged total (3), got %d", page2.TotalCount)
	}
}

func TestReader_List_NoPartyType_SourceError_Propagates(t *testing.T) {
	owner := &fakeSource{
		partyType: PartyOwner,
		listFn: func(_ context.Context, _ sharedDomain.ID, _ Filter) (Page, error) {
			return Page{}, errors.New("boom")
		},
	}
	r := NewReader(owner)

	_, err := r.List(context.Background(), sharedDomain.NewID(), Filter{})
	if err == nil {
		t.Fatal("expected error to propagate from failing source")
	}
}

func TestReader_Get_DispatchesByPartyType(t *testing.T) {
	tenantID := sharedDomain.NewID()
	statementID := sharedDomain.NewID()

	owner := &fakeSource{
		partyType: PartyOwner,
		getFn: func(_ context.Context, _, _ sharedDomain.ID) (*Statement, error) {
			t.Fatal("owner source should not be called when Get targets renter")
			return nil, nil
		},
	}
	wantStatement := &Statement{ID: statementID.String(), PartyType: PartyRenter}
	renter := &fakeSource{
		partyType: PartyRenter,
		getFn: func(_ context.Context, _, gotID sharedDomain.ID) (*Statement, error) {
			if gotID != statementID {
				t.Errorf("expected statementID %s, got %s", statementID, gotID)
			}
			return wantStatement, nil
		},
	}

	r := NewReader(owner, renter)

	got, err := r.Get(context.Background(), tenantID, PartyRenter, statementID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != wantStatement {
		t.Errorf("expected the renter source's statement, got %+v", got)
	}
	if owner.getCalls != 0 {
		t.Errorf("expected owner source Get not called, got %d", owner.getCalls)
	}
	if renter.getCalls != 1 {
		t.Errorf("expected renter source Get called once, got %d", renter.getCalls)
	}
}

func TestReader_Get_UnknownPartyType_Errors(t *testing.T) {
	r := NewReader(&fakeSource{partyType: PartyOwner})
	_, err := r.Get(context.Background(), sharedDomain.NewID(), PartyRenter, sharedDomain.NewID())
	if err == nil {
		t.Fatal("expected error for unregistered party type, got nil")
	}
}

func TestNewReader_NilSource_Panics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected NewReader to panic on a nil source")
		}
	}()
	NewReader(&fakeSource{partyType: PartyOwner}, nil)
}

func TestNewReader_DuplicatePartyType_Panics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("expected NewReader to panic on duplicate party types")
		}
	}()
	NewReader(&fakeSource{partyType: PartyOwner}, &fakeSource{partyType: PartyOwner})
}
