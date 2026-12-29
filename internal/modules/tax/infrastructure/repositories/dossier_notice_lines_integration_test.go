//go:build integration

package repositories

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Notices as printed (property tax P0.2d) against real Postgres: lines with nature codes, base and rate, an
// unmapped line, a notice recorded by its total and completed later, and a renter withholding credit held
// while the notice has no line mapped to what it reduces. Values are synthetic.
func TestSqlcDossierRepository_NoticesAsPrinted_Integration(t *testing.T) {
	pool, closeFn := fiscalTestPool(t)
	defer closeFn()
	repo := NewSqlcDossierRepository(pool)
	assets := NewSqlcTaxableAssetRepository(pool)
	accounts := NewSqlcPropertyTaxAccountRepository(pool, nil)
	tenantID := sharedDomain.NewID()
	ctx := tenantCtx(tenantID)
	user := sharedDomain.NewID()

	owner := seedOwner(t, pool, tenantID, "individual", "OWN-P02D")
	land := seedProperty(t, pool, tenantID, owner, "Terrain Test")
	seedTaxEngagement(t, pool, tenantID, land, owner, "active")
	profile, err := taxDomain.NewPropertyTaxAccount(tenantID, owner, user, "CI", nil)
	require.NoError(t, err)
	profile.TaxpayerType = taxDomain.TaxpayerType("individual")
	require.NoError(t, accounts.Create(ctx, profile))
	fy, _ := openYear(t, ctx, repo, assets, tenantID, 2026)
	list, _, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	require.Len(t, list, 1)
	file := list[0]
	split := taxDomain.InstalmentSplit{Percentages: []int{25, 25, 25, 25}, Dates: []string{"2026-03-15", "2026-06-15", "2026-09-15", "2026-12-15"}}
	issued := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	// A credit on the owner's 2026 tax for this property, against irf and ipf.
	credits := NewSqlcTaxCreditRepository(pool)
	require.NoError(t, credits.Create(ctx, &taxDomain.TaxCredit{TenantID: tenantID, OwnerID: owner, PropertyID: land, FiscalYear: 2026,
		Source: taxDomain.TaxCreditSourceRenterWithholding, SourceID: sharedDomain.NewID(), Amount: 10_000, Currency: "XOF",
		Components: []string{"irf", "ipf"}}))

	// 1. Recorded by its total alone: flagged, instalments from the total, the credit held.
	notice, err := taxDomain.NewNotice(taxDomain.NoticeInput{TenantID: tenantID, DossierID: file.ID, ProfileID: profile.ID,
		NoticeNumber: "AV-TEST-1", IssueDate: issued, TotalOnly: true, Total: 297_000, Currency: "XOF",
		Source: taxDomain.AssessmentSourceManual, CreatedBy: user})
	require.NoError(t, err)
	schedule, err := taxDomain.ScheduleObligations(notice.Total(), split)
	require.NoError(t, err)
	require.NoError(t, repo.RecordAssessment(ctx, notice, 2026, schedule))

	got, err := repo.GetAssessment(ctx, tenantID, notice.ID)
	require.NoError(t, err)
	assert.True(t, got.LinesToComplete())
	assert.Equal(t, int64(297_000), got.Total(), "the total of a notice without lines is read back")
	assert.Empty(t, got.Lines)
	rows, _, err := repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(297_000), rows[0].Totals.Assessed)
	assert.Equal(t, int64(1), rows[0].Totals.LinesToComplete)
	assert.Equal(t, int64(0), rows[0].Totals.Credits, "nothing on the notice carries irf or ipf: the credit is held")
	assert.Equal(t, int64(10_000), rows[0].Totals.CreditsHeld)
	assert.Equal(t, int64(297_000), rows[0].Totals.Outstanding())

	// 2. The lines are entered as printed: one unmapped nature code. Still held (no mapped line).
	base, rate := int64(29_700_000), 100
	require.NoError(t, got.CompleteLines([]taxDomain.AssessmentLine{
		{NatureCode: "000", NatureLabel: "Terrain nu sans revenu", Base: &base, RateBps: &rate, Amount: 297_000},
	}, "2026 0001 2345 6"))
	require.NoError(t, repo.CompleteAssessmentLines(ctx, got, user))
	assert.Error(t, repo.CompleteAssessmentLines(ctx, got, user), "a notice is completed once")
	again, err := repo.GetAssessment(ctx, tenantID, notice.ID)
	require.NoError(t, err)
	assert.False(t, again.LinesToComplete())
	assert.Equal(t, "2026000123456", again.ArticleNumber)
	require.Len(t, again.Lines, 1)
	line := again.Lines[0]
	assert.Equal(t, "000", line.NatureCode)
	assert.Equal(t, "Terrain nu sans revenu", line.NatureLabel)
	assert.True(t, line.Unmapped())
	require.NotNil(t, line.Base)
	require.NotNil(t, line.RateBps)
	assert.Equal(t, int64(29_700_000), *line.Base)
	assert.Equal(t, 100, *line.RateBps)
	rows, _, err = repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(0), rows[0].Totals.LinesToComplete)
	assert.Equal(t, int64(10_000), rows[0].Totals.CreditsHeld)

	// 3. A corrected notice with a line mapped to irf (two lines sharing a component are allowed when
	// printed): the credit applies.
	_, err = repo.CancelAssessment(ctx, tenantID, notice.ID, user)
	require.NoError(t, err)
	printed, err := taxDomain.NewNotice(taxDomain.NoticeInput{TenantID: tenantID, DossierID: file.ID, ProfileID: profile.ID,
		NoticeNumber: "AV-TEST-2", ArticleNumber: "20260001234567", IssueDate: issued, Currency: "XOF",
		Lines: []taxDomain.AssessmentLine{
			{NatureCode: "101", NatureLabel: "Bâti A", Component: "irf", Amount: 100_000},
			{NatureCode: "102", NatureLabel: "Bâti B", Component: "irf", Amount: 50_000},
			{Component: "penalties", Amount: 1},
		}, Source: taxDomain.AssessmentSourceManual, CreatedBy: user})
	require.NoError(t, err)
	schedule, err = taxDomain.ScheduleObligations(printed.Total(), split)
	require.NoError(t, err)
	require.NoError(t, repo.RecordAssessment(ctx, printed, 2026, schedule))
	detail, err := repo.GetDossier(ctx, tenantID, file.ID)
	require.NoError(t, err)
	var active *taxDomain.Assessment
	for _, a := range detail.Assessments {
		if a.Status != taxDomain.AssessmentStatusCancelled {
			active = a
		}
	}
	require.NotNil(t, active)
	require.Len(t, active.Lines, 3)
	assert.Equal(t, []string{"101", "102", ""}, []string{active.Lines[0].NatureCode, active.Lines[1].NatureCode, active.Lines[2].NatureCode},
		"lines come back in their printed order")
	assert.Equal(t, int64(150_000), active.Line("irf"))
	rows, _, err = repo.ListDossiers(ctx, tenantID, interfaces.DossierFilter{FiscalYearID: fy.ID, Limit: 20})
	require.NoError(t, err)
	assert.Equal(t, int64(150_001), rows[0].Totals.Assessed)
	assert.Equal(t, int64(10_000), rows[0].Totals.Credits)
	assert.Equal(t, int64(0), rows[0].Totals.CreditsHeld)

	// The tax set-aside reads the assessment from the notice totals.
	assessed, notices, err := NewSqlcSetAsideRepository(pool).Assessed(ctx, tenantID, owner, 2026, []sharedDomain.ID{land})
	require.NoError(t, err)
	assert.Equal(t, int64(150_001), assessed)
	assert.Equal(t, int64(1), notices)
	var lineRows int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT count(*) FROM tax.tax_notice_lines WHERE notice_id = $1::uuid`,
		notice.ID.String()).Scan(&lineRows))
	assert.Equal(t, 1, lineRows, "the completed notice keeps its line after cancellation")
}
