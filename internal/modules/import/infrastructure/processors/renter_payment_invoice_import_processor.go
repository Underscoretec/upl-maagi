package processors

import (
	"context"
	"fmt"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// InvoicePaymentRecorder is the financial-side port the invoice-native importer
// uses to record a received payment as a financial.payments row (the join point)
// and settle it — or, when it can't be tied to an invoice, record it flagged for
// reconciliation. Satisfied by *financialServices.InvoicePaymentService.
type InvoicePaymentRecorder interface {
	RecordInvoicePayment(ctx context.Context, in financialServices.RecordInvoicePaymentInput) (financialServices.RecordInvoicePaymentResult, error)
	RecordUnlinkedPayment(ctx context.Context, in financialServices.RecordInvoicePaymentInput, reason string) (sharedDomain.ID, error)
}

// RenterPaymentInvoiceImportProcessor is the invoice-native renter-payment
// importer (IF-11 Phase A). Unlike the legacy RenterPaymentImportProcessor it
// writes NO rental.rent_payments shadow row: each payment becomes a
// financial.payments row (the payment identity + join point), settles its invoice
// via allocation (so payment_allocations.payment_id → financial.payments,
// consistent with the go-forward endpoint), and un-attributable payments are
// recorded flagged needs-reconciliation on financial.payments. Registered
// alongside the legacy processor — operators pick the entity type per job, so
// rollback is "use the legacy renter_payments importer". See doc 19.
type RenterPaymentInvoiceImportProcessor struct {
	writer   LegacyInvoiceWriter
	resolver InvoiceClientResolver
	recorder InvoicePaymentRecorder
	// chargePoster (optional) posts the renter-AR charge leg for an invoice this
	// processor creates INLINE (one not already present from the dedicated invoice
	// import). Without it, a payment settles an inline-created invoice but the
	// invoice's charge leg never posts, so the renter ledger is short one charge
	// (observed on KCRA: invoices referenced by payments but absent from the
	// invoice file, e.g. AE0677.25/0015). Nil → skip (unchanged behaviour).
	chargePoster InvoiceChargePoster

	idMode      financialServices.LegacyIDMode
	onCollision financialServices.CollisionPolicy

	// legacy provides server-side legacy-id resolution (no export/bundle): when a row carries legacy ids
	// and lease_id is blank, the lease is resolved via the per-job prefetch and passed to the resolver.
	legacy legacyLeaseResolution

	// Per-job diagnostics.
	settled     int
	unlinked    int
	noStableRef int
}

// WithLegacyResolver wires server-side legacy-id resolution. Nil-safe; returns the receiver.
func (p *RenterPaymentInvoiceImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *RenterPaymentInvoiceImportProcessor {
	p.legacy.setResolver(r)
	return p
}

// NewRenterPaymentInvoiceImportProcessor wires the processor.
func NewRenterPaymentInvoiceImportProcessor(writer LegacyInvoiceWriter, resolver InvoiceClientResolver, recorder InvoicePaymentRecorder) *RenterPaymentInvoiceImportProcessor {
	return &RenterPaymentInvoiceImportProcessor{
		writer:      writer,
		resolver:    resolver,
		recorder:    recorder,
		idMode:      financialServices.LegacyIDRegenerate,
		onCollision: financialServices.CollisionError,
	}
}

// WithChargePoster wires the inline charge poster (nil-safe). When set, an invoice
// this processor creates inline (not already present) gets its renter-AR charge leg
// posted synchronously, mirroring the dedicated invoice import.
func (p *RenterPaymentInvoiceImportProcessor) WithChargePoster(cp InvoiceChargePoster) *RenterPaymentInvoiceImportProcessor {
	p.chargePoster = cp
	return p
}

var _ importDomain.ImportProcessor = (*RenterPaymentInvoiceImportProcessor)(nil)

func (p *RenterPaymentInvoiceImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeRenterPaymentsInvoice
}

func (p *RenterPaymentInvoiceImportProcessor) SupportsOperation(op importDomain.Operation) bool {
	return op == importDomain.OperationCreate || op == importDomain.OperationUpsert
}

func (p *RenterPaymentInvoiceImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:       importDomain.EntityTypeRenterPaymentsInvoice,
		DisplayName:      "Renter Payments (invoice-native)",
		Description:      "Import historical renter payments the invoice-first way: each payment becomes a financial.payments row that settles its invoice via allocation (no rent_payments shadow). Requires invoice-mode leases. Supply a stable transaction_reference so re-imports are idempotent.",
		SupportedFormats: []string{"csv"},
		Fields: []importDomain.TemplateField{
			{Name: "renter_code", DisplayName: "Renter Code", Required: false, DataType: "string", Description: "Renter code. At least one of lease_id / renter_code is required.", Example: "RNT-0042"},
			{Name: "lease_id", DisplayName: "Lease ID", Required: false, DataType: "string", Description: "Lease UUID or number.", Example: "L-KCRA-1042"},
			{Name: "amount_paid", DisplayName: "Amount Paid", Required: true, DataType: "number", Description: "Amount received (whole units).", Example: "200000"},
			{Name: "currency", DisplayName: "Currency", Required: false, DataType: "string", Description: "ISO 4217 code. Defaults to the invoice/lease currency.", Example: "XOF"},
			{Name: "payment_method", DisplayName: "Payment Method", Required: false, DataType: "string", Description: "cash | bank_transfer | mobile_money | check | other.", Example: "cash"},
			{Name: "paid_date", DisplayName: "Paid Date", Required: false, DataType: "date", Description: "Date the payment was received (YYYY-MM-DD).", Example: "2025-03-04"},
			{Name: "transaction_reference", DisplayName: "Transaction Reference", Required: true, DataType: "string", Description: "Stable per-payment reference — the idempotency key. Without it, a re-import cannot be de-duplicated.", Example: "TX-2025-0042"},
			{Name: "legacy_invoice_id", DisplayName: "Invoice (legacy id)", Required: false, DataType: "string", Description: "The invoice this payment settles. When absent, the payment is recorded flagged for reconciliation.", Example: "FAC-2025-0001"},
			{Name: "invoice_issue_date", DisplayName: "Invoice Issue Date", Required: false, DataType: "date", Description: "Issue date for the settled invoice (upserted if new).", Example: "2025-02-15"},
			{Name: "invoice_due_date", DisplayName: "Invoice Due Date", Required: false, DataType: "date", Description: "Due date for the settled invoice.", Example: "2025-03-01"},
			{Name: "invoice_period_start", DisplayName: "Invoice Period Start", Required: false, DataType: "date", Description: "Billed period start.", Example: "2025-03-01"},
			{Name: "invoice_period_end", DisplayName: "Invoice Period End", Required: false, DataType: "date", Description: "Billed period end.", Example: "2025-03-31"},
			{Name: "invoice_total", DisplayName: "Invoice Total", Required: false, DataType: "number", Description: "Invoice total (whole units). Required unless invoice_line_items is provided.", Example: "200000"},
			{Name: "invoice_line_items", DisplayName: "Invoice Line Items", Required: false, DataType: "string", Description: "JSON array of {code,label,kind,quantity,unit_price,amount}.", Example: "[{\"kind\":\"rent\",\"label\":\"Loyer\",\"amount\":200000}]"},
			{Name: "invoice_billing_role", DisplayName: "Invoice Billing Role", Required: false, DataType: "string", Description: "first | recurring | renewal | penalty | adjustment | ad_hoc. Default recurring.", Example: "recurring"},
		},
		SampleData: []map[string]string{
			{
				"renter_code": "RNT-0042", "lease_id": "", "amount_paid": "200000", "currency": "XOF",
				"payment_method": "cash", "paid_date": "2025-03-04", "transaction_reference": "TX-2025-0042",
				"legacy_invoice_id": "FAC-2025-0001", "invoice_issue_date": "2025-02-15", "invoice_due_date": "2025-03-01",
				"invoice_period_start": "2025-03-01", "invoice_period_end": "2025-03-31", "invoice_total": "200000",
				"invoice_line_items": "", "invoice_billing_role": "recurring",
			},
		},
	}
}

// PreProcess reads the per-import legacy-invoice id + collision policy and resets
// diagnostics.
func (p *RenterPaymentInvoiceImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	p.idMode = financialServices.LegacyIDRegenerate
	p.onCollision = financialServices.CollisionError
	p.settled, p.unlinked, p.noStableRef = 0, 0, 0
	if err := p.legacy.prefetch(ctx, job, "renter-payment-invoice"); err != nil {
		return err
	}
	if job == nil {
		return nil
	}
	if v, ok := job.Options["legacy_invoice_id_mode"].(string); ok {
		if m := financialServices.LegacyIDMode(strings.ToLower(strings.TrimSpace(v))); m == financialServices.LegacyIDPreserve || m == financialServices.LegacyIDRegenerate {
			p.idMode = m
		}
	}
	if v, ok := job.Options["on_number_collision"].(string); ok {
		switch financialServices.CollisionPolicy(strings.ToLower(strings.TrimSpace(v))) {
		case financialServices.CollisionSkip:
			p.onCollision = financialServices.CollisionSkip
		case financialServices.CollisionSuffix:
			p.onCollision = financialServices.CollisionSuffix
		case financialServices.CollisionError:
			p.onCollision = financialServices.CollisionError
		}
	}
	return nil
}

// PostProcess surfaces the per-job settlement summary.
func (p *RenterPaymentInvoiceImportProcessor) PostProcess(_ context.Context, _ *importDomain.ImportJob, _ *importDomain.BatchResults) error {
	fmt.Printf("[RenterPaymentInvoiceImport] settled=%d unlinked=%d no_stable_ref=%d\n", p.settled, p.unlinked, p.noStableRef)
	if p.noStableRef > 0 {
		fmt.Printf("[RenterPaymentInvoiceImport] WARNING: %d payment(s) recorded with no transaction_reference — not re-import-safe (a re-run would double-record them). Supply stable references and re-import.\n", p.noStableRef)
	}
	return nil
}

func (p *RenterPaymentInvoiceImportProcessor) ValidateRecord(_ context.Context, record map[string]string) []importDomain.ValidationError {
	var errs []importDomain.ValidationError
	// A legacy lease reference (legacy_lease_id / legacy_lease_number, or legacy_renter_id + legacy_unit_id)
	// is resolved server-side (no export/bundle), so it satisfies the payer requirement on its own.
	if strings.TrimSpace(record["lease_id"]) == "" && strings.TrimSpace(record["renter_code"]) == "" && !hasLegacyLeaseRef(record) {
		errs = append(errs, importDomain.ValidationError{Column: "renter_code", Message: "one of lease_id / renter_code / legacy ids is required"})
	}
	if strings.TrimSpace(record["amount_paid"]) == "" {
		errs = append(errs, importDomain.ValidationError{Column: "amount_paid", Message: "amount_paid is required"})
	}
	return errs
}

// ProcessRecord records one renter payment the invoice-native way.
func (p *RenterPaymentInvoiceImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID sharedDomain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}

	if verrs := p.ValidateRecord(ctx, record); len(verrs) > 0 {
		result.ValidationErrors = verrs
		return result, nil
	}
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	leaseIdentifier, err := p.legacy.effectiveLeaseIdentifier(record)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("failed to resolve payer: %v", err)),
		}
		return result, nil
	}
	client, err := p.resolver.ResolveInvoiceClient(ctx, tenantID, leaseIdentifier, record["renter_code"])
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("failed to resolve payer: %v", err)),
		}
		return result, nil
	}

	amount, aerr := parseAmount(record["amount_paid"])
	if aerr != nil || amount <= 0 {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorValidation, fmt.Sprintf("invalid amount_paid: %v", aerr)),
		}
		return result, nil
	}
	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}
	money, merr := sharedDomain.NewMoney(float64(amount), currency)
	if merr != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorValidation, fmt.Sprintf("invalid currency %q: %v", currency, merr)),
		}
		return result, nil
	}

	receiptRef := strings.TrimSpace(record["transaction_reference"])
	if receiptRef == "" {
		p.noStableRef++
		fmt.Printf("Warning: renter payment for client %s has no transaction_reference — not re-import-safe\n", client.ClientID)
	}
	var paidAt time.Time // zero → the service defaults to now
	if v := strings.TrimSpace(record["paid_date"]); v != "" {
		if d, e := parseDate(v); e == nil {
			paidAt = d
		}
	}

	in := financialServices.RecordInvoicePaymentInput{
		TenantID: tenantID, ClientID: client.ClientID, By: userID,
		Amount: money, Method: strings.TrimSpace(record["payment_method"]),
		ReceiptRef: receiptRef, PaidAt: paidAt,
		// Migration rows are historical, already-settled payments — settle them
		// immediately instead of staging cheque/bank into the live clearance queue
		// (which would leave their invoices unpaid until manually cleared).
		AlreadyCleared: true,
		Imported:       true,
	}

	legacyID := strings.TrimSpace(record["legacy_invoice_id"])
	if legacyID == "" {
		// No invoice to settle → record flagged for reconciliation (money kept).
		id, uerr := p.recorder.RecordUnlinkedPayment(ctx, in, "no invoice reference on payment row")
		if uerr != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("record unattributed payment: %v", uerr)),
			}
			return result, nil
		}
		p.unlinked++
		result.Success = true
		result.Action = importDomain.ImportActionCreated
		result.EntityID = &id
		return result, nil
	}

	// Upsert the settled invoice from the inline invoice_* block, then settle it
	// by reference.
	invoiceID, ok, uerr := p.upsertInvoice(ctx, record, client, tenantID, userID, currency, legacyID)
	unlinkedReason := fmt.Sprintf("invoice %s skipped (collision policy)", legacyID)
	if isDuplicateLeasePeriodInvoice(uerr) {
		// A correcting/re-issued legacy invoice for a lease, role and period that
		// already has one: don't create a second invoice, keep the money flagged for
		// review (the invoices import skips the same rows as duplicates).
		ok, uerr = false, nil
		unlinkedReason = fmt.Sprintf("invoice %s duplicates the invoice already imported for this lease and period", legacyID)
	}
	if uerr != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("upsert invoice %s: %v", legacyID, uerr)),
		}
		return result, nil
	}
	if !ok {
		// Collision policy skipped the invoice → record the payment flagged.
		id, ferr := p.recorder.RecordUnlinkedPayment(ctx, in, unlinkedReason)
		if isDuplicateReceipt(ferr) {
			return skipDuplicateReceipt(result, receiptRef), nil
		}
		if ferr != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("record unattributed payment: %v", ferr)),
			}
			return result, nil
		}
		p.unlinked++
		result.Success = true
		result.Action = importDomain.ImportActionCreated
		result.EntityID = &id
		return result, nil
	}

	in.InvoiceID = &invoiceID
	res, rerr := p.recorder.RecordInvoicePayment(ctx, in)
	if isDuplicateReceipt(rerr) {
		return skipDuplicateReceipt(result, receiptRef), nil
	}
	if rerr != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("record + settle payment: %v", rerr)),
		}
		return result, nil
	}
	p.settled++
	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &res.PaymentID
	return result, nil
}

// isDuplicateReceipt reports a manual payment whose receipt reference is already
// recorded for the tenant (uq_payments_manual_receipt): the same payment listed twice
// in the legacy file, or a re-import.
func isDuplicateReceipt(err error) bool {
	return err != nil && strings.Contains(err.Error(), "uq_payments_manual_receipt")
}

// skipDuplicateReceipt reports the row as an idempotent skip: the payment is already
// recorded, and recording it again would count the money twice.
func skipDuplicateReceipt(result *importDomain.ProcessResult, receiptRef string) *importDomain.ProcessResult {
	result.Success = true
	result.Action = importDomain.ImportActionSkipped
	result.Metadata = map[string]interface{}{
		"skip_reason": fmt.Sprintf("payment receipt %s already imported", receiptRef),
		"identifier":  receiptRef,
	}
	return result
}

// upsertInvoice creates/updates the settled invoice from the row's invoice_*
// block. Returns (invoiceID, created, err); created=false when the collision
// policy skipped it.
func (p *RenterPaymentInvoiceImportProcessor) upsertInvoice(
	ctx context.Context, record map[string]string, client ResolvedInvoiceClient,
	tenantID, userID sharedDomain.ID, currency, legacyID string,
) (sharedDomain.ID, bool, error) {
	issueDate, _ := parseDate(record["invoice_issue_date"])
	dueDate := issueDate
	if v := strings.TrimSpace(record["invoice_due_date"]); v != "" {
		if d, e := parseDate(v); e == nil {
			dueDate = d
		}
	}
	spec := financialServices.LegacyInvoiceSpec{
		TenantID: tenantID, By: userID,
		ClientID: client.ClientID, ClientName: client.ClientName, ClientEmail: client.ClientEmail,
		LegacyID: legacyID, Type: financialDomain.InvoiceTypeRental,
		BillingRole: parseBillingRole(record["invoice_billing_role"]),
		Currency:    currency, LeaseID: client.LeaseID,
		IssueDate: issueDate, DueDate: dueDate,
		PeriodStart: optionalDate(record["invoice_period_start"]),
		PeriodEnd:   optionalDate(record["invoice_period_end"]),
	}
	if li := strings.TrimSpace(record["invoice_line_items"]); li != "" {
		lines, lerr := parseInvoiceLines(li, currency)
		if lerr != nil {
			return sharedDomain.ID{}, false, fmt.Errorf("invalid invoice_line_items: %w", lerr)
		}
		spec.Lines = lines
	} else if v := strings.TrimSpace(record["invoice_total"]); v != "" {
		amt, aerr := parseAmount(v)
		if aerr != nil {
			return sharedDomain.ID{}, false, fmt.Errorf("invalid invoice_total: %w", aerr)
		}
		m, _ := sharedDomain.NewMoney(float64(amt), currency)
		spec.TotalAmount = &m
	} else {
		return sharedDomain.ID{}, false, fmt.Errorf("invoice %s has no total or line items", legacyID)
	}

	res, err := p.writer.UpsertLegacyInvoice(ctx, spec, financialServices.UpsertOptions{IDMode: p.idMode, OnCollision: p.onCollision})
	if err != nil {
		return sharedDomain.ID{}, false, err
	}
	if res.Invoice == nil {
		return sharedDomain.ID{}, false, nil // collision skip
	}
	// Post the renter-AR charge for an invoice we created inline (one absent from
	// the dedicated invoice import). Skip when it already existed — its charge was
	// posted by the invoice import, and re-posting is guarded by the poster's
	// idempotency anyway. Pass the freshly-upserted aggregate (no read-back). Fatal
	// on error: an invoice without its charge leaves the renter ledger wrong, so
	// surface it rather than silently settling against a chargeless invoice.
	if p.chargePoster != nil && !res.AlreadyPresent {
		if cerr := p.chargePoster.PostChargeForInvoice(ctx, res.Invoice, tenantID, userID); cerr != nil {
			return sharedDomain.ID{}, false, fmt.Errorf("post charge for inline invoice %s: %w", legacyID, cerr)
		}
	}
	return res.Invoice.ID, true, nil
}
