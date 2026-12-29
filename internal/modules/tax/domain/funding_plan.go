package domain

import (
	"net"
	"strconv"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// funding_plan.go — property tax redesign P0.3 step 1 (docs/proposals/owner/tax/property-tax-management-redesign.md
// section 4). A FundingPlan is the owner-approved way the agency sets money aside for the owner's property
// taxes. It belongs to one owner and one tax mandate (an engagement with engagement_type 'tax'). Every change
// is a new FundingPlanVersion, never edited once proposed, and each version needs the owner's sign-off.

// Event types of the funding plan lifecycle (bound to the tax-events stream in configs/events/event_streams.json).
const (
	EventTypeFundingPlanProposed   = "tax.funding_plan.proposed"
	EventTypeFundingPlanApproved   = "tax.funding_plan.approved"
	EventTypeFundingPlanRejected   = "tax.funding_plan.rejected"
	EventTypeFundingPlanTerminated = "tax.funding_plan.terminated"
)

// Error codes of the funding plan feature. Never translated text: the frontend localizes them.
const (
	ErrCodePlanNotFound            = "tax.funding_plan.not_found"
	ErrCodePlanVersionNotFound     = "tax.funding_plan.version_not_found"
	ErrCodePlanMandateInvalid      = "tax.funding_plan.mandate_invalid"
	ErrCodePlanInNegotiation       = "tax.funding_plan.version_in_negotiation"
	ErrCodePlanNotDraft            = "tax.funding_plan.not_draft"
	ErrCodePlanNotProposed         = "tax.funding_plan.not_proposed"
	ErrCodePlanNotActive           = "tax.funding_plan.not_active"
	ErrCodePlanNotWithdrawable     = "tax.funding_plan.not_withdrawable"
	ErrCodePlanNotTerminable       = "tax.funding_plan.not_terminable"
	ErrCodePlanInvalidFrequency    = "tax.funding_plan.invalid_frequency"
	ErrCodePlanInvalidMethod       = "tax.funding_plan.invalid_amount_method"
	ErrCodePlanInvalidShortfall    = "tax.funding_plan.invalid_shortfall_rule"
	ErrCodePlanInvalidTermination  = "tax.funding_plan.invalid_termination_handling"
	ErrCodePlanInvalidAmount       = "tax.funding_plan.invalid_amount"
	ErrCodePlanInvalidPercent      = "tax.funding_plan.invalid_percent"
	ErrCodePlanInvalidCap          = "tax.funding_plan.invalid_cap"
	ErrCodePlanInvalidPeriod       = "tax.funding_plan.invalid_period"
	ErrCodePlanInvalidProperties   = "tax.funding_plan.invalid_properties"
	ErrCodePlanInvalidAction       = "tax.funding_plan.invalid_action"
	ErrCodePlanApproverRequired    = "tax.funding_plan.approver_required"
	ErrCodePlanRejectReason        = "tax.funding_plan.reject_reason_required"
	ErrCodePlanOwnerMismatch       = "tax.funding_plan.owner_mismatch"
	ErrCodePlanOwnerNotResolved    = "tax.funding_plan.owner_not_resolved"
	ErrCodePlanConflict            = "tax.funding_plan.conflict"
	ErrCodePlanCurrencyRequired    = "tax.funding_plan.currency_required"
	ErrCodePlanTerminationReason   = "tax.funding_plan.termination_reason_required"
	ErrCodePlanEffectiveFromNeeded = "tax.funding_plan.effective_from_required"
	ErrCodePlanNotRunning          = "tax.funding_plan.not_running"
	ErrCodePlanReserveUnavailable  = "tax.funding_plan.reserve_unavailable"
	ErrCodePlanInvalidPayment      = "tax.funding_plan.invalid_reserve_payment"
)

// PlanFrequency says when money is set aside.
type PlanFrequency string

const (
	PlanFrequencyMonthly        PlanFrequency = "monthly"         // each payout
	PlanFrequencyQuarterly      PlanFrequency = "quarterly"       //
	PlanFrequencyPerInstallment PlanFrequency = "per_installment" // before each obligation due date
	PlanFrequencyAnnual         PlanFrequency = "annual"          // one lump sum
	PlanFrequencyNone           PlanFrequency = "none"            // the owner pays the authority; the agency only tracks
)

// PlanAmountMethod says how the amount of each set-aside is worked out.
type PlanAmountMethod string

const (
	PlanMethodFixed            PlanAmountMethod = "fixed"
	PlanMethodPercentOfRent    PlanAmountMethod = "percent_of_rent"
	PlanMethodSpreadEstimate   PlanAmountMethod = "spread_estimate"
	PlanMethodSpreadAssessment PlanAmountMethod = "spread_assessment"
)

// PlanShortfallRule says what happens when collections fall short of the planned amount.
type PlanShortfallRule string

const (
	PlanShortfallRequestFunds PlanShortfallRule = "request_funds"
	PlanShortfallCarryForward PlanShortfallRule = "carry_forward"
	PlanShortfallAdvance      PlanShortfallRule = "advance"
	PlanShortfallOwnerPays    PlanShortfallRule = "owner_pays"
)

// PlanTerminationHandling says what happens to a reserve still held when the plan ends.
type PlanTerminationHandling string

const (
	PlanTerminationReleaseToOwner     PlanTerminationHandling = "release_to_owner"
	PlanTerminationApplyToObligations PlanTerminationHandling = "apply_to_obligations"
)

// PlanVersionStatus is the lifecycle of one plan version.
type PlanVersionStatus string

const (
	PlanStatusDraft      PlanVersionStatus = "draft"
	PlanStatusProposed   PlanVersionStatus = "proposed"
	PlanStatusApproved   PlanVersionStatus = "approved" // signed off, waiting for effective_from
	PlanStatusActive     PlanVersionStatus = "active"
	PlanStatusSuperseded PlanVersionStatus = "superseded"
	PlanStatusTerminated PlanVersionStatus = "terminated"
	PlanStatusRejected   PlanVersionStatus = "rejected"
	PlanStatusWithdrawn  PlanVersionStatus = "withdrawn"
)

// FundingPlan is the owner x tax mandate container. It carries no terms: those live in versions.
type FundingPlan struct {
	ID        sharedDomain.ID
	TenantID  sharedDomain.ID
	OwnerID   sharedDomain.ID
	MandateID sharedDomain.ID // engagement.engagements, engagement_type 'tax'
	Currency  string
	CreatedBy sharedDomain.ID
	CreatedAt time.Time
}

// NewFundingPlan builds a plan.
func NewFundingPlan(tenantID, ownerID, mandateID sharedDomain.ID, currency string, createdBy sharedDomain.ID) (*FundingPlan, error) {
	if ownerID.IsEmpty() || mandateID.IsEmpty() {
		return nil, NewFiscalError(ErrCodePlanMandateInvalid, "owner and tax mandate are required")
	}
	currency = strings.ToUpper(strings.TrimSpace(currency))
	if len(currency) != 3 {
		return nil, NewFiscalError(ErrCodePlanCurrencyRequired, "currency must be an ISO 4217 code")
	}
	return &FundingPlan{
		ID: sharedDomain.NewID(), TenantID: tenantID, OwnerID: ownerID, MandateID: mandateID,
		Currency: currency, CreatedBy: createdBy, CreatedAt: time.Now().UTC(),
	}, nil
}

// PlanTerms are the editable content of a version (section 4.1). Money is minor units of the plan currency;
// the percentage is in basis points.
type PlanTerms struct {
	Frequency           PlanFrequency
	AmountMethod        PlanAmountMethod
	FixedAmount         *int64
	PercentBps          *int
	CoversAllProperties bool
	PropertyIDs         []sharedDomain.ID
	EffectiveFrom       time.Time
	EffectiveTo         *time.Time
	CapPerPeriod        *int64
	CapPerFiscalYear    *int64
	ReserveCeiling      *int64
	ShortfallRule       PlanShortfallRule
	TerminationHandling PlanTerminationHandling
	Notes               string
}

// Validate checks the terms. Every failure is a stable code.
func (t *PlanTerms) Validate() error {
	switch t.Frequency {
	case PlanFrequencyMonthly, PlanFrequencyQuarterly, PlanFrequencyPerInstallment, PlanFrequencyAnnual, PlanFrequencyNone:
	default:
		return NewFiscalError(ErrCodePlanInvalidFrequency, string(t.Frequency))
	}
	switch t.AmountMethod {
	case PlanMethodFixed, PlanMethodPercentOfRent, PlanMethodSpreadEstimate, PlanMethodSpreadAssessment:
	default:
		return NewFiscalError(ErrCodePlanInvalidMethod, string(t.AmountMethod))
	}
	switch t.ShortfallRule {
	case PlanShortfallRequestFunds, PlanShortfallCarryForward, PlanShortfallAdvance, PlanShortfallOwnerPays:
	default:
		return NewFiscalError(ErrCodePlanInvalidShortfall, string(t.ShortfallRule))
	}
	if t.TerminationHandling == "" {
		t.TerminationHandling = PlanTerminationReleaseToOwner
	}
	switch t.TerminationHandling {
	case PlanTerminationReleaseToOwner, PlanTerminationApplyToObligations:
	default:
		return NewFiscalError(ErrCodePlanInvalidTermination, string(t.TerminationHandling))
	}
	// With frequency none the agency only tracks, so the amount terms are not needed.
	if t.Frequency != PlanFrequencyNone {
		if t.AmountMethod == PlanMethodFixed && (t.FixedAmount == nil || *t.FixedAmount <= 0) {
			return NewFiscalError(ErrCodePlanInvalidAmount, "fixed method needs a positive amount")
		}
		if t.AmountMethod == PlanMethodPercentOfRent && (t.PercentBps == nil || *t.PercentBps <= 0 || *t.PercentBps > 10000) {
			return NewFiscalError(ErrCodePlanInvalidPercent, "percent_of_rent needs 1 to 10000 basis points")
		}
	}
	if t.FixedAmount != nil && *t.FixedAmount <= 0 {
		return NewFiscalError(ErrCodePlanInvalidAmount, "amount must be positive")
	}
	if t.PercentBps != nil && (*t.PercentBps <= 0 || *t.PercentBps > 10000) {
		return NewFiscalError(ErrCodePlanInvalidPercent, "percent must be 1 to 10000 basis points")
	}
	for _, c := range []*int64{t.CapPerPeriod, t.CapPerFiscalYear, t.ReserveCeiling} {
		if c != nil && *c <= 0 {
			return NewFiscalError(ErrCodePlanInvalidCap, "caps must be positive")
		}
	}
	if t.EffectiveFrom.IsZero() {
		return NewFiscalError(ErrCodePlanEffectiveFromNeeded, "effective_from is required")
	}
	if t.EffectiveTo != nil && t.EffectiveTo.Before(t.EffectiveFrom) {
		return NewFiscalError(ErrCodePlanInvalidPeriod, "effective_to before effective_from")
	}
	if !t.CoversAllProperties && len(t.PropertyIDs) == 0 {
		return NewFiscalError(ErrCodePlanInvalidProperties, "a property list is required when not covering all properties")
	}
	if t.CoversAllProperties {
		t.PropertyIDs = nil
	}
	return nil
}

// FundingPlanVersion is one version of a plan. Terms are never edited once proposed.
type FundingPlanVersion struct {
	ID            sharedDomain.ID
	TenantID      sharedDomain.ID
	PlanID        sharedDomain.ID
	VersionNumber int
	Status        PlanVersionStatus
	PlanTerms

	CreatedBy sharedDomain.ID
	CreatedAt time.Time
	UpdatedAt time.Time

	ProposedBy *sharedDomain.ID
	ProposedAt *time.Time

	WithdrawnBy *sharedDomain.ID
	WithdrawnAt *time.Time

	// Sign-off: the portal user who approved or rejected, when, from which IP, and (implicitly) this exact version.
	DecidedBy      *sharedDomain.ID
	DecidedAt      *time.Time
	DecidedIP      string
	DecisionReason string

	ActivatedAt  *time.Time
	SupersededAt *time.Time

	TerminatedBy      *sharedDomain.ID
	TerminatedAt      *time.Time
	TerminationReason string
}

// NewFundingPlanDraft builds a draft version.
func NewFundingPlanDraft(plan *FundingPlan, versionNumber int, terms PlanTerms, createdBy sharedDomain.ID) (*FundingPlanVersion, error) {
	if err := terms.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	return &FundingPlanVersion{
		ID: sharedDomain.NewID(), TenantID: plan.TenantID, PlanID: plan.ID, VersionNumber: versionNumber,
		Status: PlanStatusDraft, PlanTerms: terms, CreatedBy: createdBy, CreatedAt: now, UpdatedAt: now,
	}, nil
}

func planStateError(code string, from PlanVersionStatus) error {
	return NewFiscalError(code, "version is "+string(from))
}

// ReviseDraft replaces the terms of a draft. A proposed version is never edited.
func (v *FundingPlanVersion) ReviseDraft(terms PlanTerms) error {
	if v.Status != PlanStatusDraft {
		return planStateError(ErrCodePlanNotDraft, v.Status)
	}
	if err := terms.Validate(); err != nil {
		return err
	}
	v.PlanTerms = terms
	v.UpdatedAt = time.Now().UTC()
	return nil
}

// Propose sends a draft to the owner for sign-off. The terms are frozen from here on.
func (v *FundingPlanVersion) Propose(by sharedDomain.ID, at time.Time) error {
	if v.Status != PlanStatusDraft {
		return planStateError(ErrCodePlanNotDraft, v.Status)
	}
	if err := v.PlanTerms.Validate(); err != nil {
		return err
	}
	at = at.UTC()
	v.Status = PlanStatusProposed
	v.ProposedBy, v.ProposedAt, v.UpdatedAt = &by, &at, at
	return nil
}

// Withdraw takes back a draft or proposed version (agency).
func (v *FundingPlanVersion) Withdraw(by sharedDomain.ID, at time.Time) error {
	if v.Status != PlanStatusDraft && v.Status != PlanStatusProposed {
		return planStateError(ErrCodePlanNotWithdrawable, v.Status)
	}
	at = at.UTC()
	v.Status = PlanStatusWithdrawn
	v.WithdrawnBy, v.WithdrawnAt, v.UpdatedAt = &by, &at, at
	return nil
}

// Approve records the owner's sign-off on this exact version: the portal user, the time and the IP address.
// The version becomes active when effective_from is reached: right away when it already has (activated true),
// otherwise it stays approved until Activate runs on or after that date.
func (v *FundingPlanVersion) Approve(approver sharedDomain.ID, ip string, at time.Time) (activated bool, err error) {
	if v.Status != PlanStatusProposed {
		return false, planStateError(ErrCodePlanNotProposed, v.Status)
	}
	if approver.IsEmpty() {
		return false, NewFiscalError(ErrCodePlanApproverRequired, "approver identity is required")
	}
	at = at.UTC()
	v.Status = PlanStatusApproved
	v.DecidedBy, v.DecidedAt, v.DecidedIP, v.UpdatedAt = &approver, &at, normalizeIP(ip), at
	if !dateOf(v.EffectiveFrom).After(dateOf(at)) {
		v.activate(at)
		return true, nil
	}
	return false, nil
}

// Reject records the owner's refusal with the same identity record. The agency can revise and resend as a new version.
func (v *FundingPlanVersion) Reject(approver sharedDomain.ID, ip, reason string, at time.Time) error {
	if v.Status != PlanStatusProposed {
		return planStateError(ErrCodePlanNotProposed, v.Status)
	}
	if approver.IsEmpty() {
		return NewFiscalError(ErrCodePlanApproverRequired, "approver identity is required")
	}
	at = at.UTC()
	v.Status = PlanStatusRejected
	v.DecidedBy, v.DecidedAt, v.DecidedIP, v.DecisionReason, v.UpdatedAt = &approver, &at, normalizeIP(ip), strings.TrimSpace(reason), at
	return nil
}

// Activate makes an approved version active once its effective_from has been reached.
func (v *FundingPlanVersion) Activate(asOf time.Time) (bool, error) {
	if v.Status != PlanStatusApproved {
		return false, planStateError(ErrCodePlanNotProposed, v.Status)
	}
	if dateOf(v.EffectiveFrom).After(dateOf(asOf)) {
		return false, nil
	}
	v.activate(asOf.UTC())
	return true, nil
}

func (v *FundingPlanVersion) activate(at time.Time) {
	v.Status = PlanStatusActive
	v.ActivatedAt = &at
	v.UpdatedAt = at
}

// SupersedeBy marks an active version superseded on the date the next version takes over.
func (v *FundingPlanVersion) SupersedeBy(next *FundingPlanVersion) error {
	if v.Status != PlanStatusActive {
		return planStateError(ErrCodePlanNotActive, v.Status)
	}
	at := dateOf(next.EffectiveFrom)
	v.Status = PlanStatusSuperseded
	v.SupersededAt = &at
	v.UpdatedAt = time.Now().UTC()
	return nil
}

// Terminate ends an active or approved version (mandate ended, owner withdrew approval, property sold).
// Deductions stop on the termination date; what happens to a reserve still held is the version's termination handling.
func (v *FundingPlanVersion) Terminate(by sharedDomain.ID, reason string, at time.Time) error {
	if v.Status != PlanStatusActive && v.Status != PlanStatusApproved {
		return planStateError(ErrCodePlanNotTerminable, v.Status)
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return NewFiscalError(ErrCodePlanTerminationReason, "a reason is required")
	}
	at = at.UTC()
	v.Status = PlanStatusTerminated
	v.TerminatedBy, v.TerminatedAt, v.TerminationReason, v.UpdatedAt = &by, &at, reason, at
	return nil
}

// IsRunning reports whether deductions may run under this version on the given day: it is active and the day
// falls within its period.
func (v *FundingPlanVersion) IsRunning(day time.Time) bool {
	if v.Status != PlanStatusActive {
		return false
	}
	d := dateOf(day)
	if dateOf(v.EffectiveFrom).After(d) {
		return false
	}
	return v.EffectiveTo == nil || !dateOf(*v.EffectiveTo).Before(d)
}

// Label is the statement line label of a deduction under this version, e.g. "Set aside for property tax (plan v3)".
// The API returns the version number; the frontend and the statement renderer localize the sentence.
func (v *FundingPlanVersion) Label() string {
	return "Set aside for property tax (plan v" + strconv.Itoa(v.VersionNumber) + ")"
}

func dateOf(t time.Time) time.Time {
	t = t.UTC()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// normalizeIP keeps the host part of an address as recorded for the sign-off; an unparsable value is stored as given.
func normalizeIP(ip string) string {
	ip = strings.TrimSpace(ip)
	if host, _, err := net.SplitHostPort(ip); err == nil {
		ip = host
	}
	if parsed := net.ParseIP(ip); parsed != nil {
		return parsed.String()
	}
	return ip
}

// --- events -------------------------------------------------------------------------------------------

// FundingPlanEvent is the payload shared by the four plan lifecycle events.
type FundingPlanEvent struct {
	sharedDomain.BaseDomainEvent
}

// NewFundingPlanEvent builds a lifecycle event for a version.
func NewFundingPlanEvent(eventType string, plan *FundingPlan, v *FundingPlanVersion, userID sharedDomain.ID) FundingPlanEvent {
	e := FundingPlanEvent{BaseDomainEvent: sharedDomain.NewBaseDomainEvent(eventType, plan.ID, "TaxFundingPlan", userID, plan.TenantID)}
	e.Payload["plan_id"] = plan.ID.String()
	e.Payload["version_id"] = v.ID.String()
	e.Payload["version_number"] = v.VersionNumber
	e.Payload["owner_id"] = plan.OwnerID.String()
	e.Payload["mandate_id"] = plan.MandateID.String()
	e.Payload["status"] = string(v.Status)
	e.Payload["effective_from"] = v.EffectiveFrom.Format("2006-01-02")
	e.Payload["tenant_id"] = plan.TenantID.String()
	return e
}
