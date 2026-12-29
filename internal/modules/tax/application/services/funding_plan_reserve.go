package services

import (
	"context"
	"strconv"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// funding_plan_reserve.go — property tax redesign P0.3 part B (section 4.4): the plan's tax reserve at year
// close and at termination, and the plan's months with their gaps.
//
// The reserve itself is the owner's ledger bucket; this service only decides how much of the plan's share to
// give back and asks the financial module (through ReserveReleaser) to post it. What the plan holds is read
// from its own set-aside records, so two plans of one owner never release each other's money.

// PlanActionReleaseReserve is the PATCH action that releases the plan's reserve at year close.
const PlanActionReleaseReserve = "release_reserve"

// ReserveRelease is one release of a plan's reserve to the owner's available funds.
type ReserveRelease struct {
	TenantID      sharedDomain.ID
	OwnerID       sharedDomain.ID
	PostedBy      sharedDomain.ID
	PlanID        sharedDomain.ID
	VersionID     sharedDomain.ID
	VersionNumber int
	// Amount is the most to release; the poster releases less when the owner's reserve holds less.
	Amount        int64
	Currency      string
	TransactionID sharedDomain.ID
	OccurredAt    time.Time
}

// ReserveReleaseResult is what was released. Replayed is true when the release was already posted.
type ReserveReleaseResult struct {
	Released int64
	Replayed bool
}

// ReserveReleaser posts a release into the owner's tax reserve (implemented over the financial module).
type ReserveReleaser interface {
	ReleaseTaxReserve(ctx context.Context, r ReserveRelease) (*ReserveReleaseResult, error)
}

// ReserveReleaseResponse is the API shape of a release.
type ReserveReleaseResponse struct {
	Kind     string `json:"kind"`
	Released int64  `json:"released_amount"`
	// HeldBack is what stays in the reserve because it covers obligations still unpaid.
	HeldBack int64  `json:"held_back_amount"`
	Currency string `json:"currency"`
	Replayed bool   `json:"replayed"`
}

// PlanPeriodResponse is one month of one version: what it planned, set aside and left as a gap.
type PlanPeriodResponse struct {
	VersionID   sharedDomain.ID `json:"version_id"`
	PeriodStart string          `json:"period_start"`
	Planned     int64           `json:"planned_amount"`
	SetAside    int64           `json:"set_aside_amount"`
	Shortfall   int64           `json:"shortfall_amount"`
}

// WithReserve wires the set-aside records and the reserve release. Without them GetPlan shows no periods and
// no release runs.
func (s *FundingPlanService) WithReserve(setAsides interfaces.SetAsideRepository, releaser ReserveReleaser) *FundingPlanService {
	s.setAsides, s.releaser = setAsides, releaser
	return s
}

// releaseKey is the ledger transaction id of a release: one per plan and year close, one per version terminated.
func releaseKey(kind domain.ReserveReleaseKind, plan, version sharedDomain.ID, year int) sharedDomain.ID {
	if kind == domain.ReleaseYearClose {
		return sharedDomain.IDFromName("tax_reserve_release:" + string(kind) + ":" + plan.String() + ":" + strconv.Itoa(year))
	}
	return sharedDomain.IDFromName("tax_reserve_release:" + string(kind) + ":" + version.String())
}

// releaseLocked releases the plan's reserve inside the caller's transaction (the plan is locked).
//
// Year close: the plan's reserve less what the owner's tax files still owe for the year. Termination: all of it
// under release_to_owner, and under apply_to_obligations all less what the owner already owes and has not paid
// (that part stays reserved until it is paid from the reserve).
func (s *FundingPlanService) releaseLocked(ctx context.Context, plan *domain.FundingPlan, v *domain.FundingPlanVersion,
	kind domain.ReserveReleaseKind, fiscalYear int, on time.Time, by sharedDomain.ID) (*ReserveReleaseResponse, error) {
	resp := &ReserveReleaseResponse{Kind: string(kind), Currency: plan.Currency}
	if s.setAsides == nil || s.releaser == nil {
		return resp, nil
	}
	held, err := s.setAsides.ReserveHeld(ctx, plan.TenantID, plan.ID)
	if err != nil {
		return nil, err
	}
	var hold int64
	switch {
	case kind == domain.ReleaseYearClose:
		hold, err = s.setAsides.UnpaidObligations(ctx, plan.TenantID, plan.OwnerID, fiscalYear, nil)
	case v.TerminationHandling == domain.PlanTerminationApplyToObligations:
		hold, err = s.setAsides.UnpaidObligations(ctx, plan.TenantID, plan.OwnerID, 0, &on)
	}
	if err != nil {
		return nil, err
	}
	amount := held - hold
	if amount < 0 {
		amount = 0
	}
	resp.HeldBack = held - amount
	if amount == 0 {
		return resp, nil
	}
	key := releaseKey(kind, plan.ID, v.ID, fiscalYear)
	res, err := s.releaser.ReleaseTaxReserve(ctx, ReserveRelease{
		TenantID: plan.TenantID, OwnerID: plan.OwnerID, PostedBy: by, PlanID: plan.ID, VersionID: v.ID, VersionNumber: v.VersionNumber,
		Amount: amount, Currency: plan.Currency, TransactionID: key, OccurredAt: on,
	})
	if err != nil {
		return nil, err
	}
	resp.Released, resp.Replayed = res.Released, res.Replayed
	if res.Released > 0 {
		period := domain.PeriodStartOf(on)
		if kind == domain.ReleaseYearClose {
			period = time.Date(fiscalYear, time.December, 1, 0, 0, 0, 0, time.UTC)
		}
		if _, err := s.setAsides.Insert(ctx, &domain.SetAsideRecord{
			TenantID: plan.TenantID, PlanID: plan.ID, VersionID: v.ID, OwnerID: plan.OwnerID, Kind: domain.SetAsideKindRelease,
			PeriodStart: period, FiscalYear: period.Year(), Amount: res.Released, Currency: plan.Currency,
			LedgerTransactionID: &key, Reason: string(kind),
		}); err != nil {
			return nil, err
		}
	}
	return resp, nil
}

// ReleaseReserve releases the plan's reserve at year close: what is left after the year's obligations are paid
// goes back to the owner's available funds. Safe to repeat for the same plan and year. The version names the
// plan and must have run (active, superseded or terminated).
func (s *FundingPlanService) ReleaseReserve(ctx context.Context, tenantID, userID, versionID sharedDomain.ID, fiscalYear int) (*FundingPlanVersionResponse, error) {
	if fiscalYear < 2000 || fiscalYear > 2200 {
		return nil, domain.NewFiscalError(domain.ErrCodePlanInvalidPeriod, "fiscal_year is required")
	}
	if s.setAsides == nil || s.releaser == nil {
		return nil, domain.NewFiscalError(domain.ErrCodePlanReserveUnavailable, "the tax reserve is not available")
	}
	var out *domain.FundingPlanVersion
	var rel *ReserveReleaseResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		v, err := s.repo.GetVersion(ctx, tenantID, versionID)
		if err != nil {
			return err
		}
		switch v.Status {
		case domain.PlanStatusActive, domain.PlanStatusSuperseded, domain.PlanStatusTerminated:
		default:
			return domain.NewFiscalError(domain.ErrCodePlanNotRunning, "version is "+string(v.Status))
		}
		plan, err := s.repo.GetPlan(ctx, tenantID, v.PlanID)
		if err != nil {
			return err
		}
		if err := s.repo.LockPlan(ctx, tenantID, plan.ID); err != nil {
			return err
		}
		out = v
		rel, err = s.releaseLocked(ctx, plan, v, domain.ReleaseYearClose, fiscalYear, s.now().UTC(), userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	resp := MapFundingPlanVersion(out)
	resp.ReserveRelease = rel
	return resp, nil
}

// terminationRelease releases the reserve of a plan whose last running version has just been terminated.
func (s *FundingPlanService) terminationRelease(ctx context.Context, plan *domain.FundingPlan, v *domain.FundingPlanVersion, by sharedDomain.ID, at time.Time) (*ReserveReleaseResponse, error) {
	if s.setAsides == nil || s.releaser == nil {
		return nil, nil
	}
	active, err := s.repo.GetActiveVersion(ctx, plan.TenantID, plan.ID)
	if err != nil || active != nil {
		return nil, err
	}
	return s.releaseLocked(ctx, plan, v, domain.ReleaseTermination, at.Year(), at, by)
}

// planPeriods lists the plan's months for the dossier.
func (s *FundingPlanService) planPeriods(ctx context.Context, tenantID, planID sharedDomain.ID) ([]*PlanPeriodResponse, *int64, error) {
	if s.setAsides == nil {
		return nil, nil, nil
	}
	periods, err := s.setAsides.ListPeriods(ctx, tenantID, planID)
	if err != nil {
		return nil, nil, err
	}
	held, err := s.setAsides.ReserveHeld(ctx, tenantID, planID)
	if err != nil {
		return nil, nil, err
	}
	out := make([]*PlanPeriodResponse, len(periods))
	for i, p := range periods {
		out[i] = &PlanPeriodResponse{VersionID: p.VersionID, PeriodStart: p.PeriodStart.Format(dateLayout),
			Planned: p.Planned, SetAside: p.SetAside, Shortfall: p.Shortfall}
	}
	return out, &held, nil
}

// PlanReservePayment is money paid from a plan's share of the owner's tax reserve to the tax authority (P0.4b
// records one per allocation once the payment is sent).
type PlanReservePayment struct {
	TenantID  sharedDomain.ID
	PlanID    sharedDomain.ID
	VersionID sharedDomain.ID
	OwnerID   sharedDomain.ID
	// AllocationID is the tax payment allocation paid; LedgerTransactionID the reserve payment's ledger
	// transaction (unique: recording the same payment again changes nothing).
	AllocationID        sharedDomain.ID
	LedgerTransactionID sharedDomain.ID
	PropertyID          *sharedDomain.ID
	Amount              int64
	Currency            string
	PaidOn              time.Time
}

// RecordReservePayment records a payment from the plan's reserve on the plan, so what the plan holds (and a later
// year-close release) excludes money already paid. Returns false when the payment was already recorded.
func (s *FundingPlanService) RecordReservePayment(ctx context.Context, p PlanReservePayment) (bool, error) {
	if s.setAsides == nil {
		return false, domain.NewFiscalError(domain.ErrCodePlanReserveUnavailable, "the tax reserve is not available")
	}
	if p.Amount <= 0 || p.Currency == "" || p.LedgerTransactionID.IsEmpty() || p.AllocationID.IsEmpty() {
		return false, domain.NewFiscalError(domain.ErrCodePlanInvalidPayment, "a reserve payment needs an amount, a currency, an allocation and a ledger transaction")
	}
	period := domain.PeriodStartOf(p.PaidOn)
	allocation, tx := p.AllocationID, p.LedgerTransactionID
	return s.setAsides.Insert(ctx, &domain.SetAsideRecord{
		TenantID: p.TenantID, PlanID: p.PlanID, VersionID: p.VersionID, OwnerID: p.OwnerID, Kind: domain.SetAsideKindPayment,
		AllocationID: &allocation, PropertyID: p.PropertyID, PeriodStart: period, FiscalYear: period.Year(),
		Amount: p.Amount, Currency: p.Currency, LedgerTransactionID: &tx, Reason: domain.SetAsideKindPayment,
	})
}
