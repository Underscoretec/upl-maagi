package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	financialDomain "maagi/internal/modules/financial/domain"
	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// CreditApplier draws down a renter's standing credit against their open
// invoices at invoice issue (renter-credit-lifecycle.md, the primary trigger).
// Implemented by financial RenterCreditApplicationService; nil-safe + its own
// feature-flag gate, so when unwired or dormant this is simply never called.
type CreditApplier interface {
	ApplyAvailableCredit(ctx context.Context, tenantID, clientID, by domain.ID, at time.Time) ([]financialDomain.CreditApplication, error)
}

// InvoiceChargePoster is the narrow port the handler uses to post the renter
// AR charge leg for a newly-created invoice. Implemented by the financial
// InvoiceLedgerPoster (G4 — docs/BACKLOG.md §A IF-4): flag-gated (dormant by
// default) and idempotent by (source_type="invoice", source_id=invoiceID).
type InvoiceChargePoster interface {
	PostCharge(ctx context.Context, invoiceID, tenantID, postedBy domain.ID) error
}

// InvoiceLedgerPostingHandler consumes invoice.created and posts the renter
// accounts-receivable charge leg (Dr renter AR) into the double-entry ledger —
// the "charge-leg on invoice issue" keystone of the invoice-first close-out
// (docs/proposals/agency/financial/invoice/10-target-accounting-model.md). It
// is a second, independent subscriber on invoice.created alongside
// InvoicePDFEventHandler; both consume the same event, neither depends on the
// other.
//
// Runs outside HTTP middleware (event-bus dispatch), so it explicitly opens a
// tenant-scoped RLS context before posting — mirrors
// PaymentReceivedEventHandler.Handle's composition of
// database.RunInTenantTx + a LedgerService call.
//
// IF-14: Handle wraps the posting in inboxStore.ProcessIdempotent (the same
// insert-first, exactly-once-per-message-id pattern used by LedgerProjector
// and the Documents module's invoice.created handler) so that at-least-once
// redelivery of invoice.created — the legitimate, expected NATS JetStream
// failure mode — short-circuits before ever calling PostCharge a second time.
// This was previously the ONE invoice.created subscriber without inbox-level
// dedup, relying solely on InvoiceLedgerPoster's own (racy, check-then-act)
// ExistsBySource guard.
//
// The dedup key is data.InvoiceID, NOT event.GetEventID(): InvoiceCreatedEvent
// (internal/shared/events/invoice_events.go) implements GetEventID() as
// `return sharedDomain.NewID()` — it has no stored EventID field, so it
// fabricates a fresh random ID on every call, including two calls on the
// exact same already-deserialized event object. Keying inbox dedup off it
// would silently never match (a second, unrelated finding while investigating
// IF-14's double-fire — the same reason the Documents module's
// InvoiceCreatedDocumentHandler's inbox dedup, keyed the same broken way,
// doesn't actually protect against redelivery either; that's pre-existing
// and out of scope here). Keying off InvoiceID instead is correct for this
// handler's purpose: at most one charge should ever post per invoice,
// regardless of how many times invoice.created is (re)delivered for it.
//
// The DB-level partial unique indexes added alongside this fix (migration
// 20260809031929) are the actual race-proof guarantee for concurrent/
// out-of-order delivery that inbox dedup alone cannot cover; this is
// defense-in-depth on top of that, not a replacement for it.
type InvoiceLedgerPostingHandler struct {
	poster     InvoiceChargePoster
	pilotPool  *pgxpool.Pool
	logger     domain.Logger
	inboxStore inbox.Store
	// creditApplier (optional) auto-applies the renter's standing credit to their
	// open invoices right after the charge is posted (renter-credit-lifecycle.md).
	// nil → feature absent (unchanged behaviour).
	creditApplier CreditApplier
}

// NewInvoiceLedgerPostingHandler constructs the handler. logger may be nil.
func NewInvoiceLedgerPostingHandler(poster InvoiceChargePoster, pilotPool *pgxpool.Pool, logger domain.Logger, inboxStore inbox.Store) *InvoiceLedgerPostingHandler {
	return &InvoiceLedgerPostingHandler{poster: poster, pilotPool: pilotPool, logger: logger, inboxStore: inboxStore}
}

// WithCreditApplier wires the auto-apply-credit-on-issue step (nil-safe).
// Returns the receiver for chaining.
func (h *InvoiceLedgerPostingHandler) WithCreditApplier(a CreditApplier) *InvoiceLedgerPostingHandler {
	h.creditApplier = a
	return h
}

// GetEventType satisfies domain.EventHandler.
func (h *InvoiceLedgerPostingHandler) GetEventType() string { return "invoice.created" }

// GetHandlerName is used in registration logs. Also the InboxStore dedup key
// (handler_name), so it MUST stay stable across releases.
func (h *InvoiceLedgerPostingHandler) GetHandlerName() string {
	return "financial.InvoiceLedgerPostingHandler"
}

// Handle posts the renter AR charge leg for the created invoice. No-op when:
// the event was already processed by this handler (inbox dedup — redelivery),
// the poster's flag is off, the invoice/account can't be resolved (logged,
// not fatal), or the charge was already posted (idempotent replay-safe via
// ExistsBySource + the DB-level unique constraint).
func (h *InvoiceLedgerPostingHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	data, err := h.extractPayload(event)
	if err != nil {
		return fmt.Errorf("failed to extract invoice.created payload: %w", err)
	}

	if h.logger != nil {
		h.logger.Info("Posting invoice-first renter AR charge from invoice.created event",
			domain.Field{Key: "invoice_id", Value: data.InvoiceID.String()},
			domain.Field{Key: "tenant_id", Value: data.TenantID.String()})
	}

	post := func(rlsCtx context.Context) error {
		if err := database.RunInTenantTx(rlsCtx, h.pilotPool, data.TenantID.String(), database.RoleAppUser,
			func(innerCtx context.Context, _ pgx.Tx) error {
				return h.poster.PostCharge(innerCtx, data.InvoiceID, data.TenantID, data.CreatedBy)
			}); err != nil {
			return err
		}
		// After the charge is on the ledger, auto-apply any standing renter credit
		// to the client's open invoices (renter-credit-lifecycle.md, primary
		// trigger). BEST-EFFORT: the charge is the critical leg and has already
		// committed above — a credit-application failure must NOT fail the handler
		// (which would NAK the message and block the charge from ever being marked
		// processed). Log and move on. Runs in its own WithinTenantTx; nil-safe +
		// flag-gated; re-entrant (applies only the CURRENT balance to the CURRENT
		// outstanding).
		if h.creditApplier != nil {
			if err := h.applyCreditYielding(rlsCtx, data); err != nil && h.logger != nil {
				if isLockTimeout(err) {
					// Expected while an import holds the account rows: the credit is
					// applied by the next invoice or the reconciliation drain.
					h.logger.Info("invoice.created: credit not applied yet (accounts busy); the next invoice or the reconciliation drain applies it",
						domain.Field{Key: "invoice_id", Value: data.InvoiceID.String()})
				} else {
					h.logger.Warn("invoice.created: auto-apply credit failed (best-effort; charge already posted)",
						domain.Field{Key: "invoice_id", Value: data.InvoiceID.String()},
						domain.Field{Key: "error", Value: err.Error()})
				}
			}
		}
		return nil
	}

	// inboxStore is required in production wiring (bootstrap always passes
	// app.InboxStore); nil is tolerated so unit-style callers that construct
	// this handler directly without the inbox dependency keep working —
	// falling back to PostCharge's own idempotency guards only.
	if h.inboxStore == nil {
		return post(ctx)
	}

	// See the type doc comment: data.InvoiceID, not event.GetEventID() (broken
	// for this event type — always a fresh random ID).
	messageID := data.InvoiceID.String()
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal invoice.created payload for inbox dedup: %w", err)
	}

	return h.inboxStore.ProcessIdempotent(
		ctx,
		data.TenantID.String(),
		messageID,
		h.GetHandlerName(),
		event.GetEventType(),
		payload,
		post,
	)
}

// creditApplyLockTimeout bounds how long the auto-apply waits for a row lock. It is
// below Postgres's default deadlock_timeout (1s), so when the auto-apply and a running
// import wait on each other's account rows (an import holds the agency accounts for
// its whole job transaction), the auto-apply gives up first and the import row goes
// through. A credit left unapplied is applied by the next invoice for the renter or by
// the reconciliation drain.
const creditApplyLockTimeout = "500ms"

// applyCreditYielding runs the auto-apply in its own tenant tx with a short
// lock_timeout; the service's WithinTenantTx enlists in it. The empty role matches the
// service's own transaction manager.
func (h *InvoiceLedgerPostingHandler) applyCreditYielding(ctx context.Context, data *sharedEvents.InvoiceCreatedEvent) error {
	if h.pilotPool == nil {
		_, err := h.creditApplier.ApplyAvailableCredit(ctx, data.TenantID, data.ClientID, data.CreatedBy, data.CreatedAt)
		return err
	}
	return database.RunInTenantTx(ctx, h.pilotPool, data.TenantID.String(), "",
		func(txCtx context.Context, tx pgx.Tx) error {
			if _, err := tx.Exec(txCtx, "SET LOCAL lock_timeout = '"+creditApplyLockTimeout+"'"); err != nil {
				return fmt.Errorf("set lock_timeout: %w", err)
			}
			_, err := h.creditApplier.ApplyAvailableCredit(txCtx, data.TenantID, data.ClientID, data.CreatedBy, data.CreatedAt)
			return err
		})
}

func (h *InvoiceLedgerPostingHandler) extractPayload(event domain.DomainEvent) (*sharedEvents.InvoiceCreatedEvent, error) {
	return decodeInvoiceCreated(event)
}

// isLockTimeout reports a Postgres lock_timeout cancellation (SQLSTATE 55P03).
func isLockTimeout(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "55P03"
}
