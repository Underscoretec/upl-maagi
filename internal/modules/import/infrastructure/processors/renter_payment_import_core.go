package processors

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"path/filepath"
	"strings"
	"time"

	filesDomain "maagi/internal/modules/files/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	importServices "maagi/internal/modules/import/application/services"
	importDomain "maagi/internal/modules/import/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
)

// GetEntityType returns the entity type this processor handles
func (p *RenterPaymentImportProcessor) GetEntityType() importDomain.EntityType {
	return importDomain.EntityTypeRenterPayments
}

// GetTemplate returns the import template for renter payments
func (p *RenterPaymentImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeRenterPayments,
		DisplayName: "Renter Payments",
		Description: "Import historical renter payment records with optional ledger posting",
		Fields: []importDomain.TemplateField{
			// Lease identification (conditional - one required)
			{
				Name:        "lease_id",
				DisplayName: "Lease ID",
				Required:    false,
				DataType:    "string",
				Description: "Existing lease UUID or lease number (either lease_id or renter_code required)",
				Example:     "550e8400-e29b-41d4-a716-446655440002",
			},
			{
				Name:        "renter_code",
				DisplayName: "Renter Code",
				Required:    false,
				DataType:    "string",
				Description: "Renter code for lease resolution (either lease_id or renter_code required)",
				Example:     "R001",
			},
			{
				Name:        "property_id",
				DisplayName: "Property ID",
				Required:    false,
				DataType:    "string",
				Description: "Property UUID or code for lease disambiguation when using renter_code",
				Example:     "P001",
			},
			{
				Name:        "unit_id",
				DisplayName: "Unit ID",
				Required:    false,
				DataType:    "string",
				Description: "Unit UUID or unit number for multi-unit property disambiguation",
				Example:     "U-APT-301",
			},
			// Payment amounts
			{
				Name:        "amount_due",
				DisplayName: "Amount Due",
				Required:    true,
				DataType:    "number",
				Description: "Amount due for this payment period (in XOF, e.g., 150000 for 150,000 XOF)",
				Example:     "150000",
			},
			{
				Name:        "amount_paid",
				DisplayName: "Amount Paid",
				Required:    true,
				DataType:    "number",
				Description: "Amount actually collected from renter (in XOF)",
				Example:     "150000",
			},
			{
				Name:        "currency",
				DisplayName: "Currency",
				Required:    false,
				DataType:    "string",
				Description: "Currency code (default: XOF)",
				Example:     "XOF",
			},
			// Payment dates
			{
				Name:        "due_date",
				DisplayName: "Due Date",
				Required:    true,
				DataType:    "date",
				Description: "Payment due date (YYYY-MM-DD, DD/MM/YYYY, or DD-MM-YYYY)",
				Example:     "2024-01-01",
			},
			{
				Name:        "paid_date",
				DisplayName: "Paid Date",
				Required:    false,
				DataType:    "date",
				Description: "Date payment was received (required if status is paid or partial)",
				Example:     "2024-01-05",
			},
			// Payment status and method
			{
				Name:        "status",
				DisplayName: "Payment Status",
				Required:    true,
				DataType:    "string",
				Description: "Payment status",
				Example:     "paid",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"paid", "partial", "overdue", "cancelled", "pending"},
				},
			},
			{
				Name:        "payment_method",
				DisplayName: "Payment Method",
				Required:    false,
				DataType:    "string",
				Description: "How payment was received (catalog-backed; regional methods like moov_money require a matching tenant regulatory profile)",
				Example:     "bank_transfer",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"cash", "bank_transfer", "bank_deposit", "orange_money", "wave", "moov_money", "mtn_momo", "check", "card"},
				},
			},
			{
				Name:        "transaction_reference",
				DisplayName: "Transaction Reference",
				Required:    false,
				DataType:    "string",
				Description: "External transaction reference or receipt number",
				Example:     "TXN20240105001",
			},
			// Late fees
			{
				Name:        "late_fee_amount",
				DisplayName: "Late Fee Amount",
				Required:    false,
				DataType:    "number",
				Description: "Late fee charged (in XOF, default: 0)",
				Example:     "5000",
			},
			// Additional information
			{
				Name:        "notes",
				DisplayName: "Payment Notes",
				Required:    false,
				DataType:    "string",
				Description: "Additional notes or comments about the payment",
				Example:     "Payment received via Orange Money",
			},
			{
				Name:        "attachment_files",
				DisplayName: "Attachment Files",
				Required:    false,
				DataType:    "string",
				Description: "Comma-separated list of receipt filenames in ZIP archive",
				Example:     "receipt_jan2024.pdf",
			},
			// Ledger control
			{
				Name:        "skip_ledger",
				DisplayName: "Skip Ledger",
				Required:    false,
				DataType:    "boolean",
				Description: "Skip posting to double-entry ledger (default: true)",
				Example:     "true",
			},
			// Opening balance (Phase 8)
			{
				Name:        "opening_balance",
				DisplayName: "Opening Balance",
				Required:    false,
				DataType:    "number",
				Description: "Per-renter opening balance from legacy system. Only read on the first row per renter/lease. Positive = renter owes money.",
				Example:     "720000",
			},
			// ─── Period-matcher columns (Phase 3 / Appendix F.6) ───
			// All optional for backward compatibility. When absent, the
			// import classifier's heuristics (§9.1) take the fallback path.
			{
				Name:        "payment_kind",
				DisplayName: "Payment Kind",
				Required:    false,
				DataType:    "string",
				Description: "Explicit kind classification: 'first_payment' for the onboarding receipt (deposit + prepaid + fees), 'recurring' for regular rent. Blank → §9.1 heuristic classifier.",
				Example:     "recurring",
				Validation: &importDomain.FieldValidation{
					AllowedValues: []string{"first_payment", "recurring"},
				},
			},
			{
				Name:        "line_items",
				DisplayName: "Line Items",
				Required:    false,
				DataType:    "string",
				Description: "JSON array of {code,label,quantity,unit_price,amount,kind} entries describing the decomposed first-payment breakdown (deposit / prepaid month / fees). Required when payment_kind=first_payment AND strict validation is enabled.",
				Example:     `[{"code":"deposit","label":"Security deposit","amount":300000,"kind":"deposit"}]`,
			},
			{
				Name:        "coverage_periods",
				DisplayName: "Coverage Periods",
				Required:    false,
				DataType:    "number",
				Description: "Number of consecutive periods this receipt covers. Default 1 = single-period. >1 = catch-up or multi-month prepay; the matcher spreads the application across N consecutive periods via the apply-to-next mechanic.",
				Example:     "3",
			},
			{
				Name:        "bundle_id",
				DisplayName: "Bundle ID",
				Required:    false,
				DataType:    "string",
				Description: "Audit-trail grouping for one physical receipt covering multiple leases (e.g. one cheque settling 3 properties). The importer groups rows by bundle_id for the summary report but processes each lease independently.",
				Example:     "BUNDLE-2025-04-02-001",
			},
			// Phase D — inline invoice block (optional). When legacy_invoice_id is
			// present, the row upserts that legacy invoice and correlates this
			// payment to it. Empty block → payment-only (existing behavior).
			{Name: "legacy_invoice_id", DisplayName: "Invoice Legacy ID", Required: false, DataType: "string", Description: "Legacy invoice this payment settles; presence triggers invoice creation + correlation.", Example: "FAC-2025-0002"},
			{Name: "invoice_total", DisplayName: "Invoice Total", Required: false, DataType: "number", Description: "Invoice total (whole units). Required when the invoice block is used unless invoice_line_items is provided.", Example: "200000"},
			{Name: "invoice_line_items", DisplayName: "Invoice Line Items", Required: false, DataType: "string", Description: "JSON array of {code,label,kind,quantity,unit_price,amount}; alternative to invoice_total.", Example: "[{\"kind\":\"rent\",\"label\":\"Loyer\",\"amount\":200000}]"},
			{Name: "invoice_issue_date", DisplayName: "Invoice Issue Date", Required: false, DataType: "date", Description: "Original issue date; defaults to paid_date.", Example: "2025-02-15"},
			{Name: "invoice_due_date", DisplayName: "Invoice Due Date", Required: false, DataType: "date", Description: "Invoice due date.", Example: "2025-03-01"},
			{Name: "invoice_period_start", DisplayName: "Invoice Period Start", Required: false, DataType: "date", Description: "Billed period start.", Example: "2025-03-01"},
			{Name: "invoice_period_end", DisplayName: "Invoice Period End", Required: false, DataType: "date", Description: "Billed period end.", Example: "2025-03-31"},
			{Name: "invoice_billing_role", DisplayName: "Invoice Billing Role", Required: false, DataType: "string", Description: "first | recurring | renewal | penalty | adjustment | ad_hoc. Default recurring.", Example: "recurring"},
		},
		SampleData: []map[string]string{
			{
				"lease_id":              "550e8400-e29b-41d4-a716-446655440002",
				"renter_code":           "",
				"property_id":           "",
				"amount_due":            "150000",
				"amount_paid":           "150000",
				"currency":              "XOF",
				"due_date":              "2024-01-01",
				"paid_date":             "2024-01-05",
				"status":                "paid",
				"payment_method":        "bank_transfer",
				"transaction_reference": "TXN20240105001",
				"late_fee_amount":       "0",
				"notes":                 "",
				"attachment_files":      "",
				"skip_ledger":           "true",
			},
			{
				"lease_id":              "",
				"renter_code":           "R001",
				"property_id":           "P001",
				"amount_due":            "200000",
				"amount_paid":           "100000",
				"currency":              "XOF",
				"due_date":              "2024-02-01",
				"paid_date":             "2024-02-10",
				"status":                "partial",
				"payment_method":        "orange_money",
				"transaction_reference": "OM2024021001",
				"late_fee_amount":       "5000",
				"notes":                 "Partial payment - remaining balance due",
				"attachment_files":      "",
				"skip_ledger":           "true",
			},
			{
				"lease_id":              "550e8400-e29b-41d4-a716-446655440003",
				"renter_code":           "",
				"property_id":           "",
				"amount_due":            "175000",
				"amount_paid":           "0",
				"currency":              "XOF",
				"due_date":              "2024-03-01",
				"paid_date":             "",
				"status":                "overdue",
				"payment_method":        "",
				"transaction_reference": "",
				"late_fee_amount":       "10000",
				"notes":                 "Payment overdue - follow up required",
				"attachment_files":      "",
				"skip_ledger":           "true",
			},
		},
		SupportedFormats: []string{"csv", "zip"},
	}
}

// ValidateRecord validates a renter payment import record
func (p *RenterPaymentImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	record = p.normalizeRecord(record)

	var errors []importDomain.ValidationError

	// Either lease_id or renter_code must be provided — or a legacy lease reference the importer resolves
	// server-side (legacy_lease_id / legacy_lease_number, or legacy_renter_id + legacy_unit_id).
	leaseID := strings.TrimSpace(record["lease_id"])
	renterCode := strings.TrimSpace(record["renter_code"])
	if leaseID == "" && renterCode == "" && !hasLegacyLeaseRef(record) {
		errors = append(errors, importDomain.ValidationError{
			Column:  "lease_id/renter_code",
			Message: "either lease_id / renter_code / legacy ids is required",
		})
	}

	// Validate amount_due
	amountDueStr := strings.TrimSpace(record["amount_due"])
	if amountDueStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "amount_due",
			Message: "amount_due is required",
		})
	} else {
		amountDue, err := parseAmount(amountDueStr)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "amount_due",
				Value:   amountDueStr,
				Message: fmt.Sprintf("invalid amount_due: %v", err),
			})
		} else if amountDue < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "amount_due",
				Value:   amountDueStr,
				Message: "amount_due must be positive",
			})
		}
	}

	// Validate amount_paid
	amountPaidStr := strings.TrimSpace(record["amount_paid"])
	if amountPaidStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "amount_paid",
			Message: "amount_paid is required",
		})
	} else {
		amountPaid, err := parseAmount(amountPaidStr)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "amount_paid",
				Value:   amountPaidStr,
				Message: fmt.Sprintf("invalid amount_paid: %v", err),
			})
		} else if amountPaid < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "amount_paid",
				Value:   amountPaidStr,
				Message: "amount_paid cannot be negative",
			})
		}
	}

	// Validate due_date
	dueDateStr := strings.TrimSpace(record["due_date"])
	if dueDateStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "due_date",
			Message: "due_date is required",
		})
	} else {
		_, err := parseDate(dueDateStr)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "due_date",
				Value:   dueDateStr,
				Message: fmt.Sprintf("invalid due_date format: %v", err),
			})
		}
	}

	// Validate status
	status := strings.TrimSpace(record["status"])
	if status == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "status",
			Message: "status is required",
		})
	} else {
		validStatuses := map[string]bool{
			"paid":      true,
			"partial":   true,
			"overdue":   true,
			"cancelled": true,
			"pending":   true,
		}
		if !validStatuses[status] {
			errors = append(errors, importDomain.ValidationError{
				Column:  "status",
				Value:   status,
				Message: "status must be one of: paid, partial, overdue, cancelled, pending",
			})
		}
	}

	// Validate paid_date if status is paid or partial
	paidDateStr := strings.TrimSpace(record["paid_date"])
	if (status == "paid" || status == "partial") && paidDateStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "paid_date",
			Message: "paid_date is required when status is paid or partial",
		})
	} else if paidDateStr != "" {
		_, err := parseDate(paidDateStr)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "paid_date",
				Value:   paidDateStr,
				Message: fmt.Sprintf("invalid paid_date format: %v", err),
			})
		}
	}

	// Validate payment_method if provided using the catalog when available.
	// Falls back to accepting any non-empty string when no catalog is injected
	// (preserves legacy behaviour for processors built without catalog wiring).
	paymentMethod := strings.TrimSpace(record["payment_method"])
	if paymentMethod != "" {
		if p.catalog != nil {
			if !p.catalog.IsValid(paymentMethod, p.tenantRegulatoryProfile) {
				errors = append(errors, importDomain.ValidationError{
					Column:  "payment_method",
					Value:   paymentMethod,
					Message: "invalid payment_method",
				})
			}
		}
		// When catalog is nil: accept any non-empty value (legacy path).
	}

	// Validate late_fee_amount if provided
	lateFeeStr := strings.TrimSpace(record["late_fee_amount"])
	if lateFeeStr != "" {
		lateFee, err := parseAmount(lateFeeStr)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "late_fee_amount",
				Value:   lateFeeStr,
				Message: fmt.Sprintf("invalid late_fee_amount: %v", err),
			})
		} else if lateFee < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "late_fee_amount",
				Value:   lateFeeStr,
				Message: "late_fee_amount cannot be negative",
			})
		}
	}

	// Phase 8: Validate opening_balance if provided
	openingBalanceStr := strings.TrimSpace(record["opening_balance"])
	if openingBalanceStr != "" {
		openingBalance, err := parseAmount(openingBalanceStr)
		if err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "opening_balance",
				Value:   openingBalanceStr,
				Message: fmt.Sprintf("invalid opening_balance: %v", err),
			})
		} else if openingBalance < 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "opening_balance",
				Value:   openingBalanceStr,
				Message: "opening_balance cannot be negative",
			})
		}
	}

	// Phase 9: Enhanced cross-field validation rules

	// Rule: status=paid but amount_paid=0 is an error
	if status == "paid" {
		amountPaidStr2 := strings.TrimSpace(record["amount_paid"])
		if amountPaidStr2 != "" {
			amountPaid2, err2 := parseAmount(amountPaidStr2)
			if err2 == nil && amountPaid2 == 0 {
				errors = append(errors, importDomain.ValidationError{
					Column:  "amount_paid",
					Value:   amountPaidStr2,
					Message: "status is 'paid' but amount_paid is 0",
				})
			}
		}
	}

	// Rule: amount_paid > amount_due is a warning (reported as a validation error with a warning prefix)
	amountDueStr2 := strings.TrimSpace(record["amount_due"])
	amountPaidStr3 := strings.TrimSpace(record["amount_paid"])
	if amountDueStr2 != "" && amountPaidStr3 != "" {
		amountDue2, err2 := parseAmount(amountDueStr2)
		amountPaid3, err3 := parseAmount(amountPaidStr3)
		if err2 == nil && err3 == nil && amountPaid3 > amountDue2 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "amount_paid",
				Value:   amountPaidStr3,
				Message: "warning: amount_paid exceeds amount_due (overpayment)",
			})
		}
	}

	// Rule: status=paid but paid_date empty is a warning (not a blocking error — processor will default to due_date)
	if (status == "paid" || status == "partial") && strings.TrimSpace(record["paid_date"]) == "" {
		// Remove the hard error that was added above for paid/partial with missing paid_date,
		// and replace with a warning. We do this by scanning the errors slice.
		filteredErrors := errors[:0]
		for _, e := range errors {
			if e.Column == "paid_date" && e.Message == "paid_date is required when status is paid or partial" {
				// Convert to warning
				filteredErrors = append(filteredErrors, importDomain.ValidationError{
					Column:  "paid_date",
					Message: "warning: paid_date missing for paid status; will default to due_date",
				})
			} else {
				filteredErrors = append(filteredErrors, e)
			}
		}
		errors = filteredErrors
	}

	return errors
}

// ProcessRecord processes a single renter payment import record
func (p *RenterPaymentImportProcessor) ProcessRecord(
	ctx context.Context,
	record map[string]string,
	tenantID, userID domain.ID,
	options importDomain.ProcessOptions,
) (*importDomain.ProcessResult, error) {
	record = p.normalizeRecord(record)

	result := &importDomain.ProcessResult{
		Success: false,
		Action:  importDomain.ImportActionFailed,
	}

	// Validate record first — only block on hard errors (not warnings)
	validationErrors := p.ValidateRecord(ctx, record)
	var hardErrors []importDomain.ValidationError
	for _, e := range validationErrors {
		if !strings.HasPrefix(e.Message, "warning:") {
			hardErrors = append(hardErrors, e)
		}
	}
	if len(hardErrors) > 0 {
		result.ValidationErrors = hardErrors
		return result, nil
	}

	// Skip processing if validate-only mode
	if options.ValidateOnly {
		result.Success = true
		result.Action = importDomain.ImportActionSkipped
		return result, nil
	}

	// Resolve the lease
	lease, err := p.resolveLease(ctx, record, tenantID)
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorNotFound,
				Message: fmt.Sprintf("failed to resolve lease: %v", err),
			},
		}
		return result, nil
	}

	// Phase 4b — matcher hook routing.
	// When the hook is wired AND the row carries any of the 4 new optional
	// matcher columns (payment_kind, line_items, coverage_periods,
	// bundle_id), route through the hook instead of the legacy code path.
	// Old-format rows fall through to the legacy logic unchanged.
	if p.matcherHook != nil && hasMatcherColumns(record) {
		return p.processViaMatcherHook(ctx, record, lease, tenantID, userID)
	}

	// Parse amounts
	currency := strings.TrimSpace(record["currency"])
	amountDue, _ := parseAmount(strings.TrimSpace(record["amount_due"]))
	amountPaid, _ := parseAmount(strings.TrimSpace(record["amount_paid"]))
	lateFeeAmount := int64(0)
	if lateFeeStr := strings.TrimSpace(record["late_fee_amount"]); lateFeeStr != "" {
		lateFeeAmount, _ = parseAmount(lateFeeStr)
	}

	// Parse dates
	dueDate, _ := parseDate(strings.TrimSpace(record["due_date"]))
	var paidDate *time.Time
	if paidDateStr := strings.TrimSpace(record["paid_date"]); paidDateStr != "" {
		pd, _ := parseDate(paidDateStr)
		paidDate = &pd
	}

	// Phase 9: if status is paid/partial and paid_date is missing, default to due_date
	status := strings.TrimSpace(record["status"])
	if (status == "paid" || status == "partial") && paidDate == nil {
		pd := dueDate
		paidDate = &pd
	}

	leaseKey := lease.ID.String()

	// Phase 8: Opening balance — process on the first row for this lease
	if p.seenLeases != nil && !p.seenLeases[leaseKey] {
		if openingBalanceStr := strings.TrimSpace(record["opening_balance"]); openingBalanceStr != "" {
			openingBalance, obErr := parseAmount(openingBalanceStr)
			if obErr == nil && openingBalance > 0 {
				// Check for existing opening balance to avoid duplicates
				existingOB, obCheckErr := p.paymentRepo.FindOpeningBalanceByLease(ctx, lease.ID, tenantID)
				if obCheckErr != nil {
					fmt.Printf("Warning: failed to check for existing opening balance: %v\n", obCheckErr)
				}
				if existingOB == nil {
					// Build the opening balance payment
					openingBalanceNotes := "Solde reporté du système précédent / Opening balance from legacy system"
					obPayment, obCreateErr := rentalDomain.NewRentPayment(
						lease.ID,
						domain.Money{Amount: openingBalance, Currency: currency},
						dueDate,
						tenantID,
						userID,
					)
					if obCreateErr != nil {
						fmt.Printf("Warning: failed to create opening balance payment: %v\n", obCreateErr)
					} else {
						obPayment.PaymentType = rentalDomain.PaymentTypeOpeningBalance
						obPayment.AmountPaid = domain.Money{Amount: 0, Currency: currency}
						obPayment.Status = rentalDomain.PaymentStatusOverdue
						obPayment.Source = "import"
						obPayment.LedgerStatus = "pending"
						obPayment.PaymentNotes = &openingBalanceNotes
						// Stamp ImportJobID so this row appears in the
						// end-of-job ledger-posting report's total_requested
						// count (it won't be auto-posted because status is
						// "overdue" not "paid/partial", but at least the
						// counts reconcile against the CSV row count).
						if p.currentImportJobID != "" {
							jobID := p.currentImportJobID
							obPayment.ImportJobID = &jobID
						}

						if saveErr := p.paymentRepo.Create(ctx, obPayment); saveErr != nil {
							fmt.Printf("Warning: failed to save opening balance payment: %v\n", saveErr)
						}
					}
				} else {
					fmt.Printf("Info: opening balance already exists for lease %s, skipping\n", leaseKey)
				}
			}
		}
	}

	// Mark this lease as seen (after opening balance logic)
	if p.seenLeases != nil {
		p.seenLeases[leaseKey] = true
	}

	// Phase 9 (UPSERT/SUM): check for an existing payment at (lease, due_date).
	//
	// Three coexisting sources of rent_payments rows:
	//   - source='manual', status='pending', amount_paid=0  →  placeholder
	//     auto-generated by the recurring-rent generator at lease creation.
	//     Safe to OVERWRITE with the imported actuals (reset money fields).
	//   - source='import' (a previously-imported row from THIS or a prior
	//     import for the same period)  →  installment summing: accumulate
	//     the new CSV row's amount_paid via RecordPayment so legacy tenants
	//     who paid the same month in multiple installments don't lose money.
	//     The drain still emits one cumulative transaction at end-of-job
	//     (per-installment ledger transactions are a Phase 2 follow-up —
	//     see docs/proposals/bug-fixes/renter-payment-import-installments.md).
	//   - source='manual' but status!='pending' OR amount_paid>0  →  real
	//     operational data entered by an admin. Preserve SkipDuplicates
	//     semantics to avoid colliding with operator records.
	//
	// Without the source='import' branch, every second-installment CSV row
	// was silently dropped with Success=Skipped — observed on KCRA where
	// 1,440 rows worth ~478M XOF vanished during re-import.
	var existingPayment *rentalDomain.RentPayment
	var isInstallmentSum bool
	{
		ep, dupErr := p.paymentRepo.FindByLeaseAndDueDate(ctx, lease.ID, dueDate, tenantID)
		if dupErr != nil {
			fmt.Printf("Warning: failed to check for existing payment: %v\n", dupErr)
		} else if ep != nil {
			isPlaceholder := ep.Source == "manual" &&
				ep.Status == rentalDomain.PaymentStatusPending &&
				ep.AmountPaid.Amount == 0
			switch {
			case isPlaceholder:
				existingPayment = ep
				// money fields reset below; placeholder absorbs the import.
			case ep.Source == "import":
				// Currency mismatch — installments must share the row's
				// currency. Reject as a per-row validation error rather
				// than a silent skip (proposal Q3: no mixed currency per
				// tenant, surface as Failed not Skipped).
				if ep.AmountDue.Currency != currency {
					result.ProcessingErrors = []importDomain.ProcessingError{
						{
							Code: importDomain.ProcessingErrorValidation,
							Message: fmt.Sprintf("installment currency %s does not match existing payment currency %s for lease %s due_date %s",
								currency, ep.AmountDue.Currency, leaseKey, dueDate.Format("2006-01-02")),
						},
					}
					return result, nil
				}
				existingPayment = ep
				isInstallmentSum = true
				fmt.Printf("Info: summing installment for lease %s, due_date %s (existing amount_paid=%d, adding %d)\n",
					leaseKey, dueDate.Format("2006-01-02"), ep.AmountPaid.Amount, amountPaid)
			case options.SkipDuplicates:
				fmt.Printf("Info: duplicate payment skipped for lease %s, due_date %s (existing source=%s status=%s)\n",
					leaseKey, dueDate.Format("2006-01-02"), ep.Source, ep.Status)
				result.Success = true
				result.Action = importDomain.ImportActionSkipped
				return result, nil
			}
			// SkipDuplicates=false and not a placeholder/import → fall through
			// and create a sibling payment row (caller has accepted duplicates).
		}
	}

	// Get-or-create the rent payment object.
	var payment *rentalDomain.RentPayment
	switch {
	case existingPayment != nil && isInstallmentSum:
		// Installment summing: KEEP the existing money fields so the
		// upcoming RecordPayment call accumulates into the running total
		// instead of starting from zero. AmountDue is also preserved —
		// later CSV rows for the same period should already carry the same
		// due amount; if not, the first row's value wins (legacy quirks
		// like a one-off rent adjustment should be captured operationally).
		payment = existingPayment
	case existingPayment != nil:
		// Placeholder adoption: reset money fields to the imported actuals
		// before status-specific logic re-applies them.
		payment = existingPayment
		payment.AmountDue = domain.Money{Amount: amountDue, Currency: currency}
		payment.AmountPaid = domain.Money{Amount: 0, Currency: currency}
		payment.LateFeeAmount = domain.Money{Amount: 0, Currency: currency}
		payment.PaidDate = nil
		payment.Status = rentalDomain.PaymentStatusPending
	default:
		newPayment, err := rentalDomain.NewRentPayment(
			lease.ID,
			domain.Money{Amount: amountDue, Currency: currency},
			dueDate,
			tenantID,
			userID,
		)
		if err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorValidation,
					Message: fmt.Sprintf("failed to create payment: %v", err),
				},
			}
			return result, nil
		}
		payment = newPayment
	}

	// Set import tracking fields
	payment.Source = "import"
	payment.PaymentType = rentalDomain.PaymentTypeRent

	// Set ledger status based on skip_ledger flag.
	//
	// Semantics (PostToLedger at ledger_posting_service.go:86-94 skips any
	// payment whose ledger_status is "posted" or "skipped"):
	//   skip_ledger=true  → "skipped" : operator opted out; auto-trigger ignores.
	//   skip_ledger=false → "pending" : operator wants posting; auto-trigger picks it up.
	//
	// Prior to 2026-05-17 these were INVERTED — skip_ledger=false set
	// "posted" immediately, so the auto-trigger saw "already posted" and
	// skipped every payment. Observed on Butler with skipped=7541 in the job
	// report despite all rows having skip_ledger=FALSE in the CSV.
	skipLedger := parseBool(strings.TrimSpace(record["skip_ledger"]), true)
	if skipLedger {
		payment.LedgerStatus = "skipped"
	} else {
		payment.LedgerStatus = "pending"
	}

	// Stamp the import job ID set by PreProcess so the end-of-job auto
	// ledger-posting can find these payments. Empty string when this
	// processor was used outside the import-job lifecycle (e.g. a unit test
	// that calls ProcessRecord directly without invoking PreProcess first).
	if p.currentImportJobID != "" {
		jobID := p.currentImportJobID
		payment.ImportJobID = &jobID
	} else {
		payment.ImportJobID = nil
	}

	// Apply status-specific logic
	paymentMethod := strings.TrimSpace(record["payment_method"])
	transactionRef := strings.TrimSpace(record["transaction_reference"])
	notes := strings.TrimSpace(record["notes"])

	switch status {
	case "paid", "partial":
		// Record the payment
		if paymentMethod == "" {
			paymentMethod = "other"
		}
		if transactionRef == "" {
			transactionRef = fmt.Sprintf("IMPORT-%s", time.Now().Format("20060102150405"))
		}

		// RentPayment.RecordPayment refuses calls once status is paid/overpaid
		// (domain guard against double-recording on operational records). For
		// installment summing in the import path, that guard would reject the
		// Ndzie-Claudia case (renter pays the same period twice) and surface
		// it as a processing error. Loosen it here by transiently demoting
		// status to 'pending' before RecordPayment — the call's own switch
		// will recompute the correct final status from the cumulative paid
		// vs due totals (overpaid when paid > due, paid when equal, partial
		// otherwise). Import-only relaxation; operational path is untouched.
		if isInstallmentSum &&
			(payment.Status == rentalDomain.PaymentStatusPaid ||
				payment.Status == rentalDomain.PaymentStatusOverpaid) {
			payment.Status = rentalDomain.PaymentStatusPartial
		}

		err = payment.RecordPayment(
			domain.Money{Amount: amountPaid, Currency: currency},
			paymentMethod,
			transactionRef,
			userID,
		)
		if err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorValidation,
					Message: fmt.Sprintf("failed to record payment: %v", err),
				},
			}
			return result, nil
		}

		// Set paid date (already defaulted to due_date if missing above)
		if paidDate != nil {
			payment.PaidDate = paidDate
		}

	case "overdue":
		// Apply late fee and mark as overdue
		lateFee := domain.Money{Amount: lateFeeAmount, Currency: currency}
		err = payment.MarkAsOverdue(lateFee, userID)
		if err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorValidation,
					Message: fmt.Sprintf("failed to mark as overdue: %v", err),
				},
			}
			return result, nil
		}

	case "cancelled":
		// Cancel the payment
		cancelReason := notes
		if cancelReason == "" {
			cancelReason = "Cancelled during import"
		}
		err = payment.Cancel(cancelReason, userID)
		if err != nil {
			result.ProcessingErrors = []importDomain.ProcessingError{
				{
					Code:    importDomain.ProcessingErrorValidation,
					Message: fmt.Sprintf("failed to cancel payment: %v", err),
				},
			}
			return result, nil
		}

	case "pending":
		// Already in pending status from NewRentPayment
		// Just apply late fee if provided
		if lateFeeAmount > 0 {
			lateFee := domain.Money{Amount: lateFeeAmount, Currency: currency}
			err = payment.ApplyLateFee(lateFee, userID)
			if err != nil {
				// Don't fail the import for late fee errors
				fmt.Printf("Warning: failed to apply late fee: %v\n", err)
			}
		}
	}

	// Add notes if provided
	if notes != "" {
		payment.PaymentNotes = &notes
	}

	// Save the payment — UPDATE if we adopted an existing row (either a
	// placeholder or an installment-sum target), CREATE otherwise.
	if existingPayment != nil {
		err = p.paymentRepo.Update(ctx, payment)
	} else {
		err = p.paymentRepo.Create(ctx, payment)
	}
	if err != nil {
		result.ProcessingErrors = []importDomain.ProcessingError{
			{
				Code:    importDomain.ProcessingErrorDatabase,
				Message: fmt.Sprintf("failed to save payment: %v", err),
			},
		}
		return result, nil
	}

	// Bug B Phase 2 — per-installment inline ledger posting. Emits ONE
	// financial.transactions row for THIS CSV row's installment, idempotency-
	// keyed off the CSV's transaction_reference so re-imports don't double.
	// First installment (new rent_payment) → rent_legs=full (4 legs).
	// Subsequent installments (isInstallmentSum) → rent_legs=payment_only
	// (3 legs, no charge — the first installment already emitted the charge
	// for this (lease, due_date)).
	//
	// Nil-safe: when the poster isn't wired, falls back to the legacy
	// behaviour (end-of-job drain emits one cumulative transaction per row).
	if p.installmentPoster != nil &&
		payment.LedgerStatus == "pending" &&
		(status == "paid" || status == "partial") &&
		amountPaid > 0 {
		if lease.BillingMode == rentalDomain.BillingModeInvoice {
			// IF-9 — per-lease ledger-feeder exclusivity: this lease is fed
			// by the invoice lifecycle (InvoiceLedgerPoster), not the
			// schedule-driven 4-leg projection. Skip the schedule post as a
			// clean no-op and flip ledger_status so the pending-drain never
			// revisits this row on the schedule path — the renter
			// charge/payment for this installment is instead posted via
			// maybeSettleInlineInvoice / the invoice feeder elsewhere in this
			// import run.
			fmt.Printf("Info: skipping schedule-driven PostInstallment for payment %s — lease %s is invoice-mode\n",
				payment.ID.String(), lease.ID.String())
			payment.LedgerStatus = "posted"
			if updErr := p.paymentRepo.Update(ctx, payment); updErr != nil {
				fmt.Printf("Warning: failed to mark ledger_status='posted' (invoice-mode skip) for payment %s: %v\n",
					payment.ID.String(), updErr)
			}
		} else {
			installmentPaidDate := dueDate
			if paidDate != nil {
				installmentPaidDate = *paidDate
			}
			// Per-(lease, due_date) installment ordinal. Drives the fallback
			// idempotency-key suffix when the CSV doesn't carry a unique
			// transaction_reference; ensures installment 2+ don't collide with
			// installment 1 on the unique index (which would silently dedupe).
			seqKey := lease.ID.String() + ":" + dueDate.Format("2006-01-02")
			if p.installmentSeq == nil {
				p.installmentSeq = make(map[string]int)
			}
			p.installmentSeq[seqKey]++
			spec := importServices.InstallmentSpec{
				Amount:               domain.Money{Amount: amountPaid, Currency: currency},
				PaidDate:             installmentPaidDate,
				PaymentMethod:        paymentMethod,
				TransactionReference: strings.TrimSpace(record["transaction_reference"]),
				InstallmentIndex:     p.installmentSeq[seqKey],
				IsFirstInstallment:   !isInstallmentSum,
			}
			if postErr := p.installmentPoster.PostInstallment(ctx, payment, spec, p.currentImportJobID, tenantID, userID); postErr != nil {
				// Non-fatal — leave ledger_status='pending' so the end-of-job
				// drain retries (with cumulative semantics, losing per-installment
				// audit for this row but recovering the money).
				fmt.Printf("Warning: PostInstallment failed for payment %s (ref=%s): %v\n",
					payment.ID.String(), spec.TransactionReference, postErr)
			} else {
				// Inline post succeeded — flip ledger_status so the drain skips
				// this rent_payment at end-of-job.
				payment.LedgerStatus = "posted"
				if updErr := p.paymentRepo.Update(ctx, payment); updErr != nil {
					// Drain would re-post with cumulative — non-fatal for the
					// row itself, but a warning so operators can investigate.
					fmt.Printf("Warning: PostInstallment OK but failed to mark ledger_status='posted' for payment %s: %v\n",
						payment.ID.String(), updErr)
				}
			}
		}
	}

	// Extract and upload attachments from ZIP if present
	if attachmentFiles := strings.TrimSpace(record["attachment_files"]); attachmentFiles != "" && p.zipArchive != nil && p.fileService != nil {
		fileNames := strings.Split(attachmentFiles, ",")
		for _, fn := range fileNames {
			fn = strings.TrimSpace(fn)
			if fn == "" {
				continue
			}
			if !p.zipArchive.HasFile(fn) {
				continue
			}
			fileReader, _, err := p.zipArchive.GetFile(fn)
			if err != nil {
				continue
			}
			content, err := io.ReadAll(fileReader)
			fileReader.Close()
			if err != nil {
				continue
			}
			contentType := mime.TypeByExtension(filepath.Ext(fn))
			if contentType == "" {
				contentType = "application/octet-stream"
			}
			_, _ = p.fileService.SaveUploadedFileWithEntity(
				ctx, bytes.NewReader(content), filepath.Base(fn), contentType,
				tenantID, "rent_payment", payment.ID, filesDomain.FileCategoryFinancialDocument,
			)
		}
	}

	// Post to ledger if skip_ledger is false and payment is paid/partial
	if !skipLedger && (status == "paid" || status == "partial") {
		err = p.postToLedger(ctx, payment, lease, tenantID)
		if err != nil {
			// Log warning but don't fail the import
			fmt.Printf("Warning: failed to post to ledger: %v\n", err)
		}
	}

	// Phase D — inline invoice: if the row carries an invoice_* block, upsert the
	// legacy invoice and correlate this payment to it (non-fatal).
	p.maybeSettleInlineInvoice(ctx, record, payment, lease, tenantID, userID)

	result.Success = true
	result.Action = importDomain.ImportActionCreated
	result.EntityID = &payment.ID

	return result, nil
}

// PreProcess is called before processing starts. Initialises per-job state.
func (p *RenterPaymentImportProcessor) PreProcess(ctx context.Context, job *importDomain.ImportJob) error {
	// Reset the seen-leases map for each import job so that opening_balance is
	// correctly handled on the first row per lease, regardless of import order.
	p.seenLeases = make(map[string]bool)

	// Reset the per-(lease, due_date) installment counter so each job starts
	// fresh — fallback idempotency keys are unique within a job.
	p.installmentSeq = make(map[string]int)

	// Stamp every payment created in this job with the job ID so the end-of-job
	// auto ledger-posting can locate them via getPaymentsByImportJob.
	p.currentImportJobID = ""
	if job != nil {
		p.currentImportJobID = job.ID.String()
	}

	// Resolve the tenant's regulatory profile once per job so that ValidateRecord
	// can perform catalog-filtered payment method validation without a per-row
	// DB call. Defaults to "" (universal-only) when fetcher is unavailable.
	p.tenantRegulatoryProfile = ""
	if p.profileFetcher != nil && job != nil {
		p.tenantRegulatoryProfile = p.profileFetcher(ctx, job.TenantID)
	}

	// Self-heal: ensure both agency account kinds (commission_revenue + cash) exist
	// before processing rows. This is idempotent — existing rows are left unchanged.
	// Failure is non-fatal: a warning is logged and the import proceeds. The first
	// payout attempt will fail later if the cash row is truly missing.
	if p.agencyAccountService != nil && job != nil {
		if err := p.agencyAccountService.EnsureAccountsProvisioned(ctx, job.TenantID, job.CreatedBy, "XOF"); err != nil {
			fmt.Printf("[RenterPaymentImport] Warning: failed to ensure agency accounts for tenant %s: %v\n", job.TenantID, err)
		}
	}

	// Apply the per-job legacy-invoice id policy to the inline bridge. Empty /
	// unknown values keep the bridge defaults (regenerate / error).
	p.invCreated, p.invSkipped, p.invFailed, p.invUnlinked, p.invNoStableRef = 0, 0, 0, 0, 0
	if p.invoiceBridge != nil && job != nil && job.Options != nil {
		var mode financialServices.LegacyIDMode
		if v, ok := job.Options["legacy_invoice_id_mode"].(string); ok {
			if m := financialServices.LegacyIDMode(strings.ToLower(strings.TrimSpace(v))); m == financialServices.LegacyIDPreserve || m == financialServices.LegacyIDRegenerate {
				mode = m
			}
		}
		var coll financialServices.CollisionPolicy
		if v, ok := job.Options["on_number_collision"].(string); ok {
			switch c := financialServices.CollisionPolicy(strings.ToLower(strings.TrimSpace(v))); c {
			case financialServices.CollisionError, financialServices.CollisionSkip, financialServices.CollisionSuffix:
				coll = c
			}
		}
		p.invoiceBridge.WithOptions(mode, coll)
	}

	// Prefetch the tenant's legacy-id → MAAGI maps once per job (server-side resolution; no export/bundle).
	p.legacyMaps = nil
	if p.legacyResolver != nil && job != nil {
		maps, err := p.legacyResolver.Prefetch(ctx, job.TenantID)
		if err != nil {
			return fmt.Errorf("prefetch legacy entity maps: %w", err)
		}
		p.legacyMaps = maps
		if len(maps.Duplicates) > 0 {
			fmt.Printf("WARN: renter-payment import — %d ambiguous legacy id(s) dropped from resolution (rows referencing them will fail): %+v\n", len(maps.Duplicates), maps.Duplicates)
		}
	}

	return nil
}

// PostProcess is called after processing completes (optional hook)
func (p *RenterPaymentImportProcessor) PostProcess(ctx context.Context, job *importDomain.ImportJob, results *importDomain.BatchResults) error {
	// Inline-invoice diagnostics: surface a per-job summary so it's obvious
	// whether invoices were created (and why any were skipped/failed) without
	// grepping per-row warnings. created=0 with skipped>0 typically means the
	// file carried no legacy_invoice_id column.
	if p.invoiceBridge != nil {
		fmt.Printf("[RenterPaymentImport] inline invoices — created=%d skipped=%d failed=%d unlinked=%d no_stable_ref=%d\n",
			p.invCreated, p.invSkipped, p.invFailed, p.invUnlinked, p.invNoStableRef)
		if p.invNoStableRef > 0 {
			fmt.Printf("[RenterPaymentImport] WARNING: %d invoice-mode payment(s) settled with no transaction_reference — these rows are NOT re-import-safe (a re-run would double-settle them). Supply stable references and re-import to make them idempotent.\n",
				p.invNoStableRef)
		}
	}
	return nil
}

// SupportsOperation checks if an operation is supported
func (p *RenterPaymentImportProcessor) SupportsOperation(operation importDomain.Operation) bool {
	switch operation {
	case importDomain.OperationCreate, importDomain.OperationValidate:
		return true
	default:
		return false
	}
}
