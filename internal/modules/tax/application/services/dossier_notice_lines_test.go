package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// Notices as printed (P0.2d): lines in the authority's nature codes, the pack's mapping, total-only notices
// and credits held when no line carries what they reduce. Values are synthetic.

// printedRuleSets is the test rule set with nature codes: 101 maps to irf, 000 is known but unmapped.
func printedRuleSets() fakeRuleSets {
	sets := dossierRuleSets()
	rs := sets["CI"][0]
	rs.NatureCodes = domain.NatureCodes{
		{Code: "101", Label: "Revenu foncier bâti", Labels: map[string]string{"en": "Built property income"}, Component: "irf"},
		{Code: "000", Label: "Terrain nu sans revenu", Labels: map[string]string{"en": "Unbuilt land without income"}},
	}
	sets["CI"][0] = rs
	return sets
}

func ptr[T any](v T) *T { return &v }

func TestRecordNotice_LinesAsPrintedAreMappedThroughThePack(t *testing.T) {
	ctx := context.Background()
	repo := newFakeDossierRepo()
	repo.detail = dossierDetail("individual")
	svc := NewDossierService(repo, nil, nil, printedRuleSets()).WithCurrencies(ciCurrency)

	req := noticeReq(repo.detail)
	req.ArticleNumber = " 2027 000 111 222 3 "
	req.Lines = []NoticeLineInput{
		{NatureCode: "101", Base: ptr(int64(10_000_000)), RateBps: ptr(300), Amount: 300_000},
		{NatureCode: "000", NatureLabel: "Terrain nu sans revenu", Base: ptr(int64(1_000_000)), RateBps: ptr(100), Amount: 10_000},
		{NatureCode: "999", NatureLabel: "Nature inconnue", Amount: 2},
	}
	req.Total = 310_002
	res, err := svc.RecordNotice(ctx, sharedDomain.NewID(), req, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "20270001112223", res.Notice.ArticleNumber, "spaces removed")
	assert.Equal(t, domain.NoticeLinesComplete, res.Notice.LinesStatus)
	assert.Equal(t, int64(310_002), res.Notice.Total.Amount)
	require.Len(t, res.Notice.Lines, 3)
	assert.Equal(t, "irf", res.Notice.Lines[0].Component, "a known code takes the pack's component")
	assert.Equal(t, "Revenu foncier bâti", res.Notice.Lines[0].NatureLabel, "and the pack's label when none is typed")
	assert.False(t, res.Notice.Lines[0].Unmapped)
	require.NotNil(t, res.Notice.Lines[0].Base)
	assert.Equal(t, int64(10_000_000), res.Notice.Lines[0].Base.Amount)
	assert.Empty(t, res.Notice.Lines[1].Component, "a code the pack maps to no component stays unmapped")
	assert.True(t, res.Notice.Lines[1].Unmapped)
	assert.True(t, res.Notice.Lines[2].Unmapped, "an unknown code is kept and flagged, never forced into a tax")
	assert.Equal(t, 2, res.Notice.UnmappedLines)
	require.Len(t, res.Obligations, 4, "instalments come from the total as before")
	assert.Equal(t, int64(77_500), res.Obligations[0].Amount.Amount)

	// The total, when given, must be the sum of the lines.
	repo.detail = dossierDetail("individual")
	req.Total = 1
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), req, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeNoticeTotalMismatch, fiscalCode(t, err))

	// An unknown code without a label is refused: the label is printed on the notice.
	req.Total = 0
	req.Lines = []NoticeLineInput{{NatureCode: "888", Amount: 5}}
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), req, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeNatureLabelRequired, fiscalCode(t, err))

	req.Lines = []NoticeLineInput{{Component: "irf", Amount: 5}}
	req.ArticleNumber = "2027-ABC"
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), req, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeInvalidArticleNumber, fiscalCode(t, err))

	req.ArticleNumber = ""
	req.Lines = nil
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), req, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeInvalidAmount, fiscalCode(t, err), "neither lines nor a total")
}

func TestRecordNotice_TotalOnlyThenCompleteLines(t *testing.T) {
	ctx := context.Background()
	repo := newFakeDossierRepo()
	repo.detail = dossierDetail("individual")
	svc := NewDossierService(repo, nil, nil, printedRuleSets()).WithCurrencies(ciCurrency)

	req := noticeReq(repo.detail)
	req.Lines, req.TotalOnly, req.Total = nil, true, 297_000
	res, err := svc.RecordNotice(ctx, sharedDomain.NewID(), req, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.NoticeLinesToComplete, res.Notice.LinesStatus)
	assert.Empty(t, res.Notice.Lines)
	assert.Equal(t, int64(297_000), res.Notice.Total.Amount)
	require.Len(t, res.Obligations, 4, "instalments from the total")

	withLines := req
	withLines.Lines = []NoticeLineInput{{Component: "irf", Amount: 297_000}}
	repo.detail = dossierDetail("individual")
	_, err = svc.RecordNotice(ctx, sharedDomain.NewID(), withLines, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeTotalOnlyWithLines, fiscalCode(t, err))

	id := res.Notice.ID
	notice := repo.notices[id]
	repo.detail = dossierDetail("individual")
	repo.detail.Dossier.ID = notice.DossierID

	// Lines that do not add up to the recorded total are refused: a different total is a correction.
	_, err = svc.CompleteNoticeLines(ctx, sharedDomain.NewID(), id, CompleteNoticeLinesRequest{
		Lines: []NoticeLineInput{{NatureCode: "000", Amount: 290_000}}}, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeNoticeTotalMismatch, fiscalCode(t, err))
	assert.Nil(t, repo.completed)

	out, err := svc.CompleteNoticeLines(ctx, sharedDomain.NewID(), id, CompleteNoticeLinesRequest{
		ArticleNumber: "2027 1234567 89",
		Lines:         []NoticeLineInput{{NatureCode: "000", Base: ptr(int64(29_700_000)), RateBps: ptr(100), Amount: 297_000}},
	}, sharedDomain.NewID())
	require.NoError(t, err)
	assert.Equal(t, domain.NoticeLinesComplete, out.LinesStatus)
	assert.Equal(t, "2027123456789", out.ArticleNumber)
	assert.Equal(t, 1, out.UnmappedLines)
	require.NotNil(t, repo.completed)

	_, err = svc.CompleteNoticeLines(ctx, sharedDomain.NewID(), id, CompleteNoticeLinesRequest{
		Lines: []NoticeLineInput{{NatureCode: "000", Amount: 297_000}}}, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeNoticeLinesComplete, fiscalCode(t, err), "lines are entered once")

	_, err = svc.CompleteNoticeLines(ctx, sharedDomain.NewID(), sharedDomain.NewID(), CompleteNoticeLinesRequest{}, sharedDomain.NewID())
	assert.Equal(t, domain.ErrCodeAssessmentNotFound, fiscalCode(t, err))
}

func TestDossierDetail_CreditIsHeldWithoutAMappedLine(t *testing.T) {
	d := dossierDetail("individual")
	credit := domain.TaxCredit{ID: sharedDomain.NewID(), Amount: 40_000, Currency: "XOF", Components: []string{"irf", "ipf"}}
	d.Credits = []domain.TaxCredit{credit}
	d.Obligations = nil

	// A notice recorded by its total: nothing to apply the credit to.
	totalOnly := &domain.Assessment{Status: domain.AssessmentStatusRecorded, Amount: 297_000, LinesStatus: domain.NoticeLinesToComplete, Currency: "XOF"}
	d.Assessments = []*domain.Assessment{totalOnly}
	r := detailResponse(d)
	assert.Equal(t, int64(297_000), r.Totals.Assessed.Amount, "a total-only notice counts by its total")
	assert.Equal(t, int64(1), r.Totals.LinesToCompleteCount)
	assert.Equal(t, int64(0), r.Totals.Credits.Amount)
	assert.Equal(t, int64(40_000), r.Totals.CreditsHeld.Amount)
	assert.True(t, r.Credits[0].Held)

	// An unmapped line only: still held.
	d.Assessments = []*domain.Assessment{{Status: domain.AssessmentStatusRecorded, Currency: "XOF",
		Lines: []domain.AssessmentLine{{NatureCode: "000", NatureLabel: "Terrain", Amount: 297_000}}}}
	r = detailResponse(d)
	assert.True(t, r.Credits[0].Held)
	assert.Equal(t, 1, r.Notices[0].UnmappedLines)

	// A line mapped to a component the credit reduces: applied.
	d.Assessments = []*domain.Assessment{{Status: domain.AssessmentStatusRecorded, Currency: "XOF",
		Lines: []domain.AssessmentLine{{NatureCode: "101", NatureLabel: "Revenu", Component: "irf", Amount: 297_000}}}}
	r = detailResponse(d)
	assert.False(t, r.Credits[0].Held)
	assert.Equal(t, int64(40_000), r.Totals.Credits.Amount)
	assert.Equal(t, int64(0), r.Totals.CreditsHeld.Amount)

	// No notice yet: the credit is not held (nothing is misapplied).
	d.Assessments = nil
	r = detailResponse(d)
	assert.False(t, r.Credits[0].Held)
}

func TestGetDossier_ListsTheYearsNatureCodes(t *testing.T) {
	repo := newFakeDossierRepo()
	repo.detail = dossierDetail("individual")
	svc := NewDossierService(repo, nil, nil, printedRuleSets()).WithCurrencies(ciCurrency)
	d, err := svc.GetDossier(context.Background(), sharedDomain.NewID(), repo.detail.Dossier.ID)
	require.NoError(t, err)
	require.Len(t, d.NatureCodes, 2)
	assert.Equal(t, NatureCodeResponse{Code: "101", Label: "Revenu foncier bâti", Labels: map[string]string{"en": "Built property income"}, Component: "irf"}, d.NatureCodes[0])
	assert.Empty(t, d.NatureCodes[1].Component)
}
