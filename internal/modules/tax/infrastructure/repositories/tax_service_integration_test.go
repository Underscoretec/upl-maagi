//go:build integration

package repositories_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/encryption"
)

// Property tax redesign P0.5e against real Postgres with FORCE RLS: the agency's prices, what an owner signed for,
// work recorded once per source and removable only while not charged, the property a charge is booked on, the time on
// tax tasks.
func TestTaxServices_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	keys, err := encryption.NewLocalKeyProvider(nil)
	require.NoError(t, err)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryption.NewFieldEncryptor(keys))
	dossiers := repositories.NewSqlcDossierRepository(pool)
	assets := repositories.NewSqlcTaxableAssetRepository(pool)
	svc := repositories.NewSqlcTaxServiceRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()
	now := time.Now().UTC()

	owner := itSeedOwner(t, pool, tenantID, "OWN-SVC")
	villa := itSeedProperty(t, pool, tenantID, owner, "Villa Services")

	// Prices: upsert per service.
	require.NoError(t, svc.SetPrices(ctx, tenantID, []interfaces.TaxServicePrice{{Service: taxDomain.ServiceCertificate, Amount: 15_000, Currency: "XOF"}}, user, now))
	require.NoError(t, svc.SetPrices(ctx, tenantID, []interfaces.TaxServicePrice{{Service: taxDomain.ServiceCertificate, Amount: 12_000, Currency: "XOF"}}, user, now))
	prices, err := svc.Prices(ctx, tenantID)
	require.NoError(t, err)
	require.Len(t, prices, 1)
	assert.Equal(t, int64(12_000), prices[0].Amount)
	none, err := svc.Prices(itCtx(otherTenant), otherTenant)
	require.NoError(t, err)
	assert.Empty(t, none, "row-level security")

	// What the owner signed for: replaced as a whole.
	signed := time.Date(now.Year(), 1, 2, 0, 0, 0, 0, time.UTC)
	require.NoError(t, svc.ReplaceOwnerServices(ctx, tenantID, owner, []interfaces.TaxServicePrice{
		{Service: taxDomain.ServiceCertificate, Amount: 10_000, Currency: "XOF", SignedOn: &signed},
		{Service: taxDomain.ServiceCollection, Amount: 5_000, Currency: "XOF", SignedOn: &signed}}, user, now))
	require.NoError(t, svc.ReplaceOwnerServices(ctx, tenantID, owner, []interfaces.TaxServicePrice{
		{Service: taxDomain.ServiceCertificate, Amount: 9_000, Currency: "XOF", SignedOn: &signed}}, user, now))
	os, err := svc.OwnerServices(ctx, tenantID, owner)
	require.NoError(t, err)
	require.Len(t, os, 1)
	assert.Equal(t, int64(9_000), os[0].Amount)
	assert.Equal(t, signed, *os[0].SignedOn)

	// Work: once per owner, service and source; removable only while not charged.
	it := &taxDomain.TaxServiceItem{ID: sharedDomain.NewID(), TenantID: tenantID, OwnerID: owner, Service: taxDomain.ServiceCertificate, FiscalYear: now.Year(),
		Quantity: 1, UnitAmount: 9_000, Amount: 9_000, Currency: "XOF", Description: "Attestation", SourceKey: "certificate:x", PerformedOn: signed,
		CreatedBy: &user, CreatedAt: now}
	ok, err := svc.InsertItem(ctx, it)
	require.NoError(t, err)
	assert.True(t, ok)
	dup := *it
	dup.ID = sharedDomain.NewID()
	ok, err = svc.InsertItem(ctx, &dup)
	require.NoError(t, err)
	assert.False(t, ok, "the same work once")
	tx := sharedDomain.NewID()
	require.NoError(t, svc.SetItemTransaction(ctx, tenantID, it.ID, tx))
	deleted, err := svc.DeleteItem(ctx, tenantID, it.ID)
	require.NoError(t, err)
	assert.False(t, deleted, "a charged piece of work stays")
	got, err := svc.GetItem(ctx, tenantID, it.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, tx, *got.TransactionID)
	year := now.Year()
	items, err := svc.Items(ctx, tenantID, &owner, &year)
	require.NoError(t, err)
	assert.Len(t, items, 1)

	// The property a charge is booked on: one of the owner's tax files.
	prop, err := svc.OwnerTaxProperty(ctx, tenantID, owner, nil)
	require.NoError(t, err)
	assert.Nil(t, prop, "no tax file yet")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	require.NoError(t, accounts.Create(ctx, profile))
	asset, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Villa Services", "TF 9", user)
	require.NoError(t, err)
	require.NoError(t, assets.Create(ctx, asset))
	link, err := taxDomain.NewTaxableAssetProperty(tenantID, asset.ID, villa, nil, user)
	require.NoError(t, err)
	require.NoError(t, assets.AddProperty(ctx, link))
	fy, err := taxDomain.NewFiscalYear(tenantID, "CI", year, "ci-test", user)
	require.NoError(t, err)
	d, err := taxDomain.NewAnnualDossier(tenantID, fy.ID, asset.ID, owner, &profile.ID, nil, "XOF", 0, taxDomain.DossierOriginManual, user)
	require.NoError(t, err)
	_, err = dossiers.SaveYearDossiers(ctx, fy, true, []*taxDomain.AnnualDossier{d})
	require.NoError(t, err)
	prop, err = svc.OwnerTaxProperty(ctx, tenantID, owner, &profile.ID)
	require.NoError(t, err)
	require.NotNil(t, prop)
	assert.Equal(t, villa, *prop)

	names, err := svc.OwnerNames(ctx, tenantID, []sharedDomain.ID{owner})
	require.NoError(t, err)
	assert.NotEmpty(t, names[owner].Code)
	assert.Equal(t, "mrs", names[owner].Salutation)
	minutes, err := svc.TaskMinutes(ctx, tenantID, year)
	require.NoError(t, err)
	assert.Empty(t, minutes)
}
