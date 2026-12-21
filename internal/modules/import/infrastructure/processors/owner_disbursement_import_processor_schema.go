package processors

import (
	"context"
	"strconv"
	"strings"

	financialDomain "maagi/internal/modules/financial/domain"
	importDomain "maagi/internal/modules/import/domain"
)

// GetTemplate returns the import template for owner disbursements
func (p *OwnerDisbursementImportProcessor) GetTemplate() *importDomain.ProcessorTemplate {
	return &importDomain.ProcessorTemplate{
		EntityType:  importDomain.EntityTypeOwnerDisbursements,
		DisplayName: "Owner Disbursements",
		Description: "Import historical owner disbursement records with commission tracking",
		Fields: []importDomain.TemplateField{
			{
				Name:        "property_id",
				DisplayName: "Property ID",
				Required:    true,
				DataType:    "string",
				Description: "Property UUID or property code",
				Example:     "550e8400-e29b-41d4-a716-446655440000",
			},
			{
				Name:        "owner_code",
				DisplayName: "Owner Code",
				Required:    false, // conditionally required — see owner_email
				DataType:    "string",
				Description: "Stable owner identifier from MAAGI (preferred — works for legacy owners without registered emails). Either owner_code OR owner_email is required.",
				Example:     "P-DR6K2",
			},
			{
				Name:        "owner_email",
				DisplayName: "Owner Email",
				Required:    false, // conditionally required — see owner_code (deprecated; prefer owner_code)
				DataType:    "email",
				Description: "[Deprecated] Owner email for resolution. Kept for backwards compatibility — prefer owner_code which is stable, present for every owner, and not PII. Either owner_code OR owner_email is required.",
				Example:     "owner@example.com",
			},
			{
				Name:        "legacy_owner_id",
				DisplayName: "Legacy Owner ID",
				Required:    false,
				DataType:    "string",
				Description: "Legacy source owner id (from the system being migrated). Resolves BOTH the owner and a deterministic representative property server-side (a disbursement is owner-level with no property in the source); when present, property_id / owner_code / owner_email are not required. See internal-legacy-id-resolution.md.",
				Example:     "105",
			},
			{
				Name:        "amount",
				DisplayName: "Amount",
				Required:    true,
				DataType:    "number",
				Description: "Gross disbursement amount",
				Example:     "500000",
			},
			{
				Name:        "currency",
				DisplayName: "Currency",
				Required:    false,
				DataType:    "string",
				Description: "Currency code (default: XOF)",
				Example:     "XOF",
			},
			{
				Name:        "commission_amount",
				DisplayName: "Commission Amount",
				Required:    false,
				DataType:    "number",
				Description: "Agency commission deducted",
				Example:     "50000",
			},
			{
				Name:        "commission_rate",
				DisplayName: "Commission Rate",
				Required:    false,
				DataType:    "number",
				Description: "Commission rate percentage",
				Example:     "10",
			},
			{
				Name:        "net_amount",
				DisplayName: "Net Amount",
				Required:    false,
				DataType:    "number",
				Description: "Net amount after commission",
				Example:     "450000",
			},
			{
				Name:        "disbursement_date",
				DisplayName: "Disbursement Date",
				Required:    true,
				DataType:    "date",
				Description: "Date of disbursement (YYYY-MM-DD)",
				Example:     "2024-01-15",
			},
			{
				Name:        "period_start",
				DisplayName: "Period Start",
				Required:    false,
				DataType:    "date",
				Description: "Start of rental period covered (YYYY-MM-DD)",
				Example:     "2024-01-01",
			},
			{
				Name:        "period_end",
				DisplayName: "Period End",
				Required:    false,
				DataType:    "date",
				Description: "End of rental period covered (YYYY-MM-DD)",
				Example:     "2024-01-31",
			},
			{
				Name:        "payment_method",
				DisplayName: "Payment Method",
				Required:    false,
				DataType:    "string",
				Description: "Payment method (bank_transfer, cash, check, orange_money, wave, other)",
				Example:     "bank_transfer",
			},
			{
				Name:        "transaction_reference",
				DisplayName: "Transaction Reference",
				Required:    false,
				DataType:    "string",
				Description: "External transaction reference number",
				Example:     "TXN-2024-001",
			},
			{
				Name:        "statement_line_ref",
				DisplayName: "Statement line",
				Required:    false,
				DataType:    "string",
				Description: "The statement line this payout was made on (mobile money, cash to a relative). Such a payout sits alongside the statement's main payout and is deduplicated by its line",
				Example:     "legacy:18839",
			},
			{
				Name:        "status",
				DisplayName: "Status",
				Required:    true,
				DataType:    "string",
				Description: "Disbursement status (completed, pending, cancelled)",
				Example:     "completed",
			},
			{
				Name:        "notes",
				DisplayName: "Notes",
				Required:    false,
				DataType:    "string",
				Description: "Additional notes about the disbursement",
				Example:     "Monthly rental disbursement",
			},
			{
				Name:        "engagement_id",
				DisplayName: "Engagement ID",
				Required:    false,
				DataType:    "uuid",
				Description: "Related engagement UUID",
				Example:     "550e8400-e29b-41d4-a716-446655440001",
			},
			{
				Name:        "attachment_files",
				DisplayName: "Attachment Files",
				Required:    false,
				DataType:    "string",
				Description: "Comma-separated list of attachment file names",
				Example:     "receipt.pdf,invoice.pdf",
			},
			{
				Name:        "skip_ledger",
				DisplayName: "Skip Ledger",
				Required:    false,
				DataType:    "boolean",
				Description: "Skip ledger posting (default: true)",
				Example:     "true",
			},
			{
				Name:        "opening_balance",
				DisplayName: "Opening Balance",
				Required:    false,
				DataType:    "number",
				Description: "Per-owner balance at cutoff date. Positive = agency owes owner. Only read on the first row per owner.",
				Example:     "630000",
			},
		},
		SampleData: []map[string]string{
			{
				"property_id":           "550e8400-e29b-41d4-a716-446655440000",
				"owner_email":           "owner@example.com",
				"amount":                "500000",
				"currency":              "XOF",
				"commission_amount":     "50000",
				"commission_rate":       "10",
				"net_amount":            "450000",
				"disbursement_date":     "2024-01-15",
				"period_start":          "2024-01-01",
				"period_end":            "2024-01-31",
				"payment_method":        "bank_transfer",
				"transaction_reference": "TXN-2024-001",
				"status":                "completed",
				"notes":                 "Monthly rental disbursement",
				"skip_ledger":           "true",
			},
		},
		SupportedFormats: []string{"csv", "zip"},
	}
}

// ValidateRecord validates a single owner disbursement record
func (p *OwnerDisbursementImportProcessor) ValidateRecord(ctx context.Context, record map[string]string) []importDomain.ValidationError {
	var errors []importDomain.ValidationError

	// A legacy_owner_id (the source `idpro`) lets the importer resolve BOTH the owner and its
	// representative property server-side (no export/bundle) — so when it is present, the explicit
	// property_id / owner_code / owner_email are not required. See internal-legacy-id-resolution.md.
	hasLegacyOwner := strings.TrimSpace(record["legacy_owner_id"]) != ""

	// Validate required fields
	if !hasLegacyOwner && strings.TrimSpace(record["property_id"]) == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "property_id",
			Message: "property_id is required",
		})
	}

	// Owner identifier: either owner_code (preferred) OR owner_email (deprecated) OR a legacy_owner_id
	// the importer resolves server-side. One of the three MUST be provided.
	ownerCode := strings.TrimSpace(record["owner_code"])
	ownerEmail := strings.TrimSpace(record["owner_email"])
	if !hasLegacyOwner && ownerCode == "" && ownerEmail == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_code/owner_email",
			Message: "either owner_code (preferred), owner_email, or legacy_owner_id is required",
		})
	} else if !hasLegacyOwner && ownerCode == "" && !isValidEmail(ownerEmail) {
		// Only validate email format when it's the only identifier provided.
		// If owner_code is present, we don't care if email happens to be malformed.
		errors = append(errors, importDomain.ValidationError{
			Column:  "owner_email",
			Value:   ownerEmail,
			Message: "invalid email format",
		})
	}

	// Validate amount
	amountStr := strings.TrimSpace(record["amount"])
	if amountStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "amount",
			Message: "amount is required",
		})
	} else {
		amount, err := parseAmount(amountStr)
		if err != nil || amount <= 0 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "amount",
				Value:   amountStr,
				Message: "amount must be a positive number",
			})
		}
	}

	// Validate disbursement_date
	dateStr := strings.TrimSpace(record["disbursement_date"])
	if dateStr == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "disbursement_date",
			Message: "disbursement_date is required",
		})
	} else if d, err := parseDate(dateStr); err != nil {
		errors = append(errors, importDomain.ValidationError{
			Column:  "disbursement_date",
			Value:   dateStr,
			Message: "disbursement_date must be in YYYY-MM-DD format",
		})
	} else if d.Year() < minPlausibleYear {
		// A mistyped year (e.g. 0200 for 2026) parses but would post the payout centuries early.
		errors = append(errors, importDomain.ValidationError{
			Column:  "disbursement_date",
			Value:   dateStr,
			Message: "disbursement_date year is not plausible",
		})
	}

	// Validate status
	status := strings.TrimSpace(strings.ToLower(record["status"]))
	if status == "" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "status",
			Message: "status is required",
		})
	} else if status != "completed" && status != "pending" && status != "cancelled" {
		errors = append(errors, importDomain.ValidationError{
			Column:  "status",
			Value:   status,
			Message: "status must be one of: completed, pending, cancelled",
		})
	}

	// Validate optional numeric fields
	if commissionAmountStr := strings.TrimSpace(record["commission_amount"]); commissionAmountStr != "" {
		if _, err := parseAmount(commissionAmountStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "commission_amount",
				Value:   commissionAmountStr,
				Message: "commission_amount must be a valid number",
			})
		}
	}

	if commissionRateStr := strings.TrimSpace(record["commission_rate"]); commissionRateStr != "" {
		if rate, err := strconv.ParseFloat(commissionRateStr, 64); err != nil || rate < 0 || rate > 100 {
			errors = append(errors, importDomain.ValidationError{
				Column:  "commission_rate",
				Value:   commissionRateStr,
				Message: "commission_rate must be a number between 0 and 100",
			})
		}
	}

	if netAmountStr := strings.TrimSpace(record["net_amount"]); netAmountStr != "" {
		if _, err := parseAmount(netAmountStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "net_amount",
				Value:   netAmountStr,
				Message: "net_amount must be a valid number",
			})
		}
	}

	// Validate optional date fields
	if periodStartStr := strings.TrimSpace(record["period_start"]); periodStartStr != "" {
		if _, err := parseDate(periodStartStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "period_start",
				Value:   periodStartStr,
				Message: "period_start must be in YYYY-MM-DD format",
			})
		}
	}

	if periodEndStr := strings.TrimSpace(record["period_end"]); periodEndStr != "" {
		if _, err := parseDate(periodEndStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "period_end",
				Value:   periodEndStr,
				Message: "period_end must be in YYYY-MM-DD format",
			})
		}
	}

	// Validate payment method if provided.
	//
	// C7 (Payment Method Catalog Phase 2, Stage C): when a catalog is wired,
	// validate against the tenant's FULL resolved L0->L1->L2 catalog
	// (catalog.IsValidForTenant) instead of the static domain enum — this is
	// what lets a tenant-custom method code (Stage C decision #2) pass
	// validation instead of being wrongly rejected. When no catalog is
	// wired, fall back to the legacy enum predicate so behaviour is
	// unchanged for any caller that doesn't opt in (see WithCatalog).
	if paymentMethod := strings.TrimSpace(record["payment_method"]); paymentMethod != "" {
		valid := false
		if p.catalog != nil {
			valid = p.catalog.IsValidForTenant(ctx, paymentMethod, p.currentTenantID, p.tenantRegulatoryProfile)
		} else {
			valid = financialDomain.IsValidPaymentMethod(paymentMethod)
		}
		if !valid {
			methods := financialDomain.ValidPaymentMethods()
			strs := make([]string, len(methods))
			for i, m := range methods {
				strs[i] = string(m)
			}
			errors = append(errors, importDomain.ValidationError{
				Column:  "payment_method",
				Value:   paymentMethod,
				Message: "payment_method must be one of: " + strings.Join(strs, ", "),
			})
		}
	}

	// Validate opening_balance if provided (may be negative — negative means owner was overpaid)
	if obStr := strings.TrimSpace(record["opening_balance"]); obStr != "" {
		if _, err := parseSignedAmount(obStr); err != nil {
			errors = append(errors, importDomain.ValidationError{
				Column:  "opening_balance",
				Value:   obStr,
				Message: "opening_balance must be a valid number (may be negative)",
			})
		}
	}

	return errors
}
