package services

import (
	"context"
	"strings"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// RentWithholdingPolicy says, from the agency's country pack, whether a renter of a type may withhold on a
// lease of a type on a day (property tax redesign §6.2). A country without the rule allows nobody.
type RentWithholdingPolicy interface {
	RentWithholdingAllowed(ctx context.Context, tenantID domain.ID, renterType, leaseType string, on time.Time) (bool, error)
	// RentWithholdingRule describes the rule in force on a day, for the lease form; nil when there is none.
	RentWithholdingRule(ctx context.Context, tenantID domain.ID, on time.Time) (*RentWithholdingRuleView, error)
}

// RentWithholdingRuleView is the country's renter withholding rule as the lease form shows it.
type RentWithholdingRuleView struct {
	FiscalYear int `json:"fiscal_year"`
	// RenterTypes may withhold; LeaseTypes, when not empty, limits the lease types.
	RenterTypes []string `json:"renter_types"`
	LeaseTypes  []string `json:"lease_types"`
	// RequiresRenterTaxNumber: the renter's tax number must be recorded before it withholds.
	RequiresRenterTaxNumber bool `json:"requires_renter_tax_number"`
	// Rates lists the rate for each rate category of the owner.
	Rates  []RentWithholdingRateView  `json:"rates"`
	Labels map[string]string          `json:"labels"`
	Proofs []RentWithholdingProofView `json:"proofs"`
}

// RentWithholdingRateView is one rate of the rule.
type RentWithholdingRateView struct {
	RateCategory string `json:"rate_category"`
	RateBps      int    `json:"rate_bps"`
}

// RentWithholdingProofView is one document the renter gives.
type RentWithholdingProofView struct {
	Code   string            `json:"code"`
	Labels map[string]string `json:"labels"`
}

// GetRentWithholdingRule returns the rule in force on a day (nil when the country has none).
func (s *LeaseService) GetRentWithholdingRule(ctx context.Context, tenantID domain.ID, on time.Time) (*RentWithholdingRuleView, error) {
	if s.rentWithholdingPolicy == nil {
		return nil, nil
	}
	return s.rentWithholdingPolicy.RentWithholdingRule(ctx, tenantID, on)
}

// WithRentWithholdingPolicy wires the country rule. Unset, no lease may withhold.
func (s *LeaseService) WithRentWithholdingPolicy(p RentWithholdingPolicy) *LeaseService {
	s.rentWithholdingPolicy = p
	return s
}

// applyRentWithholding sets or clears the lease's withholding and checks it against the country rule:
// the lease needs a renter whose type, with the lease type, the rule allows. Clearing never needs the rule.
func (s *LeaseService) applyRentWithholding(ctx context.Context, lease *rentalDomain.Lease, in rentalDomain.RentWithholdingInput, tenantID domain.ID) error {
	if err := lease.SetRentWithholding(in); err != nil {
		return err
	}
	return s.checkRentWithholding(ctx, lease, tenantID)
}

// checkRentWithholding refuses a withholding the country rule does not allow (for example after the renter
// or the lease type changed).
func (s *LeaseService) checkRentWithholding(ctx context.Context, lease *rentalDomain.Lease, tenantID domain.ID) error {
	if lease.RentWithholding == nil {
		return nil
	}
	notAllowed := func(msg string) error {
		return domain.NewDomainError(rentalDomain.ErrCodeRentWithholdingNotAllowed, msg)
	}
	if s.rentWithholdingPolicy == nil {
		return notAllowed("renter withholding is not available")
	}
	if lease.RenterID == nil || lease.RenterID.IsZero() {
		return notAllowed("withholding needs the lease's renter")
	}
	renter, err := s.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	if err != nil || renter == nil {
		return notAllowed("the lease's renter was not found")
	}
	ok, err := s.rentWithholdingPolicy.RentWithholdingAllowed(ctx, tenantID, string(renter.RenterType), lease.LeaseType, lease.RentWithholding.From)
	if err != nil {
		return err
	}
	if !ok {
		return notAllowed("this renter cannot withhold on this lease")
	}
	rule, err := s.rentWithholdingPolicy.RentWithholdingRule(ctx, tenantID, lease.RentWithholding.From)
	if err != nil {
		return err
	}
	if rule != nil && rule.RequiresRenterTaxNumber && (renter.TaxNumber == nil || strings.TrimSpace(*renter.TaxNumber) == "") {
		return domain.NewDomainError(rentalDomain.ErrCodeRentWithholdingNeedsTaxNumber, "record the renter's tax number before it withholds")
	}
	return nil
}

// commercialSpaceTypes are the unit and property types whose leases are commercial.
var commercialSpaceTypes = map[string]bool{"commercial": true, "office": true, "retail": true, "warehouse": true}

// leaseTypeForSpace derives a lease type from the unit's type, or the property's when the unit stands for
// the whole property: commercial, office, retail and warehouse space gives a commercial lease, anything
// else a residential one. Used when a lease is created without a lease type (the imports).
func leaseTypeForSpace(unitType, propertyType string) string {
	if commercialSpaceTypes[unitType] {
		return "commercial"
	}
	if (unitType == "" || unitType == "whole_property") && commercialSpaceTypes[propertyType] {
		return "commercial"
	}
	return "residential"
}

// RentWithholdingInput, ErrCodeRentWithholdingNotAllowed and ErrCodeRentWithholdingInvalidDate re-export the
// lease's withholding input and error codes for callers outside the rental module (the lease imports).
type RentWithholdingInput = rentalDomain.RentWithholdingInput

const (
	ErrCodeRentWithholdingNotAllowed     = rentalDomain.ErrCodeRentWithholdingNotAllowed
	ErrCodeRentWithholdingInvalidDate    = rentalDomain.ErrCodeRentWithholdingInvalidDate
	ErrCodeRentWithholdingNeedsTaxNumber = rentalDomain.ErrCodeRentWithholdingNeedsTaxNumber
)
