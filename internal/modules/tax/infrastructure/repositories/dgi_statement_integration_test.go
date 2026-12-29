//go:build integration

package repositories_test

import (
	"context"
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
	sit "maagi/internal/shared/integration_tests"
)

func itPool(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	tb, err := sit.NewTestbed(context.Background())
	require.NoError(t, err, "start testbed")
	clone := tb.CloneMigrated(t)
	pool, err := pgxpool.New(context.Background(), clone.DSN)
	require.NoError(t, err)
	return pool, func() { pool.Close(); tb.Close() }
}

func itCtx(tenantID sharedDomain.ID) context.Context {
	return database.ContextWithUserRole(database.ContextWithTenant(context.Background(), tenantID.String()), "agency_admin")
}

func itSeedOwner(t *testing.T, pool *pgxpool.Pool, tenantID sharedDomain.ID, code string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO owner.owners (id, tenant_id, owner_type, salutation, first_name, last_name, email, created_by, owner_code)
		VALUES ($1::uuid, $2::uuid, 'individual', 'mrs', 'Awa', 'Kone', $3, $4::uuid, $5)`,
		id.String(), tenantID.String(), code+"@example.com", sharedDomain.NewID().String(), code)
	require.NoError(t, err)
	return id
}

func itSeedProperty(t *testing.T, pool *pgxpool.Pool, tenantID, ownerID sharedDomain.ID, title string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO property.properties (id, tenant_id, title, property_type, city, country, owner_id, created_by)
		VALUES ($1::uuid, $2::uuid, $3, 'apartment', 'Abidjan', 'CI', $4::uuid, $5::uuid)`,
		id.String(), tenantID.String(), title, ownerID.String(), sharedDomain.NewID().String())
	require.NoError(t, err)
	return id
}

// Property tax redesign P0.4f against real Postgres with FORCE RLS: a DGI account statement recorded end to end (a
// matched row, a created past year with penalties and relief, withholding awaiting its proof, a payment in
// progress), then a payment by the owner taking over the opening payment, and the instalments' paid amounts after
// each step.

type itRuleSets struct{ sets []taxDomain.RuleSet }

func (r itRuleSets) List(string) []taxDomain.RuleSet { return r.sets }
func (r itRuleSets) Get(_, id string) (*taxDomain.RuleSet, bool) {
	for i := range r.sets {
		if r.sets[i].ID == id {
			return &r.sets[i], true
		}
	}
	return nil, false
}
func (r itRuleSets) Catalog(string) []taxDomain.CatalogEntry { return nil }

type itProfiles struct{ id sharedDomain.ID }

func (p itProfiles) EnsureTaxpayerProfile(context.Context, sharedDomain.ID, sharedDomain.ID, string, sharedDomain.ID) (sharedDomain.ID, error) {
	return p.id, nil
}

func TestDgiAccountStatement_RecordedEndToEnd_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	dossiers := repositories.NewSqlcDossierRepository(pool)
	assets := repositories.NewSqlcTaxableAssetRepository(pool)
	keys, err := encryption.NewLocalKeyProvider(nil)
	if err != nil {
		t.Fatalf("key provider: %v", err)
	}
	encryptor := encryption.NewFieldEncryptor(keys)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryptor)
	statements := repositories.NewSqlcDgiStatementRepository(pool, encryptor)
	records := repositories.NewSqlcTaxPaymentRecordRepository(pool)
	credits := repositories.NewSqlcTaxCreditRepository(pool)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()
	tx := database.NewPgxTxManager(pool)

	owner := itSeedOwner(t, pool, tenantID, "OWN-DGI")
	villa := itSeedProperty(t, pool, tenantID, owner, "Villa Riviera")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	post := "912"
	profile.AccountingPost = &post
	require.NoError(t, accounts.Create(ctx, profile))
	asset, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Villa Riviera", "TF 123", user)
	require.NoError(t, err)
	require.NoError(t, assets.Create(ctx, asset))
	link, err := taxDomain.NewTaxableAssetProperty(tenantID, asset.ID, villa, nil, user)
	require.NoError(t, err)
	require.NoError(t, assets.AddProperty(ctx, link))

	// 2027: the tax file with its notice (article number, post 908) and four instalments of 100 000.
	fy, err := taxDomain.NewFiscalYear(tenantID, "CI", 2027, "ci-test", user)
	require.NoError(t, err)
	d, err := taxDomain.NewAnnualDossier(tenantID, fy.ID, asset.ID, owner, &profile.ID, nil, "XOF", 0, taxDomain.DossierOriginManual, user)
	require.NoError(t, err)
	_, err = dossiers.SaveYearDossiers(ctx, fy, true, []*taxDomain.AnnualDossier{d})
	require.NoError(t, err)
	file := struct{ ID sharedDomain.ID }{ID: d.ID}
	notice, err := taxDomain.NewNotice(taxDomain.NoticeInput{TenantID: tenantID, DossierID: file.ID, ProfileID: profile.ID, NoticeNumber: "AV-2027", ArticleNumber: "2027 0000 0000 01",
		AccountingPost: "908", IssueDate: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), TotalOnly: true, Total: 400_000, Currency: "XOF", Source: taxDomain.AssessmentSourceManual, CreatedBy: user})
	require.NoError(t, err)
	lines, err := taxDomain.ScheduleObligations(400_000, taxDomain.InstalmentSplit{Percentages: []int{25, 25, 25, 25}, Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}})
	require.NoError(t, err)
	require.NoError(t, dossiers.RecordAssessment(ctx, notice, 2027, lines))

	// The post belongs to the notice: the obligations list reads it from there, the profile's post is the fallback.
	byPost, _, err := dossiers.ListObligations(ctx, tenantID, interfaces.ObligationFilter{DossierID: &file.ID, AccountingPost: "908", Limit: 10})
	require.NoError(t, err)
	assert.Len(t, byPost, 4)
	assert.Equal(t, "908", byPost[0].AccountingPost)
	none, _, err := dossiers.ListObligations(ctx, tenantID, interfaces.ObligationFilter{DossierID: &file.ID, AccountingPost: "912", Limit: 10})
	require.NoError(t, err)
	assert.Empty(t, none)
	ok, err := dossiers.SetNoticeAccountingPost(ctx, tenantID, notice.ID, "912", user)
	require.NoError(t, err)
	require.True(t, ok)
	moved, _, err := dossiers.ListObligations(ctx, tenantID, interfaces.ObligationFilter{DossierID: &file.ID, AccountingPost: "912", Limit: 10})
	require.NoError(t, err)
	assert.Len(t, moved, 4)

	// Renter withholding of 50 000 on the villa for 2027 whose proof is still awaited.
	_, err = pool.Exec(context.Background(), `
		INSERT INTO tax.withholding_proofs (id, tenant_id, lease_id, owner_id, property_id, due_date, period_from, period_to, amount, currency, invoice_count, status)
		VALUES (gen_random_uuid(), $1::uuid, gen_random_uuid(), $2::uuid, $3::uuid, '2027-03-15', '2027-01-01', '2027-03-31', 50000, 'XOF', 3, 'expected')`,
		tenantID.String(), owner.String(), villa.String())
	require.NoError(t, err)

	rs := itRuleSets{sets: []taxDomain.RuleSet{{
		ID: "ci-test", CountryCode: "CI", FiscalYear: 2027,
		TaxpayerCategories: taxDomain.TaxpayerCategories{{Code: "individual", InstalmentCategory: "individual"}},
		Calendar: taxDomain.RuleCalendar{InstalmentSplits: []taxDomain.InstalmentSplit{
			{TaxpayerCategory: "individual", Percentages: []int{50, 50}, Dates: []string{"2027-03-15", "2027-09-15"}}}},
	}}}
	svc := services.NewDgiStatementService(statements, dossiers, records, credits, accounts, itProfiles{id: profile.ID}, rs, tx, nil)
	payments := services.NewTaxPaymentRecordService(dossiers, records, repositories.NewSqlcTaxPaymentAllocationRepository(pool), tx, nil)

	row := func(year int, article, cadastral string, a services.StatementAmountsRequest) services.StatementRowRequest {
		return services.StatementRowRequest{FiscalYear: year, ArticleNumber: article, CadastralReference: cadastral, AccountingPost: "908", StatementAmountsRequest: a}
	}
	rows := []services.StatementRowRequest{
		// 2027: paid 200 000, of which 50 000 is renter withholding awaiting its proof; 40 000 of a payment in progress.
		row(2027, "20270000000001", "", services.StatementAmountsRequest{AmountIssued: 400_000, Paid: 200_000, PaymentInProgress: 40_000, Remaining: 240_000}),
		// 2020: no tax file yet; found by the cadastral reference; arrears with a penalty and relief.
		row(2020, "2020000000555", "tf 123", services.StatementAmountsRequest{AmountIssued: 300_000, Penalties: 30_000, Relief: 20_000, Allowances: 10_000, Transfers: 5_000, Remaining: 300_000}),
	}
	total := services.StatementAmountsRequest{AmountIssued: 700_000, Paid: 200_000, PaymentInProgress: 40_000, Penalties: 30_000, Relief: 20_000, Allowances: 10_000, Transfers: 5_000, Remaining: 540_000}
	st, err := svc.Create(ctx, tenantID, "CI", services.CreateStatementRequest{TaxpayerProfileID: &profile.ID, AccountNumber: "1234567 A", Currency: "XOF",
		StatementAt: time.Date(2027, 11, 20, 9, 30, 0, 0, time.UTC), TaxLabel: "Impôt Foncier", Total: total, Rows: rows}, user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.StatementDraft, st.Status)

	// A draft edits: a wrong total blocks recording, then the corrected one records.
	wrong := total
	wrong.Paid++
	_, err = svc.Update(ctx, tenantID, st.ID, services.UpdateStatementRequest{Total: &wrong}, user)
	require.NoError(t, err)
	_, err = svc.Update(ctx, tenantID, st.ID, services.UpdateStatementRequest{Action: "record"}, user)
	var fe *taxDomain.FiscalError
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodeStatementTotalMismatch, fe.Code)
	_, err = svc.Update(ctx, tenantID, st.ID, services.UpdateStatementRequest{Total: &total}, user)
	require.NoError(t, err)

	// Another agency cannot see the statement (row-level security) nor record it.
	otherCtx := itCtx(otherTenant)
	seen, err := statements.Get(otherCtx, otherTenant, sharedDomain.ID(st.ID))
	require.NoError(t, err)
	assert.Nil(t, seen)

	res, err := svc.Update(ctx, tenantID, st.ID, services.UpdateStatementRequest{Action: "record"}, user)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.StatementRecorded, res.Status)
	require.Len(t, res.Rows, 2)

	matched := res.Rows[1] // rows follow the Ordre column: 2020 was typed second, positions are 1 and 2
	created := res.Rows[0]
	if res.Rows[0].FiscalYear == 2027 {
		matched, created = res.Rows[0], res.Rows[1]
	}
	assert.Equal(t, taxDomain.MatchArticle, matched.Match)
	assert.Equal(t, int64(50_000), matched.WithholdingPending, "booked by the DGI, proof pending")
	assert.Equal(t, int64(150_000), matched.OpeningPayment)
	assert.Equal(t, taxDomain.MatchCreated, created.Match)
	assert.Equal(t, int64(30_000), created.PenaltyRecorded)
	assert.Equal(t, int64(30_000), created.ReliefRecorded)

	detail, err := dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	require.Len(t, detail.Obligations, 4)
	assert.Equal(t, int64(100_000), detail.Obligations[0].Paid)
	assert.Equal(t, int64(50_000), detail.Obligations[1].Paid)
	assert.Equal(t, int64(150_000), sumObligationsPaid(detail), "the payment in progress and the pending withholding are not paid")

	past, err := dossiers.GetDossier(ctx, tenantID, *created.DossierID)
	require.NoError(t, err)
	assert.Equal(t, taxDomain.DossierOriginDgiStatement, past.Dossier.Origin)
	assert.Equal(t, 2020, past.FiscalYear)
	require.Len(t, past.Assessments, 1)
	assert.True(t, past.Assessments[0].LinesToComplete())
	assert.Equal(t, "2020000000555", past.Assessments[0].ArticleNumber)
	assert.Equal(t, "908", past.Assessments[0].AccountingPost)
	require.Len(t, past.Obligations, 3, "two instalments of the pack's calendar moved to 2020, and the penalty")
	assert.Equal(t, time.Date(2020, 3, 15, 0, 0, 0, 0, time.UTC), past.Obligations[0].DueDate)
	assert.Equal(t, taxDomain.InstalmentKindPenalty, past.Obligations[2].Kind)
	require.Len(t, past.Credits, 1)
	assert.Equal(t, taxDomain.TaxCreditSourceDgiRelief, past.Credits[0].Source)

	// A later statement shows the same: it writes nothing.
	again, err := svc.Create(ctx, tenantID, "CI", services.CreateStatementRequest{TaxpayerProfileID: &profile.ID, Currency: "XOF", StatementAt: time.Date(2027, 11, 25, 0, 0, 0, 0, time.UTC), Total: total, Rows: rows}, user)
	require.NoError(t, err)
	res, err = svc.Record(ctx, tenantID, again.ID, user)
	require.NoError(t, err)
	for _, r := range res.Rows {
		assert.Zero(t, r.OpeningPayment, "only the delta is written")
		assert.Zero(t, r.PenaltyRecorded)
		assert.Zero(t, r.ReliefRecorded)
	}
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(150_000), sumObligationsPaid(detail))

	// Listing: both statements of the taxpayer, newest first.
	list, count, err := statements.List(ctx, tenantID, interfaces.StatementFilter{TaxpayerProfileID: &profile.ID, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
	assert.Equal(t, again.ID, list[0].ID)
	assert.Equal(t, int64(2), list[0].RowCount)

	// Both were recorded without their file; attaching it to the later one leaves only the first flagged.
	scan := sharedDomain.NewID()
	attached, err := svc.Update(ctx, tenantID, again.ID, services.UpdateStatementRequest{Action: "attach_file", FileID: &scan}, user)
	require.NoError(t, err)
	assert.False(t, attached.FileMissing)
	missing := true
	flagged, count, err := statements.List(ctx, tenantID, interfaces.StatementFilter{TaxpayerProfileID: &profile.ID, FileMissing: &missing, Limit: 10})
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
	assert.NotEqual(t, again.ID, flagged[0].ID)
	stored, err := statements.Get(ctx, tenantID, again.ID)
	require.NoError(t, err)
	assert.Equal(t, scan, *stored.FileID)
	assert.Equal(t, taxDomain.StatementRecorded, stored.Status)

	// The owner's payment of 100 000 with its receipt takes over 100 000 of the opening payment, and shows on the file.
	pay, err := payments.RecordOwnerPayment(ctx, tenantID, file.ID, services.RecordOwnerPaymentRequest{
		Date: time.Date(2027, 11, 28, 0, 0, 0, 0, time.UTC), Amount: 100_000, ReceiptNumber: "R-1",
		Allocations: []services.OwnerPaymentAllocationInput{{InstallmentID: detail.Obligations[2].ID, Amount: 100_000}}}, user)
	require.NoError(t, err)
	assert.Equal(t, int64(100_000), pay.ReplacedOpening)
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(150_000), sumObligationsPaid(detail), "replaced, not added")
	listed, err := payments.ListForDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	sources := map[string]int{}
	for _, p := range listed {
		sources[p.Source]++
	}
	assert.Equal(t, 1, sources[taxDomain.PaymentSourceOwnerDirect])
	assert.GreaterOrEqual(t, sources[taxDomain.PaymentSourceDgiStatement], 2, "the opening payments and the payment in progress")
	require.NoError(t, payments.CancelPayment(ctx, tenantID, file.ID, *pay.PaymentID, user))
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(50_000), sumObligationsPaid(detail), "the cancelled payment stops counting, and the replaced opening payment stays replaced")

	// Paid to date: above what MAAGI holds, written; below, refused with what it holds.
	_, err = payments.RecordPaidToDate(ctx, tenantID, file.ID, services.RecordPaidToDateRequest{Date: time.Date(2027, 12, 1, 0, 0, 0, 0, time.UTC), Amount: 300_000}, user)
	require.NoError(t, err)
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(300_000), sumObligationsPaid(detail))
	_, err = payments.RecordPaidToDate(ctx, tenantID, file.ID, services.RecordPaidToDateRequest{Date: time.Date(2027, 12, 2, 0, 0, 0, 0, time.UTC), Amount: 100_000}, user)
	require.ErrorAs(t, err, &fe)
	assert.Equal(t, taxDomain.ErrCodePaymentPaidToDateBelowHeld, fe.Code)
	assert.Equal(t, int64(300_000), fe.Data["held"])

	// P0.5a: the records that need a task. The first statement still has no file; the profile has no account number.
	taskRecords := repositories.NewSqlcTaxTaskRecordRepository(pool)
	noFile, err := taskRecords.StatementsWithoutFile(ctx, tenantID)
	require.NoError(t, err)
	require.Len(t, noFile, 1)
	assert.Equal(t, flagged[0].ID, noFile[0].StatementID)
	assert.Equal(t, "mrs", noFile[0].OwnerSalutation, "the owner's title for the task")
	noAccount, err := taskRecords.TaxpayersWithoutAccountNumber(ctx, tenantID, 2027)
	require.NoError(t, err)
	require.Len(t, noAccount, 1)
	assert.Equal(t, profile.ID, noAccount[0].TaxpayerProfileID)
	assert.Equal(t, "mrs", noAccount[0].OwnerSalutation)
	elsewhere, err := taskRecords.StatementsWithoutFile(otherCtx, otherTenant)
	require.NoError(t, err)
	assert.Empty(t, elsewhere, "row-level security")

	// Differences: one open task per row with a difference; resolving needs the statement's file.
	wantOpen := 0
	var withFile, withoutFile *sharedDomain.ID
	for _, id := range []sharedDomain.ID{sharedDomain.ID(st.ID), again.ID} {
		stmt, err := statements.Get(ctx, tenantID, id)
		require.NoError(t, err)
		for _, r := range stmt.Rows {
			if len(r.Differences) == 0 {
				continue
			}
			wantOpen++
			rowID := r.ID
			if stmt.FileMissing() {
				withoutFile = &rowID
			} else {
				withFile = &rowID
			}
		}
	}
	open, err := taskRecords.OpenStatementDifferences(ctx, tenantID)
	require.NoError(t, err)
	assert.Len(t, open, wantOpen)
	if withoutFile != nil {
		_, err = svc.Update(ctx, tenantID, sharedDomain.ID(st.ID), services.UpdateStatementRequest{Action: "resolve_difference", RowID: withoutFile, Outcome: taxDomain.ResolutionOther}, user)
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, taxDomain.ErrCodeStatementFileMissing, fe.Code)
	}
	if withFile != nil {
		resolved, err := svc.Update(ctx, tenantID, again.ID, services.UpdateStatementRequest{Action: "resolve_difference", RowID: withFile,
			Outcome: taxDomain.ResolutionDgiCorrected, Note: "Corrected at the office"}, user)
		require.NoError(t, err)
		found := false
		for _, r := range resolved.Rows {
			if r.ID == *withFile {
				found = true
				require.NotNil(t, r.Resolution)
				assert.Equal(t, taxDomain.ResolutionDgiCorrected, r.Resolution.Outcome)
			}
		}
		assert.True(t, found)
		open, err = taskRecords.OpenStatementDifferences(ctx, tenantID)
		require.NoError(t, err)
		assert.Len(t, open, wantOpen-1)
		_, err = svc.Update(ctx, tenantID, again.ID, services.UpdateStatementRequest{Action: "resolve_difference", RowID: withFile, Outcome: taxDomain.ResolutionOther}, user)
		require.ErrorAs(t, err, &fe)
		assert.Equal(t, taxDomain.ErrCodeStatementDifferenceResolved, fe.Code)
	}

	// An owner's payment without its receipt needs a receipt task.
	noReceipt, err := payments.RecordOwnerPayment(ctx, tenantID, file.ID, services.RecordOwnerPaymentRequest{
		Date: time.Date(2027, 12, 3, 0, 0, 0, 0, time.UTC), Amount: 20_000,
		Allocations: []services.OwnerPaymentAllocationInput{{InstallmentID: detail.Obligations[3].ID, Amount: 20_000}}}, user)
	require.NoError(t, err)
	awaiting, err := taskRecords.PaymentsWithoutReceipt(ctx, tenantID)
	require.NoError(t, err)
	require.Len(t, awaiting, 1)
	assert.Equal(t, "owner", awaiting[0].Kind)
	assert.Equal(t, int64(20_000), awaiting[0].Amount)
	assert.Equal(t, file.ID, *awaiting[0].DossierID)
	require.NotNil(t, noReceipt.PaymentID)

	// The register's row reads the same figures as the tax file.
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	register, err := repositories.NewSqlcTaxRegisterRepository(pool).ListRegisterRows(ctx, tenantID, interfaces.RegisterFilter{FiscalYearID: fy.ID})
	require.NoError(t, err)
	require.Len(t, register, 1)
	reg := register[0]
	assert.Equal(t, file.ID, reg.DossierID)
	assert.Equal(t, "mrs", reg.OwnerSalutation, "the register names the owner with their title")
	assert.Equal(t, int64(400_000), reg.Assessed)
	assert.Equal(t, "20270000000001", reg.ArticleNumber)
	assert.Equal(t, "912", reg.AccountingPost, "the notice's post")
	assert.Equal(t, sumObligationsPaid(detail), reg.PaidTotal)
	assert.Equal(t, reg.PaidTotal, reg.PaidByOwner+reg.PaidOpening, "no Payment Center payment on this file")
	assert.Equal(t, int64(1), reg.OwnerReceiptsMissing)
	assert.True(t, reg.AccountNumberMissing)
	assert.Equal(t, int64(1), reg.StatementFilesMissing)
	require.NotNil(t, reg.LastStatementAt)
	require.Len(t, reg.Properties, 1)
	assert.Equal(t, villa, reg.Properties[0].ID)
	searched, err := repositories.NewSqlcTaxRegisterRepository(pool).ListRegisterRows(ctx, tenantID, interfaces.RegisterFilter{FiscalYearID: fy.ID, Search: "riviera"})
	require.NoError(t, err)
	assert.Len(t, searched, 1)
	notFound, err := repositories.NewSqlcTaxRegisterRepository(pool).ListRegisterRows(ctx, tenantID, interfaces.RegisterFilter{FiscalYearID: fy.ID, Search: "nowhere"})
	require.NoError(t, err)
	assert.Empty(t, notFound)

	// The note for the owner.
	require.NoError(t, dossiers.SetOwnerNote(ctx, tenantID, file.ID, "Waiting for the January rent", user, time.Now()))
	detail, err = dossiers.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	assert.Equal(t, "Waiting for the January rent", detail.OwnerNote)
	require.NotNil(t, detail.OwnerNoteUpdatedAt)
}

func sumObligationsPaid(d *interfaces.DossierDetail) int64 {
	var total int64
	for _, o := range d.Obligations {
		total += o.Paid
	}
	return total
}

// Property tax redesign P0.5d against real Postgres with FORCE RLS: a statement's Part 2 and Parts 3 and 4 are stored
// and read back; recording writes Part 2 payments MAAGI does not hold as dated payments with their receipt numbers;
// a later statement listing the same receipts matches them instead of writing them again.
func TestDgiAccountStatement_Part2PaymentsAndWithholdings_Integration(t *testing.T) {
	pool, closeFn := itPool(t)
	defer closeFn()
	dossiers := repositories.NewSqlcDossierRepository(pool)
	assets := repositories.NewSqlcTaxableAssetRepository(pool)
	keys, err := encryption.NewLocalKeyProvider(nil)
	require.NoError(t, err)
	encryptor := encryption.NewFieldEncryptor(keys)
	accounts := repositories.NewSqlcPropertyTaxAccountRepository(pool, encryptor)
	statements := repositories.NewSqlcDgiStatementRepository(pool, encryptor)
	records := repositories.NewSqlcTaxPaymentRecordRepository(pool)
	tenantID := sharedDomain.NewID()
	ctx := itCtx(tenantID)
	user := sharedDomain.NewID()

	owner := itSeedOwner(t, pool, tenantID, "OWN-P2")
	villa := itSeedProperty(t, pool, tenantID, owner, "Villa Lagune")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	require.NoError(t, accounts.Create(ctx, profile))
	asset, err := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, "Villa Lagune", "TF 900", user)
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
	notice, err := taxDomain.NewNotice(taxDomain.NoticeInput{TenantID: tenantID, DossierID: d.ID, ProfileID: profile.ID, NoticeNumber: "AV-P2", ArticleNumber: "20270000000777",
		AccountingPost: "908", IssueDate: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC), TotalOnly: true, Total: 400_000, Currency: "XOF", Source: taxDomain.AssessmentSourceManual, CreatedBy: user})
	require.NoError(t, err)
	lines, err := taxDomain.ScheduleObligations(400_000, taxDomain.InstalmentSplit{Percentages: []int{25, 25, 25, 25}, Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}})
	require.NoError(t, err)
	require.NoError(t, dossiers.RecordAssessment(ctx, notice, 2027, lines))

	svc := services.NewDgiStatementService(statements, dossiers, records, repositories.NewSqlcTaxCreditRepository(pool), accounts, itProfiles{id: profile.ID},
		itRuleSets{}, database.NewPgxTxManager(pool), nil)
	at := func(m time.Month, day int) *time.Time { v := time.Date(2027, m, day, 0, 0, 0, 0, time.UTC); return &v }
	row := services.StatementRowRequest{FiscalYear: 2027, ArticleNumber: "20270000000777", AccountingPost: "908",
		StatementAmountsRequest: services.StatementAmountsRequest{AmountIssued: 400_000, Paid: 250_000, Remaining: 150_000}}
	payments := []services.StatementPaymentRequest{
		{ArticleNumber: "20270000000777", PaymentReference: "CHB1", PaymentMode: "Chèque", OrderedOn: at(3, 1), SettledOn: at(3, 2), ReceiptNumber: "QUIT27030200001", Amount: 150_000},
		{ArticleNumber: "20270000000777", PaymentReference: "VIR2", PaymentMode: "Virement", SettledOn: at(6, 10), ReceiptNumber: "QUIT27061000002", Amount: 100_000},
	}
	withholdings := []services.StatementWithholdingRequest{
		{Part: 3, ArticleNumber: "20270000000777", Code: "IPR1", AccountingPost: "908", PayerAccountNumber: "8888888Y", PayerName: "Renter SA", Kind: "IRL",
			ReceiptNumber: "QUIT27010500009", DatedOn: at(1, 5), InitialAmount: 30_000, AppliedAmount: 30_000},
		{Part: 4, Code: "IPR2", PayerAccountNumber: "8888888Y", PayerName: "Renter SA", InitialAmount: 10_000, RemainingAmount: 10_000},
	}
	create := func() *services.StatementResponse {
		st, err := svc.Create(ctx, tenantID, "CI", services.CreateStatementRequest{TaxpayerProfileID: &profile.ID, Currency: "XOF",
			StatementAt: time.Date(2027, 11, 20, 9, 0, 0, 0, time.UTC), Total: row.StatementAmountsRequest,
			Rows: []services.StatementRowRequest{row}, Payments: payments, Withholdings: withholdings}, user)
		require.NoError(t, err)
		return st
	}

	// The parts are stored with the draft and survive an edit of the draft.
	st := create()
	label := "Impôt Foncier"
	_, err = svc.Update(ctx, tenantID, st.ID, services.UpdateStatementRequest{TaxLabel: &label}, user)
	require.NoError(t, err)
	stored, err := statements.Get(ctx, tenantID, st.ID)
	require.NoError(t, err)
	require.Len(t, stored.Payments, 2)
	require.Len(t, stored.Withholdings, 2)
	assert.Equal(t, time.Date(2027, 3, 2, 0, 0, 0, 0, time.UTC), *stored.Payments[0].SettledOn)
	assert.Equal(t, 3, stored.Withholdings[0].Part)
	assert.Equal(t, int64(10_000), stored.Withholdings[1].RemainingAmount)

	// Recording writes both payments, dated, with their receipt numbers.
	res, err := svc.Record(ctx, tenantID, st.ID, user)
	require.NoError(t, err)
	require.Len(t, res.Payments, 2)
	for _, p := range res.Payments {
		assert.Equal(t, taxDomain.PaymentLineRecorded, p.Match)
		require.NotNil(t, p.PaymentID)
	}
	assert.Zero(t, res.Rows[0].OpeningPayment)
	listed, err := records.ListForDossier(ctx, tenantID, d.ID)
	require.NoError(t, err)
	byReceipt := map[string]int64{}
	for _, p := range listed {
		if p.Source == taxDomain.PaymentSourceDgiStatement {
			byReceipt[p.ReceiptNumber] += p.Amount
		}
	}
	assert.Equal(t, map[string]int64{"QUIT27030200001": 150_000, "QUIT27061000002": 100_000}, byReceipt)
	numbers, err := statements.ReceiptNumbersOnDossier(ctx, tenantID, d.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(150_000), numbers["QUIT27030200001"])

	// A later statement listing the same receipts matches them and writes nothing more.
	again, err := svc.Record(ctx, tenantID, create().ID, user)
	require.NoError(t, err)
	for _, p := range again.Payments {
		assert.Equal(t, taxDomain.PaymentLineExisting, p.Match)
		assert.Empty(t, p.Differences)
	}
	detail, err := dossiers.GetDossier(ctx, tenantID, d.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(250_000), sumObligationsPaid(detail), "nothing counted twice")

	// P0.5d2: the Part 3 lines of the recorded statements, with the notice's fiscal year, newest statement first.
	applied, err := statements.AppliedWithholdingsForOwners(ctx, tenantID, []sharedDomain.ID{owner})
	require.NoError(t, err)
	require.Len(t, applied, 2, "one Part 3 line on each recorded statement; Part 4 lines are left out")
	assert.Equal(t, "8888888Y", applied[0].PayerAccountNumber)
	assert.Equal(t, 2027, applied[0].FiscalYear, "the year of the notice's row")
	assert.Equal(t, int64(30_000), applied[0].AppliedAmount)
	none, err := statements.AppliedWithholdingsForOwners(ctx, tenantID, []sharedDomain.ID{sharedDomain.NewID()})
	require.NoError(t, err)
	assert.Empty(t, none)
}
