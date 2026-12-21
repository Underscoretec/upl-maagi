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
	// EngagementID restricts to leases signed under one engagement.
	EngagementID *domain.ID `json:"engagement_id,omitempty"`
	RenterCode   *string    `json:"renter_code,omitempty"`
	Search       *string    `json:"search,omitempty"` // Text search across lease number, property name/code, renter name/email
	SortBy       string     `json:"sort_by,omitempty"`
	SortOrder    string     `json:"sort_order,omitempty"` // "asc" or "desc"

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
	GetTenantStatistics(ctx context.Context, tenantID domain.ID) (*TenantStatistics, error)

	// Trend analysis
	GetLeasesTrend(ctx context.Context, tenantID domain.ID, dateRange DateRange, groupBy string) ([]TrendDataPoint, error)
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
