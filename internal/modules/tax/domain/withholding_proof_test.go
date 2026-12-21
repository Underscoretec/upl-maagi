package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domain "maagi/internal/modules/tax/domain"
	shared "maagi/internal/shared/domain"
)

func ciYears(t *testing.T) func(int) *domain.RuleSet {
	sets := map[int]*domain.RuleSet{}
	for _, y := range []int{2025, 2026, 2027} {
		sets[y] = ciResolvedRuleSet(t, y)
	}
	return func(y int) *domain.RuleSet { return sets[y] }
}

func d(y int, m time.Month, day int) time.Time { return time.Date(y, m, day, 0, 0, 0, 0, time.UTC) }

func TestWithholdingProofDueDate_FollowsTheOwnersInstalments(t *testing.T) {
	years := ciYears(t)
	cases := []struct {
		name      string
		ownerType string
		periodEnd time.Time
		want      time.Time
	}{
		// A company pays on 15 March and 15 June: January's rent, remitted by 15 February, is due 15 March.
		{"company, January", "company", d(2026, 1, 31), d(2026, 3, 15)},
		{"company, March", "company", d(2026, 3, 31), d(2026, 6, 15)},
		{"company, July waits for next March", "company", d(2026, 7, 31), d(2027, 3, 15)},
		// An individual pays four times a year.
		{"individual, July", "individual", d(2026, 7, 31), d(2026, 9, 15)},
		{"individual, November", "individual", d(2026, 11, 30), d(2026, 12, 15)},
		{"individual, December rolls over", "individual", d(2026, 12, 31), d(2027, 3, 15)},
	}
	for _, c := range cases {
		got, err := domain.WithholdingProofDueDate(years, "", c.ownerType, c.periodEnd)
		require.NoError(t, err, c.name)
		assert.Equal(t, c.want, got, c.name)
	}
	_, err := domain.WithholdingProofDueDate(func(int) *domain.RuleSet { return nil }, "", "company", d(2026, 1, 31))
	assert.Error(t, err, "no rule set, no due date")
}

func TestGroupWithheldRent(t *testing.T) {
	lease, owner := shared.NewID(), shared.NewID()
	row := func(m time.Month, amount int64) domain.WithheldRent {
		return domain.WithheldRent{InvoiceID: shared.NewID(), LeaseID: lease, OwnerID: owner, OwnerType: "company",
			PeriodStart: d(2026, m, 1), PeriodEnd: d(2026, m+1, 1).AddDate(0, 0, -1), Amount: amount, Currency: "XOF"}
	}
	years := ciYears(t)
	groups, failed := domain.GroupWithheldRent(
		[]domain.WithheldRent{row(1, 75_000), row(2, 75_000), row(3, 75_000), row(4, 75_000)},
		func(r domain.WithheldRent) (time.Time, error) {
			return domain.WithholdingProofDueDate(years, r.TaxpayerType, r.OwnerType, r.PeriodEnd)
		})
	assert.Empty(t, failed)
	require.Len(t, groups, 2)
	march := groups[domain.WithholdingProofKey{LeaseID: lease, OwnerID: owner, DueDate: d(2026, 3, 15)}]
	require.NotNil(t, march)
	assert.Equal(t, int64(150_000), march.Amount, "January and February: February is paid to the authority by 15 March")
	june := groups[domain.WithholdingProofKey{LeaseID: lease, OwnerID: owner, DueDate: d(2026, 6, 15)}]
	require.NotNil(t, june)
	assert.Equal(t, int64(150_000), june.Amount)
	assert.Equal(t, 2, june.InvoiceCount)
	assert.Equal(t, d(2026, 3, 1), june.PeriodFrom)
	assert.Equal(t, d(2026, 4, 30), june.PeriodTo)
}

func TestWithholdingProof_StatusAndVerify(t *testing.T) {
	required := ciResolvedRuleSet(t, 2026).RentWithholding.RequiredProofCodes()
	assert.Equal(t, []string{"payment_receipt", "withholding_certificate"}, required)
	p := &domain.WithholdingProof{Status: domain.WithholdingProofExpected}

	p.RefreshStatus(required)
	assert.Equal(t, domain.WithholdingProofExpected, p.Status)
	err := p.Verify(required, shared.NewID(), time.Now())
	assert.Error(t, err, "nothing to verify yet")

	p.Documents = append(p.Documents, domain.WithholdingProofDocument{ProofCode: "payment_receipt"})
	p.RefreshStatus(required)
	assert.Equal(t, domain.WithholdingProofPartial, p.Status)

	p.Documents = append(p.Documents, domain.WithholdingProofDocument{ProofCode: "withholding_certificate"})
	p.RefreshStatus(required)
	assert.Equal(t, domain.WithholdingProofReceived, p.Status)

	require.NoError(t, p.Verify(required, shared.NewID(), time.Now()))
	assert.Equal(t, domain.WithholdingProofVerified, p.Status)
	assert.NotNil(t, p.VerifiedAt)
	p.Documents = nil
	p.RefreshStatus(required)
	assert.Equal(t, domain.WithholdingProofVerified, p.Status, "a verified proof keeps its status")
	assert.Error(t, p.Verify(required, shared.NewID(), time.Now()))

	requested := time.Now()
	q := &domain.WithholdingProof{RequestedAt: &requested}
	q.RefreshStatus(required)
	assert.Equal(t, domain.WithholdingProofRequested, q.Status)
}
