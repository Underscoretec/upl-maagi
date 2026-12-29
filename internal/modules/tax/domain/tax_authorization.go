package domain

import (
	"sort"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// tax_authorization.go — the owner's tax authorization (property tax redesign P0.5b2): the owner authorizes the agency
// to obtain tax documents from the tax authority on their behalf, for the document kinds ticked. The owner approves it
// either by signing the engagement contract that carries the clause (the agency records it) or in the owner portal.
// One live (proposed or approved) authorization per taxpayer.

// Authorization sources and statuses.
const (
	AuthorizationFromContract    = "contract"
	AuthorizationFromOwnerPortal = "owner_portal"

	AuthorizationProposed = "proposed"
	AuthorizationApproved = "approved"
	AuthorizationRevoked  = "revoked"
)

// Error codes of authorizations.
const (
	ErrCodeAuthorizationNotFound     = "tax.authorization.not_found"
	ErrCodeAuthorizationInvalidKinds = "tax.authorization.invalid_kinds"
	ErrCodeAuthorizationExists       = "tax.authorization.exists"
	ErrCodeAuthorizationNotProposed  = "tax.authorization.not_proposed"
	ErrCodeAuthorizationRevoked      = "tax.authorization.revoked"
	ErrCodeAuthorizationInvalidDates = "tax.authorization.invalid_dates"
	// ErrCodeDocumentAuthorizationRequired: asking the tax office needs a valid authorization covering the documents.
	ErrCodeDocumentAuthorizationRequired = "tax.document.authorization_required"
)

// AuthorizableKinds are the document kinds an authorization can cover.
var AuthorizableKinds = []string{DocumentNotice, DocumentStatement, DocumentReceipt, DocumentCertificate}

// TaxAuthorization is an owner's authorization for one taxpayer profile.
type TaxAuthorization struct {
	ID                domain.ID
	TenantID          domain.ID
	TaxpayerProfileID domain.ID
	OwnerID           domain.ID
	Kinds             []string
	Source            string
	Status            string
	EngagementID      *domain.ID
	ContractSignedOn  *time.Time
	ValidFrom         time.Time
	ValidTo           *time.Time
	FileID            *domain.ID
	ApprovedAt        *time.Time
	ApprovedBy        *domain.ID
	ApprovedFrom      string
	RevokedAt         *time.Time
	RevokedBy         *domain.ID
	CreatedBy         domain.ID
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// NormalizeAuthorizationKinds checks and sorts the kinds (at least one, all known, no repeats).
func NormalizeAuthorizationKinds(kinds []string) ([]string, error) {
	known := map[string]bool{}
	for _, k := range AuthorizableKinds {
		known[k] = true
	}
	seen := map[string]bool{}
	out := []string{}
	for _, k := range kinds {
		k = strings.ToLower(strings.TrimSpace(k))
		if !known[k] {
			return nil, NewFiscalError(ErrCodeAuthorizationInvalidKinds, "unknown document kind").WithData("kind", k)
		}
		if !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	if len(out) == 0 {
		return nil, NewFiscalError(ErrCodeAuthorizationInvalidKinds, "tick at least one document kind")
	}
	sort.Strings(out)
	return out, nil
}

// Live reports whether the authorization is proposed or approved.
func (a *TaxAuthorization) Live() bool {
	return a != nil && (a.Status == AuthorizationProposed || a.Status == AuthorizationApproved)
}

// Covers reports whether the authorization lets the agency obtain a document of this kind on a day.
func (a *TaxAuthorization) Covers(kind string, day time.Time) bool {
	if a == nil || a.Status != AuthorizationApproved {
		return false
	}
	d := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, time.UTC)
	if d.Before(a.ValidFrom) || (a.ValidTo != nil && d.After(*a.ValidTo)) {
		return false
	}
	for _, k := range a.Kinds {
		if k == kind {
			return true
		}
	}
	return false
}

// Approve records the owner's approval in the portal.
func (a *TaxAuthorization) Approve(by domain.ID, from string, at time.Time) error {
	if a.Status != AuthorizationProposed {
		return NewFiscalError(ErrCodeAuthorizationNotProposed, "only a proposed authorization can be approved")
	}
	at = at.UTC()
	a.Status, a.ApprovedAt, a.ApprovedBy, a.ApprovedFrom, a.UpdatedAt = AuthorizationApproved, &at, &by, strings.TrimSpace(from), at
	return nil
}

// Revoke ends the authorization (by the agency, or by the owner in the portal).
func (a *TaxAuthorization) Revoke(by domain.ID, at time.Time) error {
	if a.Status == AuthorizationRevoked {
		return NewFiscalError(ErrCodeAuthorizationRevoked, "the authorization is already revoked")
	}
	at = at.UTC()
	a.Status, a.RevokedAt, a.RevokedBy, a.UpdatedAt = AuthorizationRevoked, &at, &by, at
	return nil
}
