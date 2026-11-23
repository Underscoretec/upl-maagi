package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedDomain "maagi/internal/shared/domain"
)

// The receipt numberer is pgx-only (Next): scheme read + gap-free counter
// reservation + template formatting are covered by the numbering package tests
// and the sqlc_pilot receipt write integration test. What is unit-testable
// without a DB is the code resolution — resolver precedence + the stable
// id-derived fallback feeding the {RENTER_CODE}/{CLIENT_CODE} tokens (same
// shape as StatementNumberer.ResolveRenterCode).

func TestReceiptNumberer_ResolveCode_FallbackNoResolver(t *testing.T) {
	n := NewReceiptNumberer()
	id := sharedDomain.NewID()

	got := n.ResolveCode(context.Background(), sharedDomain.NewID(), id)
	assert.Equal(t, idCodeFallback(id), got, "no resolver → stable id-derived fallback")
}

func TestReceiptNumberer_ResolveCode_UsesResolver(t *testing.T) {
	n := NewReceiptNumberer().WithClientCodeResolver(fakeCodeResolver{code: "R-JJ99Z"})

	got := n.ResolveCode(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.Equal(t, "R-JJ99Z", got, "resolved code wins over the id fallback")
}

func TestReceiptNumberer_ResolveCode_EmptyResolverFallsBack(t *testing.T) {
	n := NewReceiptNumberer().WithClientCodeResolver(fakeCodeResolver{code: ""})
	id := sharedDomain.NewID()

	got := n.ResolveCode(context.Background(), sharedDomain.NewID(), id)
	assert.Equal(t, idCodeFallback(id), got, "empty resolved code → fall back to the id-derived code")
}

// Next requires an ambient pgx transaction (see StatementNumberer.Next) — with
// none in ctx it must fail loudly rather than silently mint an unscoped number.
func TestReceiptNumberer_Next_NoTxInContext(t *testing.T) {
	n := NewReceiptNumberer()
	_, err := n.Next(context.Background(), sharedDomain.NewID(), "R-1")
	assert.Error(t, err, "Next without an ambient tx must fail loud, never silently number outside WithinTenantTx")
}
