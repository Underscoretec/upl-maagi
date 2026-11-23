package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// PaymentFrequency represents how often rent payments are due.
//
// Six named cadences are supported in v1 (custom_interval_months is explicitly
// out-of-scope per the proposal). The three original values (monthly, quarterly,
// annually) are preserved unchanged for backward compatibility.
type PaymentFrequency string

const (
	PaymentFrequencyMonthly       PaymentFrequency = "monthly"       // existing — 1 month per period
	PaymentFrequencyBimonthly     PaymentFrequency = "bimonthly"     // NEW — every 2 months
	PaymentFrequencyQuarterly     PaymentFrequency = "quarterly"     // existing — every 3 months
	PaymentFrequencyQuadrimonthly PaymentFrequency = "quadrimonthly" // NEW — every 4 months (future-proofing)
	PaymentFrequencySemiAnnually  PaymentFrequency = "semi_annually" // NEW — every 6 months
	PaymentFrequencyAnnually      PaymentFrequency = "annually"      // existing — every 12 months
)

// MonthsPerPeriod returns the number of calendar months that one payment period
// spans. This is the authoritative mapping used by the schedule generator,
// LeaseSettingsResolver, and FirstPaymentConfig.EffectivePrepaidRentMonths.
//
// Returns 1 for unknown/empty values so that callers degrade to monthly behaviour
// rather than generating zero-length periods.
func (pf PaymentFrequency) MonthsPerPeriod() int {
	switch pf {
	case PaymentFrequencyMonthly:
		return 1
	case PaymentFrequencyBimonthly:
		return 2
	case PaymentFrequencyQuarterly:
		return 3
	case PaymentFrequencyQuadrimonthly:
		return 4
	case PaymentFrequencySemiAnnually:
		return 6
	case PaymentFrequencyAnnually:
		return 12
	default:
		return 1
	}
}

// IsValid returns true when pf is one of the six named cadence values.
func (pf PaymentFrequency) IsValid() bool {
	switch pf {
	case PaymentFrequencyMonthly,
		PaymentFrequencyBimonthly,
		PaymentFrequencyQuarterly,
		PaymentFrequencyQuadrimonthly,
		PaymentFrequencySemiAnnually,
		PaymentFrequencyAnnually:
		return true
	}
	return false
}

// FeeType represents the type of rental fee (one-time vs recurring)
type FeeType string

const (
	FeeTypeOneTime   FeeType = "one_time"
	FeeTypeRecurring FeeType = "recurring"
)

// RecurringFrequency represents how often a recurring fee is charged
type RecurringFrequency string

const (
	RecurringFrequencyMonthly   RecurringFrequency = "monthly"
	RecurringFrequencyQuarterly RecurringFrequency = "quarterly"
	RecurringFrequencyAnnually  RecurringFrequency = "annually"
)

// RentalFee represents a fee associated with a rental property
type RentalFee struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description,omitempty"`
	Amount      domain.Money       `json:"amount"`
	FeeType     FeeType            `json:"fee_type"`
	Frequency   RecurringFrequency `json:"frequency,omitempty"` // Only applicable for recurring fees
	Refundable  bool               `json:"refundable"`
	Mandatory   bool               `json:"mandatory"`
	TaxExempt   bool               `json:"tax_exempt"`
	// Discount makes a one-time fee a discount: Amount stays positive and the
	// line is billed as a negative amount on the first invoice.
	Discount bool `json:"discount,omitempty"`
}

// Validate validates the rental fee
func (rf *RentalFee) Validate() error {
	if rf.Name == "" {
		return fmt.Errorf("fee name is required")
	}
	if rf.Amount.Amount < 0 {
		return fmt.Errorf("fee amount cannot be negative")
	}
	if rf.FeeType != FeeTypeOneTime && rf.FeeType != FeeTypeRecurring {
		return fmt.Errorf("invalid fee type: %s", rf.FeeType)
	}
	if rf.FeeType == FeeTypeRecurring && rf.Frequency == "" {
		return fmt.Errorf("frequency is required for recurring fees")
	}
	return nil
}

// RentalFees holds all fees for a rental property
type RentalFees struct {
	OneTimeFees   []RentalFee `json:"one_time_fees,omitempty"`
	RecurringFees []RentalFee `json:"recurring_fees,omitempty"`
}

// AddOneTimeFee adds a one-time fee to the collection
func (rf *RentalFees) AddOneTimeFee(fee RentalFee) error {
	fee.FeeType = FeeTypeOneTime
	if err := fee.Validate(); err != nil {
		return err
	}
	rf.OneTimeFees = append(rf.OneTimeFees, fee)
	return nil
}

// AddRecurringFee adds a recurring fee to the collection
func (rf *RentalFees) AddRecurringFee(fee RentalFee) error {
	fee.FeeType = FeeTypeRecurring
	if err := fee.Validate(); err != nil {
		return err
	}
	rf.RecurringFees = append(rf.RecurringFees, fee)
	return nil
}

// CalculateTotalOneTimeFees returns the sum of all one-time fees
func (rf *RentalFees) CalculateTotalOneTimeFees(currency string) domain.Money {
	total := domain.Money{Amount: 0, Currency: currency}
	for _, fee := range rf.OneTimeFees {
		total.Amount += fee.Amount.Amount
	}
	return total
}

// CalculateMonthlyRecurringFees returns the sum of all monthly recurring fees
func (rf *RentalFees) CalculateMonthlyRecurringFees(currency string) domain.Money {
	total := domain.Money{Amount: 0, Currency: currency}
	for _, fee := range rf.RecurringFees {
		if fee.Frequency == RecurringFrequencyMonthly {
			total.Amount += fee.Amount.Amount
		}
	}
	return total
}

// GetMandatoryFees returns only mandatory fees from both one-time and recurring
func (rf *RentalFees) GetMandatoryFees() (oneTime []RentalFee, recurring []RentalFee) {
	for _, fee := range rf.OneTimeFees {
		if fee.Mandatory {
			oneTime = append(oneTime, fee)
		}
	}
	for _, fee := range rf.RecurringFees {
		if fee.Mandatory {
			recurring = append(recurring, fee)
		}
	}
	return oneTime, recurring
}

// GetRefundableFees returns only refundable one-time fees
func (rf *RentalFees) GetRefundableFees() []RentalFee {
	var refundable []RentalFee
	for _, fee := range rf.OneTimeFees {
		if fee.Refundable {
			refundable = append(refundable, fee)
		}
	}
	return refundable
}

// LeaseTerms represents the terms and conditions of a lease agreement
type LeaseTerms struct {
	// Payment Terms
	PaymentDay        int              `json:"payment_day"`               // Day of month rent is due (1-31)
	PaymentFrequency  PaymentFrequency `json:"payment_frequency"`         // Monthly, quarterly, etc.
	GracePeriodDays   int              `json:"grace_period_days"`         // Days before late fee applies
	LateFeeGraceDays  int              `json:"late_fee_grace_days"`       // Alias for compatibility
	LateFeePercentage int              `json:"late_fee_percentage"`       // Late fee as percentage of rent (in basis points, e.g., 200 = 2%)
	LateFeeAmount     *domain.Money    `json:"late_fee_amount,omitempty"` // Fixed late fee amount (alternative to percentage)

	// Lease Renewal Terms
	Renewable               bool   `json:"renewable"`                // Whether lease can be renewed
	AutoRenewal             bool   `json:"auto_renewal"`             // Whether lease auto-renews
	AutoRenewalMode         string `json:"auto_renewal_mode"`        // "new_lease" (default) or "extend_in_place"
	RenewalNoticePeriodDays int    `json:"renewal_notice_period"`    // Days notice required for renewal
	RentIncreaseOnRenewal   *int   `json:"rent_increase_on_renewal"` // Percentage increase on renewal (basis points)

	// Security Deposit Terms
	SecurityDepositRefundable bool `json:"security_deposit_refundable"` // Whether deposit is refundable
	SecurityDepositInterest   bool `json:"security_deposit_interest"`   // Whether deposit earns interest

	// Property Usage Terms
	PetsAllowed        bool `json:"pets_allowed"`
	SmokingAllowed     bool `json:"smoking_allowed"`
	MaxOccupants       int  `json:"max_occupants"`
	SubletAllowed      bool `json:"sublet_allowed"`
	BusinessUseAllowed bool `json:"business_use_allowed"`

	// Maintenance and Utilities
	TenantResponsibilities []string `json:"tenant_responsibilities"` // e.g., ["lawn_care", "snow_removal"]
	UtilitiesIncluded      []string `json:"utilities_included"`      // e.g., ["electricity", "water", "internet"]

	// Termination Terms
	EarlyTerminationAllowed bool          `json:"early_termination_allowed"`
	EarlyTerminationFee     *domain.Money `json:"early_termination_fee,omitempty"`
	TerminationNoticeDays   int           `json:"termination_notice_days"` // Days notice required for termination

	// Special Conditions
	SpecialConditions []string `json:"special_conditions,omitempty"` // Custom lease conditions

	// Legal and Compliance
	RequiredInsurance      []string `json:"required_insurance"`                // e.g., ["renters_insurance", "liability"]
	ComplianceRequirements []string `json:"compliance_requirements,omitempty"` // Legal requirements

	// Move-in/Move-out
	MoveInInspectionRequired        bool `json:"move_in_inspection_required"`
	MoveOutInspectionRequired       bool `json:"move_out_inspection_required"`
	PropertyConditionReportRequired bool `json:"property_condition_report_required"`
}

// NewLeaseTerms creates lease terms with sensible defaults for Senegal
func NewLeaseTerms() *LeaseTerms {
	return &LeaseTerms{
		PaymentDay:                      1, // Rent due on 1st of month
		PaymentFrequency:                PaymentFrequencyMonthly,
		GracePeriodDays:                 3,   // 3-day grace period
		LateFeeGraceDays:                3,   // Alias for compatibility
		LateFeePercentage:               200, // 2% late fee
		Renewable:                       true,
		AutoRenewal:                     false,
		RenewalNoticePeriodDays:         30, // 30 days notice for renewal
		SecurityDepositRefundable:       true,
		SecurityDepositInterest:         false,
		PetsAllowed:                     false, // Default no pets
		SmokingAllowed:                  false, // Default no smoking
		MaxOccupants:                    4,     // Reasonable default
		SubletAllowed:                   false, // Default no subletting
		BusinessUseAllowed:              false, // Default residential only
		EarlyTerminationAllowed:         true,
		TerminationNoticeDays:           30, // 30 days termination notice
		MoveInInspectionRequired:        true,
		MoveOutInspectionRequired:       true,
		PropertyConditionReportRequired: true,
		TenantResponsibilities:          []string{},
		UtilitiesIncluded:               []string{},
		SpecialConditions:               []string{},
		RequiredInsurance:               []string{"renters_insurance"},
		ComplianceRequirements:          []string{},
	}
}

// Validate ensures the lease terms are valid and consistent
func (lt *LeaseTerms) Validate() error {
	if lt.PaymentDay < 1 || lt.PaymentDay > 31 {
		return fmt.Errorf("payment day must be between 1 and 31, got %d", lt.PaymentDay)
	}

	if lt.GracePeriodDays < 0 {
		return fmt.Errorf("grace period days cannot be negative, got %d", lt.GracePeriodDays)
	}

	if lt.LateFeePercentage < 0 {
		return fmt.Errorf("late fee percentage cannot be negative, got %d", lt.LateFeePercentage)
	}

	if lt.MaxOccupants < 1 {
		return fmt.Errorf("max occupants must be at least 1, got %d", lt.MaxOccupants)
	}

	if lt.RenewalNoticePeriodDays < 0 {
		return fmt.Errorf("renewal notice period cannot be negative, got %d", lt.RenewalNoticePeriodDays)
	}

	if lt.TerminationNoticeDays < 0 {
		return fmt.Errorf("termination notice period cannot be negative, got %d", lt.TerminationNoticeDays)
	}

	// Validate that late fee is specified either as percentage or fixed amount, not both
	if lt.LateFeePercentage > 0 && lt.LateFeeAmount != nil && lt.LateFeeAmount.Amount > 0 {
		return fmt.Errorf("cannot specify both late fee percentage and fixed amount")
	}

	return nil
}

// CalculateLateFee calculates the late fee for a given rent amount
func (lt *LeaseTerms) CalculateLateFee(rentAmount domain.Money) domain.Money {
	if lt.LateFeeAmount != nil && lt.LateFeeAmount.Amount > 0 {
		// Use fixed late fee amount
		return *lt.LateFeeAmount
	}

	if lt.LateFeePercentage > 0 {
		// Calculate percentage-based late fee
		lateFeeAmount := (rentAmount.Amount * int64(lt.LateFeePercentage)) / 10000 // basis points
		return domain.Money{
			Amount:   lateFeeAmount,
			Currency: rentAmount.Currency,
		}
	}

	// No late fee
	return domain.Money{Amount: 0, Currency: rentAmount.Currency}
}

// IsPaymentOverdue checks if a payment is overdue based on the lease terms
func (lt *LeaseTerms) IsPaymentOverdue(dueDate time.Time, currentDate time.Time) bool {
	gracePeriodEnd := dueDate.AddDate(0, 0, lt.GracePeriodDays)
	return currentDate.After(gracePeriodEnd)
}

// GetNextPaymentDate calculates the next payment date based on the payment day.
//
// Deprecated: this method hard-codes monthly cadence and does not respect
// billing basis, non-monthly frequencies, or the DueDayOverflow policy. New
// code must go through EffectiveSchedule.NextDueDate (resolved via
// LeaseSettingsResolver.Resolve). This method is preserved for binary-
// compatible callers that pre-date Wave 1B/1D and will be removed once every
// in-tree caller has been migrated.
func (lt *LeaseTerms) GetNextPaymentDate(fromDate time.Time) time.Time {
	year, month, _ := fromDate.Date()

	// Create payment date for current month
	paymentDate := time.Date(year, month, lt.PaymentDay, 0, 0, 0, 0, fromDate.Location())

	// If payment date has passed this month, move to next month
	if paymentDate.Before(fromDate) || paymentDate.Equal(fromDate) {
		paymentDate = paymentDate.AddDate(0, 1, 0)
	}

	// Handle edge case where payment day doesn't exist in target month (e.g., Feb 31)
	if paymentDate.Day() != lt.PaymentDay {
		// Move to last day of month
		nextMonth := paymentDate.AddDate(0, 1, 0)
		paymentDate = nextMonth.AddDate(0, 0, -nextMonth.Day())
	}

	return paymentDate
}

// CanTerminateEarly checks if early termination is allowed and what conditions apply
func (lt *LeaseTerms) CanTerminateEarly() bool {
	return lt.EarlyTerminationAllowed
}

// GetEarlyTerminationCost calculates the cost of early termination
func (lt *LeaseTerms) GetEarlyTerminationCost(monthlyRent domain.Money) domain.Money {
	if !lt.EarlyTerminationAllowed {
		return domain.Money{Amount: 0, Currency: monthlyRent.Currency}
	}

	if lt.EarlyTerminationFee != nil {
		return *lt.EarlyTerminationFee
	}

	// Default: No early termination fee if not specified but allowed
	return domain.Money{Amount: 0, Currency: monthlyRent.Currency}
}

// Database interface implementations
func (lt *LeaseTerms) Scan(value interface{}) error {
	if value == nil {
		*lt = *NewLeaseTerms()
		return nil
	}

	switch s := value.(type) {
	case string:
		return json.Unmarshal([]byte(s), lt)
	case []byte:
		return json.Unmarshal(s, lt)
	default:
		return fmt.Errorf("cannot scan %T into LeaseTerms", value)
	}
}

func (lt LeaseTerms) Value() (driver.Value, error) {
	return json.Marshal(lt)
}

// PaymentSchedule represents a structured payment schedule for a lease
type PaymentSchedule struct {
	LeaseID     domain.ID          `json:"lease_id"`
	Payments    []ScheduledPayment `json:"payments"`
	GeneratedAt time.Time          `json:"generated_at"`
	TotalAmount domain.Money       `json:"total_amount"`
}

// ScheduledPayment represents a single payment in the payment schedule
type ScheduledPayment struct {
	ID          domain.ID    `json:"id"`
	DueDate     time.Time    `json:"due_date"`
	Amount      domain.Money `json:"amount"`
	PaymentType PaymentType  `json:"payment_type"` // "rent", "late_fee", "other"
	Description string       `json:"description"`
	IsPaid      bool         `json:"is_paid"`
}

// GeneratePaymentSchedule creates a payment schedule for the lease duration
func (lt *LeaseTerms) GeneratePaymentSchedule(leaseID domain.ID, startDate, endDate time.Time, monthlyRent domain.Money) *PaymentSchedule {
	var payments []ScheduledPayment
	var totalAmount domain.Money = domain.Money{Amount: 0, Currency: monthlyRent.Currency}

	currentDate := startDate
	paymentCounter := 1

	for currentDate.Before(endDate) || currentDate.Equal(endDate) {
		paymentDate := lt.GetNextPaymentDate(currentDate)

		// Skip if payment date is after lease end
		if paymentDate.After(endDate) {
			break
		}

		payment := ScheduledPayment{
			ID:          domain.NewID(),
			DueDate:     paymentDate,
			Amount:      monthlyRent,
			PaymentType: PaymentTypeRent,
			Description: fmt.Sprintf("Monthly rent payment #%d", paymentCounter),
			IsPaid:      false,
		}

		payments = append(payments, payment)
		totalAmount.Amount += monthlyRent.Amount

		// Move to next month
		currentDate = paymentDate.AddDate(0, 1, 0)
		paymentCounter++
	}

	return &PaymentSchedule{
		LeaseID:     leaseID,
		Payments:    payments,
		GeneratedAt: time.Now(),
		TotalAmount: totalAmount,
	}
}

// RentalConditions represents additional rental conditions and policies
type RentalConditions struct {
	// Pet Policy
	PetDeposit       *domain.Money `json:"pet_deposit,omitempty"`
	PetRentSurcharge *domain.Money `json:"pet_rent_surcharge,omitempty"`
	PetTypes         []string      `json:"allowed_pet_types,omitempty"` // e.g., ["dog", "cat"]
	MaxPets          int           `json:"max_pets"`

	// Parking
	ParkingIncluded bool          `json:"parking_included"`
	ParkingSpaces   int           `json:"parking_spaces"`
	ParkingFee      *domain.Money `json:"parking_fee,omitempty"`

	// Storage
	StorageIncluded bool          `json:"storage_included"`
	StorageUnits    int           `json:"storage_units"`
	StorageFee      *domain.Money `json:"storage_fee,omitempty"`

	// Utilities
	UtilitiesIncluded []string `json:"utilities_included"` // e.g., ["water", "electricity", "internet"]

	// Amenities
	GymAccess     bool         `json:"gym_access"`
	PoolAccess    bool         `json:"pool_access"`
	LaundryAccess bool         `json:"laundry_access"`
	AmenityFees   []AmenityFee `json:"amenity_fees,omitempty"`

	// Maintenance
	EmergencyContact            string `json:"emergency_contact"`
	MaintenanceHours            string `json:"maintenance_hours"`            // e.g., "Mon-Fri 9AM-5PM"
	MaintenanceResponsibilities string `json:"maintenance_responsibilities"` // Who is responsible for what

	// House Rules
	QuietHours      string   `json:"quiet_hours"` // e.g., "10PM-7AM"
	GuestPolicy     string   `json:"guest_policy"`
	CommonAreaRules []string `json:"common_area_rules"`

	// Structured Fees - consolidates all one-time and recurring fees
	Fees RentalFees `json:"fees,omitempty"`

	// Metadata for additional information
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// AmenityFee represents a fee for specific amenities
type AmenityFee struct {
	Name      string       `json:"name"`
	Amount    domain.Money `json:"amount"`
	Frequency string       `json:"frequency"` // "monthly", "annually", "one_time"
	Optional  bool         `json:"optional"`
}

// Database interface implementations for RentalConditions
func (rc *RentalConditions) Scan(value interface{}) error {
	if value == nil {
		*rc = RentalConditions{}
		return nil
	}

	switch s := value.(type) {
	case string:
		return json.Unmarshal([]byte(s), rc)
	case []byte:
		return json.Unmarshal(s, rc)
	default:
		return fmt.Errorf("cannot scan %T into RentalConditions", value)
	}
}

func (rc RentalConditions) Value() (driver.Value, error) {
	return json.Marshal(rc)
}
