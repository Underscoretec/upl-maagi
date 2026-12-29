package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RecordTaxPayment records a new tax payment
func (s *ConsolidatedTaxService) RecordTaxPayment(ctx context.Context, req CreateTaxPaymentRequest, userID, tenantID sharedDomain.ID) (*TaxPaymentResponse, error) {
	// Validate that TaxAccountID is not empty
	if req.TaxAccountID.IsEmpty() {
		return nil, fmt.Errorf("tax_account_id is required: payments must be linked to a valid Tax Account")
	}

	// Try to find the account - it could be either a TaxAccount (consolidated) or PropertyTaxAccount (from imports)
	var propertyID sharedDomain.ID

	// Use provided PropertyID if available (from import with property linking)
	if req.PropertyID != nil && !req.PropertyID.IsEmpty() {
		propertyID = *req.PropertyID
	} else {
		// First, try TaxAccount (consolidated schema)
		taxAccount, taxAccountErr := s.store.Tax.GetTaxAccountByID(ctx, req.TaxAccountID, tenantID)
		if taxAccountErr == nil && taxAccount != nil {
			propertyID = taxAccount.PropertyID
		} else {
			// Fallback: try PropertyTaxAccount (from imports)
			// PropertyTaxAccount is owner-level, so we don't have a specific property_id
			// In this case, we use a placeholder or leave it empty
			propTaxAccount, propTaxErr := s.store.Tax.GetPropertyTaxAccountByID(ctx, req.TaxAccountID, tenantID)
			if propTaxErr != nil {
				return nil, fmt.Errorf("account not found (id: %s): the referenced tax_account_id does not exist. Ensure the Tax Declaration is properly linked to a Tax Account", req.TaxAccountID.String())
			}
			// PropertyTaxAccount found - use the owner_id as a reference
			// Note: PropertyTaxAccount is owner-level (not property-level), so property_id will be empty
			// The payment is associated with the owner through the PropertyTaxAccount
			propertyID = propTaxAccount.OwnerID // Using OwnerID as a fallback reference
		}
	}

	// Generate payment number (required, unique per tenant)
	paymentID := sharedDomain.NewID()
	paymentNumber := fmt.Sprintf("TAXPAY-%s-%d%02d-%s", tenantID.String()[:8], req.TaxYear, req.PaymentMonth, paymentID.String()[:8])

	// Generate payment reference if not provided
	paymentRef := req.Reference
	if paymentRef == "" {
		paymentRef = fmt.Sprintf("PAY-%s-%d%02d-%s", tenantID.String()[:8], req.TaxYear, req.PaymentMonth, paymentID.String()[:8])
	}

	// Generate receipt number
	receiptNumber := fmt.Sprintf("RCP-%s-%s", time.Now().Format("20060102"), paymentID.String()[:8])

	// Calculate quarter for the payment month
	quarter := getQuarterForMonth(req.PaymentMonth)

	payment := &domain.TaxPayment{
		TaxAccountID:     req.TaxAccountID,
		PropertyID:       propertyID,
		TenantID:         tenantID,
		PaymentNumber:    paymentNumber,
		PaymentReference: paymentRef,
		ReceiptNumber:    receiptNumber,
		TaxYear:          req.TaxYear,
		Quarter:          &quarter,
		Amount:           req.Amount,
		PaymentDate:      req.PaymentDate,
		PaymentMethod:    req.PaymentMethod,
		PaymentType:      "regular",
		PaidBy:           "owner", // Default to owner for imported payments
		PaymentStatus:    domain.PaymentStatusCompleted,
		PenaltyAmount:    sharedDomain.Money{Amount: 0, Currency: req.Amount.Currency},
		InterestAmount:   sharedDomain.Money{Amount: 0, Currency: req.Amount.Currency},
		ProcessedBy:      &userID,
		Notes:            req.Notes,
		Metadata: sharedDomain.JSONMap{
			"payment_month": req.PaymentMonth,
			"imported_at":   time.Now().Format(time.RFC3339),
		},
	}
	payment.ID = paymentID
	payment.CreatedAt = time.Now()
	payment.UpdatedAt = time.Now()

	// Save payment
	if err := s.store.Payment.Save(ctx, payment); err != nil {
		return nil, fmt.Errorf("failed to save tax payment: %w", err)
	}

	// Link the payment to the instalment of its quarter and recompute what that instalment is paid (never an
	// increment, so recording the same payment twice cannot pay it twice).
	installments, _ := s.GetInstallmentsByTaxAccountAndYear(ctx, req.TaxAccountID, req.TaxYear, tenantID)
	for _, inst := range installments {
		if inst.InstallmentNumber == quarter {
			_ = s.applyRecordedPayment(ctx, tenantID, payment.ID, inst.ID)
			break
		}
	}

	return s.mapTaxPaymentToResponse(payment, req.PaymentMonth), nil
}

// GetPaymentsByTaxAccountAndYear retrieves payments for a tax account and year
func (s *ConsolidatedTaxService) GetPaymentsByTaxAccountAndYear(ctx context.Context, taxAccountID sharedDomain.ID, taxYear int, tenantID sharedDomain.ID) ([]*TaxPaymentResponse, error) {
	allPayments, err := s.store.Payment.FindByTaxAccountID(ctx, taxAccountID)
	if err != nil {
		return nil, fmt.Errorf("failed to find payments: %w", err)
	}

	var yearPayments []*TaxPaymentResponse
	for _, payment := range allPayments {
		if payment.TaxYear == taxYear {
			paymentMonth := 0
			if payment.Metadata != nil {
				if month, ok := payment.Metadata["payment_month"].(float64); ok {
					paymentMonth = int(month)
				}
			}
			yearPayments = append(yearPayments, s.mapTaxPaymentToResponse(payment, paymentMonth))
		}
	}

	return yearPayments, nil
}

// ListTaxPayments retrieves paginated tax payments for a tenant with optional filters
func (s *ConsolidatedTaxService) ListTaxPayments(ctx context.Context, filters ListTaxPaymentsFilters, tenantID sharedDomain.ID) (*ListTaxPaymentsResponse, error) {
	var payments []*domain.TaxPayment
	var err error

	// Default to current year if not specified
	currentYear := time.Now().Year()
	taxYear := currentYear
	if filters.TaxYear != nil {
		taxYear = *filters.TaxYear
	}

	// Use date range filter if provided, otherwise use tax year
	if filters.StartDate != nil && filters.EndDate != nil {
		payments, err = s.store.Payment.FindByDateRange(ctx, tenantID, *filters.StartDate, *filters.EndDate)
	} else {
		payments, err = s.store.Payment.FindByTaxYear(ctx, tenantID, taxYear)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to find payments: %w", err)
	}

	// Filter by payment method if specified
	if filters.PaymentMethod != nil && *filters.PaymentMethod != "" {
		var filtered []*domain.TaxPayment
		for _, p := range payments {
			if string(p.PaymentMethod) == *filters.PaymentMethod {
				filtered = append(filtered, p)
			}
		}
		payments = filtered
	}

	// Calculate summary stats
	var totalPaid, thisMonth int64
	currentMonth := time.Now().Month()
	for _, p := range payments {
		totalPaid += p.Amount.Amount
		if p.PaymentDate.Month() == currentMonth && p.PaymentDate.Year() == time.Now().Year() {
			thisMonth += p.Amount.Amount
		}
	}

	average := int64(0)
	if len(payments) > 0 {
		average = totalPaid / int64(len(payments))
	}

	total := int64(len(payments))

	// Apply pagination
	if filters.Limit <= 0 {
		filters.Limit = 50
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	start := filters.Offset
	end := filters.Offset + filters.Limit
	if start > len(payments) {
		start = len(payments)
	}
	if end > len(payments) {
		end = len(payments)
	}
	paginatedPayments := payments[start:end]

	// Convert to response objects (initialize to empty slice to avoid null in JSON)
	responsePayments := make([]*TaxPaymentResponse, 0)
	for _, payment := range paginatedPayments {
		paymentMonth := 0
		if payment.Metadata != nil {
			if month, ok := payment.Metadata["payment_month"].(float64); ok {
				paymentMonth = int(month)
			}
		}
		responsePayments = append(responsePayments, s.mapTaxPaymentToResponse(payment, paymentMonth))
	}

	return &ListTaxPaymentsResponse{
		Payments:  responsePayments,
		Total:     total,
		TotalPaid: totalPaid,
		ThisMonth: thisMonth,
		Average:   average,
	}, nil
}

// GetTaxDashboardSummary retrieves agency-wide tax dashboard for a given year
func (s *ConsolidatedTaxService) GetTaxDashboardSummary(ctx context.Context, year int, tenantID sharedDomain.ID) (*TaxDashboardSummary, error) {
	// Get all tax declarations for the year within the tenant
	allDeclarations, err := s.store.Declaration.FindByTenantIDAndYear(ctx, tenantID, year)
	if err != nil {
		return nil, fmt.Errorf("failed to get declarations: %w", err)
	}

	// Calculate summary totals
	var totalAssessed, totalCollected, penaltiesApplied int64
	propertiesTracked := len(allDeclarations)

	// Initialize quarterly status
	quarterlyStatus := make([]QuarterlyStatusSummary, 4)
	dueDates := []string{
		fmt.Sprintf("%d-03-15", year),
		fmt.Sprintf("%d-06-15", year),
		fmt.Sprintf("%d-09-15", year),
		fmt.Sprintf("%d-12-15", year),
	}

	for i := 0; i < 4; i++ {
		quarterlyStatus[i] = QuarterlyStatusSummary{
			Quarter: i + 1,
			DueDate: dueDates[i],
		}
	}

	// Process each declaration
	for _, decl := range allDeclarations {
		totalAssessed += decl.AssessedAmount.Amount

		// Get installments for this declaration's tax account
		installments, _ := s.store.Installment.FindByTaxAccountID(ctx, decl.TaxAccountID)
		for _, inst := range installments {
			if inst.TaxYear == year {
				totalCollected += inst.PaidAmount.Amount
				penaltiesApplied += inst.PenaltyAmount.Amount

				// Update quarterly status
				q := inst.InstallmentNumber - 1
				if q >= 0 && q < 4 {
					switch inst.Status {
					case domain.InstallmentStatusPaid:
						quarterlyStatus[q].Paid++
					case domain.InstallmentStatusPartial:
						quarterlyStatus[q].Partial++
					case domain.InstallmentStatusOverdue:
						quarterlyStatus[q].Overdue++
					default:
						quarterlyStatus[q].Pending++
					}
				}
			}
		}
	}

	// Calculate collection rates for each quarter
	for i := range quarterlyStatus {
		total := quarterlyStatus[i].Paid + quarterlyStatus[i].Partial + quarterlyStatus[i].Overdue + quarterlyStatus[i].Pending
		if total > 0 {
			quarterlyStatus[i].CollectionRate = float64(quarterlyStatus[i].Paid) / float64(total) * 100
		}
	}

	return &TaxDashboardSummary{
		TotalAssessed:     totalAssessed,
		TotalCollected:    totalCollected,
		Outstanding:       totalAssessed - totalCollected,
		PenaltiesApplied:  penaltiesApplied,
		PropertiesTracked: propertiesTracked,
		QuarterlyStatus:   quarterlyStatus,
		Year:              year,
	}, nil
}
