package modules

import (
	"context"
	"fmt"
	"sort"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	rentalServices "maagi/internal/modules/rental/application/services"
	taxDomain "maagi/internal/modules/tax/domain"
	taxRepositories "maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// rentWithholdingPolicyAdapter implements rentalServices.RentWithholdingPolicy from the agency's country
// pack: the rule set of the fiscal year of the day asked, its renter withholding rule (property tax
// redesign §6.2). A country without the rule, or without a rule set that year, allows nobody.
type rentWithholdingPolicyAdapter struct {
	country func(ctx context.Context, tenantID sharedDomain.ID) string
}

var _ rentalServices.RentWithholdingPolicy = rentWithholdingPolicyAdapter{}

func (a rentWithholdingPolicyAdapter) RentWithholdingAllowed(ctx context.Context, tenantID sharedDomain.ID, renterType, leaseType string, on time.Time) (bool, error) {
	rule := rentWithholdingRuleFor(a.country(ctx, tenantID), on.Year())
	return rule.AllowsRenterType(renterType) && rule.AllowsLeaseType(leaseType), nil
}

// rentWithholdingRuleFor returns a country's renter withholding rule for a fiscal year (nil when none).
func rentWithholdingRuleFor(country string, fiscalYear int) *taxDomain.RentWithholdingRule {
	if country == "" {
		return nil
	}
	for _, rs := range taxDomain.GetCountryRuleSets(country) {
		if rs.FiscalYear == fiscalYear {
			return rs.RentWithholding
		}
	}
	return nil
}

func (a rentWithholdingPolicyAdapter) RentWithholdingRule(ctx context.Context, tenantID sharedDomain.ID, on time.Time) (*rentalServices.RentWithholdingRuleView, error) {
	rule := rentWithholdingRuleFor(a.country(ctx, tenantID), on.Year())
	if rule == nil {
		return nil, nil
	}
	view := &rentalServices.RentWithholdingRuleView{
		FiscalYear: on.Year(), RenterTypes: append([]string{}, rule.RenterTypes...), RequiresRenterTaxNumber: rule.RequiresRenterTaxNumber,
		LeaseTypes: append([]string{}, rule.LeaseTypes...), Labels: rule.Labels,
		Rates: []rentalServices.RentWithholdingRateView{}, Proofs: []rentalServices.RentWithholdingProofView{},
	}
	for _, cat := range sortedRateCategories(rule.RateBpsByRateCategory) {
		view.Rates = append(view.Rates, rentalServices.RentWithholdingRateView{RateCategory: cat, RateBps: rule.RateBpsByRateCategory[cat]})
	}
	for _, p := range rule.Proofs {
		view.Proofs = append(view.Proofs, rentalServices.RentWithholdingProofView{Code: p.Code, Labels: p.Labels})
	}
	return view, nil
}

func sortedRateCategories(m map[string]int) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// rentWithholdingLinesAdapter implements financialServices.RentWithholdingSource: for a lease whose renter
// withholds on the period's first day, one deduction at the property owner's rate (the owner's tax
// profile subcategory when the rule maps it, else its category, else the category of the owner's type), labelled in the country's language. The
// owner/agency split is per property owner (the renter account's owner), so the whole rent is withheld at
// that owner's rate.
type rentWithholdingLinesAdapter struct {
	reader  *taxRepositories.SqlcRentWithholdingReader
	country func(ctx context.Context, tenantID sharedDomain.ID) string
}

var _ financialServices.RentWithholdingSource = rentWithholdingLinesAdapter{}

func (a rentWithholdingLinesAdapter) RentWithholdingLines(ctx context.Context, tenantID, leaseID sharedDomain.ID, periodStart time.Time) ([]financialServices.RentWithholdingLine, error) {
	lease, found, err := a.reader.GetLeaseWithholdingOwner(ctx, tenantID, leaseID)
	if err != nil || !found {
		return nil, err
	}
	day := time.Date(periodStart.Year(), periodStart.Month(), periodStart.Day(), 0, 0, 0, 0, time.UTC)
	if lease.From == nil || day.Before(lease.From.UTC()) || (lease.To != nil && day.After(lease.To.UTC())) {
		return nil, nil
	}
	country := a.country(ctx, tenantID)
	var rs *taxDomain.RuleSet
	for _, r := range taxDomain.GetCountryRuleSets(country) {
		if r.FiscalYear == day.Year() {
			r := r
			rs = &r
		}
	}
	bps, ok, err := rs.RentWithholdingRateBps(lease.TaxpayerType, lease.TaxpayerSubcategory, lease.OwnerType)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("the lease withholds but %s has no renter withholding rule for %d", country, day.Year())
	}
	lang, err := a.reader.CountryLanguage(ctx, tenantID, country)
	if err != nil {
		return nil, err
	}
	if lang == "" {
		lang = "fr"
	}
	return []financialServices.RentWithholdingLine{{RateBps: bps, ShareBps: 10000, Description: rs.RentWithholding.Label(lang, bps)}}, nil
}
