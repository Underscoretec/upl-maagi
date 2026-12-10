// Package statements provides a read-only, party-agnostic view over the
// per-party statement stores (owner payout statements, renter account
// statements). It is a thin aggregation layer — NOT a domain merge: each
// module keeps its own aggregate/snapshot and numbering, and exposes a
// Source adapter that maps into the shared Statement read model.
//
// See docs/proposals/agency/renter-statements-and-document-culture.md §6.
package statements

import "time"

// PartyType identifies whose statement this is.
type PartyType string

const (
	// PartyOwner is a property owner's payout/account statement.
	PartyOwner PartyType = "owner"
	// PartyRenter is a renter's cumulative account statement.
	PartyRenter PartyType = "renter"
)

// IsValid reports whether the party type is one the reader knows.
func (p PartyType) IsValid() bool {
	switch p {
	case PartyOwner, PartyRenter:
		return true
	}
	return false
}

// Normalized status values. The heterogeneous source statuses (the owner
// statement's rich review/finalize/supersede lifecycle; the renter snapshot's
// implicit "issued") are mapped onto this small shared set; the source-specific
// value is preserved in Statement.RawStatus for surfaces that need the detail.
const (
	StatusDraft      = "draft"
	StatusIssued     = "issued"
	StatusSent       = "sent"
	StatusSuperseded = "superseded"
	StatusVoid       = "void"
)

// Statement is the party-agnostic read model for a financial statement.
// Amounts are in minor units (see shared domain Money). JSON is snake_case per
// the API convention.
type Statement struct {
	ID              string     `json:"id"`
	StatementNumber string     `json:"statement_number"`
	PartyType       PartyType  `json:"party_type"`
	PartyID         string     `json:"party_id"`
	PartyName       string     `json:"party_name"`
	Salutation      string     `json:"salutation,omitempty"` // the party's title code when a person (renter lists); omitted when none
	PartyCode       string     `json:"party_code,omitempty"` // the party's human-facing code (e.g. renter_code); FE prefers this over PartyName's generic label where available
	PeriodStart     *time.Time `json:"period_start,omitempty"`
	PeriodEnd       *time.Time `json:"period_end,omitempty"`
	Status          string     `json:"status"`               // normalized (see Status* constants)
	RawStatus       string     `json:"raw_status,omitempty"` // source-specific status
	AmountDue       int64      `json:"amount_due"`           // minor units
	Currency        string     `json:"currency"`
	DocumentID      string     `json:"document_id,omitempty"`
	HasPDF          bool       `json:"has_pdf"`
}

// Page is a paginated statement listing.
type Page struct {
	Statements []Statement `json:"statements"`
	TotalCount int64       `json:"total_count"`
}
