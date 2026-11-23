package modules

import (
	"context"
	"fmt"

	"maagi/cmd/api/bootstrap"
	financialServices "maagi/internal/modules/financial/application/services"
	rentalDomain "maagi/internal/modules/rental/domain"
	rentalDocumentGen "maagi/internal/modules/rental/infrastructure/adapters/documentgen"
	sharedDomain "maagi/internal/shared/domain"
)

// proformaComposerAdapter implements documentgen.ProformaComposer over the financial first-invoice
// previewer, so the proforma is composed by exactly the engine that composes the first invoice. The
// previewer is looked up on first use: it is registered by the Financial module's first-invoice wiring,
// which may run after the Documents module registers its assemblers.
type proformaComposerAdapter struct {
	registry *bootstrap.ServiceRegistry
	leases   leaseByIDReader
	// previewer, when set, short-circuits the registry lookup (tests).
	previewer financialServices.FirstInvoicePreviewer
}

// leaseByIDReader is the slice of the lease repository the adapter needs (start date + term).
type leaseByIDReader interface {
	GetByIDWithTenant(ctx context.Context, id, tenantID sharedDomain.ID) (*rentalDomain.Lease, error)
}

var _ rentalDocumentGen.ProformaComposer = (*proformaComposerAdapter)(nil)

func (a *proformaComposerAdapter) resolvePreviewer() (financialServices.FirstInvoicePreviewer, error) {
	if a.previewer != nil {
		return a.previewer, nil
	}
	if a.registry != nil {
		if p, ok := bootstrap.GetTyped[financialServices.FirstInvoicePreviewer](a.registry, financialServices.FirstInvoicePreviewerName); ok {
			return p, nil
		}
	}
	return nil, fmt.Errorf("first-invoice previewer not registered")
}

func (a *proformaComposerAdapter) ComposeForLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*rentalDocumentGen.ProformaComposition, error) {
	p, err := a.resolvePreviewer()
	if err != nil {
		return nil, err
	}
	preview, err := p.PreviewFirstInvoice(ctx, tenantID, leaseID, 0, "", "", "")
	if err != nil {
		return nil, err
	}
	out := toProformaComposition(preview)
	if a.leases != nil {
		if lease, lErr := a.leases.GetByIDWithTenant(ctx, leaseID, tenantID); lErr == nil && lease != nil {
			start := lease.StartDate
			out.StartDate = &start
			out.TermMonths = leaseTermMonths(lease.StartDate, lease.EndDate)
			out.MonthlyChargesMinor = lease.CalculateTotalMonthlyCharges().Amount - lease.MonthlyRent.Amount
			// Charges negotiated on the proforma are a per-lease amount (billed × advance months).
			if c := leaseFirstPaymentInputs(lease).FeeAmounts["recurring_fees"]; c > 0 {
				out.MonthlyChargesMinor += c
			}
		}
	}
	return out, nil
}

func (a *proformaComposerAdapter) ComposeForSample(ctx context.Context, tenantID sharedDomain.ID, rentMinor int64, currency, leaseType string) (*rentalDocumentGen.ProformaComposition, error) {
	p, err := a.resolvePreviewer()
	if err != nil {
		return nil, err
	}
	// No lease yet: the track a new lease would start on, so track-gated fees (fixed registration) apply.
	preview, err := p.PreviewFirstInvoice(ctx, tenantID, sharedDomain.ID{}, rentMinor, currency, leaseType, rentalDomain.DefaultCompositionChoice)
	if err != nil {
		return nil, err
	}
	return toProformaComposition(preview), nil
}

func toProformaComposition(p *financialServices.FirstInvoicePreview) *rentalDocumentGen.ProformaComposition {
	if p == nil {
		return &rentalDocumentGen.ProformaComposition{}
	}
	out := &rentalDocumentGen.ProformaComposition{
		Currency:         p.Currency,
		LeaseType:        p.LeaseType,
		MonthlyRentMinor: p.MonthlyRentMinor,
		TotalMinor:       p.TotalMinor,
		Lines:            make([]rentalDocumentGen.ProformaLine, 0, len(p.Lines)),
	}
	for _, l := range p.Lines {
		out.Lines = append(out.Lines, rentalDocumentGen.ProformaLine{
			Code: l.Code, Description: l.Description, Quantity: l.Quantity,
			UnitPriceMinor: l.UnitPriceMinor, TotalMinor: l.TotalMinor,
		})
	}
	return out
}
