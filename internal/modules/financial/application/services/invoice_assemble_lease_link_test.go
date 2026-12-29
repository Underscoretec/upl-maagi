package services

import (
	"testing"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// A manually created invoice can be linked to a lease, with its period and line
// kinds, so its notice and ledger posting treat it like a generated one.
func TestAssembleInvoice_LeaseLinkPeriodAndKinds(t *testing.T) {
	service, _, _, _, _, _ := setupInvoiceService()
	leaseID := sharedDomain.NewID()
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)

	inv, err := service.assembleInvoice(CreateInvoiceRequest{
		ClientID: sharedDomain.NewID(), ClientName: "Renter", Title: "December rent",
		LeaseID: &leaseID, PeriodStart: &start, PeriodEnd: &end,
		Items: []CreateInvoiceItemRequest{
			{Description: "Rent", Quantity: 1, UnitPrice: sharedDomain.Money{Amount: 190000, Currency: "XOF"}, Kind: domain.LineKindRent},
			{Description: "Charges", Quantity: 1, UnitPrice: sharedDomain.Money{Amount: 10000, Currency: "XOF"}},
		},
	}, sharedDomain.NewID(), sharedDomain.NewID())
	if err != nil {
		t.Fatal(err)
	}
	if inv.LeaseID == nil || *inv.LeaseID != leaseID || inv.ContractID == nil || *inv.ContractID != leaseID {
		t.Errorf("lease link not set: lease=%v contract=%v", inv.LeaseID, inv.ContractID)
	}
	if inv.PeriodStart == nil || !inv.PeriodStart.Equal(start) || inv.PeriodEnd == nil || !inv.PeriodEnd.Equal(end) {
		t.Errorf("period not set: %v - %v", inv.PeriodStart, inv.PeriodEnd)
	}
	if inv.Items[0].Kind != domain.LineKindRent || inv.Items[1].Kind != "" {
		t.Errorf("kinds = %q, %q", inv.Items[0].Kind, inv.Items[1].Kind)
	}
	if _, _, ok := service.leaseAvisData(inv); !ok {
		t.Error("a lease-linked invoice must render through the lease avis assembler, not the generic template")
	}
}
