//go:build integration

package repositories

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Fiscal years, tax files, DGI notices and instalments against real Postgres with FORCE RLS (property tax P0.2).

func seedTaxEngagement(t *testing.T, pool *pgxpool.Pool, tenantID, propertyID, ownerID sharedDomain.ID, status string) sharedDomain.ID {
	t.Helper()
	id := sharedDomain.NewID()
	_, err := pool.Exec(context.Background(), `
		INSERT INTO engagement.engagements (id, tenant_id, property_id, owner_id, engagement_type, status, start_date, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'tax', $5, '2025-01-01', $6::uuid, $6::uuid)`,
		id.String(), tenantID.String(), propertyID.String(), ownerID.String(), status, sharedDomain.NewID().String())
	require.NoError(t, err)
	return id
}

// openYear mirrors what the service does: an asset per property without one, then the year and its tax files.
func openYear(t *testing.T, ctx context.Context, repo *SqlcDossierRepository, assets *SqlcTaxableAssetRepository, tenantID sharedDomain.ID, year int) (*taxDomain.FiscalYear, int) {
	t.Helper()
	user := sharedDomain.NewID()
	existing, err := repo.GetFiscalYear(ctx, tenantID, "CI", year)
	require.NoError(t, err)
	fy := existing
	if fy == nil {
		fy, err = taxDomain.NewFiscalYear(tenantID, "CI", year, "ci-test", user)
		require.NoError(t, err)
	}
	mandates, err := repo.ListTaxMandates(ctx, tenantID, "CI", year)
	require.NoError(t, err)
	var dossiers []*taxDomain.AnnualDossier
	for _, m := range mandates {
		assetID := m.TaxableAssetID
		if assetID == nil {
			a, aerr := taxDomain.NewTaxableAsset(tenantID, taxDomain.TaxableAssetKindParcel, m.PropertyLabel, "", user)
			require.NoError(t, aerr)
			require.NoError(t, assets.Create(ctx, a))
			link, lerr := taxDomain.NewTaxableAssetProperty(tenantID, a.ID, m.PropertyID, nil, user)
			require.NoError(t, lerr)
			require.NoError(t, assets.AddProperty(ctx, link))
			assetID = &a.ID
		}
		engagement := m.EngagementID
		d, derr := taxDomain.NewAnnualDossier(tenantID, fy.ID, *assetID, m.OwnerID, m.TaxpayerProfileID, &engagement, "XOF", 0, taxDomain.DossierOriginFiscalYearOpen, user)
		require.NoError(t, derr)
		dossiers = append(dossiers, d)
	}
	created, err := repo.SaveYearDossiers(ctx, fy, existing == nil, dossiers)
	require.NoError(t, err)
	return fy, created
}

func TestSqlcDossierRepository_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	repo := NewSqlcDossierRepository(pool)
	assets := NewSqlcTaxableAssetRepository(pool)
	accounts := NewSqlcPropertyTaxAccountRepository(pool, nil)
	tenantID, otherTenant := sharedDomain.NewID(), sharedDomain.NewID()
	ctx := tenantCtx(tenantID)
	user := sharedDomain.NewID()

	awa := seedOwner(t, pool, tenantID, "individual", "OWN-AWA")
	sci := seedOwner(t, pool, tenantID, "company", "OWN-SCI")
	villa := seedProperty(t, pool, tenantID, awa, "Villa Cocody")
	shop := seedProperty(t, pool, tenantID, sci, "Magasin Adjamé")
	idle := seedProperty(t, pool, tenantID, sci, "Terrain Bingerville")
	seedTaxEngagement(t, pool, tenantID, villa, awa, "active")
	seedTaxEngagement(t, pool, tenantID, shop, sci, "active")
	seedTaxEngagement(t, pool, tenantID, idle, sci, "closed") // not a mandate any more

	// Awa has a taxpayer profile; SCI has none yet.
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, awa, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	require.NoError(t, accounts.Create(ctx, profile))

	mandates, err := repo.ListTaxMandates(ctx, tenantID, "CI", 2027)
	require.NoError(t, err)
	require.Len(t, mandates, 2, "only active tax engagements are mandates")
	for _, m := range mandates {
		if m.OwnerID == awa {
			require.NotNil(t, m.TaxpayerProfileID)
			assert.Equal(t, profile.ID, *m.TaxpayerProfileID)
		} else {
			assert.Nil(t, m.TaxpayerProfileID)
		}
		assert.Nil(t, m.TaxableAssetID, "no asset yet")
	}

	fy, created := openYear(t, ctx, repo, assets, tenantID, 2027)
	assert.Equal(t, 2, created)
	_, created = openYear(t, ctx, repo, assets, tenantID, 2027)
	assert.Equal(t, 0, created, "opening again adds nothing")
	mandates, err = repo.ListTaxMandates(ctx, tenantID, "CI", 2027)
	require.NoError(t, err)
	for _, m := range mandates {
		assert.NotNil(t, m.TaxableAssetID, "the asset created at opening is found again")
	}

	years, err := repo.ListFiscalYears(ctx, tenantID, "CI")
	require.NoError(t, err)
	require.Len(t, years, 1)
	assert.Equal(t, int64(2), years[0].DossierCount)


	// List, search (accent-insensitive) and the missing-notice filter.
	list, total, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total)
	assert.Equal(t, "Awa Kone", list[0].Taxpayer.Name)
	assert.Equal(t, "mrs", list[0].Taxpayer.Salutation)
	assert.Equal(t, "Villa Cocody", list[0].PropertyTitle)
	assert.Equal(t, "individual", list[0].TaxpayerType)
	assert.Equal(t, "SCI Konan", list[1].Taxpayer.Name)
	assert.Empty(t, list[1].Taxpayer.Salutation)
	found, total, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Search: "adjame", Limit: 20})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	assert.Equal(t, "SCI Konan", found[0].Taxpayer.Name)
	page2, total, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Offset: 1, Limit: 1})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "the total counts every match, not the page")
	require.Len(t, page2, 1)

	// A DGI notice on Awa's tax file creates four instalments that add up to it.
	awaFile := list[0]
	issued := time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC)
	notice, err := taxDomain.NewAssessment(tenantID, awaFile.ID, profile.ID, "AV-2027-001", issued, nil,
		[]taxDomain.AssessmentLine{{Component: "irf", Amount: 300_000}, {Component: "tvha", Amount: 20_000}, {Component: "penalties", Amount: 1}},
		"XOF", "", "", taxDomain.AssessmentSourceManual, user)
	require.NoError(t, err)
	lines, err := taxDomain.ScheduleObligations(notice.Total(), taxDomain.InstalmentSplit{Percentages: []int{25, 25, 25, 25},
		Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}})
	require.NoError(t, err)
	require.NoError(t, repo.RecordAssessment(ctx, notice, 2027, lines))

	// A notice number is unique within the agency among notices not cancelled.
	dupNotice, err := taxDomain.NewAssessment(tenantID, awaFile.ID, profile.ID, "AV-2027-001", issued, nil,
		[]taxDomain.AssessmentLine{{Component: "irf", Amount: 1}}, "XOF", "", "", taxDomain.AssessmentSourceManual, user)
	require.NoError(t, err)
	err = repo.RecordAssessment(ctx, dupNotice, 2027, nil)
	assert.Equal(t, taxDomain.ErrCodeNoticeNumberTaken, fiscalCodeOf(err), "the same number twice in one agency")

	n, err := repo.CountActiveAssessments(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n)
	detail, err := repo.GetDossier(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	require.NotNil(t, detail)
	assert.Equal(t, 2027, detail.FiscalYear)
	require.Len(t, detail.Properties, 1)
	assert.Equal(t, villa, detail.Properties[0].ID)
	require.Len(t, detail.Assessments, 1)
	assert.Equal(t, int64(320_001), detail.Assessments[0].Total())
	assert.ElementsMatch(t, []taxDomain.AssessmentLine{{Component: "irf", Amount: 300_000}, {Component: "tvha", Amount: 20_000}, {Component: "penalties", Amount: 1}},
		detail.Assessments[0].Lines, "the notice comes back as its lines")
	again, err := repo.GetAssessment(ctx, tenantID, notice.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(320_001), again.Total())
	assert.Len(t, again.Lines, 3)
	var lineCount int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT count(*) FROM tax.tax_notice_lines WHERE notice_id = $1::uuid`, notice.ID.String()).Scan(&lineCount))
	assert.Equal(t, 3, lineCount)
	require.Len(t, detail.Obligations, 4)
	var sum int64
	for _, o := range detail.Obligations {
		sum += o.Amount
		assert.Equal(t, "pending", o.Status)
		assert.Equal(t, "assessment", o.Source)
	}
	assert.Equal(t, int64(320_001), sum)

	// P0.2e: the notice's instalment terms are corrected (two, as a company), then back to four; the
	// instalments follow, replaced since nothing refers to them.
	two, err := taxDomain.ScheduleObligations(notice.Total(), taxDomain.InstalmentSplit{Percentages: []int{50, 50},
		Dates: []string{"2027-03-15", "2027-06-15"}})
	require.NoError(t, err)
	require.NoError(t, repo.RescheduleAssessment(ctx, tenantID, notice.ID, "legal_entity", 2027, two, user))
	terms, err := repo.GetAssessment(ctx, tenantID, notice.ID)
	require.NoError(t, err)
	assert.Equal(t, "legal_entity", terms.InstalmentTerms)
	var live, cancelledRows int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT count(*) FILTER (WHERE payment_status <> 'cancelled'), count(*) FILTER (WHERE payment_status = 'cancelled')
		FROM tax.tax_installments WHERE assessment_id = $1::uuid`, notice.ID.String()).Scan(&live, &cancelledRows))
	assert.Equal(t, 2, live)
	assert.Zero(t, cancelledRows, "instalments nothing refers to are replaced, not kept as cancelled")
	require.NoError(t, repo.RescheduleAssessment(ctx, tenantID, notice.ID, "individual", 2027, lines, user))
	assert.Error(t, repo.RescheduleAssessment(tenantCtx(sharedDomain.NewID()), sharedDomain.NewID(), notice.ID, "individual", 2027, lines, user),
		"row-level security: another tenant sees no notice")

	// P0.4e opening position: the queries the import uses.
	opening := NewSqlcTaxOpeningRepository(pool)
	villaAssets, err := opening.AssetsForProperty(ctx, tenantID, villa)
	require.NoError(t, err)
	require.Len(t, villaAssets, 1)
	assert.Equal(t, awaFile.TaxableAssetID, villaAssets[0].ID)
	forAsset, err := opening.DossierForAsset(ctx, tenantID, awa, awaFile.TaxableAssetID, fy.ID)
	require.NoError(t, err)
	require.NotNil(t, forAsset)
	assert.Equal(t, awaFile.ID, *forAsset)
	awaProps, err := opening.OwnerProperties(ctx, tenantID, awa)
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{villa}, awaProps)
	title, err := opening.PropertyTitle(ctx, tenantID, villa)
	require.NoError(t, err)
	assert.Equal(t, "Villa Cocody", title)
	est, prevYear, note := int64(300_000), int64(280_000), "Notice requested"
	require.NoError(t, opening.SetOpening(ctx, tenantID, awaFile.ID, interfaces.OpeningFigures{Estimated: &est, PreviousYear: &prevYear, InternalNote: &note}, user))
	withOpening, err := repo.GetDossier(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	require.NotNil(t, withOpening.EstimatedTotal)
	assert.Equal(t, est, *withOpening.EstimatedTotal)
	assert.Equal(t, prevYear, *withOpening.PreviousYearTotal)
	assert.Equal(t, note, withOpening.InternalNote)
	assert.Equal(t, withOpening.Dossier.CarriedForwardArrears, detail.Dossier.CarriedForwardArrears, "a nil figure keeps what the file holds")
	penalties, err := opening.ImportPenalties(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	assert.Zero(t, penalties)
	byArticle, err := opening.DossiersByArticle(ctx, tenantID, "20270000000099")
	require.NoError(t, err)
	assert.Empty(t, byArticle)

	// P0.4e: a property tax expense Awa's statement paid, linked to her tax file; its payment counts on an instalment.
	expenseID := sharedDomain.NewID()
	_, err = pool.Exec(context.Background(), `INSERT INTO financial.expenses (id, tenant_id, category, description, amount, total_amount, bearer_type,
		bearer_id, incurred_date, paid_date, status, source_type, created_by)
		VALUES ($1::uuid, $2::uuid, 'property_tax', 'Acompte impôt', '{"amount": 90000, "currency": "XOF"}', '{"amount": 90000, "currency": "XOF"}',
		'owner', $3::uuid, '2027-02-20', '2027-02-20', 'paid', 'import', $4::uuid)`, expenseID.String(), tenantID.String(), awa.String(), user.String())
	require.NoError(t, err)
	links := NewSqlcExpenseLinkRepository(pool)
	taxExpenses, err := links.TaxExpenses(ctx, tenantID, &awa, nil)
	require.NoError(t, err)
	require.Len(t, taxExpenses, 1)
	assert.Equal(t, int64(90_000), taxExpenses[0].Amount)
	assert.Equal(t, "XOF", taxExpenses[0].Currency)
	assert.Nil(t, taxExpenses[0].Link)
	ownerFiles, err := links.OwnerTaxFiles(ctx, tenantID, []sharedDomain.ID{awa})
	require.NoError(t, err)
	require.NotEmpty(t, ownerFiles)
	assert.Equal(t, []sharedDomain.ID{villa}, ownerFiles[0].PropertyIDs)
	assert.True(t, ownerFiles[0].Open)
	ownerProps, err := links.OwnerProperties(ctx, tenantID, []sharedDomain.ID{awa})
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{villa}, ownerProps[awa])
	link := &interfaces.ExpenseLink{ID: sharedDomain.NewID(), TenantID: tenantID, ExpenseID: expenseID, Kind: taxDomain.ExpenseLinkTaxFile, DossierID: awaFile.ID, OwnerID: awa,
		Amount: 90_000, Currency: "XOF", PaidOn: time.Date(2027, 2, 20, 0, 0, 0, 0, time.UTC), Origin: taxDomain.ExpenseLinkSuggested, CreatedBy: user}
	inserted, err := links.Insert(ctx, link)
	require.NoError(t, err)
	assert.True(t, inserted)
	dupLink := *link
	dupLink.ID = sharedDomain.NewID()
	inserted, err = links.Insert(ctx, &dupLink)
	require.NoError(t, err)
	assert.False(t, inserted, "one active link per expense")
	records := NewSqlcTaxPaymentRecordRepository(pool)
	fresh, err := repo.GetDossier(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	firstInst := fresh.Obligations[0].ID
	_, err = records.Insert(ctx, []*interfaces.TaxPaymentRecord{{ID: sharedDomain.NewID(), TenantID: tenantID, ProfileID: profile.ID, DossierID: awaFile.ID,
		InstallmentID: &firstInst, GroupID: &link.ID, Source: taxDomain.PaymentSourceExpense, Status: string(taxDomain.PaymentStatusCompleted),
		Number: "EXP-1", Amount: 80_000, Currency: "XOF", PaidOn: link.PaidOn, PaidBy: "owner", TaxYear: 2027, CreatedBy: user}})
	require.NoError(t, err, "the source expense is allowed")
	pendingLinks, err := links.Pending(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	require.Len(t, pendingLinks, 1)
	assert.Equal(t, int64(80_000), pendingLinks[0].Applied)
	taxExpenses, err = links.TaxExpenses(ctx, tenantID, nil, &expenseID)
	require.NoError(t, err)
	require.NotNil(t, taxExpenses[0].Link)
	assert.Equal(t, int64(80_000), taxExpenses[0].Link.Applied)
	assert.Equal(t, 2027, taxExpenses[0].Link.FiscalYear)
	elsewhereTenant := sharedDomain.NewID()
	hidden, err := links.TaxExpenses(tenantCtx(elsewhereTenant), elsewhereTenant, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, hidden, "row-level security")
	locked, err := links.Lock(ctx, tenantID, link.ID)
	require.NoError(t, err)
	assert.True(t, locked)
	group, err := records.ListGroup(ctx, tenantID, link.ID)
	require.NoError(t, err)
	require.Len(t, group, 1)
	insts, err := records.Cancel(ctx, tenantID, []sharedDomain.ID{group[0].ID}, user)
	require.NoError(t, err)
	require.NoError(t, records.RecomputeInstallments(ctx, tenantID, insts))
	require.NoError(t, links.SetUnlinked(ctx, tenantID, link.ID, user))
	locked, err = links.Lock(ctx, tenantID, link.ID)
	require.NoError(t, err)
	assert.False(t, locked, "an ended link")
	// After the unlink the expense can be set aside as an earlier year covered by the account statement: no tax file.
	earlier := &interfaces.ExpenseLink{ID: sharedDomain.NewID(), TenantID: tenantID, ExpenseID: expenseID, Kind: taxDomain.ExpenseLinkEarlierYear, OwnerID: awa,
		Amount: 90_000, Currency: "XOF", PaidOn: link.PaidOn, Origin: taxDomain.ExpenseLinkManual, CreatedBy: user}
	inserted, err = links.Insert(ctx, earlier)
	require.NoError(t, err)
	assert.True(t, inserted)
	taxExpenses, err = links.TaxExpenses(ctx, tenantID, nil, &expenseID)
	require.NoError(t, err)
	require.NotNil(t, taxExpenses[0].Link)
	assert.Equal(t, taxDomain.ExpenseLinkEarlierYear, taxExpenses[0].Link.Kind)
	assert.True(t, taxExpenses[0].Link.DossierID.IsEmpty())
	badKind := *earlier
	badKind.ID, badKind.ExpenseID, badKind.DossierID = sharedDomain.NewID(), sharedDomain.NewID(), awaFile.ID
	_, err = links.Insert(ctx, &badKind)
	assert.Error(t, err, "an earlier year has no tax file")
	legacyOpen, err := links.LegacyInstalmentsWithoutFile(ctx, tenantID)
	require.NoError(t, err)
	assert.Zero(t, legacyOpen)

	missing, total, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, NoticeState: "missing", Limit: 20})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	assert.Equal(t, "SCI Konan", missing[0].Taxpayer.Name)
	withNotice, _, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, NoticeState: "recorded", Limit: 20})
	require.NoError(t, err)
	require.Len(t, withNotice, 1)
	assert.Equal(t, int64(320_001), withNotice[0].Totals.Assessed)
	assert.Equal(t, int64(320_001), withNotice[0].Totals.Outstanding())
	require.NotNil(t, withNotice[0].Totals.NextDueDate)
	assert.Equal(t, time.Date(2027, 3, 15, 0, 0, 0, 0, time.UTC), *withNotice[0].Totals.NextDueDate, "dates leave in UTC, not the server's zone")
	assert.Equal(t, time.UTC, detail.Obligations[0].DueDate.Location())

	obligations, total, err := repo.ListObligations(ctx, tenantID, interfaces.ObligationFilter{FiscalYearID: &fy.ID, DueBefore: ptrTime(time.Date(2027, 6, 30, 0, 0, 0, 0, time.UTC)), Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(2), total, "two instalments are due by the end of June")
	assert.Equal(t, "Awa Kone", obligations[0].Taxpayer.Name)

	// The first instalment is paid; the next year carries the rest forward.
	_, err = pool.Exec(context.Background(), `UPDATE tax.tax_installments SET payment_status = 'paid', paid_amount = amount
		WHERE dossier_id = $1::uuid AND installment_number = 1`, awaFile.ID.String())
	require.NoError(t, err)
	err = repo.RescheduleAssessment(ctx, tenantID, notice.ID, "legal_entity", 2027, two, user)
	assert.Equal(t, taxDomain.ErrCodeInstalmentsInUse, fiscalCodeOf(err), "a paid instalment fixes the schedule")
	next, _ := openYear(t, ctx, repo, assets, tenantID, 2028)
	nextList, _, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: next.ID, Search: "villa", Limit: 20})
	require.NoError(t, err)
	require.Len(t, nextList, 1)
	assert.Equal(t, int64(320_001-80_000), nextList[0].Totals.CarriedForward, "what was not paid in 2027 is carried into 2028")
	assert.Equal(t, int64(240_001), nextList[0].Totals.Outstanding())

	// A credit on Awa's tax for the villa in 2027 (a verified renter withholding) lowers what remains on the
	// 2027 tax file; credits for another year or property do not.
	credits := NewSqlcTaxCreditRepository(pool)
	for _, c := range []taxDomain.TaxCredit{
		{TenantID: tenantID, OwnerID: awa, PropertyID: villa, FiscalYear: 2027, Amount: 50_000},
		{TenantID: tenantID, OwnerID: awa, PropertyID: villa, FiscalYear: 2028, Amount: 7_000},
		{TenantID: tenantID, OwnerID: sci, PropertyID: shop, FiscalYear: 2027, Amount: 9_000},
	} {
		c := c
		c.Source, c.SourceID, c.Currency, c.Components = taxDomain.TaxCreditSourceRenterWithholding, sharedDomain.NewID(), "XOF", []string{"irf", "ipf"}
		require.NoError(t, credits.Create(ctx, &c))
	}
	withCredit, _, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Search: "villa", Limit: 20})
	require.NoError(t, err)
	require.Len(t, withCredit, 1)
	assert.Equal(t, int64(50_000), withCredit[0].Totals.Credits)
	assert.Equal(t, int64(320_001-80_000-50_000), withCredit[0].Totals.Outstanding())
	creditDetail, err := repo.GetDossier(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	require.Len(t, creditDetail.Credits, 1)
	assert.Equal(t, int64(50_000), creditDetail.Credits[0].Amount)

	// The catch-up's facts (P0.4g): the 2027 file's own figures, its due dates, and the 2028 file's arrears read live.
	catchUp := NewSqlcCatchUpRepository(pool)
	totals, err := catchUp.Totals(ctx, tenantID, []sharedDomain.ID{awaFile.ID})
	require.NoError(t, err)
	assert.Equal(t, interfaces.DossierCatchUpTotals{FiscalYear: 2027, Remaining: 320_001 - 80_000 - 50_000}, totals[awaFile.ID], "credits applied")
	dues, err := catchUp.DueDates(ctx, tenantID, []sharedDomain.ID{awaFile.ID})
	require.NoError(t, err)
	require.Len(t, dues[awaFile.ID], 4)
	assert.Zero(t, dues[awaFile.ID][0].Outstanding, "the first instalment is paid")
	nextFile := nextList[0].ID
	arrears, err := catchUp.Arrears(ctx, tenantID, []sharedDomain.ID{nextFile})
	require.NoError(t, err)
	assert.Equal(t, int64(240_001), arrears[nextFile].Arrears)
	require.NotNil(t, arrears[nextFile].ProfileID)
	// A payment towards 2027 lowers the 2028 arrears, which the carried-in snapshot would not.
	_, err = pool.Exec(context.Background(), `UPDATE tax.tax_installments SET payment_status = 'paid', paid_amount = amount
		WHERE dossier_id = $1::uuid AND installment_number = 2`, awaFile.ID.String())
	require.NoError(t, err)
	arrears, err = catchUp.Arrears(ctx, tenantID, []sharedDomain.ID{nextFile})
	require.NoError(t, err)
	assert.Equal(t, int64(160_001), arrears[nextFile].Arrears)
	_, err = pool.Exec(context.Background(), `UPDATE tax.tax_installments SET payment_status = 'pending', paid_amount = jsonb_set(amount, '{amount}', '0')
		WHERE dossier_id = $1::uuid AND installment_number = 2`, awaFile.ID.String())
	require.NoError(t, err)
	latest, err := catchUp.LatestForAssets(ctx, tenantID, []sharedDomain.ID{awaFile.ID}, 2028)
	require.NoError(t, err)
	assert.Equal(t, nextFile, latest[interfaces.AssetKey{OwnerID: awa, AssetID: awaFile.TaxableAssetID}], "the asset's latest tax file carries its arrears")
	owned, err := catchUp.OwnerYearDossiers(ctx, tenantID, awa, 2027, []sharedDomain.ID{villa})
	require.NoError(t, err)
	assert.Equal(t, []sharedDomain.ID{awaFile.ID}, owned)
	byProfile, err := catchUp.ProfileDossiers(ctx, tenantID, 2028, []sharedDomain.ID{*arrears[nextFile].ProfileID})
	require.NoError(t, err)
	assert.Contains(t, byProfile[*arrears[nextFile].ProfileID], nextFile)

	// Arrears payment plans: stored with their dates, cancelled, isolated per agency.
	planID := sharedDomain.NewID()
	plan := &taxDomain.ArrearsPlan{ID: planID, TenantID: tenantID, TaxpayerProfileID: *arrears[nextFile].ProfileID, OwnerID: awa, Reference: "R-1",
		AgreedOn: time.Date(2028, 1, 10, 0, 0, 0, 0, time.UTC), Total: 240_001, Currency: "XOF", Status: taxDomain.ArrearsPlanActive, CreatedBy: &user,
		CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(), Dates: []taxDomain.ArrearsPlanDate{
			{ID: sharedDomain.NewID(), DueDate: time.Date(2028, 3, 31, 0, 0, 0, 0, time.UTC), Amount: 120_000},
			{ID: sharedDomain.NewID(), DueDate: time.Date(2028, 6, 30, 0, 0, 0, 0, time.UTC), Amount: 120_001}}}
	require.NoError(t, catchUp.InsertPlan(ctx, plan))
	gotPlan, err := catchUp.GetPlan(ctx, tenantID, planID)
	require.NoError(t, err)
	require.NotNil(t, gotPlan)
	require.Len(t, gotPlan.Dates, 2)
	assert.Equal(t, int64(120_001), gotPlan.Dates[1].Amount)
	gotPlan.Status, gotPlan.UpdatedAt = taxDomain.ArrearsPlanCancelled, time.Now().UTC()
	require.NoError(t, catchUp.UpdatePlan(ctx, gotPlan))
	plans, err := catchUp.ListPlans(ctx, tenantID, &plan.TaxpayerProfileID, nil)
	require.NoError(t, err)
	require.Len(t, plans, 1)
	assert.Equal(t, taxDomain.ArrearsPlanCancelled, plans[0].Status)
	elsewhere := sharedDomain.NewID()
	noPlans, err := catchUp.ListPlans(tenantCtx(elsewhere), elsewhere, nil, nil)
	require.NoError(t, err)
	assert.Empty(t, noPlans, "row-level security")
	owner, err := catchUp.ProfileOwner(ctx, tenantID, plan.TaxpayerProfileID)
	require.NoError(t, err)
	require.NotNil(t, owner)
	assert.Equal(t, awa, *owner)

	// Cancelling the notice cancels its unpaid instalments and keeps the paid one.
	cancelled, err := repo.CancelAssessment(ctx, tenantID, notice.ID, user)
	require.NoError(t, err)
	assert.Equal(t, 3, cancelled)
	_, err = repo.CancelAssessment(ctx, tenantID, notice.ID, user)
	assert.Error(t, err, "a cancelled notice cannot be cancelled again")
	detail, err = repo.GetDossier(ctx, tenantID, awaFile.ID)
	require.NoError(t, err)
	statuses := map[string]int{}
	for _, o := range detail.Obligations {
		statuses[o.Status]++
	}
	assert.Equal(t, map[string]int{"paid": 1, "cancelled": 3}, statuses)

	_, err = pool.Exec(context.Background(), `UPDATE tax.tax_installments SET payment_status = 'pending', due_date = now() + interval '5 days'
		WHERE dossier_id = $1::uuid AND installment_number = 3`, awaFile.ID.String())
	require.NoError(t, err)

	// An unpaid instalment past its due date reads as overdue without any job marking it.
	_, err = pool.Exec(context.Background(), `UPDATE tax.tax_installments SET payment_status = 'pending', due_date = now() - interval '3 days'
		WHERE dossier_id = $1::uuid AND installment_number = 2`, awaFile.ID.String())
	require.NoError(t, err)
	overdue, total, err := repo.ListObligations(ctx, tenantID, interfaces.ObligationFilter{DossierID: &awaFile.ID, Status: "overdue", Limit: 20})
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	assert.Equal(t, 2, overdue[0].Number)
	files, _, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Search: "villa", Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(1), files[0].Totals.OverdueCount)

	// Another agency sees nothing.
	other := tenantCtx(otherTenant)
	none, total, err := repo.ListDossiers(other, otherTenant, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	assert.Empty(t, none)
	assert.Equal(t, int64(0), total)
	gone, err := repo.GetDossier(other, otherTenant, awaFile.ID)
	require.NoError(t, err)
	assert.Nil(t, gone)
	noYear, err := repo.GetFiscalYear(other, otherTenant, "CI", 2027)
	require.NoError(t, err)
	assert.Nil(t, noYear)
	noNotice, err := repo.GetAssessment(other, otherTenant, notice.ID)
	require.NoError(t, err)
	assert.Nil(t, noNotice)
	// The test pool is a superuser (no RLS); what isolates notice lines is forced row-level security with
	// the tenant policy, checked here (and by the RLS coverage test for every agency table).
	var rls, forced bool
	var policies int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT c.relrowsecurity, c.relforcerowsecurity,
		(SELECT count(*) FROM pg_policies p WHERE p.schemaname = 'tax' AND p.tablename = 'tax_notice_lines' AND p.policyname = 'tenant_isolation')
		FROM pg_class c WHERE c.oid = 'tax.tax_notice_lines'::regclass`).Scan(&rls, &forced, &policies))
	assert.True(t, rls && forced, "notice lines are under forced row-level security")
	assert.Equal(t, 1, policies)
	// Coverage: both eligible properties have their file; a property engaged after opening has none yet.
	duplex := seedProperty(t, pool, tenantID, awa, "Duplex Riviera")
	seedTaxEngagement(t, pool, tenantID, duplex, awa, "active")
	coverage, err := repo.ListYearFileCoverage(ctx, tenantID, fy.ID, 2027)
	require.NoError(t, err)
	require.Len(t, coverage, 3, "one row per active tax engagement")
	noFile := 0
	for _, c := range coverage {
		if !c.HasFile {
			noFile++
			assert.Equal(t, duplex, c.PropertyID)
			assert.Equal(t, "Duplex Riviera", c.PropertyLabel)
			assert.Equal(t, awa, c.OwnerID)
		}
	}
	assert.Equal(t, 1, noFile)
	otherCoverage, err := repo.ListYearFileCoverage(tenantCtx(otherTenant), otherTenant, fy.ID, 2027)
	require.NoError(t, err)
	assert.Empty(t, otherCoverage, "another agency sees nothing")
}

func ptrTime(t time.Time) *time.Time { return &t }

// fiscalCodeOf is the code of a fiscal error, empty for any other error.
func fiscalCodeOf(err error) string {
	var fe *taxDomain.FiscalError
	if errors.As(err, &fe) {
		return fe.Code
	}
	return ""
}
