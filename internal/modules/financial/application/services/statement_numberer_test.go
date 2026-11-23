package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedDomain "maagi/internal/shared/domain"
)

// The statement numberer is pgx-only (NextOnTx): scheme read + gap-free counter
// reservation + template formatting are covered by the numbering package tests
// and the sqlc_pilot renter-statement write integration test. What is
// unit-testable without a DB is the renter-code resolution — resolver precedence
// + the stable id-derived fallback feeding the {RENTER_CODE}/{CLIENT_CODE} tokens.

func TestStatementNumberer_ResolveRenterCode_FallbackNoResolver(t *testing.T) {
	n := NewStatementNumberer()
	renterID := sharedDomain.NewID()

	got := n.ResolveRenterCode(context.Background(), sharedDomain.NewID(), renterID)
	assert.Equal(t, idCodeFallback(renterID), got, "no resolver → stable id-derived fallback")
}

func TestStatementNumberer_ResolveRenterCode_UsesResolver(t *testing.T) {
	n := NewStatementNumberer().WithClientCodeResolver(fakeCodeResolver{code: "R-JJ99Z"})

	got := n.ResolveRenterCode(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.Equal(t, "R-JJ99Z", got, "resolved code wins over the id fallback")
}

func TestStatementNumberer_ResolveRenterCode_EmptyResolverFallsBack(t *testing.T) {
	n := NewStatementNumberer().WithClientCodeResolver(fakeCodeResolver{code: ""})
	renterID := sharedDomain.NewID()

	got := n.ResolveRenterCode(context.Background(), sharedDomain.NewID(), renterID)
	assert.Equal(t, idCodeFallback(renterID), got, "empty resolved code → fall back to the id-derived code")
}
