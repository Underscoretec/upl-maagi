package services

import (
	"context"
	"fmt"
	"math"
	"time"

	rentalDomain "maagi/internal/modules/rental/domain"
	"maagi/internal/shared/domain"
	i18n "maagi/internal/shared/i18n"
)

// LeaseInvoiceArrearsReader returns an invoice-mode lease's arrears before a
// date (Σ outstanding on billed invoices with period before `before`), plus the
// covered period range. Wired in bootstrap to the financial invoice repo so this
// module stays free of a financial import (IF-11 G8). Same shape as the
// documents module's InvoiceArrearsReader.
type LeaseInvoiceArrearsReader interface {
	ArrearsBefore(ctx context.Context, leaseID, tenantID domain.ID, before time.Time) (amount int64, first, last time.Time, count int, err error)
}

// WithInvoiceArrearsReader wires the invoice-native arrears reader used by the
// monthly-invoice preview for invoice-mode leases (IF-11 G8). Nil-safe.
func (s *LeaseService) WithInvoiceArrearsReader(r LeaseInvoiceArrearsReader) *LeaseService {
	s.invoiceArrears = r
	return s
}

// LeaseInvoiceFiguresReader returns an invoice-mode lease's per-period figures
// from the invoice ledger: arrears carried in from before the period, rent
// billed in the period, cash recovered in the period, and the in-period unpaid
// balance. Wired in bootstrap to the financial invoice repo (IF-11 G6).
type LeaseInvoiceFiguresReader interface {
	FiguresForLease(ctx context.Context, leaseID, tenantID domain.ID, periodStart, periodEnd time.Time) (arrears, rentDue, recovered, unpaid int64, err error)
}

// WithInvoiceFiguresReader wires the invoice-native per-lease figures reader used
// by the per-lease payment summary for invoice-mode leases (IF-11 G6). Nil-safe.
func (s *LeaseService) WithInvoiceFiguresReader(r LeaseInvoiceFiguresReader) *LeaseService {
	s.invoiceFigures = r
	return s
}

// LeaseInvoiceSummaryFigures is the full figure set for an invoice-mode lease's
// payment-summary card. Amounts are minor units; counts are invoice counts. The
// "…ToDate" / arrears / overdue figures reflect only invoices due on/before the
// as-of date, so the collection rate and arrears aren't inflated by not-yet-due
// obligations (reported separately as ScheduledAhead).
type LeaseInvoiceSummaryFigures struct {
	Billed          int64
	Collected       int64
	BilledToDate    int64
	CollectedToDate int64
	ArrearsDue      int64
	ScheduledAhead  int64
	Expected        int
	Received        int
	Overdue         int
}

// LeaseInvoiceSummaryReader returns the full invoice-mode summary figure set for
// a lease's payment-summary card (Alt A part 2 — arrears due now, receipt/overdue
// counts, collection rate on billed-to-date). Wired in bootstrap to the financial
// invoice repo. Distinct from LeaseInvoiceFiguresReader so existing implementers
// (and their test fakes) are unaffected.
type LeaseInvoiceSummaryReader interface {
	SummaryForLease(ctx context.Context, leaseID, tenantID domain.ID, from, to, asOf time.Time) (LeaseInvoiceSummaryFigures, error)
}

// WithInvoiceSummaryReader wires the richer invoice-mode payment-summary reader.
// When set, GetLeasePaymentSummary prefers it over the 4-figure FiguresForLease
// path for invoice-mode leases. Nil-safe.
func (s *LeaseService) WithInvoiceSummaryReader(r LeaseInvoiceSummaryReader) *LeaseService {
	s.invoiceSummary = r
	return s
}

// LeaseMonthlyInvoicePreview represents a month-specific invoice preview for a lease.
// It is intended for frontend "preview before create" flows.
type LeaseMonthlyInvoicePreview struct {
	LeaseID    domain.ID  `json:"lease_id"`
	PropertyID domain.ID  `json:"property_id"`
	UnitID     *domain.ID `json:"unit_id,omitempty"`
	RenterID   *domain.ID `json:"renter_id,omitempty"`

	PropertyName *string `json:"property_name,omitempty"`
	UnitNumber   *string `json:"unit_number,omitempty"`
	RenterName   *string `json:"renter_name,omitempty"`
	RenterEmail  *string `json:"renter_email,omitempty"`
	RenterPhone  *string `json:"renter_phone,omitempty"`

	Month   string    `json:"month"` // YYYY-MM
	Title   string    `json:"title"`
	DueDate time.Time `json:"due_date"`

	Currency        string            `json:"currency"`
	Items           []InvoiceLineItem `json:"items"`
	SubtotalAmount  domain.Money      `json:"subtotal_amount"`
	TotalAmount     domain.Money      `json:"total_amount"`
	ArrearsAmount   domain.Money      `json:"arrears_amount"`
	PenaltiesAmount domain.Money      `json:"penalties_amount"`
}

// InvoiceLineItem is a lightweight line item shape compatible with Financial invoice create payloads.
type InvoiceLineItem struct {
	Description string       `json:"description"`
	Quantity    float64      `json:"quantity"`
	UnitPrice   domain.Money `json:"unit_price"`
	TaxRate     float64      `json:"tax_rate,omitempty"`
	Category    string       `json:"category,omitempty"`
	ProductCode string       `json:"product_code,omitempty"`
}

func normalizeMonthUTC(t time.Time) time.Time {
	y, m, _ := t.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
}

func dueDateForMonthUTC(paymentDay int, month time.Time) time.Time {
	if paymentDay < 1 {
		paymentDay = 1
	}
	y, m, _ := month.Date()
	// clamp to last day of month
	lastDay := time.Date(y, m+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if paymentDay > lastDay {
		paymentDay = lastDay
	}
	return time.Date(y, m, paymentDay, 0, 0, 0, 0, time.UTC)
}

// GetLeaseMonthlyInvoicePreview computes the rent + recurring monthly fees for a lease for the requested month.
// It does not create an invoice.
func (s *LeaseService) GetLeaseMonthlyInvoicePreview(
	ctx context.Context,
	leaseID domain.ID,
	month time.Time,
	tenantID domain.ID,
) (*LeaseMonthlyInvoicePreview, error) {
	lease, err := s.leaseRepo.GetByIDWithTenant(ctx, leaseID, tenantID)
	if err != nil {
		return nil, err
	}

	lang := i18n.ResolveLanguage("", "", s.resolveTenantOrgLang(ctx, tenantID))

	monthStart := normalizeMonthUTC(month)
	monthKey := monthStart.Format("2006-01")

	currency := lease.MonthlyRent.Currency
	if currency == "" {
		currency = "XOF"
	}

	// Fix Bug #443: use base rent only (not CalculateMonthlyPayment which includes fees).
	// Fees are added as separate line items below.
	rentForMonth := lease.ProratedBaseRent(monthStart)

	var arrearsAmount int64
	var firstOverdue, lastOverdue time.Time
	hasArrears := false
	var penaltiesAmount int64
	var payments []*rentalDomain.RentPayment

	if lease.BillingMode == rentalDomain.BillingModeInvoice && s.invoiceArrears != nil {
		// IF-11 G8 — invoice-mode arrears come from the invoice ledger (Σ
		// outstanding on billed invoices before the month; invoiced penalties are
		// already part of that outstanding, so no separate penalty line).
		amt, first, last, cnt, aerr := s.invoiceArrears.ArrearsBefore(ctx, lease.ID, tenantID, monthStart)
		if aerr == nil && amt > 0 && cnt > 0 {
			arrearsAmount = amt
			firstOverdue = first
			lastOverdue = last
			hasArrears = true
		}
	} else {
		// Schedule-mode: build arrears + penalties from rent_payments.
		var payErr error
		payments, payErr = s.paymentRepo.FindByLease(ctx, lease.ID, tenantID)
		if payErr != nil {
			payments = nil // non-critical — proceed without arrears
		}
		for _, p := range payments {
			if p == nil {
				continue
			}
			if p.Status == rentalDomain.PaymentStatusOverdue ||
				(p.Status == rentalDomain.PaymentStatusPending && p.DueDate.Before(monthStart)) {
				unpaid := p.AmountDue.Amount - p.AmountPaid.Amount
				if unpaid > 0 {
					arrearsAmount += unpaid
					if !hasArrears || p.DueDate.Before(firstOverdue) {
						firstOverdue = p.DueDate
					}
					if !hasArrears || p.DueDate.After(lastOverdue) {
						lastOverdue = p.DueDate
					}
					hasArrears = true
				}
			}
		}
	}

	// Build penalties line from late fees on payments in or before the billing
	// month (schedule-mode only; invoice-mode penalties are invoiced lines and
	// already counted in the invoice-ledger arrears above).
	for _, p := range payments {
		if p == nil {
			continue
		}
		if p.LateFeeApplied && p.LateFeeAmount.Amount > 0 {
			billingMonthEnd := monthStart.AddDate(0, 1, 0)
			if !p.DueDate.After(billingMonthEnd) {
				penaltiesAmount += p.LateFeeAmount.Amount
			}
		}
	}

	items := make([]InvoiceLineItem, 0, 8)

	// Arrears line (before current rent)
	if hasArrears {
		items = append(items, InvoiceLineItem{
			Description: i18n.T(lang, "ArrearsLineItemDescription", map[string]interface{}{
				"From": i18n.FormatMonthYear(firstOverdue, lang),
				"To":   i18n.FormatMonthYear(lastOverdue, lang),
			}),
			Quantity:    1,
			UnitPrice:   domain.Money{Amount: arrearsAmount, Currency: currency},
			Category:    "arrears",
			ProductCode: "ARREARS",
		})
	}

	// Penalties line
	if penaltiesAmount > 0 {
		items = append(items, InvoiceLineItem{
			Description: i18n.T(lang, "PenaltiesLineItemDescription", nil),
			Quantity:    1,
			UnitPrice:   domain.Money{Amount: penaltiesAmount, Currency: currency},
			Category:    "penalty",
			ProductCode: "PENALTY",
		})
	}

	items = append(items, InvoiceLineItem{
		Description: i18n.T(lang, "RentLineItemDescription", map[string]interface{}{"Month": i18n.FormatMonthYear(monthStart, lang)}),
		Quantity:    1,
		UnitPrice:   rentForMonth,
		Category:    "rent",
		ProductCode: "RENT",
	})

	// Structured recurring fees (monthly)
	for _, fee := range lease.RentalConditions.Fees.RecurringFees {
		if fee.FeeType != rentalDomain.FeeTypeRecurring {
			continue
		}
		if fee.Frequency != rentalDomain.RecurringFrequencyMonthly {
			continue
		}

		desc := fee.Name
		if fee.Description != "" {
			desc = fmt.Sprintf("%s - %s", fee.Name, fee.Description)
		}

		items = append(items, InvoiceLineItem{
			Description: desc,
			Quantity:    1,
			UnitPrice:   fee.Amount,
			Category:    "fee",
			ProductCode: "FEE",
		})
	}

	// Legacy surcharges (kept for backwards compatibility)
	if lease.RentalConditions.PetRentSurcharge != nil {
		items = append(items, InvoiceLineItem{
			Description: "Pet rent surcharge",
			Quantity:    1,
			UnitPrice:   *lease.RentalConditions.PetRentSurcharge,
			Category:    "fee",
			ProductCode: "PET_RENT",
		})
	}
	if lease.RentalConditions.ParkingFee != nil {
		items = append(items, InvoiceLineItem{
			Description: "Parking fee",
			Quantity:    1,
			UnitPrice:   *lease.RentalConditions.ParkingFee,
			Category:    "fee",
			ProductCode: "PARKING",
		})
	}
	if lease.RentalConditions.StorageFee != nil {
		items = append(items, InvoiceLineItem{
			Description: "Storage fee",
			Quantity:    1,
			UnitPrice:   *lease.RentalConditions.StorageFee,
			Category:    "fee",
			ProductCode: "STORAGE",
		})
	}

	// Amenity fees (monthly)
	for _, amenity := range lease.RentalConditions.AmenityFees {
		if amenity.Frequency != "monthly" {
			continue
		}
		items = append(items, InvoiceLineItem{
			Description: amenity.Name,
			Quantity:    1,
			UnitPrice:   amenity.Amount,
			Category:    "fee",
			ProductCode: "AMENITY",
		})
	}

	// Maintenance charges (completed within month) if maintenance module is wired.
	maintenanceItems, err := s.getMaintenanceChargeLineItemsForMonth(ctx, lease, monthStart, tenantID, currency)
	if err != nil {
		return nil, err
	}
	items = append(items, maintenanceItems...)

	var subtotal int64
	for _, it := range items {
		line := math.Round(it.Quantity * float64(it.UnitPrice.Amount))
		subtotal += int64(line)
	}

	// Due date is based on lease payment day, for the requested month.
	dueDate := dueDateForMonthUTC(lease.LeaseTerms.PaymentDay, monthStart)

	preview := &LeaseMonthlyInvoicePreview{
		LeaseID:    lease.ID,
		PropertyID: lease.PropertyID,
		UnitID:     lease.UnitID,
		RenterID:   lease.RenterID,

		PropertyName: lease.PropertyName,
		UnitNumber:   lease.UnitNumber,
		RenterName:   lease.RenterName,
		RenterEmail:  lease.RenterEmail,
		RenterPhone:  lease.RenterPhone,

		Month:   monthKey,
		Title:   i18n.T(lang, "InvoicePreviewTitle", map[string]interface{}{"Month": monthKey}),
		DueDate: dueDate,

		Currency:        currency,
		Items:           items,
		SubtotalAmount:  domain.Money{Amount: subtotal, Currency: currency},
		TotalAmount:     domain.Money{Amount: subtotal, Currency: currency},
		ArrearsAmount:   domain.Money{Amount: arrearsAmount, Currency: currency},
		PenaltiesAmount: domain.Money{Amount: penaltiesAmount, Currency: currency},
	}

	return preview, nil
}

func (s *LeaseService) getMaintenanceChargeLineItemsForMonth(
	ctx context.Context,
	lease *rentalDomain.Lease,
	monthStart time.Time,
	tenantID domain.ID,
	currency string,
) ([]InvoiceLineItem, error) {
	if s.maintenanceRequestRepo == nil {
		return nil, nil
	}

	start := normalizeMonthUTC(monthStart)
	end := start.AddDate(0, 1, 0).Add(-time.Nanosecond)

	requests, err := s.maintenanceRequestRepo.FindCompletedInRange(ctx, start, end, tenantID)
	if err != nil {
		return nil, err
	}

	items := make([]InvoiceLineItem, 0, 4)
	for _, req := range requests {
		if req == nil {
			continue
		}
		if req.PropertyID != lease.PropertyID {
			continue
		}
		if lease.UnitID != nil {
			if req.UnitID == nil || *req.UnitID != *lease.UnitID {
				continue
			}
		} else if req.UnitID != nil {
			continue
		}
		if req.ActualCost == nil {
			continue
		}
		if req.ActualCost.Amount <= 0 {
			continue
		}
		if req.ActualCost.Currency != "" && currency != "" && req.ActualCost.Currency != currency {
			continue
		}

		amount := req.ActualCost.Amount
		switch req.CostAllocation {
		case "tenant":
			// tenant pays full amount
		case "shared":
			amount = amount / 2
		default:
			continue
		}
		if amount <= 0 {
			continue
		}

		description := "Maintenance charge"
		if req.Title != "" {
			description = "Maintenance - " + req.Title
		}

		items = append(items, InvoiceLineItem{
			Description: description,
			Quantity:    1,
			UnitPrice:   domain.Money{Amount: amount, Currency: currency},
			Category:    "maintenance",
			ProductCode: "MAINTENANCE",
		})
	}

	return items, nil
}
