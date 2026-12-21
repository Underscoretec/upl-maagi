package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// ProformaSnapshotComposer composes the proforma of a draft lease with the first-invoice engine and
// returns the snapshot stored on an issued / agreed version (lines + totals), the total and currency.
type ProformaSnapshotComposer interface {
	ComposeLeaseProforma(ctx context.Context, tenantID, leaseID domain.ID) (snapshot json.RawMessage, totalMinor int64, currency string, err error)
}

// ProformaAgreedDocumentGenerator produces the proforma PDF once a version is agreed (the tenant's
// configured proposal_invoice output; no-op when the tenant has it disabled).
type ProformaAgreedDocumentGenerator interface {
	GenerateAgreedProforma(ctx context.Context, tenantID, prospectID, generatedBy domain.ID) error
}

// ProformaApprovalEvaluation is the outcome of comparing a draft lease's terms with the agency defaults.
type ProformaApprovalEvaluation struct {
	Required bool            `json:"required"`
	Mode     string          `json:"mode"`           // approvals.lease_terms.mode
	Diff     json.RawMessage `json:"diff,omitempty"` // [{section, code, label, default, proposed}]
}

// ProformaApprovalEvaluator decides whether a draft lease's terms need agency-owner approval: the
// terms composed from the agency defaults and the proposed terms are compared as a whole. nil →
// approval never required.
type ProformaApprovalEvaluator interface {
	EvaluateApproval(ctx context.Context, tenantID, leaseID domain.ID) (ProformaApprovalEvaluation, error)
}

// ProformaValidityResolver returns how many days an issued proforma stays valid for a tenant
// (leasing.proforma_validity_days). nil → rentalDomain.DefaultProformaValidityDays.
type ProformaValidityResolver interface {
	ProformaValidityDays(ctx context.Context, tenantID domain.ID) int
}

// Proforma actions (PATCH /prospects/{id}/proforma {"action": ...}).
const (
	ProformaActionIssue    = "issue"
	ProformaActionAccept   = "accept"
	ProformaActionRevise   = "revise"
	ProformaActionExtend   = "extend"
	ProformaActionWithdraw = "withdraw"
)

// ErrCodeProspectNotApproved is returned when proforma terms are saved for a prospect that is not approved.
const ErrCodeProspectNotApproved = "PROFORMA_PROSPECT_NOT_APPROVED"

// ProformaActionRequest is the body of a proforma action.
type ProformaActionRequest struct {
	Action        string     `json:"action"`
	ValidUntil    *time.Time `json:"valid_until,omitempty"`   // extend
	Reason        string     `json:"reason,omitempty"`        // extend
	Justification string     `json:"justification,omitempty"` // accept, when approval is required
}

// ProformaView is a prospect's proforma state: the current version and every version, newest first.
type ProformaView struct {
	LeaseID *domain.ID `json:"lease_id,omitempty"`
	// ValidityDays is the agency's leasing.proforma_validity_days: how long a sent proforma stays valid,
	// and how long an unsent draft may stay unchanged before it lapses.
	ValidityDays int `json:"validity_days"`
	// Approval is the live comparison of the draft lease's terms with the agency defaults (open versions
	// only): whether accepting will need the agency owner, and what differs.
	Approval *ProformaApprovalEvaluation      `json:"approval,omitempty"`
	Current  *rentalDomain.ProspectProforma   `json:"current,omitempty"`
	History  []*rentalDomain.ProspectProforma `json:"history"`
}

// SetProformaValidityResolver wires the leasing.proforma_validity_days lookup (nil-safe).
func (s *ProspectService) SetProformaValidityResolver(r ProformaValidityResolver) {
	s.proformaValidity = r
}

func (s *ProspectService) proformaValidityDays(ctx context.Context, tenantID domain.ID) int {
	if s.proformaValidity != nil {
		if d := s.proformaValidity.ProformaValidityDays(ctx, tenantID); d > 0 {
			return d
		}
	}
	return rentalDomain.DefaultProformaValidityDays
}

// SetProformaDependencies wires the proforma lifecycle (nil-safe; without a repository the proforma
// endpoints report not configured and create_lease keeps its legacy path).
func (s *ProspectService) SetProformaDependencies(repo rentalDomain.ProspectProformaRepository, composer ProformaSnapshotComposer,
	docs ProformaAgreedDocumentGenerator, approval ProformaApprovalEvaluator) {
	s.proformaRepo, s.proformaComposer, s.proformaDocs, s.proformaApproval = repo, composer, docs, approval
}

func (s *ProspectService) requireProformaRepo() error {
	if s.proformaRepo == nil {
		return fmt.Errorf("proforma lifecycle not configured")
	}
	return nil
}

// GetProforma returns the prospect's proforma state.
func (s *ProspectService) GetProforma(ctx context.Context, tenantID, prospectID domain.ID) (*ProformaView, error) {
	if err := s.requireProformaRepo(); err != nil {
		return nil, err
	}
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("prospect not found: %w", err)
	}
	history, err := s.proformaRepo.History(ctx, tenantID, prospectID)
	if err != nil {
		return nil, err
	}
	view := &ProformaView{LeaseID: prospect.LeaseID, History: history, ValidityDays: s.proformaValidityDays(ctx, tenantID)}
	if len(history) > 0 {
		view.Current = history[0]
	}
	if view.Current != nil && view.Current.IsOpen() && s.proformaApproval != nil {
		if eval, eErr := s.EvaluateProformaApproval(ctx, tenantID, view.Current.LeaseID); eErr == nil {
			view.Approval = &eval
		} else {
			log.Printf("WARN: approval evaluation failed for prospect %s: %v", prospectID, eErr)
		}
	}
	return view, nil
}

// SaveProformaTerms saves the negotiated terms on the prospect's draft lease (creating it on the first
// save) and makes sure a draft proforma version exists. Terms are locked once a version is issued: the
// agent revises first (a new draft version).
func (s *ProspectService) SaveProformaTerms(ctx context.Context, tenantID, prospectID, userID domain.ID, terms CreateLeaseRequest) (*ProformaView, error) {
	if err := s.requireProformaRepo(); err != nil {
		return nil, err
	}
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, prospectID, tenantID)
	if err != nil {
		return nil, fmt.Errorf("prospect not found: %w", err)
	}
	if prospect.Status != rentalDomain.ProspectStatusApproved {
		return nil, domain.NewDomainError(ErrCodeProspectNotApproved, "proforma terms can only be prepared for an approved prospect")
	}
	cur, err := s.proformaRepo.Current(ctx, tenantID, prospectID)
	if err != nil {
		return nil, err
	}
	if cur != nil && cur.IsOpen() && !cur.TermsEditable() || cur != nil && cur.Status == rentalDomain.ProformaStatusAgreed {
		return nil, domain.NewDomainError(rentalDomain.ErrCodeProformaTermsLocked,
			fmt.Sprintf("proforma v%d is %s: revise it to change the terms", cur.Version, cur.Status))
	}

	leaseID, err := s.upsertProformaLease(ctx, prospect, tenantID, userID, terms)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	switch {
	case cur == nil:
		cur = rentalDomain.NewProspectProforma(tenantID, prospectID, leaseID, 1, userID, now)
	case cur.Status == rentalDomain.ProformaStatusDraft:
		cur.LeaseID = leaseID
		cur.UpdatedAt, cur.UpdatedBy = now, &userID
	default: // superseded / expired / withdrawn → next version
		cur = rentalDomain.NewProspectProforma(tenantID, prospectID, leaseID, cur.Version+1, userID, now)
	}
	if err := s.proformaRepo.Save(ctx, cur); err != nil {
		return nil, err
	}
	return s.GetProforma(ctx, tenantID, prospectID)
}

// upsertProformaLease creates the prospect's draft lease on the first save, updates it in place after,
// and replaces it (cancel + create) when the unit changes so the overlap check and the unit
// reservation follow the create path.
func (s *ProspectService) upsertProformaLease(ctx context.Context, prospect *rentalDomain.Prospect, tenantID, userID domain.ID, terms CreateLeaseRequest) (domain.ID, error) {
	if s.leaseService == nil {
		return domain.ID{}, fmt.Errorf("lease service not configured")
	}
	if prospect.LeaseID != nil && !prospect.LeaseID.IsZero() {
		existing, gErr := s.leaseService.GetLease(ctx, *prospect.LeaseID, tenantID)
		sameUnit := gErr == nil && existing != nil && existing.Lease != nil &&
			(terms.UnitID == nil || (existing.Lease.UnitID != nil && *existing.Lease.UnitID == *terms.UnitID))
		if sameUnit {
			if _, err := s.leaseService.UpdateDraftLeaseTerms(ctx, *prospect.LeaseID, terms, tenantID, userID); err != nil {
				return domain.ID{}, err
			}
			return *prospect.LeaseID, nil
		}
		if gErr == nil && existing != nil && existing.Lease != nil && existing.Lease.Status == rentalDomain.LeaseStatusDraft {
			if _, cErr := s.leaseService.CancelLease(ctx, *prospect.LeaseID, CancelLeaseRequest{Reason: "proforma unit changed"}, tenantID, userID); cErr != nil {
				return domain.ID{}, fmt.Errorf("release the previous draft lease: %w", cErr)
			}
		}
	}
	leaseID, err := s.createDraftLeaseForProspect(ctx, prospect, tenantID, userID, &terms)
	if err != nil {
		return domain.ID{}, err
	}
	prospect.LeaseID = &leaseID
	if err := s.prospectRepo.Save(ctx, prospect); err != nil {
		return domain.ID{}, fmt.Errorf("link draft lease to prospect: %w", err)
	}
	return leaseID, nil
}

// ActOnProforma applies a lifecycle action to the current version.
func (s *ProspectService) ActOnProforma(ctx context.Context, tenantID, prospectID, userID domain.ID, req ProformaActionRequest) (*ProformaView, error) {
	if err := s.requireProformaRepo(); err != nil {
		return nil, err
	}
	cur, err := s.proformaRepo.Current(ctx, tenantID, prospectID)
	if err != nil {
		return nil, err
	}
	if cur == nil {
		return nil, domain.NewDomainError(rentalDomain.ErrCodeProformaInvalidTransition, "the prospect has no proforma yet: save the terms first")
	}
	now := time.Now().UTC()
	agreed := false

	switch strings.ToLower(strings.TrimSpace(req.Action)) {
	case ProformaActionIssue:
		snapshot, total, currency, cErr := s.composeProformaSnapshot(ctx, tenantID, cur.LeaseID)
		if cErr != nil {
			return nil, cErr
		}
		if err := cur.Issue(s.proformaValidityDays(ctx, tenantID), snapshot, total, currency, userID, now); err != nil {
			return nil, err
		}
	case ProformaActionAccept:
		eval, aErr := s.EvaluateProformaApproval(ctx, tenantID, cur.LeaseID)
		if aErr != nil {
			return nil, aErr
		}
		if err := cur.Accept(eval.Required, req.Justification, eval.Diff, userID, now); err != nil {
			return nil, err
		}
		agreed = cur.Status == rentalDomain.ProformaStatusAgreed
	case ProformaActionRevise:
		if err := cur.Supersede(userID, now); err != nil {
			return nil, err
		}
		if err := s.proformaRepo.Save(ctx, cur); err != nil {
			return nil, err
		}
		cur = rentalDomain.NewProspectProforma(tenantID, prospectID, cur.LeaseID, cur.Version+1, userID, now)
	case ProformaActionExtend:
		if req.ValidUntil == nil {
			return nil, domain.NewDomainError(rentalDomain.ErrCodeProformaExtendDate, "valid_until is required to extend")
		}
		if err := cur.Extend(req.ValidUntil.UTC(), req.Reason, userID, now); err != nil {
			return nil, err
		}
	case ProformaActionWithdraw:
		if err := cur.Withdraw(userID, now); err != nil {
			return nil, err
		}
	default:
		return nil, domain.NewDomainError(rentalDomain.ErrCodeProformaInvalidTransition, "unknown proforma action "+req.Action)
	}

	if err := s.proformaRepo.Save(ctx, cur); err != nil {
		return nil, err
	}
	if agreed {
		s.onProformaAgreed(ctx, tenantID, prospectID, userID)
	}
	if cur.Status == rentalDomain.ProformaStatusWithdrawn {
		if err := s.releaseProformaLease(ctx, tenantID, cur, userID, "proforma withdrawn"); err != nil {
			return nil, err
		}
	}
	return s.GetProforma(ctx, tenantID, prospectID)
}

// releaseProformaLease ends a negotiation's hold on its unit: the draft lease is cancelled (which frees
// the unit reservation) and unlinked from the prospect, so saving terms again starts a fresh draft lease
// and the next proforma version. A lease that is no longer a draft is left alone.
func (s *ProspectService) releaseProformaLease(ctx context.Context, tenantID domain.ID, p *rentalDomain.ProspectProforma, by domain.ID, reason string) error {
	if s.leaseService != nil && !p.LeaseID.IsZero() {
		existing, err := s.leaseService.GetLease(ctx, p.LeaseID, tenantID)
		if err == nil && existing != nil && existing.Lease != nil && existing.Lease.Status == rentalDomain.LeaseStatusDraft {
			if _, cErr := s.leaseService.CancelLease(ctx, p.LeaseID, CancelLeaseRequest{Reason: reason}, tenantID, by); cErr != nil {
				return fmt.Errorf("cancel draft lease %s: %w", p.LeaseID, cErr)
			}
		}
	}
	prospect, err := s.prospectRepo.GetByIDWithTenant(ctx, p.ProspectID, tenantID)
	if err != nil {
		return fmt.Errorf("prospect not found: %w", err)
	}
	if prospect.LeaseID != nil && *prospect.LeaseID == p.LeaseID {
		prospect.LeaseID = nil
		if err := s.prospectRepo.Save(ctx, prospect); err != nil {
			return fmt.Errorf("unlink draft lease from prospect: %w", err)
		}
	}
	return nil
}

// ProformaExpiryResult counts one tenant's expiry pass.
type ProformaExpiryResult struct {
	Expired int
	Failed  int
}

// ExpireOverdueProformas expires the tenant's issued / pending-approval versions whose validity ended
// (the pending approval leaves the owner's queue) and the unsent drafts left unchanged for as many days,
// and releases each draft lease's unit. Idempotent: an expired version is no longer listed. One failure
// does not stop the others.
func (s *ProspectService) ExpireOverdueProformas(ctx context.Context, tenantID domain.ID, now time.Time) (ProformaExpiryResult, error) {
	var res ProformaExpiryResult
	if err := s.requireProformaRepo(); err != nil {
		return res, err
	}
	idleSince := now.AddDate(0, 0, -s.proformaValidityDays(ctx, tenantID))
	overdue, err := s.proformaRepo.ListOverdue(ctx, tenantID, now, idleSince)
	if err != nil {
		return res, err
	}
	system, _ := domain.ParseID(domain.SystemUserID)
	for _, p := range overdue {
		if !p.Expire(now) && !p.Lapse(idleSince, now) {
			continue
		}
		if err := s.proformaRepo.Save(ctx, p); err != nil {
			res.Failed++
			log.Printf("WARN: expire proforma v%d of prospect %s: %v", p.Version, p.ProspectID, err)
			continue
		}
		if err := s.releaseProformaLease(ctx, tenantID, p, system, "proforma expired"); err != nil {
			res.Failed++
			log.Printf("WARN: release the draft lease of expired proforma v%d (prospect %s): %v", p.Version, p.ProspectID, err)
			continue
		}
		res.Expired++
	}
	return res, nil
}

// EvaluateProformaApproval compares a draft lease's terms with the agency defaults (approval preview for
// the editor, and the authoritative check at accept). No evaluator wired → never required.
func (s *ProspectService) EvaluateProformaApproval(ctx context.Context, tenantID, leaseID domain.ID) (ProformaApprovalEvaluation, error) {
	if s.proformaApproval == nil {
		return ProformaApprovalEvaluation{Mode: "off"}, nil
	}
	eval, err := s.proformaApproval.EvaluateApproval(ctx, tenantID, leaseID)
	if err != nil {
		return ProformaApprovalEvaluation{}, fmt.Errorf("evaluate approval: %w", err)
	}
	return eval, nil
}

// ProformaDecisionRequest is the agency owner's decision on a version waiting for approval.
type ProformaDecisionRequest struct {
	Decision string `json:"decision"` // approved | rejected
	Note     string `json:"note,omitempty"`
}

// DecideProformaApproval records the agency owner's decision on the version waiting for approval:
// approved → agreed (and the proforma PDF); rejected (note required) → superseded, and the next draft
// version opens on the same draft lease for the agent to revise. The caller enforces the permission.
func (s *ProspectService) DecideProformaApproval(ctx context.Context, tenantID, prospectID domain.ID, version int, approverID domain.ID, req ProformaDecisionRequest) (*ProformaView, error) {
	if err := s.requireProformaRepo(); err != nil {
		return nil, err
	}
	cur, err := s.proformaRepo.Current(ctx, tenantID, prospectID)
	if err != nil {
		return nil, err
	}
	if cur == nil || cur.Version != version {
		return nil, domain.NewDomainError(rentalDomain.ErrCodeProformaInvalidTransition,
			fmt.Sprintf("proforma v%d is not the current version", version))
	}
	now := time.Now().UTC()
	switch strings.ToLower(strings.TrimSpace(req.Decision)) {
	case "approved", "approve":
		if err := cur.Approve(req.Note, approverID, now); err != nil {
			return nil, err
		}
		if err := s.proformaRepo.Save(ctx, cur); err != nil {
			return nil, err
		}
		s.onProformaAgreed(ctx, tenantID, prospectID, approverID)
	case "rejected", "reject":
		if err := cur.Reject(req.Note, approverID, now); err != nil {
			return nil, err
		}
		if err := s.proformaRepo.Save(ctx, cur); err != nil {
			return nil, err
		}
		next := rentalDomain.NewProspectProforma(tenantID, prospectID, cur.LeaseID, cur.Version+1, approverID, now)
		if err := s.proformaRepo.Save(ctx, next); err != nil {
			return nil, err
		}
	default:
		return nil, domain.NewDomainError(rentalDomain.ErrCodeProformaInvalidTransition, "decision must be approved or rejected")
	}
	return s.GetProforma(ctx, tenantID, prospectID)
}

func (s *ProspectService) composeProformaSnapshot(ctx context.Context, tenantID, leaseID domain.ID) (json.RawMessage, int64, string, error) {
	if s.proformaComposer == nil {
		return nil, 0, "", fmt.Errorf("proforma composer not configured")
	}
	return s.proformaComposer.ComposeLeaseProforma(ctx, tenantID, leaseID)
}

// onProformaAgreed snapshots the agreed composition and produces the proforma PDF. Best-effort after
// the state is saved: a PDF failure is logged, never undoes the agreement.
func (s *ProspectService) onProformaAgreed(ctx context.Context, tenantID, prospectID, userID domain.ID) {
	if s.proformaDocs == nil {
		return
	}
	// Detached from the request: the agreement is saved, so the PDF must not depend on the client
	// staying connected.
	if err := s.proformaDocs.GenerateAgreedProforma(context.WithoutCancel(ctx), tenantID, prospectID, userID); err != nil {
		log.Printf("WARN: proforma PDF generation failed for prospect %s: %v", prospectID, err)
	}
}

// agreedProformaLease returns the draft lease to finalize at create_lease when the prospect went
// through the proforma flow: the current version must be agreed. ok=false means no proforma exists
// (the legacy create_lease path applies).
func (s *ProspectService) agreedProformaLease(ctx context.Context, prospect *rentalDomain.Prospect, tenantID domain.ID) (leaseID domain.ID, ok bool, err error) {
	if s.proformaRepo == nil {
		return domain.ID{}, false, nil
	}
	cur, err := s.proformaRepo.Current(ctx, tenantID, prospect.ID)
	if err != nil {
		return domain.ID{}, false, err
	}
	if cur == nil {
		return domain.ID{}, false, nil
	}
	if cur.Status != rentalDomain.ProformaStatusAgreed {
		return domain.ID{}, false, domain.NewDomainError(rentalDomain.ErrCodeProformaNotAgreed,
			fmt.Sprintf("proforma v%d is %s: the lease can be created once it is agreed", cur.Version, cur.Status))
	}
	return cur.LeaseID, true, nil
}
