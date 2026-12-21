package services

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"maagi/internal/modules/financial/domain"
	"maagi/internal/shared/application/persistence"
	"maagi/internal/shared/documentrender"
	sharedDomain "maagi/internal/shared/domain"
	"maagi/internal/shared/infrastructure/database"
)

// ReceiptIssuer issues the official, numbered payment receipt when a payment
// reaches `completed` — the receipt-side twin of RenterStatementIssuer. Unlike
// the statement it is NOT flag-gated and NOT billing-mode gated: every
// completed payment gets a receipt, invoice-first or schedule-mode, self-service
// or agency-recorded. A payment with no resolvable invoice/lease/renter context
// still gets a "basic" receipt — it just carries less context (ClientID/LeaseID
// stay nil) and the PDF cannot later be rendered through the lease-receipt
// assembler for that case (see PaymentHandler.GetMyPaymentReceipt).
//
// Idempotent per payment via FindByPaymentIDCtx (the same atomic tx that
// reserves the number and persists the row) — redelivery of payment.completed
// never mints a second receipt. The caller (PaymentCompletedReceiptHandler)
// additionally dedups via the inbox (event_id, handler_name), so this is a
// belt-and-braces guard, not the only one.
//
// Best-effort: a missing/unloadable payment logs a warning and returns nil
// (skip, don't crash the event handler); only a genuine numbering/persist
// failure returns an error, so the at-least-once handler retries it.
type ReceiptIssuer struct {
	payments      domain.PaymentRepository
	invoiceLookup InvoiceLookupForPaymentApplication // optional; resolves ClientID from the payment's invoice
	numberer      *ReceiptNumberer
	logger        sharedDomain.Logger

	// sqlc pilot WRITE path — the atomic mutation (idempotency probe + number
	// reservation + persist) runs on ONE TxManager.WithinTenantTx, mirroring
	// RenterStatementIssuer. Mandatory in every runtime that issues receipts
	// (Phase 0 — §5.5a; GORM plays no part here).
	tx        persistence.TxManager
	pgxWriter ReceiptPgxWriter

	// Optional: renders and saves the PDF right after issuance for online
	// payments (see receipt_document.go).
	docRenderer ReceiptDocumentRenderer
	docWriter   ReceiptDocumentIDWriter

	// Optional: when set, the PDF is rendered (and a new payment-link receipt
	// sent) by a background render job instead of in the event handler.
	renderQueue documentrender.Queue

	// delivery sends a newly issued receipt to the renter (payment links).
	// Set late, once the delivery channels exist (route phase).
	delivery atomic.Pointer[receiptDeliveryHolder]
}

// ReceiptDeliverer sends a newly issued receipt to the renter. Best-effort:
// errors are logged by the issuer.
type ReceiptDeliverer interface {
	DeliverReceipt(ctx context.Context, tenantID sharedDomain.ID, payment *domain.Payment, receipt *domain.Receipt) error
}

type receiptDeliveryHolder struct{ d ReceiptDeliverer }

// SetReceiptDelivery wires the delivery of newly issued receipts for payments
// made through a payment link. Safe to call while events are processed.
func (i *ReceiptIssuer) SetReceiptDelivery(d ReceiptDeliverer) {
	i.delivery.Store(&receiptDeliveryHolder{d: d})
}

// ReceiptPgxWriter is the write-path capability the issuer uses: the
// idempotency probe and the persist, both ctx-only so each enlists in the
// transaction carried by ctx (opened by TxManager.WithinTenantTx). Implemented
// structurally by the pgx receipt repository (repositories.ReceiptRepository).
type ReceiptPgxWriter interface {
	FindByPaymentIDCtx(ctx context.Context, paymentID sharedDomain.ID) (*domain.Receipt, error)
	Create(ctx context.Context, receipt *domain.Receipt) error
}

// NewReceiptIssuer wires the issuer. invoiceLookup may be nil — a receipt is
// then always "basic" (no ClientID resolution).
func NewReceiptIssuer(
	payments domain.PaymentRepository,
	invoiceLookup InvoiceLookupForPaymentApplication,
	numberer *ReceiptNumberer,
	logger sharedDomain.Logger,
) *ReceiptIssuer {
	return &ReceiptIssuer{
		payments:      payments,
		invoiceLookup: invoiceLookup,
		numberer:      numberer,
		logger:        logger,
	}
}

// WithSQLCPilot wires the sqlc pilot WRITE path. Returns the receiver for
// chaining.
func (i *ReceiptIssuer) WithSQLCPilot(tx persistence.TxManager, writer ReceiptPgxWriter) *ReceiptIssuer {
	i.tx = tx
	i.pgxWriter = writer
	return i
}

// WithDocuments renders and saves the receipt PDF at issuance for payments the
// renter made online (portal or payment link). Returns the receiver.
func (i *ReceiptIssuer) WithDocuments(renderer ReceiptDocumentRenderer, writer ReceiptDocumentIDWriter) *ReceiptIssuer {
	i.docRenderer = renderer
	i.docWriter = writer
	return i
}

// WithRenderQueue renders the receipt PDF of online payments in a background
// job (documentrender.KindPaymentReceipt, run by RenderReceipt). Returns the
// receiver.
func (i *ReceiptIssuer) WithRenderQueue(q documentrender.Queue) *ReceiptIssuer {
	i.renderQueue = q
	return i
}

// receiptDeliverVariant marks a render job whose receipt is sent to the renter
// once rendered: a newly issued receipt of a payment-link payment.
const receiptDeliverVariant = "deliver"

func (i *ReceiptIssuer) warn(msg string, fields ...sharedDomain.Field) {
	if i.logger != nil {
		i.logger.Warn(msg, fields...)
	}
}

func (i *ReceiptIssuer) info(msg string, fields ...sharedDomain.Field) {
	if i.logger != nil {
		i.logger.Info(msg, fields...)
	}
}

// IssueForPayment issues (or, if already issued, no-ops on) the receipt for a
// completed payment. No-op (nil) when the payment cannot be loaded, is not
// (yet) completed, or a receipt already exists for it.
func (i *ReceiptIssuer) IssueForPayment(ctx context.Context, paymentID, tenantID sharedDomain.ID) error {
	if i.tx == nil || i.pgxWriter == nil || i.numberer == nil {
		return nil // write path not wired
	}

	// Scope the context to the event's tenant. This handler runs off the async
	// payment.completed consumer, whose ctx carries no tenant — the RLS-aware
	// repositories (GetByID via RunInTenantTx, the invoice lookup, and the
	// WithinTenantTx write below) all derive the tenant from the context and
	// refuse to run unscoped. Mirrors the sibling payment_service read paths.
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	payment, err := i.payments.GetByID(ctx, paymentID)
	if err != nil {
		i.warn("receipt issuance: could not load payment, skipping",
			sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return nil
	}
	if payment == nil {
		i.warn("receipt issuance: payment not found, skipping",
			sharedDomain.Field{Key: "payment_id", Value: paymentID.String()})
		return nil
	}
	if payment.Status != domain.PaymentStatusCompleted {
		return nil // only completed payments get a receipt
	}
	if payment.TenantID != tenantID {
		i.warn("receipt issuance: payment tenant mismatch, skipping",
			sharedDomain.Field{Key: "payment_id", Value: paymentID.String()})
		return nil
	}

	// Resolve the invoice's billing party (ClientID), when the payment targets
	// one (renter self-service). A payment with no invoice, or a lookup miss,
	// still gets a "basic" receipt with ClientID left nil.
	var clientID *sharedDomain.ID
	if payment.InvoiceID != nil && !payment.InvoiceID.IsEmpty() && i.invoiceLookup != nil {
		if invoice, ferr := i.invoiceLookup.FindByID(ctx, tenantID, *payment.InvoiceID); ferr == nil && invoice != nil {
			cid := invoice.ClientID
			clientID = &cid
		} else if ferr != nil {
			i.warn("receipt issuance: failed to resolve invoice billing party, issuing a basic receipt",
				sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
				sharedDomain.Field{Key: "invoice_id", Value: payment.InvoiceID.String()},
				sharedDomain.Field{Key: "error", Value: ferr.Error()})
		}
	}
	// A lease-level payment (toward the account, in advance, or through a
	// payment link) has no invoice: its renter is stamped on the payment.
	if clientID == nil && (payment.InvoiceID == nil || payment.InvoiceID.IsEmpty()) {
		if rid, ok := renterProfileFromMetadata(payment.Metadata); ok {
			clientID = &rid
		}
	}

	// The readable code is a READ — resolve it BEFORE opening the write tx so
	// only the scheme read + counter reservation happen in-tx. Prefer the
	// resolved renter; fall back to the payment id for a basic receipt so the
	// entity-aware template never renders an empty segment.
	codeSource := paymentID
	if clientID != nil {
		codeSource = *clientID
	}
	code := i.numberer.ResolveCode(ctx, tenantID, codeSource)

	issuedAt := time.Now().UTC()
	if payment.CompletedAt != nil {
		issuedAt = *payment.CompletedAt
	}
	systemUser, _ := sharedDomain.ParseID(sharedDomain.SystemUserID)

	var issued *domain.Receipt
	created := false
	err = i.tx.WithinTenantTx(ctx, tenantID.String(),
		func(ctx context.Context) error {
			// Idempotency probe on the SAME tx that reserves + persists.
			existing, err := i.pgxWriter.FindByPaymentIDCtx(ctx, payment.ID)
			if err != nil {
				return fmt.Errorf("receipt issuance: idempotency probe for payment %s: %w", paymentID, err)
			}
			if existing != nil {
				issued = existing
				return nil // already issued — idempotent no-op
			}

			number, err := i.numberer.Next(ctx, tenantID, code, docRef(payment.ContractID, payment.PropertyID, nil))
			if err != nil {
				return fmt.Errorf("receipt issuance: reserve number for payment %s: %w", paymentID, err)
			}

			receipt := &domain.Receipt{
				BaseEntity:    sharedDomain.NewBaseEntity(sharedDomain.NewID(), tenantID, systemUser),
				ReceiptNumber: number,
				PaymentID:     payment.ID,
				ClientID:      clientID,
				LeaseID:       payment.ContractID,
				InvoiceID:     payment.InvoiceID,
				PropertyID:    payment.PropertyID,
				Amount:        payment.Amount,
				PaymentMethod: string(payment.PaymentMethod),
				Provider:      payment.Provider,
				IssuedAt:      issuedAt,
			}
			if err := i.pgxWriter.Create(ctx, receipt); err != nil {
				return fmt.Errorf("receipt issuance: persist receipt for payment %s: %w", paymentID, err)
			}

			i.info("issued payment receipt",
				sharedDomain.Field{Key: "receipt_number", Value: number},
				sharedDomain.Field{Key: "payment_id", Value: paymentID.String()},
				sharedDomain.Field{Key: "amount", Value: receipt.Amount.Amount})
			issued = receipt
			created = true
			return nil
		})
	if err != nil {
		return err
	}
	if i.queueDocument(ctx, tenantID, payment, issued, created) {
		return nil
	}
	i.saveDocument(ctx, tenantID, payment, issued)
	if created {
		i.deliver(ctx, tenantID, payment, issued)
	}
	return nil
}

// wantsDocumentAtIssuance: the receipt PDF is rendered at issuance for payments
// the renter made online, and for payments the agency recorded asking for the
// receipt; other receipts render on first download.
func wantsDocumentAtIssuance(p *domain.Payment) bool {
	return IsOnlineRenterPayment(p) || p.WantsReceiptDocument()
}

// queueDocument queues the PDF render of an online payment's receipt, to be
// sent once rendered when it is new and came through a payment link. Reports
// whether it was queued; when it was not (no queue, or the queue failed), the
// caller renders and sends now, so a newly issued receipt is never left unsent.
func (i *ReceiptIssuer) queueDocument(ctx context.Context, tenantID sharedDomain.ID, payment *domain.Payment, receipt *domain.Receipt, created bool) bool {
	if i.renderQueue == nil || i.docRenderer == nil || receipt == nil || !wantsDocumentAtIssuance(payment) {
		return false
	}
	variant := ""
	if created && paymentChannel(payment) == PaymentChannelPaymentLink {
		variant = receiptDeliverVariant
	}
	err := i.renderQueue.Enqueue(ctx, documentrender.Request{
		Kind: documentrender.KindPaymentReceipt, TenantID: tenantID, EntityID: payment.ID,
		Variant: variant, Label: receipt.ReceiptNumber,
	})
	if err != nil {
		i.warn("receipt issuance: could not queue the receipt PDF; rendering it now",
			sharedDomain.Field{Key: "payment_id", Value: payment.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
		return false
	}
	return true
}

// RenderReceipt is the render task of documentrender.KindPaymentReceipt: it
// renders and saves the PDF of the receipt of payment req.EntityID and, for a
// job marked to deliver, then sends the receipt to the renter. A render error
// is returned so the job retries; the receipt is sent only after its PDF
// exists, and a send failure is logged (never retried, so never sent twice).
func (i *ReceiptIssuer) RenderReceipt(ctx context.Context, req documentrender.Request) error {
	if i.tx == nil || i.pgxWriter == nil {
		return fmt.Errorf("receipt rendering is not available")
	}
	tenantID := req.TenantID
	ctx = database.ContextWithTenant(ctx, tenantID.String())

	payment, err := i.payments.GetByID(ctx, req.EntityID)
	if err != nil {
		return fmt.Errorf("receipt render: load payment %s: %w", req.EntityID, err)
	}
	if payment == nil {
		return fmt.Errorf("receipt render: payment %s not found", req.EntityID)
	}
	var receipt *domain.Receipt
	if err := i.tx.WithinTenantTx(ctx, tenantID.String(), func(ctx context.Context) error {
		r, ferr := i.pgxWriter.FindByPaymentIDCtx(ctx, payment.ID)
		receipt = r
		return ferr
	}); err != nil {
		return fmt.Errorf("receipt render: load receipt of payment %s: %w", payment.ID, err)
	}
	if receipt == nil {
		return fmt.Errorf("receipt render: payment %s has no receipt", payment.ID)
	}
	if _, err := EnsureReceiptDocument(ctx, i.docRenderer, i.docWriter, tenantID, receipt); err != nil {
		return err
	}
	if req.Variant == receiptDeliverVariant {
		i.deliver(ctx, tenantID, payment, receipt)
	}
	return nil
}

// deliver sends a newly issued receipt to the renter when the payment was made
// through a payment link (portal payers find it in the portal). Only on first
// issuance, so a replayed event never sends it twice.
func (i *ReceiptIssuer) deliver(ctx context.Context, tenantID sharedDomain.ID, payment *domain.Payment, receipt *domain.Receipt) {
	h := i.delivery.Load()
	if h == nil || h.d == nil || paymentChannel(payment) != PaymentChannelPaymentLink {
		return
	}
	if err := h.d.DeliverReceipt(ctx, tenantID, payment, receipt); err != nil {
		i.warn("receipt issuance: receipt not sent to the renter",
			sharedDomain.Field{Key: "payment_id", Value: payment.ID.String()},
			sharedDomain.Field{Key: "reason", Value: err.Error()})
		return
	}
	i.info("sent payment receipt to the renter",
		sharedDomain.Field{Key: "receipt_number", Value: receipt.ReceiptNumber},
		sharedDomain.Field{Key: "payment_id", Value: payment.ID.String()})
}

// saveDocument renders and saves the receipt PDF (see wantsDocumentAtIssuance),
// after the receipt is committed. Best-effort: on failure the PDF is rendered the
// first time the receipt is opened.
func (i *ReceiptIssuer) saveDocument(ctx context.Context, tenantID sharedDomain.ID, payment *domain.Payment, receipt *domain.Receipt) {
	if i.docRenderer == nil || receipt == nil || !wantsDocumentAtIssuance(payment) {
		return
	}
	if _, err := EnsureReceiptDocument(ctx, i.docRenderer, i.docWriter, tenantID, receipt); err != nil {
		i.warn("receipt issuance: could not render the receipt PDF; it will be rendered on first download",
			sharedDomain.Field{Key: "payment_id", Value: payment.ID.String()},
			sharedDomain.Field{Key: "error", Value: err.Error()})
	}
}
