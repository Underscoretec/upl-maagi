package resolvers

import (
	"context"
	"errors"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakePackDialCodeReader struct {
	dialCode string
	err      error
}

func (f fakePackDialCodeReader) GetDefaultDialCodeForTenant(_ context.Context, _ sharedDomain.ID) (string, error) {
	return f.dialCode, f.err
}

// ─── Constructor ─────────────────────────────────────────────────────────────

func TestNewDialCodeResolver_NilReader_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil reader")
		}
	}()
	_ = NewDialCodeResolver(nil)
}

// ─── Resolve ─────────────────────────────────────────────────────────────────
//
// Contract:
//   - Pack contributes a dial code (non-empty)     → resolver returns it verbatim
//   - Pack contributes empty (no L1 dial code)     → resolver returns "" (no floor)
//   - Pack reader errors                           → resolver propagates the error
//
// Unlike CurrencyResolver there is NO platform-default floor. An empty
// return means "no pack contribution; consumers should require full E.164
// input from the user rather than assume any specific country". This is
// intentional — silently defaulting overseas tenants to +225 or +33 would
// re-introduce the exact class of bug that item #1 fixed (phone-mangling
// heuristics).

func TestDialCodeResolve_PackContributesCI_ReturnsPlus225(t *testing.T) {
	r := NewDialCodeResolver(fakePackDialCodeReader{dialCode: "+225"})
	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "+225" {
		t.Errorf("Resolve = %q, want %q", got, "+225")
	}
}

func TestDialCodeResolve_PackContributesFrance_ReturnsPlus33(t *testing.T) {
	// Proves the resolver doesn't hardcode +225 — the France pack's dial
	// code flows through unchanged.
	r := NewDialCodeResolver(fakePackDialCodeReader{dialCode: "+33"})
	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "+33" {
		t.Errorf("Resolve = %q, want %q", got, "+33")
	}
}

func TestDialCodeResolve_PackContributesEmpty_ReturnsEmpty(t *testing.T) {
	// Tenant has no country / pack has no dial code configured. The
	// resolver returns "" — the frontend then knows to REQUIRE full
	// E.164 from the user (no silent country prefix injection).
	r := NewDialCodeResolver(fakePackDialCodeReader{dialCode: ""})
	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "" {
		t.Errorf("Resolve = %q, want empty string (no L0 floor)", got)
	}
}

func TestDialCodeResolve_PackReaderError_Propagates(t *testing.T) {
	sentinel := errors.New("pack-store-down")
	r := NewDialCodeResolver(fakePackDialCodeReader{err: sentinel})
	_, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error to propagate, got %v", err)
	}
}
