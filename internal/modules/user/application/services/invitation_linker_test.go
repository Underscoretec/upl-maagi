package services

import (
	"context"
	"testing"

	"maagi/internal/shared/domain"
)

type fakeLinker struct {
	called   bool
	gotTID   domain.ID
	gotUID   domain.ID
	gotEmail string
}

func (f *fakeLinker) LinkOnAccept(_ context.Context, tenantID, userID domain.ID, email string) error {
	f.called = true
	f.gotTID = tenantID
	f.gotUID = userID
	f.gotEmail = email
	return nil
}

// TestRegisterLinker covers the party-type InvitationLinker seam (unified
// invitation flow Phase 1): a linker registered for a party_type is retrievable
// and dispatches with the given args; unregistered party types resolve to nil
// (a no-op dispatch).
func TestRegisterLinker(t *testing.T) {
	s := &TeamInvitationService{}
	f := &fakeLinker{}
	s.RegisterLinker("renter", f)

	linker := s.linkers["renter"]
	if linker == nil {
		t.Fatalf("expected a linker registered under party_type=renter")
	}

	tid, uid := domain.NewID(), domain.NewID()
	if err := linker.LinkOnAccept(context.Background(), tid, uid, "renter@example.com"); err != nil {
		t.Fatalf("LinkOnAccept: %v", err)
	}
	if !f.called || f.gotTID != tid || f.gotUID != uid || f.gotEmail != "renter@example.com" {
		t.Fatalf("linker not invoked with expected args: %+v", f)
	}

	if s.linkers["staff"] != nil {
		t.Fatalf("did not expect a linker for an unregistered party type")
	}
}
