package services

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RentWithholdingLine is one renter withholding deduction of a rent invoice (property tax redesign §6.2):
// the rate in basis points, the share of the rent it applies to in basis points (10000 = all of it) and
// the line's label in the agency's language.
type RentWithholdingLine struct {
	RateBps     int
	ShareBps    int
	Description string
}

// RentWithholdingSource says, for a lease and a billing period, which withholding deductions the rent
// invoice carries: none when the renter does not withhold that period. An error means the deduction
// cannot be worked out (for example the owner's rate is unknown); the invoice is then not issued, since
// issuing it without the deduction would bill the renter the gross rent.
type RentWithholdingSource interface {
	RentWithholdingLines(ctx context.Context, tenantID, leaseID sharedDomain.ID, periodStart time.Time) ([]RentWithholdingLine, error)
}

// WithRentWithholding wires the withholding source. Unset, rent invoices carry no withholding.
func (g *RecurringInvoiceGenerator) WithRentWithholding(s RentWithholdingSource) *RecurringInvoiceGenerator {
	g.withholding = s
	return g
}

// withholdingAmount is round-half-up(rent × share × rate), in minor units.
func withholdingAmount(rent int64, shareBps, rateBps int) int64 {
	num := new(big.Int).Mul(big.NewInt(rent), big.NewInt(int64(shareBps)*int64(rateBps)))
	const den = int64(10000 * 10000)
	num.Add(num, big.NewInt(den/2))
	return num.Quo(num, big.NewInt(den)).Int64()
}

// addRentWithholdingLines adds a negative rent_withholding line per withholding line, right after the
// rent, on the rent alone (months × monthly rent).
func addRentWithholdingLines(inv *domain.Invoice, rent sharedDomain.Money, lines []RentWithholdingLine) error {
	for n, l := range lines {
		if l.RateBps <= 0 || l.ShareBps <= 0 {
			continue
		}
		amount := withholdingAmount(rent.Amount, l.ShareBps, l.RateBps)
		if amount <= 0 {
			continue
		}
		if err := inv.AddComposedItem(domain.ComposedLine{
			Code: "rent_withholding", Kind: domain.LineKindRentWithholding, CalcKind: domain.CalcKindPercentOfBase,
			Base: "rent", RateBP: l.RateBps, Description: l.Description, Quantity: 1,
			UnitPrice:    sharedDomain.NewMoneyFromMinorUnits(-amount, rent.Currency),
			DisplayOrder: 110 + n,
		}); err != nil {
			return fmt.Errorf("compose rent withholding: %w", err)
		}
	}
	return nil
}
