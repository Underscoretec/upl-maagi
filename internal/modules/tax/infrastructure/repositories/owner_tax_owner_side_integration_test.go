//go:build integration

package repositories_test

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// Property tax redesign P0.4d, the owner side, against real Postgres with FORCE RLS: the owner portal reads only the
// owner's own tax files and the file of a VERIFIED receipt that covers one of their payments; the statement section
// reads the payments of the agency (found by their allocation) and of the owner; the messages are claimed once per
// owner, subject and channel and list only what was sent for that owner.
func TestOwnerTaxOwnerSide_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	allocations := repositories.NewSqlcTaxPaymentAllocationRepository(pool)
	receipts := repositories.NewSqlcTaxReceiptRepository(pool)
	records := repositories.NewSqlcTaxPaymentRecordRepository(pool)
	dossiers := repositories.NewSqlcDossierRepository(pool)
	portal := repositories.NewSqlcOwnerTaxPortalRepository(pool)
	statement := repositories.NewSqlcOwnerTaxStatementReader(pool)
	notices := repositories.NewSqlcOwnerTaxNoticeRepository(pool)
	tx := database.NewPgxTxManager(pool)
	receiptSvc := services.NewTaxReceiptService(receipts, nil, tx, nil)
	paymentSvc := services.NewTaxPaymentRecordService(dossiers, records, allocations, tx, nil).WithReceipts(receiptSvc)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx, otherCtx := itCtx(tenantID), itCtx(otherTenant)
	user := sharedDomain.NewID()

	ownerA := itSeedOwner(t, pool, tenantID, "OWN-OA")
	ownerB := itSeedOwner(t, pool, tenantID, "OWN-OB")
	fileA, detailA, _, villaA := itReceiptFile(t, pool, tenantID, ownerA, "21")
	fileB, detailB, villaB := itSecondReceiptFile(t, pool, tenantID, ownerB, "22")

	// --- the owner portal lists each owner's own tax files -----------------------------------------------------------
	idsA, err := portal.ListOwnerDossierIDs(ctx, tenantID, ownerA, nil)
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{fileA.ID}, idsA)
	idsB, err := portal.ListOwnerDossierIDs(ctx, tenantID, ownerB, nil)
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{fileB.ID}, idsB)
	year, wrongYear := 2027, 2026
	byYear, err := portal.ListOwnerDossierIDs(ctx, tenantID, ownerA, &year)
	require.NoError(t, err)
	assert.Len(t, byYear, 1)
	noYear, err := portal.ListOwnerDossierIDs(ctx, tenantID, ownerA, &wrongYear)
	require.NoError(t, err)
	assert.Empty(t, noYear)
	foreign, err := portal.ListOwnerDossierIDs(otherCtx, otherTenant, ownerA, nil)
	require.NoError(t, err)
	assert.Empty(t, foreign, "another agency sees none of it")

	// --- a Payment Center payment for both owners: A's allocation sent, A's second still planned ---------------------
	disb := sharedDomain.NewID()
	mk := func(file taxDomain.AnnualDossier, detail *interfaces.DossierDetail, n int, owner, property sharedDomain.ID, amount int64) *taxDomain.TaxPaymentAllocation {
		inst := detail.Obligations[n].ID
		return &taxDomain.TaxPaymentAllocation{ID: taxDomain.TaxPaymentAllocationID(tenantID, disb, inst), TenantID: tenantID, DisbursementID: disb,
			DossierID: file.ID, InstallmentID: inst, OwnerID: owner, TaxableAssetID: detail.Dossier.TaxableAssetID, PropertyID: &property, AccountingPost: "908",
			Amount: amount, FromReserve: amount, Currency: "XOF", Status: taxDomain.AllocationPlanned, CreatedBy: user}
	}
	a1, a2, b1 := mk(fileA, detailA, 0, ownerA, villaA, 60_000), mk(fileA, detailA, 1, ownerA, villaA, 40_000), mk(fileB, detailB, 0, ownerB, villaB, 100_000)
	require.NoError(t, allocations.Insert(ctx, []*taxDomain.TaxPaymentAllocation{a1, a2, b1}))
	sentAt := time.Date(2027, 3, 10, 9, 0, 0, 0, time.UTC)
	for _, a := range []*taxDomain.TaxPaymentAllocation{a1, b1} {
		ok, err := allocations.MarkSent(ctx, tenantID, a.ID, nil, sentAt)
		require.NoError(t, err)
		require.True(t, ok)
	}

	// --- the statement: the agency's payment of the owner, found by allocation ------------------------------------------
	lines, err := statement.AllocationLines(ctx, tenantID, ownerA, []sharedDomain.ID{a1.ID, a2.ID, b1.ID})
	require.NoError(t, err)
	require.Len(t, lines, 2, "A's two allocations by id (the reserve legs name only sent ones); B's allocation is not A's and is not returned")
	var line interfaces.OwnerTaxStatementLine
	for _, l := range lines {
		if l.ID == a1.ID {
			line = l
		}
	}
	assert.Equal(t, int64(60_000), line.Amount)
	assert.Equal(t, 1, line.InstalmentNumber)
	assert.Equal(t, 4, line.InstalmentCount)
	assert.Equal(t, 2027, line.FiscalYear)
	assert.Equal(t, "Villa 21", line.PropertyLabel)
	assert.Equal(t, "missing", line.ReceiptStatus)
	assert.Equal(t, sentAt, line.Date)
	none, err := statement.AllocationLines(otherCtx, otherTenant, ownerA, []sharedDomain.ID{a1.ID})
	require.NoError(t, err)
	assert.Empty(t, none, "another agency")

	// --- the receipt over both owners' payments -------------------------------------------------------------------------
	res, err := receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{Number: "Q-OWN-1", ReceiptDate: "2027-03-12", AccountingPost: "908", Amount: 160_000,
		Payments: []services.ReceiptPaymentRequest{{AllocationID: &a1.ID}, {AllocationID: &b1.ID}}}, user)
	require.NoError(t, err)
	got, err := portal.VerifiedReceiptFile(ctx, tenantID, ownerA, res.ID)
	require.NoError(t, err)
	assert.Nil(t, got, "a received receipt is not opened by the owner")
	fileID := sharedDomain.NewID()
	_, err = receiptSvc.Update(ctx, tenantID, res.ID, services.UpdateReceiptRequest{Action: "attach_file", FileID: &fileID}, user)
	require.NoError(t, err)
	got, err = portal.VerifiedReceiptFile(ctx, tenantID, ownerA, res.ID)
	require.NoError(t, err)
	assert.Nil(t, got, "attached but not verified")
	_, err = receiptSvc.Update(ctx, tenantID, res.ID, services.UpdateReceiptRequest{Action: "verify"}, user)
	require.NoError(t, err)

	for _, owner := range []sharedDomain.ID{ownerA, ownerB} {
		f, err := portal.VerifiedReceiptFile(ctx, tenantID, owner, res.ID)
		require.NoError(t, err)
		require.NotNil(t, f, "the receipt covers both owners' payments")
		assert.Equal(t, fileID, f.FileID)
		assert.Equal(t, "Q-OWN-1", f.Number)
	}
	stranger := itSeedOwner(t, pool, tenantID, "OWN-OC")
	f, err := portal.VerifiedReceiptFile(ctx, tenantID, stranger, res.ID)
	require.NoError(t, err)
	assert.Nil(t, f, "an owner the receipt does not cover")
	f, err = portal.VerifiedReceiptFile(otherCtx, otherTenant, ownerA, res.ID)
	require.NoError(t, err)
	assert.Nil(t, f, "another agency")
	f, err = portal.VerifiedReceiptFile(ctx, tenantID, ownerA, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Nil(t, f, "an unknown receipt")

	lines, err = statement.AllocationLines(ctx, tenantID, ownerA, []sharedDomain.ID{a1.ID})
	require.NoError(t, err)
	require.Len(t, lines, 1)
	assert.Equal(t, "verified", lines[0].ReceiptStatus)
	assert.Equal(t, "Q-OWN-1", lines[0].ReceiptNumber)

	// --- the owner's own payment, "paid by you" -------------------------------------------------------------------------
	paid, err := paymentSvc.RecordOwnerPayment(ctx, tenantID, fileA.ID, services.RecordOwnerPaymentRequest{
		Date: time.Date(2027, 6, 20, 0, 0, 0, 0, time.UTC), Amount: 50_000, AccountingPost: "908", ReceiptNumber: "OWN-R-21",
		Allocations: []services.OwnerPaymentAllocationInput{{InstallmentID: detailA.Obligations[2].ID, Amount: 50_000}}}, user)
	require.NoError(t, err)
	direct, err := statement.OwnerDirectLines(ctx, tenantID, ownerA, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 6, 30, 23, 59, 59, 0, time.UTC))
	require.NoError(t, err)
	require.Len(t, direct, 1)
	assert.Equal(t, int64(50_000), direct[0].Amount)
	assert.Equal(t, 3, direct[0].InstalmentNumber)
	assert.Equal(t, 4, direct[0].InstalmentCount)
	assert.Equal(t, "Villa 21", direct[0].PropertyLabel)
	assert.Equal(t, "received", direct[0].ReceiptStatus)
	assert.Equal(t, "OWN-R-21", direct[0].ReceiptNumber)
	assert.Equal(t, time.Date(2027, 6, 20, 0, 0, 0, 0, time.UTC), direct[0].Date)
	out, err := statement.OwnerDirectLines(ctx, tenantID, ownerA, time.Date(2027, 7, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 7, 31, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Empty(t, out, "payments dated outside the period")
	forB, err := statement.OwnerDirectLines(ctx, tenantID, ownerB, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Empty(t, forB, "another owner's payment is not B's")
	require.NoError(t, paymentSvc.CancelPayment(ctx, tenantID, fileA.ID, *paid.PaymentID, user))
	gone, err := statement.OwnerDirectLines(ctx, tenantID, ownerA, time.Date(2027, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC))
	require.NoError(t, err)
	assert.Empty(t, gone, "a cancelled payment is not listed")

	// --- the messages -------------------------------------------------------------------------------------------------------
	sent, err := notices.DisbursementAllocations(ctx, tenantID, disb, ownerA)
	require.NoError(t, err)
	require.Len(t, sent, 1, "only what was sent for this owner: a2 is still planned and b1 is B's")
	assert.Equal(t, a1.ID, sent[0].ID)
	assert.Equal(t, fileA.ID, sent[0].DossierID)
	assert.Equal(t, 1, sent[0].InstalmentNumber)
	assert.Equal(t, 4, sent[0].InstalmentCount)
	assert.Equal(t, "Villa 21", sent[0].PropertyLabel)
	assert.Equal(t, int64(60_000), sent[0].FromReserve)

	rl, err := notices.ReceiptLines(ctx, tenantID, res.ID, ownerA)
	require.NoError(t, err)
	require.Len(t, rl, 1, "A's line of a receipt that also covers B")
	assert.Equal(t, int64(60_000), rl[0].Amount)
	assert.Equal(t, fileA.ID, rl[0].DossierID)
	assert.Equal(t, "Villa 21", rl[0].PropertyLabel)

	rec := interfaces.OwnerTaxNoticeRecord{TenantID: tenantID, Kind: interfaces.OwnerTaxNoticePayment, OwnerID: ownerA, SubjectID: disb, Channel: "email", SentTo: "a@example.test"}
	claimed, err := notices.Claim(ctx, rec)
	require.NoError(t, err)
	assert.True(t, claimed)
	claimed, err = notices.Claim(ctx, rec)
	require.NoError(t, err)
	assert.False(t, claimed, "the second event of the same payment, or a redelivery, does not claim again")
	rec.Channel = "sms"
	claimed, err = notices.Claim(ctx, rec)
	require.NoError(t, err)
	assert.True(t, claimed, "another channel is its own message")
	rec.Channel, rec.OwnerID = "email", ownerB
	claimed, err = notices.Claim(ctx, rec)
	require.NoError(t, err)
	assert.True(t, claimed, "another owner of the same payment")
	rec.Kind, rec.OwnerID, rec.SubjectID = interfaces.OwnerTaxNoticeReceipt, ownerA, res.ID
	claimed, err = notices.Claim(ctx, rec)
	require.NoError(t, err)
	assert.True(t, claimed, "a receipt notice is its own message")
	claimed, err = notices.Claim(otherCtx, interfaces.OwnerTaxNoticeRecord{TenantID: otherTenant, Kind: interfaces.OwnerTaxNoticePayment, OwnerID: ownerA, SubjectID: disb, Channel: "email"})
	require.NoError(t, err)
	assert.True(t, claimed, "another agency keeps its own log")

	finish := interfaces.OwnerTaxNoticeRecord{TenantID: tenantID, Kind: interfaces.OwnerTaxNoticePayment, OwnerID: ownerA, SubjectID: disb, Channel: "sms", Text: "texte", Failed: true, Error: "gateway down"}
	require.NoError(t, notices.Finish(ctx, finish))
	var status, errText string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status, COALESCE(error, '') FROM tax.owner_tax_notices WHERE tenant_id = $1::uuid AND owner_id = $2::uuid AND subject_id = $3::uuid AND channel = 'sms'`,
		tenantID.String(), ownerA.String(), disb.String()).Scan(&status, &errText))
	assert.Equal(t, "failed", status)
	assert.Equal(t, "gateway down", errText)
	finish.Channel, finish.Failed, finish.Error = "email", false, ""
	require.NoError(t, notices.Finish(ctx, finish))
	var sentAtSet bool
	require.NoError(t, pool.QueryRow(ctx, `SELECT status = 'sent' AND sent_at IS NOT NULL FROM tax.owner_tax_notices WHERE tenant_id = $1::uuid AND owner_id = $2::uuid AND subject_id = $3::uuid AND channel = 'email'`,
		tenantID.String(), ownerA.String(), disb.String()).Scan(&sentAtSet))
	assert.True(t, sentAtSet)
}

// itSecondReceiptFile seeds another owner's tax file of the fiscal year itReceiptFile opened (a notice of 400 000 in four
// instalments), in the same agency.
func itSecondReceiptFile(t *testing.T, pool *pgxpool.Pool, tenantID, owner sharedDomain.ID, code string) (taxDomain.AnnualDossier, *interfaces.DossierDetail, sharedDomain.ID) {
	t.Helper()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()
	dossiers := repositories.NewSqlcDossierRepository(pool)
	assets := repositories.NewSqlcTaxableAssetRepository(pool)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, nil)
	villa := itSeedProperty(t, pool, tenantID, owner, "Villa "+code)
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	require.NoError(t, accounts.Create(ctx, profile))
	asset, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Villa "+code, "TF "+code, user)
	require.NoError(t, err)
	require.NoError(t, assets.Create(ctx, asset))
	link, err := taxDomain.NewTaxableAssetProperty(tenantID, asset.ID, villa, nil, user)
	require.NoError(t, err)
	require.NoError(t, assets.AddProperty(ctx, link))
	fy, err := dossiers.GetFiscalYear(ctx, tenantID, "CI", 2027)
	require.NoError(t, err)
	require.NotNil(t, fy)
	d, err := taxDomain.NewAnnualDossier(tenantID, fy.ID, asset.ID, owner, &profile.ID, nil, "XOF", 0, taxDomain.DossierOriginManual, user)
	require.NoError(t, err)
	_, err = dossiers.SaveYearDossiers(ctx, fy, false, []*taxDomain.AnnualDossier{d})
	require.NoError(t, err)
	notice, err := taxDomain.NewNotice(taxDomain.NoticeInput{TenantID: tenantID, DossierID: d.ID, ProfileID: profile.ID, NoticeNumber: "AV-" + code, ArticleNumber: "2027000000" + code,
		AccountingPost: "908", IssueDate: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), TotalOnly: true, Total: 400_000, Currency: "XOF", Source: taxDomain.AssessmentSourceManual, CreatedBy: user})
	require.NoError(t, err)
	sched, err := taxDomain.ScheduleObligations(400_000, taxDomain.InstalmentSplit{Percentages: []int{25, 25, 25, 25}, Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}})
	require.NoError(t, err)
	require.NoError(t, dossiers.RecordAssessment(ctx, notice, 2027, sched))
	detail, err := dossiers.GetDossier(ctx, tenantID, d.ID)
	require.NoError(t, err)
	require.Len(t, detail.Obligations, 4)
	return *d, detail, villa
}
