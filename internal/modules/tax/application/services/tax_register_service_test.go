package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

type fakeRegisterRows struct {
	rows   []interfaces.RegisterRow
	filter interfaces.RegisterFilter
}

func (f *fakeRegisterRows) ListRegisterRows(_ context.Context, _ sharedDomain.ID, filter interfaces.RegisterFilter) ([]interfaces.RegisterRow, error) {
	f.filter = filter
	return f.rows, nil
}

type fakeRegisterYears struct{ fy *domain.FiscalYear }

func (f fakeRegisterYears) GetFiscalYear(context.Context, sharedDomain.ID, string, int) (*domain.FiscalYear, error) {
	return f.fy, nil
}

type fakePlanned map[sharedDomain.ID]int64

func (f fakePlanned) PlannedFromReserve(context.Context, sharedDomain.ID, *sharedDomain.ID, []sharedDomain.ID) (map[sharedDomain.ID]int64, error) {
	return f, nil
}

func TestRegister_FiguresFlagsReasonsAndTotalsPerPost(t *testing.T) {
	ownerA, ownerB := sharedDomain.NewID(), sharedDomain.NewID()
	statementAt := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	rows := []interfaces.RegisterRow{
		{ // Owner A, two lots at post 908: one overdue, the reserve short, the owner's payment without receipt.
			DossierID: sharedDomain.NewID(), OwnerID: ownerA, OwnerName: "Owner A", AccountingPost: "908", Currency: "XOF",
			Assessed: 400000, NoticeCount: 1, PreviousAssessed: 380000, PreviousHasNotice: true,
			ObligationsTotal: 400000, PaidTotal: 100000, PaidFromReserve: 60000, PaidByOwner: 40000, CreditsApplied: 20000, CreditsWithholding: 20000,
			OverdueAmount: 200000, OwnerReceiptsMissing: 1, ReceiptsMissing: 1, HasProposedPlan: true, LastStatementAt: &statementAt,
		},
		{
			DossierID: sharedDomain.NewID(), OwnerID: ownerA, OwnerName: "Owner A", AccountingPost: " 908 ", Currency: "XOF",
			Assessed: 100000, NoticeCount: 1, NoticesImported: 1, ObligationsTotal: 100000, PaidTotal: 100000, HasActivePlan: true, LastStatementAt: &statementAt,
		},
		{ // Owner B at another post: no notice yet, no statement, no account number.
			DossierID: sharedDomain.NewID(), OwnerID: ownerB, OwnerName: "Owner B", AccountingPost: "912", Currency: "XOF",
			AccountNumberMissing: true, CarriedForward: 30000,
		},
	}
	svc := NewTaxRegisterService(&fakeRegisterRows{rows: rows}, fakeRegisterYears{fy: &domain.FiscalYear{ID: sharedDomain.NewID()}},
		fakeReserves{ownerA: 150000, ownerB: 10000}, fakePlanned{ownerA: 30000})
	res, err := svc.Register(context.Background(), sharedDomain.NewID(), "ci", RegisterQuery{FiscalYear: 2026})
	require.NoError(t, err)
	require.Len(t, res.Rows, 3)

	a1 := res.Rows[0]
	assert.Equal(t, int64(280000), a1.Remaining, "obligations less paid less applied credits")
	require.NotNil(t, a1.PreviousAssessed)
	assert.Equal(t, int64(20000), *a1.Gap)
	assert.Equal(t, int64(120000), a1.ReserveAvailable, "the reserve less what payments not yet sent hold")
	assert.Equal(t, int64(80000), a1.Shortfall, "overdue beyond the free reserve")
	assert.Equal(t, []string{RegisterFlagOverdue, RegisterFlagShortfall, RegisterFlagReceiptsMissing}, a1.Flags)
	assert.Equal(t, []string{DelayReserveShort, DelayOwnerPaidAwaitReceipt, DelayPlanNotApproved}, a1.Reasons)
	assert.Equal(t, DocHeld, a1.Documents.Statement)

	assert.Equal(t, "908", res.Rows[1].AccountingPost, "posts are compared in upper case, trimmed")
	assert.Empty(t, res.Rows[1].Reasons)
	assert.True(t, res.Rows[1].Documents.NoticeImported, "an imported notice not yet checked")
	assert.False(t, a1.Documents.NoticeImported)

	b := res.Rows[2]
	assert.Nil(t, b.PreviousAssessed)
	assert.Equal(t, DocMissing, b.Documents.Notice)
	assert.Equal(t, DocToRequest, b.Documents.Statement)
	assert.Equal(t, []string{RegisterFlagNoNotice, RegisterFlagStatementToRequest, RegisterFlagTaxpayerAccountMissing}, b.Flags)
	assert.Equal(t, []string{DelayNoNotice}, b.Reasons)

	require.Len(t, res.ByPost, 2)
	post908 := res.ByPost[0]
	assert.Equal(t, "908", post908.AccountingPost)
	assert.Equal(t, 2, post908.Rows)
	assert.Equal(t, int64(500000), post908.Assessed)
	assert.Equal(t, int64(120000), post908.ReserveAvailable, "an owner's reserve counts once per total")
	assert.Equal(t, int64(80000), post908.Shortfall)
	assert.Equal(t, int64(130000), res.Totals.ReserveAvailable)
	assert.Equal(t, 3, res.Totals.Rows)
	assert.Equal(t, int64(30000), res.Totals.Arrears)
}

func TestRegister_FiltersAndAClosedYear(t *testing.T) {
	ownerA := sharedDomain.NewID()
	rows := []interfaces.RegisterRow{
		{DossierID: sharedDomain.NewID(), OwnerID: ownerA, AccountingPost: "908", NoticeCount: 1, ReceiptsMissing: 2},
		{DossierID: sharedDomain.NewID(), OwnerID: ownerA, AccountingPost: "912", NoticeCount: 1, LastStatementAt: ptrTime(time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC))},
	}
	repo := &fakeRegisterRows{rows: rows}
	svc := NewTaxRegisterService(repo, fakeRegisterYears{fy: &domain.FiscalYear{ID: sharedDomain.NewID()}}, nil, nil)

	res, err := svc.Register(context.Background(), sharedDomain.NewID(), "CI", RegisterQuery{FiscalYear: 2026, AccountingPost: "908", Search: "lot"})
	require.NoError(t, err)
	require.Len(t, res.Rows, 1)
	assert.Equal(t, "lot", repo.filter.Search)

	res, err = svc.Register(context.Background(), sharedDomain.NewID(), "CI", RegisterQuery{FiscalYear: 2026, Flag: RegisterFilterMissingDocuments})
	require.NoError(t, err)
	assert.Len(t, res.Rows, 1, "a missing receipt is a missing document; a statement of the year is held")

	empty, err := NewTaxRegisterService(repo, fakeRegisterYears{}, nil, nil).Register(context.Background(), sharedDomain.NewID(), "CI", RegisterQuery{FiscalYear: 2030})
	require.NoError(t, err)
	assert.Empty(t, empty.Rows)
	assert.NotNil(t, empty.ByPost)

	_, err = svc.Register(context.Background(), sharedDomain.NewID(), "", RegisterQuery{})
	assert.Error(t, err)
}

func ptrTime(t time.Time) *time.Time { return &t }
