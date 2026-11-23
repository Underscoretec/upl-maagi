package resolvers

import (
	"context"
	"errors"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

// ─── Fakes ───────────────────────────────────────────────────────────────────

type fakePackCurrencyReader struct {
	currency string
	err      error
}

func (f fakePackCurrencyReader) GetDefaultCurrencyForTenant(_ context.Context, _ sharedDomain.ID) (string, error) {
	return f.currency, f.err
}

// ─── Constructor ─────────────────────────────────────────────────────────────

func TestNewCurrencyResolver_NilReader_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic on nil reader")
		}
	}()
	_ = NewCurrencyResolver(nil)
}

// ─── Resolve ─────────────────────────────────────────────────────────────────
//
// Contract:
//   - Pack contributes a currency (non-empty)     → resolver returns it verbatim
//   - Pack contributes empty (no L1 currency)     → resolver returns PlatformDefaultCurrency
//   - Pack reader errors                          → resolver propagates the error
//
// The platform default is a *floor*, not a fallback — resolution never
// returns an empty string. Consumers can treat the return value as always-safe.

func TestCurrencyResolve_PackContributesXOF_ReturnsXOF(t *testing.T) {
	r := NewCurrencyResolver(fakePackCurrencyReader{currency: "XOF"})

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "XOF" {
		t.Errorf("Resolve = %q, want %q", got, "XOF")
	}
}

func TestCurrencyResolve_PackContributesEUR_ReturnsEUR(t *testing.T) {
	// Proves the resolver doesn't hardcode XOF — the pack layer wins whatever
	// currency it declares, so a France pack returning EUR flows through.
	r := NewCurrencyResolver(fakePackCurrencyReader{currency: "EUR"})

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != "EUR" {
		t.Errorf("Resolve = %q, want %q", got, "EUR")
	}
}

func TestCurrencyResolve_PackContributesEmpty_ReturnsPlatformDefault(t *testing.T) {
	// Tenant has no country / pack has no currency configured. The resolver
	// must never return "" — it falls through to PlatformDefaultCurrency
	// so consumers can safely rely on the value.
	r := NewCurrencyResolver(fakePackCurrencyReader{currency: ""})

	got, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err != nil {
		t.Fatalf("Resolve: unexpected error: %v", err)
	}
	if got != PlatformDefaultCurrency {
		t.Errorf("Resolve = %q, want PlatformDefaultCurrency=%q", got, PlatformDefaultCurrency)
	}
}

func TestCurrencyResolve_PackReaderError_Propagates(t *testing.T) {
	// Genuine I/O failure — surface it, don't swallow.
	sentinel := errors.New("pack-store-down")
	r := NewCurrencyResolver(fakePackCurrencyReader{err: sentinel})

	_, err := r.Resolve(context.Background(), sharedDomain.ID{})
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error to propagate, got %v", err)
	}
}

// PlatformDefaultCurrency itself is a documented invariant — pin it here so
// a rename or reassignment is caught before it silently changes every
// tenant's default currency.
func TestPlatformDefaultCurrency_IsXOF(t *testing.T) {
	if PlatformDefaultCurrency != "XOF" {
		t.Errorf("PlatformDefaultCurrency = %q, want %q — this constant is load-bearing; changing it changes every tenant's floor currency",
			PlatformDefaultCurrency, "XOF")
	}
}
