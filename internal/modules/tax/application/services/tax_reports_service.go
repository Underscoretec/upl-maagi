package services

import (
	"context"
	"time"

	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// TaxReportsService provides tax reporting and analytics functionality. All DB
// access is delegated to the reader (infrastructure), keeping this service free
// of a persistence driver; the service owns the reporting aggregation + DTO
// shaping.
type TaxReportsService struct {
	reader *repositories.TaxReportsReader
	// tenantCountry gives the agency's country, whose currency the reports use.
	tenantCountry TenantCountryResolver
}

// SetTenantCountry supplies the lookup of the agency's country (its currency is the reports' currency).
func (s *TaxReportsService) SetTenantCountry(r TenantCountryResolver) { s.tenantCountry = r }

// NewTaxReportsService creates a new TaxReportsService.
func NewTaxReportsService(reader *repositories.TaxReportsReader) *TaxReportsService {
	return &TaxReportsService{reader: reader}
}

// ============================================================================
// Report DTOs
// ============================================================================

// CollectionSummaryReport contains collection statistics for a tax year
type CollectionSummaryReport struct {
	Year             int                   `json:"year"`
	TotalAssessed    sharedDomain.Money    `json:"total_assessed"`
	TotalCollected   sharedDomain.Money    `json:"total_collected"`
	TotalOutstanding sharedDomain.Money    `json:"total_outstanding"`
	CollectionRate   float64               `json:"collection_rate"` // percentage 0-100
	PropertyCount    int                   `json:"property_count"`
	OwnerCount       int                   `json:"owner_count"`
	QuarterlySummary []QuarterlyCollection `json:"quarterly_summary"`
	GeneratedAt      time.Time             `json:"generated_at"`
}

// QuarterlyCollection contains per-quarter collection data
type QuarterlyCollection struct {
	Quarter      int                `json:"quarter"`
	QuarterName  string             `json:"quarter_name"` // Q1, Q2, Q3, Q4
	DueDate      time.Time          `json:"due_date"`
	Assessed     sharedDomain.Money `json:"assessed"`
	Collected    sharedDomain.Money `json:"collected"`
	Outstanding  sharedDomain.Money `json:"outstanding"`
	Rate         float64            `json:"rate"` // percentage 0-100
	PaidCount    int                `json:"paid_count"`
	PartialCount int                `json:"partial_count"`
	OverdueCount int                `json:"overdue_count"`
	PendingCount int                `json:"pending_count"`
}

// DelinquencyReport contains overdue account details
type DelinquencyReport struct {
	GeneratedAt  time.Time           `json:"generated_at"`
	Year         int                 `json:"year"`
	TotalOverdue sharedDomain.Money  `json:"total_overdue"`
	AccountCount int                 `json:"account_count"`
	Accounts     []DelinquentAccount `json:"accounts"`
}

// DelinquentAccount contains details of a single overdue account
type DelinquentAccount struct {
	OwnerCode          string             `json:"owner_code"`
	OwnerName          string             `json:"owner_name"`
	OwnerSalutation    string             `json:"owner_salutation,omitempty"`
	PropertyCode       string             `json:"property_code,omitempty"`
	PropertyName       string             `json:"property_name,omitempty"`
	TaxCenter          string             `json:"tax_center,omitempty"`
	AmountDue          sharedDomain.Money `json:"amount_due"`
	AmountPaid         sharedDomain.Money `json:"amount_paid"`
	Balance            sharedDomain.Money `json:"balance"`
	DaysPastDue        int                `json:"days_past_due"`
	OldestOverdueDate  *time.Time         `json:"oldest_overdue_date,omitempty"`
	LastPaymentDate    *time.Time         `json:"last_payment_date,omitempty"`
	HasLegalProceeding bool               `json:"has_legal_proceeding"`
	TaxAccountID       sharedDomain.ID    `json:"tax_account_id"`
	DeclarationID      sharedDomain.ID    `json:"declaration_id"`
}

// PaymentTrendsReport contains payment trend data
type PaymentTrendsReport struct {
	Year            int                `json:"year"`
	TotalPayments   sharedDomain.Money `json:"total_payments"`
	PaymentCount    int                `json:"payment_count"`
	MonthlyTotals   []MonthlyPayment   `json:"monthly_totals"`
	QuarterlyTotals []QuarterlyPayment `json:"quarterly_totals"`
	GeneratedAt     time.Time          `json:"generated_at"`
}

// MonthlyPayment contains monthly payment totals
type MonthlyPayment struct {
	Month     int                `json:"month"`
	MonthName string             `json:"month_name"`
	Amount    sharedDomain.Money `json:"amount"`
	Count     int                `json:"count"`
}

// QuarterlyPayment contains quarterly payment totals
type QuarterlyPayment struct {
	Quarter     int                `json:"quarter"`
	QuarterName string             `json:"quarter_name"`
	Amount      sharedDomain.Money `json:"amount"`
	Count       int                `json:"count"`
}

// OwnerStatusReport contains aggregated owner-level payment status
type OwnerStatusReport struct {
	Year        int                  `json:"year"`
	TotalOwners int                  `json:"total_owners"`
	Owners      []OwnerPaymentStatus `json:"owners"`
	GeneratedAt time.Time            `json:"generated_at"`
}

// OwnerPaymentStatus contains payment status for a single owner
type OwnerPaymentStatus struct {
	OwnerID       sharedDomain.ID       `json:"owner_id"`
	OwnerCode     string                `json:"owner_code"`
	OwnerName     string                `json:"owner_name"`
	OwnerSalutation string              `json:"owner_salutation,omitempty"`
	PropertyCount int                   `json:"property_count"`
	TotalAssessed sharedDomain.Money    `json:"total_assessed"`
	TotalPaid     sharedDomain.Money    `json:"total_paid"`
	Balance       sharedDomain.Money    `json:"balance"`
	Status        string                `json:"status"` // paid, partial, overdue, pending
	LastPaymentAt *time.Time            `json:"last_payment_at,omitempty"`
	Properties    []OwnerPropertyDetail `json:"properties,omitempty"`
}

// OwnerPropertyDetail contains tax details for a single property owned by an owner
type OwnerPropertyDetail struct {
	PropertyID    *sharedDomain.ID   `json:"property_id,omitempty"`
	PropertyCode  string             `json:"property_code"`
	PropertyName  string             `json:"property_name,omitempty"`
	TaxCenter     string             `json:"tax_center,omitempty"`
	Assessed      sharedDomain.Money `json:"assessed"`
	Paid          sharedDomain.Money `json:"paid"`
	Balance       sharedDomain.Money `json:"balance"`
	Status        string             `json:"status"`
	DeclarationID sharedDomain.ID    `json:"declaration_id"`
}

// ============================================================================
// Report Methods
// ============================================================================

// GetCollectionSummary returns collection statistics for a given year
func (s *TaxReportsService) GetCollectionSummary(
	ctx context.Context,
	year int,
	tenantID sharedDomain.ID,
) (*CollectionSummaryReport, error) {
	currency := tenantCurrency(ctx, s.tenantCountry, tenantID)

	// Get all declarations for the year
	declarations, err := s.reader.DeclarationsByTenantYear(ctx, tenantID, year)
	if err != nil {
		return nil, err
	}

	// Calculate totals
	var totalAssessed, totalCollected int64
	ownerSet := make(map[string]struct{})
	propertySet := make(map[string]struct{})

	// Initialize quarterly data
	quarterlyData := make([]struct {
		assessed     int64
		collected    int64
		paidCount    int
		partialCount int
		overdueCount int
		pendingCount int
	}, 4)

	// Get quarter due dates for the year
	quarterDueDates := getQuarterDueDates(year)

	for _, decl := range declarations {
		totalAssessed += decl.AssessedAmount.Amount

		// Track unique owners and properties
		// tax_declarations.tax_account_id references property_tax_accounts.id
		if decl.TaxAccountID.String() != "" {
			ownerCode, _ := s.reader.OwnerCodeByTaxAccountID(ctx, decl.TaxAccountID)
			if ownerCode != nil {
				ownerSet[*ownerCode] = struct{}{}
			}
		}
		// property_id comes directly from the declaration
		if decl.PropertyID != nil && decl.PropertyID.String() != "" {
			propertySet[decl.PropertyID.String()] = struct{}{}
		}

		// Get installments for this declaration's tax account
		installments, _ := s.reader.InstallmentsByAccountYear(ctx, decl.TaxAccountID, year)

		for _, inst := range installments {
			q := inst.InstallmentNumber - 1 // 0-indexed (Q1=1 -> index 0)
			if q >= 0 && q < 4 {
				quarterlyData[q].assessed += inst.Amount.Amount
				quarterlyData[q].collected += inst.PaidAmount.Amount
				totalCollected += inst.PaidAmount.Amount

				// Determine status
				now := time.Now()
				if inst.PaidAmount.Amount >= inst.Amount.Amount {
					quarterlyData[q].paidCount++
				} else if inst.PaidAmount.Amount > 0 {
					quarterlyData[q].partialCount++
				} else if inst.DueDate.Before(now) {
					quarterlyData[q].overdueCount++
				} else {
					quarterlyData[q].pendingCount++
				}
			}
		}
	}

	// Build quarterly summary
	quarterlySummary := make([]QuarterlyCollection, 4)
	quarterNames := []string{"Q1", "Q2", "Q3", "Q4"}

	for i := 0; i < 4; i++ {
		outstanding := quarterlyData[i].assessed - quarterlyData[i].collected
		var rate float64
		if quarterlyData[i].assessed > 0 {
			rate = float64(quarterlyData[i].collected) / float64(quarterlyData[i].assessed) * 100
		}

		quarterlySummary[i] = QuarterlyCollection{
			Quarter:      i + 1,
			QuarterName:  quarterNames[i],
			DueDate:      quarterDueDates[i],
			Assessed:     sharedDomain.Money{Amount: quarterlyData[i].assessed, Currency: currency},
			Collected:    sharedDomain.Money{Amount: quarterlyData[i].collected, Currency: currency},
			Outstanding:  sharedDomain.Money{Amount: outstanding, Currency: currency},
			Rate:         rate,
			PaidCount:    quarterlyData[i].paidCount,
			PartialCount: quarterlyData[i].partialCount,
			OverdueCount: quarterlyData[i].overdueCount,
			PendingCount: quarterlyData[i].pendingCount,
		}
	}

	// Calculate overall collection rate
	var collectionRate float64
	if totalAssessed > 0 {
		collectionRate = float64(totalCollected) / float64(totalAssessed) * 100
	}

	return &CollectionSummaryReport{
		Year:             year,
		TotalAssessed:    sharedDomain.Money{Amount: totalAssessed, Currency: currency},
		TotalCollected:   sharedDomain.Money{Amount: totalCollected, Currency: currency},
		TotalOutstanding: sharedDomain.Money{Amount: totalAssessed - totalCollected, Currency: currency},
		CollectionRate:   collectionRate,
		PropertyCount:    len(propertySet),
		OwnerCount:       len(ownerSet),
		QuarterlySummary: quarterlySummary,
		GeneratedAt:      time.Now(),
	}, nil
}

// GetDelinquencyReport returns list of overdue accounts with amounts
func (s *TaxReportsService) GetDelinquencyReport(
	ctx context.Context,
	year int,
	tenantID sharedDomain.ID,
) (*DelinquencyReport, error) {
	currency := tenantCurrency(ctx, s.tenantCountry, tenantID)
	now := time.Now()

	// Find all overdue installments (with owner/property context).
	overdueInstallments, err := s.reader.FindOverdueInstallments(ctx, tenantID, year, now)
	if err != nil {
		return nil, err
	}

	// Aggregate by declaration (one entry per tax record, not per quarter)
	accountMap := make(map[string]*DelinquentAccount)
	var totalOverdue int64

	for _, inst := range overdueInstallments {
		key := inst.DeclarationID.String()
		balance := inst.Amount.Amount - inst.PaidAmount.Amount
		totalOverdue += balance

		if existing, ok := accountMap[key]; ok {
			// Aggregate amounts
			existing.AmountDue.Amount += inst.Amount.Amount
			existing.AmountPaid.Amount += inst.PaidAmount.Amount
			existing.Balance.Amount += balance

			// Update oldest overdue date
			if existing.OldestOverdueDate == nil || inst.DueDate.Before(*existing.OldestOverdueDate) {
				existing.OldestOverdueDate = &inst.DueDate
			}
		} else {
			// Get owner name
			ownerName := ""
			ownerSalutation := ""
			if inst.OwnerCode != nil {
				ownerName = s.reader.LookupOwnerNameByCode(ctx, tenantID, *inst.OwnerCode)
				ownerSalutation = s.reader.LookupOwnerSalutationByCode(ctx, tenantID, *inst.OwnerCode)
			}

			// Check for legal proceedings
			legalCount, _ := s.reader.CountActiveLegalProceedings(ctx, inst.TaxAccountID)
			hasLegal := legalCount > 0

			// Calculate days past due
			daysPastDue := int(now.Sub(inst.DueDate).Hours() / 24)

			propertyCode := ""
			propertyName := ""
			taxCenter := ""
			if inst.PropertyCode != nil {
				propertyCode = *inst.PropertyCode
			}
			if inst.PropertyName != nil {
				propertyName = *inst.PropertyName
			}
			if inst.TaxCenter != nil {
				taxCenter = *inst.TaxCenter
			}

			ownerCode := ""
			if inst.OwnerCode != nil {
				ownerCode = *inst.OwnerCode
			}

			dueDate := inst.DueDate
			accountMap[key] = &DelinquentAccount{
				OwnerCode:          ownerCode,
				OwnerName:          ownerName,
				OwnerSalutation:    ownerSalutation,
				PropertyCode:       propertyCode,
				PropertyName:       propertyName,
				TaxCenter:          taxCenter,
				AmountDue:          sharedDomain.Money{Amount: inst.Amount.Amount, Currency: currency},
				AmountPaid:         sharedDomain.Money{Amount: inst.PaidAmount.Amount, Currency: currency},
				Balance:            sharedDomain.Money{Amount: balance, Currency: currency},
				DaysPastDue:        daysPastDue,
				OldestOverdueDate:  &dueDate,
				HasLegalProceeding: hasLegal,
				TaxAccountID:       inst.TaxAccountID,
				DeclarationID:      inst.DeclarationID,
			}
		}
	}

	// Convert map to slice and sort by balance (highest first)
	accounts := make([]DelinquentAccount, 0, len(accountMap))
	for _, acc := range accountMap {
		accounts = append(accounts, *acc)
	}

	// Sort by balance descending
	for i := 0; i < len(accounts)-1; i++ {
		for j := i + 1; j < len(accounts); j++ {
			if accounts[j].Balance.Amount > accounts[i].Balance.Amount {
				accounts[i], accounts[j] = accounts[j], accounts[i]
			}
		}
	}

	return &DelinquencyReport{
		GeneratedAt:  now,
		Year:         year,
		TotalOverdue: sharedDomain.Money{Amount: totalOverdue, Currency: currency},
		AccountCount: len(accounts),
		Accounts:     accounts,
	}, nil
}

// GetPaymentTrends returns monthly and quarterly payment totals
func (s *TaxReportsService) GetPaymentTrends(
	ctx context.Context,
	year int,
	tenantID sharedDomain.ID,
) (*PaymentTrendsReport, error) {
	currency := tenantCurrency(ctx, s.tenantCountry, tenantID)

	// Get all payments for the year
	startDate := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endDate := time.Date(year+1, 1, 1, 0, 0, 0, 0, time.UTC)

	payments, err := s.reader.PaymentsByYear(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Initialize monthly and quarterly accumulators
	monthlyData := make([]struct {
		amount int64
		count  int
	}, 12)

	quarterlyData := make([]struct {
		amount int64
		count  int
	}, 4)

	var totalAmount int64
	monthNames := []string{
		"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December",
	}

	for _, payment := range payments {
		month := int(payment.PaymentDate.Month()) - 1 // 0-indexed
		if month >= 0 && month < 12 {
			monthlyData[month].amount += payment.Amount.Amount
			monthlyData[month].count++
			totalAmount += payment.Amount.Amount

			// Also add to quarterly
			quarter := month / 3
			quarterlyData[quarter].amount += payment.Amount.Amount
			quarterlyData[quarter].count++
		}
	}

	// Build monthly summary
	monthlyTotals := make([]MonthlyPayment, 12)
	for i := 0; i < 12; i++ {
		monthlyTotals[i] = MonthlyPayment{
			Month:     i + 1,
			MonthName: monthNames[i],
			Amount:    sharedDomain.Money{Amount: monthlyData[i].amount, Currency: currency},
			Count:     monthlyData[i].count,
		}
	}

	// Build quarterly summary
	quarterNames := []string{"Q1", "Q2", "Q3", "Q4"}
	quarterlyTotals := make([]QuarterlyPayment, 4)
	for i := 0; i < 4; i++ {
		quarterlyTotals[i] = QuarterlyPayment{
			Quarter:     i + 1,
			QuarterName: quarterNames[i],
			Amount:      sharedDomain.Money{Amount: quarterlyData[i].amount, Currency: currency},
			Count:       quarterlyData[i].count,
		}
	}

	return &PaymentTrendsReport{
		Year:            year,
		TotalPayments:   sharedDomain.Money{Amount: totalAmount, Currency: currency},
		PaymentCount:    len(payments),
		MonthlyTotals:   monthlyTotals,
		QuarterlyTotals: quarterlyTotals,
		GeneratedAt:     time.Now(),
	}, nil
}

// GetOwnerStatusReport returns aggregated owner-level payment status
func (s *TaxReportsService) GetOwnerStatusReport(
	ctx context.Context,
	year int,
	tenantID sharedDomain.ID,
	limit, offset int,
) (*OwnerStatusReport, error) {
	currency := tenantCurrency(ctx, s.tenantCountry, tenantID)

	// Get aggregated data by owner.
	aggregations, err := s.reader.AggregateOwnerStatus(ctx, tenantID, year, limit, offset)
	if err != nil {
		return nil, err
	}

	// Get total count
	totalCount, _ := s.reader.CountDistinctOwners(ctx, tenantID, year)

	// Build owner status list
	owners := make([]OwnerPaymentStatus, len(aggregations))
	for i, agg := range aggregations {
		balance := agg.TotalAssessed - agg.TotalPaid

		// Determine status
		var status string
		if balance <= 0 {
			status = "paid"
		} else if agg.TotalPaid > 0 {
			status = "partial"
		} else {
			// Check if any installment is overdue
			overdueCount, _ := s.reader.CountOverdueInstallmentsByOwner(ctx, agg.OwnerID, year, time.Now())

			if overdueCount > 0 {
				status = "overdue"
			} else {
				status = "pending"
			}
		}

		// Get owner name
		ownerName := s.reader.LookupOwnerNameByCode(ctx, tenantID, agg.OwnerCode)
		ownerSalutation := s.reader.LookupOwnerSalutationByCode(ctx, tenantID, agg.OwnerCode)

		// Get property details for this owner
		properties := s.getOwnerPropertyDetails(ctx, tenantID, agg.OwnerCode, year, currency)

		owners[i] = OwnerPaymentStatus{
			OwnerID:       agg.OwnerID,
			OwnerCode:     agg.OwnerCode,
			OwnerName:     ownerName,
			OwnerSalutation: ownerSalutation,
			PropertyCount: int(agg.PropertyCount),
			TotalAssessed: sharedDomain.Money{Amount: agg.TotalAssessed, Currency: currency},
			TotalPaid:     sharedDomain.Money{Amount: agg.TotalPaid, Currency: currency},
			Balance:       sharedDomain.Money{Amount: balance, Currency: currency},
			Status:        status,
			LastPaymentAt: agg.LastPaymentAt,
			Properties:    properties,
		}
	}

	return &OwnerStatusReport{
		Year:        year,
		TotalOwners: int(totalCount),
		Owners:      owners,
		GeneratedAt: time.Now(),
	}, nil
}

// ============================================================================
// Helper Functions
// ============================================================================

// getQuarterDueDates returns the due dates for each quarter in a given year
func getQuarterDueDates(year int) []time.Time {
	return []time.Time{
		time.Date(year, 3, 15, 0, 0, 0, 0, time.UTC),  // Q1: March 15
		time.Date(year, 6, 15, 0, 0, 0, 0, time.UTC),  // Q2: June 15
		time.Date(year, 9, 15, 0, 0, 0, 0, time.UTC),  // Q3: September 15
		time.Date(year, 12, 15, 0, 0, 0, 0, time.UTC), // Q4: December 15
	}
}

// getOwnerPropertyDetails returns property-level tax details for an owner
func (s *TaxReportsService) getOwnerPropertyDetails(
	ctx context.Context,
	tenantID sharedDomain.ID,
	ownerCode string,
	year int,
	currency string,
) []OwnerPropertyDetail {
	rows, err := s.reader.OwnerPropertyRows(ctx, tenantID, ownerCode, year)
	if err != nil {
		return nil
	}

	properties := make([]OwnerPropertyDetail, len(rows))
	for i, row := range rows {
		balance := row.Assessed - row.Paid

		// Determine property status
		var status string
		if balance <= 0 {
			status = "paid"
		} else if row.Paid > 0 {
			status = "partial"
		} else {
			status = "pending"
		}

		propertyName := ""
		if row.PropertyName != nil {
			propertyName = *row.PropertyName
		}
		taxCenter := ""
		if row.TaxCenter != nil {
			taxCenter = *row.TaxCenter
		}

		properties[i] = OwnerPropertyDetail{
			PropertyID:    row.PropertyID,
			PropertyCode:  row.PropertyCode,
			PropertyName:  propertyName,
			TaxCenter:     taxCenter,
			Assessed:      sharedDomain.Money{Amount: row.Assessed, Currency: currency},
			Paid:          sharedDomain.Money{Amount: row.Paid, Currency: currency},
			Balance:       sharedDomain.Money{Amount: balance, Currency: currency},
			Status:        status,
			DeclarationID: row.DeclarationID,
		}
	}

	return properties
}
