package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// RecurringInvoicePgxWriter is the CTX-ONLY port the rolling generator's write
// path needs: the idempotency probe + the invoice insert, both resolving the
// active transaction from ctx (set by TxManager.WithinTenantTx) so the probe, the
// numbering reservation, the insert, and the invoice.created emission commit (or
// roll back) together on ONE transaction — no driver type in the signature.
// Satisfied structurally by the concrete *repositories.InvoiceRepository; kept in
// services (not repositories) so this package has no import cycle.
type RecurringInvoicePgxWriter interface {
	RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error)
	CreateInvoice(ctx context.Context, invoice *domain.Invoice) error
}

// RecurringInvoiceStore is the narrow port the rolling generator needs: a
// per-role idempotency check + persistence. Satisfied by
// *repositories.InvoiceRepository.
type RecurringInvoiceStore interface {
	// RecurringInvoiceExists reports whether a recurring invoice already exists
	// for this lease + period (the (lease_id, billing_role=recurring,
	// period_start) key). The DB unique index uq_invoice_lease_role_period is
	// the race-proof backstop; this check is the fast path.
	RecurringInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error)
	Create(ctx context.Context, invoice *domain.Invoice) error
}

// recurringChargePoster posts the renter-AR charge leg for a freshly generated
// invoice SYNCHRONOUSLY, inside the generate transaction (#498 Option B) — so the
// charge can never be lost to the async bus. Satisfied by *InvoiceLedgerPoster
// (PostChargeForInvoice): idempotent (ExistsBySource), flag-gated, enlists in the
// ambient tx from ctx, and takes the in-hand aggregate (no read-after-write).
type recurringChargePoster interface {
	PostChargeForInvoice(ctx context.Context, invoice *domain.Invoice, tenantID, postedBy sharedDomain.ID) error
}

// GenerateRecurringInvoiceInput is one recurring period to bill: the rent for a
// single lease period. The sweeper computes the (period, due date) from the
// lease plan (rental.EffectiveSchedule) and the generator turns it into an
// issued recurring invoice.
type GenerateRecurringInvoiceInput struct {
	TenantID    sharedDomain.ID
	By          sharedDomain.ID
	LeaseID     sharedDomain.ID
	PropertyID  *sharedDomain.ID // the lease's property; commission rules, the tax set-aside and the ledger read it
	ClientID    sharedDomain.ID
	ClientName  string
	ClientEmail string
	Currency    string
	Country     string
	LeaseType   string

	// MonthlyRent is the per-month rent; MonthsInPeriod is how many months the
	// period spans (1 monthly, 3 quarterly, …) so the single rent line reads
	// "3 × 150,000".
	MonthlyRent    sharedDomain.Money
	MonthsInPeriod int

	// Withholding lists the renter withholding deductions of the period (filled by the generator from
	// its RentWithholdingSource); empty = none.
	Withholding []RentWithholdingLine

	PeriodStart time.Time
	PeriodEnd   time.Time
	DueDate     time.Time
}

// RecurringInvoiceGenerator builds and issues one recurring rent invoice for a
// lease period: a single rent line (months × monthly rent), billing_role=
// recurring, idempotent on (lease, recurring, period_start), ledger charge
// posted via the invoice.created subscriber (G4), no auto-PDF stampede.
//
// It mirrors FirstInvoiceGenerator's transaction/emission shape exactly so the
// same invoice.created subscribers (renter-AR charge, Facture render) fire.
type RecurringInvoiceGenerator struct {
	invoices RecurringInvoiceStore

	// numberer assigns the invoice number from the tenant's scheme. Optional;
	// nil → the placeholder from domain.NewInvoice is kept.
	numberer *InvoiceNumberer

	// outbox emits invoice.created in the same transaction as the invoice
	// write. Optional; nil → no emission (back-compat with tests).
	outbox FirstInvoiceOutbox

	// chargePoster, when wired, posts the renter-AR charge synchronously inside
	// the generate tx (#498 Option B). Nil → charge posting stays fully async via
	// the invoice.created subscriber.
	chargePoster recurringChargePoster

	// withholding gives the renter withholding deductions of a period (optional).
	withholding RentWithholdingSource

	// Driver-agnostic WRITE path (Track C — GORM-exit): Generate runs on ONE
	// TxManager.WithinTenantTx (its own RLS context); the writer, numberer, and
	// outbox resolve that transaction from ctx. See WithSQLCPilot.
	tx        persistence.TxManager
	pgxWriter RecurringInvoicePgxWriter
}

// WithSQLCPilot wires the driver-agnostic rolling-generator write path: the
// TxManager unit-of-work and the ctx-only writer (probe + insert). Needs the
// numberer (WithNumberer) so the path can reserve the number in-tx.
func (g *RecurringInvoiceGenerator) WithSQLCPilot(tx persistence.TxManager, writer RecurringInvoicePgxWriter) *RecurringInvoiceGenerator {
	g.tx = tx
	g.pgxWriter = writer
	return g
}

// UsesPgxWritePath reports whether Generate will run on its own unit-of-work
// transaction right now. Exported so RecurringSweeper can skip its GORM RLS
// wrapper (the generator's WithinTenantTx carries its own RLS context; nesting it
// inside a GORM RLS tx would open two concurrent txs on two connections per lease).
func (g *RecurringInvoiceGenerator) UsesPgxWritePath() bool {
	return g.tx != nil && g.pgxWriter != nil && g.numberer != nil
}

// NewRecurringInvoiceGenerator wires the generator. Persistence is pgx-only
// (Phase 0 — §5.5a): wire the pgx path via WithSQLCPilot.
func NewRecurringInvoiceGenerator(invoices RecurringInvoiceStore) *RecurringInvoiceGenerator {
	return &RecurringInvoiceGenerator{invoices: invoices}
}

// WithNumberer wires the optional tenant-configurable invoice numberer.
func (g *RecurringInvoiceGenerator) WithNumberer(n *InvoiceNumberer) *RecurringInvoiceGenerator {
	g.numberer = n
	return g
}

// WithOutbox wires the optional transactional outbox so Generate emits
// invoice.created alongside the invoice write (the single emission point the G4
// renter-AR ledger charge and PDF rendering subscribers rely on). Nil-safe.
func (g *RecurringInvoiceGenerator) WithOutbox(o FirstInvoiceOutbox) *RecurringInvoiceGenerator {
	g.outbox = o
	return g
}

// WithChargePoster wires synchronous renter-AR charge posting inside the generate
// transaction (#498 Option B). The charge commits atomically with the invoice, so a
// bus drop cannot leave an invoice without its charge leg. Idempotent — the async
// invoice.created charge subscriber stays as a deduped backstop. Nil-safe.
func (g *RecurringInvoiceGenerator) WithChargePoster(p recurringChargePoster) *RecurringInvoiceGenerator {
	g.chargePoster = p
	return g
}

// Generate issues the recurring invoice for one lease period, or returns
// (nil, nil) if one already exists for this lease+period (idempotent). The
// renter-AR charge is posted by the invoice.created subscriber, not here.
func (g *RecurringInvoiceGenerator) Generate(ctx context.Context, in GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
	// Driver-agnostic write path: probe + number reservation + insert +
	// invoice.created on ONE TxManager.WithinTenantTx. See generateOnTx.
	return g.generateOnTx(ctx, in)
}

// generateOnTx is the driver-agnostic WRITE path: idempotency probe + number
// reservation + invoice insert + invoice.created emission on ONE
// TxManager.WithinTenantTx (its own RLS context — the sweeper must NOT wrap this
// in a GORM RLS tx). Returns (nil, nil) when the period is already issued
// (idempotent skip). The client code is resolved BEFORE the tx (cross-module
// read); the writer, numberer, and outbox enlist in the transaction carried by ctx.
func (g *RecurringInvoiceGenerator) generateOnTx(ctx context.Context, in GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
	if g.withholding != nil && len(in.Withholding) == 0 {
		lines, err := g.withholding.RentWithholdingLines(ctx, in.TenantID, in.LeaseID, in.PeriodStart)
		if err != nil {
			return nil, fmt.Errorf("renter withholding for lease %s: %w", in.LeaseID, err)
		}
		in.Withholding = lines
	}
	clientCode := g.numberer.ResolveClientCode(ctx, in.TenantID, in.ClientID)

	var result *domain.Invoice
	err := g.tx.WithinTenantTx(ctx, in.TenantID.String(), func(ctx context.Context) error {
		exists, err := g.pgxWriter.RecurringInvoiceExists(ctx, in.LeaseID, in.PeriodStart)
		if err != nil {
			return fmt.Errorf("recurring-invoice idempotency check: %w", err)
		}
		if exists {
			return nil // already generated — skip (result stays nil)
		}

		inv, err := buildRecurringInvoice(in)
		if err != nil {
			return err
		}
		num, err := g.numberer.Next(ctx, in.TenantID, clientCode, docRef(&in.LeaseID, nil, nil))
		if err != nil {
			return fmt.Errorf("assign recurring invoice number: %w", err)
		}
		inv.InvoiceNumber = num

		if err := g.pgxWriter.CreateInvoice(ctx, inv); err != nil {
			return fmt.Errorf("persist recurring invoice: %w", err)
		}

		// #498 Option B: post the renter-AR charge SYNCHRONOUSLY, in this same tx,
		// so a large catch-up sweep can't lose the charge to the async bus. The
		// poster enlists in the ambient tx from ctx (atomic with the insert) and is
		// idempotent; the invoice.created charge subscriber below stays as a deduped
		// backstop. Nil poster → charge posting remains fully async (back-compat).
		if g.chargePoster != nil {
			if err := g.chargePoster.PostChargeForInvoice(ctx, inv, in.TenantID, in.By); err != nil {
				return fmt.Errorf("post recurring-invoice charge leg: %w", err)
			}
		}

		// Emit invoice.created in the same tx (gated on outbox wiring) so the
		// PDF render + statement issuing fire (and, when no sync poster is wired,
		// the renter-AR charge) and nothing is emitted for an uncommitted invoice.
		if g.outbox != nil {
			if err := g.outbox.SaveEventCtx(ctx, BuildInvoiceCreatedEvent(inv, false)); err != nil {
				return fmt.Errorf("save recurring-invoice created event: %w", err)
			}
		}

		result = inv
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// buildRecurringInvoice composes a recurring rent invoice: a single rent line
// (months × monthly rent), then issues it (draft → sent).
func buildRecurringInvoice(in GenerateRecurringInvoiceInput) (*domain.Invoice, error) {
	months := in.MonthsInPeriod
	if months <= 0 {
		months = 1
	}

	inv := domain.NewInvoice(in.ClientID, in.TenantID, in.By, in.ClientName, "Loyer",
		in.DueDate, in.Currency, domain.InvoiceTypeRental)
	// Catch-up backfill: a past-due period generated today must be dated on its
	// due date, not "now" — otherwise a historical period reads as "issued today,
	// due/sent months ago" (and paid-before-issued). Go-forward generation (due in
	// the future) keeps issue_date = now.
	if in.DueDate.Before(time.Now().UTC()) {
		inv.IssueDate = in.DueDate
	}
	lease := in.LeaseID
	periodStart := in.PeriodStart
	inv.BillingRole = domain.BillingRoleRecurring
	inv.LeaseID = &lease
	if in.PropertyID != nil && !in.PropertyID.IsEmpty() {
		propertyID := *in.PropertyID
		inv.PropertyID = &propertyID
	}
	inv.LeaseType = in.LeaseType
	inv.Country = in.Country
	inv.PeriodStart = &periodStart
	if !in.PeriodEnd.IsZero() {
		periodEnd := in.PeriodEnd
		inv.PeriodEnd = &periodEnd
	}
	inv.ClientEmail = in.ClientEmail

	if err := inv.AddComposedItem(domain.ComposedLine{
		Code: "rent", Kind: domain.LineKindRent, CalcKind: domain.CalcKindFixed,
		Description: "Loyer", Quantity: float64(months), UnitPrice: in.MonthlyRent,
		DisplayOrder: 100, CommissionEligible: true,
	}); err != nil {
		return nil, fmt.Errorf("compose rent: %w", err)
	}
	rent := sharedDomain.NewMoneyFromMinorUnits(in.MonthlyRent.Amount*int64(months), in.MonthlyRent.Currency)
	if err := addRentWithholdingLines(inv, rent, in.Withholding); err != nil {
		return nil, err
	}

	if err := inv.Send(in.DueDate, in.ClientEmail, in.By); err != nil {
		return nil, fmt.Errorf("issue recurring invoice: %w", err)
	}
	return inv, nil
}
