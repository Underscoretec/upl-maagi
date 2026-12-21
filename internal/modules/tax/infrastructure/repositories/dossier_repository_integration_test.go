//go:build integration

package repositories

import (
	"context"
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

	// The daily installment-due sweep skips instalments of tax files (they never become draft owner
	// expenses); an instalment without a tax file is still swept.
	legacy := sharedDomain.NewID()
	_, err = pool.Exec(context.Background(), `INSERT INTO tax.tax_installments (id, tenant_id, tax_account_id, installment_number, quarter,
			tax_year, due_date, amount, paid_amount, payment_status, created_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 1, 1, 2027, now() + interval '5 days', '{"amount": 1000, "currency": "XOF"}',
			'{"amount": 0, "currency": "XOF"}', 'pending', $4::uuid)`, legacy.String(), tenantID.String(), profile.ID.String(), user.String())
	require.NoError(t, err)
	_, err = pool.Exec(context.Background(), `UPDATE tax.tax_installments SET payment_status = 'pending', due_date = now() + interval '5 days'
		WHERE dossier_id = $1::uuid AND installment_number = 3`, awaFile.ID.String())
	require.NoError(t, err)
	swept, err := NewSqlcTaxInstallmentRepository(pool).FindPendingDueWithin(ctx, 30)
	require.NoError(t, err)
	sweptIDs := map[sharedDomain.ID]bool{}
	for _, i := range swept {
		sweptIDs[i.ID] = true
	}
	assert.True(t, sweptIDs[legacy], "an instalment without a tax file is still swept")
	for _, o := range detail.Obligations {
		assert.False(t, sweptIDs[o.ID], "an instalment of a tax file is never swept")
	}
	_, err = pool.Exec(context.Background(), `DELETE FROM tax.tax_installments WHERE id = $1::uuid`, legacy.String())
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
}

func ptrTime(t time.Time) *time.Time { return &t }
