package domain

import (
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// property_declaration.go — the property declarations the agency prepares and files on its owners' behalf
// (Déclaration foncière, CGI article 177; property tax redesign P1.3). One per parcel and fiscal year, tied to the
// tax file; the workflow runs from the yearly review to the tax office's acknowledgement.

// Declaration kinds.
const (
	DeclarationKindAnnual        = "annual"
	DeclarationKindInitial       = "initial"
	DeclarationKindSupplementary = "supplementary"
)

// Declaration statuses, in workflow order.
const (
	DeclStatusReviewScheduled  = "fiscal_review_scheduled"
	DeclStatusRequired         = "declaration_required"
	DeclStatusNoFiling         = "no_filing_required"
	DeclStatusInPreparation    = "in_preparation"
	DeclStatusAwaitingApproval = "awaiting_approval"
	DeclStatusReady            = "ready_for_submission"
	DeclStatusSubmitted        = "submitted"
	DeclStatusAcknowledged     = "acknowledged"
	DeclStatusCancelled        = "cancelled"
)

// Review outcomes.
const (
	ReviewOutcomeRequired   = "declaration_required"
	ReviewOutcomeReviewOnly = "annual_review_only"
)

// Submission methods: on paper at the tax office for now; online once e-filing is enabled.
const (
	SubmissionPaper  = "paper"
	SubmissionOnline = "online"
)

// Error codes of the declarations.
const (
	ErrCodeDeclarationNotFound       = "tax.declaration.not_found"
	ErrCodeDeclarationInvalidState   = "tax.declaration.invalid_state"
	ErrCodeDeclarationExists         = "tax.declaration.exists"
	ErrCodeDeclarationInvalid        = "tax.declaration.invalid"
	ErrCodeDeclarationFilingRequired = "tax.declaration.filing_required"
	ErrCodeDeclarationReasonRequired = "tax.declaration.reason_required"
	ErrCodeDeclarationNoForm         = "tax.declaration.form_missing"
)

// DeclarationTargets are the agency's internal working targets of a declaration (never legal deadlines).
type DeclarationTargets struct {
	Review      *time.Time `json:"review,omitempty"`
	Preparation *time.Time `json:"preparation,omitempty"`
	Approval    *time.Time `json:"approval,omitempty"`
	Filing      *time.Time `json:"filing,omitempty"`
}

// DeclarationFeeCharge is the declaration fee stored at preparation (minor units of the declaration's currency).
type DeclarationFeeCharge struct {
	Scale   int64  `json:"scale"`
	ExclVAT int64  `json:"excl_vat"`
	VAT     int64  `json:"vat"`
	Total   int64  `json:"total"`
	Policy  string `json:"policy"`
}

// PropertyDeclaration is one declaration of a parcel for a fiscal year.
type PropertyDeclaration struct {
	ID                  sharedDomain.ID
	TenantID            sharedDomain.ID
	DossierID           sharedDomain.ID
	TaxableAssetID      sharedDomain.ID
	TaxpayerProfileID   *sharedDomain.ID
	OwnerID             sharedDomain.ID
	FiscalYear          int
	Kind                string
	Status              string
	DeclarationCategory string
	ReviewOutcome       string
	ReviewNote          string
	ReviewedAt          *time.Time
	Trigger             string
	TriggerNote         string
	EffectiveDate       *time.Time
	DiscoveryDate       *time.Time
	StatutoryDueDate    *time.Time
	Targets             DeclarationTargets
	RequiresApproval    bool
	ApprovalRequestedAt *time.Time
	ApprovedOn          *time.Time
	ApprovalNote        string
	ApprovalFileID      *sharedDomain.ID
	Form                DeclarationForm
	FormPreparedAt      *time.Time
	AnnualRentalValue   int64
	Currency            string
	Fee                 DeclarationFeeCharge
	FeeChargedAt        *time.Time
	SubmittedOn         *time.Time
	SubmissionMethod    string
	SubmissionReference string
	SubmittedBy         *sharedDomain.ID
	AcknowledgedOn      *time.Time
	AckReference        string
	AckFileID           *sharedDomain.ID
	AmendmentOf         *sharedDomain.ID
	Notes               string
	CancelledReason     string
	CreatedBy           *sharedDomain.ID
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// IsDeclarationKind reports whether k is a known kind.
func IsDeclarationKind(k string) bool {
	switch k {
	case DeclarationKindAnnual, DeclarationKindInitial, DeclarationKindSupplementary:
		return true
	}
	return false
}

// InitialStatus is where a new declaration of the kind starts: annual ones at the yearly review, the others at
// declaration required.
func InitialStatus(kind string) string {
	if kind == DeclarationKindAnnual {
		return DeclStatusReviewScheduled
	}
	return DeclStatusRequired
}

// IsClosed reports whether the declaration's workflow is over (nothing more to do on it).
func (d *PropertyDeclaration) IsClosed() bool {
	switch d.Status {
	case DeclStatusNoFiling, DeclStatusAcknowledged, DeclStatusCancelled:
		return true
	}
	return false
}

func stateErr(msg string) error { return NewFiscalError(ErrCodeDeclarationInvalidState, msg) }

// RecordReview records the yearly review's outcome. "No filing required" is refused when the taxpayer's
// category files every year (annualRequired).
func (d *PropertyDeclaration) RecordReview(outcome, note string, annualRequired bool, at time.Time) error {
	if d.Status != DeclStatusReviewScheduled {
		return stateErr("the review is already recorded")
	}
	switch outcome {
	case ReviewOutcomeRequired:
		d.Status = DeclStatusRequired
	case ReviewOutcomeReviewOnly:
		if annualRequired {
			return NewFiscalError(ErrCodeDeclarationFilingRequired, "this taxpayer files every year")
		}
		d.Status = DeclStatusNoFiling
	default:
		return NewFiscalError(ErrCodeDeclarationInvalid, "unknown review outcome")
	}
	d.ReviewOutcome, d.ReviewNote, d.ReviewedAt = outcome, strings.TrimSpace(note), &at
	return nil
}

// Prepare stores the form and the fee and moves a required declaration into preparation; while in preparation it
// refreshes them.
func (d *PropertyDeclaration) Prepare(form DeclarationForm, rentalValue int64, currency string, fee DeclarationFeeCharge, at time.Time) error {
	if d.Status != DeclStatusRequired && d.Status != DeclStatusInPreparation {
		return stateErr("only a declaration to prepare can be prepared")
	}
	d.Form, d.AnnualRentalValue, d.Currency, d.Fee, d.FormPreparedAt = form, rentalValue, currency, fee, &at
	d.Status = DeclStatusInPreparation
	return nil
}

// MarkReady sends a prepared declaration to the owner for approval when it requires it, otherwise makes it ready to
// file.
func (d *PropertyDeclaration) MarkReady(at time.Time) error {
	if d.Status != DeclStatusInPreparation {
		return stateErr("only a declaration in preparation can be marked ready")
	}
	if d.FormPreparedAt == nil {
		return NewFiscalError(ErrCodeDeclarationNoForm, "prepare the form first")
	}
	if d.RequiresApproval {
		d.Status, d.ApprovalRequestedAt = DeclStatusAwaitingApproval, &at
		return nil
	}
	d.Status = DeclStatusReady
	return nil
}

// RecordApproval records the owner's approval (ready to file) or, approved false, the owner's corrections (back in
// preparation).
func (d *PropertyDeclaration) RecordApproval(approved bool, on time.Time, note string, fileID *sharedDomain.ID) error {
	if d.Status != DeclStatusAwaitingApproval {
		return stateErr("the declaration is not awaiting the owner's approval")
	}
	d.ApprovalNote = strings.TrimSpace(note)
	if !approved {
		if d.ApprovalNote == "" {
			return NewFiscalError(ErrCodeDeclarationReasonRequired, "say what the owner asked to correct")
		}
		d.Status, d.ApprovedOn, d.ApprovalFileID = DeclStatusInPreparation, nil, nil
		return nil
	}
	d.Status, d.ApprovedOn, d.ApprovalFileID = DeclStatusReady, &on, fileID
	return nil
}

// SetRequiresApproval changes whether the owner approves the declaration, until it is marked ready.
func (d *PropertyDeclaration) SetRequiresApproval(v bool) error {
	switch d.Status {
	case DeclStatusReviewScheduled, DeclStatusRequired, DeclStatusInPreparation:
		d.RequiresApproval = v
		return nil
	}
	return stateErr("the owner approval can change only until the declaration is marked ready")
}

// Submit records the filing at the tax office.
func (d *PropertyDeclaration) Submit(on time.Time, method, reference string, by sharedDomain.ID) error {
	if d.Status != DeclStatusReady {
		return stateErr("only a declaration ready to file can be submitted")
	}
	if method == "" {
		method = SubmissionPaper
	}
	if method != SubmissionPaper && method != SubmissionOnline {
		return NewFiscalError(ErrCodeDeclarationInvalid, "unknown submission method")
	}
	d.Status, d.SubmittedOn, d.SubmissionMethod, d.SubmissionReference, d.SubmittedBy =
		DeclStatusSubmitted, &on, method, strings.TrimSpace(reference), &by
	return nil
}

// Acknowledge records the tax office's acknowledgement of a filed declaration.
func (d *PropertyDeclaration) Acknowledge(on time.Time, reference string, fileID *sharedDomain.ID) error {
	if d.Status != DeclStatusSubmitted {
		return stateErr("only a filed declaration can be acknowledged")
	}
	if d.SubmittedOn != nil && on.Before(*d.SubmittedOn) {
		return NewFiscalError(ErrCodeDeclarationInvalid, "the acknowledgement cannot precede the filing")
	}
	d.Status, d.AcknowledgedOn, d.AckReference, d.AckFileID = DeclStatusAcknowledged, &on, strings.TrimSpace(reference), fileID
	return nil
}

// Cancel cancels a declaration not yet filed.
func (d *PropertyDeclaration) Cancel(reason string) error {
	if d.IsClosed() || d.Status == DeclStatusSubmitted {
		return stateErr("a filed or closed declaration cannot be cancelled")
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return NewFiscalError(ErrCodeDeclarationReasonRequired, "a reason is required")
	}
	d.Status, d.CancelledReason = DeclStatusCancelled, reason
	return nil
}

// SetStatutoryDueDate records a statutory date the agent knows (a supplementary declaration has none computed).
func (d *PropertyDeclaration) SetStatutoryDueDate(t *time.Time) error {
	if d.IsClosed() {
		return stateErr("the declaration is closed")
	}
	d.StatutoryDueDate = t
	return nil
}

// NextTarget is the internal target of the declaration's current step, nil when it has none.
func (d *PropertyDeclaration) NextTarget() *time.Time {
	switch d.Status {
	case DeclStatusReviewScheduled:
		return d.Targets.Review
	case DeclStatusRequired:
		return d.Targets.Preparation
	case DeclStatusInPreparation, DeclStatusAwaitingApproval:
		if d.RequiresApproval || d.Status == DeclStatusAwaitingApproval {
			return d.Targets.Approval
		}
		return d.Targets.Filing
	case DeclStatusReady:
		return d.Targets.Filing
	}
	return nil
}

// Deadline states shown with a declaration.
const (
	DeadlineOnTrack        = "on_track"
	DeadlinePastInternal   = "past_internal_target"
	DeadlineLegallyOverdue = "legally_overdue"
)

// DeadlineState reads the two dates separately (§5.5): only a statutory date in the past makes a declaration
// legally overdue; a past internal target is a warning. A filed or closed declaration is on track.
func (d *PropertyDeclaration) DeadlineState(today time.Time) string {
	if d.IsClosed() || d.Status == DeclStatusSubmitted {
		return DeadlineOnTrack
	}
	day := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	if d.StatutoryDueDate != nil && d.StatutoryDueDate.Before(day) {
		return DeadlineLegallyOverdue
	}
	if t := d.NextTarget(); t != nil && t.Before(day) {
		return DeadlinePastInternal
	}
	return DeadlineOnTrack
}

// DeclarationDeadlines resolves a declaration's statutory deadline and internal targets from the fiscal year's
// rule set for a declaration category. A supplementary declaration has no computed statutory deadline; its filing
// target is the discovery date plus the agency's supplementary days.
func DeclarationDeadlines(rs *RuleSet, category, kind string, discovery *time.Time) (*time.Time, DeclarationTargets) {
	var targets DeclarationTargets
	if rs == nil {
		return nil, targets
	}
	if kind == DeclarationKindSupplementary {
		if discovery != nil && rs.InternalCalendar.SupplementaryInternalDay > 0 {
			t := discovery.AddDate(0, 0, rs.InternalCalendar.SupplementaryInternalDay)
			targets.Filing = &t
		}
		return nil, targets
	}
	var statutory *time.Time
	if w, ok := rs.Calendar.DeclarationWindowFor(category); ok {
		if end, err := time.Parse(isoDate, w.End); err == nil {
			statutory = &end
		}
	}
	for _, t := range rs.InternalCalendar.Targets {
		if t.TaxpayerCategory != category {
			continue
		}
		date, err := time.Parse(isoDate, t.Date)
		if err != nil {
			continue
		}
		switch t.Step {
		case StepReview:
			targets.Review = &date
		case StepPreparation:
			targets.Preparation = &date
		case StepApproval:
			targets.Approval = &date
		case StepFiling:
			targets.Filing = &date
		}
	}
	return statutory, targets
}

// AnnualRequired reports whether the category's window says it files every year.
func AnnualRequired(rs *RuleSet, category string) bool {
	if rs == nil {
		return false
	}
	w, ok := rs.Calendar.DeclarationWindowFor(category)
	return ok && w.AnnualRequired
}
