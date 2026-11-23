package modules

import (
	"context"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
)

// renterAccountEnsurerAdapter bridges the rental InvoiceAccountEnsurer port to
// the financial RenterAccountService (IF-11 P3 — convert a lease to invoice
// billing without a first invoice). Bootstrap-wired so neither module imports
// the other.
type renterAccountEnsurerAdapter struct {
	svc *financialServices.RenterAccountService
}

func (a renterAccountEnsurerAdapter) EnsureRenterAccountForLease(ctx context.Context, p rentalServices.RenterAccountEnsureParams) error {
	return a.svc.EnsureRenterAccount(ctx, financialServices.CreateRenterAccountRequest{
		RenterID:        p.RenterID,
		LeaseID:         p.LeaseID,
		PropertyID:      p.PropertyID,
		OwnerID:         p.OwnerID,
		UnitID:          p.UnitID,
		EngagementID:    p.EngagementID,
		SecurityDeposit: p.SecurityDeposit,
		Currency:        p.Currency,
		RenterName:      p.RenterName,
		RenterEmail:     p.RenterEmail,
		RenterPhone:     p.RenterPhone,
	}, p.TenantID, p.By)
}

// openingBalanceSeederAdapter bridges the rental OpeningBalanceSeeder port to
// the financial OpeningBalanceGenerator (IF-11 P4 — seed a carried-forward
// invoice for an inherited renter's arrears). Bootstrap-wired so neither module
// imports the other.
type openingBalanceSeederAdapter struct {
	gen *financialServices.OpeningBalanceGenerator
}

func (a openingBalanceSeederAdapter) SeedOpeningBalance(ctx context.Context, p rentalServices.OpeningBalanceParams) error {
	propertyID := p.PropertyID
	_, err := a.gen.Seed(ctx, financialServices.SeedOpeningBalanceInput{
		TenantID:    p.TenantID,
		By:          p.By,
		LeaseID:     p.LeaseID,
		ClientID:    p.RenterID,
		ClientName:  p.RenterName,
		ClientEmail: p.RenterEmail,
		PropertyID:  &propertyID,
		LeaseType:   p.LeaseType,
		Amount:      p.Amount,
		AsOf:        p.AsOf,
	})
	return err
}
