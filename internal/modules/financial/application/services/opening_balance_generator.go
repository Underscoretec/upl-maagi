package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	sharedDomain "maagi/internal/shared/domain"
)

// OpeningBalanceWriter is the CTX-ONLY port the opening-balance write path needs:
// the per-lease idempotency probe + the invoice insert, both resolving the active
// transaction from ctx (set by TxManager.WithinTenantTx) so the probe, the
// numbering reservation, the insert, and the invoice.created emission commit (or
// roll back) together on ONE transaction — no driver type in the signature.
// Satisfied structurally by the concrete *repositories.InvoiceRepository (its
// ctx-only wrappers live in invoice_pgx_writer.go, over the *OnTx methods); kept
// in services to avoid an import cycle.
type OpeningBalanceWriter interface {
	OpeningBalanceExists(ctx context.Context, tenantID, leaseID sharedDomain.ID) (bool, error)
	CreateInvoice(ctx context.Context, invoice *domain.Invoice) error
}

// SeedOpeningBalanceInput is one inherited renter's carried-forward arrears to
// seed at onboarding: the amount already owed under the prior system, which
// MAAGI records as a single opening-balance invoice so the ledger + invoice
// sides open in agreement (delta-0).
type SeedOpeningBalanceInput struct {
	TenantID    sharedDomain.ID
	By          sharedDomain.ID
	LeaseID     sharedDomain.ID
	ClientID    sharedDomain.ID
	ClientName  string
	ClientEmail string
	PropertyID  *sharedDomain.ID
	LeaseType   string
	Country     string

	// Amount is the outstanding arrears (minor units); AsOf dates the invoice
	// (issue + due) — the onboarding date.
	Amount sharedDomain.Money
	AsOf   time.Time
}

// OpeningBalanceGenerator builds and issues the single carried-forward
// (opening-balance) invoice for an inherited lease: one arrears line,
// billing_role=opening_balance, idempotent per lease, ledger charge posted via
// the invoice.created subscriber (G4). Mirrors RecurringInvoiceGenerator's
// transaction/emission shape exactly so the same subscribers fire.
//
// Persistence is driver-agnostic: the idempotency probe, number reservation,
// invoice insert, and invoice.created emission all run on ONE
// TxManager.WithinTenantTx (its own RLS context); the writer + numberer + outbox
// resolve that transaction from ctx.
type OpeningBalanceGenerator struct {
	tx        persistence.TxManager
	pgxWriter OpeningBalanceWriter

	// numberer assigns the invoice number from the tenant's scheme. Optional;
	// nil → the placeholder from domain.NewInvoice is kept.
	numberer *InvoiceNumberer

	// outbox emits invoice.created in the same transaction as the invoice write
	// (the single emission point the G4 renter-AR charge relies on). Nil-safe.
	outbox FirstInvoiceOutbox
}

// NewOpeningBalanceGenerator wires the generator on the driver-agnostic write
// path (TxManager unit-of-work + ctx-only writer).
func NewOpeningBalanceGenerator(tx persistence.TxManager, writer OpeningBalanceWriter) *OpeningBalanceGenerator {
	return &OpeningBalanceGenerator{tx: tx, pgxWriter: writer}
}

// WithNumberer wires the optional tenant-configurable invoice numberer.
func (g *OpeningBalanceGenerator) WithNumberer(n *InvoiceNumberer) *OpeningBalanceGenerator {
	g.numberer = n
	return g
}

// WithOutbox wires the optional transactional outbox so Seed emits
// invoice.created alongside the invoice write. Nil-safe.
func (g *OpeningBalanceGenerator) WithOutbox(o FirstInvoiceOutbox) *OpeningBalanceGenerator {
	g.outbox = o
	return g
}

// Seed issues the opening-balance invoice for a lease, or returns (nil, nil)
// when there is nothing to seed: a non-positive amount (nothing owed → the
// account simply opens at 0) or an opening balance already exists (idempotent).
// The renter-AR charge is posted by the invoice.created subscriber, not here.
//
// The idempotency probe + number reservation + insert + invoice.created emission
// run on ONE TxManager.WithinTenantTx (its own RLS context): they commit
// together, and on any error the tx rolls back, releasing the reserved number
// (gap-free).
func (g *OpeningBalanceGenerator) Seed(ctx context.Context, in SeedOpeningBalanceInput) (*domain.Invoice, error) {
	if in.Amount.Amount <= 0 {
		return nil, nil // no arrears — nothing to seed
	}

	// Client code resolved before the tx (a plain read), mirroring the first +
	// recurring generators.
	var clientCode string
	if g.numberer != nil {
		clientCode = g.numberer.ResolveClientCode(ctx, in.TenantID, in.ClientID)
	}

	var result *domain.Invoice
	err := g.tx.WithinTenantTx(ctx, in.TenantID.String(), func(ctx context.Context) error {
		exists, err := g.pgxWriter.OpeningBalanceExists(ctx, in.TenantID, in.LeaseID)
		if err != nil {
			return fmt.Errorf("opening-balance idempotency check: %w", err)
		}
		if exists {
			return nil // already seeded — skip
		}

		inv, err := buildOpeningBalanceInvoice(in)
		if err != nil {
			return err
		}
		if g.numberer != nil {
			num, err := g.numberer.Next(ctx, in.TenantID, clientCode, docRef(&in.LeaseID, in.PropertyID, nil))
			if err != nil {
				return fmt.Errorf("assign opening-balance invoice number: %w", err)
			}
			inv.InvoiceNumber = num
		}
		if err := g.pgxWriter.CreateInvoice(ctx, inv); err != nil {
			return fmt.Errorf("persist opening-balance invoice: %w", err)
		}

		// Emit invoice.created in the SAME transaction (mirrors the recurring +
		// first generators) so the renter-AR charge fires and the event is never
		// emitted for an uncommitted invoice. SaveEventCtx enlists in the tx
		// carried by ctx.
		if g.outbox != nil {
			if err := g.outbox.SaveEventCtx(ctx, BuildInvoiceCreatedEvent(inv, false)); err != nil {
				return fmt.Errorf("save opening-balance created event: %w", err)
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

// buildOpeningBalanceInvoice composes the carried-forward invoice: a single
// arrears line, then issues it (draft → sent).
func buildOpeningBalanceInvoice(in SeedOpeningBalanceInput) (*domain.Invoice, error) {
	inv := domain.NewInvoice(in.ClientID, in.TenantID, in.By, in.ClientName, "Solde reporté",
		in.AsOf, in.Amount.Currency, domain.InvoiceTypeRental)
	lease := in.LeaseID
	inv.BillingRole = domain.BillingRoleOpeningBalance
	inv.LeaseID = &lease
	inv.LeaseType = in.LeaseType
	inv.Country = in.Country
	inv.PropertyID = in.PropertyID
	inv.ClientEmail = in.ClientEmail

	// One arrears line, NOT commission-eligible: these are carried-forward
	// balances from the prior system, not rent MAAGI brokered — so the charge
	// opens the renter's AR with no owner/agency legs at issue.
	if err := inv.AddComposedItem(domain.ComposedLine{
		Code: "opening_balance", Kind: domain.LineKindRent, CalcKind: domain.CalcKindFixed,
		Description: "Solde reporté (arriérés)", Quantity: 1, UnitPrice: in.Amount,
		DisplayOrder: 100, CommissionEligible: false,
	}); err != nil {
		return nil, fmt.Errorf("compose opening balance: %w", err)
	}

	if err := inv.Send(in.AsOf, in.ClientEmail, in.By); err != nil {
		return nil, fmt.Errorf("issue opening-balance invoice: %w", err)
	}
	return inv, nil
}
