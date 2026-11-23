package domain

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// ProformaStatus is the negotiation state of one proforma version.
type ProformaStatus string

const (
	ProformaStatusDraft           ProformaStatus = "draft"            // terms being edited, not sent
	ProformaStatusIssued          ProformaStatus = "issued"           // sent to the prospect, awaiting the answer
	ProformaStatusPendingApproval ProformaStatus = "pending_approval" // accepted; terms differ from the defaults
	ProformaStatusAgreed          ProformaStatus = "agreed"           // accepted (and approved when required)
	ProformaStatusSuperseded      ProformaStatus = "superseded"       // replaced by a newer version
	ProformaStatusExpired         ProformaStatus = "expired"          // validity elapsed
	ProformaStatusWithdrawn       ProformaStatus = "withdrawn"        // negotiation abandoned
)

// DefaultProformaValidityDays is how long an issued proforma stays valid (leasing.proforma_validity_days).
const DefaultProformaValidityDays = 15

// Proforma error codes (the frontend localizes them).
const (
	ErrCodeProformaInvalidTransition = "PROFORMA_INVALID_TRANSITION"
	ErrCodeProformaTermsLocked       = "PROFORMA_TERMS_LOCKED"
	ErrCodeProformaJustification     = "APPROVAL_JUSTIFICATION_REQUIRED"
	ErrCodeProformaExtendDate        = "PROFORMA_EXTEND_DATE_INVALID"
	ErrCodeProformaNotAgreed         = "PROFORMA_NOT_AGREED"
)

// ProformaApproval records the agency-owner decision on a version that needed approval.
type ProformaApproval struct {
	Required  bool       `json:"required"`
	Decision  string     `json:"decision,omitempty"` // approved | rejected
	DecidedBy *domain.ID `json:"decided_by,omitempty"`
	DecidedAt *time.Time `json:"decided_at,omitempty"`
	Note      string     `json:"note,omitempty"`
	// Diff is the line-by-line difference between the default and the proposed terms, shown to the
	// approver ([{section, code, label, default, proposed}]). Recorded when approval is required.
	Diff json.RawMessage `json:"diff,omitempty"`
}

// ProspectProforma is one version of a prospect's proforma. The terms live on the draft lease
// (LeaseID); this carries the negotiation state. A revision after issue creates the next version.
type ProspectProforma struct {
	ID            domain.ID         `json:"id"`
	TenantID      domain.ID         `json:"tenant_id"`
	ProspectID    domain.ID         `json:"prospect_id"`
	LeaseID       domain.ID         `json:"lease_id"`
	Version       int               `json:"version"`
	Status        ProformaStatus    `json:"status"`
	IssuedAt      *time.Time        `json:"issued_at,omitempty"`
	ValidUntil    *time.Time        `json:"valid_until,omitempty"`
	ExtendedFrom  *time.Time        `json:"extended_from,omitempty"`
	ExtendReason  string            `json:"extend_reason,omitempty"`
	AcceptedAt    *time.Time        `json:"accepted_at,omitempty"`
	AgreedAt      *time.Time        `json:"agreed_at,omitempty"`
	Justification string            `json:"justification,omitempty"`
	Approval      *ProformaApproval `json:"approval,omitempty"`
	Snapshot      json.RawMessage   `json:"snapshot,omitempty"`
	TotalMinor    *int64            `json:"total_minor,omitempty"`
	Currency      string            `json:"currency,omitempty"`
	Note          string            `json:"note,omitempty"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	CreatedBy     *domain.ID        `json:"created_by,omitempty"`
	UpdatedBy     *domain.ID        `json:"updated_by,omitempty"`
}

// NewProspectProforma starts version `version` of a prospect's proforma as a draft.
func NewProspectProforma(tenantID, prospectID, leaseID domain.ID, version int, by domain.ID, now time.Time) *ProspectProforma {
	return &ProspectProforma{
		ID: domain.NewID(), TenantID: tenantID, ProspectID: prospectID, LeaseID: leaseID,
		Version: version, Status: ProformaStatusDraft,
		CreatedAt: now, UpdatedAt: now, CreatedBy: &by, UpdatedBy: &by,
	}
}

func invalidTransition(from ProformaStatus, action string) error {
	return domain.NewDomainError(ErrCodeProformaInvalidTransition,
		"cannot "+action+" a proforma in status "+string(from))
}

func (p *ProspectProforma) touch(by domain.ID, now time.Time) {
	p.UpdatedAt = now
	p.UpdatedBy = &by
}

// IsOpen reports whether the version is still being negotiated (not final).
func (p *ProspectProforma) IsOpen() bool {
	switch p.Status {
	case ProformaStatusDraft, ProformaStatusIssued, ProformaStatusPendingApproval:
		return true
	}
	return false
}

// TermsEditable reports whether the draft lease's terms may change under this version: only a draft.
func (p *ProspectProforma) TermsEditable() bool { return p.Status == ProformaStatusDraft }

// Issue sends a draft to the prospect: valid for validityDays from now, with the composed snapshot.
func (p *ProspectProforma) Issue(validityDays int, snapshot json.RawMessage, total int64, currency string, by domain.ID, now time.Time) error {
	if p.Status != ProformaStatusDraft {
		return invalidTransition(p.Status, "issue")
	}
	if validityDays <= 0 {
		validityDays = DefaultProformaValidityDays
	}
	until := now.AddDate(0, 0, validityDays)
	p.Status = ProformaStatusIssued
	p.IssuedAt, p.ValidUntil = &now, &until
	p.Snapshot, p.TotalMinor, p.Currency = snapshot, &total, currency
	p.touch(by, now)
	return nil
}

// Accept records the prospect's acceptance. When the terms differ from the agency defaults
// (approvalRequired) a justification is required and the version waits for the agency owner;
// otherwise it is agreed immediately.
func (p *ProspectProforma) Accept(approvalRequired bool, justification string, diff json.RawMessage, by domain.ID, now time.Time) error {
	if p.Status != ProformaStatusIssued {
		return invalidTransition(p.Status, "accept")
	}
	p.AcceptedAt = &now
	if approvalRequired {
		if strings.TrimSpace(justification) == "" {
			return domain.NewDomainError(ErrCodeProformaJustification, "a justification is required to send the proforma for approval")
		}
		p.Justification = strings.TrimSpace(justification)
		p.Approval = &ProformaApproval{Required: true, Diff: diff}
		p.Status = ProformaStatusPendingApproval
	} else {
		p.Approval = &ProformaApproval{Required: false}
		p.markAgreed(now)
	}
	p.touch(by, now)
	return nil
}

func (p *ProspectProforma) markAgreed(now time.Time) {
	p.Status = ProformaStatusAgreed
	p.AgreedAt = &now
}

// Approve records the agency owner's approval of a pending version, which becomes agreed.
func (p *ProspectProforma) Approve(note string, by domain.ID, now time.Time) error {
	if p.Status != ProformaStatusPendingApproval {
		return invalidTransition(p.Status, "approve")
	}
	p.Approval = &ProformaApproval{Required: true, Decision: "approved", DecidedBy: &by, DecidedAt: &now, Note: strings.TrimSpace(note), Diff: p.approvalDiff()}
	p.markAgreed(now)
	p.touch(by, now)
	return nil
}

// Reject records the agency owner's rejection (a note is required): the version is superseded and the
// caller opens the next draft version.
func (p *ProspectProforma) Reject(note string, by domain.ID, now time.Time) error {
	if p.Status != ProformaStatusPendingApproval {
		return invalidTransition(p.Status, "reject")
	}
	if strings.TrimSpace(note) == "" {
		return domain.NewDomainError("APPROVAL_NOTE_REQUIRED", "a note is required to reject")
	}
	p.Approval = &ProformaApproval{Required: true, Decision: "rejected", DecidedBy: &by, DecidedAt: &now, Note: strings.TrimSpace(note), Diff: p.approvalDiff()}
	p.Note = strings.TrimSpace(note)
	p.Status = ProformaStatusSuperseded
	p.touch(by, now)
	return nil
}

func (p *ProspectProforma) approvalDiff() json.RawMessage {
	if p.Approval == nil {
		return nil
	}
	return p.Approval.Diff
}

// Supersede retires an issued / pending / agreed version when the agent revises (withdraw & revise).
// The caller opens the next draft version.
func (p *ProspectProforma) Supersede(by domain.ID, now time.Time) error {
	switch p.Status {
	case ProformaStatusIssued, ProformaStatusPendingApproval, ProformaStatusAgreed:
	default:
		return invalidTransition(p.Status, "revise")
	}
	p.Status = ProformaStatusSuperseded
	p.touch(by, now)
	return nil
}

// Extend moves an issued (or pending) version's expiry to a later date, with a reason. Terms unchanged,
// so no new version.
func (p *ProspectProforma) Extend(until time.Time, reason string, by domain.ID, now time.Time) error {
	if p.Status != ProformaStatusIssued && p.Status != ProformaStatusPendingApproval {
		return invalidTransition(p.Status, "extend")
	}
	if p.ValidUntil == nil || !until.After(*p.ValidUntil) {
		return domain.NewDomainError(ErrCodeProformaExtendDate, "the new validity date must be later than the current one")
	}
	prev := *p.ValidUntil
	p.ExtendedFrom = &prev
	p.ValidUntil = &until
	p.ExtendReason = strings.TrimSpace(reason)
	p.touch(by, now)
	return nil
}

// Expire marks an issued / pending version whose validity has elapsed.
func (p *ProspectProforma) Expire(now time.Time) bool {
	if (p.Status == ProformaStatusIssued || p.Status == ProformaStatusPendingApproval) && p.ValidUntil != nil && now.After(*p.ValidUntil) {
		p.Status = ProformaStatusExpired
		p.UpdatedAt = now
		return true
	}
	return false
}

// Lapse expires a draft that has not changed since idleSince: an unsent negotiation that went quiet must
// not hold its unit forever. ValidUntil records when it lapsed.
func (p *ProspectProforma) Lapse(idleSince, now time.Time) bool {
	if p.Status != ProformaStatusDraft || !p.UpdatedAt.Before(idleSince) {
		return false
	}
	p.Status = ProformaStatusExpired
	p.ValidUntil = &now
	p.UpdatedAt = now
	return true
}

// Withdraw abandons an open negotiation.
func (p *ProspectProforma) Withdraw(by domain.ID, now time.Time) error {
	if !p.IsOpen() && p.Status != ProformaStatusAgreed {
		return invalidTransition(p.Status, "withdraw")
	}
	p.Status = ProformaStatusWithdrawn
	p.touch(by, now)
	return nil
}

// ProspectProformaRepository persists proforma versions.
type ProspectProformaRepository interface {
	// Current returns the latest version for the prospect, or (nil, nil) when none exists.
	Current(ctx context.Context, tenantID, prospectID domain.ID) (*ProspectProforma, error)
	// History returns all versions, newest first.
	History(ctx context.Context, tenantID, prospectID domain.ID) ([]*ProspectProforma, error)
	// Save inserts or updates one version.
	Save(ctx context.Context, p *ProspectProforma) error
	// ListOverdue returns the tenant's issued / pending-approval versions whose validity ended before now,
	// and the drafts left unchanged since draftIdleSince.
	ListOverdue(ctx context.Context, tenantID domain.ID, now, draftIdleSince time.Time) ([]*ProspectProforma, error)
}
