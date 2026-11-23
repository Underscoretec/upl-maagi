package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// ─── Lease repository ─────────────────────────────────────────────────────────

// LeaseRepository defines the interface for lease data operations
type LeaseRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, lease *Lease) error
	GetByID(ctx context.Context, id domain.ID) (*Lease, error)
	Update(ctx context.Context, lease *Lease) error
	Delete(ctx context.Context, id domain.ID) error

	// Tenant-aware queries (CRITICAL for multi-tenancy)
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*Lease, error)

	// Find by lease number (human-readable identifier)
	FindByLeaseNumber(ctx context.Context, leaseNumber string, tenantID domain.ID) (*Lease, error)

	// Find leases by various criteria
	FindByProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*Lease, error)
	FindByUnit(ctx context.Context, unitID, tenantID domain.ID) ([]*Lease, error)
	FindByTenant(ctx context.Context, tenantUserID, tenantID domain.ID) ([]*Lease, error)
	FindByLandlord(ctx context.Context, landlordID, tenantID domain.ID) ([]*Lease, error)
	FindByStatus(ctx context.Context, status LeaseStatus, tenantID domain.ID) ([]*Lease, error)

	// Complex queries
	FindActiveLeases(ctx context.Context, tenantID domain.ID) ([]*Lease, error)
	FindExpiringLeases(ctx context.Context, withinDays int, tenantID domain.ID) ([]*Lease, error)
	FindRenewableLeases(ctx context.Context, tenantID domain.ID) ([]*Lease, error)

	// Date-based queries
	FindByDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*Lease, error)
	FindStartingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*Lease, error)
	FindEndingInDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*Lease, error)

	// Pagination support
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*Lease, error)
	ListWithFilters(ctx context.Context, tenantID domain.ID, filters *LeaseListFilters, offset, limit int) ([]*Lease, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
	CountWithFilters(ctx context.Context, tenantID domain.ID, filters *LeaseListFilters) (int64, error)
	CountByStatus(ctx context.Context, status LeaseStatus, tenantID domain.ID) (int64, error)

	// Search and filtering
	Search(ctx context.Context, criteria LeaseSearchCriteria) ([]*Lease, error)

	// FindActiveByRenterID returns all active leases for a given renter profile within a tenant.
	// Used by the import processor when resolving payments via renter_code.
	FindActiveByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*Lease, error)

	// UpdateLeaseParty updates a single lease party (e.g. deactivate on remove).
	UpdateLeaseParty(ctx context.Context, party *LeaseParty) error

	// GetLeaseStats returns tenant-wide lease KPI counts (total/active/draft/
	// expiring_soon/expired/terminated), independent of pagination. ExpiringSoon
	// uses the same bounded 60-day window (end_date >= today AND end_date <=
	// today+60d, status='active') as the "expiring_in_days"/"needs_attention"
	// list filters, so the count and the filtered list always agree.
	GetLeaseStats(ctx context.Context, tenantID domain.ID) (*LeaseStats, error)
}

// LeaseStats holds tenant-wide lease KPI counts for GET /leases/stats.
type LeaseStats struct {
	Total        int64 `json:"total"`
	Active       int64 `json:"active"`
	Draft        int64 `json:"draft"`
	ExpiringSoon int64 `json:"expiring_soon"`
	Expired      int64 `json:"expired"`
	Terminated   int64 `json:"terminated"`
	// TotalMonthlyRent is the sum of active leases' monthly rent (minor units,
	// tenant currency) — lets the FE render the Monthly Rent KPI from this one
	// endpoint instead of paginating every lease.
	TotalMonthlyRent int64 `json:"total_monthly_rent"`
}

// LeaseAmendmentRepository defines the interface for lease amendment data operations
type LeaseAmendmentRepository interface {
	Create(ctx context.Context, amendment *LeaseAmendment) error
	GetByID(ctx context.Context, id domain.ID) (*LeaseAmendment, error)
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*LeaseAmendment, error)
	Update(ctx context.Context, amendment *LeaseAmendment) error
	FindByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) ([]*LeaseAmendment, error)
	FindByStatus(ctx context.Context, status AmendmentStatus, tenantID domain.ID) ([]*LeaseAmendment, error)
	CountByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) (int64, error)
}

// LeaseTransferRepository defines the interface for lease transfer data operations
type LeaseTransferRepository interface {
	Create(ctx context.Context, transfer *LeaseTransfer) error
	GetByID(ctx context.Context, id domain.ID) (*LeaseTransfer, error)
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*LeaseTransfer, error)
	Update(ctx context.Context, transfer *LeaseTransfer) error
	FindByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) ([]*LeaseTransfer, error)
	FindByStatus(ctx context.Context, status TransferStatus, tenantID domain.ID) ([]*LeaseTransfer, error)
	FindByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*LeaseTransfer, error)
	CountByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) (int64, error)
}

// LeasePartyHistoryEventRepository defines the interface for party change audit trail
type LeasePartyHistoryEventRepository interface {
	Create(ctx context.Context, event *LeasePartyHistoryEvent) error
	FindByLeaseID(ctx context.Context, leaseID, tenantID domain.ID) ([]*LeasePartyHistoryEvent, error)
	FindByRenterID(ctx context.Context, renterID, tenantID domain.ID) ([]*LeasePartyHistoryEvent, error)
}

// LeaseListFilters contains optional filters for lease listing
// These are simpler than LeaseSearchCriteria and include text search
type LeaseListFilters struct {
	Status     *string    `json:"status,omitempty"`
	PropertyID *domain.ID `json:"property_id,omitempty"`
	RenterID   *domain.ID `json:"renter_id,omitempty"`
	RenterCode *string    `json:"renter_code,omitempty"`
	Search     *string    `json:"search,omitempty"` // Text search across lease number, property name/code, renter name/email
	SortBy     string     `json:"sort_by,omitempty"`
	SortOrder  string     `json:"sort_order,omitempty"` // "asc" or "desc"

	// ExpiringInDays filters to active leases whose end_date falls within
	// [today, today+N days] (both bounds inclusive, UTC midnight). Mirrors
	// FindExpiringLeases' bounded window so GET /leases?expiring_in_days=N
	// agrees with GET /leases/expiring?days=N.
	ExpiringInDays *int `json:"expiring_in_days,omitempty"`

	// NeedsAttention, when true, filters to leases that are either expiring
	// within the next 60 days (status='active') OR still in 'draft' — a single
	// OR'd predicate so GET /leases?needs_attention=true's count always matches
	// its list (the two used to be computed by different, disagreeing rules).
	NeedsAttention *bool `json:"needs_attention,omitempty"`
}

// RentPaymentRepository defines the interface for rent payment data operations
type RentPaymentRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, payment *RentPayment) error
	GetByID(ctx context.Context, id domain.ID) (*RentPayment, error)
	Update(ctx context.Context, payment *RentPayment) error
	Delete(ctx context.Context, id domain.ID) error

	// Tenant-aware queries
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*RentPayment, error)

	// Find payments by lease
	FindByLease(ctx context.Context, leaseID, tenantID domain.ID) ([]*RentPayment, error)
	FindByLeaseAndStatus(ctx context.Context, leaseID domain.ID, status PaymentStatus, tenantID domain.ID) ([]*RentPayment, error)
	// FindByLeaseAndDueDate returns an existing payment for the same lease + due date combination, used for duplicate detection.
	// Returns nil, nil when no duplicate is found.
	FindByLeaseAndDueDate(ctx context.Context, leaseID domain.ID, dueDate time.Time, tenantID domain.ID) (*RentPayment, error)
	// FindOpeningBalanceByLease returns the opening_balance payment for a lease if one exists, used to prevent duplicate opening balances.
	// Returns nil, nil when none is found.
	FindOpeningBalanceByLease(ctx context.Context, leaseID domain.ID, tenantID domain.ID) (*RentPayment, error)

	// FindFirstPaymentByLease returns the lease's first-payment row (the
	// onboarding deposit + prepaid + fees composite, payment_kind='first_payment')
	// if one exists. Returns nil, nil for legacy leases pre-Design A — callers
	// MUST treat nil as "gate is open" so existing leases stay activatable.
	// Design A activation gate (was LeaseFirstPaymentStatusProvider port).
	FindFirstPaymentByLease(ctx context.Context, leaseID, tenantID domain.ID) (*RentPayment, error)

	// FindRecurringByIndex returns the recurring rent payment row at the given
	// lease-relative period_index, filtered to rows whose paid currency matches
	// `currency` and whose status is in `statuses`. Used by RecurringPaymentMatcher
	// to find the "natural" target period for an incoming receipt. Returns nil,
	// nil if no row matches (caller decides bootstrap vs reject).
	//
	// `statuses` is the closed set of acceptable statuses; pass nil/empty to
	// allow any status. Common callsites pass {pending, partial} to find the
	// next bindable row, or {paid} to detect a duplicate-period conflict.
	FindRecurringByIndex(ctx context.Context, leaseID domain.ID, periodIndex int,
		currency string, statuses []PaymentStatus, tenantID domain.ID) (*RentPayment, error)

	// FindOldestUnpaidRecurring returns the lowest-period_index recurring row
	// that is still unpaid or partial, filtered to the given currency. Used by
	// the matcher's drift fallback (§9.4): when an incoming receipt's derived
	// period_index doesn't match an existing row, fall back to the oldest
	// unpaid same-currency row so renters' catch-up payments naturally apply
	// to the oldest debt first. Returns nil, nil if no such row exists.
	FindOldestUnpaidRecurring(ctx context.Context, leaseID domain.ID,
		currency string, tenantID domain.ID) (*RentPayment, error)

	// FindApplicationByReceiptID returns every application location that
	// carries the given receipt_id across the lease's rent_payments rows.
	// Empty result = "receipt not yet applied" — the matcher's idempotency
	// check. A 1-element result is a clean non-split application; a 2-element
	// result is a split overpayment (apply-to-next created two applications
	// on two different period rows with the same receipt_id).
	//
	// The query uses the GIN index on applications (jsonb_path_ops) for the
	// `@>` containment lookup — sub-millisecond even with thousands of
	// applications per lease.
	FindApplicationByReceiptID(ctx context.Context, leaseID domain.ID,
		receiptID string, tenantID domain.ID) ([]ApplicationLocation, error)

	// Payment status queries
	FindOverduePayments(ctx context.Context, tenantID domain.ID) ([]*RentPayment, error)
	FindPendingPayments(ctx context.Context, tenantID domain.ID) ([]*RentPayment, error)
	FindPaymentsDueInRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*RentPayment, error)

	// Financial analysis
	GetTotalCollected(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error)
	GetTotalOutstanding(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (domain.Money, error)
	GetCollectionRate(ctx context.Context, tenantID domain.ID, startDate, endDate time.Time) (float64, error)

	// Batch operations
	CreateMultiple(ctx context.Context, payments []*RentPayment) error
	UpdateMultiple(ctx context.Context, payments []*RentPayment) error

	// Search and pagination
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*RentPayment, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
	Search(ctx context.Context, criteria PaymentSearchCriteria) ([]*RentPayment, error)
	SearchCount(ctx context.Context, criteria PaymentSearchCriteria) (int64, error)

	// Payment summary for a specific lease over a date range (agency balance card).
	// leaseID and tenantID scope the query; from/to are inclusive due-date boundaries.
	GetLeasePaymentSummary(ctx context.Context, leaseID, tenantID domain.ID, from, to time.Time) (*LeasePaymentSummary, error)

	// UpdatePendingAmounts recalculates amount_due for pending and overdue payments
	// that have not yet received any payment (amount_paid = 0). Called after lease
	// rental conditions or base rent are modified. Best-effort: callers should log
	// but not fail on error.
	UpdatePendingAmounts(ctx context.Context, leaseID, tenantID domain.ID, newAmount domain.Money) error

	// FindByImportJobID returns every payment created by a specific import job,
	// with no pagination cap. Used by the ledger-posting drain so it doesn't
	// silently lose payments past the previous List(..., 10000) limit when
	// importing large legacy CSVs.
	FindByImportJobID(ctx context.Context, importJobID string, tenantID domain.ID) ([]*RentPayment, error)

	// FindByLedgerStatus returns every payment for the tenant with the given
	// ledger_status (e.g. "pending"). Used by the tenant-wide ledger drain in
	// PostPendingForTenant — same rationale as FindByImportJobID: no in-memory
	// pagination cap.
	FindByLedgerStatus(ctx context.Context, ledgerStatus string, tenantID domain.ID) ([]*RentPayment, error)
}

// ProspectRepository defines the interface for prospect data operations
type ProspectRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, prospect *Prospect) error
	GetByID(ctx context.Context, id domain.ID) (*Prospect, error)
	Update(ctx context.Context, prospect *Prospect) error
	Delete(ctx context.Context, id domain.ID) error
	Save(ctx context.Context, prospect *Prospect) error // Upsert operation

	// Tenant-aware queries (CRITICAL for multi-tenancy)
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*Prospect, error)

	// Find by contact info
	GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*Prospect, error)
	GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*Prospect, error)

	// Find by status
	FindByStatus(ctx context.Context, status ProspectStatus, tenantID domain.ID) ([]*Prospect, error)
	CountByStatus(ctx context.Context, status ProspectStatus, tenantID domain.ID) (int64, error)

	// Find by property interest
	FindByInterestedProperty(ctx context.Context, propertyID, tenantID domain.ID) ([]*Prospect, error)

	// Date-based queries
	FindByApplicationDateRange(ctx context.Context, startDate, endDate time.Time, tenantID domain.ID) ([]*Prospect, error)
	FindProspectsNeedingFollowUp(ctx context.Context, tenantID domain.ID) ([]*Prospect, error)

	// Search and filtering
	Search(ctx context.Context, criteria ProspectSearchCriteria) ([]*Prospect, error)

	// Pagination
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*Prospect, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
}

// VettingWorkflowRepository defines the interface for vetting workflow data operations
type VettingWorkflowRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, vetting *VettingWorkflow) error
	GetByID(ctx context.Context, id domain.ID) (*VettingWorkflow, error)
	Update(ctx context.Context, vetting *VettingWorkflow) error
	Save(ctx context.Context, vetting *VettingWorkflow) error // Upsert operation

	// Tenant-aware queries
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*VettingWorkflow, error)

	// Find by prospect
	GetByProspectID(ctx context.Context, prospectID, tenantID domain.ID) (*VettingWorkflow, error)
	FindByProspectID(ctx context.Context, prospectID, tenantID domain.ID) ([]*VettingWorkflow, error)

	// Find by status
	FindByStatus(ctx context.Context, status string, tenantID domain.ID) ([]*VettingWorkflow, error)
	FindPendingVetting(ctx context.Context, tenantID domain.ID) ([]*VettingWorkflow, error)
	FindCompletedVetting(ctx context.Context, tenantID domain.ID) ([]*VettingWorkflow, error)

	// Status updates
	UpdateStepStatus(ctx context.Context, id domain.ID, stepName, status string, data map[string]interface{}) error

	// Pagination
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*VettingWorkflow, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
}

// RenterActivationRepository defines the interface for renter activation data operations
type RenterActivationRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, activation *RenterActivation) error
	GetByID(ctx context.Context, id domain.ID) (*RenterActivation, error)
	Update(ctx context.Context, activation *RenterActivation) error
	Save(ctx context.Context, activation *RenterActivation) error // Upsert operation

	// Tenant-aware queries
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*RenterActivation, error)

	// Find by code (critical for activation flow)
	FindByCode(ctx context.Context, code string, tenantID domain.ID) (*RenterActivation, error)
	FindByCodeHash(ctx context.Context, codeHash string, tenantID domain.ID) (*RenterActivation, error)

	// Find by renter profile
	FindByRenterProfileID(ctx context.Context, renterProfileID, tenantID domain.ID) (*RenterActivation, error)

	// Find by status
	FindPendingActivations(ctx context.Context, tenantID domain.ID) ([]*RenterActivation, error)
	FindExpiredActivations(ctx context.Context, tenantID domain.ID) ([]*RenterActivation, error)

	// Status updates
	MarkAsActivated(ctx context.Context, id domain.ID, ipAddress, userAgent string) error
	MarkAsExpired(ctx context.Context, id domain.ID) error

	// Cleanup operations
	DeleteExpired(ctx context.Context, tenantID domain.ID) error

	// Pagination
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*RenterActivation, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
}

// RenterProfileRepository defines the interface for renter profile data operations
type RenterProfileRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, profile *RenterProfile) error
	GetByID(ctx context.Context, id domain.ID) (*RenterProfile, error)
	Update(ctx context.Context, profile *RenterProfile) error
	Delete(ctx context.Context, id domain.ID) error

	// Tenant-aware queries
	GetByIDWithTenant(ctx context.Context, id, tenantID domain.ID) (*RenterProfile, error)

	// GetByIDs batches GetByIDWithTenant over a SET of renter IDs in one
	// query, keyed by renter ID string. A renter absent from the result was
	// not found (same not-found semantics as GetByIDWithTenant, just
	// collapsed to "no entry" instead of a NotFoundError per ID). Used by
	// the renter-statements List() seam (N+1 fix) to resolve every active
	// lease's renter in one round trip.
	GetByIDs(ctx context.Context, tenantID domain.ID, ids []domain.ID) (map[string]*RenterProfile, error)

	// Find by user ID
	GetByUserID(ctx context.Context, userID, tenantID domain.ID) (*RenterProfile, error)

	// Find by verification status
	FindByVerificationStatus(ctx context.Context, status VerificationStatus, tenantID domain.ID) ([]*RenterProfile, error)
	FindPendingVerification(ctx context.Context, tenantID domain.ID) ([]*RenterProfile, error)
	FindVerified(ctx context.Context, tenantID domain.ID) ([]*RenterProfile, error)

	// Find by renter code
	GetByRenterCode(ctx context.Context, renterCode string, tenantID domain.ID) (*RenterProfile, error)
	RenterCodeExists(ctx context.Context, tenantID domain.ID, renterCode string) (bool, error)

	// Find by contact info
	GetByEmail(ctx context.Context, email string, tenantID domain.ID) (*RenterProfile, error)
	GetByPhone(ctx context.Context, phone string, tenantID domain.ID) (*RenterProfile, error)

	// Find by invitation token (for portal invitation flow)
	GetByInvitationToken(ctx context.Context, token string) (*RenterProfile, error)

	// LookupInvitationTenant returns the tenant_id and renter_id for a pending
	// invitation token. Uses a SECURITY DEFINER DB function to bypass RLS —
	// safe for public (unauthenticated) endpoints.
	LookupInvitationTenant(ctx context.Context, token string) (tenantID domain.ID, renterID domain.ID, err error)

	// Find by invitation status
	FindByInvitationStatus(ctx context.Context, status string, tenantID domain.ID) ([]*RenterProfile, error)

	// Search and filtering
	Search(ctx context.Context, criteria RenterSearchCriteria) ([]*RenterProfile, error)

	// Pagination
	List(ctx context.Context, tenantID domain.ID, offset, limit int) ([]*RenterProfile, error)
	ListWithFilters(ctx context.Context, tenantID domain.ID, filters *RenterListFilters, offset, limit int) ([]*RenterProfile, error)
	Count(ctx context.Context, tenantID domain.ID) (int64, error)
	CountWithFilters(ctx context.Context, tenantID domain.ID, filters *RenterListFilters) (int64, error)
}

// RenterListFilters defines optional filters for the renter list endpoint
type RenterListFilters struct {
	Search               string // text search across name, email, phone
	Status               string // active, former, inactive, etc.
	Type                 string // individual, company, association, government
	VerificationStatus   string // pending, verified, failed, etc.
	IDVerificationStatus string // pending, verified, rejected, expired
}

// Search criteria structures

// LeaseSearchCriteria defines search parameters for leases
type LeaseSearchCriteria struct {
	TenantID   domain.ID    `json:"tenant_id"`
	PropertyID *domain.ID   `json:"property_id,omitempty"`
	RenterID   *domain.ID   `json:"renter_id,omitempty"`
	LandlordID *domain.ID   `json:"landlord_id,omitempty"`
	Status     *LeaseStatus `json:"status,omitempty"`
	StartDate  *time.Time   `json:"start_date,omitempty"`
	EndDate    *time.Time   `json:"end_date,omitempty"`
	MinRent    *int64       `json:"min_rent,omitempty"`
	MaxRent    *int64       `json:"max_rent,omitempty"`
	Currency   string       `json:"currency,omitempty"`

	// Date range filters
	CreatedAfter  *time.Time `json:"created_after,omitempty"`
	CreatedBefore *time.Time `json:"created_before,omitempty"`

	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`

	// Sorting
	SortBy    string `json:"sort_by"`    // "created_at", "start_date", "monthly_rent"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// PaymentSearchCriteria defines search parameters for rent payments
type PaymentSearchCriteria struct {
	TenantID      domain.ID      `json:"tenant_id"`
	LeaseID       *domain.ID     `json:"lease_id,omitempty"`
	Status        *PaymentStatus `json:"status,omitempty"`
	DueDateFrom   *time.Time     `json:"due_date_from,omitempty"`
	DueDateTo     *time.Time     `json:"due_date_to,omitempty"`
	PaidDateFrom  *time.Time     `json:"paid_date_from,omitempty"`
	PaidDateTo    *time.Time     `json:"paid_date_to,omitempty"`
	MinAmount     *int64         `json:"min_amount,omitempty"`
	MaxAmount     *int64         `json:"max_amount,omitempty"`
	Currency      string         `json:"currency,omitempty"`
	PaymentMethod *string        `json:"payment_method,omitempty"`

	// Special filters
	OverdueOnly    bool  `json:"overdue_only"`
	LateFeeApplied *bool `json:"late_fee_applied,omitempty"`
	// ClearanceStatus filters by clearance state (pending, cleared, reversed).
	// When nil (the default) no clearance filter is applied — backwards-compatible.
	ClearanceStatus *ClearanceStatus `json:"clearance_status,omitempty"`

	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`

	// Sorting
	SortBy    string `json:"sort_by"`    // "due_date", "paid_date", "amount_due"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// ProspectSearchCriteria defines search parameters for prospects
type ProspectSearchCriteria struct {
	TenantID  domain.ID       `json:"tenant_id"`
	Status    *ProspectStatus `json:"status,omitempty"`
	Email     *string         `json:"email,omitempty"`
	Phone     *string         `json:"phone,omitempty"`
	FirstName *string         `json:"first_name,omitempty"`
	LastName  *string         `json:"last_name,omitempty"`
	Source    *string         `json:"source,omitempty"` // website, agent, referral, walk_in

	// Property interest filters
	InterestedPropertyID *domain.ID `json:"interested_property_id,omitempty"`

	// Budget filters
	MinBudget *int64 `json:"min_budget,omitempty"`
	MaxBudget *int64 `json:"max_budget,omitempty"`
	Currency  string `json:"currency,omitempty"`

	// Date filters
	CreatedAfter               *time.Time `json:"created_after,omitempty"`
	CreatedBefore              *time.Time `json:"created_before,omitempty"`
	ApplicationSubmittedAfter  *time.Time `json:"application_submitted_after,omitempty"`
	ApplicationSubmittedBefore *time.Time `json:"application_submitted_before,omitempty"`
	DesiredMoveDateFrom        *time.Time `json:"desired_move_date_from,omitempty"`
	DesiredMoveDateTo          *time.Time `json:"desired_move_date_to,omitempty"`

	// Search text (searches across name, email)
	SearchText *string `json:"search_text,omitempty"`

	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`

	// Sorting
	SortBy    string `json:"sort_by"`    // "created_at", "last_name", "status", "application_submitted_at"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// RenterSearchCriteria defines search parameters for renter profiles
type RenterSearchCriteria struct {
	TenantID           domain.ID           `json:"tenant_id"`
	VerificationStatus *VerificationStatus `json:"verification_status,omitempty"`
	Email              *string             `json:"email,omitempty"`
	Phone              *string             `json:"phone,omitempty"`
	FirstName          *string             `json:"first_name,omitempty"`
	LastName           *string             `json:"last_name,omitempty"`

	// Financial filters
	MinIncome *int64 `json:"min_income,omitempty"`
	MaxIncome *int64 `json:"max_income,omitempty"`
	Currency  string `json:"currency,omitempty"`

	// Background check filters
	BackgroundCheckStatus *string `json:"background_check_status,omitempty"`

	// Date filters
	CreatedAfter   *time.Time `json:"created_after,omitempty"`
	CreatedBefore  *time.Time `json:"created_before,omitempty"`
	VerifiedAfter  *time.Time `json:"verified_after,omitempty"`
	VerifiedBefore *time.Time `json:"verified_before,omitempty"`

	// Search text (searches across name, email)
	SearchText *string `json:"search_text,omitempty"`

	// Pagination
	Offset int `json:"offset"`
	Limit  int `json:"limit"`

	// Sorting
	SortBy    string `json:"sort_by"`    // "created_at", "last_name", "verification_status"
	SortOrder string `json:"sort_order"` // "asc", "desc"
}

// Aggregate repository interface for rental module
type RentalRepository interface {
	Leases() LeaseRepository
	RentPayments() RentPaymentRepository
	RenterProfiles() RenterProfileRepository
	Statistics() StatisticsRepository

	// Transaction support
	WithTransaction(ctx context.Context, fn func(context.Context) error) error
}

// Statistical and reporting interfaces

// LeaseStatistics provides lease-related statistics
type LeaseStatistics struct {
	TotalLeases       int64            `json:"total_leases"`
	ActiveLeases      int64            `json:"active_leases"`
	ExpiredLeases     int64            `json:"expired_leases"`
	TerminatedLeases  int64            `json:"terminated_leases"`
	LeasesByStatus    map[string]int64 `json:"leases_by_status"`
	AverageLeaseValue domain.Money     `json:"average_lease_value"`
	TotalRentalValue  domain.Money     `json:"total_rental_value"`
	OccupancyRate     float64          `json:"occupancy_rate"`
}

// PaymentStatistics provides payment-related statistics
type PaymentStatistics struct {
	TotalPayments      int64        `json:"total_payments"`
	PaidPayments       int64        `json:"paid_payments"`
	OverduePayments    int64        `json:"overdue_payments"`
	TotalCollected     domain.Money `json:"total_collected"`
	TotalOutstanding   domain.Money `json:"total_outstanding"`
	CollectionRate     float64      `json:"collection_rate"`
	AveragePaymentTime float64      `json:"average_payment_time_days"`
}

// TenantStatistics provides tenant-related statistics
type TenantStatistics struct {
	TotalTenants    int64            `json:"total_tenants"`
	VerifiedTenants int64            `json:"verified_tenants"`
	PendingTenants  int64            `json:"pending_tenants"`
	TenantsByStatus map[string]int64 `json:"tenants_by_status"`
	AverageIncome   *domain.Money    `json:"average_income,omitempty"`
}

// StatisticsRepository provides aggregate statistics
type StatisticsRepository interface {
	GetLeaseStatistics(ctx context.Context, tenantID domain.ID, dateRange *DateRange) (*LeaseStatistics, error)
	GetPaymentStatistics(ctx context.Context, tenantID domain.ID, dateRange *DateRange) (*PaymentStatistics, error)
	GetTenantStatistics(ctx context.Context, tenantID domain.ID) (*TenantStatistics, error)

	// Trend analysis
	GetLeasesTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
	GetPaymentsTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
}

// Helper types for statistics
type DateRange struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type TrendDataPoint struct {
	Date  time.Time `json:"date"`
	Value float64   `json:"value"`
	Count int64     `json:"count"`
	Label string    `json:"label"`
}
