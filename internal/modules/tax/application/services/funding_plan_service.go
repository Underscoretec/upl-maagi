package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/application/interfaces"
	"maagi/internal/modules/tax/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// funding_plan_service.go — property tax redesign P0.3 step 1: owner-approved deduction plans
// (docs/proposals/owner/tax/property-tax-management-redesign.md section 4). The agency drafts, proposes and
// withdraws versions; the owner approves or rejects the exact version in the owner portal. Nothing here moves
// money: deductions are step 3.
//
// TODO(P0.3 step 1b): owners without portal access approve through a single-use SMS or WhatsApp link with a
// one-time code sent to the phone number on file (section 4.2, decided). The record would keep the channel,
// phone number, timestamp and plan version. Not built: only portal approval exists.

// Plan action names for PATCH /tax/funding-plans/versions/:id.
const (
	PlanActionPropose   = "propose"
	PlanActionWithdraw  = "withdraw"
	PlanActionTerminate = "terminate"
	PlanActionApprove   = "approve"
	PlanActionReject    = "reject"
)

// EventSaver stores domain events in the outbox inside the ambient transaction.
type EventSaver interface {
	SaveEventCtx(ctx context.Context, event sharedDomain.DomainEvent) error
}

// FundingPlanNotifier tells the owner a version waits for sign-off. Best effort: a failure never undoes the proposal.
type FundingPlanNotifier interface {
	NotifyPlanProposed(ctx context.Context, plan *domain.FundingPlan, version *domain.FundingPlanVersion)
}

// FundingPlanService implements the funding plan use cases.
type FundingPlanService struct {
	repo     interfaces.FundingPlanRepository
	mandates interfaces.TaxMandateReader
	tx       persistence.TxManager
	events   EventSaver
	notifier FundingPlanNotifier
	now      func() time.Time

	// P0.3 part B: the set-aside records (periods, reserve held) and the reserve release at year close and
	// termination. Both optional; see WithReserve.
	setAsides interfaces.SetAsideRepository
	releaser  ReserveReleaser
}

// NewFundingPlanService builds the service. events and notifier may be nil.
func NewFundingPlanService(repo interfaces.FundingPlanRepository, mandates interfaces.TaxMandateReader, tx persistence.TxManager, events EventSaver) *FundingPlanService {
	return &FundingPlanService{repo: repo, mandates: mandates, tx: tx, events: events, now: time.Now}
}

// WithNotifier sets the owner notifier.
func (s *FundingPlanService) WithNotifier(n FundingPlanNotifier) *FundingPlanService {
	s.notifier = n
	return s
}

// --- requests and responses ------------------------------------------------------------------------

// PlanTermsRequest is the editable content of a version. Money is minor units of the plan currency;
// percentages are basis points.
type PlanTermsRequest struct {
	Frequency           domain.PlanFrequency           `json:"frequency"`
	AmountMethod        domain.PlanAmountMethod        `json:"amount_method"`
	FixedAmount         *int64                         `json:"fixed_amount,omitempty"`
	PercentBps          *int                           `json:"percent_bps,omitempty"`
	CoversAllProperties bool                           `json:"covers_all_properties"`
	PropertyIDs         []sharedDomain.ID              `json:"property_ids,omitempty"`
	EffectiveFrom       string                         `json:"effective_from"`
	EffectiveTo         *string                        `json:"effective_to,omitempty"`
	CapPerPeriod        *int64                         `json:"cap_per_period,omitempty"`
	CapPerFiscalYear    *int64                         `json:"cap_per_fiscal_year,omitempty"`
	ReserveCeiling      *int64                         `json:"reserve_ceiling,omitempty"`
	ShortfallRule       domain.PlanShortfallRule       `json:"shortfall_rule"`
	TerminationHandling domain.PlanTerminationHandling `json:"termination_handling,omitempty"`
	Notes               string                         `json:"notes,omitempty"`
}

// CreateFundingPlanVersionRequest drafts a version for the owner's plan on a tax mandate. The plan is created
// with its first version.
type CreateFundingPlanVersionRequest struct {
	MandateID sharedDomain.ID `json:"mandate_id"`
	// Currency of the plan; defaults to the owner account's currency. Only used when the plan is created.
	Currency string `json:"currency,omitempty"`
	PlanTermsRequest
}

func (r PlanTermsRequest) terms() (domain.PlanTerms, error) {
	from, err := time.Parse(dateLayout, r.EffectiveFrom)
	if err != nil {
		return domain.PlanTerms{}, domain.NewFiscalError(domain.ErrCodePlanEffectiveFromNeeded, "effective_from must be YYYY-MM-DD")
	}
	t := domain.PlanTerms{
		Frequency: r.Frequency, AmountMethod: r.AmountMethod, FixedAmount: r.FixedAmount, PercentBps: r.PercentBps,
		CoversAllProperties: r.CoversAllProperties, PropertyIDs: r.PropertyIDs, EffectiveFrom: from,
		CapPerPeriod: r.CapPerPeriod, CapPerFiscalYear: r.CapPerFiscalYear, ReserveCeiling: r.ReserveCeiling,
		ShortfallRule: r.ShortfallRule, TerminationHandling: r.TerminationHandling, Notes: r.Notes,
	}
	if r.EffectiveTo != nil && *r.EffectiveTo != "" {
		to, err := time.Parse(dateLayout, *r.EffectiveTo)
		if err != nil {
			return domain.PlanTerms{}, domain.NewFiscalError(domain.ErrCodePlanInvalidPeriod, "effective_to must be YYYY-MM-DD")
		}
		t.EffectiveTo = &to
	}
	return t, nil
}

// FundingPlanVersionResponse is the API shape of one version.
type FundingPlanVersionResponse struct {
	ID                  sharedDomain.ID                `json:"id"`
	PlanID              sharedDomain.ID                `json:"plan_id"`
	VersionNumber       int                            `json:"version_number"`
	Status              domain.PlanVersionStatus       `json:"status"`
	Frequency           domain.PlanFrequency           `json:"frequency"`
	AmountMethod        domain.PlanAmountMethod        `json:"amount_method"`
	FixedAmount         *int64                         `json:"fixed_amount,omitempty"`
	PercentBps          *int                           `json:"percent_bps,omitempty"`
	CoversAllProperties bool                           `json:"covers_all_properties"`
	PropertyIDs         []sharedDomain.ID              `json:"property_ids"`
	EffectiveFrom       string                         `json:"effective_from"`
	EffectiveTo         *string                        `json:"effective_to,omitempty"`
	CapPerPeriod        *int64                         `json:"cap_per_period,omitempty"`
	CapPerFiscalYear    *int64                         `json:"cap_per_fiscal_year,omitempty"`
	ReserveCeiling      *int64                         `json:"reserve_ceiling,omitempty"`
	ShortfallRule       domain.PlanShortfallRule       `json:"shortfall_rule"`
	TerminationHandling domain.PlanTerminationHandling `json:"termination_handling"`
	Notes               string                         `json:"notes"`
	CreatedBy           sharedDomain.ID                `json:"created_by"`
	CreatedAt           time.Time                      `json:"created_at"`
	ProposedAt          *time.Time                     `json:"proposed_at,omitempty"`
	DecidedBy           *sharedDomain.ID               `json:"decided_by,omitempty"`
	DecidedAt           *time.Time                     `json:"decided_at,omitempty"`
	DecidedIP           string                         `json:"decided_ip,omitempty"`
	DecisionReason      string                         `json:"decision_reason,omitempty"`
	ActivatedAt         *time.Time                     `json:"activated_at,omitempty"`
	SupersededAt        *time.Time                     `json:"superseded_at,omitempty"`
	TerminatedAt        *time.Time                     `json:"terminated_at,omitempty"`
	TerminationReason   string                         `json:"termination_reason,omitempty"`
	// ReserveRelease is set when the action released the plan's tax reserve (year close, termination).
	ReserveRelease *ReserveReleaseResponse `json:"reserve_release,omitempty"`
}

// MapFundingPlanVersion converts a version to its response.
func MapFundingPlanVersion(v *domain.FundingPlanVersion) *FundingPlanVersionResponse {
	ids := v.PropertyIDs
	if ids == nil {
		ids = []sharedDomain.ID{}
	}
	return &FundingPlanVersionResponse{
		ID: v.ID, PlanID: v.PlanID, VersionNumber: v.VersionNumber, Status: v.Status,
		Frequency: v.Frequency, AmountMethod: v.AmountMethod, FixedAmount: v.FixedAmount, PercentBps: v.PercentBps,
		CoversAllProperties: v.CoversAllProperties, PropertyIDs: ids,
		EffectiveFrom: v.EffectiveFrom.Format(dateLayout), EffectiveTo: datePtrString(v.EffectiveTo),
		CapPerPeriod: v.CapPerPeriod, CapPerFiscalYear: v.CapPerFiscalYear, ReserveCeiling: v.ReserveCeiling,
		ShortfallRule: v.ShortfallRule, TerminationHandling: v.TerminationHandling, Notes: v.Notes,
		CreatedBy: v.CreatedBy, CreatedAt: v.CreatedAt, ProposedAt: v.ProposedAt,
		DecidedBy: v.DecidedBy, DecidedAt: v.DecidedAt, DecidedIP: v.DecidedIP, DecisionReason: v.DecisionReason,
		ActivatedAt: v.ActivatedAt, SupersededAt: v.SupersededAt,
		TerminatedAt: v.TerminatedAt, TerminationReason: v.TerminationReason,
	}
}

// FundingPlanResponse is the API shape of a plan with its versions, newest first.
type FundingPlanResponse struct {
	ID        sharedDomain.ID               `json:"id"`
	OwnerID   sharedDomain.ID               `json:"owner_id"`
	MandateID sharedDomain.ID               `json:"mandate_id"`
	Currency  string                        `json:"currency"`
	CreatedAt time.Time                     `json:"created_at"`
	Versions  []*FundingPlanVersionResponse `json:"versions"`
	// ActiveVersionID is the version deductions run under, absent while the plan awaits the owner.
	ActiveVersionID *sharedDomain.ID `json:"active_version_id,omitempty"`
	// AwaitingOwner is true while a version is proposed and waits for sign-off.
	AwaitingOwner bool `json:"awaiting_owner"`
	// Periods are the months deductions ran or were missed, newest first, with the gap each left (a single
	// plan read only).
	Periods []*PlanPeriodResponse `json:"periods,omitempty"`
	// ReserveHeld is what the plan holds in the owner's tax reserve (a single plan read only).
	ReserveHeld *int64 `json:"reserve_held_amount,omitempty"`
}

// FundingPlanListResponse is a page of plans.
type FundingPlanListResponse struct {
	Plans []*FundingPlanResponse
	Total int64
}

func mapPlan(p *domain.FundingPlan, versions []*domain.FundingPlanVersion) *FundingPlanResponse {
	out := &FundingPlanResponse{
		ID: p.ID, OwnerID: p.OwnerID, MandateID: p.MandateID, Currency: p.Currency, CreatedAt: p.CreatedAt,
		Versions: make([]*FundingPlanVersionResponse, 0, len(versions)),
	}
	for _, v := range versions {
		out.Versions = append(out.Versions, MapFundingPlanVersion(v))
		switch v.Status {
		case domain.PlanStatusActive:
			id := v.ID
			out.ActiveVersionID = &id
		case domain.PlanStatusProposed:
			out.AwaitingOwner = true
		}
	}
	return out
}

// --- agency use cases ------------------------------------------------------------------------------

// CreateVersion drafts a version on the owner's plan for a tax mandate, creating the plan on first use. Only one
// version at a time is in negotiation (draft or proposed): the agency withdraws or waits for the owner.
func (s *FundingPlanService) CreateVersion(ctx context.Context, tenantID, userID sharedDomain.ID, req CreateFundingPlanVersionRequest) (*FundingPlanResponse, error) {
	terms, err := req.terms()
	if err != nil {
		return nil, err
	}
	if err := terms.Validate(); err != nil {
		return nil, err
	}
	mandate, err := s.mandates.GetTaxMandate(ctx, tenantID, req.MandateID)
	if err != nil {
		return nil, err
	}
	if mandate == nil {
		return nil, domain.NewFiscalError(domain.ErrCodePlanMandateInvalid, "no tax mandate "+req.MandateID.String())
	}
	var created *domain.FundingPlan
	var versions []*domain.FundingPlanVersion
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		plan, err := s.repo.FindPlan(ctx, tenantID, mandate.OwnerID, mandate.ID)
		if err != nil {
			return err
		}
		if plan == nil {
			currency := req.Currency
			if currency == "" {
				currency = mandate.OwnerCurrency
			}
			plan, err = domain.NewFundingPlan(tenantID, mandate.OwnerID, mandate.ID, currency, userID)
			if err != nil {
				return err
			}
			if err := s.repo.CreatePlan(ctx, plan); err != nil {
				return err
			}
		}
		if err := s.repo.LockPlan(ctx, tenantID, plan.ID); err != nil {
			return err
		}
		existing, err := s.repo.ListVersions(ctx, tenantID, plan.ID)
		if err != nil {
			return err
		}
		for _, v := range existing {
			if v.Status == domain.PlanStatusDraft || v.Status == domain.PlanStatusProposed {
				return domain.NewFiscalError(domain.ErrCodePlanInNegotiation, "version "+v.ID.String())
			}
		}
		n, err := s.repo.NextVersionNumber(ctx, tenantID, plan.ID)
		if err != nil {
			return err
		}
		v, err := domain.NewFundingPlanDraft(plan, n, terms, userID)
		if err != nil {
			return err
		}
		if err := s.repo.CreateVersion(ctx, v); err != nil {
			return err
		}
		created, versions = plan, append([]*domain.FundingPlanVersion{v}, existing...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return mapPlan(created, versions), nil
}

// ReviseDraft replaces the terms of a draft version. A proposed version is never edited: withdraw it and draft a new one.
func (s *FundingPlanService) ReviseDraft(ctx context.Context, tenantID, versionID sharedDomain.ID, req PlanTermsRequest) (*FundingPlanVersionResponse, error) {
	terms, err := req.terms()
	if err != nil {
		return nil, err
	}
	var out *domain.FundingPlanVersion
	err = s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		v, err := s.repo.GetVersion(ctx, tenantID, versionID)
		if err != nil {
			return err
		}
		prev := v.Status
		if err := v.ReviseDraft(terms); err != nil {
			return err
		}
		out = v
		return s.repo.UpdateVersion(ctx, v, prev)
	})
	if err != nil {
		return nil, err
	}
	return MapFundingPlanVersion(out), nil
}

// AgencyTransition applies an agency action to a version: propose, withdraw or terminate.
func (s *FundingPlanService) AgencyTransition(ctx context.Context, tenantID, userID, versionID sharedDomain.ID, action, reason string) (*FundingPlanVersionResponse, error) {
	var plan *domain.FundingPlan
	var out *domain.FundingPlanVersion
	var resp *ReserveReleaseResponse
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		v, err := s.repo.GetVersion(ctx, tenantID, versionID)
		if err != nil {
			return err
		}
		plan, err = s.repo.GetPlan(ctx, tenantID, v.PlanID)
		if err != nil {
			return err
		}
		if err := s.repo.LockPlan(ctx, tenantID, plan.ID); err != nil {
			return err
		}
		// Re-read under the lock.
		if v, err = s.repo.GetVersion(ctx, tenantID, versionID); err != nil {
			return err
		}
		prev, now := v.Status, s.now().UTC()
		var eventType string
		var released *ReserveReleaseResponse
		switch action {
		case PlanActionPropose:
			if err := v.Propose(userID, now); err != nil {
				return err
			}
			eventType = domain.EventTypeFundingPlanProposed
		case PlanActionWithdraw:
			if err := v.Withdraw(userID, now); err != nil {
				return err
			}
		case PlanActionTerminate:
			if err := v.Terminate(userID, reason, now); err != nil {
				return err
			}
			eventType = domain.EventTypeFundingPlanTerminated
		default:
			return domain.NewFiscalError(domain.ErrCodePlanInvalidAction, action)
		}
		if err := s.repo.UpdateVersion(ctx, v, prev); err != nil {
			return err
		}
		out = v
		if action == PlanActionTerminate {
			// Deductions stop; the reserve the plan still holds follows the version's termination handling.
			if released, err = s.terminationRelease(ctx, plan, v, userID, now); err != nil {
				return err
			}
		}
		resp = released
		return s.publish(ctx, eventType, plan, v, userID)
	})
	if err != nil {
		return nil, err
	}
	if action == PlanActionPropose && s.notifier != nil {
		s.notifier.NotifyPlanProposed(ctx, plan, out)
	}
	mapped := MapFundingPlanVersion(out)
	mapped.ReserveRelease = resp
	return mapped, nil
}

func (s *FundingPlanService) publish(ctx context.Context, eventType string, plan *domain.FundingPlan, v *domain.FundingPlanVersion, userID sharedDomain.ID) error {
	if eventType == "" || s.events == nil {
		return nil
	}
	if err := s.events.SaveEventCtx(ctx, domain.NewFundingPlanEvent(eventType, plan, v, userID)); err != nil {
		return fmt.Errorf("save %s event: %w", eventType, err)
	}
	return nil
}

// GetPlan returns one plan with its versions.
func (s *FundingPlanService) GetPlan(ctx context.Context, tenantID, planID sharedDomain.ID) (*FundingPlanResponse, error) {
	p, err := s.repo.GetPlan(ctx, tenantID, planID)
	if err != nil {
		return nil, err
	}
	vs, err := s.repo.ListVersions(ctx, tenantID, p.ID)
	if err != nil {
		return nil, err
	}
	out := mapPlan(p, vs)
	if out.Periods, out.ReserveHeld, err = s.planPeriods(ctx, tenantID, p.ID); err != nil {
		return nil, err
	}
	return out, nil
}

// ListPlans returns a page of plans with their versions, optionally for one owner.
func (s *FundingPlanService) ListPlans(ctx context.Context, tenantID sharedDomain.ID, ownerID *sharedDomain.ID, offset, limit int) (*FundingPlanListResponse, error) {
	plans, total, err := s.repo.ListPlans(ctx, tenantID, interfaces.FundingPlanFilter{OwnerID: ownerID}, offset, limit)
	if err != nil {
		return nil, err
	}
	ids := make([]sharedDomain.ID, len(plans))
	for i, p := range plans {
		ids[i] = p.ID
	}
	byPlan, err := s.repo.ListVersionsByPlans(ctx, tenantID, ids)
	if err != nil {
		return nil, err
	}
	out := &FundingPlanListResponse{Plans: make([]*FundingPlanResponse, len(plans)), Total: total}
	for i, p := range plans {
		out.Plans[i] = mapPlan(p, byPlan[p.ID])
	}
	return out, nil
}

// --- owner sign-off --------------------------------------------------------------------------------

// OwnerSignOff is the identity record of an owner's decision.
type OwnerSignOff struct {
	OwnerID    sharedDomain.ID // the owner the portal user resolves to
	ApproverID sharedDomain.ID // the portal user
	IP         string
	Reason     string // rejection reason
}

// OwnerDecide records the owner's approval or rejection of a proposed version: portal user, timestamp, IP
// address and the exact version. On approval the version becomes active from its effective_from and the
// previous active version is superseded on that date. A version that does not belong to the owner is reported
// as not found.
func (s *FundingPlanService) OwnerDecide(ctx context.Context, tenantID, versionID sharedDomain.ID, action string, who OwnerSignOff) (*FundingPlanVersionResponse, error) {
	if action != PlanActionApprove && action != PlanActionReject {
		return nil, domain.NewFiscalError(domain.ErrCodePlanInvalidAction, action)
	}
	if who.OwnerID.IsEmpty() {
		return nil, domain.NewFiscalError(domain.ErrCodePlanOwnerNotResolved, "no owner for this user")
	}
	var out *domain.FundingPlanVersion
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		v, err := s.repo.GetVersion(ctx, tenantID, versionID)
		if err != nil {
			return err
		}
		plan, err := s.repo.GetPlan(ctx, tenantID, v.PlanID)
		if err != nil {
			return err
		}
		if plan.OwnerID != who.OwnerID {
			return domain.NewFiscalError(domain.ErrCodePlanVersionNotFound, "funding plan version "+versionID.String())
		}
		if err := s.repo.LockPlan(ctx, tenantID, plan.ID); err != nil {
			return err
		}
		if v, err = s.repo.GetVersion(ctx, tenantID, versionID); err != nil {
			return err
		}
		prev, now := v.Status, s.now().UTC()
		if action == PlanActionReject {
			if who.Reason == "" {
				return domain.NewFiscalError(domain.ErrCodePlanRejectReason, "a reason is required")
			}
			if err := v.Reject(who.ApproverID, who.IP, who.Reason, now); err != nil {
				return err
			}
			if err := s.repo.UpdateVersion(ctx, v, prev); err != nil {
				return err
			}
			out = v
			return s.publish(ctx, domain.EventTypeFundingPlanRejected, plan, v, who.ApproverID)
		}
		activated, err := v.Approve(who.ApproverID, who.IP, now)
		if err != nil {
			return err
		}
		if activated {
			if err := s.supersedeActive(ctx, tenantID, plan.ID, v); err != nil {
				return err
			}
		}
		if err := s.repo.UpdateVersion(ctx, v, prev); err != nil {
			return err
		}
		out = v
		return s.publish(ctx, domain.EventTypeFundingPlanApproved, plan, v, who.ApproverID)
	})
	if err != nil {
		return nil, err
	}
	return MapFundingPlanVersion(out), nil
}

// supersedeActive supersedes the plan's active version (other than next) on next's effective date.
func (s *FundingPlanService) supersedeActive(ctx context.Context, tenantID, planID sharedDomain.ID, next *domain.FundingPlanVersion) error {
	cur, err := s.repo.GetActiveVersion(ctx, tenantID, planID)
	if err != nil || cur == nil || cur.ID == next.ID {
		return err
	}
	if err := cur.SupersedeBy(next); err != nil {
		return err
	}
	return s.repo.UpdateVersion(ctx, cur, domain.PlanStatusActive)
}

// ActivateDue makes approved versions whose effective_from has been reached active (superseding the previous
// active version on that date) and returns how many it activated. Meant for a daily job; approvals already
// activate a version whose date has been reached.
func (s *FundingPlanService) ActivateDue(ctx context.Context, tenantID sharedDomain.ID, asOf time.Time) (int, error) {
	n := 0
	err := s.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		due, err := s.repo.ListApprovedDue(ctx, tenantID, asOf)
		if err != nil {
			return err
		}
		for _, v := range due {
			if err := s.repo.LockPlan(ctx, tenantID, v.PlanID); err != nil {
				return err
			}
			activated, err := v.Activate(asOf)
			if err != nil {
				return err
			}
			if !activated {
				continue
			}
			if err := s.supersedeActive(ctx, tenantID, v.PlanID, v); err != nil {
				return err
			}
			if err := s.repo.UpdateVersion(ctx, v, domain.PlanStatusApproved); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}
