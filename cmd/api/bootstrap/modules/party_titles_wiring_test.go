package modules

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	sharedDomain "maagi/internal/shared/domain"
)

type fakeTitlesPack struct{ v *bool }

func (f fakeTitlesPack) GetPartyTitlesForTenant(context.Context, sharedDomain.ID) (*bool, error) {
	return f.v, nil
}

func TestPartyTitlesAdapter_AgencyThenCountryThenOn(t *testing.T) {
	ctx, tenant := context.Background(), sharedDomain.NewID()
	off, on := false, true

	assert.True(t, partyTitlesAdapter{snap: fakeSnap{}, pack: fakeTitlesPack{}}.Shown(ctx, tenant), "platform default: titles on")
	assert.False(t, partyTitlesAdapter{snap: fakeSnap{}, pack: fakeTitlesPack{v: &off}}.Shown(ctx, tenant), "the country turned them off")
	assert.True(t, partyTitlesAdapter{snap: fakeSnap{ov: map[string]any{partyTitlesKey: true}}, pack: fakeTitlesPack{v: &off}}.Shown(ctx, tenant), "the agency's choice wins")
	assert.False(t, partyTitlesAdapter{snap: fakeSnap{ov: map[string]any{partyTitlesKey: false}}, pack: fakeTitlesPack{v: &on}}.Shown(ctx, tenant))
}
