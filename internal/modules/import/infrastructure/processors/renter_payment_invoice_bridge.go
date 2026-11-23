package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// PaymentCorrelator settles a payment against invoices.
// *financialServices.PaymentCorrelationService satisfies it.
type PaymentCorrelator interface {
	CorrelatePayment(ctx context.Context, in financialServices.CorrelatePaymentInput) (financialServices.CorrelatePaymentResult, error)
}

// InvoicePaymentBridge (inline mode) upserts the legacy invoice named on a
// payment row and correlates the payment to it. Optional on the renter-payment
// processor; invoked only when the row carries an invoice_* block.
type InvoicePaymentBridge struct {
	writer      LegacyInvoiceWriter
	correlator  PaymentCorrelator
	idMode      financialServices.LegacyIDMode
	onCollision financialServices.CollisionPolicy
}

// NewInvoicePaymentBridge wires the bridge (defaults: regenerate / error).
func NewInvoicePaymentBridge(writer LegacyInvoiceWriter, correlator PaymentCorrelator) *InvoicePaymentBridge {
	return &InvoicePaymentBridge{
		writer: writer, correlator: correlator,
		idMode: financialServices.LegacyIDRegenerate, onCollision: financialServices.CollisionError,
	}
}

// WithOptions sets the per-import id/collision policy (from job options).
func (b *InvoicePaymentBridge) WithOptions(idMode financialServices.LegacyIDMode, onCollision financialServices.CollisionPolicy) *InvoicePaymentBridge {
	if idMode != "" {
		b.idMode = idMode
	}
	if onCollision != "" {
		b.onCollision = onCollision
	}
	return b
}

// InlineInvoiceInput is the resolved data for one row's upsert + correlate.
type InlineInvoiceInput struct {
	TenantID, By, ClientID  domain.ID
	ClientName, ClientEmail string
	LeaseID                 *domain.ID
	PaymentID               domain.ID
	AmountPaid              domain.Money
	At                      time.Time
	Method, ReceiptRef      string

	LegacyID    string
	BillingRole financialDomain.BillingRole
	Currency    string
	IssueDate   time.Time
	DueDate     time.Time
	periodStart *time.Time
	periodEnd   *time.Time
	TotalAmount *domain.Money
	Lines       []financialServices.LegacyInvoiceLine
}

// Settle upserts the invoice and correlates the payment to it. Returns the
// invoice id (zero when a collision policy skipped creation).
func (b *InvoicePaymentBridge) Settle(ctx context.Context, in InlineInvoiceInput) (domain.ID, error) {
	spec := financialServices.LegacyInvoiceSpec{
		TenantID: in.TenantID, By: in.By, ClientID: in.ClientID,
		ClientName: in.ClientName, ClientEmail: in.ClientEmail,
		LegacyID: in.LegacyID, Type: financialDomain.InvoiceTypeRental,
		BillingRole: in.BillingRole, Currency: in.Currency, LeaseID: in.LeaseID,
		IssueDate: in.IssueDate, DueDate: in.DueDate,
		PeriodStart: in.periodStart, PeriodEnd: in.periodEnd,
		Lines: in.Lines, TotalAmount: in.TotalAmount,
	}
	res, err := b.writer.UpsertLegacyInvoice(ctx, spec, financialServices.UpsertOptions{IDMode: b.idMode, OnCollision: b.onCollision})
	if err != nil {
		return domain.ID{}, fmt.Errorf("upsert invoice: %w", err)
	}
	if res.Invoice == nil {
		return domain.ID{}, nil // collision policy skipped
	}
	invoiceID := res.Invoice.ID
	if in.AmountPaid.Amount > 0 {
		if _, err := b.correlator.CorrelatePayment(ctx, financialServices.CorrelatePaymentInput{
			PaymentID: in.PaymentID, TenantID: in.TenantID, ClientID: in.ClientID, By: in.By,
			Amount: in.AmountPaid, At: in.At, Method: in.Method, ReceiptRef: in.ReceiptRef, InvoiceID: &invoiceID,
		}); err != nil {
			return invoiceID, fmt.Errorf("correlate payment: %w", err)
		}
	}
	return invoiceID, nil
}

// WithInvoiceBridge wires the optional inline-invoice bridge.
func (p *RenterPaymentImportProcessor) WithInvoiceBridge(b *InvoicePaymentBridge) *RenterPaymentImportProcessor {
	p.invoiceBridge = b
	return p
}

// maybeSettleInlineInvoice upserts + correlates the legacy invoice named on a
// payment row (invoice_* block). Non-fatal: failures are logged so an invoice
// hiccup never fails the payment import.
//
// IF-10 record+flag: for an invoice-mode lease the invoice ledger is the source
// of truth, so a payment that can't be tied to an invoice (no invoice block, or
// a settlement failure) is flagged ledger_status='unlinked' — the payment is
// still recorded, but surfaced on the reconciliation worklist rather than
// silently diverging. Schedule-mode leases keep the plain dual-run shadow
// behavior (rent_payments authoritative), so they are never flagged.
func (p *RenterPaymentImportProcessor) maybeSettleInlineInvoice(
	ctx context.Context,
	record map[string]string,
	payment *rentalDomain.RentPayment,
	lease *rentalDomain.Lease,
	tenantID, userID domain.ID,
) {
	if p.invoiceBridge == nil {
		return // inline-invoice feeder not active in this processor — nothing to link against
	}
	legacyID := strings.TrimSpace(record["legacy_invoice_id"])
	if legacyID == "" {
		p.invSkipped++
		p.flagUnlinkedIfInvoiceMode(ctx, payment, lease, "no invoice reference on payment row", tenantID)
		return // no inline invoice block on this row (payment-only)
	}

	renter, err := p.resolveRenterForInvoice(ctx, record, lease, tenantID)
	if err != nil || renter == nil {
		p.invFailed++
		fmt.Printf("Warning: inline invoice %s skipped (renter unresolved): %v\n", legacyID, err)
		p.flagUnlinkedIfInvoiceMode(ctx, payment, lease, fmt.Sprintf("renter unresolved for invoice %s", legacyID), tenantID)
		return
	}
	// The invoice ClientID identifies the renter. Imported renters have no linked
	// user account (UserID nil), so fall back to the renter PROFILE id — invoice
	// client_id has no FK to users, and the client name/email are stored
	// denormalised from the profile below. Prefer the user account when present.
	clientID := renter.ID
	if renter.UserID != nil {
		clientID = *renter.UserID
	}

	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = payment.AmountPaid.Currency
	}
	issueDate := time.Now().UTC()
	if v := strings.TrimSpace(record["invoice_issue_date"]); v != "" {
		if d, e := parseDate(v); e == nil {
			issueDate = d
		}
	} else if payment.PaidDate != nil {
		issueDate = *payment.PaidDate
	}
	dueDate := issueDate
	if v := strings.TrimSpace(record["invoice_due_date"]); v != "" {
		if d, e := parseDate(v); e == nil {
			dueDate = d
		}
	}
	// The allocation is dated by when the PAYMENT was received (paid_date), not the
	// invoice issue date — so multiple payments settling one invoice each keep
	// their own date in the ledger + the invoice "Payments applied" view. Falls
	// back to the issue date when the payment carries no paid date.
	paymentDate := issueDate
	if payment.PaidDate != nil {
		paymentDate = *payment.PaidDate
	}
	leaseID := lease.ID

	// Stable-reference enforcement (proposal 18 slice 3): the receipt reference is
	// the payment-idempotency key (slices 1/2). An invoice-mode payment that
	// settles an invoice with no transaction_reference produces an un-keyed
	// allocation, so a re-import would double-settle it. We still settle (the
	// import must not drop the payment), but count + warn loudly so the operator
	// supplies stable references before treating the import as re-runnable.
	receiptRef := strings.TrimSpace(record["transaction_reference"])
	if receiptRef == "" && lease.BillingMode == rentalDomain.BillingModeInvoice {
		p.invNoStableRef++
		fmt.Printf("Warning: invoice-mode payment for lease %s settling invoice %s has no transaction_reference — not re-import-safe (a re-run would double-settle it)\n",
			lease.ID, legacyID)
	}

	in := InlineInvoiceInput{
		TenantID: tenantID, By: userID, ClientID: clientID,
		ClientName: renter.GetFullName(), ClientEmail: renter.Email, LeaseID: &leaseID,
		PaymentID: payment.ID, AmountPaid: payment.AmountPaid, At: paymentDate,
		Method: strings.TrimSpace(record["payment_method"]), ReceiptRef: receiptRef,
		LegacyID: legacyID, BillingRole: parseBillingRole(record["invoice_billing_role"]),
		Currency: currency, IssueDate: issueDate, DueDate: dueDate,
		periodStart: optionalDate(record["invoice_period_start"]),
		periodEnd:   optionalDate(record["invoice_period_end"]),
	}
	if li := strings.TrimSpace(record["invoice_line_items"]); li != "" {
		if lines, e := parseInvoiceLines(li, currency); e == nil {
			in.Lines = lines
		}
	}
	if in.Lines == nil {
		if v := strings.TrimSpace(record["invoice_total"]); v != "" {
			if amt, e := parseAmount(v); e == nil {
				m, _ := domain.NewMoney(float64(amt), currency)
				in.TotalAmount = &m
			}
		}
	}
	if in.Lines == nil && in.TotalAmount == nil {
		p.invSkipped++
		fmt.Printf("Warning: inline invoice %s has no total or line items; skipped\n", legacyID)
		p.flagUnlinkedIfInvoiceMode(ctx, payment, lease, fmt.Sprintf("invoice %s has no total or line items", legacyID), tenantID)
		return
	}
	if _, err := p.invoiceBridge.Settle(ctx, in); err != nil {
		p.invFailed++
		fmt.Printf("Warning: inline invoice settlement failed for %s (payment %s): %v\n", legacyID, payment.ID, err)
		p.flagUnlinkedIfInvoiceMode(ctx, payment, lease, fmt.Sprintf("invoice %s settlement failed: %v", legacyID, err), tenantID)
		return
	}
	p.invCreated++
}

// flagUnlinkedIfInvoiceMode records the record+flag outcome (IF-10): for an
// invoice-mode lease whose payment could not be tied to an invoice, mark the
// payment ledger_status='unlinked' (with a reason in Metadata) and persist, so
// it lands on the reconciliation worklist instead of silently diverging from the
// invoice ledger. No-op for schedule-mode leases (plain dual-run shadow).
func (p *RenterPaymentImportProcessor) flagUnlinkedIfInvoiceMode(ctx context.Context, payment *rentalDomain.RentPayment, lease *rentalDomain.Lease, reason string, tenantID domain.ID) {
	if lease == nil || lease.BillingMode != rentalDomain.BillingModeInvoice || payment == nil {
		return
	}
	payment.MarkUnlinked(reason)
	p.invUnlinked++
	if err := p.paymentRepo.Update(ctx, payment); err != nil {
		fmt.Printf("Warning: failed to flag payment %s as unlinked (invoice-mode: %s): %v\n", payment.ID, reason, err)
	}
}

func (p *RenterPaymentImportProcessor) resolveRenterForInvoice(ctx context.Context, record map[string]string, lease *rentalDomain.Lease, tenantID domain.ID) (*rentalDomain.RenterProfile, error) {
	if p.renterRepo == nil {
		return nil, fmt.Errorf("renter repo not wired")
	}
	if code := strings.TrimSpace(record["renter_code"]); code != "" {
		return p.renterRepo.GetByRenterCode(ctx, code, tenantID)
	}
	if lease != nil && lease.RenterID != nil {
		return p.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
	}
	return nil, fmt.Errorf("no renter_code and lease has no renter")
}
