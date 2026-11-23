package services

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedDomain "maagi/internal/shared/domain"
)

// fakeCodeResolver is a deterministic ClientCodeResolver shared across the
// numberer + statement-issuer unit tests.
type fakeCodeResolver struct{ code string }

func (f fakeCodeResolver) ResolveClientCode(context.Context, sharedDomain.ID, sharedDomain.ID) (string, error) {
	return f.code, nil
}

// The numberer is a pgx-only numberer (NextOnTx): the scheme read + gap-free
// counter reservation + template formatting are covered by the numbering package
// tests and the sqlc_pilot NextOnTx integration tests. What is unit-testable
// without a DB is the client-code resolution — resolver precedence + the stable
// id-derived fallback that feeds the {RENTER_CODE}/{CLIENT_CODE} tokens.

func idCodeFallback(id sharedDomain.ID) string {
	return strings.ToUpper(strings.ReplaceAll(id.String(), "-", ""))[:6]
}

func TestInvoiceNumberer_ResolveClientCode_FallbackNoResolver(t *testing.T) {
	n := NewInvoiceNumberer()
	clientID := sharedDomain.NewID()

	got := n.ResolveClientCode(context.Background(), sharedDomain.NewID(), clientID)
	assert.Equal(t, idCodeFallback(clientID), got, "no resolver → stable id-derived fallback")
}

func TestInvoiceNumberer_ResolveClientCode_UsesResolver(t *testing.T) {
	n := NewInvoiceNumberer().WithClientCodeResolver(fakeCodeResolver{code: "R-JJ99Z"})

	got := n.ResolveClientCode(context.Background(), sharedDomain.NewID(), sharedDomain.NewID())
	assert.Equal(t, "R-JJ99Z", got, "resolved code wins over the id fallback")
}

func TestInvoiceNumberer_ResolveClientCode_EmptyResolverFallsBack(t *testing.T) {
	n := NewInvoiceNumberer().WithClientCodeResolver(fakeCodeResolver{code: ""})
	clientID := sharedDomain.NewID()

	got := n.ResolveClientCode(context.Background(), sharedDomain.NewID(), clientID)
	assert.Equal(t, idCodeFallback(clientID), got, "empty resolved code → fall back to the id-derived code")
}
