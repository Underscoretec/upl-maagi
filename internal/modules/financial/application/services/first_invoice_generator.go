package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// FirstInvoicePgxWriter is the CTX-ONLY port the first-invoice write path needs:
// the idempotency probe + the invoice insert, both resolving the active
// transaction from ctx (set by TxManager.WithinTenantTx) so the probe, the
// numbering reservation, the insert, and the invoice.created emission commit (or
// roll back) together on ONE transaction — no driver type in the signature.
// Satisfied structurally by the concrete *repositories.InvoiceRepository (its
// ctx-only wrappers enlist via database.InTenantTx over the *OnTx methods); kept
// in services to avoid an import cycle, mirroring RecurringInvoicePgxWriter.
type FirstInvoicePgxWriter interface {
	FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error)
	CreateInvoice(ctx context.Context, invoice *domain.Invoice) error

	// FindFirstInvoiceByLease returns the lease's existing First Invoice
	// (billing_role=first) — the pre-activation DRAFT materialized at
	// create_lease by GenerateDraft (Phase 2 — prospect-to-renter migration),
	// or an already-issued one. Returns (nil, nil) when none exists yet
	// (grandfathered leases / importer paths that skip create_lease). Used by
	// IssueFirstInvoice to find the draft to transition at sign.
	FindFirstInvoiceByLease(ctx context.Context, tenantID, leaseID sharedDomain.ID) (*domain.Invoice, error)

	// UpdateInvoice persists the draft -> sent transition IssueFirstInvoice
	// makes, resolving the active transaction from ctx exactly like
	// CreateInvoice.
	UpdateInvoice(ctx context.Context, invoice *domain.Invoice) error
}

// FirstInvoiceStore is the narrow port the First Invoice generator needs:
// an idempotency check + persistence.
type FirstInvoiceStore interface {
	// FirstInvoiceExists reports whether a First Invoice already exists for this
	// lease + period (the (lease_id, billing_role=first, period_start) key).
	FirstInvoiceExists(ctx context.Context, leaseID sharedDomain.ID, periodStart time.Time) (bool, error)
	Create(ctx context.Context, invoice *domain.Invoice) error
}

// FirstInvoiceOutbox is the narrow port the generator uses to emit
// invoice.created transactionally alongside the invoice write — the same
// single emission point InvoiceService.CreateInvoice uses, so the G4
// renter-AR ledger charge and PDF-rendering subscribers fire for activation
// invoices too. Implemented by *outbox.OutboxStore (SaveEventCtx resolves the
// ambient GORM transaction from ctx, mirroring how FirstInvoiceStore's real
// adapter already participates in the same tx via database.GetDB). Optional;
// wired via WithOutbox. Nil-safe: when not wired, Generate persists the
// invoice without emitting an event (back-compat with existing callers/tests).
type FirstInvoiceOutbox interface {
	SaveEventCtx(ctx context.Context, event sharedDomain.DomainEvent) error
}

// GenerateFirstInvoiceInput is the resolved composition to bill at lease
// activation. The composition resolver (later increment) produces this from the
// lease + fee catalog; the generator turns it into an issued First Invoice.
type GenerateFirstInvoiceInput struct {
	TenantID      sharedDomain.ID
	By            sharedDomain.ID
	LeaseID       sharedDomain.ID
	ClientID      sharedDomain.ID
	ClientName    string
	ClientEmail   string
	Currency      string
	Country       string
	LeaseType     string
	MonthlyRent   sharedDomain.Money
	DepositMonths int
	PrepaidMonths int
	Fees          []domain.FeeSpec
	// CustomLines are the lease's one-time fees and discounts that are not in the
	// fee catalog (negotiated per lease), billed after the catalog fees.
	CustomLines []CustomFirstPaymentLine
	// LineOrder is the configured line order by line code (billing.first_payment.line_order); empty
	// keeps the default order. See orderFirstInvoiceItems.
	LineOrder   []string
	PeriodStart time.Time
	DueDate     time.Time // first payment is due at contract start (decision #9)

	// --- IF-13: fields the go-forward renter_account ensure-step needs.
	// Not consumed by buildFirstInvoice / the invoice itself — the
	// composition resolver already has the lease + renter loaded, so it
	// populates these alongside the billing fields rather than making
	// FirstInvoiceOnActivation re-fetch the same rows. RenterID is the
	// rental Renter aggregate id, distinct from ClientID (the renter's
	// portal user id used as the invoice's billing party). ---
	RenterID        sharedDomain.ID
	RenterPhone     string
	PropertyID      sharedDomain.ID
	OwnerID         sharedDomain.ID
	UnitID          *sharedDomain.ID
	EngagementID    *sharedDomain.ID
	SecurityDeposit sharedDomain.Money
}

// FirstInvoiceGenerator builds and issues the First Invoice for a newly
// activated lease: deposit + prepaid rent + fees, composed via feecalc,
// idempotent on (lease, first, period_start), ledger-neutral, no auto-PDF.
type FirstInvoiceGenerator struct {
	invoices FirstInvoiceStore

	// numberer assigns the invoice number from the tenant's scheme. Optional;
	// nil → the placeholder from domain.NewInvoice is kept.
	numberer *InvoiceNumberer

	// outbox emits invoice.created in the same transaction as the invoice
	// write. Optional; nil → no emission (back-compat).
	outbox FirstInvoiceOutbox

	// Driver-agnostic WRITE path (Track C — GORM-exit): all wired ⇒ Generate runs
	// on ONE TxManager.WithinTenantTx (its own RLS context); the writer, numberer,
	// and outbox resolve that transaction from ctx. See WithSQLCPilot.
	tx        persistence.TxManager
	pgxWriter FirstInvoicePgxWriter
}

// WithSQLCPilot wires the driver-agnostic first-invoice write path (TxManager
// unit-of-work + ctx-only writer). Needs the numberer (WithNumberer) for in-tx
// numbering.
func (g *FirstInvoiceGenerator) WithSQLCPilot(tx persistence.TxManager, writer FirstInvoicePgxWriter) *FirstInvoiceGenerator {
	g.tx = tx
	g.pgxWriter = writer
	return g
}

// UsesPgxWritePath reports whether Generate will run on its own unit-of-work
// transaction right now. Exported so FirstInvoiceOnActivation skips its GORM RLS
// wrapper (the generator's WithinTenantTx carries its own RLS context).
func (g *FirstInvoiceGenerator) UsesPgxWritePath() bool {
	return g.tx != nil && g.pgxWriter != nil && g.numberer != nil
}

// NewFirstInvoiceGenerator wires the generator.
// NewFirstInvoiceGenerator wires the generator. Persistence is pgx-only
// (Phase 0 — §5.5a): wire the pgx path via WithSQLCPilot.
func NewFirstInvoiceGenerator(invoices FirstInvoiceStore) *FirstInvoiceGenerator {
	return &FirstInvoiceGenerator{invoices: invoices}
}

// WithNumberer wires the optional tenant-configurable invoice numberer.
func (g *FirstInvoiceGenerator) WithNumberer(n *InvoiceNumberer) *FirstInvoiceGenerator {
	g.numberer = n
	return g
}

// WithOutbox wires the optional transactional outbox so Generate emits
// invoice.created alongside the invoice write (the single emission point the
// G4 renter-AR ledger charge and PDF rendering subscribers rely on). Nil-safe:
// not calling this keeps pre-existing behaviour (no emission).
func (g *FirstInvoiceGenerator) WithOutbox(o FirstInvoiceOutbox) *FirstInvoiceGenerator {
	g.outbox = o
	return g
}

// Generate issues the First Invoice, or returns (nil, nil) if one already
// exists for this lease+period (idempotent). Ledger-neutral: it persists the
// invoice and posts nothing; documents render the Facture on demand.
//
// This is the one-step create+issue+emit path — the historic (pre-Phase-2)
// behaviour, still used by IssueFirstInvoice as its fallback for leases that
// never got a create_lease draft (grandfathered leases, importer paths).
func (g *FirstInvoiceGenerator) Generate(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	// Driver-agnostic write path: idempotency probe + number reservation + insert
	// + invoice.created on ONE TxManager.WithinTenantTx. See generateOnTx.
	return g.generateOnTx(ctx, in, true)
}

// GenerateDraft creates the First Invoice as a DRAFT at lease create_lease
// (Phase 2 — prospect-to-renter migration): the lines are composed exactly
// like Generate, the invoice is numbered and persisted, but Send() is NOT
// called (status stays draft) and NO invoice.created event is emitted — so
// the draft posts NOTHING to the ledger (InvoiceLedgerPostingHandler only
// reacts to invoice.created). IssueFirstInvoice later transitions this same
// draft to sent and emits the event, which is the single moment the
// renter-AR charge actually posts — unchanged timing from pre-Phase-2
// (Generate at sign/activation).
//
// Idempotent on (lease, first, period_start) — a re-entrant create_lease call
// observes the draft already exists and returns (nil, nil), same as Generate.
func (g *FirstInvoiceGenerator) GenerateDraft(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	return g.generateOnTx(ctx, in, false)
}

// generateOnTx is the driver-agnostic WRITE path shared by Generate and
// GenerateDraft: idempotency probe + number reservation + invoice insert, all
// on ONE TxManager.WithinTenantTx (its own RLS context — FirstInvoiceOnActivation
// must NOT wrap this in a GORM RLS tx). issue=true additionally issues the
// invoice (draft -> sent) and emits invoice.created (Generate's behaviour);
// issue=false leaves it a draft and emits nothing (GenerateDraft — Phase 2).
// Returns (nil, nil) on an already-existing lease period (both variants share
// the same idempotency key, so a draft created at create_lease also short-
// circuits a later Generate call for the same period). Client code resolved
// before the tx; the writer, numberer, and outbox enlist in the transaction
// carried by ctx.
func (g *FirstInvoiceGenerator) generateOnTx(ctx context.Context, in GenerateFirstInvoiceInput, issue bool) (*domain.Invoice, error) {
	clientCode := g.numberer.ResolveClientCode(ctx, in.TenantID, in.ClientID)

	var result *domain.Invoice
	err := g.tx.WithinTenantTx(ctx, in.TenantID.String(), func(ctx context.Context) error {
		exists, err := g.pgxWriter.FirstInvoiceExists(ctx, in.LeaseID, in.PeriodStart)
		if err != nil {
			return fmt.Errorf("first-invoice idempotency check: %w", err)
		}
		if exists {
			return nil // already generated — skip
		}

		var inv *domain.Invoice
		if issue {
			inv, err = buildFirstInvoice(in)
		} else {
			inv, err = buildFirstInvoiceDraft(in)
		}
		if err != nil {
			return err
		}
		num, err := g.numberer.Next(ctx, in.TenantID, clientCode, docRef(&in.LeaseID, &in.PropertyID, &in.OwnerID))
		if err != nil {
			return fmt.Errorf("assign first invoice number: %w", err)
		}
		inv.InvoiceNumber = num

		if err := g.pgxWriter.CreateInvoice(ctx, inv); err != nil {
			return fmt.Errorf("persist first invoice: %w", err)
		}

		if issue && g.outbox != nil {
			if err := g.outbox.SaveEventCtx(ctx, BuildInvoiceCreatedEvent(inv, false)); err != nil {
				return fmt.Errorf("save first-invoice created event: %w", err)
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

// IssueFirstInvoice issues the First Invoice for a newly-signed lease (Phase 2
// — prospect-to-renter migration): if a draft already exists (materialized at
// create_lease by GenerateDraft), it transitions that SAME invoice draft ->
// sent and emits invoice.created — the single moment
// InvoiceLedgerPostingHandler posts the renter-AR charge, at the SAME timing
// as before Phase 2 (sign/activation). If that invoice is already issued
// (re-entrant sign, or the redundant on-activation safety net), this is an
// idempotent no-op returning the existing invoice unchanged — never a double
// emission. If NO first invoice exists yet at all for the lease
// (grandfathered leases / importer paths that never called GenerateDraft at
// create_lease) it falls back to Generate (create+issue+emit in one step), so
// those paths stay byte-identical to pre-Phase-2 behaviour.
func (g *FirstInvoiceGenerator) IssueFirstInvoice(ctx context.Context, in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	var result *domain.Invoice
	var needsFallback bool
	err := g.tx.WithinTenantTx(ctx, in.TenantID.String(), func(ctx context.Context) error {
		existing, err := g.pgxWriter.FindFirstInvoiceByLease(ctx, in.TenantID, in.LeaseID)
		if err != nil {
			return fmt.Errorf("find existing first invoice: %w", err)
		}
		if existing == nil {
			needsFallback = true
			return nil
		}
		if existing.Status != domain.InvoiceStatusDraft {
			result = existing // already issued — idempotent no-op
			return nil
		}

		if err := existing.Send(in.DueDate, in.ClientEmail, in.By); err != nil {
			return fmt.Errorf("issue first invoice: %w", err)
		}
		if err := g.pgxWriter.UpdateInvoice(ctx, existing); err != nil {
			return fmt.Errorf("persist issued first invoice: %w", err)
		}
		if g.outbox != nil {
			if err := g.outbox.SaveEventCtx(ctx, BuildInvoiceCreatedEvent(existing, false)); err != nil {
				return fmt.Errorf("save first-invoice created event: %w", err)
			}
		}
		result = existing
		return nil
	})
	if err != nil {
		return nil, err
	}
	if needsFallback {
		// No draft was ever created for this lease (a grandfathered/importer
		// path) — fall back to the one-step create+issue+emit path, in its own
		// transaction (the read above already closed its own tx).
		return g.Generate(ctx, in)
	}
	return result, nil
}

// buildFirstInvoice composes the First Invoice: deposit + prepaid rent (from
// months × monthly rent) + each resolved fee (via ComposeFeeLine/feecalc), then
// issues it (draft -> sent).
func buildFirstInvoice(in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	inv, err := buildFirstInvoiceDraft(in)
	if err != nil {
		return nil, err
	}

	// Issue it (draft -> sent) so it's a dunnable receivable (decision #7).
	if err := inv.Send(in.DueDate, in.ClientEmail, in.By); err != nil {
		return nil, fmt.Errorf("issue first invoice: %w", err)
	}
	return inv, nil
}

// buildFirstInvoiceDraft composes the First Invoice (deposit + prepaid rent +
// fees — the same composition buildFirstInvoice issues) but deliberately does
// NOT call Send(): the invoice stays in its newly-created draft status. Used
// by GenerateDraft (Phase 2 — create_lease) so the pre-activation First
// Invoice can exist as a draft with no invoice.created event and nothing
// posted to the ledger, until IssueFirstInvoice transitions it at sign.
func buildFirstInvoiceDraft(in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	inv := domain.NewInvoice(in.ClientID, in.TenantID, in.By, in.ClientName, "Première facture",
		in.DueDate, in.Currency, domain.InvoiceTypeRental)
	lease := in.LeaseID
	period := in.PeriodStart
	inv.BillingRole = domain.BillingRoleFirst
	inv.LeaseID = &lease
	if !in.PropertyID.IsEmpty() {
		propertyID := in.PropertyID
		inv.PropertyID = &propertyID
	}
	inv.LeaseType = in.LeaseType
	inv.Country = in.Country
	inv.PeriodStart = &period
	inv.ClientEmail = in.ClientEmail

	if err := composeFirstInvoiceLines(inv, in); err != nil {
		return nil, err
	}
	return inv, nil
}

// composeFirstInvoiceLines adds the deposit + prepaid-rent + fee lines to inv (shared by the generator
// and the read-only preview). Pure — no I/O, no status transition.
func composeFirstInvoiceLines(inv *domain.Invoice, in GenerateFirstInvoiceInput) error {
	// prepaid rent (months × rent) — display order first, then deposit, then fees.
	if in.PrepaidMonths > 0 {
		if err := inv.AddComposedItem(domain.ComposedLine{
			Code: "prepaid_rent", Kind: domain.LineKindPrepaidRent, CalcKind: domain.CalcKindFixed,
			Description: "Loyer d'avance", Quantity: float64(in.PrepaidMonths), UnitPrice: in.MonthlyRent,
			DisplayOrder: 100,
		}); err != nil {
			return fmt.Errorf("compose prepaid_rent: %w", err)
		}
	}
	// security deposit (months × rent).
	if in.DepositMonths > 0 {
		if err := inv.AddComposedItem(domain.ComposedLine{
			Code: "security_deposit", Kind: domain.LineKindDeposit, CalcKind: domain.CalcKindFixed,
			Description: "Caution", Quantity: float64(in.DepositMonths), UnitPrice: in.MonthlyRent,
			DisplayOrder: 500, Refundable: true,
		}); err != nil {
			return fmt.Errorf("compose security_deposit: %w", err)
		}
	}
	// fees (agency, application, registration/legalization, stamp, key money…).
	for _, fee := range in.Fees {
		line, err := domain.ComposeFeeLine(fee, in.MonthlyRent)
		if err != nil {
			return fmt.Errorf("compose fee %s: %w", fee.Code, err)
		}
		if err := inv.AddComposedItem(line); err != nil {
			return fmt.Errorf("add fee %s: %w", fee.Code, err)
		}
	}
	// custom one-time fees and discounts (not in the catalog). A discount is a negative unit price.
	fees, discounts := 0, 0
	for i, cl := range in.CustomLines {
		if cl.Amount <= 0 {
			continue
		}
		code, kind, unit := "", domain.LineKindFee, cl.Amount
		if cl.Discount {
			discounts++
			code, kind, unit = fmt.Sprintf("custom_discount_%d", discounts), domain.LineKindDiscount, -cl.Amount
		} else {
			fees++
			code = fmt.Sprintf("custom_fee_%d", fees)
		}
		if err := inv.AddComposedItem(domain.ComposedLine{
			Code: code, Kind: kind, CalcKind: domain.CalcKindFixed, Description: cl.Label,
			Quantity: 1, UnitPrice: sharedDomain.Money{Amount: unit, Currency: in.MonthlyRent.Currency},
			DisplayOrder: customLineDisplayOrder + i,
		}); err != nil {
			return fmt.Errorf("add %s: %w", code, err)
		}
	}
	orderFirstInvoiceItems(inv, in.LineOrder)
	return nil
}

// orderFirstInvoiceItems applies the line order: lines whose code is listed (billing.first_payment.
// line_order) come first, in list order; the others follow by display order; custom fees and discounts
// (custom_fee_* / custom_discount_*) always come last. Items are re-sorted and DisplayOrder renumbered so
// every renderer (preview / proforma, stored invoice, PDFs) shows the same order — also when no order is
// configured (display order then decides).
func orderFirstInvoiceItems(inv *domain.Invoice, order []string) {
	if len(inv.Items) == 0 {
		return
	}
	rank := make(map[string]int, len(order))
	for i, code := range order {
		if _, dup := rank[code]; !dup {
			rank[code] = i
		}
	}
	isCustom := func(code string) bool {
		return strings.HasPrefix(code, "custom_fee_") || strings.HasPrefix(code, "custom_discount_")
	}
	group := func(it domain.InvoiceItem) int {
		switch {
		case isCustom(it.Code):
			return 2
		case func() bool { _, ok := rank[it.Code]; return ok }():
			return 0
		default:
			return 1
		}
	}
	sort.SliceStable(inv.Items, func(a, b int) bool {
		ga, gb := group(inv.Items[a]), group(inv.Items[b])
		if ga != gb {
			return ga < gb
		}
		if ga == 0 {
			return rank[inv.Items[a].Code] < rank[inv.Items[b].Code]
		}
		return inv.Items[a].DisplayOrder < inv.Items[b].DisplayOrder
	})
	for i := range inv.Items {
		inv.Items[i].DisplayOrder = (i + 1) * 10
	}
}

// CustomFirstPaymentLine is a non-catalog one-time line on the first invoice. Amount is positive minor
// units; Discount makes it a negative (discount) line.
type CustomFirstPaymentLine struct {
	Label    string
	Amount   int64
	Discount bool
}

// customLineDisplayOrder places custom lines after the catalog fees.
const customLineDisplayOrder = 900

// BuildFirstInvoicePreview composes the first invoice IN MEMORY for a read-only preview — same
// deposit + prepaid + fee composition as the generator, but with no persistence, no numbering, no
// outbox, and no status transition (Send). Safe to call without a lease (pass a sample MonthlyRent +
// DepositMonths/PrepaidMonths/Fees resolved from the effective config).
func BuildFirstInvoicePreview(in GenerateFirstInvoiceInput) (*domain.Invoice, error) {
	return BuildInvoicePreview(in, domain.BillingRoleFirst, "Première facture (aperçu)")
}

// BuildInvoicePreview is the role-generic in-memory preview composer shared by the first-invoice and
// renewal simulators. The composition (prepaid + deposit + fees) is identical; only the billing role
// and the document title differ. No persistence/numbering/outbox/Send.
func BuildInvoicePreview(in GenerateFirstInvoiceInput, role domain.BillingRole, title string) (*domain.Invoice, error) {
	inv := domain.NewInvoice(in.ClientID, in.TenantID, in.By, in.ClientName, title,
		in.DueDate, in.Currency, domain.InvoiceTypeRental)
	inv.BillingRole = role
	inv.LeaseType = in.LeaseType
	inv.Country = in.Country
	if !in.PeriodStart.IsZero() {
		ps := in.PeriodStart
		inv.PeriodStart = &ps
	}
	if err := composeFirstInvoiceLines(inv, in); err != nil {
		return nil, err
	}
	return inv, nil
}
