package processors

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	financialServices "maagi/internal/modules/financial/application/services"
	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
	"maagi/internal/modules/import/infrastructure/resolvers"
	ownerServices "maagi/internal/modules/owner/application/services"
	propertyServices "maagi/internal/modules/property/application/services"
	"maagi/internal/shared/domain"
)

// expenseProgressInterval is how many rows we process before persisting job progress.
// Matches the pattern used by other processors in this package.
const expenseProgressInterval = 10

// OwnerLookupFunc resolves a bearer identifier (email or owner code) → owner ID.
// The caller provides this as a closure so the processor doesn't take a hard
// dependency on the full OwnerService struct (which is not exposed via interface).
type OwnerLookupFunc func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error)

// PropertyLookupFunc resolves a property reference (code or UUID string) → property ID.
type PropertyLookupFunc func(ctx context.Context, tenantID domain.ID, reference string) (*domain.ID, error)

// ExpenseImportProcessor implements importDomain.ImportProcessor for bulk expense
// CSV imports. It creates expenses row-by-row, links existing vendors by name
// (it never creates vendors: an unmatched name is kept as the recipient name),
// property and owner resolution, and advances expenses through the lifecycle
// to reach the status requested in the CSV.
//
// The processor is idempotent at the job level: rows that match an already-existing
// expense (same reference + bearer_id + property_id + vendor_id + incurred_date)
// are skipped with a "duplicate" log entry rather than re-created.
type ExpenseImportProcessor struct {
	expenseService financialServices.ExpenseServiceInterface
	vendorService  financialServices.VendorServiceInterface
	lookupOwner    OwnerLookupFunc    // may be nil — bearer_type=owner resolution will warn
	lookupProperty PropertyLookupFunc // may be nil — property_reference column will warn

	// legacyResolver + legacyMaps provide server-side legacy-id resolution (no export/bundle). When wired,
	// a row carrying legacy_owner_id / legacy_property_id resolves to the MAAGI entity via the per-job
	// prefetch (PreProcess); the bearer_identifier / property_reference email/code lookups stay as the
	// fallback. Optional; nil = legacy-id resolution disabled (pre-existing behaviour).
	legacyResolver legacyEntityPrefetcher
	legacyMaps     *resolvers.LegacyEntityMaps
}

// WithLegacyResolver wires server-side legacy-id resolution. Nil-safe; returns the receiver.
func (p *ExpenseImportProcessor) WithLegacyResolver(r legacyEntityPrefetcher) *ExpenseImportProcessor {
	p.legacyResolver = r
	return p
}

// NewExpenseImportProcessor constructs a processor with all lookup functions.
// lookupOwner and lookupProperty may be nil; missing lookup functions will cause
// per-row warnings while still allowing the expense to be created with nil IDs.
func NewExpenseImportProcessor(
	expenseService financialServices.ExpenseServiceInterface,
	vendorService financialServices.VendorServiceInterface,
	lookupOwner OwnerLookupFunc,
	lookupProperty PropertyLookupFunc,
) *ExpenseImportProcessor {
	return &ExpenseImportProcessor{
		expenseService: expenseService,
		vendorService:  vendorService,
		lookupOwner:    lookupOwner,
		lookupProperty: lookupProperty,
	}
}

// NewExpenseImportProcessorWithServices constructs the processor using concrete
// service types from the financial module, wrapping the owner and property
// service into typed closure functions that the processor interface expects.
func NewExpenseImportProcessorWithServices(
	expenseService financialServices.ExpenseServiceInterface,
	vendorService financialServices.VendorServiceInterface,
	ownerService *ownerServices.OwnerService,
	propertyService *propertyServices.PropertyService,
) *ExpenseImportProcessor {
	var ownerFn OwnerLookupFunc
	if ownerService != nil {
		ownerFn = func(ctx context.Context, tenantID domain.ID, identifier string) (*domain.ID, error) {
			// Try by email first
			owner, err := ownerService.GetOwnerByEmail(ctx, tenantID, identifier)
			if err == nil && owner != nil {
				return &owner.ID, nil
			}
			// Fall back to owner code
			owner, err = ownerService.GetOwnerByCode(ctx, tenantID, identifier)
			if err == nil && owner != nil {
				return &owner.ID, nil
			}
			return nil, fmt.Errorf("owner not found by email or code: %s", identifier)
		}
	}

	var propertyFn PropertyLookupFunc
	if propertyService != nil {
		propertyFn = func(ctx context.Context, tenantID domain.ID, reference string) (*domain.ID, error) {
			// Try as UUID first
			if id, err := domain.ParseID(reference); err == nil {
				return &id, nil
			}
			resp, err := propertyService.FindPropertyByCode(ctx, reference)
			if err != nil || resp == nil || resp.Property == nil {
				return nil, fmt.Errorf("property not found: %s", reference)
			}
			return &resp.Property.ID, nil
		}
	}

	return NewExpenseImportProcessor(expenseService, vendorService, ownerFn, propertyFn)
}

// ---------------------------------------------------------------------------
// importDomain.ImportProcessor interface
// ---------------------------------------------------------------------------

// GetEntityType returns the entity type handled by this processor.
func (p *ExpenseImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeExpenses
}

// GetTemplate returns the import template metadata (fields, sample data, etc.).
func (p *ExpenseImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeExpenses,
		DisplayName: "Expenses",
		Description: "Bulk import historical expense data. Supports all bearer types (owner, renter, agency, passthrough) and advances expenses to the requested lifecycle status.",
		Fields: []importDomain.TemplateField{
			{Name: "category", DisplayName: "Category", Required: true, DataType: "string",
				Description: "Expense category. Valid values: maintenance, repair, insurance, utilities, hoa_fees, property_tax, land_tax, cleaning, security, gardening, office_rent, software_subscription, marketing, professional_legal, professional_accounting, bank_fees, office_supplies, travel, damage, late_penalty, other",
				Example:     "maintenance"},
			{Name: "subcategory", DisplayName: "Subcategory", Required: false, DataType: "string",
				Description: "Optional free-form subcategory for reporting", Example: "plumbing"},
			{Name: "description", DisplayName: "Description", Required: true, DataType: "string",
				Description: "Human-readable description (max 2000 chars)", Example: "Annual roof inspection"},
			{Name: "reference", DisplayName: "Reference", Required: false, DataType: "string",
				Description: "External invoice/bill reference used for idempotency", Example: "INV-2024-001"},
			{Name: "amount", DisplayName: "Amount", Required: true, DataType: "number",
				Description: "Decimal amount (positive). Example: 150000.00 = 150,000 XOF", Example: "150000.00"},
			{Name: "currency", DisplayName: "Currency", Required: false, DataType: "string",
				Description: "ISO 4217 code. Defaults to XOF when empty", Example: "XOF"},
			{Name: "tax_amount", DisplayName: "Tax Amount", Required: false, DataType: "number",
				Description: "Decimal tax amount. Added to total_amount when provided", Example: "18000.00"},
			{Name: "bearer_type", DisplayName: "Bearer Type", Required: true, DataType: "string",
				Description: "Who bears the cost: owner, renter, agency, passthrough", Example: "owner"},
			{Name: "bearer_identifier", DisplayName: "Bearer Identifier", Required: false, DataType: "string",
				Description: "Bearer ID. For bearer_type=owner: owner_code (preferred, stable) or owner email (deprecated). For bearer_type=renter: renter email. Ignored for agency.", Example: "OWN-001"},
			{Name: "property_reference", DisplayName: "Property Reference", Required: false, DataType: "string",
				Description: "Property UUID or property_code for lookup (preferred). Nil on no match (with warning).", Example: "ABC12-XY345-K"},
			{Name: "legacy_owner_id", DisplayName: "Legacy Owner ID", Required: false, DataType: "string",
				Description: "Legacy source owner id (from the system being migrated). Resolved server-side via owner metadata when bearer_type=owner; takes precedence over bearer_identifier. See internal-legacy-id-resolution.md.", Example: "63"},
			{Name: "legacy_property_id", DisplayName: "Legacy Property ID", Required: false, DataType: "string",
				Description: "Legacy source property id (from the system being migrated). Resolved server-side via property metadata; takes precedence over property_reference. See internal-legacy-id-resolution.md.", Example: "329"},
			{Name: "vendor_name", DisplayName: "Vendor Name", Required: false, DataType: "string",
				Description: "Who was paid. Linked to an existing vendor with exactly this name; otherwise kept as the recipient name. The import never creates vendors.", Example: "Senelec"},
			{Name: "purpose", DisplayName: "Purpose", Required: false, DataType: "string",
				Description: "What the line is for: owner_cost, paid_on_owner_behalf, renter_refund, reserve_held, rent_received_by_owner, agency_cost, renter_charge. Defaults from bearer_type.", Example: "owner_cost"},
			{Name: "funded_by", DisplayName: "Funded By", Required: false, DataType: "string",
				Description: "Owner-share lines only: owner_funds (default), agency_advance, agency_loan.", Example: "owner_funds"},
			{Name: "channel", DisplayName: "Payment Channel", Required: false, DataType: "string",
				Description: "Payment method code from the agency's payment methods (e.g. bank_transfer, mobile_money, cash).", Example: "mobile_money"},
			{Name: "channel_detail", DisplayName: "Channel Detail", Required: false, DataType: "string",
				Description: "Provider or account detail, e.g. Orange Money.", Example: "Orange Money"},
			{Name: "payment_reference", DisplayName: "Payment Reference", Required: false, DataType: "string",
				Description: "Transfer or receipt reference.", Example: "OM-48213"},
			{Name: "recipient_type", DisplayName: "Recipient Type", Required: false, DataType: "string",
				Description: "Who was paid: owner, third_party, vendor, renter. Defaults to vendor when vendor_name is given.", Example: "vendor"},
			{Name: "incurred_date", DisplayName: "Incurred Date", Required: true, DataType: "date",
				Description: "Date the expense was incurred (YYYY-MM-DD)", Example: "2024-01-15"},
			{Name: "due_date", DisplayName: "Due Date", Required: false, DataType: "date",
				Description: "Payment due date (YYYY-MM-DD)", Example: "2024-02-15"},
			{Name: "status", DisplayName: "Status", Required: false, DataType: "string",
				Description: "Target lifecycle status. One of: draft (default), pending_approval, approved, paid. Processor advances through intermediate steps.", Example: "approved"},
			{Name: "notes", DisplayName: "Notes", Required: false, DataType: "string",
				Description: "Free-form notes stored in expense metadata", Example: "Approved by finance team on 2024-01-20"},
		},
		SampleData: []map[string]string{
			{
				"category": "maintenance", "subcategory": "plumbing",
				"description": "Plomberie immeuble Almadies", "reference": "FAC-2024-001",
				"amount": "150000", "currency": "XOF", "tax_amount": "",
				"bearer_type": "owner", "bearer_identifier": "mamadou.fall@example.sn",
				"property_reference": "ALM01-01-K", "vendor_name": "Plomberie Pro Dakar",
				"incurred_date": "2024-01-15", "due_date": "2024-02-15", "status": "approved", "notes": "",
			},
			{
				"category": "utilities", "subcategory": "",
				"description": "Facture Senelec janvier 2024", "reference": "SENELEC-2024-001",
				"amount": "85000", "currency": "XOF", "tax_amount": "",
				"bearer_type": "agency", "bearer_identifier": "",
				"property_reference": "ALM01-01-K", "vendor_name": "Senelec",
				"incurred_date": "2024-01-31", "due_date": "", "status": "paid", "notes": "Payé par virement",
			},
			{
				"category": "damage", "subcategory": "window",
				"description": "Vitre cassée salon", "reference": "",
				"amount": "45000", "currency": "XOF", "tax_amount": "",
				"bearer_type": "renter", "bearer_identifier": "fatou.sow@example.sn",
				"property_reference": "", "vendor_name": "",
				"incurred_date": "2024-02-10", "due_date": "2024-03-10", "status": "draft", "notes": "",
			},
			{
				"category": "office_rent", "subcategory": "",
				"description": "Loyer bureau Plateau mars 2024", "reference": "BAIL-MARS-2024",
				"amount": "500000", "currency": "XOF", "tax_amount": "90000",
				"bearer_type": "agency", "bearer_identifier": "",
				"property_reference": "", "vendor_name": "Immo Plateau SARL",
				"incurred_date": "2024-03-01", "due_date": "2024-03-05", "status": "pending_approval", "notes": "",
			},
			{
				"category": "insurance", "subcategory": "",
				"description": "Prime assurance multirisques 2024", "reference": "ASSUR-2024-ANNUEL",
				"amount": "320000", "currency": "XOF", "tax_amount": "",
				"bearer_type": "passthrough", "bearer_identifier": "",
				"property_reference": "PLT02-05-B", "vendor_name": "CSAR Assurances",
				"incurred_date": "2024-01-01", "due_date": "2024-01-31", "status": "draft", "notes": "Avancé par agence — remboursement propriétaire prévu",
			},
		},
		SupportedFormats: []string{"csv"},
	}
}

// ValidateRecord validates a single CSV row. Returns a (possibly empty) slice of
// validation errors. It does NOT abort on the first error — all column-level
// errors are collected and returned together so the operator can fix a row in one pass.
func (p *ExpenseImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errs []importDomain.ValidationError

	// category — required + must be a known enum value
	category := strings.TrimSpace(record["category"])
	if category == "" {
		errs = append(errs, importDomain.ValidationError{Column: "category", Message: "category is required"})
	} else {
		cat := financialDomain.ExpenseCategory(category)
		if !cat.IsValid() {
			errs = append(errs, importDomain.ValidationError{
				Column:  "category",
				Value:   category,
				Message: fmt.Sprintf("invalid_category: %s", category),
			})
		}
	}

	// description — required, max 2000 chars
	description := strings.TrimSpace(record["description"])
	if description == "" {
		errs = append(errs, importDomain.ValidationError{Column: "description", Message: "description is required"})
	} else if len(description) > 2000 {
		errs = append(errs, importDomain.ValidationError{
			Column:  "description",
			Value:   description[:50] + "...",
			Message: "description exceeds 2000 characters",
		})
	}

	// amount — required, must parse as positive decimal
	amountStr := strings.TrimSpace(record["amount"])
	if amountStr == "" {
		errs = append(errs, importDomain.ValidationError{Column: "amount", Message: "amount is required"})
	} else {
		amt, err := strconv.ParseFloat(amountStr, 64)
		if err != nil {
			errs = append(errs, importDomain.ValidationError{
				Column:  "amount",
				Value:   amountStr,
				Message: "amount must be a valid positive decimal number",
			})
		} else if amt <= 0 {
			errs = append(errs, importDomain.ValidationError{
				Column:  "amount",
				Value:   amountStr,
				Message: "amount must be positive",
			})
		}
	}

	// tax_amount — optional, must parse as non-negative decimal if provided
	if taxStr := strings.TrimSpace(record["tax_amount"]); taxStr != "" {
		tax, err := strconv.ParseFloat(taxStr, 64)
		if err != nil {
			errs = append(errs, importDomain.ValidationError{
				Column:  "tax_amount",
				Value:   taxStr,
				Message: "tax_amount must be a valid decimal number",
			})
		} else if tax < 0 {
			errs = append(errs, importDomain.ValidationError{
				Column:  "tax_amount",
				Value:   taxStr,
				Message: "tax_amount must be non-negative",
			})
		}
	}

	// bearer_type — required, must be a known value
	bearerType := strings.TrimSpace(record["bearer_type"])
	if bearerType == "" {
		errs = append(errs, importDomain.ValidationError{Column: "bearer_type", Message: "bearer_type is required"})
	} else {
		bt := financialDomain.ExpenseBearerType(bearerType)
		if !bt.IsValid() {
			errs = append(errs, importDomain.ValidationError{
				Column:  "bearer_type",
				Value:   bearerType,
				Message: "bearer_type must be one of: owner, renter, agency, passthrough",
			})
		}
	}

	// incurred_date — required, YYYY-MM-DD
	incurredStr := strings.TrimSpace(record["incurred_date"])
	if incurredStr == "" {
		errs = append(errs, importDomain.ValidationError{Column: "incurred_date", Message: "incurred_date is required"})
	} else if _, err := time.Parse("2006-01-02", incurredStr); err != nil {
		errs = append(errs, importDomain.ValidationError{
			Column:  "incurred_date",
			Value:   incurredStr,
			Message: "incurred_date must be in YYYY-MM-DD format",
		})
	}

	// due_date — optional, YYYY-MM-DD
	if dueStr := strings.TrimSpace(record["due_date"]); dueStr != "" {
		if _, err := time.Parse("2006-01-02", dueStr); err != nil {
			errs = append(errs, importDomain.ValidationError{
				Column:  "due_date",
				Value:   dueStr,
				Message: "due_date must be in YYYY-MM-DD format",
			})
		}
	}

	// status — optional, must be a subset of known lifecycle values if present
	if statusStr := strings.TrimSpace(record["status"]); statusStr != "" {
		switch financialDomain.ExpenseStatus(statusStr) {
		case financialDomain.ExpenseStatusDraft,
			financialDomain.ExpenseStatusPendingApproval,
			financialDomain.ExpenseStatusApproved,
			financialDomain.ExpenseStatusPaid:
			// valid import target statuses
		default:
			errs = append(errs, importDomain.ValidationError{
				Column:  "status",
				Value:   statusStr,
				Message: "status must be one of: draft, pending_approval, approved, paid",
			})
		}
	}

	return errs
}

// ProcessRecord processes a single CSV row. Validation runs first; any validation
// failure causes the row to be skipped (with errors recorded) without aborting the
// rest of the batch. Idempotency check runs before the Create call: if a matching
// expense is found it is counted as a duplicate (skipped, not an error).
func (p *ExpenseImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	result := &importDomain.ProcessResult{
		Success:  false,
		Action:   importDomain.ImportActionFailed,
		Metadata: make(map[string]interface{}),
	}

	// --- Step 1: validation ---
	validationErrors := p.ValidateRecord(ctx, record)
	if len(validationErrors) > 0 {
		result.ValidationErrors = validationErrors
		return result, nil
	}

	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// --- Step 2: parse field values (all validated above, so parse errors are safe) ---
	category := financialDomain.ExpenseCategory(strings.TrimSpace(record["category"]))
	description := strings.TrimSpace(record["description"])
	reference := strings.TrimSpace(record["reference"])
	subcategory := strings.TrimSpace(record["subcategory"])
	notes := strings.TrimSpace(record["notes"])
	vendorName := strings.TrimSpace(record["vendor_name"])
	line := financialDomain.LineAttributes{
		Purpose:          financialDomain.LinePurpose(strings.TrimSpace(record["purpose"])),
		FundedBy:         financialDomain.FundedBy(strings.TrimSpace(record["funded_by"])),
		Channel:          strings.TrimSpace(record["channel"]),
		ChannelDetail:    strings.TrimSpace(record["channel_detail"]),
		PaymentReference: strings.TrimSpace(record["payment_reference"]),
		RecipientType:    financialDomain.RecipientType(strings.TrimSpace(record["recipient_type"])),
		RecipientName:    vendorName,
	}
	if line.RecipientType == "" && vendorName != "" {
		line.RecipientType = financialDomain.RecipientVendor
	}
	bearerType := financialDomain.ExpenseBearerType(strings.TrimSpace(record["bearer_type"]))
	bearerIdentifier := strings.TrimSpace(record["bearer_identifier"])
	propertyRef := strings.TrimSpace(record["property_reference"])

	currency := strings.TrimSpace(record["currency"])
	if currency == "" {
		currency = "XOF"
	}

	amountFloat, _ := strconv.ParseFloat(strings.TrimSpace(record["amount"]), 64)
	amount, err := domain.NewMoney(amountFloat, currency)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorValidation, Message: fmt.Sprintf("invalid amount/currency: %v", err)},
		}
		return result, nil
	}

	var taxAmount *domain.Money
	if taxStr := strings.TrimSpace(record["tax_amount"]); taxStr != "" {
		taxFloat, _ := strconv.ParseFloat(taxStr, 64)
		if taxFloat > 0 {
			ta, err := domain.NewMoney(taxFloat, currency)
			if err == nil {
				taxAmount = &ta
			}
		}
	}

	incurredDate, _ := time.Parse("2006-01-02", strings.TrimSpace(record["incurred_date"]))

	var dueDate *time.Time
	if dueStr := strings.TrimSpace(record["due_date"]); dueStr != "" {
		t, err := time.Parse("2006-01-02", dueStr)
		if err == nil {
			dueDate = &t
		}
	}

	// default status is draft
	targetStatus := financialDomain.ExpenseStatusDraft
	if statusStr := strings.TrimSpace(record["status"]); statusStr != "" {
		targetStatus = financialDomain.ExpenseStatus(statusStr)
	}

	// --- Step 3: resolve bearer_id ---
	var bearerID *domain.ID
	// Server-side legacy-id resolution first (no bundle): a legacy_owner_id resolves to the MAAGI owner via
	// the per-job prefetch. Falls through to the bearer_identifier email/code lookup below when absent/unresolved.
	if bearerType == financialDomain.ExpenseBearerOwner && p.legacyMaps != nil {
		if legacyOwnerID := strings.TrimSpace(record["legacy_owner_id"]); legacyOwnerID != "" {
			if id, ok := p.legacyMaps.ResolveOwner(legacyOwnerID); ok {
				bearerID = &id
			} else {
				// An owner cost with an owner MAAGI doesn't know would be charged
				// to no one: fail the row, as the payout import does.
				result.ProcessingErrors = []importDomain.ProcessingError{{
					Code:    importDomain.ProcessingErrorValidation,
					Message: fmt.Sprintf("legacy_owner_id %q did not resolve to an owner", legacyOwnerID),
				}}
				return result, nil
			}
		}
	}
	if bearerID == nil && bearerIdentifier != "" {
		switch bearerType {
		case financialDomain.ExpenseBearerOwner:
			// Soft transition: owner_code is the preferred stable identifier.
			// Owner email is still accepted (lookupOwner falls back to email),
			// but emit a deprecation log when the identifier looks like an email
			// to nudge customers toward owner_code without breaking imports.
			if strings.Contains(bearerIdentifier, "@") {
				fmt.Printf("DEPRECATION: expense bearer identified by owner email (%s) — please switch to owner_code (stable identifier from MAAGI's properties export)\n", bearerIdentifier)
			}
			if p.lookupOwner != nil {
				oid, err := p.lookupOwner(ctx, tenantID, bearerIdentifier)
				if err != nil {
					// Warning — we continue without bearer_id. If the target status
					// requires ledger posting (approved/paid), we'll catch it below.
					result.Metadata["bearer_lookup_warning"] = fmt.Sprintf("owner lookup failed for %q: %v", bearerIdentifier, err)
				} else {
					bearerID = oid
				}
			} else {
				result.Metadata["bearer_lookup_warning"] = "owner lookup function not configured"
			}
		case financialDomain.ExpenseBearerRenter:
			// Renter bearer_id is not resolved during import — the bearer_identifier
			// is stored in metadata for manual linkage. This avoids a hard dependency
			// on the rental module from the import processor.
			result.Metadata["bearer_identifier_renter"] = bearerIdentifier
		case financialDomain.ExpenseBearerAgency, financialDomain.ExpenseBearerPassthrough:
			// agency and passthrough do not use bearer_id
		}
	}

	// --- Step 4: resolve property_id ---
	var propertyID *domain.ID
	// Server-side legacy-id resolution first (no bundle): legacy_property_id → MAAGI property via prefetch.
	if p.legacyMaps != nil {
		if legacyPropertyID := strings.TrimSpace(record["legacy_property_id"]); legacyPropertyID != "" {
			if id, ok := p.legacyMaps.ResolveProperty(legacyPropertyID); ok {
				propertyID = &id
			} else {
				result.Metadata["property_lookup_warning"] = fmt.Sprintf("legacy_property_id %q did not resolve to a property", legacyPropertyID)
			}
		}
	}
	if propertyID == nil && propertyRef != "" {
		if p.lookupProperty != nil {
			pid, err := p.lookupProperty(ctx, tenantID, propertyRef)
			if err != nil {
				result.Metadata["property_lookup_warning"] = fmt.Sprintf("property not found for %q: %v", propertyRef, err)
			} else {
				propertyID = pid
			}
		} else {
			result.Metadata["property_lookup_warning"] = "property lookup function not configured"
		}
	}

	// --- Step 5: link an existing vendor (never create one) ---
	var vendorID *domain.ID
	if vendorName != "" && line.RecipientType == financialDomain.RecipientVendor {
		vid, err := p.findExistingVendor(ctx, vendorName, tenantID)
		switch {
		case err != nil:
			result.Metadata["vendor_warning"] = fmt.Sprintf("vendor lookup failed for %q: %v", vendorName, err)
		case vid == nil:
			result.Metadata["vendor_unmatched"] = vendorName
		default:
			vendorID = vid
		}
	}

	// --- Step 6: idempotency check ---
	if options.SkipDuplicates && reference != "" {
		isDuplicate, err := p.isDuplicateExpense(ctx, reference, bearerID, propertyID, vendorID, incurredDate, tenantID)
		if err != nil {
			// Non-fatal — proceed with creation rather than failing the row
			result.Metadata["idempotency_check_warning"] = fmt.Sprintf("idempotency check failed: %v", err)
		} else if isDuplicate {
			result.Success = true
			result.Action = importDomain.ImportActionSkipped
			result.Metadata["skip_reason"] = "duplicate"
			return result, nil
		}
	}

	// --- Step 7: guard — approved/paid status without bearer_id for owner bearer ---
	if bearerID == nil && bearerType == financialDomain.ExpenseBearerOwner &&
		(targetStatus == financialDomain.ExpenseStatusApproved || targetStatus == financialDomain.ExpenseStatusPaid) {
		// Approve calls PostExpenseAccrual which requires a valid bearer_id for owner-bearer
		// expenses. Degrade to draft and attach a row-level warning.
		result.Metadata["status_degraded_to_draft"] = fmt.Sprintf(
			"requested status %q requires a resolved owner bearer_id; bearer lookup failed — created as draft instead",
			targetStatus,
		)
		targetStatus = financialDomain.ExpenseStatusDraft
	}

	// --- Step 8: build metadata ---
	metadata := domain.JSONMap{}
	if notes != "" {
		metadata["import_notes"] = notes
	}
	if bw, ok := result.Metadata["bearer_lookup_warning"]; ok {
		metadata["bearer_lookup_warning"] = bw
	}
	if pw, ok := result.Metadata["property_lookup_warning"]; ok {
		metadata["property_lookup_warning"] = pw
	}
	if vw, ok := result.Metadata["vendor_warning"]; ok {
		metadata["vendor_warning"] = vw
	}
	if vu, ok := result.Metadata["vendor_unmatched"]; ok {
		metadata["vendor_unmatched"] = vu
	}
	if sd, ok := result.Metadata["status_degraded_to_draft"]; ok {
		metadata["status_degraded_to_draft"] = sd
	}
	if bri, ok := result.Metadata["bearer_identifier_renter"]; ok {
		metadata["bearer_identifier_renter"] = bri
	}

	// --- Step 9: create expense ---
	createReq := financialServices.CreateExpenseRequest{
		Category:     category,
		Subcategory:  subcategory,
		Description:  description,
		Reference:    reference,
		Amount:       amount,
		TaxAmount:    taxAmount,
		BearerType:   bearerType,
		BearerID:     bearerID,
		PropertyID:   propertyID,
		VendorID:     vendorID,
		IncurredDate: incurredDate,
		DueDate:      dueDate,
		SourceType:   financialDomain.ExpenseSourceImport,
		Metadata:     metadata,
		Line:         line,
	}

	expense, err := p.expenseService.Create(ctx, createReq, tenantID, userID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{Code: importDomain.ProcessingErrorDatabase, Message: fmt.Sprintf("failed to create expense: %v", err)},
		}
		return result, nil
	}

	result.Metadata["expense_id"] = expense.ID.String()

	// --- Step 10: advance lifecycle if requested ---
	if targetStatus != financialDomain.ExpenseStatusDraft {
		if advanceErr := p.advanceExpenseStatus(ctx, expense.ID, targetStatus, incurredDate, tenantID, userID, result); advanceErr != nil {
			// Non-fatal: expense was created; we attach the error but still report success
			result.Metadata["status_advance_error"] = advanceErr.Error()
		}
	}

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &expense.ID

	return result, nil
}

// PreProcess is called before the batch starts. No-op for this processor.
func (p *ExpenseImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// Prefetch the tenant's legacy-id → MAAGI maps once per job (server-side resolution; no export/bundle).
	if p.legacyResolver != nil && job != nil {
		maps, err := p.legacyResolver.Prefetch(ctx, job.TenantID)
		if err != nil {
			return fmt.Errorf("prefetch legacy entity maps: %w", err)
		}
		p.legacyMaps = maps
		if len(maps.Duplicates) > 0 {
			fmt.Printf("WARN: expense import — %d ambiguous legacy id(s) dropped from resolution (rows referencing them will fail): %+v\n", len(maps.Duplicates), maps.Duplicates)
		}
	}
	return nil
}

// PostProcess is called after the batch completes. No-op for this processor.
func (p *ExpenseImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	return nil
}

// SupportsOperation reports which operations this processor handles.
func (p *ExpenseImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}

// ---------------------------------------------------------------------------
// Private helpers
// ---------------------------------------------------------------------------

// findExistingVendor returns the vendor whose display name matches displayName
// (case-insensitive), or nil when there is none. Imports never create vendors:
// names on legacy statements are often people, relatives or free text, and a
// vendor record made from them would be fictitious.
func (p *ExpenseImportProcessor) findExistingVendor(
	ctx context.Context,
	displayName string,
	tenantID domain.ID,
) (*domain.ID, error) {
	if p.vendorService == nil {
		return nil, fmt.Errorf("vendor service not configured")
	}
	filter := financialDomain.VendorFilter{Search: displayName}
	vendors, _, err := p.vendorService.List(ctx, tenantID, filter, 1, 10)
	if err != nil {
		return nil, err
	}
	for _, v := range vendors {
		if strings.EqualFold(strings.TrimSpace(v.DisplayName), displayName) {
			return &v.ID, nil
		}
	}
	return nil, nil
}

// isDuplicateExpense returns true if an expense already exists with the given
// combination of reference, bearerID, propertyID, vendorID, and incurredDate.
// A blank reference means no idempotency check is possible — returns false.
func (p *ExpenseImportProcessor) isDuplicateExpense(
	ctx context.Context,
	reference string,
	bearerID, propertyID, vendorID *domain.ID,
	incurredDate time.Time,
	tenantID domain.ID,
) (bool, error) {
	if reference == "" || p.expenseService == nil {
		return false, nil
	}

	// Build a tight filter: same day + reference text search + optional FK filters
	dayStart := incurredDate.Truncate(24 * time.Hour)
	dayEnd := dayStart.Add(24 * time.Hour)

	filter := financialDomain.ExpenseFilter{
		BearerID:     bearerID,
		PropertyID:   propertyID,
		VendorID:     vendorID,
		IncurredFrom: &dayStart,
		IncurredTo:   &dayEnd,
		Search:       reference,
	}

	expenses, total, err := p.expenseService.List(ctx, tenantID, filter, 1, 10)
	if err != nil {
		return false, err
	}
	if total == 0 {
		return false, nil
	}

	// Secondary match: check the reference field precisely
	for _, e := range expenses {
		if e.Reference == reference {
			return true, nil
		}
	}
	return false, nil
}

// advanceExpenseStatus transitions the expense from draft toward targetStatus by
// calling Submit → Approve → MarkPaid in sequence. Stops at the first failure and
// records the error in result.ProcessingErrors while leaving the expense at its
// current status (which is still returned as a partial success).
func (p *ExpenseImportProcessor) advanceExpenseStatus(
	ctx context.Context,
	expenseID domain.ID,
	targetStatus financialDomain.ExpenseStatus,
	incurredDate time.Time,
	tenantID, userID domain.ID,
	result *importDomain.ProcessResult,
) error {
	// draft → pending_approval
	if _, err := p.expenseService.Submit(ctx, expenseID, tenantID, userID); err != nil {
		result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
			Code:    importDomain.ProcessingErrorDatabase,
			Message: fmt.Sprintf("failed to submit expense: %v", err),
		})
		return fmt.Errorf("submit failed: %w", err)
	}
	if targetStatus == financialDomain.ExpenseStatusPendingApproval {
		return nil
	}

	// pending_approval → approved
	if _, err := p.expenseService.Approve(ctx, expenseID, tenantID, userID); err != nil {
		result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
			Code:    importDomain.ProcessingErrorDatabase,
			Message: fmt.Sprintf("failed to approve expense: %v", err),
		})
		return fmt.Errorf("approve failed: %w", err)
	}
	if targetStatus == financialDomain.ExpenseStatusApproved {
		return nil
	}

	// approved → paid
	paidAt := incurredDate // use incurredDate as payment date for imports
	paidReq := financialServices.MarkExpensePaidRequest{PaidAt: paidAt}
	if _, err := p.expenseService.MarkPaid(ctx, expenseID, paidReq, tenantID, userID); err != nil {
		result.ProcessingErrors = append(result.ProcessingErrors, importDomain.ProcessingError{
			Code:    importDomain.ProcessingErrorDatabase,
			Message: fmt.Sprintf("failed to mark expense paid: %v", err),
		})
		return fmt.Errorf("mark_paid failed: %w", err)
	}

	return nil
}
