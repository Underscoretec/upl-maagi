//go:build integration

package repositories_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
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
	"maagi/internal/shared/infrastructure/encryption"
)

// Property tax redesign P0.4d against real Postgres with FORCE RLS: one receipt over two owners' sent allocations of
// one disbursement, verified with its file and reopened, a payment by the owner typed with a receipt number getting
// its receipt and losing it when cancelled, another agency seeing nothing, and the migration's backfill shape.
func TestTaxReceipt_OneReceiptOverTwoOwnersAllocations_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	allocations := repositories.NewSqlcTaxPaymentAllocationRepository(pool)
	receipts := repositories.NewSqlcTaxReceiptRepository(pool)
	records := repositories.NewSqlcTaxPaymentRecordRepository(pool)
	dossiers := repositories.NewSqlcDossierRepository(pool)
	tx := database.NewPgxTxManager(pool)
	receiptSvc := services.NewTaxReceiptService(receipts, nil, tx, nil)
	paymentSvc := services.NewTaxPaymentRecordService(dossiers, records, allocations, tx, nil).WithReceipts(receiptSvc)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()
	var err error

	ownerA := itSeedOwner(t, pool, tenantID, "OWN-RA")
	ownerB := itSeedOwner(t, pool, tenantID, "OWN-RB")
	file, detail, _, villa := itReceiptFile(t, pool, tenantID, ownerA, "01")
	inst := []sharedDomain.ID{detail.Obligations[0].ID, detail.Obligations[1].ID, detail.Obligations[2].ID}

	// One Payment Center payment pays two owners' instalments; it is sent.
	disb := sharedDomain.NewID()
	mk := func(instID, owner sharedDomain.ID, amount int64) *taxDomain.TaxPaymentAllocation {
		return &taxDomain.TaxPaymentAllocation{ID: taxDomain.TaxPaymentAllocationID(tenantID, disb, instID), TenantID: tenantID, DisbursementID: disb,
			DossierID: file.ID, InstallmentID: instID, OwnerID: owner, TaxableAssetID: detail.Dossier.TaxableAssetID, PropertyID: &villa, AccountingPost: "908",
			Amount: amount, FromReserve: amount, Currency: "XOF", Status: taxDomain.AllocationPlanned, CreatedBy: user}
	}
	a1, a2 := mk(inst[0], ownerA, 60_000), mk(inst[1], ownerB, 100_000)
	require.NoError(t, allocations.Insert(ctx, []*taxDomain.TaxPaymentAllocation{a1, a2}))
	// A planned allocation cannot be proven yet.
	_, err = receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{Number: "Q-EARLY", ReceiptDate: "2027-03-10", AccountingPost: "908", Amount: 60_000,
		Payments: []services.ReceiptPaymentRequest{{AllocationID: &a1.ID}}}, user)
	require.Error(t, err)
	assert.Contains(t, err.Error(), taxDomain.ErrCodeReceiptPaymentNotFound)
	for _, a := range []*taxDomain.TaxPaymentAllocation{a1, a2} {
		ok, err := allocations.MarkSent(ctx, tenantID, a.ID, nil, time.Date(2027, 3, 10, 9, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		require.True(t, ok)
	}

	// One receipt over both owners' allocations, with a gap of 20 000 (a penalty MAAGI does not know).
	res, err := receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{Number: "Q-INT-1", ReceiptDate: "2027-03-10", AccountingPost: "908",
		Amount: 180_000, PayerName: "KONE AWA", PaymentMode: "cash", Payments: []services.ReceiptPaymentRequest{{AllocationID: &a1.ID}, {AllocationID: &a2.ID}}}, user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.ReceiptStatusReceived, res.Status)
	assert.Equal(t, int64(160_000), res.LinesTotal)
	assert.Equal(t, int64(20_000), res.Gap)
	require.Len(t, res.Lines, 2)
	assert.ElementsMatch(t, []sharedDomain.ID{ownerA, ownerB}, []sharedDomain.ID{res.Lines[0].OwnerID, res.Lines[1].OwnerID})
	assert.Equal(t, "2027-03-10", *res.ReceiptDate)

	views, err := allocations.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DisbursementIDs: []sharedDomain.ID{disb}})
	require.NoError(t, err)
	require.Len(t, views, 2)
	for _, v := range views {
		assert.Equal(t, "received", v.ReceiptStatus)
		require.NotNil(t, v.ReceiptID)
		assert.Equal(t, res.ID, *v.ReceiptID)
		assert.Equal(t, "Q-INT-1", v.ReceiptNumber, "the dossier and the disbursement show the receipt")
	}

	// The checks, with their codes, under the database's own constraints.
	_, err = receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{Number: "Q-INT-1", ReceiptDate: "2027-03-10", AccountingPost: "908", Amount: 1,
		Payments: []services.ReceiptPaymentRequest{{AllocationID: &a1.ID}}}, user)
	require.Error(t, err)
	assert.Contains(t, err.Error(), taxDomain.ErrCodeReceiptPaymentAlreadyProven, "a payment is proven by one receipt")
	fileID := sharedDomain.NewID()
	got, err := receiptSvc.Update(ctx, tenantID, res.ID, services.UpdateReceiptRequest{Action: "verify"}, user)
	require.Error(t, err, "no file")
	assert.Contains(t, err.Error(), taxDomain.ErrCodeReceiptFileRequired)
	_, err = receiptSvc.Update(ctx, tenantID, res.ID, services.UpdateReceiptRequest{Action: "attach_file", FileID: &fileID}, user)
	require.NoError(t, err)
	got, err = receiptSvc.Update(ctx, tenantID, res.ID, services.UpdateReceiptRequest{Action: "verify"}, user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.ReceiptStatusVerified, got.Status)
	views, err = allocations.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DossierID: &file.ID})
	require.NoError(t, err)
	for _, v := range views {
		assert.Equal(t, "verified", v.ReceiptStatus)
	}
	require.Error(t, receiptSvc.Delete(ctx, tenantID, res.ID), "a verified receipt cannot be removed")

	// Another agency sees nothing of it.
	otherCtx := itCtx(otherTenant)
	_, err = receiptSvc.Get(otherCtx, otherTenant, res.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), taxDomain.ErrCodeReceiptNotFound)
	list, total, err := receiptSvc.List(otherCtx, otherTenant, services.ReceiptListQuery{Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, list)
	assert.Zero(t, total)
	foreign, err := receipts.LockPayments(otherCtx, otherTenant, []sharedDomain.ID{a1.ID}, nil)
	require.NoError(t, err)
	assert.Empty(t, foreign)

	// Reopened, then removed: the payments are back to receipt missing and can be proven by another receipt.
	_, err = receiptSvc.Update(ctx, tenantID, res.ID, services.UpdateReceiptRequest{Action: "unverify"}, user)
	require.NoError(t, err)
	require.NoError(t, receiptSvc.Delete(ctx, tenantID, res.ID))
	views, err = allocations.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DossierID: &file.ID})
	require.NoError(t, err)
	for _, v := range views {
		assert.Equal(t, "missing", v.ReceiptStatus)
		assert.Nil(t, v.ReceiptID)
	}
	page, total, err := receiptSvc.List(ctx, tenantID, services.ReceiptListQuery{Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, page)
	assert.Zero(t, total)

	// A payment by the owner typed with a receipt number gets its receipt at once, and loses it when cancelled.
	req := services.RecordOwnerPaymentRequest{Date: time.Date(2027, 6, 20, 0, 0, 0, 0, time.UTC), Amount: 50_000, AccountingPost: "908", ReceiptNumber: "OWN-R-9",
		Allocations: []services.OwnerPaymentAllocationInput{{InstallmentID: inst[2], Amount: 50_000}}}
	paid, err := paymentSvc.RecordOwnerPayment(ctx, tenantID, file.ID, req, user)
	require.NoError(t, err)
	page, total, err = receiptSvc.List(ctx, tenantID, services.ReceiptListQuery{Search: "own-r", Limit: 10})
	require.NoError(t, err)
	require.Len(t, page, 1)
	assert.EqualValues(t, 1, total)
	assert.Equal(t, taxDomain.ReceiptStatusReceived, page[0].Status)
	assert.True(t, page[0].FileMissing)
	views2, err := records.ListForDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	var ownerRow *interfaces.TaxPaymentRecordView
	for i := range views2 {
		if views2[i].Source == taxDomain.PaymentSourceOwnerDirect {
			ownerRow = &views2[i]
		}
	}
	require.NotNil(t, ownerRow)
	require.NotNil(t, ownerRow.ReceiptID)
	assert.Equal(t, page[0].ID, *ownerRow.ReceiptID)
	assert.Equal(t, "OWN-R-9", ownerRow.ReceiptRecordNumber)
	assert.Equal(t, "received", ownerRow.ReceiptStatus)

	// The same receipt can prove that payment by its payment id too: one receipt only.
	_, err = receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{Number: "Q-OTHER", ReceiptDate: "2027-06-20", AccountingPost: "908", Amount: 50_000,
		Payments: []services.ReceiptPaymentRequest{{PaymentID: paid.PaymentID}}}, user)
	require.Error(t, err)
	assert.Contains(t, err.Error(), taxDomain.ErrCodeReceiptPaymentAlreadyProven)

	require.NoError(t, paymentSvc.CancelPayment(ctx, tenantID, file.ID, *paid.PaymentID, user))
	page, _, err = receiptSvc.List(ctx, tenantID, services.ReceiptListQuery{Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, page, "left with no payment and no file, the receipt goes")
}

// The migration's backfill: the payments by the owner typed with a receipt number get one receipt per tenant, post
// and number, with their lines; it can run again.
func TestTaxReceipt_MigrationBackfill_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	receipts := repositories.NewSqlcTaxReceiptRepository(pool)
	tenantID := sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()
	owner := itSeedOwner(t, pool, tenantID, "OWN-BF")
	dossier, _, profile, _ := itReceiptFile(t, pool, tenantID, owner, "02")
	files := []taxDomain.AnnualDossier{dossier}

	insert := func(source, number, status, post string, amount int64) sharedDomain.ID {
		id := sharedDomain.NewID()
		_, err := pool.Exec(context.Background(), `
			INSERT INTO tax.tax_payments (id, tenant_id, tax_account_id, dossier_id, payment_group_id, source, receipt_status, payment_number, receipt_number,
			                              payment_type, payment_amount_amount, payment_amount_currency, payment_date, payment_method, paid_by, status, tax_year, metadata, created_by)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, 'received', $7, NULLIF($8, ''), 'installment', $9, 'XOF', '2027-06-20', 'other', 'owner', $10, 2027,
			        jsonb_build_object('accounting_post', $11::text), $12::uuid)`,
			id.String(), tenantID.String(), profile.ID.String(), files[0].ID.String(), sharedDomain.NewID().String(), source, "P-"+id.String()[:8], number, amount, status, post, user.String())
		require.NoError(t, err)
		return id
	}
	p1 := insert("owner_direct", "BF-1", "completed", "908", 50_000)
	p2 := insert("owner_direct", " BF-1 ", "completed", "908", 30_000)
	cancelled := insert("owner_direct", "BF-1", "cancelled", "908", 10_000)
	noNumber := insert("owner_direct", "", "completed", "908", 20_000)
	statement := insert("dgi_statement", "BF-1", "completed", "908", 20_000)
	otherPost := insert("owner_direct", "BF-1", "completed", "909", 15_000)

	run := func() {
		for _, stmt := range backfillStatements(t) {
			_, err := pool.Exec(context.Background(), stmt)
			require.NoError(t, err)
		}
	}
	run()
	run() // idempotent

	list, total, err := receipts.List(ctx, tenantID, interfaces.ReceiptFilter{Limit: 10})
	require.NoError(t, err)
	require.EqualValues(t, 2, total, "one receipt per post and number")
	byPost := map[string]interfaces.ReceiptListItem{}
	for _, r := range list {
		byPost[r.AccountingPost] = r
		assert.Equal(t, "BF-1", r.Number)
		assert.Equal(t, taxDomain.ReceiptStatusReceived, r.Status)
		assert.True(t, r.FileMissing(), "no file")
		assert.Equal(t, profile.ID, *r.TaxpayerProfileID)
	}
	assert.Equal(t, int64(80_000), byPost["908"].Amount)
	assert.EqualValues(t, 2, byPost["908"].LineCount)
	assert.Equal(t, int64(80_000), byPost["908"].LinesTotal)
	assert.Equal(t, int64(15_000), byPost["909"].Amount)
	assert.Equal(t, "2027-06-20", byPost["908"].Date.Format("2006-01-02"))

	linked := func(id sharedDomain.ID) bool {
		var n int
		require.NoError(t, pool.QueryRow(context.Background(), `SELECT count(*) FROM tax.tax_payments WHERE id = $1::uuid AND receipt_id IS NOT NULL`, id.String()).Scan(&n))
		return n == 1
	}
	assert.True(t, linked(p1))
	assert.True(t, linked(p2))
	assert.True(t, linked(otherPost))
	assert.False(t, linked(cancelled), "a cancelled payment proves nothing")
	assert.False(t, linked(noNumber))
	assert.False(t, linked(statement), "an opening payment is backed by its statement")
}

// itReceiptFile seeds a taxpayer with a tax file of 2027 (a notice of 400 000 in four instalments) and returns the
// tax file, its detail and the profile.
func itReceiptFile(t *testing.T, pool *pgxpool.Pool, tenantID, owner sharedDomain.ID, code string) (taxDomain.AnnualDossier, *interfaces.DossierDetail, *taxDomain.PropertyTaxAccount, sharedDomain.ID) {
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
	fy, err := taxDomain.NewFiscalYear(tenantID, "CI", 2027, "ci-test", user)
	require.NoError(t, err)
	d, err := taxDomain.NewAnnualDossier(tenantID, fy.ID, asset.ID, owner, &profile.ID, nil, "XOF", 0, taxDomain.DossierOriginManual, user)
	require.NoError(t, err)
	_, err = dossiers.SaveYearDossiers(ctx, fy, true, []*taxDomain.AnnualDossier{d})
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
	return *d, detail, profile, villa
}

func backfillStatements(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "infrastructure", "database", "migrations", "20261222171937_tax_receipts.sql"))
	require.NoError(t, err)
	var out []string
	for _, block := range strings.Split(string(raw), "-- +goose StatementBegin") {
		block = strings.TrimSpace(strings.SplitN(block, "-- +goose StatementEnd", 2)[0])
		if strings.HasPrefix(block, "INSERT INTO tax.tax_receipts") || strings.HasPrefix(block, "UPDATE tax.tax_payments p") ||
			strings.HasPrefix(block, "INSERT INTO tax.tax_receipt_lines") {
			out = append(out, block)
		}
	}
	require.Len(t, out, 3, "the three backfill statements")
	return out
}

var _ = context.Background

// --- Reading a receipt from the DGI (P0.4d, section 8), with the country's reading and the network faked ---

type itLookupCountry struct{ parsed taxDomain.ParsedReceipt }

func (itLookupCountry) AllowedHost() string { return "dgi.test" }
func (itLookupCountry) ParseLink(raw string) (taxDomain.ReceiptLink, bool) {
	const p = "https://dgi.test/r/"
	if !strings.HasPrefix(raw, p) || len(raw) == len(p) {
		return taxDomain.ReceiptLink{}, false
	}
	return taxDomain.ReceiptLink{Number: strings.TrimPrefix(raw, p), Canonical: raw}, true
}
func (itLookupCountry) OfficialDocumentURL(l taxDomain.ReceiptLink) string {
	return l.Canonical + "/direct/1"
}
func (c itLookupCountry) ParseReceipt(string) (taxDomain.ParsedReceipt, error) {
	return c.parsed, nil
}

type itLookupWorld struct{ pdfFile sharedDomain.ID }

func (itLookupWorld) Fetch(context.Context, string, string) ([]byte, error) {
	return []byte("%PDF-1.4 invented"), nil
}
func (itLookupWorld) QRCandidates([]byte) ([]string, error) {
	return []string{"https://dgi.test/r/QUIT-IT-1"}, nil
}
func (itLookupWorld) PDFText([]byte) (string, error) { return "text", nil }
func (itLookupWorld) Read(context.Context, sharedDomain.ID, sharedDomain.ID) ([]byte, error) {
	return []byte("photo"), nil
}
func (w itLookupWorld) StorePDF(context.Context, sharedDomain.ID, sharedDomain.ID, sharedDomain.ID, string, []byte) (sharedDomain.ID, error) {
	return w.pdfFile, nil
}
func (itLookupWorld) Enabled(context.Context, sharedDomain.ID) bool { return true }
func (itLookupWorld) EnqueueLookup(context.Context, sharedDomain.ID, sharedDomain.ID) error {
	return nil
}

func TestTaxReceipt_ReadFromTheDGI_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	taxDomain.SetCountryCurrencies(map[string]string{"CI": "XOF"})
	keys, err := encryption.NewLocalKeyProvider(nil)
	require.NoError(t, err)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryption.NewFieldEncryptor(keys))
	allocations := repositories.NewSqlcTaxPaymentAllocationRepository(pool)
	receipts := repositories.NewSqlcTaxReceiptRepository(pool)
	tx := database.NewPgxTxManager(pool)
	tenantID := sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()

	owner := itSeedOwner(t, pool, tenantID, "OWN-LK")
	file, detail, profile, villa := itReceiptFile(t, pool, tenantID, owner, "01")
	profile.AccountNumber = "1234567X"
	require.NoError(t, accounts.Update(ctx, profile))

	disb := sharedDomain.NewID()
	mk := func(instID sharedDomain.ID, amount int64) *taxDomain.TaxPaymentAllocation {
		return &taxDomain.TaxPaymentAllocation{ID: taxDomain.TaxPaymentAllocationID(tenantID, disb, instID), TenantID: tenantID, DisbursementID: disb,
			DossierID: file.ID, InstallmentID: instID, OwnerID: owner, TaxableAssetID: detail.Dossier.TaxableAssetID, PropertyID: &villa, AccountingPost: "",
			Amount: amount, FromReserve: amount, Currency: "XOF", Status: taxDomain.AllocationPlanned, CreatedBy: user}
	}
	a1, a2 := mk(detail.Obligations[0].ID, 60_000), mk(detail.Obligations[1].ID, 100_000)
	require.NoError(t, allocations.Insert(ctx, []*taxDomain.TaxPaymentAllocation{a1, a2}))
	for _, a := range []*taxDomain.TaxPaymentAllocation{a1, a2} {
		ok, err := allocations.MarkSent(ctx, tenantID, a.ID, nil, time.Date(2027, 3, 10, 9, 0, 0, 0, time.UTC))
		require.NoError(t, err)
		require.True(t, ok)
	}

	article := "2027000000" + "01"
	country := &itLookupCountry{parsed: taxDomain.ParsedReceipt{Number: "QUIT-IT-1", Date: time.Date(2027, 3, 10, 0, 0, 0, 0, time.UTC), PostCode: "908",
		PayerID: "1234567 x", PayerName: "KONE AWA", PaymentMode: "Espèces", Reference: "ESP-IT-1", Amount: 160_000,
		Rows: []taxDomain.ParsedReceiptRow{{Tax: "IFON", Period: "2027", ArticleNumber: article, Amount: 60_000}, {Tax: "IFON", Period: "2027", ArticleNumber: article, Amount: 100_000}}}}
	world := itLookupWorld{pdfFile: sharedDomain.NewID()}
	lookups := func(c string) (taxDomain.ReceiptLookup, bool) { return country, c == "CI" }
	lookup := services.NewReceiptLookupService(receipts, accounts, tx, nil, lookups, func(context.Context, sharedDomain.ID) string { return "CI" },
		world, world, world, world, world)
	receiptSvc := services.NewTaxReceiptService(receipts, accounts, tx, nil).WithReader(lookup).WithLinkReader(lookup)

	photo := sharedDomain.NewID()
	res, err := receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{FileID: &photo}, user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.ReceiptStatusReading, res.Status)
	assert.Equal(t, "QUIT-IT-1", res.Number)

	require.NoError(t, lookup.Process(ctx, tenantID, res.ID, 1, 3))
	got, err := receiptSvc.Get(ctx, tenantID, res.ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.ReceiptStatusVerified, got.Status)
	assert.Equal(t, taxDomain.ReceiptVerifiedByDGI, got.VerifiedSource)
	assert.Equal(t, "908", got.AccountingPost)
	assert.Equal(t, int64(160_000), got.Amount)
	assert.Equal(t, int64(0), got.Gap)
	require.Len(t, got.Lines, 2)
	require.NotNil(t, got.FileID)
	assert.Equal(t, world.pdfFile, *got.FileID)
	require.NotNil(t, got.PhotoFileID)
	assert.Equal(t, photo, *got.PhotoFileID)
	require.NotNil(t, got.TaxpayerProfileID)
	assert.Equal(t, profile.ID, *got.TaxpayerProfileID)
	assert.Empty(t, got.LookupIssues)
	views, err := allocations.ListViews(ctx, tenantID, interfaces.TaxPaymentAllocationViewFilter{DossierID: &file.ID})
	require.NoError(t, err)
	for _, v := range views {
		assert.Equal(t, "verified", v.ReceiptStatus)
	}
	stored, err := receipts.Get(ctx, tenantID, res.ID)
	require.NoError(t, err)
	assert.Equal(t, 1, stored.LookupAttempts, "the attempt is kept")
	require.NotNil(t, stored.LookupAt)

	// Nothing left to match: a second receipt of another number finds no payment and waits to be completed, with why.
	country.parsed.Number = "QUIT-IT-2"
	other, err := receiptSvc.Create(ctx, tenantID, "CI", services.CreateReceiptRequest{FileID: &photo, DgiLink: "https://dgi.test/r/QUIT-IT-2"}, user)
	require.NoError(t, err)
	require.NoError(t, lookup.Process(ctx, tenantID, other.ID, 1, 3))
	got, err = receiptSvc.Get(ctx, tenantID, other.ID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.ReceiptStatusToComplete, got.Status)
	assert.Len(t, got.Lines, 0)
	assert.Equal(t, []string{"row_unmatched:" + article, "row_unmatched:" + article}, got.LookupIssues)

	// Another agency never matches this agency's payments.
	foreign, err := receipts.LockUnprovenByArticle(itCtx(sharedDomain.NewID()), sharedDomain.NewID(), []string{article})
	require.NoError(t, err)
	assert.Empty(t, foreign)
}
