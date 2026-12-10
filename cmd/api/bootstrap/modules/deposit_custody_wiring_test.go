package modules

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	tenantDomain "maagi/internal/modules/tenant/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeSnap struct{ ov map[string]any }

func (f fakeSnap) GetConfigLayerSnapshot(context.Context, sharedDomain.ID) (tenantDomain.ConfigLayerSnapshot, error) {
	return tenantDomain.ConfigLayerSnapshot{Overrides: f.ov}, nil
}

type fakeCustodyPack struct{ v string }

func (f fakeCustodyPack) GetDepositCustodyForTenant(context.Context, sharedDomain.ID) (string, error) {
	return f.v, nil
}

func TestDepositCustodyDefault_AgencyOverCountryOverPlatform(t *testing.T) {
	ctx, tenant := context.Background(), sharedDomain.NewID()

	got, err := depositCustodyDefaultAdapter{}.DefaultDepositCustody(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, rentalDomain.DepositHeldByAgency, got, "platform default")

	ci := depositCustodyDefaultAdapter{snap: fakeSnap{}, pack: fakeCustodyPack{v: "held_by_owner"}}
	got, err = ci.DefaultDepositCustody(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, rentalDomain.DepositHeldByOwner, got, "country default (CI)")

	ci.snap = fakeSnap{ov: map[string]any{depositCustodyKey: "held_by_agency"}}
	got, err = ci.DefaultDepositCustody(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, rentalDomain.DepositHeldByAgency, got, "the agency's own choice wins")
}

type fakeReconciledGoLive struct{ gl financialServices.GoLive }

func (f fakeReconciledGoLive) GoLiveForTenant(context.Context, sharedDomain.ID) (financialServices.GoLive, error) {
	return f.gl, nil
}

// The agency's go-live setting wins (it is set before an import and survives a
// tenant clear); the latest reconciliation's go-live is the fallback.
func TestGoLiveAdapter_SettingThenReconciliation(t *testing.T) {
	ctx, tenant := context.Background(), sharedDomain.NewID()
	dec := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	jan := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	a := goLiveAdapter{settings: fakeSnap{ov: map[string]any{goLiveKey: "2026-12"}}, reconciled: fakeReconciledGoLive{financialServices.GoLive{Month: jan}}}
	got, err := a.GoLiveForTenant(ctx, tenant)
	require.NoError(t, err)
	assert.Equal(t, financialServices.GoLive{Month: dec}, got)

	a.settings = fakeSnap{ov: map[string]any{goLiveKey: "hold"}}
	got, _ = a.GoLiveForTenant(ctx, tenant)
	assert.Equal(t, financialServices.GoLive{Hold: true}, got, "an import being validated: nothing is billed")

	a.settings = fakeSnap{}
	got, _ = a.GoLiveForTenant(ctx, tenant)
	assert.Equal(t, financialServices.GoLive{Month: jan}, got, "no setting: the reconciliation's go-live")

	a.settings = fakeSnap{ov: map[string]any{goLiveKey: "December"}}
	a.reconciled = nil
	got, _ = a.GoLiveForTenant(ctx, tenant)
	assert.Equal(t, financialServices.GoLive{}, got, "an unreadable value is no go-live")
}
