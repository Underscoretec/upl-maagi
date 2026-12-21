package domain

import (
	"context"
	"testing"
)

func TestPartyTitlesPolicy(t *testing.T) {
	ctx := context.Background()
	tenant := NewID()
	if !PartyTitlesShown(ctx, tenant) || TitleIfShown(ctx, tenant, "mrs") != "mrs" {
		t.Fatal("titles are shown without a policy")
	}
	SetPartyTitlesPolicy(func(context.Context, ID) bool { return false })
	defer SetPartyTitlesPolicy(nil)
	if PartyTitlesShown(ctx, tenant) || TitleIfShown(ctx, tenant, "mrs") != "" {
		t.Fatal("an agency that turned titles off gets none")
	}
}
