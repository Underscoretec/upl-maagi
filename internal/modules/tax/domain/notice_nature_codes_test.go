package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func natureEntry(t *testing.T, codes NatureCodes) CatalogEntry {
	t.Helper()
	raw, err := json.Marshal(natureCodesValue{Codes: codes})
	require.NoError(t, err)
	return CatalogEntry{ID: "xx.notice.dgi_codes.v1", RuleKey: RuleKeyNatureCodes, Value: raw, EffectiveFromFiscalYear: 2026,
		Version: 1, Source: "sample notice", VerificationStatus: VerificationUnverified}
}

func TestNatureCodes_CatalogEntryValidates(t *testing.T) {
	ok := natureEntry(t, NatureCodes{{Code: "000", Label: "Terrain nu"}, {Code: "101", Label: "Bâti", Component: "irf"}})
	require.NoError(t, ok.Validate())
	for name, codes := range map[string]NatureCodes{
		"repeated":    {{Code: "000", Label: "A"}, {Code: "000", Label: "B"}},
		"bad shape":   {{Code: "0 0", Label: "A"}},
		"no label":    {{Code: "000"}},
		"bad mapping": {{Code: "000", Label: "A", Component: "IRF"}},
	} {
		assert.Error(t, natureEntry(t, codes).Validate(), name)
	}
}

func TestNatureCodes_RuleSetLookupAndComponentCheck(t *testing.T) {
	rs := &RuleSet{ID: "xx-2026", FiscalYear: 2026, EffectiveFrom: "2026-01-01", VerificationStatus: VerificationUnverified,
		Categories:  []RuleCategory{{Code: "irf"}},
		NatureCodes: NatureCodes{{Code: "000", Label: "Terrain nu"}, {Code: "101", Label: "Bâti", Component: "irf"}}}
	c, ok := rs.NatureCodeLookup(" 101 ")
	require.True(t, ok)
	assert.Equal(t, "irf", c.Component)
	c, ok = rs.NatureCodeLookup("000")
	require.True(t, ok)
	assert.Empty(t, c.Component, "known but unmapped")
	_, ok = rs.NatureCodeLookup("999")
	assert.False(t, ok)
	var none *RuleSet
	_, ok = none.NatureCodeLookup("000")
	assert.False(t, ok)

	rs.NatureCodes = append(rs.NatureCodes, NatureCode{Code: "200", Label: "Autre", Component: "council_tax"})
	assert.Error(t, rs.Validate(), "a code mapped to a component the year does not have")
}

func TestNormalizeArticleNumber(t *testing.T) {
	v, err := NormalizeArticleNumber(" 2026 000 123 456 7 ")
	require.NoError(t, err)
	assert.Equal(t, "20260001234567", v)
	v, err = NormalizeArticleNumber("   ")
	require.NoError(t, err)
	assert.Empty(t, v)
	_, err = NormalizeArticleNumber("2026-0001")
	assert.Equal(t, ErrCodeInvalidArticleNumber, code(t, err))
}

func TestNewNotice_LinesAsPrintedAndTotalOnly(t *testing.T) {
	issued := time.Date(2026, 2, 10, 0, 0, 0, 0, time.UTC)
	base := NoticeInput{TenantID: domain.NewID(), DossierID: domain.NewID(), ProfileID: domain.NewID(), NoticeNumber: "N-1",
		IssueDate: issued, Currency: "xof", Source: AssessmentSourceManual, CreatedBy: domain.NewID()}
	b, r := int64(29_700_000), 100

	in := base
	in.Lines = []AssessmentLine{
		{NatureCode: " 000 ", NatureLabel: " Terrain nu ", Base: &b, RateBps: &r, Amount: 297_000},
		{NatureCode: "101", NatureLabel: "Bâti", Component: "irf", Amount: 3},
		{NatureCode: "102", NatureLabel: "Bâti 2", Component: "irf", Amount: 4},
	}
	a, err := NewNotice(in)
	require.NoError(t, err)
	assert.Equal(t, NoticeLinesComplete, a.LinesStatus)
	assert.Equal(t, int64(297_007), a.Total())
	assert.Equal(t, "000", a.Lines[0].NatureCode)
	assert.Equal(t, "Terrain nu", a.Lines[0].NatureLabel)
	assert.True(t, a.Lines[0].Unmapped())
	assert.Equal(t, int64(7), a.Line("irf"), "two nature codes may map to one component")
	assert.True(t, a.HasComponent([]string{"ipf", "irf"}))
	assert.False(t, a.HasComponent([]string{"ipf"}))

	in = base
	in.Lines = []AssessmentLine{{Amount: 5}}
	_, err = NewNotice(in)
	assert.Equal(t, ErrCodeNoticeLineIdentity, code(t, err))
	in.Lines = []AssessmentLine{{NatureCode: "000", NatureLabel: "x", Amount: 5, RateBps: func() *int { v := -1; return &v }()}}
	_, err = NewNotice(in)
	assert.Equal(t, ErrCodeInvalidAmount, code(t, err))

	in = base
	in.TotalOnly, in.Total = true, 297_000
	a, err = NewNotice(in)
	require.NoError(t, err)
	assert.True(t, a.LinesToComplete())
	assert.Equal(t, int64(297_000), a.Total())
	assert.Empty(t, a.Lines)
	in.Total = 0
	_, err = NewNotice(in)
	assert.Equal(t, ErrCodeInvalidAmount, code(t, err))
}

func TestAssessment_CompleteLines(t *testing.T) {
	a := &Assessment{Status: AssessmentStatusRecorded, Amount: 297_000, LinesStatus: NoticeLinesToComplete, Lines: []AssessmentLine{}}
	err := a.CompleteLines([]AssessmentLine{{NatureCode: "000", NatureLabel: "Terrain nu", Amount: 290_000}}, "")
	assert.Equal(t, ErrCodeNoticeTotalMismatch, code(t, err), "the lines must add up to the recorded total")
	err = a.CompleteLines([]AssessmentLine{{NatureCode: "000", NatureLabel: "Terrain nu", Amount: 297_000}}, "2026 123")
	require.NoError(t, err)
	assert.Equal(t, NoticeLinesComplete, a.LinesStatus)
	assert.Equal(t, "2026123", a.ArticleNumber)
	assert.Equal(t, int64(297_000), a.Total())
	err = a.CompleteLines([]AssessmentLine{{NatureCode: "000", NatureLabel: "x", Amount: 297_000}}, "")
	assert.Equal(t, ErrCodeNoticeLinesComplete, code(t, err))

	cancelled := &Assessment{Status: AssessmentStatusCancelled, Amount: 1, LinesStatus: NoticeLinesToComplete}
	assert.Equal(t, ErrCodeAssessmentNotFound, code(t, cancelled.CompleteLines([]AssessmentLine{{Component: "irf", Amount: 1}}, "")))
}
