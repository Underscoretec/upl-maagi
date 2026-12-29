package domain

import (
	"sort"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// withholding_proof.go — proof of renter withholding (property tax redesign §6.2 part 5). A renter who
// withholds the owner's tax instalment from the rent pays the tax authority itself and gives the agency
// the documents the country pack lists (payment receipt, withholding certificate) once per owner
// instalment period. A proof request groups the withheld rent invoices of one lease and owner due by
// the same instalment date.

// WithholdingProofStatus is the state of a proof request.
type WithholdingProofStatus string

const (
	// WithholdingProofExpected: no document yet.
	WithholdingProofExpected WithholdingProofStatus = "expected"
	// WithholdingProofPartial: some of the required documents.
	WithholdingProofPartial WithholdingProofStatus = "partial"
	// WithholdingProofReceived: every required document, not checked yet.
	WithholdingProofReceived WithholdingProofStatus = "received"
	// WithholdingProofVerified: the agency checked the amounts and references.
	WithholdingProofVerified WithholdingProofStatus = "verified"
	// WithholdingProofRequested: the due date passed without every document and the official request
	// was sent (WH-d).
	WithholdingProofRequested WithholdingProofStatus = "requested"
	// WithholdingProofCredited: the verified withholding became a credit on the owner's tax file (WH-d).
	WithholdingProofCredited WithholdingProofStatus = "credited"
)

// Error codes of withholding proofs.
const (
	ErrCodeWithholdingProofNotFound      = "tax.withholding_proof.not_found"
	ErrCodeWithholdingProofUnknownCode   = "tax.withholding_proof.unknown_proof_code"
	ErrCodeWithholdingProofIncomplete    = "tax.withholding_proof.incomplete"
	ErrCodeWithholdingProofLocked        = "tax.withholding_proof.locked"
	ErrCodeWithholdingProofNoInstalments = "tax.withholding_proof.no_instalment_dates"
)

// WithheldRent is one rent invoice on which the renter withheld (read from its rent_withholding lines).
type WithheldRent struct {
	InvoiceID     domain.ID
	InvoiceNumber string
	LeaseID       domain.ID
	RenterID      *domain.ID
	PropertyID    *domain.ID
	OwnerID       domain.ID
	OwnerType     string
	TaxpayerType  TaxpayerType
	PeriodStart   time.Time
	PeriodEnd     time.Time
	Amount        int64 // positive, minor units
	Currency      string
	// Names for display.
	LeaseNumber  string
	RenterName   string
	OwnerName    string
	PropertyName string
	// RenterTaxNumber is the renter's tax number (Côte d'Ivoire: the NCC, carried by the tax authority
	// receipt); empty when the agency has not recorded it.
	RenterTaxNumber string
}

// WithholdingProofDocument is a file given as proof, tagged with the proof code it answers.
type WithholdingProofDocument struct {
	ID           domain.ID
	TenantID     domain.ID
	ProofID      domain.ID
	ProofCode    string
	FileID       domain.ID
	Reference    string
	Amount       *int64
	DocumentDate *time.Time
	UploadedBy   domain.ID
	CreatedAt    time.Time
}

// WithholdingProof is a proof request: the withheld rent of one lease and owner due by one instalment date.
type WithholdingProof struct {
	ID           domain.ID
	TenantID     domain.ID
	LeaseID      domain.ID
	OwnerID      domain.ID
	RenterID     *domain.ID
	PropertyID   *domain.ID
	DueDate      time.Time
	PeriodFrom   time.Time
	PeriodTo     time.Time
	Amount       int64
	Currency     string
	InvoiceCount int
	Status       WithholdingProofStatus
	VerifiedAt   *time.Time
	VerifiedBy   *domain.ID
	RequestedAt  *time.Time
	Notes        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Documents    []WithholdingProofDocument
}

// Locked reports whether the proof request no longer changes with documents (verified or credited).
func (p *WithholdingProof) Locked() bool {
	return p.Status == WithholdingProofVerified || p.Status == WithholdingProofCredited
}

// RefreshStatus sets the status from the documents: every required proof code present is received,
// some is partial, none is expected (or requested once the official request went out). A verified or
// credited request keeps its status.
func (p *WithholdingProof) RefreshStatus(required []string) {
	if p.Locked() {
		return
	}
	have := map[string]bool{}
	for _, d := range p.Documents {
		have[d.ProofCode] = true
	}
	n := 0
	for _, code := range required {
		if have[code] {
			n++
		}
	}
	switch {
	case len(required) > 0 && n == len(required):
		p.Status = WithholdingProofReceived
	case n > 0:
		p.Status = WithholdingProofPartial
	case p.RequestedAt != nil:
		p.Status = WithholdingProofRequested
	default:
		p.Status = WithholdingProofExpected
	}
}

// Verify records that the agency checked the documents. Every required document must be there.
func (p *WithholdingProof) Verify(required []string, by domain.ID, at time.Time) error {
	if p.Locked() {
		return NewFiscalError(ErrCodeWithholdingProofLocked, "the proof is already verified")
	}
	p.RefreshStatus(required)
	if p.Status != WithholdingProofReceived {
		return NewFiscalError(ErrCodeWithholdingProofIncomplete, "every required document is needed before verifying")
	}
	p.Status = WithholdingProofVerified
	at = at.UTC()
	p.VerifiedAt, p.VerifiedBy = &at, &by
	return nil
}

// RequiredProofCodes returns the proof codes of a rule (nil without a rule).
func (r *RentWithholdingRule) RequiredProofCodes() []string {
	if r == nil {
		return nil
	}
	out := make([]string, 0, len(r.Proofs))
	for _, p := range r.Proofs {
		out = append(out, p.Code)
	}
	return out
}

// HasProofCode reports whether a proof code is one of the rule's.
func (r *RentWithholdingRule) HasProofCode(code string) bool {
	return r != nil && containsString(r.RequiredProofCodes(), strings.TrimSpace(code))
}

// WithholdingProofDueDate returns the owner instalment date by which the proof for a withheld rent
// period is due: the first instalment date of the owner's instalment category on or after the day the
// renter must have paid the tax authority (the remittance day of the month after the period). ruleSet
// gives the rule set of a fiscal year (nil when the country has none that year).
func WithholdingProofDueDate(ruleSet func(year int) *RuleSet, taxpayerType TaxpayerType, ownerType string, periodEnd time.Time) (time.Time, error) {
	end := time.Date(periodEnd.Year(), periodEnd.Month(), periodEnd.Day(), 0, 0, 0, 0, time.UTC)
	for year := end.Year(); year <= end.Year()+2; year++ {
		rs := ruleSet(year)
		if rs == nil {
			continue
		}
		day := rs.Calendar.WithholdingRemittanceDayOfMonth
		if day <= 0 {
			day = 1
		}
		remit := time.Date(end.Year(), end.Month()+1, day, 0, 0, 0, 0, time.UTC)
		category := taxpayerType
		if category == TaxpayerTypeUnknown {
			category = rs.TaxpayerCategories.DefaultFor(ownerType)
		}
		instalment, ok := rs.TaxpayerCategories.InstalmentCategoryFor(category)
		if !ok {
			return time.Time{}, NewFiscalError(ErrCodeTaxpayerTypeRequired, "the owner's taxpayer category is needed for the proof due date")
		}
		var dates []time.Time
		for _, sp := range rs.Calendar.InstalmentSplits {
			if sp.TaxpayerCategory != instalment {
				continue
			}
			for _, d := range sp.Dates {
				if t, err := time.Parse("2006-01-02", d); err == nil {
					dates = append(dates, t)
				}
			}
		}
		sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
		for _, d := range dates {
			if !d.Before(remit) {
				return d, nil
			}
		}
	}
	return time.Time{}, NewFiscalError(ErrCodeWithholdingProofNoInstalments, "no owner instalment date after the withholding")
}

// WithholdingProofKey identifies a proof request.
type WithholdingProofKey struct {
	LeaseID domain.ID
	OwnerID domain.ID
	DueDate time.Time
}

// GroupWithheldRent groups withheld rent invoices into proof requests by lease, owner and due date. Rows
// whose due date cannot be worked out are returned apart with the error, so one owner without a category
// does not hold up the others.
func GroupWithheldRent(rows []WithheldRent, due func(WithheldRent) (time.Time, error)) (map[WithholdingProofKey]*WithholdingProof, map[domain.ID]error) {
	out := map[WithholdingProofKey]*WithholdingProof{}
	failed := map[domain.ID]error{}
	for _, r := range rows {
		d, err := due(r)
		if err != nil {
			failed[r.InvoiceID] = err
			continue
		}
		k := WithholdingProofKey{LeaseID: r.LeaseID, OwnerID: r.OwnerID, DueDate: d}
		p, ok := out[k]
		if !ok {
			p = &WithholdingProof{LeaseID: r.LeaseID, OwnerID: r.OwnerID, RenterID: r.RenterID, PropertyID: r.PropertyID,
				DueDate: d, PeriodFrom: r.PeriodStart, PeriodTo: r.PeriodEnd, Currency: r.Currency, Status: WithholdingProofExpected}
			out[k] = p
		}
		p.Amount += r.Amount
		p.InvoiceCount++
		if r.PeriodStart.Before(p.PeriodFrom) {
			p.PeriodFrom = r.PeriodStart
		}
		if r.PeriodEnd.After(p.PeriodTo) {
			p.PeriodTo = r.PeriodEnd
		}
	}
	return out, failed
}

// ErrCodeWithholdingProofNothingToRequest: the proof is in (received, verified or credited); no request.
const ErrCodeWithholdingProofNothingToRequest = "tax.withholding_proof.nothing_to_request"

// ErrCodeWithholdingProofRequestNotSent: no channel could deliver the request (no address, or every send failed).
const ErrCodeWithholdingProofRequestNotSent = "tax.withholding_proof.request_not_sent"

// WithholdingProofRequest is one message of an official request for missing proof.
type WithholdingProofRequest struct {
	ID        domain.ID
	TenantID  domain.ID
	ProofID   domain.ID
	Channel   string // email | sms | whatsapp
	SentTo    string
	Text      string
	Failed    bool
	Error     string
	Manual    bool
	SentBy    *domain.ID
	CreatedAt time.Time
}

// NeedsRequest reports whether the official request is due on a day: the due date passed, documents are
// still missing and no request went out yet.
func (p *WithholdingProof) NeedsRequest(today time.Time) bool {
	t := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return p.RequestedAt == nil && p.DueDate.Before(t) &&
		(p.Status == WithholdingProofExpected || p.Status == WithholdingProofPartial)
}
