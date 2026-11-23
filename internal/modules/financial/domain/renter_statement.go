package domain

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// StatementOpenInvoice is one still-open invoice captured in a statement's
// issue-time snapshot: the itemised breakdown behind the arrears total. Snapshot
// values are frozen at issue — later payments change the live invoice, never the
// statement. Outstanding is minor units.
type StatementOpenInvoice struct {
	InvoiceID     sharedDomain.ID `json:"invoice_id"`
	InvoiceNumber string          `json:"invoice_number"`
	PeriodStart   time.Time       `json:"period_start"`
	Outstanding   int64           `json:"outstanding"`
}

// StatementOpenInvoices is the JSONB-serialized snapshot slice.
type StatementOpenInvoices []StatementOpenInvoice

// Value implements driver.Valuer for JSONB storage.
func (s StatementOpenInvoices) Value() (driver.Value, error) {
	if len(s) == 0 {
		return "[]", nil
	}
	return json.Marshal(s)
}

// Scan implements sql.Scanner for JSONB retrieval.
func (s *StatementOpenInvoices) Scan(value interface{}) error {
	if value == nil {
		*s = StatementOpenInvoices{}
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into StatementOpenInvoices", value)
	}
	return json.Unmarshal(bytes, s)
}

// RenterStatement is an issued, officially-numbered renter account statement
// (avis d'échéance). Unlike an invoice (one period's charge), it composes the
// current charge with carried arrears into a "total to pay now" and carries its
// OWN gap-free number (numbering.DocumentTypeStatement), distinct from any
// invoice number. It is persisted (not re-rendered) so the number is stable and
// the document reproducible: CurrentCharge/ArrearsTotal/TotalDue and OpenInvoices
// are frozen at issue time. The invoice number remains the money-correlation key;
// StatementNumber is official reference only. See proposal 22 §6.
type RenterStatement struct {
	sharedDomain.BaseEntity

	StatementNumber string                `json:"statement_number"`
	LeaseID         sharedDomain.ID       `json:"lease_id"`
	ClientID        sharedDomain.ID       `json:"client_id"` // the renter
	AsOfDate        time.Time             `json:"as_of_date"`
	PeriodStart     *time.Time            `json:"period_start,omitempty"`
	PeriodEnd       *time.Time            `json:"period_end,omitempty"`
	CurrentCharge   sharedDomain.Money    `json:"current_charge"`
	ArrearsTotal    sharedDomain.Money    `json:"arrears_total"`
	TotalDue        sharedDomain.Money    `json:"total_due"`
	OpenInvoices    StatementOpenInvoices `json:"open_invoices"`
}

// TableName pins the schema-qualified table.
func (RenterStatement) TableName() string { return "financial.renter_statements" }

// RenterStatementFilter narrows RenterStatementRepository.ListForTenant.
// RenterID and LeaseID are optional equality filters (nil = no filter).
// LatestPerLease collapses the result to one row per lease — the most recent
// period's statement — which is the agency Statements list's default view.
type RenterStatementFilter struct {
	RenterID       *sharedDomain.ID
	LeaseID        *sharedDomain.ID
	LatestPerLease bool
}

// RenterStatementRepository reads issued renter statements. StatementNumber is
// gap-free and unique per tenant; the write path (persist inside the same
// transaction that reserved the number via StatementNumberer.Next, so a
// rollback releases the reserved sequence value) lives on the pgx write path
// (RenterStatementIssuer's StatementPgxWriter.CreateOnTx — see
// renter_statement_issuer.go), not on this interface. A bare, non-tx Create
// used to live here too, but it had no caller (Phase B, Bundle 4 cleanup) and
// was removed.
type RenterStatementRepository interface {
	FindByID(ctx context.Context, id, tenantID sharedDomain.ID) (*RenterStatement, error)
	FindByLease(ctx context.Context, leaseID, tenantID sharedDomain.ID) ([]*RenterStatement, error)
	// FindByLeasePeriod returns the statement issued for a lease's billing period
	// (matched on the period_start month), or (nil, nil) when none has been
	// issued. It is both the issuer's idempotency probe (one statement per lease
	// per period — regenerating never mints a second number) and the avis
	// renderer's lookup for the number to display.
	FindByLeasePeriod(ctx context.Context, leaseID, tenantID sharedDomain.ID, periodStart time.Time) (*RenterStatement, error)
	// ListForTenant lists a tenant's issued statements, newest period first,
	// with optional renter/lease filters (see RenterStatementFilter). Backs the
	// agency Statements UI's list view.
	ListForTenant(ctx context.Context, tenantID sharedDomain.ID, filter RenterStatementFilter, limit, offset int) ([]*RenterStatement, int64, error)
	// CountForPeriod counts statements issued with as_of_date in [from, to) —
	// the Financial Control Center's "statements status" renter_total
	// (Increment 2, docs/proposals/agency/finance-control-center-and-clearance.md
	// §4). No delivery-status signal exists for renter statements yet (no
	// status column on financial.renter_statements, no documents-module
	// delivery tracking), so this is the only renter-side count the Control
	// Center surfaces this increment.
	CountForPeriod(ctx context.Context, tenantID sharedDomain.ID, from, to time.Time) (int64, error)
}
