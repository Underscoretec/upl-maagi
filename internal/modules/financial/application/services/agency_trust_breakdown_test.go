package services

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// The KCRA dev import after the Jan–Aug re-import: the trust cash is fully
// explained by what it is held for, so nothing is unexplained.
func TestNewAgencyTrustBreakdown_ExplainsTrustCash(t *testing.T) {
	m := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, "XOF") }
	bal := domain.AgencyBalances{
		Cash:             m(208_552_789),
		Commission:       m(53_881_268),
		DepositLiability: m(6_350_000),
		Other:            m(0),
		RenterCredit:     m(12_553_000),
	}
	totals := domain.AgencyTrustTotals{
		Collected:            619_764_750,
		PaidToOwners:         411_211_961,
		OwnersInCredit:       174_191_612,
		OwnersOwing:          -32_812_965,
		OwnerOpeningBalances: 5_610_126,
	}

	b := newAgencyTrustBreakdown(bal, totals, "XOF")

	assert.Equal(t, int64(0), b.Unexplained.Amount)
	assert.Equal(t, bal.Cash.Amount, b.Collected.Amount-b.PaidToOwners.Amount-b.OtherPaidOut.Amount)
	assert.Equal(t, int64(53_881_268), b.AgencyEarnings.Amount)
	assert.Equal(t, "XOF", b.OwnersOwing.Currency)
}

// A ledger that does not balance shows the difference instead of hiding it.
func TestNewAgencyTrustBreakdown_ReportsDifference(t *testing.T) {
	m := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, "XOF") }
	bal := domain.AgencyBalances{Cash: m(1_000), Commission: m(100), DepositLiability: m(0), Other: m(0), RenterCredit: m(0)}
	b := newAgencyTrustBreakdown(bal, domain.AgencyTrustTotals{OwnersInCredit: 800}, "XOF")
	assert.Equal(t, int64(100), b.Unexplained.Amount)
}

// Cash lent to owners from trust and cash paid on lines under review left the
// till but are still trust money: the breakdown names them, and still balances.
func TestNewAgencyTrustBreakdown_LentAndUnderReview(t *testing.T) {
	m := func(v int64) sharedDomain.Money { return sharedDomain.NewMoneyFromMinorUnits(v, "XOF") }
	// 1 000 000 collected for owners; 160 000 lent from trust; 25 000 paid on a
	// line under review. Cash left: 815 000.
	bal := domain.AgencyBalances{
		Cash: m(815_000), Commission: m(0), DepositLiability: m(0), Other: m(0), RenterCredit: m(0),
		OwnerAdvances: m(160_000), UnderReview: m(25_000),
	}
	b := newAgencyTrustBreakdown(bal, domain.AgencyTrustTotals{OwnersInCredit: 1_000_000}, "XOF")
	assert.Equal(t, int64(160_000), b.LentToOwners.Amount)
	assert.Equal(t, int64(25_000), b.UnderReview.Amount)
	assert.Equal(t, int64(0), b.Unexplained.Amount)
	assert.Equal(t, int64(0), bal.TrustImbalance(1_000_000), "the domain identity agrees")
}
