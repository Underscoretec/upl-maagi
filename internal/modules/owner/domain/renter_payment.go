package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"maagi/internal/shared/domain"
)

// RenterPaymentStatus represents privacy-protected renter payment tracking.
// This entity provides owners with payment visibility while protecting renter privacy.
// Note: The "renter" here refers to the tenant of the property (the person renting),
// not the multi-tenancy tenant (organization). Previously named TenantPaymentStatus.
type RenterPaymentStatus struct {
	domain.Entity

	// Owner and Property References
	OwnerID    domain.ID `json:"owner_id"`
	PropertyID domain.ID `json:"property_id"`
	RenterID   domain.ID `json:"renter_id"`

	// Privacy-Protected Tenant Information
	// NO contact details (phone, email) are stored - privacy enforced at domain level
	RenterDisplayName string `json:"renter_display_name"`
	// RenterSalutation is the renter's title code; empty for a company renter.
	RenterSalutation string `json:"renter_salutation,omitempty"`
	UnitNumber        string `json:"unit_number"`

	// Lease Information
	LeaseStartDate      time.Time `json:"lease_start_date"`
	LeaseEndDate        time.Time `json:"lease_end_date"`
	MonthlyRentAmount   int64     `json:"monthly_rent_amount"`
	MonthlyRentCurrency string    `json:"monthly_rent_currency"`

	// Payment Tracking
	MonthYear     time.Time     `json:"month_year"`
	PaymentStatus PaymentStatus `json:"payment_status"`
	PaymentDate   *time.Time    `json:"payment_date"`
	DaysOverdue   int           `json:"days_overdue"`
}

// PaymentStatus represents the status of a tenant payment
type PaymentStatus string

const (
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusOverdue PaymentStatus = "overdue"
)

// NewRenterPaymentStatus creates a new renter payment status record with privacy enforcement
func NewRenterPaymentStatus(
	ownerID, propertyID, renterID, tenantProfileID, createdBy domain.ID,
	fullRenterName string,
	unitNumber string,
	leaseStartDate, leaseEndDate time.Time,
	monthlyRent domain.Money,
	monthYear time.Time,
) *RenterPaymentStatus {
	// Privacy enforcement: sanitize renter name
	displayName := sanitizeRenterName(fullRenterName)

	return &RenterPaymentStatus{
		Entity:              domain.NewEntity(domain.NewID(), tenantProfileID, createdBy),
		OwnerID:             ownerID,
		PropertyID:          propertyID,
		RenterID:            renterID,
		RenterDisplayName:   displayName,
		UnitNumber:          unitNumber,
		LeaseStartDate:      leaseStartDate,
		LeaseEndDate:        leaseEndDate,
		MonthlyRentAmount:   monthlyRent.Amount,
		MonthlyRentCurrency: monthlyRent.Currency,
		MonthYear:           monthYear,
		PaymentStatus:       PaymentStatusPending,
		DaysOverdue:         0,
	}
}

// sanitizeRenterName converts full name to privacy-protected format
// Examples: "John Doe" → "John D.", "Alice Smith" → "Alice S."
func sanitizeRenterName(fullName string) string {
	parts := strings.Fields(strings.TrimSpace(fullName))
	if len(parts) == 0 {
		return "Tenant"
	}
	if len(parts) == 1 {
		return parts[0]
	}
	// Return first name + last initial
	return fmt.Sprintf("%s %s.", parts[0], string(parts[len(parts)-1][0]))
}

// Validate validates the renter payment status entity
func (t *RenterPaymentStatus) Validate() error {
	if t.OwnerID.IsEmpty() {
		return errors.New("owner ID is required")
	}
	if t.PropertyID.IsEmpty() {
		return errors.New("property ID is required")
	}
	if t.RenterID.IsEmpty() {
		return errors.New("renter ID is required")
	}
	if t.RenterDisplayName == "" {
		return errors.New("renter display name is required")
	}
	if t.MonthlyRentAmount <= 0 {
		return errors.New("monthly rent amount must be positive")
	}
	if t.LeaseStartDate.After(t.LeaseEndDate) {
		return errors.New("lease start date must be before end date")
	}
	if !t.PaymentStatus.IsValid() {
		return fmt.Errorf("invalid payment status: %s", t.PaymentStatus)
	}
	return nil
}

// MarkAsPaid marks the payment as paid
func (t *RenterPaymentStatus) MarkAsPaid(paymentDate time.Time) {
	t.PaymentStatus = PaymentStatusPaid
	t.PaymentDate = &paymentDate
	t.DaysOverdue = 0
	t.UpdatedAt = time.Now().UTC()
}

// MarkAsPending marks the payment as pending
func (t *RenterPaymentStatus) MarkAsPending() {
	t.PaymentStatus = PaymentStatusPending
	t.PaymentDate = nil
	t.DaysOverdue = 0
	t.UpdatedAt = time.Now().UTC()
}

// MarkAsOverdue marks the payment as overdue and calculates days overdue
func (t *RenterPaymentStatus) MarkAsOverdue(currentDate time.Time) {
	t.PaymentStatus = PaymentStatusOverdue
	t.DaysOverdue = t.CalculateDaysOverdue(currentDate)
	t.UpdatedAt = time.Now().UTC()
}

// CalculateDaysOverdue calculates how many days the payment is overdue
// Payment is due on the 5th of the month following the rent period
func (t *RenterPaymentStatus) CalculateDaysOverdue(currentDate time.Time) int {
	// Payment due date is 5th of the following month
	year, month, _ := t.MonthYear.Date()
	nextMonth := month + 1
	nextYear := year
	if nextMonth > 12 {
		nextMonth = 1
		nextYear++
	}
	dueDate := time.Date(nextYear, nextMonth, 5, 0, 0, 0, 0, time.UTC)

	if currentDate.After(dueDate) {
		return int(currentDate.Sub(dueDate).Hours() / 24)
	}
	return 0
}

// GetMonthlyRent returns the monthly rent as a Money value object
func (t *RenterPaymentStatus) GetMonthlyRent() domain.Money {
	return domain.Money{
		Amount:   t.MonthlyRentAmount,
		Currency: t.MonthlyRentCurrency,
	}
}

// IsPaid returns true if payment is marked as paid
func (t *RenterPaymentStatus) IsPaid() bool {
	return t.PaymentStatus == PaymentStatusPaid
}

// IsOverdue returns true if payment is overdue
func (t *RenterPaymentStatus) IsOverdue() bool {
	return t.PaymentStatus == PaymentStatusOverdue
}

// IsValid validates the payment status enum
func (p PaymentStatus) IsValid() bool {
	switch p {
	case PaymentStatusPaid, PaymentStatusPending, PaymentStatusOverdue:
		return true
	}
	return false
}

// TableName returns the database table name
func (RenterPaymentStatus) TableName() string {
	return "owner.renter_payment_status"
}
