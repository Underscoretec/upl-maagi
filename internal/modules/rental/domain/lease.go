package domain

import (
	"context"
	"errors"
	"fmt"
	"time"

	"maagi/internal/shared/domain"
)

// InitialObligationFee is one resolved fee line in an InitialObligation
// breakdown (Phase 7's resolved amount + locale-aware label — see
// services.BuildFirstPaymentLineItems).
type InitialObligationFee struct {
	Code   string       `json:"code"`
	Label  string       `json:"label"`
	Amount domain.Money `json:"amount"`
}

// InitialObligation is the computed, non-persisted pre-activation obligation
// breakdown (deposit + prepaid rent + resolved fees) plus its settlement
// state, surfaced on GetLease (lease-activation-flow design §9/§10) so the FE
// activation panel can render the real tenant-config-driven breakdown instead
// of a hardcoded "deposit + 1 month" guess, and know whether activation is
// currently blocked. Sourced from the schedule-mode first-payment
// (rent_payments) row or the invoice-mode first invoice — whichever the
// lease's BillingMode uses — see services.LeaseService's GetLease.
type InitialObligation struct {
	Deposit     domain.Money           `json:"deposit"`
	PrepaidRent domain.Money           `json:"prepaid_rent"`
	Fees        []InitialObligationFee `json:"fees"`
	Total       domain.Money           `json:"total"`
	Paid        domain.Money           `json:"paid"`
	Outstanding domain.Money           `json:"outstanding"`
	// Settled mirrors the activation gate: true once Paid >= Total (paid or
	// overpaid) — the same condition activateLeaseWithGate requires.
	Settled bool `json:"settled"`
}

// ErrLeaseFirstPaymentNotCollected is returned by the LeaseService activation
// gate when the lease's first-payment rent_payments row (payment_kind=
// 'first_payment') has not yet been marked paid. Maps to HTTP 409
// LEASE_FIRST_PAYMENT_NOT_COLLECTED. Defined here (domain layer) so the
// service can return a typed sentinel without leaking persistence concerns.
var ErrLeaseFirstPaymentNotCollected = errors.New("lease cannot be activated: first payment is still pending collection")

// Lease represents the aggregate root for rental lease management
type Lease struct {
	domain.AggregateRoot

	// Lease Identification
	LeaseNumber string `json:"lease_number"`

	// Core Relationships
	// PropertyID is the parent property - kept for backward compatibility and denormalization
	PropertyID domain.ID `json:"property_id"`
	// EngagementID links this lease to a specific engagement (rental service agreement)
	EngagementID *domain.ID `json:"engagement_id,omitempty"`
	// UnitID is the specific rentable unit within the property
	// Under the "Everything is a Unit" model, all leases should reference a unit
	// For single-unit properties, an auto-created unit represents the whole property
	// For multi-unit properties, this references the specific apartment/unit
	UnitID   *domain.ID `json:"unit_id,omitempty"`
	RenterID *domain.ID `json:"renter_id,omitempty"` // FK to Renter entity (nullable for draft leases)

	// Renter relationship (loaded separately to avoid N+1 queries)
	Renter *Renter `json:"renter,omitempty"`

	// Financial Terms
	MonthlyRent     domain.Money `json:"monthly_rent"`
	SecurityDeposit domain.Money `json:"security_deposit"`
	// DepositCustody disambiguates who holds the security deposit (or why there
	// is none) — SecurityDeposit.Amount == 0 alone is ambiguous. See
	// lease_deposit_custody.go. Added in migration 20260929_add_deposit_custody.
	DepositCustody      DepositCustody `json:"deposit_custody"`
	TotalMonthlyCharges *domain.Money  `json:"total_monthly_charges,omitempty"` // Computed: base rent + all recurring fees

	// Lease Timeline
	StartDate   time.Time  `json:"start_date"`
	EndDate     time.Time  `json:"end_date"`
	SignedDate  *time.Time `json:"signed_date,omitempty"`
	MoveInDate  *time.Time `json:"move_in_date,omitempty"`
	MoveOutDate *time.Time `json:"move_out_date,omitempty"`

	// Terms and Conditions
	LeaseTerms       LeaseTerms       `json:"lease_terms"`
	RentalConditions RentalConditions `json:"rental_conditions"` // Stored in metadata column

	// Settings holds per-lease payment-profile overrides. A nil pointer means
	// SQL NULL — the lease has no overrides and inherits the full tenant (or
	// platform) defaults via LeaseSettingsResolver.
	// Added in Wave 1A migration 20260531170901_add_settings_to_leases.sql.
	Settings *LeaseSettings `json:"settings,omitempty"`

	// CreditBalance holds unallocated overpayment parked against the lease
	// when the recurring matcher's overpayment_policy was hold-as-credit.
	// nil = no credit. Drained automatically by the next billing cycle.
	// Added in migration 20260605162706_add_credit_balance_to_leases.sql.
	CreditBalance *LeaseCredit `json:"credit_balance,omitempty"`

	// ImportGrandfatheredAt flags leases that entered MAAGI through a path
	// that couldn't enforce the full activation invariant set (legacy
	// import, pre-fix bulk-status bypass). NULL = native flow; non-NULL =
	// activation gate skips signed_at + first-payment checks (the
	// date-window check still applies).
	// Added in migration 20260607224020_add_lease_grandfather_column.sql.
	ImportGrandfatheredAt *time.Time `json:"import_grandfathered_at,omitempty"`

	// RentWithholding is the period during which the renter withholds the owner's tax instalment from the
	// rent (lease_rent_withholding.go); nil = no withholding.
	RentWithholding *RentWithholding `json:"rent_withholding,omitempty"`

	// Lease Type and Status
	LeaseType string      `json:"lease_type"`
	Status    LeaseStatus `json:"status"`

	// SubStatus is the computed pre-activation gate (ready_for_signature /
	// awaiting_initial_payment / ready_to_activate) or a mirror of a terminal
	// status. Derived read-only via ComputeSubState — NOT persisted (gorm:"-")
	// and omitted when unset; populated by the read services that have the
	// first-payment signal (e.g. GetLease).
	SubStatus LeaseSubState `json:"sub_status,omitempty"`

	// InitialObligationView is the computed pre-activation obligation
	// breakdown (deposit + prepaid rent + fees, total/paid/outstanding/
	// settled). Derived read-only, NOT persisted (gorm:"-") and omitted when
	// unset; populated by GetLease. See InitialObligation's doc for sourcing.
	InitialObligationView *InitialObligation `json:"initial_obligation,omitempty"`

	// BillingMode selects which ledger feeder owns posting to
	// financial.renter_accounts for this lease (IF-9 — per-lease ledger-feeder
	// exclusivity). Set at creation time in LeaseService.CreateLease based on
	// IsInvoiceGenerationEnabled(); defaults to "schedule" (safe-by-default) —
	// see billing_mode.go. Added in migration 20260808232733.
	BillingMode BillingMode `json:"billing_mode"`

	// FirstPaymentCompositionChoice selects the regulatory track for G5
	// first-payment fee composition (e.g. CIV "enregistrement" (default) vs
	// "legalisation"). Track-specific catalog fees gate on it via applies_when.
	// Meaningless for tenants without track-specific fees. Added in migration
	// 20260818023855.
	FirstPaymentCompositionChoice string `json:"first_payment_composition_choice"`

	// BillingAnchorDate is the first period the rolling invoice generator bills
	// (IF-11 — inherited/mid-lease renters). nil = bill from the lease's first
	// canonical period (native go-forward). Set at onboarding so an existing
	// renter's already-paid periods are never back-billed. Added in migration
	// 20260818050644.
	BillingAnchorDate *time.Time `json:"billing_anchor_date,omitempty"`

	// Document Management
	ContractURL       *string `json:"contract_url,omitempty"`
	SignedContractURL *string `json:"signed_contract_url,omitempty"` // Not persisted - derived from contract_url

	// Relationships (loaded separately to avoid N+1 queries)
	RentPayments []RentPayment `json:"rent_payments,omitempty"`

	// Multi-party support
	Parties          []LeaseParty `json:"parties,omitempty"`
	SendPortalInvite bool         `json:"send_portal_invite"` // Send portal invite on activation

	// Renewal Information (not persisted - tracked via metadata or separate table)
	RenewedFromLeaseID *domain.ID `json:"renewed_from_lease_id,omitempty"`
	RenewedToLeaseID   *domain.ID `json:"renewed_to_lease_id,omitempty"`

	// Termination Information
	TerminationReason *string    `json:"termination_reason,omitempty"` // Uses special_conditions column
	TerminationDate   *time.Time `json:"termination_date,omitempty"`
	TerminationNotice *int       `json:"termination_notice_days,omitempty"` // Not persisted - tracked in lease terms

	// Audit fields
	CreatedBy domain.ID `json:"created_by"`
	UpdatedBy domain.ID `json:"updated_by"`

	// Enriched fields (populated via JOIN, not persisted)
	// These provide denormalized property and renter info for list views
	// Using gorm:"->" makes them read-only (scanned from SELECT but not written)
	PropertyName *string `json:"property_name,omitempty"`
	PropertyCode *string `json:"property_code,omitempty"`
	UnitNumber   *string `json:"unit_number,omitempty"`
	RenterName   *string `json:"renter_name,omitempty"`
	RenterCode   *string `json:"renter_code,omitempty"`
	RenterEmail  *string `json:"renter_email,omitempty"`
	RenterPhone  *string `json:"renter_phone,omitempty"`
	// RenterSalutation is the renter's title code; none for a company.
	RenterSalutation *string `json:"renter_salutation,omitempty"`
}

// RecomputeTotals populates computed fields (TotalMonthlyCharges) from the
// loaded state. Formerly the GORM AfterFind hook; the pgx reader now calls
// CalculateTotalMonthlyCharges directly, so this is kept only as a plain helper.
func (l *Lease) RecomputeTotals() {
	total := l.CalculateTotalMonthlyCharges()
	l.TotalMonthlyCharges = &total
}

// DefaultCompositionChoice is the regulatory track a new lease starts on (CIV "enregistrement"; the
// operator may switch to "legalisation"). Compositions made before a lease exists (a proforma composed at
// the prospect's budget) use the same default so track-gated fees agree with the lease that follows.
const DefaultCompositionChoice = "enregistrement"

// NewLease creates a new lease with the provided parameters.
// Pass a non-nil numberGenerator and scheme to use the tenant's configured numbering scheme;
// pass nil, nil to fall back to the default random format (safe for tests and imports).
// Note: Landlord/Owner is derived from the property, not stored on the lease.
// renterID is optional — nil for draft leases without an assigned renter.
func NewLease(
	ctx context.Context,
	propertyID domain.ID,
	renterID *domain.ID, // Optional for draft leases
	tenantOrgID, createdBy domain.ID,
	monthlyRent, securityDeposit domain.Money,
	startDate, endDate time.Time,
	leaseTerms *LeaseTerms,
	numberGenerator LeaseNumberGenerator,
	scheme *LeaseNumberingScheme,
	numberContext ...LeaseNumberContext,
) (*Lease, error) {

	// Validate required fields
	if monthlyRent.Amount <= 0 {
		return nil, fmt.Errorf("monthly rent must be positive, got %d", monthlyRent.Amount)
	}

	if securityDeposit.Amount < 0 {
		return nil, fmt.Errorf("security deposit cannot be negative, got %d", securityDeposit.Amount)
	}

	if startDate.IsZero() {
		return nil, fmt.Errorf("start date is required")
	}

	if endDate.IsZero() {
		return nil, fmt.Errorf("end date is required")
	}

	if !endDate.After(startDate) {
		return nil, fmt.Errorf("end date must be after start date")
	}

	// Use default lease terms if none provided
	if leaseTerms == nil {
		leaseTerms = NewLeaseTerms()
	}

	// Validate lease terms
	if err := leaseTerms.Validate(); err != nil {
		return nil, fmt.Errorf("invalid lease terms: %w", err)
	}

	// Generate lease number using the configured scheme, falling back to the default format.
	var leaseNumber string
	if numberGenerator != nil && scheme != nil {
		var genErr error
		var nc LeaseNumberContext
		if len(numberContext) > 0 {
			nc = numberContext[0]
		}
		if cg, ok := numberGenerator.(ContextualLeaseNumberGenerator); ok {
			leaseNumber, genErr = cg.GenerateWithContext(ctx, scheme, tenantOrgID, nc)
		} else {
			leaseNumber, genErr = numberGenerator.Generate(ctx, scheme, tenantOrgID, nc.PropertyCode, nc.UnitCode)
		}
		if genErr != nil {
			leaseNumber = GenerateDefaultLeaseNumber()
		}
	} else {
		leaseNumber = GenerateDefaultLeaseNumber()
	}

	lease := &Lease{
		AggregateRoot:                 domain.NewAggregateRoot(domain.ID{}, tenantOrgID, createdBy),
		LeaseNumber:                   leaseNumber,
		PropertyID:                    propertyID,
		RenterID:                      renterID,
		MonthlyRent:                   monthlyRent,
		SecurityDeposit:               securityDeposit,
		DepositCustody:                DefaultDepositCustody(securityDeposit.Amount), // agency-held when >0, else none-required; caller may override
		StartDate:                     startDate,
		EndDate:                       endDate,
		LeaseTerms:                    *leaseTerms,
		LeaseType:                     "residential", // Default lease type
		Status:                        LeaseStatusDraft,
		BillingMode:                   BillingModeInvoice,       // schedule mode (rent_payments) is being retired
		FirstPaymentCompositionChoice: DefaultCompositionChoice, // standard track; operator may switch to legalisation
		CreatedBy:                     createdBy,
		UpdatedBy:                     createdBy,
	}

	// TODO: Publish domain event in application service layer
	// LeaseCreatedEvent should be published when lease is successfully persisted

	return lease, nil
}

// Activate transitions the lease from draft/pending to active status.
//
// Activate transitions the lease to active. Validates status, signed-date,
// and lease-period dates. The first-payment gate (Design A) is enforced by
// the LeaseService caller, not here — the entity doesn't need to know about
// the RentPaymentRepository.
func (l *Lease) Activate(activatedBy domain.ID) error {
	if !l.Status.CanTransitionTo(LeaseStatusActive) {
		return fmt.Errorf("cannot activate lease with status %s", l.Status)
	}

	// Grandfathered leases (legacy imports + pre-fix bulk bypass) don't
	// have a digital signed contract to attach. The date-window check
	// below still applies — that's about whether the lease is currently
	// valid, not how it was created.
	if l.ImportGrandfatheredAt == nil && l.SignedDate == nil {
		return fmt.Errorf("lease must be signed before activation")
	}

	// Validate current date is within lease period
	now := time.Now()
	if now.Before(l.StartDate) {
		return fmt.Errorf("cannot activate lease before start date")
	}

	if now.After(l.EndDate) {
		return fmt.Errorf("cannot activate expired lease")
	}

	l.Status = LeaseStatusActive
	l.UpdatedBy = activatedBy
	l.UpdatedAt = now

	// Set move-in date if not already set
	if l.MoveInDate == nil {
		moveInDate := now
		l.MoveInDate = &moveInDate
	}

	// TODO: Publish LeaseActivatedEvent in application service layer

	return nil
}

// Terminate ends the lease before its natural expiration
func (l *Lease) Terminate(terminatedBy domain.ID, reason string, terminationDate time.Time, noticeDays int) error {
	if !l.Status.CanTransitionTo(LeaseStatusTerminated) {
		return fmt.Errorf("cannot terminate lease with status %s", l.Status)
	}

	if reason == "" {
		return fmt.Errorf("termination reason is required")
	}

	if terminationDate.Before(time.Now()) {
		return fmt.Errorf("termination date cannot be in the past")
	}

	// Validate notice period if lease requires it
	if l.LeaseTerms.TerminationNoticeDays > 0 && noticeDays < l.LeaseTerms.TerminationNoticeDays {
		return fmt.Errorf("insufficient notice period: required %d days, got %d",
			l.LeaseTerms.TerminationNoticeDays, noticeDays)
	}

	l.Status = LeaseStatusTerminated
	l.TerminationReason = &reason
	l.TerminationDate = &terminationDate
	l.TerminationNotice = &noticeDays
	l.UpdatedBy = terminatedBy
	l.UpdatedAt = time.Now()

	// Set move-out date
	l.MoveOutDate = &terminationDate

	// TODO: Publish LeaseTerminatedEvent in application service layer

	return nil
}

// Renew creates a renewal relationship and transitions to renewed status
func (l *Lease) Renew(renewedBy domain.ID, newLeaseID domain.ID, newEndDate time.Time) error {
	if !l.Status.CanTransitionTo(LeaseStatusRenewed) {
		return fmt.Errorf("cannot renew lease with status %s", l.Status)
	}

	if !l.LeaseTerms.Renewable {
		return fmt.Errorf("lease is not renewable according to lease terms")
	}

	if newEndDate.Before(l.EndDate) {
		return fmt.Errorf("renewal end date must be after current end date")
	}

	l.Status = LeaseStatusRenewed
	l.RenewedToLeaseID = &newLeaseID
	l.UpdatedBy = renewedBy
	l.UpdatedAt = time.Now()

	// TODO: Publish LeaseRenewedEvent in application service layer

	return nil
}

// Sign marks the lease as signed with the current timestamp
func (l *Lease) Sign(signedBy domain.ID, signedContractURL string) error {
	if l.Status != LeaseStatusDraft && l.Status != LeaseStatusPending {
		return fmt.Errorf("can only sign draft or pending leases, current status: %s", l.Status)
	}

	now := time.Now()
	l.SignedDate = &now
	l.SignedContractURL = &signedContractURL
	l.Status = LeaseStatusPending // Move to pending for final approval
	l.UpdatedBy = signedBy
	l.UpdatedAt = now

	// TODO: Publish LeaseSignedEvent in application service layer

	return nil
}

// IsActive checks if the lease is currently active
func (l *Lease) IsActive() bool {
	return l.Status == LeaseStatusActive
}

// IsExpired checks if the lease has passed its end date
func (l *Lease) IsExpired() bool {
	return time.Now().After(l.EndDate) && l.Status == LeaseStatusActive
}

// GetDuration returns the total duration of the lease
func (l *Lease) GetDuration() time.Duration {
	return l.EndDate.Sub(l.StartDate)
}

// GetRemainingDuration returns the remaining duration of the lease
func (l *Lease) GetRemainingDuration() time.Duration {
	if !l.IsActive() {
		return 0
	}

	remaining := l.EndDate.Sub(time.Now())
	if remaining < 0 {
		return 0
	}

	return remaining
}

// ProratedBaseRent returns the base rent (MonthlyRent, excluding fees) for a given month,
// prorated if the month is partial (move-in or move-out).
func (l *Lease) ProratedBaseRent(forMonth time.Time) domain.Money {
	if l.isPartialMonth(forMonth) {
		daysInMonth := l.getDaysInMonth(forMonth)
		daysOccupied := l.getDaysOccupiedInMonth(forMonth)
		return domain.Money{
			Amount:   (l.MonthlyRent.Amount * int64(daysOccupied)) / int64(daysInMonth),
			Currency: l.MonthlyRent.Currency,
		}
	}
	return l.MonthlyRent
}

// CalculateMonthlyPayment calculates what the tenant owes for a given month,
// including base rent and all recurring charges (parking, pet, storage, amenities, fees).
func (l *Lease) CalculateMonthlyPayment(forMonth time.Time) domain.Money {
	// Total monthly charges = base rent + all recurring fees
	totalMonthly := l.CalculateTotalMonthlyCharges()

	// Handle prorated rent for partial months (move-in/move-out)
	if l.isPartialMonth(forMonth) {
		daysInMonth := l.getDaysInMonth(forMonth)
		daysOccupied := l.getDaysOccupiedInMonth(forMonth)

		proratedAmount := (totalMonthly.Amount * int64(daysOccupied)) / int64(daysInMonth)
		return domain.Money{
			Amount:   proratedAmount,
			Currency: totalMonthly.Currency,
		}
	}

	return totalMonthly
}

// CalculateLateFee calculates late fee for an overdue payment
func (l *Lease) CalculateLateFee(paymentAmount domain.Money) domain.Money {
	return l.LeaseTerms.CalculateLateFee(paymentAmount)
}

// CalculateEarlyTerminationCost calculates the cost for early termination
func (l *Lease) CalculateEarlyTerminationCost() domain.Money {
	return l.LeaseTerms.GetEarlyTerminationCost(l.MonthlyRent)
}

// GeneratePaymentSchedule creates a payment schedule for the entire lease period,
// using the total monthly charges (base rent + recurring fees).
func (l *Lease) GeneratePaymentSchedule() *PaymentSchedule {
	return l.LeaseTerms.GeneratePaymentSchedule(l.ID, l.StartDate, l.EndDate, l.CalculateTotalMonthlyCharges())
}

// CalculateTotalMonthlyCharges returns the total monthly amount including all recurring fees
func (l *Lease) CalculateTotalMonthlyCharges() domain.Money {
	total := l.MonthlyRent

	// Add structured recurring fees
	monthlyFees := l.RentalConditions.Fees.CalculateMonthlyRecurringFees(l.MonthlyRent.Currency)
	total.Amount += monthlyFees.Amount

	// Add existing legacy surcharges for backwards compatibility
	if l.RentalConditions.PetRentSurcharge != nil {
		total.Amount += l.RentalConditions.PetRentSurcharge.Amount
	}
	if l.RentalConditions.ParkingFee != nil {
		total.Amount += l.RentalConditions.ParkingFee.Amount
	}
	if l.RentalConditions.StorageFee != nil {
		total.Amount += l.RentalConditions.StorageFee.Amount
	}

	// Add amenity fees that are monthly
	for _, amenity := range l.RentalConditions.AmenityFees {
		if amenity.Frequency == "monthly" {
			total.Amount += amenity.Amount.Amount
		}
	}

	return total
}

// CalculateTotalOneTimeFees returns the sum of all one-time fees including deposits
func (l *Lease) CalculateTotalOneTimeFees() domain.Money {
	total := domain.Money{Amount: 0, Currency: l.MonthlyRent.Currency}

	// Add security deposit
	total.Amount += l.SecurityDeposit.Amount

	// Add structured one-time fees
	oneTimeFees := l.RentalConditions.Fees.CalculateTotalOneTimeFees(l.MonthlyRent.Currency)
	total.Amount += oneTimeFees.Amount

	// Add existing legacy deposits for backwards compatibility
	if l.RentalConditions.PetDeposit != nil {
		total.Amount += l.RentalConditions.PetDeposit.Amount
	}

	// Add one-time amenity fees
	for _, amenity := range l.RentalConditions.AmenityFees {
		if amenity.Frequency == "one_time" {
			total.Amount += amenity.Amount.Amount
		}
	}

	return total
}

// CalculateMoveInCost returns the total amount due at move-in
func (l *Lease) CalculateMoveInCost() domain.Money {
	total := domain.Money{Amount: 0, Currency: l.MonthlyRent.Currency}

	// First month's rent
	total.Amount += l.MonthlyRent.Amount

	// Add all one-time fees
	oneTimeFees := l.CalculateTotalOneTimeFees()
	total.Amount += oneTimeFees.Amount

	return total
}

// GetFees returns the structured fees from rental conditions
func (l *Lease) GetFees() *RentalFees {
	return &l.RentalConditions.Fees
}

// AddOneTimeFee adds a one-time fee to the lease
func (l *Lease) AddOneTimeFee(fee RentalFee, updatedBy domain.ID) error {
	if err := l.RentalConditions.Fees.AddOneTimeFee(fee); err != nil {
		return err
	}
	l.UpdatedBy = updatedBy
	l.UpdatedAt = time.Now()
	return nil
}

// AddRecurringFee adds a recurring fee to the lease
func (l *Lease) AddRecurringFee(fee RentalFee, updatedBy domain.ID) error {
	if err := l.RentalConditions.Fees.AddRecurringFee(fee); err != nil {
		return err
	}
	l.UpdatedBy = updatedBy
	l.UpdatedAt = time.Now()
	return nil
}

// GetRefundableAmount returns the total refundable amount at lease end
func (l *Lease) GetRefundableAmount() domain.Money {
	total := domain.Money{Amount: 0, Currency: l.MonthlyRent.Currency}

	// Add security deposit only if it is refundable AND the agency actually holds
	// the funds. Deposits held by the owner, satisfied under a prior arrangement,
	// or never required are not refundable by the agency (DepositCustody).
	if l.LeaseTerms.SecurityDepositRefundable && l.DepositCustody.IsAgencyHeld() {
		total.Amount += l.SecurityDeposit.Amount
	}

	// Add refundable one-time fees
	refundableFees := l.RentalConditions.Fees.GetRefundableFees()
	for _, fee := range refundableFees {
		total.Amount += fee.Amount.Amount
	}

	return total
}

// Private helper methods
func (l *Lease) isPartialMonth(forMonth time.Time) bool {
	year, month, _ := forMonth.Date()
	monthStart := time.Date(year, month, 1, 0, 0, 0, 0, forMonth.Location())
	monthEnd := monthStart.AddDate(0, 1, 0).AddDate(0, 0, -1)

	// Check if move-in or move-out happens during this month
	if l.MoveInDate != nil && l.MoveInDate.Year() == year && l.MoveInDate.Month() == month {
		return l.MoveInDate.After(monthStart)
	}

	if l.MoveOutDate != nil && l.MoveOutDate.Year() == year && l.MoveOutDate.Month() == month {
		return l.MoveOutDate.Before(monthEnd)
	}

	return false
}

func (l *Lease) getDaysInMonth(forMonth time.Time) int {
	year, month, _ := forMonth.Date()
	return time.Date(year, month+1, 0, 0, 0, 0, 0, forMonth.Location()).Day()
}

func (l *Lease) getDaysOccupiedInMonth(forMonth time.Time) int {
	year, month, _ := forMonth.Date()
	monthStart := time.Date(year, month, 1, 0, 0, 0, 0, forMonth.Location())
	monthEnd := monthStart.AddDate(0, 1, 0).AddDate(0, 0, -1)

	occupancyStart := monthStart
	occupancyEnd := monthEnd

	// Adjust for move-in date
	if l.MoveInDate != nil && l.MoveInDate.After(monthStart) &&
		l.MoveInDate.Year() == year && l.MoveInDate.Month() == month {
		occupancyStart = *l.MoveInDate
	}

	// Adjust for move-out date
	if l.MoveOutDate != nil && l.MoveOutDate.Before(monthEnd) &&
		l.MoveOutDate.Year() == year && l.MoveOutDate.Month() == month {
		occupancyEnd = *l.MoveOutDate
	}

	return int(occupancyEnd.Sub(occupancyStart).Hours()/24) + 1
}

// Table name for GORM
func (Lease) TableName() string {
	return "rental.leases"
}

// TenantUserID returns the RenterID for backward compatibility
// Deprecated: Use RenterID instead
func (l *Lease) TenantUserID() domain.ID {
	if l.RenterID != nil {
		return *l.RenterID
	}
	return domain.ID{}
}

// GetRenterUserID returns the user ID associated with the renter
// Returns empty ID if Renter is not loaded or has no linked user account
func (l *Lease) GetRenterUserID() domain.ID {
	if l.Renter != nil && l.Renter.UserID != nil {
		return *l.Renter.UserID
	}
	return domain.ID{}
}

// HasUnit returns true if the lease has a unit assigned
// Under the "Everything is a Unit" model, all leases should have a unit
func (l *Lease) HasUnit() bool {
	return l.UnitID != nil && !l.UnitID.IsEmpty()
}

// GetUnitID returns the unit ID if set, otherwise returns an empty ID
func (l *Lease) GetUnitID() domain.ID {
	if l.UnitID != nil {
		return *l.UnitID
	}
	return domain.ID{}
}

// SetUnitID sets the unit ID for this lease
func (l *Lease) SetUnitID(unitID domain.ID, updatedBy domain.ID) {
	l.UnitID = &unitID
	l.UpdatedBy = updatedBy
	l.UpdatedAt = time.Now()
}

// ============================================================================
// Validation Methods
// ============================================================================

// LeaseValidationResult contains the result of lease validation
type LeaseValidationResult struct {
	IsValid  bool                   `json:"is_valid"`
	Errors   []LeaseValidationError `json:"errors,omitempty"`
	Warnings []LeaseValidationError `json:"warnings,omitempty"`
}

// LeaseValidationError represents a validation issue for a lease
type LeaseValidationError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Validate performs comprehensive validation of the lease for activation readiness
func (l *Lease) Validate() LeaseValidationResult {
	result := LeaseValidationResult{
		IsValid:  true,
		Errors:   make([]LeaseValidationError, 0),
		Warnings: make([]LeaseValidationError, 0),
	}

	// Check for primary renter
	hasPrimaryRenter := false
	if l.RenterID == nil || l.RenterID.IsEmpty() {
		result.Errors = append(result.Errors, LeaseValidationError{
			Field:   "renter_id",
			Code:    "RENTER_REQUIRED",
			Message: "A primary renter is required",
		})
	} else {
		hasPrimaryRenter = true
	}

	// Check parties for primary renter if using multi-party model
	if len(l.Parties) > 0 {
		hasPrimaryRenter = false
		for _, party := range l.Parties {
			if party.Role == PartyRolePrimaryRenter && party.IsActive {
				hasPrimaryRenter = true
				break
			}
		}
		if !hasPrimaryRenter {
			result.Errors = append(result.Errors, LeaseValidationError{
				Field:   "parties",
				Code:    "PRIMARY_RENTER_REQUIRED",
				Message: "At least one party must have the primary_renter role",
			})
		}
	}

	// Check dates
	if l.StartDate.IsZero() {
		result.Errors = append(result.Errors, LeaseValidationError{
			Field:   "start_date",
			Code:    "START_DATE_REQUIRED",
			Message: "Start date is required",
		})
	}

	if l.EndDate.IsZero() {
		result.Errors = append(result.Errors, LeaseValidationError{
			Field:   "end_date",
			Code:    "END_DATE_REQUIRED",
			Message: "End date is required",
		})
	}

	if !l.StartDate.IsZero() && !l.EndDate.IsZero() && !l.EndDate.After(l.StartDate) {
		result.Errors = append(result.Errors, LeaseValidationError{
			Field:   "end_date",
			Code:    "END_DATE_BEFORE_START",
			Message: "End date must be after start date",
		})
	}

	// Check rent
	if l.MonthlyRent.Amount <= 0 {
		result.Errors = append(result.Errors, LeaseValidationError{
			Field:   "monthly_rent",
			Code:    "RENT_REQUIRED",
			Message: "Monthly rent must be greater than zero",
		})
	}

	// Warnings for best practices
	if l.SecurityDeposit.Amount == 0 {
		result.Warnings = append(result.Warnings, LeaseValidationError{
			Field:   "security_deposit",
			Code:    "NO_SECURITY_DEPOSIT",
			Message: "No security deposit specified",
		})
	}

	// Check if all parties have signed (for multi-party leases)
	if len(l.Parties) > 0 {
		unsignedCount := 0
		for _, party := range l.Parties {
			if party.IsActive && party.IsFinanciallyResponsible() && !party.HasSigned {
				unsignedCount++
			}
		}
		if unsignedCount > 0 {
			result.Warnings = append(result.Warnings, LeaseValidationError{
				Field:   "parties",
				Code:    "UNSIGNED_PARTIES",
				Message: fmt.Sprintf("%d financially responsible parties have not signed", unsignedCount),
			})
		}
	}

	result.IsValid = len(result.Errors) == 0
	return result
}

// CanActivate checks if the lease can be activated
func (l *Lease) CanActivate() (bool, string) {
	validation := l.Validate()
	if !validation.IsValid {
		if len(validation.Errors) > 0 {
			return false, validation.Errors[0].Message
		}
		return false, "Lease validation failed"
	}

	if l.SignedDate == nil {
		return false, "Lease must be signed before activation"
	}

	if !l.Status.CanTransitionTo(LeaseStatusActive) {
		return false, fmt.Sprintf("Cannot activate lease with status %s", l.Status)
	}

	return true, ""
}

// ComputeSubState returns the COMPUTED, finer-grained lifecycle position of the
// lease. It is not persisted; it surfaces the named pre-activation gates over the
// flat draft/pending status using the lease's own fields plus firstPaymentPaid
// (whether the initial obligation has been collected). Active/terminal
// statuses map straight through.
//
// firstPaymentPaid is sourced per billing mode by the caller (Phase 9 —
// lease-activation-flow design §9), mirroring activateLeaseWithGate exactly:
//   - BillingModeSchedule: the rent_payments first-payment row is paid/overpaid.
//   - BillingModeInvoice: the first invoice (materialized at sign — Phase 8)
//     is found AND paid/overpaid; "no invoice yet" must resolve to false here
//     too, same as the gate — it must not report ready_to_activate before the
//     obligation is actually collected.
//
// Gate progression for a pre-active (draft/pending) lease:
//
//	ready_for_signature  → not yet signed
//	awaiting_initial_payment → signed, initial obligation not yet collected
//	ready_to_activate    → signed AND (initial obligation collected OR grandfathered)
//
// This mirrors the activation gate in LeaseService.activateLeaseWithGate.
func (l *Lease) ComputeSubState(firstPaymentPaid bool) LeaseSubState {
	switch l.Status {
	case LeaseStatusActive:
		return LeaseSubStateActive
	case LeaseStatusExpired:
		return LeaseSubStateExpired
	case LeaseStatusTerminated:
		return LeaseSubStateTerminated
	case LeaseStatusRenewed:
		return LeaseSubStateRenewed
	case LeaseStatusCancelled:
		return LeaseSubStateCancelled
	}

	// Draft / Pending — resolve the pre-activation gate.
	if l.SignedDate == nil {
		return LeaseSubStateReadyForSignature
	}
	if l.ImportGrandfatheredAt != nil || firstPaymentPaid {
		return LeaseSubStateReadyToActivate
	}
	return LeaseSubStateAwaitingInitialPayment
}

// ============================================================================
// Party Management Methods
// ============================================================================

// GetActiveParties returns all active parties on the lease
func (l *Lease) GetActiveParties() []LeaseParty {
	active := make([]LeaseParty, 0)
	for _, party := range l.Parties {
		if party.IsActive {
			active = append(active, party)
		}
	}
	return active
}

// GetPrimaryRenter returns the primary renter party, if any
func (l *Lease) GetPrimaryRenter() *LeaseParty {
	for i := range l.Parties {
		if l.Parties[i].Role == PartyRolePrimaryRenter && l.Parties[i].IsActive {
			return &l.Parties[i]
		}
	}
	return nil
}

// GetRenterIDs returns all renter IDs associated with this lease
// Includes the main RenterID and all active party renter IDs
func (l *Lease) GetRenterIDs() []domain.ID {
	ids := make([]domain.ID, 0)

	// Add main renter if set
	if l.RenterID != nil && !l.RenterID.IsEmpty() {
		ids = append(ids, *l.RenterID)
	}

	// Add all active party renters
	seen := make(map[string]bool)
	if l.RenterID != nil && !l.RenterID.IsEmpty() {
		seen[l.RenterID.String()] = true
	}

	for _, party := range l.Parties {
		if party.IsActive && !party.RenterID.IsEmpty() {
			if !seen[party.RenterID.String()] {
				ids = append(ids, party.RenterID)
				seen[party.RenterID.String()] = true
			}
		}
	}

	return ids
}

// GetFinanciallyResponsibleParties returns parties who have financial responsibility
func (l *Lease) GetFinanciallyResponsibleParties() []LeaseParty {
	parties := make([]LeaseParty, 0)
	for _, party := range l.Parties {
		if party.IsActive && party.IsFinanciallyResponsible() {
			parties = append(parties, party)
		}
	}
	return parties
}

// AllPartiesSigned returns true if all financially responsible parties have signed
func (l *Lease) AllPartiesSigned() bool {
	for _, party := range l.Parties {
		if party.IsActive && party.IsFinanciallyResponsible() && !party.HasSigned {
			return false
		}
	}
	return true
}

// HasParty checks if a renter is already a party to this lease
func (l *Lease) HasParty(renterID domain.ID) bool {
	for _, party := range l.Parties {
		if !renterID.IsEmpty() && party.RenterID == renterID && party.IsActive {
			return true
		}
	}
	return false
}

// Cancel cancels the lease before it becomes active
// Only draft or pending leases can be cancelled
func (l *Lease) Cancel(cancelledBy domain.ID, reason string) error {
	if !l.Status.CanTransitionTo(LeaseStatusCancelled) {
		return fmt.Errorf("cannot cancel lease with status %s: only draft or pending leases can be cancelled", l.Status)
	}

	l.Status = LeaseStatusCancelled
	l.TerminationReason = &reason
	now := time.Now()
	l.TerminationDate = &now
	l.UpdatedBy = cancelledBy
	l.UpdatedAt = now

	return nil
}

// OverlapsWith checks if this lease overlaps with another time period
// Used for date-based availability checking
func (l *Lease) OverlapsWith(startDate, endDate time.Time) bool {
	// Two periods overlap if one starts before the other ends AND ends after the other starts
	return l.StartDate.Before(endDate) && l.EndDate.After(startDate)
}

// IsCancellable returns true if the lease can be cancelled
func (l *Lease) IsCancellable() bool {
	return l.Status.CanTransitionTo(LeaseStatusCancelled)
}
