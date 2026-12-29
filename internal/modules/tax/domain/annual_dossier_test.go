package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/shared/domain"
)

func code(t *testing.T, err error) string {
	t.Helper()
	fe, ok := err.(*FiscalError)
	require.True(t, ok, "expected a FiscalError, got %v", err)
	return fe.Code
}

func TestNewFiscalYear(t *testing.T) {
	fy, err := NewFiscalYear(domain.NewID(), " ci ", 2027, "ci-2027", domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, "CI", fy.CountryCode)
	assert.Equal(t, FiscalYearOpen, fy.Status)

	_, err = NewFiscalYear(domain.NewID(), "", 2027, "ci-2027", domain.NewID())
	assert.Equal(t, ErrCodeCountryUnknown, code(t, err))
	_, err = NewFiscalYear(domain.NewID(), "CI", 1999, "ci-1999", domain.NewID())
	assert.Equal(t, ErrCodeInvalidFiscalYear, code(t, err))
	_, err = NewFiscalYear(domain.NewID(), "CI", 2027, " ", domain.NewID())
	assert.Equal(t, ErrCodeRuleSetNotFound, code(t, err))
}

func TestNewAnnualDossier_PartiesStartAsTheFirstJanuaryTaxpayer(t *testing.T) {
	owner := domain.NewID()
	d, err := NewAnnualDossier(domain.NewID(), domain.NewID(), domain.NewID(), owner, nil, nil, "xof", 12_000, DossierOriginFiscalYearOpen, domain.NewID())
	require.NoError(t, err)
	assert.Equal(t, owner, d.CurrentOwnerID)
	assert.Equal(t, owner, d.RegisteredTaxpayerOwnerID)
	assert.Equal(t, owner, d.FundingPartyOwnerID)
	assert.Equal(t, MutationNotStarted, d.MutationStatus)
	assert.Equal(t, DossierOpen, d.Status)
	assert.Equal(t, "XOF", d.Currency)

	_, err = NewAnnualDossier(domain.NewID(), domain.NewID(), domain.ID{}, owner, nil, nil, "XOF", 0, DossierOriginManual, domain.NewID())
	assert.Equal(t, ErrCodeAssetNotFound, code(t, err))
	_, err = NewAnnualDossier(domain.NewID(), domain.NewID(), domain.NewID(), domain.ID{}, nil, nil, "XOF", 0, DossierOriginManual, domain.NewID())
	assert.Equal(t, ErrCodeDossierTaxpayerRequired, code(t, err))
	_, err = NewAnnualDossier(domain.NewID(), domain.NewID(), domain.NewID(), owner, nil, nil, "XOF", -1, DossierOriginManual, domain.NewID())
	assert.Equal(t, ErrCodeInvalidAmount, code(t, err))
	_, err = NewAnnualDossier(domain.NewID(), domain.NewID(), domain.NewID(), owner, nil, nil, "XOF", 0, "other", domain.NewID())
	assert.Equal(t, ErrCodeInvalidDossierOrigin, code(t, err))
}

func lines(pairs ...any) []AssessmentLine {
	out := []AssessmentLine{}
	for k := 0; k < len(pairs); k += 2 {
		out = append(out, AssessmentLine{Component: pairs[k].(string), Amount: int64(pairs[k+1].(int))})
	}
	return out
}

func TestNewAssessment(t *testing.T) {
	issued := time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC)
	newA := func(number string, date time.Time, profile domain.ID, l []AssessmentLine, source AssessmentSource) (*Assessment, error) {
		return NewAssessment(domain.NewID(), domain.NewID(), profile, number, date, nil, l, "xof", "", "", source, domain.NewID())
	}
	a, err := newA(" AV-2027-001 ", issued, domain.NewID(), lines("irf", 300_000, "ipf", 0, " TVHA ", 20_000), AssessmentSourceManual)
	require.NoError(t, err)
	assert.Equal(t, int64(320_000), a.Total())
	assert.Equal(t, "AV-2027-001", a.NoticeNumber)
	assert.Equal(t, AssessmentRecorded, a.Verification)
	assert.Equal(t, []AssessmentLine{{Component: "irf", Amount: 300_000}, {Component: "tvha", Amount: 20_000}}, a.Lines, "zero lines are dropped, codes normalised")
	assert.Equal(t, int64(20_000), a.Line("tvha"))
	assert.Equal(t, int64(0), a.Line("ipf"))

	imported, err := newA("IMP-1", issued, domain.NewID(), lines("irf", 1), AssessmentSourceImport)
	require.NoError(t, err)
	assert.Equal(t, AssessmentImportedUnverified, imported.Verification, "an import has no document behind it")

	cases := map[string]func() error{
		ErrCodeNoticeNumberRequired: func() error {
			_, e := newA(" ", issued, domain.NewID(), lines("irf", 1), AssessmentSourceManual)
			return e
		},
		ErrCodeNoticeDateRequired: func() error {
			_, e := newA("N", time.Time{}, domain.NewID(), lines("irf", 1), AssessmentSourceManual)
			return e
		},
		ErrCodeDossierTaxpayerRequired: func() error {
			_, e := newA("N", issued, domain.ID{}, lines("irf", 1), AssessmentSourceManual)
			return e
		},
		ErrCodeInvalidAmount: func() error {
			_, e := newA("N", issued, domain.NewID(), lines("irf", 0), AssessmentSourceManual)
			return e
		},
		ErrCodeInvalidAssessmentSource: func() error { _, e := newA("N", issued, domain.NewID(), lines("irf", 1), "scan"); return e },
		ErrCodeUnknownComponent: func() error {
			_, e := newA("N", issued, domain.NewID(), lines("IRF-2026", 1), AssessmentSourceManual)
			return e
		},
		ErrCodeDuplicateComponent: func() error {
			_, e := newA("N", issued, domain.NewID(), lines("irf", 1, "irf", 2), AssessmentSourceManual)
			return e
		},
	}
	for want, f := range cases {
		assert.Equal(t, want, code(t, f()), want)
	}
	_, err = newA("N", issued, domain.NewID(), lines("irf", -5, "ipf", 10), AssessmentSourceManual)
	assert.Equal(t, ErrCodeInvalidAmount, code(t, err), "a negative amount is refused")
}

func TestNoticeComponents_AreTheRuleSetCategoriesThenPenalties(t *testing.T) {
	rs := &RuleSet{Categories: []RuleCategory{{Code: "ipf"}, {Code: "irf"}, {Code: "tvha"}, {Code: "irf"}}}
	assert.Equal(t, []string{"ipf", "irf", "tvha", "penalties"}, NoticeComponents(rs))
	other := &RuleSet{Categories: []RuleCategory{{Code: "property_rate"}, {Code: "penalties"}}}
	assert.Equal(t, []string{"property_rate", "penalties"}, NoticeComponents(other), "another country's taxes, penalties once")
	assert.Equal(t, []string{"penalties"}, NoticeComponents(nil))
}

func TestScheduleObligations(t *testing.T) {
	four := InstalmentSplit{TaxpayerCategory: "individual", Percentages: []int{25, 25, 25, 25},
		Dates: []string{"2027-03-15", "2027-06-15", "2027-09-15", "2027-12-15"}}
	lines, err := ScheduleObligations(1_000_003, four)
	require.NoError(t, err)
	require.Len(t, lines, 4)
	var sum int64
	for i, l := range lines {
		sum += l.Amount
		assert.Equal(t, i+1, l.Number)
		assert.Equal(t, i+1, l.Quarter)
	}
	assert.Equal(t, int64(1_000_003), sum, "the lines add up to the notice exactly")
	assert.Equal(t, int64(250_000), lines[0].Amount)
	assert.Equal(t, int64(250_003), lines[3].Amount, "the last instalment takes the remainder")
	assert.Equal(t, time.Date(2027, 9, 15, 0, 0, 0, 0, time.UTC), lines[2].DueDate)

	two := InstalmentSplit{TaxpayerCategory: "legal_entity", Percentages: []int{50, 50}, Dates: []string{"2027-03-15", "2027-06-15"}}
	lines, err = ScheduleObligations(301, two)
	require.NoError(t, err)
	assert.Equal(t, []int64{150, 151}, []int64{lines[0].Amount, lines[1].Amount})
	assert.Equal(t, []int{1, 2}, []int{lines[0].Quarter, lines[1].Quarter})

	_, err = ScheduleObligations(0, two)
	assert.Equal(t, ErrCodeInvalidAmount, code(t, err))
	_, err = ScheduleObligations(100, InstalmentSplit{Percentages: []int{100}})
	assert.Equal(t, ErrCodeInvalidCalendar, code(t, err))
	_, err = ScheduleObligations(100, InstalmentSplit{Percentages: []int{100}, Dates: []string{"15/03/2027"}})
	assert.Equal(t, ErrCodeInvalidCalendar, code(t, err))
}
