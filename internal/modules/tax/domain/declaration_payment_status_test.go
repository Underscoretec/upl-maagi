package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

func inst(amount, paid int64, due time.Time) *domain.TaxInstallment {
	return &domain.TaxInstallment{
		Amount:     sharedDomain.Money{Amount: amount, Currency: "XOF"},
		PaidAmount: sharedDomain.Money{Amount: paid, Currency: "XOF"},
		DueDate:    due,
	}
}

func TestInstallmentPaymentStatus(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	cases := []struct {
		name         string
		amount, paid int64
		due          time.Time
		want         string
	}{
		{"fully paid, past due", 1000, 1000, now.Add(-10 * day), "paid"},
		{"overpaid, future", 1000, 1500, now.Add(90 * day), "paid"},
		{"zero amount counts as paid", 0, 0, now.Add(90 * day), "paid"},
		{"unpaid, past due", 1000, 0, now.Add(-time.Minute), "overdue"},
		{"part paid, past due", 1000, 400, now.Add(-day), "overdue"},
		{"part paid, not yet due", 1000, 400, now.Add(60 * day), "partial"},
		{"unpaid, due in 10 days", 1000, 0, now.Add(10 * day), "due"},
		{"unpaid, due in exactly 30 days", 1000, 0, now.Add(30 * day), "due"},
		{"unpaid, due today later", 1000, 0, now.Add(time.Hour), "due"},
		{"unpaid, due in 31 days", 1000, 0, now.Add(31 * day), "future"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, domain.InstallmentPaymentStatus(tc.amount, tc.paid, tc.due, now))
		})
	}
}

func TestDeclarationPaymentStatus(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	day := 24 * time.Hour
	paid := inst(1000, 1000, now.Add(-60*day))
	overdue := inst(1000, 0, now.Add(-5*day))
	due := inst(1000, 0, now.Add(10*day))
	partial := inst(1000, 300, now.Add(60*day))
	future := inst(1000, 0, now.Add(120*day))

	cases := []struct {
		name string
		in   []*domain.TaxInstallment
		want string
	}{
		{"no installments", nil, "due"},
		{"any overdue wins", []*domain.TaxInstallment{paid, overdue, due, future}, "overdue"},
		{"due with a paid one", []*domain.TaxInstallment{paid, due, future, future}, "partial"},
		{"due with none paid", []*domain.TaxInstallment{due, future, future, future}, "due"},
		{"all paid", []*domain.TaxInstallment{paid, paid, paid, paid}, "paid"},
		{"paid then future", []*domain.TaxInstallment{paid, future, future, future}, "paid"},
		{"paid then partial", []*domain.TaxInstallment{paid, partial, future, future}, "paid"},
		{"only partial and future", []*domain.TaxInstallment{partial, future}, "due"},
		{"only future", []*domain.TaxInstallment{future, future}, "due"},
		{"nil entries ignored", []*domain.TaxInstallment{nil, paid}, "paid"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, domain.DeclarationPaymentStatus(tc.in, now))
		})
	}
}

func TestIsDeclarationPaymentStatus(t *testing.T) {
	for _, s := range []string{"paid", "partial", "due", "overdue"} {
		assert.True(t, domain.IsDeclarationPaymentStatus(s), s)
	}
	for _, s := range []string{"", "future", "PAID", "draft"} {
		assert.False(t, domain.IsDeclarationPaymentStatus(s), s)
	}
}
