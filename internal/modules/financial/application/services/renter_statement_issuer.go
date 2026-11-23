package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// OpenInvoiceLine is one still-open prior invoice that composes a lease's
// arrears at issue time. It mirrors repositories.OpenInvoiceRef but is declared
// in the application layer so the issuer depends on a port, not on the
// infrastructure package (a bootstrap adapter converts between the two).
type OpenInvoiceLine struct {
	InvoiceID     sharedDomain.ID
	InvoiceNumber string
	PeriodStart   time.Time
	Outstanding   int64
}

// StatementOpenInvoicesReader returns the individual still-open invoices behind a
// lease's arrears before a cut-off (the itemised drill-down the statement
// snapshots). Implemented by an adapter over InvoiceRepository.OpenInvoicesForLeaseBefore.
type StatementOpenInvoicesReader interface {
	OpenInvoicesForLeaseBefore(ctx context.Context, leaseID, tenantID sharedDomain.ID, before time.Time) ([]OpenInvoiceLine, error)
}

// RenterStatementIssuer issues the official, numbered renter account statement
// (avis d'échéance) for a newly-created period invoice — the "at period invoice
// creation" trigger (proposal 22 §6). It is a sibling of InvoiceLedgerPoster:
// invoked from an invoice.created subscriber, it mirrors that poster's gating so
// the two stay in lockstep.
//
// Gating (same shape as InvoiceLedgerPoster.PostCharge):
//   - `enabled` gates everything (default OFF via IsInvoiceGenerationEnabled) —
//     dormant by default so nothing is issued until the invoice-first flag is on.
//   - Per-lease exclusivity: only issues when the resolved renter account's
//     BillingMode is "invoice"; a "schedule" account is not on the invoice-first
//     model. This also naturally excludes the legacy importer, which upserts
//     schedule-mode invoices and does not create invoice-mode accounts.
//   - Skips opening-balance invoices: the arrears seed is itself carried arrears,
//     not a period charge that warrants its own statement.
//   - Idempotent per (lease, period month) via FindByLeasePeriod — redelivery of
//     invoice.created, or a second invoice in the same period, never mints a
//     second number.
//
// Best-effort: resolution/gating misses log a warning and return nil (skip,
// don't crash the event handler); only a genuine numbering/persist failure
// returns an error, so the at-least-once handler retries it.
type RenterStatementIssuer struct {
	invoices   domain.InvoiceRepository
	accounts   domain.RenterAccountRepository
	openReader StatementOpenInvoicesReader
	numberer   *StatementNumberer
	enabled    func() bool
	logger     sharedDomain.Logger

	// sqlc pilot WRITE path (Track C — C-writes). Set together via WithSQLCPilot;
	// wired everywhere the pilot pool is open (Phase 0 — §5.5a: the pgx write path
	// is mandatory; the GORM write path was retired). The issuer holds a
	// driver-agnostic TxManager (no pgx type in its fields), and the atomic mutation
	// (probe + number reservation + persist) runs on ONE TxManager.WithinTenantTx.
	tx        persistence.TxManager
	pgxWriter StatementPgxWriter
}

// StatementPgxWriter is the write-path capability the issuer uses when the sqlc
// financial pilot is on: the idempotency probe and the persist. Both are ctx-only
// — each enlists in the transaction carried by ctx (opened by
// TxManager.WithinTenantTx) so they commit or roll back together with the number
// reservation on ONE transaction. Implemented structurally by the sqlc
// renter-statement repository (repositories.RenterStatementRepository). It is
// deliberately narrow and carries no driver type, so the issuer imports neither
// gorm nor pgx.
//
// FindByLeasePeriodCtx (not FindByLeasePeriod) names the probe because the repo
// already implements the domain interface's 4-arg FindByLeasePeriod (a GORM read)
// and Go cannot overload a method name by arity.
type StatementPgxWriter interface {
	FindByLeasePeriodCtx(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (*domain.RenterStatement, error)
	Create(ctx context.Context, statement *domain.RenterStatement) error
}

// NewRenterStatementIssuer wires the issuer.
func NewRenterStatementIssuer(
	invoices domain.InvoiceRepository,
	accounts domain.RenterAccountRepository,
	openReader StatementOpenInvoicesReader,
	numberer *StatementNumberer,
	enabled func() bool,
	logger sharedDomain.Logger,
) *RenterStatementIssuer {
	return &RenterStatementIssuer{
		invoices:   invoices,
		accounts:   accounts,
		openReader: openReader,
		numberer:   numberer,
		enabled:    enabled,
		logger:     logger,
	}
}

// WithSQLCPilot wires the sqlc pilot WRITE path: the driver-agnostic TxManager and
// the ctx-only statement writer. IssueForInvoice performs the atomic mutation
// (idempotency probe + number reservation + persist) on ONE
// TxManager.WithinTenantTx. Returns the receiver for chaining. The TxManager and
// writer are required in every runtime that issues statements (Phase 0 — §5.5a;
// the GORM write path was retired).
func (i *RenterStatementIssuer) WithSQLCPilot(tx persistence.TxManager, writer StatementPgxWriter) *RenterStatementIssuer {
	i.tx = tx
	i.pgxWriter = writer
	return i
}

func (i *RenterStatementIssuer) warn(msg string, fields ...sharedDomain.Field) {
	if i.logger != nil {
		i.logger.Warn(msg, fields...)
	}
}

func (i *RenterStatementIssuer) info(msg string, fields ...sharedDomain.Field) {
	if i.logger != nil {
		i.logger.Info(msg, fields...)
	}
}

func (i *RenterStatementIssuer) isFlagEnabled() bool {
	return i.enabled != nil && i.enabled()
}

// IssueForInvoice issues (or, if already issued, reuses) the renter statement for
// the invoice's billing period. No-op (nil) when the flag is off, the invoice is
// not an invoice-first lease charge, it is an opening-balance seed, or a
// statement already exists for the period.
func (i *RenterStatementIssuer) IssueForInvoice(ctx context.Context, invoiceID, tenantID, issuedBy sharedDomain.ID) error {
	if !i.isFlagEnabled() {
		return nil
	}

	invoice, err := i.invoices.GetByID(ctx, invoiceID)
	if err != nil {
		i.warn("statement issuance: could not load invoice, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	if invoice.TenantID != tenantID {
		i.warn("statement issuance: invoice tenant mismatch, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()})
		return nil
	}

	// Opening-balance invoices are the carried-arrears seed, not a period charge —
	// they must not get their own statement (they surface as an arrears line on
	// the first real period's statement instead).
	if invoice.BillingRole == domain.BillingRoleOpeningBalance {
		return nil
	}

	// Must be lease-linked and carry a billing period to anchor the statement.
	leaseID := invoice.LeaseID
	if leaseID == nil || leaseID.IsEmpty() {
		leaseID = invoice.ContractID
	}
	if leaseID == nil || leaseID.IsEmpty() {
		return nil // client-only invoice — no lease statement
	}
	if invoice.PeriodStart == nil {
		i.warn("statement issuance: invoice has no period_start, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()})
		return nil
	}
	periodStart := *invoice.PeriodStart

	// Per-lease exclusivity: only invoice-first leases get statements.
	account, ok := i.resolveRenterAccount(ctx, invoice, tenantID)
	if !ok {
		i.warn("statement issuance: could not resolve renter account, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
			sharedDomain.Field{Key: "client_id", Value: invoice.ClientID.String()})
		return nil
	}
	if account.BillingMode != domain.BillingModeInvoice {
		i.info("statement issuance: account is schedule-mode, skipping",
			sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
			sharedDomain.Field{Key: "billing_mode", Value: string(account.BillingMode)})
		return nil
	}

	// The atomic mutation set is: idempotency probe + gap-free number reservation
	// + persist runs on ONE pgx transaction (Phase 0 — §5.5a; the GORM write path
	// was retired). The gather-reads (arrears snapshot) stay on GORM — see
	// gatherStatement.
	return i.issueOnPgxTx(ctx, invoice, invoiceID, *leaseID, tenantID, issuedBy, periodStart)
}

// issueOnPgxTx is the driver-agnostic WRITE path. The gather-reads (arrears
// snapshot) and the renter-code resolution run FIRST, in the handler's GORM RLS
// context / as plain reads. Then the atomic mutation set — idempotency probe,
// gap-free number reservation, and persist — runs inside ONE
// TxManager.WithinTenantTx (its own RLS context): they commit together, and on any
// error the tx rolls back, releasing the reserved number (gap-free). The writer
// and numberer resolve the transaction from ctx, so the issuer holds no driver
// type. There is only one write, so there is no cross-tx atomicity concern between
// the gather-reads and the mutation.
func (i *RenterStatementIssuer) issueOnPgxTx(ctx context.Context, invoice *domain.Invoice, invoiceID, leaseID, tenantID, issuedBy sharedDomain.ID, periodStart time.Time) error {
	// Gather-reads stay on GORM (the arrears snapshot); they are not migrated.
	statement, err := i.gatherStatement(ctx, invoice, leaseID, tenantID, issuedBy)
	if err != nil {
		return err
	}

	// The renter code is a READ — resolve it BEFORE opening the write tx so only
	// the scheme read + counter reservation happen in-tx.
	renterCode := i.numberer.ResolveRenterCode(ctx, tenantID, invoice.ClientID)

	return i.tx.WithinTenantTx(ctx, tenantID.String(),
		func(ctx context.Context) error {
			// Idempotency probe on the SAME tx (from ctx) that reserves + persists.
			existing, err := i.pgxWriter.FindByLeasePeriodCtx(ctx, leaseID, periodStart)
			if err != nil {
				return fmt.Errorf("statement issuance: idempotency probe for invoice %s: %w", invoiceID, err)
			}
			if existing != nil {
				return nil // already issued — idempotent no-op (commit clean, nothing written)
			}

			number, err := i.numberer.Next(ctx, tenantID, renterCode)
			if err != nil {
				return fmt.Errorf("statement issuance: reserve number for invoice %s: %w", invoiceID, err)
			}
			statement.StatementNumber = number

			if err := i.pgxWriter.Create(ctx, statement); err != nil {
				return fmt.Errorf("statement issuance: persist statement for invoice %s: %w", invoiceID, err)
			}

			i.logIssued(number, invoiceID, leaseID, statement)
			return nil
		})
}

// gatherStatement performs the gather-reads (the still-open prior invoices behind
// the arrears total) and builds the statement entity WITHOUT a number — the
// number is reserved later, inside the write transaction. These reads run in the
// handler's GORM RLS context in both write paths (they are not migrated to sqlc).
// Current charge = this invoice's own total; arrears = the itemised still-open
// prior invoices (period_start strictly before this period).
func (i *RenterStatementIssuer) gatherStatement(ctx context.Context, invoice *domain.Invoice, leaseID, tenantID, issuedBy sharedDomain.ID) (*domain.RenterStatement, error) {
	currency := invoice.TotalAmount.Currency
	open, err := i.openReader.OpenInvoicesForLeaseBefore(ctx, leaseID, tenantID, *invoice.PeriodStart)
	if err != nil {
		return nil, fmt.Errorf("statement issuance: read open invoices for lease %s: %w", leaseID, err)
	}
	snapshot := make(domain.StatementOpenInvoices, 0, len(open))
	var arrears int64
	for _, o := range open {
		arrears += o.Outstanding
		snapshot = append(snapshot, domain.StatementOpenInvoice{
			InvoiceID:     o.InvoiceID,
			InvoiceNumber: o.InvoiceNumber,
			PeriodStart:   o.PeriodStart,
			Outstanding:   o.Outstanding,
		})
	}
	currentCharge := invoice.TotalAmount.Amount
	totalDue := currentCharge + arrears

	return &domain.RenterStatement{
		BaseEntity:    sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, issuedBy),
		LeaseID:       leaseID,
		ClientID:      invoice.ClientID,
		AsOfDate:      invoice.IssueDate,
		PeriodStart:   invoice.PeriodStart,
		PeriodEnd:     invoice.PeriodEnd,
		CurrentCharge: sharedDomain.Money{Amount: currentCharge, Currency: currency},
		ArrearsTotal:  sharedDomain.Money{Amount: arrears, Currency: currency},
		TotalDue:      sharedDomain.Money{Amount: totalDue, Currency: currency},
		OpenInvoices:  snapshot,
	}, nil
}

// logIssued emits the "issued renter statement" info log, shared by both write
// paths so the observable output is identical regardless of the driver.
func (i *RenterStatementIssuer) logIssued(number string, invoiceID, leaseID sharedDomain.ID, statement *domain.RenterStatement) {
	i.info("issued renter statement",
		sharedDomain.Field{Key: "statement_number", Value: number},
		sharedDomain.Field{Key: "invoice_id", Value: invoiceID.String()},
		sharedDomain.Field{Key: "lease_id", Value: leaseID.String()},
		sharedDomain.Field{Key: "arrears", Value: statement.ArrearsTotal.Amount},
		sharedDomain.Field{Key: "total_due", Value: statement.TotalDue.Amount})
}

// resolveRenterAccount maps an invoice to its renter account by lease, then
// contract, then renter id — the same resolution order as InvoiceLedgerPoster.
func (i *RenterStatementIssuer) resolveRenterAccount(ctx context.Context, invoice *domain.Invoice, tenantID sharedDomain.ID) (*domain.RenterAccount, bool) {
	if invoice.LeaseID != nil {
		if account, err := i.accounts.GetByLeaseID(ctx, *invoice.LeaseID, tenantID); err == nil && account != nil {
			return account, true
		}
	}
	if invoice.ContractID != nil {
		if account, err := i.accounts.GetByLeaseID(ctx, *invoice.ContractID, tenantID); err == nil && account != nil {
			return account, true
		}
	}
	if !invoice.ClientID.IsEmpty() {
		if account, err := i.accounts.GetByRenterID(ctx, invoice.ClientID, tenantID); err == nil && account != nil {
			return account, true
		}
	}
	return nil, false
}
