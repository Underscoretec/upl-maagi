package processors

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/shared/domain"
)

// LegacyInvoiceWriter is the financial-side port the processor calls to create
// legacy invoices. Satisfied by *financialServices.LegacyInvoiceImportService.
type LegacyInvoiceWriter interface {
	UpsertLegacyInvoice(ctx context.Context, spec financialServices.LegacyInvoiceSpec, opts financialServices.UpsertOptions) (financialServices.UpsertResult, error)
}

// ResolvedInvoiceClient is the billed party resolved from a row's lease/renter.
type ResolvedInvoiceClient struct {
	ClientID    domain.ID
	ClientName  string
	ClientEmail string
	LeaseID     *domain.ID
}

// InvoiceClientResolver maps a row's lease_id / renter_code to the invoice client.
// Implemented in bootstrap against the rental repositories.
type InvoiceClientResolver interface {
	ResolveInvoiceClient(ctx context.Context, tenantID domain.ID, leaseIdentifier, renterCode string) (ResolvedInvoiceClient, error)
}

// InvoiceChargePoster posts the renter-AR charge leg for a just-imported invoice
// SYNCHRONOUSLY (in-process, via the ledger — no NATS). Satisfied by the financial
// *InvoiceLedgerPoster. Imports must not depend on the async invoice.created event
// pipeline for this critical accounting leg (a stuck/failed consumer silently
// leaves the renter ledger without charges — observed on KCRA). Idempotent by
// (source_type=invoice, invoice id) + flag-gated; nil-safe.
type InvoiceChargePoster interface {
	// PostChargeForInvoice posts the renter-AR charge leg for an invoice the
	// processor already holds (from the upsert result), avoiding a read-by-id
	// that returns not-found for the just-committed row in the same import phase.
	PostChargeForInvoice(ctx context.Context, invoice *financialDomain.Invoice, tenantID, postedBy domain.ID) error
}

// InvoiceImportProcessor imports legacy invoices as first-class obligations
// (the standalone "Invoices" activity — runs before payments so they can
// correlate). One invoice per row; delegates creation to the financial
// LegacyInvoiceImportService. See docs/.../08-legacy-invoice-import.md §4.1.
type InvoiceImportProcessor struct {
	writer       LegacyInvoiceWriter
	resolver     InvoiceClientResolver
	chargePoster InvoiceChargePoster // optional; posts the renter-AR charge synchronously

	// legacy provides server-side legacy-id resolution (no export/bundle): when a row carries legacy ids
	// and lease_id is blank, the lease is resolved via the per-job prefetch and passed to the resolver.
	legacy legacyLeaseResolution

	// Per-job options, set in PreProcess from the import job's Options.
	idMode      financialServices.LegacyIDMode
	onCollision financialServices.CollisionPolicy
}

// WithLegacyResolver wires server-side legacy-id resolution. Nil-safe; returns the receiver.
func (p *InvoiceImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *InvoiceImportProcessor {
	p.legacy.setResolver(r)
	return p
}

// NewInvoiceImportProcessor wires the processor.
func NewInvoiceImportProcessor(writer LegacyInvoiceWriter, resolver InvoiceClientResolver) *InvoiceImportProcessor {
	return &InvoiceImportProcessor{
		writer:      writer,
		resolver:    resolver,
		idMode:      financialServices.LegacyIDRegenerate,
		onCollision: financialServices.CollisionError,
	}
}

// WithChargePoster wires synchronous renter-AR charge posting (nil-safe). When
// set, a newly-created invoice posts its charge leg in-process immediately,
// instead of relying on the async invoice.created handler.
func (p *InvoiceImportProcessor) WithChargePoster(cp InvoiceChargePoster) *InvoiceImportProcessor {
	p.chargePoster = cp
	return p
}

var _ importDomain.ImportProcessor = (*InvoiceImportProcessor)(nil)

func (p *InvoiceImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeInvoices
}

func (p *InvoiceImportProcessor) SupportsOperation(op importDomain.Operation) bool {
	return op == importDomain.OperationCreate || op == importDomain.OperationUpsert
}

func (p *InvoiceImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:       importDomain.EntityTypeInvoices,
		DisplayName:      "Invoices",
		Description:      "Import historical (legacy) invoices as first-class obligations. Run before renter payments so payments can correlate.",
		SupportedFormats: []string{"csv"},
		Fields: []importDomain.TemplateField{
			{Name: "legacy_invoice_id", DisplayName: "Legacy Invoice ID", Required: true, DataType: "string", Description: "Invoice number from the legacy system. Becomes the invoice number (preserve mode) or external_id (regenerate). Correlation key.", Example: "FAC-2025-0001"},
			{Name: "lease_id", DisplayName: "Lease ID", Required: false, DataType: "string", Description: "Lease UUID or number. At least one of lease_id / renter_code is required.", Example: "L-KCRA-1042"},
			{Name: "renter_code", DisplayName: "Renter Code", Required: false, DataType: "string", Description: "Renter code. At least one of lease_id / renter_code is required.", Example: "RNT-0042"},
			{Name: "billing_role", DisplayName: "Billing Role", Required: false, DataType: "string", Description: "first | recurring | renewal | penalty | adjustment | ad_hoc. Default recurring.", Example: "recurring"},
			{Name: "issue_date", DisplayName: "Issue Date", Required: true, DataType: "date", Description: "Original issue date (YYYY-MM-DD).", Example: "2025-01-03"},
			{Name: "due_date", DisplayName: "Due Date", Required: false, DataType: "date", Description: "Payment due date. Defaults to issue_date.", Example: "2025-03-01"},
			{Name: "period_start", DisplayName: "Period Start", Required: false, DataType: "date", Description: "Billed period start.", Example: "2025-03-01"},
			{Name: "period_end", DisplayName: "Period End", Required: false, DataType: "date", Description: "Billed period end.", Example: "2025-03-31"},
			{Name: "currency", DisplayName: "Currency", Required: true, DataType: "string", Description: "ISO 4217 code.", Example: "XOF"},
			{Name: "total_amount", DisplayName: "Total Amount", Required: false, DataType: "number", Description: "Invoice total (whole units). Required unless line_items is provided.", Example: "200000"},
			{Name: "line_items", DisplayName: "Line Items", Required: false, DataType: "string", Description: "JSON array of {code,label,kind,quantity,unit_price,amount}. Required unless total_amount is provided.", Example: "[{\"kind\":\"rent\",\"label\":\"Loyer\",\"amount\":200000}]"},
			{Name: "notes", DisplayName: "Notes", Required: false, DataType: "string", Description: "Free text.", Example: "First invoice at move-in"},
		},
		SampleData: []map[string]string{
			{
				"legacy_invoice_id": "FAC-2025-0001",
				"lease_id":          "",
				"renter_code":       "RNT-0042",
				"billing_role":      "recurring",
				"issue_date":        "2025-02-15",
				"due_date":          "2025-03-01",
				"period_start":      "2025-03-01",
				"period_end":        "2025-03-31",
				"currency":          "XOF",
				"total_amount":      "200000",
				"line_items":        "",
				"notes":             "March rent",
			},
		},
	}
}

// PreProcess reads the per-import id policy + collision policy from job options.
func (p *InvoiceImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	p.idMode = financialServices.LegacyIDRegenerate
	p.onCollision = financialServices.CollisionError
	if err := p.legacy.prefetch(ctx, job, "invoice"); err != nil {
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

func (p *InvoiceImportProcessor) PostProcess(_ context.Context, _ *importDomain.ImportJob, _ *importDomain.BatchResults) error {
	return nil
}

// ValidateRecord checks required fields + basic formats without touching the DB.
func (p *InvoiceImportProcessor) ValidateRecord(_ context.Context, record map[string]string) []importDomain.ValidationError {
	record = normalizeInvoiceRecord(record)
	var errs []importDomain.ValidationError
	add := func(col, val, msg string) {
		errs = append(errs, importDomain.ValidationError{Column: col, Value: val, Message: msg})
	}

	if record["legacy_invoice_id"] == "" {
		add("legacy_invoice_id", "", "legacy_invoice_id is required")
	}
	// A legacy lease reference (legacy_lease_id / legacy_lease_number, or legacy_renter_id + legacy_unit_id)
	// is resolved server-side (no export/bundle), so it satisfies the client requirement on its own.
	if record["lease_id"] == "" && record["renter_code"] == "" && !hasLegacyLeaseRef(record) {
		add("lease_id", "", "at least one of lease_id / renter_code / legacy ids is required")
	}
	if record["currency"] == "" {
		add("currency", "", "currency is required")
	}
	if record["issue_date"] == "" {
		add("issue_date", "", "issue_date is required")
	} else if _, err := parseDate(record["issue_date"]); err != nil {
		add("issue_date", record["issue_date"], "invalid issue_date format")
	}
	if v := record["due_date"]; v != "" {
		if _, err := parseDate(v); err != nil {
			add("due_date", v, "invalid due_date format")
		}
	}

	hasTotal := record["total_amount"] != ""
	hasLines := record["line_items"] != ""
	if !hasTotal && !hasLines {
		add("total_amount", "", "provide total_amount or line_items")
	}
	if hasTotal {
		if _, err := parseAmount(record["total_amount"]); err != nil {
			add("total_amount", record["total_amount"], "invalid total_amount")
		}
	}
	if hasLines {
		if _, err := parseInvoiceLines(record["line_items"], record["currency"]); err != nil {
			add("line_items", record["line_items"], fmt.Sprintf("invalid line_items JSON: %v", err))
		}
	}
	return errs
}

// ProcessRecord imports one legacy invoice.
func (p *InvoiceImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{Success: false, Action: importDomain.ImportActionFailed}
	record = normalizeInvoiceRecord(record)

	if verrs := p.ValidateRecord(ctx, record); len(verrs) > 0 {
		result.ValidationErrors = verrs
		return result, nil
	}
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// Resolve the billed client from lease_id / renter_code — resolving legacy ids server-side first
	// (no export/bundle) when lease_id is blank.
	leaseIdentifier, err := p.legacy.effectiveLeaseIdentifier(record)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("failed to resolve invoice client: %v", err)),
		}
		return result, nil
	}
	client, err := p.resolver.ResolveInvoiceClient(ctx, tenantID, leaseIdentifier, record["renter_code"])
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorNotFound, fmt.Sprintf("failed to resolve invoice client: %v", err)),
		}
		return result, nil
	}

	currency := record["currency"]
	issueDate, _ := parseDate(record["issue_date"])
	dueDate := issueDate
	if v := record["due_date"]; v != "" {
		dueDate, _ = parseDate(v)
	}

	spec := financialServices.LegacyInvoiceSpec{
		TenantID: tenantID, By: userID,
		ClientID: client.ClientID, ClientName: client.ClientName, ClientEmail: client.ClientEmail,
		LegacyID:    record["legacy_invoice_id"],
		Type:        financialDomain.InvoiceTypeRental,
		BillingRole: parseBillingRole(record["billing_role"]),
		Currency:    currency,
		LeaseID:     client.LeaseID,
		IssueDate:   issueDate,
		DueDate:     dueDate,
		PeriodStart: optionalDate(record["period_start"]),
		PeriodEnd:   optionalDate(record["period_end"]),
		Notes:       record["notes"],
	}
	if record["line_items"] != "" {
		lines, lerr := parseInvoiceLines(record["line_items"], currency)
		if lerr != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				importDomain.NewProcessingError(importDomain.ProcessingErrorValidation, fmt.Sprintf("invalid line_items: %v", lerr)),
			}
			return result, nil
		}
		spec.Lines = lines
	} else {
		amt, _ := parseAmount(record["total_amount"])
		m, _ := domain.NewMoney(float64(amt), currency)
		spec.TotalAmount = &m
	}

	// Business identifier used when a row is skipped, so the skipped-rows report
	// names the row (legacy invoice id, else renter code) instead of a bare row
	// number.
	skipID := strings.TrimSpace(spec.LegacyID)
	if skipID == "" {
		skipID = strings.TrimSpace(record["renter_code"])
	}

	opts := financialServices.UpsertOptions{IDMode: p.idMode, OnCollision: p.onCollision}

	// Dry-run: report intended impact without writing.
	if options.DryRun {
		result.Success = true
		result.Action = importDomain.ImportActionCreated
		result.WouldCreate = map[string]interface{}{
			"entity":    "invoice",
			"legacy_id": spec.LegacyID,
			"id_mode":   string(p.idMode),
			"client_id": client.ClientID.String(),
			"currency":  currency,
		}
		return result, nil
	}

	res, err := p.writer.UpsertLegacyInvoice(ctx, spec, opts)
	if err != nil {
		// A pre-existing invoice for the same (lease, billing role, period) is not a
		// failure — it's an already-imported duplicate. Legacy exports routinely
		// carry re-issued/correcting rows for the same period, and a re-import
		// replays the whole file; importing the duplicate would double-bill, so the
		// DB (lease,role,period) uniqueness rejects it. Report it as an idempotent
		// skip (like the external-id idempotency path) rather than an error, so the
		// failure count reflects real problems, not benign duplicates. The row's own
		// write already rolled back in the service — siblings are unaffected.
		if isDuplicateLeasePeriodInvoice(err) {
			result.Success = true
			result.Action = importDomain.ImportActionSkipped
			result.Metadata = map[string]interface{}{
				"skip_reason": "duplicate invoice for the same lease, billing role and period (already imported)",
				"identifier":  skipID,
			}
			return result, nil
		}
		result.ProcessingErrors = []importDomain.ProcessingError{
			importDomain.NewProcessingError(importDomain.ProcessingErrorDatabase, fmt.Sprintf("failed to import invoice: %v", err)),
		}
		return result, nil
	}

	result.Success = true
	if res.Invoice == nil {
		// Collision policy = skip returned no invoice.
		result.Action = importDomain.ImportActionSkipped
		result.Metadata = map[string]interface{}{
			"skip_reason": "collision policy resolved to skip (existing invoice kept)",
			"identifier":  skipID,
		}
		return result, nil
	}
	id := res.Invoice.ID
	result.EntityID = &id
	result.Metadata = map[string]interface{}{"invoice_number": res.Invoice.InvoiceNumber, "external_id": res.Invoice.ExternalID}
	if res.AlreadyPresent {
		result.Action = importDomain.ImportActionSkipped
		result.Metadata["skip_reason"] = "invoice already exists (matched by external id)"
		result.Metadata["identifier"] = res.Invoice.InvoiceNumber
	} else {
		result.Action = importDomain.ImportActionCreated
		// Post the renter-AR charge SYNCHRONOUSLY (in-process, via the ledger) so the
		// renter ledger is correct the instant the invoice exists — not dependent on
		// the async invoice.created consumer (which can silently fail/stall). Idempotent
		// (source_type=invoice); a failure is surfaced in metadata, not swallowed, but
		// does not undo the created invoice.
		if p.chargePoster != nil {
			if err := p.chargePoster.PostChargeForInvoice(ctx, res.Invoice, tenantID, userID); err != nil {
				result.Metadata["charge_post_error"] = err.Error()
			}
		}
	}
	return result, nil
}

// --- helpers ---

// isDuplicateLeasePeriodInvoice reports whether err is the Postgres unique
// violation on financial.invoices' (lease_id, billing_role, period_start) index
// — i.e. an invoice for this lease+role+period already exists. Matched by the
// index name so it stays specific to this uniqueness (other unique violations,
// e.g. invoice number, remain genuine failures). The error arrives wrapped as a
// formatted string ("persist imported invoice: … uq_invoice_lease_role_period"),
// so a substring check is the reliable seam here.
func isDuplicateLeasePeriodInvoice(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(err.Error(), "uq_invoice_lease_role_period")
}

func normalizeInvoiceRecord(record map[string]string) map[string]string {
	out := make(map[string]string, len(record))
	for k, v := range record {
		out[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
	}
	return out
}

func optionalDate(s string) *time.Time {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	if t, err := parseDate(s); err == nil {
		return &t
	}
	return nil
}

func parseBillingRole(s string) financialDomain.BillingRole {
	switch financialDomain.BillingRole(strings.ToLower(strings.TrimSpace(s))) {
	case financialDomain.BillingRoleFirst:
		return financialDomain.BillingRoleFirst
	case financialDomain.BillingRoleRenewal:
		return financialDomain.BillingRoleRenewal
	case financialDomain.BillingRolePenalty:
		return financialDomain.BillingRolePenalty
	case financialDomain.BillingRoleAdjustment:
		return financialDomain.BillingRoleAdjustment
	case financialDomain.BillingRoleAdHoc:
		return financialDomain.BillingRoleAdHoc
	case financialDomain.BillingRoleOpeningBalance:
		return financialDomain.BillingRoleOpeningBalance
	default:
		return financialDomain.BillingRoleRecurring
	}
}

type invoiceLineJSON struct {
	Code      string  `json:"code"`
	Label     string  `json:"label"`
	Kind      string  `json:"kind"`
	Quantity  float64 `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Amount    float64 `json:"amount"`
}

func parseInvoiceLines(s, currency string) ([]financialServices.LegacyInvoiceLine, error) {
	var raw []invoiceLineJSON
	if err := json.Unmarshal([]byte(s), &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("empty line_items array")
	}
	lines := make([]financialServices.LegacyInvoiceLine, 0, len(raw))
	for i, r := range raw {
		qty := r.Quantity
		unit := r.UnitPrice
		if qty == 0 {
			qty = 1
		}
		if unit == 0 {
			unit = r.Amount // treat amount as a single-quantity unit price
		}
		if unit == 0 {
			return nil, fmt.Errorf("line %d has no unit_price or amount", i)
		}
		money, _ := domain.NewMoney(unit, currency)
		lines = append(lines, financialServices.LegacyInvoiceLine{
			Code:        r.Code,
			Kind:        financialDomain.LineKind(strings.TrimSpace(r.Kind)),
			Description: r.Label,
			Quantity:    qty,
			UnitPrice:   money,
		})
	}
	return lines, nil
}
