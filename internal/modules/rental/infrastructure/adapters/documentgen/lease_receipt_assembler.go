package documentgen

import (
	"context"
	"fmt"
	"strings"
	"time"

	"maagi/internal/modules/documents/application/services"
	"maagi/internal/modules/documents/domain"
	financialServices "maagi/internal/modules/financial/application/services"
	propertyDomain "maagi/internal/modules/property/domain"
	rentalDomain "maagi/internal/modules/rental/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// LeaseReceiptAssembler assembles template data for lease receipt generation
// Supports two entity reference formats:
// 1. "lease_payment:{paymentID}" - receipt for a specific payment
// 2. "lease:{leaseID}" + options["billingMonth"] (format: "2025-10") - find payment for that month
// UserNameLookup resolves a user ID to a display name. Implemented by the user repository.
type UserNameLookup interface {
	GetUserDisplayName(ctx context.Context, userID sharedDomain.ID) (string, error)
}

// InvoiceReceiptReader builds a synthetic RentPayment from an invoice-mode
// lease's invoice + its payment allocations (IF-11 G9), so a receipt for an
// invoice-mode lease reflects the real billed/paid figures instead of falling
// back to lease-template data. Wired in bootstrap to the financial invoice +
// allocation repos so this module stays free of a financial-repo import.
type InvoiceReceiptReader interface {
	// SyntheticPaymentByInvoiceID returns the invoice as a receipt-ready payment,
	// or (nil, nil) when no such invoice exists for the tenant.
	SyntheticPaymentByInvoiceID(ctx context.Context, invoiceID, tenantID sharedDomain.ID) (*rentalDomain.RentPayment, error)
	// SyntheticPaymentByLeaseMonth returns the lease's invoice for the given month
	// as a receipt-ready payment, or (nil, nil) when there is none.
	SyntheticPaymentByLeaseMonth(ctx context.Context, leaseID, tenantID sharedDomain.ID, monthStart time.Time) (*rentalDomain.RentPayment, error)
}

// ContractDataAssembler is the narrow seam LeaseReceiptAssembler delegates to
// for lease-contract (document_type "lease") assembly. Satisfied by
// *LeaseContractAssembler; kept as an interface so tests can substitute a
// fake without constructing real repositories.
type ContractDataAssembler interface {
	AssembleData(ctx context.Context, ref services.EntityRef, tenantID sharedDomain.ID, options map[string]interface{}) (map[string]interface{}, error)
}

type LeaseReceiptAssembler struct {
	leaseRepo            rentalDomain.LeaseRepository
	renterRepo           rentalDomain.RenterProfileRepository
	propertyRepo         propertyDomain.PropertyRepository
	rentPaymentRepo      rentalDomain.RentPaymentRepository
	userNameLookup       UserNameLookup
	paymentMethodCatalog *financialServices.PaymentMethodCatalog
	invoiceReceipt       InvoiceReceiptReader
	contractAssembler    ContractDataAssembler
	logger               sharedDomain.Logger
}

// NewLeaseReceiptAssembler creates a new lease receipt data assembler
func NewLeaseReceiptAssembler(
	leaseRepo rentalDomain.LeaseRepository,
	renterRepo rentalDomain.RenterProfileRepository,
	propertyRepo propertyDomain.PropertyRepository,
	rentPaymentRepo rentalDomain.RentPaymentRepository,
	logger sharedDomain.Logger,
	catalog *financialServices.PaymentMethodCatalog,
) *LeaseReceiptAssembler {
	return &LeaseReceiptAssembler{
		leaseRepo:            leaseRepo,
		renterRepo:           renterRepo,
		propertyRepo:         propertyRepo,
		rentPaymentRepo:      rentPaymentRepo,
		paymentMethodCatalog: catalog,
		logger:               logger,
	}
}

// WithUserNameLookup sets the user name resolver for agent name on receipts.
func (a *LeaseReceiptAssembler) WithUserNameLookup(lookup UserNameLookup) {
	a.userNameLookup = lookup
}

// WithInvoiceReceiptReader wires the invoice-native receipt source used for
// invoice-mode leases (IF-11 G9). Nil-safe.
func (a *LeaseReceiptAssembler) WithInvoiceReceiptReader(r InvoiceReceiptReader) {
	a.invoiceReceipt = r
}

// WithContractAssembler wires the lease-contract (document_type "lease")
// assembler. The AssemblerRegistry is keyed one-assembler-per-entity-type and
// "lease" is already this assembler's entity type, so the contract assembler
// is composed in here rather than registered separately (which would
// overwrite this registration). Nil-safe: without it, a "lease" document_type
// request falls back to the pre-existing error (see AssembleData).
func (a *LeaseReceiptAssembler) WithContractAssembler(c ContractDataAssembler) {
	a.contractAssembler = c
}

// SupportedEntityType returns "lease" as the primary entity type
func (a *LeaseReceiptAssembler) SupportedEntityType() string {
	return "lease"
}

// SupportedDocumentTypes returns the document types this assembler supports
func (a *LeaseReceiptAssembler) SupportedDocumentTypes() []domain.DocumentType {
	return []domain.DocumentType{domain.TypeReceipt, domain.TypeInvoice, domain.TypeLease}
}

// AssembleData fetches lease, renter, property, and payment data to populate receipt templates
func (a *LeaseReceiptAssembler) AssembleData(
	ctx context.Context,
	ref services.EntityRef,
	tenantID sharedDomain.ID,
	options map[string]interface{},
) (map[string]interface{}, error) {
	a.logger.Info("Assembling lease receipt data",
		sharedDomain.Field{Key: "entity_type", Value: ref.EntityType},
		sharedDomain.Field{Key: "entity_id", Value: ref.EntityID.String()},
		sharedDomain.Field{Key: "tenant_id", Value: tenantID.String()},
	)

	var lease *rentalDomain.Lease
	var payment *rentalDomain.RentPayment
	var err error

	// Determine which lookup strategy to use based on options
	if paymentIDRaw, hasPaymentID := options["paymentID"]; hasPaymentID {
		// Strategy 1: Direct payment lookup via options["paymentID"]
		paymentIDStr, ok := paymentIDRaw.(string)
		if !ok {
			return nil, fmt.Errorf("paymentID option must be a string")
		}
		paymentID, err := sharedDomain.ParseID(paymentIDStr)
		if err != nil {
			return nil, fmt.Errorf("invalid payment ID: %w", err)
		}

		payment, err = a.rentPaymentRepo.GetByIDWithTenant(ctx, paymentID, tenantID)
		if err != nil {
			// IF-11 G9 — an invoice-mode lease has no rent_payments; the id may be
			// an invoice id (the invoice-native payment lists surface invoice ids).
			// Build the receipt from the invoice + its allocations instead.
			if a.invoiceReceipt != nil {
				if synth, ierr := a.invoiceReceipt.SyntheticPaymentByInvoiceID(ctx, paymentID, tenantID); ierr == nil && synth != nil {
					payment = synth
				}
			}
			if payment == nil {
				return nil, fmt.Errorf("failed to fetch payment: %w", err)
			}
		}

		// Load the associated lease
		lease, err = a.leaseRepo.GetByIDWithTenant(ctx, payment.LeaseID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch lease: %w", err)
		}
	} else if billingMonthRaw, hasBillingMonth := options["billingMonth"]; hasBillingMonth {
		// Strategy 2: Find payment for a specific billing month
		billingMonth, ok := billingMonthRaw.(string)
		if !ok {
			return nil, fmt.Errorf("billingMonth option must be a string")
		}

		// ref.EntityID should be the leaseID in this case
		lease, err = a.leaseRepo.GetByIDWithTenant(ctx, ref.EntityID, tenantID)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch lease: %w", err)
		}

		// Parse billing month (format: "2025-10")
		monthStart, err := time.Parse("2006-01", billingMonth)
		if err != nil {
			return nil, fmt.Errorf("invalid billingMonth format (expected YYYY-MM): %w", err)
		}

		// IF-11 G9 — an invoice-mode lease has no rent_payments; source the
		// receipt from the lease's invoice for that month (real billed/paid
		// figures) instead of the rent_payments scan (which is always empty and
		// would fall through to lease-template data below).
		if lease.BillingMode == rentalDomain.BillingModeInvoice && a.invoiceReceipt != nil {
			synth, ierr := a.invoiceReceipt.SyntheticPaymentByLeaseMonth(ctx, lease.ID, tenantID, monthStart)
			if ierr != nil {
				return nil, fmt.Errorf("failed to fetch invoice for lease month: %w", ierr)
			}
			if synth != nil {
				payment = synth
			}
		}

		// Find all payments for this lease (schedule-mode; empty for invoice-mode)
		if payment == nil {
			payments, err := a.rentPaymentRepo.FindByLease(ctx, lease.ID, tenantID)
			if err != nil {
				return nil, fmt.Errorf("failed to fetch payments for lease: %w", err)
			}

			// Filter payments by due date matching the billing month
			monthEnd := monthStart.AddDate(0, 1, 0)
			for _, p := range payments {
				if !p.DueDate.Before(monthStart) && p.DueDate.Before(monthEnd) {
					payment = p
					break
				}
			}
		}

		// If no payment found for the specific month, generate receipt from lease data
		if payment == nil {
			a.logger.Info("No payment found for billing month, generating from lease data",
				sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
				sharedDomain.Field{Key: "billing_month", Value: billingMonth},
			)
			return a.buildTemplateDataFromLease(ctx, lease, monthStart, tenantID)
		}
	} else if a.contractAssembler != nil {
		// No paymentID/billingMonth: this is a lease-contract request
		// (document_type "lease", generated at create_lease — see
		// LeaseContractAssembler). Delegate entirely; the contract assembler
		// does its own lease/property/owner/renter fetch.
		return a.contractAssembler.AssembleData(ctx, ref, tenantID, options)
	} else {
		return nil, fmt.Errorf("must provide either paymentID or billingMonth in options")
	}

	// Load property details
	property, err := a.propertyRepo.FindByID(ctx, lease.PropertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch property: %w", err)
	}

	// Load renter details (optional - lease may not have a renter in draft state)
	var renter *rentalDomain.Renter
	if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		renter, err = a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if err != nil {
			// Log warning but continue - we can still generate receipt with partial data
			a.logger.Warn("Failed to fetch renter, continuing with partial data",
				sharedDomain.Field{Key: "renter_id", Value: lease.RenterID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
		}
	}

	// Build template data map
	data := a.buildTemplateData(ctx, lease, payment, property, renter, options)

	// Add entity context for document naming (extracted by DocumentGenerationService before template rendering)
	renterCode := ""
	renterName := "N/A"
	if renter != nil {
		renterName = renter.DisplayName()
		if renter.RenterCode != nil {
			renterCode = *renter.RenterCode
		}
	} else if lease.RenterName != nil {
		renterName = *lease.RenterName
	}
	// Fallback entity code from options when no renter exists (draft lease from prospect workflow)
	if renterCode == "" {
		if code, ok := options["prospect_entity_code"].(string); ok && code != "" {
			renterCode = code
		}
	}
	billingMonthFormatted := fmt.Sprintf("%02d-%d", payment.DueDate.Month(), payment.DueDate.Year())
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "lease",
		"entity_id":     lease.ID.String(),
		"entity_code":   renterCode,
		"property_name": property.Title,
		"person_name":   renterName,
		"person_type":   "renter",
		"lease_number":  lease.LeaseNumber,
		"billing_month": billingMonthFormatted,
	}

	a.logger.Info("Lease receipt data assembled successfully",
		sharedDomain.Field{Key: "lease_id", Value: lease.ID.String()},
		sharedDomain.Field{Key: "payment_id", Value: payment.ID.String()},
	)

	return data, nil
}

// buildTemplateData constructs the template variable map matching receipt.hbs structure.
// The template expects: data.customer, data.items[], data.amountPaid, data.paymentMethod, etc.
func (a *LeaseReceiptAssembler) buildTemplateData(
	ctx context.Context,
	lease *rentalDomain.Lease,
	payment *rentalDomain.RentPayment,
	property *propertyDomain.Property,
	renter *rentalDomain.Renter,
	options map[string]interface{},
) map[string]interface{} {
	// Format dates
	receiptDate := time.Now().Format("2006-01-02")
	billingPeriod := formatBillingPeriod(payment.DueDate)

	// Renter display name
	renterName := "N/A"
	if renter != nil {
		renterName = renter.DisplayName()
	} else if lease.RenterName != nil {
		renterName = *lease.RenterName
	}

	// Property location
	propertyLocation := formatPropertyLocation(property)

	// The receipt shows the full invoice breakdown (what's owed) and what was paid.
	// amountPaid = what the renter actually paid (may be partial)
	// amountDue = the full amount owed for the period
	//
	// Pending-clearance cheques: AmountPaid stays 0 until the cheque clears.
	// Use PendingAmount as the receipt's "paid" line so the renter sees the
	// staged amount, not the full invoice (the previous fallback to "if 0,
	// use full amount due" rendered 130K paid on a 30K pending cheque).
	amountPaid := payment.AmountPaid.Amount
	if amountPaid == 0 && payment.ClearanceStatus == rentalDomain.ClearanceStatusPending && payment.PendingAmount > 0 {
		amountPaid = payment.PendingAmount
	}
	if amountPaid == 0 {
		amountPaid = payment.GetTotalAmountDue().Amount
	}
	amountDue := payment.GetTotalAmountDue().Amount
	currency := payment.AmountDue.Currency

	// Resolve language from options; the document generation service passes
	// options["language"] (matching its existing convention, see
	// document_generation_service.go for the source). Default to "fr" to
	// preserve existing behaviour for tenants that have not configured a
	// primary language.
	lang := "fr"
	if l, ok := options["language"].(string); ok && l != "" {
		lang = l
	}

	// Payment method
	//
	// Pending-clearance cheques: the applied PaymentMethod is empty until
	// the cheque clears; the method lives in PendingPaymentMethod instead.
	// Fall back to it so a pending-cheque receipt still renders "Chèque"
	// (and the isChequePayment gate fires → footnote disclaimer included).
	paymentMethod := "N/A"
	isChequePayment := false
	chequeBank := ""
	chequeNumber := ""
	rawMethod := ""
	if payment.PaymentMethod != nil && *payment.PaymentMethod != "" {
		rawMethod = *payment.PaymentMethod
	} else if payment.PendingPaymentMethod != "" {
		rawMethod = payment.PendingPaymentMethod
	}
	if rawMethod != "" {
		paymentMethod = a.formatPaymentMethod(rawMethod, lang)
		method := strings.ToLower(rawMethod)
		isChequePayment = method == "check" || method == "cheque" || method == "chèque"
	}
	// Extract cheque details from payment metadata when available.
	if isChequePayment {
		if cd := payment.GetChequeDetails(); cd != nil {
			chequeBank = cd.Bank
			chequeNumber = cd.Number
		}
	}

	// Extract recurring charges from lease for the line item breakdown.
	// The breakdown shows the FULL invoice structure (base rent + charges = amount_due),
	// not prorated by what was paid. "Montant total réglé" shows the actual paid amount.
	recurringCharges := lease.RentalConditions.Fees.CalculateMonthlyRecurringFees(currency)

	// Base rent = amount DUE - recurring charges (NOT amount paid)
	baseRent := amountDue - recurringCharges.Amount
	if baseRent < 0 {
		baseRent = lease.MonthlyRent.Amount // Fallback to lease base rent
	}

	// Template expects items[].description, items[].details, items[].amount
	// Also supports items[].period for receipt table
	items := []map[string]interface{}{
		{
			"description": fmt.Sprintf("Loyer %s", billingPeriod),
			"period":      billingPeriod,
			"details":     propertyLocation,
			"amount":      baseRent,
		},
	}

	// Add recurring charges as a combined line item
	if recurringCharges.Amount > 0 {
		// Build fee names for the label
		feeNames := make([]string, 0)
		for _, fee := range lease.RentalConditions.Fees.RecurringFees {
			feeNames = append(feeNames, fee.Name)
		}
		chargeLabel := "Charges"
		if len(feeNames) > 0 {
			chargeLabel = fmt.Sprintf("Charges (%s)", strings.Join(feeNames, ", "))
		}

		items = append(items, map[string]interface{}{
			"description": chargeLabel,
			"period":      billingPeriod,
			"amount":      recurringCharges.Amount,
		})
	}

	// Add late fee if applicable
	if payment.LateFeeApplied && payment.LateFeeAmount.Amount > 0 {
		items = append(items, map[string]interface{}{
			"description": "Frais de retard",
			"period":      "",
			"amount":      payment.LateFeeAmount.Amount,
		})
	}

	// Property description for template
	propertyDescription := formatPropertyDescription(property)

	// Remaining balance: amount due minus what was actually paid.
	// Overpayment (paid > due) results in a credit (negative remaining → 0 remaining + positive overpayment).
	var remainingBalance, overpaymentAmount int64
	if amountPaid >= amountDue {
		remainingBalance = 0
		overpaymentAmount = amountPaid - amountDue
	} else {
		remainingBalance = amountDue - amountPaid
		overpaymentAmount = 0
	}

	// Format amounts for display using French locale (space as thousand separator for XOF)
	amountPaidDisplay := formatAmountWithCurrency(amountPaid, currency)
	amountDueDisplay := formatAmountWithCurrency(amountDue, currency)
	monthlyRentDisplay := formatAmountWithCurrency(baseRent, currency)
	remainingBalanceDisplay := formatAmountWithCurrency(remainingBalance, currency)
	chargesDisplay := ""
	if recurringCharges.Amount > 0 {
		chargesDisplay = formatAmountWithCurrency(recurringCharges.Amount, currency)
	}

	return map[string]interface{}{
		// Receipt metadata (receiptNumber assigned by document service)
		"receiptDate":     receiptDate,
		"paymentMethod":   paymentMethod,
		"isChequePayment": isChequePayment,
		"chequeBank":      chequeBank,
		"chequeNumber":    chequeNumber,
		"currency":        currency,

		// Template uses {{data.customer.name}} for backward compat
		"customer": map[string]interface{}{
			"name": renterName,
		},

		// Template uses {{data.amountPaid}} — what was actually paid
		"amountPaid":        amountPaid,
		"amountPaidDisplay": amountPaidDisplay,

		// Template uses {{#each data.items}} ... {{/each}}
		"items": items,

		// DB template variable names (Quittance de Paiement, etc.)
		// Note: "tenantName" here refers to the renter/locataire, not the organization tenant.
		// The naming comes from the Handlebars templates stored in the database.
		"tenantName":               renterName,
		"billingPeriod":            billingPeriod,
		"billingAmount":            amountDue,
		"totalAmountWords":         numberToWordsFR(amountPaid),
		"agentName":                a.resolveAgentNameFromPayment(ctx, payment),
		"printedDate":              time.Now().Format("02/01/2006 15:04:05"),
		"propertyLocation":         propertyLocation,
		"propertyDescription":      propertyDescription,
		"monthlyRent":              lease.MonthlyRent.Amount,
		"monthlyRentDisplay":       monthlyRentDisplay,
		"charges":                  recurringCharges.Amount,
		"chargesDisplay":           chargesDisplay,
		"totalAmount":              amountDue,
		"totalAmountDisplay":       amountDueDisplay,
		"remainingBalance":         remainingBalance,
		"remainingBalanceDisplay":  remainingBalanceDisplay,
		"hasRemainingBalance":      remainingBalance > 0,
		"amountDue":                amountDue,
		"amountDueDisplay":         amountDueDisplay,
		"overpaymentAmount":        overpaymentAmount,
		"overpaymentAmountDisplay": formatAmountWithCurrency(overpaymentAmount, currency),
		"hasOverpayment":           overpaymentAmount > 0,
	}
}

// buildTemplateDataFromLease generates receipt data from lease info when no payment record exists.
func (a *LeaseReceiptAssembler) buildTemplateDataFromLease(
	ctx context.Context,
	lease *rentalDomain.Lease,
	billingDate time.Time,
	tenantID sharedDomain.ID,
) (map[string]interface{}, error) {
	// Load property details
	property, err := a.propertyRepo.FindByID(ctx, lease.PropertyID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch property: %w", err)
	}

	// Load renter details
	var renter *rentalDomain.Renter
	renterName := "N/A"
	if lease.RenterID != nil && !lease.RenterID.IsEmpty() {
		renter, err = a.renterRepo.GetByIDWithTenant(ctx, *lease.RenterID, tenantID)
		if err != nil {
			a.logger.Warn("Failed to fetch renter, continuing with partial data",
				sharedDomain.Field{Key: "renter_id", Value: lease.RenterID.String()},
				sharedDomain.Field{Key: "error", Value: err.Error()},
			)
			renter = nil
		} else if renter != nil {
			renterName = renter.DisplayName()
		}
	} else if lease.RenterName != nil {
		renterName = *lease.RenterName
	}

	receiptDate := time.Now().Format("2006-01-02")
	billingPeriod := formatBillingPeriod(billingDate)
	propertyLocation := formatPropertyLocation(property)

	// Calculate recurring charges from lease
	currency := lease.MonthlyRent.Currency
	recurringCharges := lease.RentalConditions.Fees.CalculateMonthlyRecurringFees(currency)
	totalAmount := lease.MonthlyRent.Amount + recurringCharges.Amount

	items := []map[string]interface{}{
		{
			"description": fmt.Sprintf("Loyer %s", billingPeriod),
			"period":      billingPeriod,
			"details":     propertyLocation,
			"amount":      lease.MonthlyRent.Amount,
		},
	}

	// Add recurring charges as a combined line item
	if recurringCharges.Amount > 0 {
		feeNames := make([]string, 0)
		for _, fee := range lease.RentalConditions.Fees.RecurringFees {
			feeNames = append(feeNames, fee.Name)
		}
		chargeLabel := "Charges"
		if len(feeNames) > 0 {
			chargeLabel = fmt.Sprintf("Charges (%s)", strings.Join(feeNames, ", "))
		}
		items = append(items, map[string]interface{}{
			"description": chargeLabel,
			"period":      billingPeriod,
			"amount":      recurringCharges.Amount,
		})
	}

	propertyDescription := formatPropertyDescription(property)
	amountDisplay := formatAmountWithCurrency(totalAmount, currency)
	monthlyRentDisplay := formatAmountWithCurrency(lease.MonthlyRent.Amount, currency)
	chargesDisplay := ""
	if recurringCharges.Amount > 0 {
		chargesDisplay = formatAmountWithCurrency(recurringCharges.Amount, currency)
	}

	// Capture renter code for entity context
	renterCode := ""
	if renter != nil && renter.RenterCode != nil {
		renterCode = *renter.RenterCode
	}
	billingMonthFormatted := fmt.Sprintf("%02d-%d", billingDate.Month(), billingDate.Year())

	data := map[string]interface{}{
		"receiptDate":   receiptDate,
		"paymentMethod": "N/A",
		"currency":      currency,
		"customer": map[string]interface{}{
			"name": renterName,
		},
		"amountPaid":        totalAmount,
		"amountPaidDisplay": amountDisplay,
		"items":             items,
		// "tenantName" here refers to the renter/locataire, not the organization tenant.
		"tenantName":          renterName,
		"billingPeriod":       billingPeriod,
		"billingAmount":       totalAmount,
		"totalAmountWords":    numberToWordsFR(totalAmount),
		"agentName":           "",
		"printedDate":         time.Now().Format("02/01/2006"),
		"propertyLocation":    propertyLocation,
		"propertyDescription": propertyDescription,
		"monthlyRent":         lease.MonthlyRent.Amount,
		"monthlyRentDisplay":  monthlyRentDisplay,
		"charges":             recurringCharges.Amount,
		"chargesDisplay":      chargesDisplay,
		"totalAmount":         totalAmount,
		"totalAmountDisplay":  amountDisplay,
		"remainingBalance":    int64(0),
	}

	// Add entity context for document naming (extracted by DocumentGenerationService before template rendering)
	data["__entity_context"] = map[string]interface{}{
		"entity_type":   "lease",
		"entity_id":     lease.ID.String(),
		"entity_code":   renterCode,
		"property_name": property.Title,
		"person_name":   renterName,
		"person_type":   "renter",
		"lease_number":  lease.LeaseNumber,
		"billing_month": billingMonthFormatted,
	}

	return data, nil
}

// formatBillingPeriod formats the payment due date as a French billing period (e.g., "Octobre 2025")
func formatBillingPeriod(dueDate time.Time) string {
	// French month names
	months := []string{
		"Janvier", "Février", "Mars", "Avril", "Mai", "Juin",
		"Juillet", "Août", "Septembre", "Octobre", "Novembre", "Décembre",
	}
	month := months[dueDate.Month()-1]
	year := dueDate.Year()
	return fmt.Sprintf("%s %d", month, year)
}

// formatPropertyLocation builds a property address string
func formatPropertyLocation(property *propertyDomain.Property) string {
	// Use the flexible address system
	if property.Address.Street != "" {
		return fmt.Sprintf("%s, %s", property.Address.Street, property.City)
	}

	// Fallback to other location identifiers
	if property.Neighborhood != "" {
		return fmt.Sprintf("%s, %s", property.Neighborhood, property.City)
	}

	if property.AddressDescription != "" {
		return property.AddressDescription
	}

	return property.City
}

// formatPropertyDescription builds a property type and characteristics string
func formatPropertyDescription(property *propertyDomain.Property) string {
	propType := string(property.PropertyType)

	// Include bedroom/bathroom count if available
	bedrooms := property.Characteristics.Bedrooms
	bathrooms := property.Characteristics.Bathrooms

	if bedrooms > 0 {
		return fmt.Sprintf("%s - %d chambres, %d salles de bain", propType, bedrooms, bathrooms)
	}

	return propType
}

// formatPaymentMethod resolves a payment method code to its localised display label.
//
// Resolution order:
//  1. Look up the code in the PaymentMethodCatalog and return the label for the
//     requested language ("en" → LabelEN, anything else → LabelFR).
//  2. If the catalog does not know the code (legacy data recorded before the
//     catalog existed), return the raw code as a last-ditch fallback so the
//     receipt still renders without panicking.
//
// Note: legacy method codes stored in the database before Phase 1 was shipped
// (e.g. "mobile_money", "momo", "transfer", "credit_card", "debit_card") are
// not in the catalog and will fall through to the raw-code path. Phase 2 will
// backfill those rows into canonical codes; until then the raw code is shown,
// which is acceptable and consistent with the "graceful degradation" principle.
func (a *LeaseReceiptAssembler) formatPaymentMethod(code, lang string) string {
	if code == "" {
		return "N/A"
	}
	if a.paymentMethodCatalog != nil {
		if descriptor, ok := a.paymentMethodCatalog.Lookup(code); ok {
			if lang == "en" {
				return descriptor.LabelEN
			}
			return descriptor.LabelFR
		}
	}
	// Last-ditch fallback for legacy data not yet migrated to catalog codes.
	return code
}

// numberToWordsFR converts an integer amount to French words.
// resolveAgentNameFromPayment looks up the name of the user who recorded the payment.
func (a *LeaseReceiptAssembler) resolveAgentNameFromPayment(ctx context.Context, payment *rentalDomain.RentPayment) string {
	if payment == nil || payment.CreatedBy.IsEmpty() {
		return ""
	}
	if a.userNameLookup == nil {
		return ""
	}
	name, err := a.userNameLookup.GetUserDisplayName(ctx, payment.CreatedBy)
	if err != nil {
		return ""
	}
	return name
}

// For example: 500000 → "cinq cent mille", 1250000 → "un million deux cent cinquante mille".
// Used in receipts for the "Montant total réglé" field.
func numberToWordsFR(amount int64) string {
	if amount == 0 {
		return "zéro"
	}
	if amount < 0 {
		return "moins " + numberToWordsFR(-amount)
	}

	units := []string{"", "un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit", "neuf",
		"dix", "onze", "douze", "treize", "quatorze", "quinze", "seize", "dix-sept", "dix-huit", "dix-neuf"}
	tens := []string{"", "", "vingt", "trente", "quarante", "cinquante", "soixante", "soixante", "quatre-vingt", "quatre-vingt"}

	var convertBelow1000 func(n int64) string
	convertBelow1000 = func(n int64) string {
		if n == 0 {
			return ""
		}
		if n < 20 {
			return units[n]
		}
		if n < 100 {
			t := n / 10
			u := n % 10
			switch {
			case t == 7: // 70-79: soixante-dix...
				return tens[t] + "-" + units[10+u]
			case t == 9: // 90-99: quatre-vingt-dix...
				return tens[t] + "-" + units[10+u]
			case t == 8 && u == 0:
				return "quatre-vingts"
			default:
				if u == 0 {
					return tens[t]
				}
				if u == 1 && (t == 2 || t == 3 || t == 4 || t == 5 || t == 6) {
					return tens[t] + " et un"
				}
				return tens[t] + "-" + units[u]
			}
		}
		// 100-999
		h := n / 100
		rest := n % 100
		var prefix string
		if h == 1 {
			prefix = "cent"
		} else if rest == 0 {
			prefix = units[h] + " cents"
		} else {
			prefix = units[h] + " cent"
		}
		if rest == 0 {
			return prefix
		}
		return prefix + " " + convertBelow1000(rest)
	}

	// Break into groups: billions, millions, thousands, units
	type group struct {
		divisor int64
		name    string
		plural  string
	}
	groups := []group{
		{1_000_000_000, "milliard", "milliards"},
		{1_000_000, "million", "millions"},
		{1_000, "mille", "mille"},
	}

	result := ""
	remaining := amount
	for _, g := range groups {
		if remaining >= g.divisor {
			count := remaining / g.divisor
			remaining = remaining % g.divisor
			if g.divisor == 1000 && count == 1 {
				result += "mille "
			} else {
				word := convertBelow1000(count)
				if count > 1 && (g.divisor == 1_000_000 || g.divisor == 1_000_000_000) {
					result += word + " " + g.plural + " "
				} else {
					result += word + " " + g.name + " "
				}
			}
		}
	}
	if remaining > 0 {
		result += convertBelow1000(remaining)
	}

	// Trim trailing space
	for len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}
	return result
}
