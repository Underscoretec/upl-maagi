package modules

import (
	"context"
	"sort"
	"time"

	"maagi/cmd/api/bootstrap"
	financialRepos "maagi/internal/modules/financial/infrastructure/repositories"
	ownerAggregator "maagi/internal/modules/owner/application/services/aggregator"
	taxInterfaces "maagi/internal/modules/tax/application/interfaces"
	taxDomain "maagi/internal/modules/tax/domain"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// property_tax_statement_wiring.go — the owner statement's "Property tax" section (property tax redesign P0.4d, R5).
// The owner module owns the port (aggregator.PropertyTaxReader) and imports neither the ledger nor the tax module;
// this adapter answers it from both:
//
//   - the reserve (opening, set aside, paid, released, closing) from the legs of the tax_reserve bucket (financial);
//   - one line per payment out of the reserve, found by the leg's source, the tax payment allocation (tax);
//   - one line per payment by the owner (source owner_direct), marked "paid by you" (tax).
//
// It only reports. The balance to remit never reads it.

// propertyTaxReserveReader is the financial side of the adapter.
type propertyTaxReserveReader interface {
	Summary(ctx context.Context, tenantID, ownerID sharedDomain.ID, start, end time.Time) (financialRepos.OwnerTaxReserveSummary, error)
	Payments(ctx context.Context, tenantID, ownerID sharedDomain.ID, start, end time.Time) ([]financialRepos.OwnerTaxReservePayment, error)
}

// propertyTaxStatementReader implements aggregator.PropertyTaxReader.
type propertyTaxStatementReader struct {
	reserve propertyTaxReserveReader
	tax     taxInterfaces.OwnerTaxStatementReader
	country func(ctx context.Context, tenantID sharedDomain.ID) string
}

var _ ownerAggregator.PropertyTaxReader = propertyTaxStatementReader{}

const statementDateLayout = "02/01/2006"

// PropertyTaxForPeriod builds the section for [period.Start, period.End].
func (r propertyTaxStatementReader) PropertyTaxForPeriod(ctx context.Context, tenantID, ownerID sharedDomain.ID, period ownerAggregator.Period) (*ownerAggregator.PropertyTaxSection, error) {
	start, end := period.Start.UTC(), period.End.UTC()
	summary, err := r.reserve.Summary(ctx, tenantID, ownerID, start, end)
	if err != nil {
		return nil, err
	}
	section := &ownerAggregator.PropertyTaxSection{
		Currency: summary.Currency,
		Reserve: ownerAggregator.PropertyTaxReserve{
			Opening: summary.Opening, SetAside: summary.SetAside, Paid: summary.Paid, Released: summary.Released, Closing: summary.Closing,
		},
	}

	type dated struct {
		at   time.Time
		line ownerAggregator.PropertyTaxPayment
	}
	var lines []dated

	legs, err := r.reserve.Payments(ctx, tenantID, ownerID, start, end)
	if err != nil {
		return nil, err
	}
	if len(legs) > 0 {
		ids := make([]sharedDomain.ID, 0, len(legs))
		for _, l := range legs {
			ids = append(ids, l.AllocationID)
		}
		allocations, err := r.tax.AllocationLines(ctx, tenantID, ownerID, ids)
		if err != nil {
			return nil, err
		}
		byID := make(map[sharedDomain.ID]taxInterfaces.OwnerTaxStatementLine, len(allocations))
		for _, a := range allocations {
			byID[a.ID] = a
		}
		for _, leg := range legs {
			a := byID[leg.AllocationID] // a leg whose allocation is not found still shows, without its details
			status := a.ReceiptStatus
			if status == "" {
				status = ownerAggregator.PropertyTaxReceiptMissing
			}
			lines = append(lines, dated{at: leg.OccurredAt, line: ownerAggregator.PropertyTaxPayment{
				Date: leg.OccurredAt.UTC().Format(statementDateLayout), PaidBy: ownerAggregator.PropertyTaxPaidByAgency,
				FiscalYear: a.FiscalYear, InstalmentNumber: a.InstalmentNumber, InstalmentCount: a.InstalmentCount,
				PropertyLabel: a.PropertyLabel,
				// What left the reserve (the leg), not the allocation's total: an advance part is not the owner's reserve.
				Amount: leg.Amount, ReceiptStatus: status, ReceiptNumber: a.ReceiptNumber,
			}})
			if section.Currency == "" {
				section.Currency = leg.Currency
			}
		}
	}

	direct, err := r.tax.OwnerDirectLines(ctx, tenantID, ownerID, start, end)
	if err != nil {
		return nil, err
	}
	for _, d := range direct {
		status := d.ReceiptStatus
		if status == "" {
			status = ownerAggregator.PropertyTaxReceiptMissing
		}
		lines = append(lines, dated{at: d.Date, line: ownerAggregator.PropertyTaxPayment{
			Date: d.Date.UTC().Format(statementDateLayout), PaidBy: ownerAggregator.PropertyTaxPaidByOwner,
			FiscalYear: d.FiscalYear, InstalmentNumber: d.InstalmentNumber, InstalmentCount: d.InstalmentCount,
			PropertyLabel: d.PropertyLabel, Amount: d.Amount, ReceiptStatus: status, ReceiptNumber: d.ReceiptNumber,
		}})
		if section.Currency == "" {
			section.Currency = d.Currency
		}
	}

	sort.SliceStable(lines, func(i, j int) bool { return lines[i].at.Before(lines[j].at) })
	for _, l := range lines {
		section.Payments = append(section.Payments, l.line)
	}

	// The tax authority's short name comes from the country pack (the agency's country), never from code.
	if r.country != nil {
		if auth, ok := taxDomain.GetCountryTaxAuthority(r.country(ctx, tenantID)); ok {
			section.Authority = auth.ShortName
		}
	}
	return section, nil
}

// newPropertyTaxStatementReader builds the adapter over the ledger and the tax module's readers.
func newPropertyTaxStatementReader(app *bootstrap.Application) ownerAggregator.PropertyTaxReader {
	return propertyTaxStatementReader{
		reserve: financialRepos.NewOwnerTaxReserveStatementReader(app.PilotPgxPool),
		tax:     taxRepositories.NewSqlcOwnerTaxStatementReader(app.PilotPgxPool),
		country: tenantCountryResolver(app),
	}
}

// wirePropertyTaxSection gives an owner statement aggregator its Property tax section.
func wirePropertyTaxSection(app *bootstrap.Application, agg ownerAggregator.OwnerStatementAggregator) {
	if setter, ok := agg.(ownerAggregator.PropertyTaxReaderSetter); ok {
		setter.WithPropertyTaxReader(newPropertyTaxStatementReader(app))
	}
}
