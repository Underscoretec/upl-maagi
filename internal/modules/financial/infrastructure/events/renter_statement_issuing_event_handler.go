package events

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"maagi/internal/shared/domain"
	sharedEvents "maagi/internal/shared/events"
	"maagi/internal/shared/infrastructure/database"
	"maagi/internal/shared/infrastructure/messaging/inbox"
)

// RenterStatementIssuer is the narrow port the handler uses to issue the official
// renter statement for a newly-created invoice. Implemented by the financial
// RenterStatementIssuer: flag-gated (dormant by default) and idempotent per
// (lease, period).
type RenterStatementIssuer interface {
	IssueForInvoice(ctx context.Context, invoiceID, tenantID, issuedBy domain.ID) error
}

// RenterStatementIssuingHandler consumes invoice.created and issues the official,
// numbered renter statement (avis d'échéance) for the period — a third,
// independent subscriber on invoice.created alongside InvoicePDFEventHandler and
// InvoiceLedgerPostingHandler. It mirrors the ledger-posting handler exactly:
// runs outside HTTP middleware, so it opens a tenant-scoped RLS context; and
// wraps the work in inbox dedup keyed on data.InvoiceID (NOT event.GetEventID(),
// which InvoiceCreatedEvent fabricates fresh on every call — see the ledger
// handler's doc comment) so at-least-once redelivery short-circuits before
// issuing a second time. The issuer's own FindByLeasePeriod idempotency and the
// statement-number unique index are the race-proof guarantees underneath.
type RenterStatementIssuingHandler struct {
	issuer     RenterStatementIssuer
	pilotPool  *pgxpool.Pool
	logger     domain.Logger
	inboxStore inbox.Store
	noticeLink RentNoticePaymentLinkSender
}

// RentNoticePaymentLinkSender sends the renter a payment link with the notice
// just issued for the invoice's period. Implemented by
// services.RentNoticePaymentLinks; returns a "skipped" error when nothing is
// sent (see IsSkipped).
type RentNoticePaymentLinkSender interface {
	SendForInvoice(ctx context.Context, tenantID, invoiceID domain.ID) (any, error)
	IsSkipped(err error) bool
}

// SetRentNoticePaymentLinkSender wires the payment link sent with each new rent
// notice. Set once the delivery channels exist (route phase); until then no
// link is sent.
func (h *RenterStatementIssuingHandler) SetRentNoticePaymentLinkSender(s RentNoticePaymentLinkSender) {
	h.noticeLink = s
}

// NewRenterStatementIssuingHandler constructs the handler. logger may be nil.
func NewRenterStatementIssuingHandler(issuer RenterStatementIssuer, pilotPool *pgxpool.Pool, logger domain.Logger, inboxStore inbox.Store) *RenterStatementIssuingHandler {
	return &RenterStatementIssuingHandler{issuer: issuer, pilotPool: pilotPool, logger: logger, inboxStore: inboxStore}
}

// GetEventType satisfies domain.EventHandler.
func (h *RenterStatementIssuingHandler) GetEventType() string { return "invoice.created" }

// GetHandlerName is used in registration logs and as the InboxStore dedup key
// (handler_name), so it MUST stay stable across releases.
func (h *RenterStatementIssuingHandler) GetHandlerName() string {
	return "financial.RenterStatementIssuingHandler"
}

// Handle issues the renter statement for the created invoice. No-op when: the
// event was already processed by this handler (inbox dedup), the issuer's flag
// is off, the invoice is not an invoice-first lease charge, or a statement was
// already issued for the period.
func (h *RenterStatementIssuingHandler) Handle(ctx context.Context, event domain.DomainEvent) error {
	data, err := h.extractPayload(event)
	if err != nil {
		return fmt.Errorf("failed to extract invoice.created payload: %w", err)
	}

	// NOTE: imports are NOT excluded here (unlike the PDF handler). The avis is the
	// per-period customer document, so every billed period — imported or
	// go-forward — needs a statement RECORD with its official AVIS- number
	// (otherwise an imported period's avis has no statement number to show). The
	// record is cheap; the PDF stays lazy — the PDF handler still skips imports
	// (AutoGeneratePDF=false), so previews/sends render the avis on demand rather
	// than eagerly rendering thousands.

	if h.logger != nil {
		h.logger.Info("Issuing renter statement from invoice.created event",
			domain.Field{Key: "invoice_id", Value: data.InvoiceID.String()},
			domain.Field{Key: "tenant_id", Value: data.TenantID.String()})
	}

	// Open a tenant-scoped pgx RLS context (event handlers run outside HTTP
	// middleware). The issuer's own mutation set (idempotency probe + number
	// reservation + persist) runs on its pgx tx via IssueForInvoice→issueOnPgxTx,
	// and gatherStatement's resolveRenterAccount read goes through the pgx
	// RenterAccountRepository, which enlists in this ambient tenant tx — so the
	// account read is correctly tenant-scoped.
	issue := func(rlsCtx context.Context) error {
		return database.RunInTenantTx(rlsCtx, h.pilotPool, data.TenantID.String(), database.RoleAppUser,
			func(innerCtx context.Context, _ pgx.Tx) error {
				return h.issuer.IssueForInvoice(innerCtx, data.InvoiceID, data.TenantID, data.CreatedBy)
			})
	}

	if h.inboxStore == nil {
		if err := issue(ctx); err != nil {
			return err
		}
		h.sendPaymentLink(ctx, data)
		return nil
	}

	// data.InvoiceID, not event.GetEventID() (fabricated fresh per call for this
	// event type) — mirrors InvoiceLedgerPostingHandler.
	messageID := data.InvoiceID.String()
	payload, err := json.Marshal(event.GetPayload())
	if err != nil {
		return fmt.Errorf("failed to marshal invoice.created payload for inbox dedup: %w", err)
	}

	if err := h.inboxStore.ProcessIdempotent(
		ctx,
		data.TenantID.String(),
		messageID,
		h.GetHandlerName(),
		event.GetEventType(),
		payload,
		issue,
	); err != nil {
		return err
	}
	h.sendPaymentLink(ctx, data)
	return nil
}

// sendPaymentLink sends the renter a payment link with the notice, once the
// notice is committed. Imported invoices (AutoGeneratePDF=false: a bulk legacy
// import) never get one. Best-effort: a failure is logged, never retried by the
// event (the agency can always send a link by hand); a replayed event sends
// nothing more (one link per notice).
func (h *RenterStatementIssuingHandler) sendPaymentLink(ctx context.Context, data *sharedEvents.InvoiceCreatedEvent) {
	if h.noticeLink == nil || !data.AutoGeneratePDF {
		return
	}
	tenantCtx := database.ContextWithTenant(ctx, data.TenantID.String())
	var sendErr error
	err := database.RunInTenantTx(tenantCtx, h.pilotPool, data.TenantID.String(), database.RoleAppUser,
		func(innerCtx context.Context, _ pgx.Tx) error {
			_, sendErr = h.noticeLink.SendForInvoice(innerCtx, data.TenantID, data.InvoiceID)
			return nil
		})
	if err == nil {
		err = sendErr
	}
	if h.logger == nil {
		return
	}
	fields := []domain.Field{
		{Key: "invoice_id", Value: data.InvoiceID.String()},
		{Key: "tenant_id", Value: data.TenantID.String()},
	}
	switch {
	case err == nil:
		h.logger.Info("Sent payment link with rent notice", fields...)
	case h.noticeLink.IsSkipped(err):
		h.logger.Info("No payment link with rent notice", append(fields, domain.Field{Key: "reason", Value: err.Error()})...)
	default:
		h.logger.Warn("Payment link with rent notice could not be sent", append(fields, domain.Field{Key: "error", Value: err.Error()})...)
	}
}

func (h *RenterStatementIssuingHandler) extractPayload(event domain.DomainEvent) (*sharedEvents.InvoiceCreatedEvent, error) {
	return decodeInvoiceCreated(event)
}
