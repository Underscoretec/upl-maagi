package services

import (
	"context"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// tax_set_aside_service.go — property tax redesign P0.3 part B (section 4.3): the deduction run. When a renter
// payment is allocated and the owner's share is credited, the financial module asks this service how much the
// owner's active funding plan sets aside; it posts that into the tax reserve and tells the service what it
// posted. Nothing here moves money.
//
// Only the monthly frequency deducts from rent. Quarterly, per_installment and annual versions are inert: the
// payout run has no single hook to deduct at yet (see the design doc, implementation status).

// TaxSetAsideService decides and records set-asides.
type TaxSetAsideService struct {
	repo interfaces.SetAsideRepository
	// arrears adds the past years' arrears to what a spread plan funds (P0.4g); nil funds the year's assessment only.
	arrears setAsideArrears
	now     func() time.Time
}

type setAsideArrears interface {
	SetAsideArrearsForOwner(ctx context.Context, tenantID, ownerID sharedDomain.ID, year int, propertyIDs []sharedDomain.ID) (int64, error)
}

// WithArrears makes the spread methods also fund the past years' arrears: those outside an agreed payment plan, and
// what agreed plans ask for up to the end of the year (P0.4g, decision 1d), within the plan's caps.
func (s *TaxSetAsideService) WithArrears(a setAsideArrears) *TaxSetAsideService {
	s.arrears = a
	return s
}

// NewTaxSetAsideService builds the service.
func NewTaxSetAsideService(repo interfaces.SetAsideRepository) *TaxSetAsideService {
	return &TaxSetAsideService{repo: repo, now: time.Now}
}

// SetAsideRequest describes one allocated rent payment whose owner share was credited.
type SetAsideRequest struct {
	TenantID     sharedDomain.ID
	OwnerID      sharedDomain.ID
	AllocationID sharedDomain.ID
	PropertyID   *sharedDomain.ID
	Currency     string
	// RentCollected is the rent portion of the allocation; OwnerShare what the owner is credited after commission.
	RentCollected int64
	OwnerShare    int64
	// Reserved is the owner's tax reserve before this set-aside.
	Reserved   int64
	OccurredAt time.Time
}

// SetAsideDecision is the outcome for one allocation. Hand it back to Record once the money is posted.
type SetAsideDecision struct {
	// Replayed is true when the allocation was decided before; nothing more is recorded.
	Replayed      bool
	PlanID        sharedDomain.ID
	VersionID     sharedDomain.ID
	VersionNumber int
	Amount        int64
	Currency      string
	Outcome       domain.SetAsideOutcome

	req     SetAsideRequest
	version *domain.FundingPlanVersion
}

// Decide works out what the owner's plan sets aside out of an allocation. It returns nil when no plan applies:
// no active approved version covering the property, a frequency that does not deduct from rent, a currency
// that differs from the plan's, or a spread method with nothing to spread. It writes nothing.
func (s *TaxSetAsideService) Decide(ctx context.Context, req SetAsideRequest) (*SetAsideDecision, error) {
	if req.OwnerShare <= 0 || req.PropertyID == nil || req.AllocationID.IsEmpty() {
		return nil, nil
	}
	day := req.OccurredAt
	if day.IsZero() {
		day = s.now()
	}
	if prior, err := s.repo.GetByAllocation(ctx, req.TenantID, req.AllocationID); err != nil {
		return nil, err
	} else if prior != nil {
		return &SetAsideDecision{Replayed: true, PlanID: prior.PlanID, VersionID: prior.VersionID, Amount: prior.Amount, Currency: prior.Currency}, nil
	}

	versions, err := s.repo.ListRunningVersions(ctx, req.TenantID, req.OwnerID, day)
	if err != nil || len(versions) == 0 {
		return nil, err
	}
	mandates, err := s.repo.PlanMandates(ctx, req.TenantID, req.OwnerID)
	if err != nil {
		return nil, err
	}
	var v *domain.FundingPlanVersion
	var info interfaces.PlanMandateInfo
	for _, cand := range versions {
		m, ok := mandates[cand.PlanID]
		if ok && cand.CoversProperty(req.PropertyID, m.PropertyID) {
			v, info = cand, m
			break
		}
	}
	if v == nil || v.Frequency != domain.PlanFrequencyMonthly || !v.IsRunning(day) {
		return nil, nil
	}
	if info.Currency != req.Currency {
		return nil, nil
	}

	period := domain.PeriodStartOf(day)
	totals, err := s.repo.PeriodTotals(ctx, req.TenantID, v.PlanID, v.ID, period, period.Year())
	if err != nil {
		return nil, err
	}
	prev, err := s.repo.PreviousPeriod(ctx, req.TenantID, v.PlanID, period)
	if err != nil {
		return nil, err
	}
	basis, err := s.spreadBasis(ctx, req, v, info, period.Year())
	if err != nil {
		return nil, err
	}
	out := domain.SetAside(domain.SetAsideInput{
		Version: v, Day: day, RentCollected: req.RentCollected, OwnerShare: req.OwnerShare, Reserved: req.Reserved,
		Totals: totals, Previous: prev, Basis: basis,
	})
	if out.Reason == domain.SetAsideReasonNoBasis {
		return nil, nil
	}
	return &SetAsideDecision{
		PlanID: v.PlanID, VersionID: v.ID, VersionNumber: v.VersionNumber, Amount: out.Amount, Currency: req.Currency,
		Outcome: out, req: req, version: v,
	}, nil
}

// spreadBasis is the annual amount a spread method distributes: the DGI assessment of the year for the covered
// properties, plus the past years' arrears on them (P0.4g). An estimate is not recorded anywhere yet, so
// spread_estimate also rests on the assessment; without a notice the basis is the arrears alone, and with neither
// the plan stays inert.
func (s *TaxSetAsideService) spreadBasis(ctx context.Context, req SetAsideRequest, v *domain.FundingPlanVersion, info interfaces.PlanMandateInfo, year int) (domain.SpreadBasis, error) {
	if v.AmountMethod != domain.PlanMethodSpreadAssessment && v.AmountMethod != domain.PlanMethodSpreadEstimate {
		return domain.SpreadBasis{}, nil
	}
	properties := v.PropertyIDs
	if v.CoversAllProperties && info.PropertyID != nil {
		properties = []sharedDomain.ID{*info.PropertyID}
	}
	amount, notices, err := s.repo.Assessed(ctx, req.TenantID, req.OwnerID, year, properties)
	if err != nil {
		return domain.SpreadBasis{}, err
	}
	var arrears int64
	if s.arrears != nil {
		if arrears, err = s.arrears.SetAsideArrearsForOwner(ctx, req.TenantID, req.OwnerID, year, properties); err != nil {
			return domain.SpreadBasis{}, err
		}
	}
	if notices == 0 && arrears <= 0 {
		return domain.SpreadBasis{}, nil
	}
	return domain.SpreadBasis{Known: true, Amount: amount + arrears, Source: domain.SpreadBasisAssessment}, nil
}

// Record stores the decision once the money is posted (amount 0 is recorded too: it carries the gap). The
// months a fixed plan missed before this allocation are recorded with it. posted is the ledger transaction
// of the set-aside, nil when nothing was posted. Recording a replayed decision does nothing.
func (s *TaxSetAsideService) Record(ctx context.Context, d *SetAsideDecision, posted *sharedDomain.ID) error {
	if d == nil || d.Replayed || d.version == nil {
		return nil
	}
	v, o := d.version, d.Outcome
	for _, m := range o.Missed {
		if _, err := s.repo.Insert(ctx, &domain.SetAsideRecord{
			TenantID: d.req.TenantID, PlanID: v.PlanID, VersionID: v.ID, OwnerID: d.req.OwnerID, Kind: domain.SetAsideKindMissedPeriod,
			PeriodStart: m.PeriodStart, FiscalYear: m.PeriodStart.Year(),
			TargetIncrement: m.TargetIncrement, CarriedIn: m.CarriedIn, Wanted: m.Shortfall, Shortfall: m.Shortfall,
			ShortfallRule: v.ShortfallRule, Currency: d.Currency, Reason: domain.SetAsideReasonNone,
		}); err != nil {
			return err
		}
	}
	alloc := d.req.AllocationID
	_, err := s.repo.Insert(ctx, &domain.SetAsideRecord{
		TenantID: d.req.TenantID, PlanID: v.PlanID, VersionID: v.ID, OwnerID: d.req.OwnerID, Kind: domain.SetAsideKindSetAside,
		AllocationID: &alloc, PropertyID: d.req.PropertyID, PeriodStart: o.PeriodStart, FiscalYear: o.FiscalYear,
		TargetIncrement: o.TargetIncrement, CarriedIn: o.CarriedIn, Wanted: o.Wanted, Amount: d.Amount, Shortfall: o.Shortfall,
		ShortfallRule: v.ShortfallRule, Currency: d.Currency, LedgerTransactionID: posted, Reason: o.Reason,
	})
	return err
}
