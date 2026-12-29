package domain

import (
	"context"
	"testing"

	sharedDomain "maagi/internal/shared/domain"
)

func TestExpenseBearerScope_RoundTrip(t *testing.T) {
	if bt, id := ExpenseBearerScopeFromContext(context.Background()); bt != "" || id != nil {
		t.Fatalf("no scope expected, got %q %v", bt, id)
	}
	if ctx := WithExpenseBearerScope(context.Background(), "", nil); ctx != context.Background() {
		t.Error("an empty scope must leave the context unchanged")
	}
	owner := sharedDomain.NewID()
	ctx := WithExpenseBearerScope(context.Background(), ExpenseBearerOwner, &owner)
	bt, id := ExpenseBearerScopeFromContext(ctx)
	if bt != ExpenseBearerOwner || id == nil || *id != owner {
		t.Errorf("scope lost: %q %v", bt, id)
	}
}
