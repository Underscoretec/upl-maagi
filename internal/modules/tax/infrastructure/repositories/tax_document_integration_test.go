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

// Property tax redesign P0.5b against real Postgres with FORCE RLS: a taxpayer's document facts, document items and
// requests, the tax office list, the taxpayers missing the year's statement, and certificates.
func TestTaxDocuments_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	keys, err := encryption.NewLocalKeyProvider(nil)
	require.NoError(t, err)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryption.NewFieldEncryptor(keys))
	dossiers := repositories.NewSqlcDossierRepository(pool)
	assets := repositories.NewSqlcTaxableAssetRepository(pool)
	docs := repositories.NewSqlcTaxDocumentRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()

	owner := itSeedOwner(t, pool, tenantID, "OWN-DOC")
	villa := itSeedProperty(t, pool, tenantID, owner, "Villa Documents")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	post := "908"
	profile.AccountingPost = &post
	require.NoError(t, accounts.Create(ctx, profile))
	asset, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Villa Documents", "TF 777", user)
	require.NoError(t, err)
	require.NoError(t, assets.Create(ctx, asset))
	link, err := taxDomain.NewTaxableAssetProperty(tenantID, asset.ID, villa, nil, user)
	require.NoError(t, err)
	require.NoError(t, assets.AddProperty(ctx, link))
	year := time.Now().UTC().Year()
	fy, err := taxDomain.NewFiscalYear(tenantID, "CI", year, "ci-test", user)
	require.NoError(t, err)
	d, err := taxDomain.NewAnnualDossier(tenantID, fy.ID, asset.ID, owner, &profile.ID, nil, "XOF", 0, taxDomain.DossierOriginManual, user)
	require.NoError(t, err)
	_, err = dossiers.SaveYearDossiers(ctx, fy, true, []*taxDomain.AnnualDossier{d})
	require.NoError(t, err)

	facts, err := docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	require.NotNil(t, facts)
	assert.Equal(t, "CI", facts.CountryCode)
	assert.Equal(t, "908", facts.AccountingPost)
	assert.Equal(t, "mrs", facts.OwnerSalutation, "the owner's title, as on every list")
	assert.Equal(t, year, facts.FirstYear)
	require.Len(t, facts.Dossiers, 1)
	assert.Nil(t, facts.Dossiers[0].NoticeID, "no notice yet")
	assert.Contains(t, facts.Dossiers[0].Properties, "Villa Documents")
	// A payment by the owner without its receipt is a receipt to collect.
	records := repositories.NewSqlcTaxPaymentRecordRepository(pool)
	_, err = records.Insert(ctx, []*interfaces.TaxPaymentRecord{{ID: sharedDomain.NewID(), TenantID: tenantID, ProfileID: profile.ID, DossierID: d.ID,
		Source: taxDomain.PaymentSourceOwnerDirect, Status: string(taxDomain.PaymentStatusCompleted), Number: "OWN-DOC-1", Amount: 50_000, Currency: "XOF",
		PaidOn: time.Date(year, 3, 1, 0, 0, 0, 0, time.UTC), PaidBy: "owner", ReceiptStatus: taxDomain.ReceiptMissing, TaxYear: year, CreatedBy: user}})
	require.NoError(t, err)
	facts, err = docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	require.Len(t, facts.Receipts, 1)
	assert.Equal(t, "owner", facts.Receipts[0].PaymentKind)
	assert.False(t, facts.Receipts[0].Held)
	assert.Nil(t, facts.Receipts[0].ReceiptID)

	none, err := docs.TaxpayerDocumentFacts(itCtx(otherTenant), otherTenant, profile.ID)
	require.NoError(t, err)
	assert.Nil(t, none, "row-level security")

	// The year's statement is missing and not asked for.
	missing, err := docs.TaxpayersMissingYearStatement(ctx, tenantID, year)
	require.NoError(t, err)
	require.Len(t, missing, 1)
	assert.Equal(t, "mrs", missing[0].OwnerSalutation)
	assert.Equal(t, profile.ID, missing[0].TaxpayerProfileID)

	// Asked for at the tax office: on the office list, and no longer "missing, not asked for".
	reqID := sharedDomain.NewID()
	now := time.Now().UTC()
	require.NoError(t, docs.InsertRequest(ctx, interfaces.DocumentRequest{ID: reqID, TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner,
		RequestedFrom: taxDomain.RequestedFromTaxOffice, SentAt: &now, CreatedBy: user, CreatedAt: now}))
	dossierID := d.ID
	items := []taxDomain.DocumentItem{
		{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner, Key: taxDomain.StatementDocumentKey(year),
			Kind: taxDomain.DocumentStatement, FiscalYear: year, AccountingPost: "908", Status: taxDomain.DocumentRequested,
			RequestedFrom: taxDomain.RequestedFromTaxOffice, RequestID: &reqID, By: user, At: now},
		{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner, Key: taxDomain.NoticeDocumentKey(dossierID),
			Kind: taxDomain.DocumentNotice, FiscalYear: year, DossierID: &dossierID, AccountingPost: "908", Status: taxDomain.DocumentRequested,
			RequestedFrom: taxDomain.RequestedFromTaxOffice, RequestID: &reqID, By: user, At: now},
	}
	require.NoError(t, docs.UpsertItems(ctx, items))
	office, err := docs.OfficeItems(ctx, tenantID)
	require.NoError(t, err)
	require.Len(t, office, 2)
	assert.Equal(t, "908", office[0].AccountingPost)
	assert.Equal(t, "mrs", office[0].OwnerSalutation)
	missing, err = docs.TaxpayersMissingYearStatement(ctx, tenantID, year)
	require.NoError(t, err)
	assert.Empty(t, missing)

	// Marking one not available replaces its state (one row per document).
	items[0].Status, items[0].RequestedFrom, items[0].RequestID, items[0].Reason = taxDomain.DocumentNotAvailable, "", nil, "Not issued this year"
	require.NoError(t, docs.UpsertItems(ctx, items[:1]))
	facts, err = docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	require.Len(t, facts.Items, 2)
	office, err = docs.OfficeItems(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, office, 1)
	require.NoError(t, docs.DeleteItem(ctx, tenantID, profile.ID, taxDomain.StatementDocumentKey(year)))
	facts, err = docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	assert.Len(t, facts.Items, 1)

	// Certificates.
	issued := time.Date(year, 3, 1, 0, 0, 0, 0, time.UTC)
	valid := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC)
	cert := &taxDomain.TaxCertificate{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner, Kind: "tax_compliance",
		FiscalYear: year - 1, IssuedOn: &issued, ValidUntil: &valid, CreatedBy: user, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, docs.InsertCertificate(ctx, cert))
	file := sharedDomain.NewID()
	cert.FileID, cert.IssuingOffice = &file, "Centre des impôts"
	require.NoError(t, docs.UpdateCertificate(ctx, cert))
	got, err := docs.GetCertificate(ctx, tenantID, cert.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, file, *got.FileID)
	assert.Equal(t, valid, *got.ValidUntil)
	facts, err = docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	assert.Len(t, facts.Certificates, 1)
	require.NoError(t, docs.DeleteCertificate(ctx, tenantID, cert.ID))
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, docs.DeleteCertificate(ctx, tenantID, cert.ID), &fe)
	assert.Equal(t, taxDomain.ErrCodeCertificateNotFound, fe.Code)
	assert.Equal(t, "TF 777", facts.Dossiers[0].AssetReference, "the asset's reference for the visit sheet")

	// P0.5b2: a request to the owner, the owner's answer, the reminder list.
	ownerReq := sharedDomain.NewID()
	sent := now.Add(-8 * 24 * time.Hour)
	require.NoError(t, docs.InsertRequest(ctx, interfaces.DocumentRequest{ID: ownerReq, TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner,
		RequestedFrom: taxDomain.RequestedFromOwner, Note: "Please", SentAt: &sent, CreatedBy: user, CreatedAt: sent}))
	statementKey := taxDomain.StatementDocumentKey(year)
	require.NoError(t, docs.UpsertItems(ctx, []taxDomain.DocumentItem{{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID,
		OwnerID: owner, Key: statementKey, Kind: taxDomain.DocumentStatement, FiscalYear: year, AccountingPost: "908",
		Status: taxDomain.DocumentRequested, RequestedFrom: taxDomain.RequestedFromOwner, RequestID: &ownerReq, By: user, At: sent}}))
	gotReq, err := docs.GetRequest(ctx, tenantID, ownerReq)
	require.NoError(t, err)
	require.NotNil(t, gotReq)
	assert.Equal(t, "Please", gotReq.Note)
	remind, err := docs.OwnerRequestsToRemind(ctx, tenantID, now.Add(-7*24*time.Hour))
	require.NoError(t, err)
	require.Len(t, remind, 1)
	reqItems, err := docs.RequestItems(ctx, tenantID, ownerReq)
	require.NoError(t, err)
	assert.Len(t, reqItems, 1)
	ownerItems, err := docs.OwnerItems(ctx, tenantID)
	require.NoError(t, err)
	require.Len(t, ownerItems, 1)
	assert.Equal(t, "mrs", ownerItems[0].OwnerSalutation)
	assert.Equal(t, taxDomain.DocumentRequested, ownerItems[0].Status)

	ok, err := docs.SetOwnerAnswer(ctx, tenantID, profile.ID, sharedDomain.NewID(), statementKey, taxDomain.DocumentReceived, &file, "", now)
	require.NoError(t, err)
	assert.False(t, ok, "only the owner asked")
	ok, err = docs.SetOwnerAnswer(ctx, tenantID, profile.ID, owner, statementKey, taxDomain.DocumentReceived, &file, "", now)
	require.NoError(t, err)
	assert.True(t, ok)
	remind, err = docs.OwnerRequestsToRemind(ctx, tenantID, now.Add(-7*24*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, remind, "answered: no reminder")
	facts, err = docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	for _, it := range facts.Items {
		if it.Key == statementKey {
			assert.Equal(t, taxDomain.DocumentReceived, it.Status)
			require.NotNil(t, it.FileID)
			require.NotNil(t, it.ReceivedAt)
		}
	}
	// Sent back: the owner's file is dropped.
	require.NoError(t, docs.UpsertItems(ctx, []taxDomain.DocumentItem{{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID,
		OwnerID: owner, Key: statementKey, Kind: taxDomain.DocumentStatement, FiscalYear: year, AccountingPost: "908",
		Status: taxDomain.DocumentRequested, RequestedFrom: taxDomain.RequestedFromOwner, RequestID: &ownerReq, Reason: "unreadable", By: user, At: now}}))
	facts, err = docs.TaxpayerDocumentFacts(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	for _, it := range facts.Items {
		if it.Key == statementKey {
			assert.Nil(t, it.FileID)
			assert.Nil(t, it.ReceivedAt)
		}
	}
	require.NoError(t, docs.SetRequestReminded(ctx, tenantID, ownerReq, now))
	remind, err = docs.OwnerRequestsToRemind(ctx, tenantID, now.Add(-7*24*time.Hour))
	require.NoError(t, err)
	assert.Empty(t, remind, "reminded once")
	profiles, err := docs.OwnerProfiles(ctx, tenantID, owner)
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{profile.ID}, profiles)

	// Authorizations: one live per taxpayer, revoked frees the place, row-level security.
	auths := repositories.NewSqlcTaxAuthorizationRepository(pool)
	signed := time.Date(year, 2, 1, 0, 0, 0, 0, time.UTC)
	auth := &taxDomain.TaxAuthorization{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner,
		Kinds: []string{"notice", "statement"}, Source: taxDomain.AuthorizationFromContract, Status: taxDomain.AuthorizationApproved,
		ContractSignedOn: &signed, ValidFrom: signed, ApprovedAt: &signed, ApprovedBy: &user, ApprovedFrom: "contract", CreatedBy: user, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, auths.Insert(ctx, auth))
	second := *auth
	second.ID = sharedDomain.NewID()
	require.ErrorAs(t, auths.Insert(ctx, &second), &fe)
	assert.Equal(t, taxDomain.ErrCodeAuthorizationExists, fe.Code)
	live, err := auths.Live(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	require.NotNil(t, live)
	assert.Equal(t, []string{"notice", "statement"}, live.Kinds)
	assert.True(t, live.Covers("notice", now))
	other, err := auths.Live(itCtx(otherTenant), otherTenant, profile.ID)
	require.NoError(t, err)
	assert.Nil(t, other, "row-level security")
	require.NoError(t, live.Revoke(user, now))
	require.NoError(t, auths.UpdateStatus(ctx, live))
	live, err = auths.Live(ctx, tenantID, profile.ID)
	require.NoError(t, err)
	assert.Nil(t, live)
	require.NoError(t, auths.Insert(ctx, &second), "a new one once the first is revoked")
	list, err := auths.List(ctx, tenantID, nil, &owner)
	require.NoError(t, err)
	assert.Len(t, list, 2)

	// The file of a held document, for the owner portal: only on the taxpayer's own record.
	certFile := sharedDomain.NewID()
	held := &taxDomain.TaxCertificate{ID: sharedDomain.NewID(), TenantID: tenantID, TaxpayerProfileID: profile.ID, OwnerID: owner, Kind: "tax_compliance",
		FiscalYear: year - 1, FileID: &certFile, CreatedBy: user, CreatedAt: now, UpdatedAt: now}
	require.NoError(t, docs.InsertCertificate(ctx, held))
	gotFile, err := docs.HeldFile(ctx, tenantID, profile.ID, taxDomain.DocumentCertificate, held.ID)
	require.NoError(t, err)
	require.NotNil(t, gotFile)
	assert.Equal(t, certFile, *gotFile)
	gotFile, err = docs.HeldFile(ctx, tenantID, sharedDomain.NewID(), taxDomain.DocumentCertificate, held.ID)
	require.NoError(t, err)
	assert.Nil(t, gotFile, "another taxpayer's record")
	gotFile, err = docs.HeldFile(itCtx(otherTenant), otherTenant, profile.ID, taxDomain.DocumentCertificate, held.ID)
	require.NoError(t, err)
	assert.Nil(t, gotFile, "row-level security")
	gotFile, err = docs.HeldFile(ctx, tenantID, profile.ID, taxDomain.DocumentNotice, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Nil(t, gotFile)
}
