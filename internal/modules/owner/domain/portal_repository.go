package domain

import (
	"context"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerPortalRepository defines the interface for owner portal data operations
type OwnerPortalRepository interface {
	// Renter Payment Status Operations
	CreatePaymentStatus(ctx context.Context, paymentStatus *RenterPaymentStatus) error
	GetPaymentStatusByID(ctx context.Context, tenantID, paymentStatusID domain.ID) (*RenterPaymentStatus, error)
	GetPaymentStatusesByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters PaymentStatusFilters) (*PaginatedPaymentStatuses, error)
	UpdatePaymentStatus(ctx context.Context, paymentStatus *RenterPaymentStatus) error
	DeletePaymentStatus(ctx context.Context, tenantID, paymentStatusID domain.ID) error
	GetOverduePayments(ctx context.Context, tenantID, ownerID domain.ID) ([]RenterPaymentStatus, error)

	// Legal Document Operations
	CreateLegalDocument(ctx context.Context, document *LegalDocument) error
	GetLegalDocumentByID(ctx context.Context, tenantID, documentID domain.ID) (*LegalDocument, error)
	GetLegalDocumentsByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters LegalDocumentFilters) (*PaginatedLegalDocuments, error)
	UpdateLegalDocument(ctx context.Context, document *LegalDocument) error
	DeleteLegalDocument(ctx context.Context, tenantID, documentID domain.ID) error
	SearchLegalDocuments(ctx context.Context, tenantID, ownerID domain.ID, searchQuery string) ([]LegalDocument, error)

	// Owner Message Operations
	CreateMessage(ctx context.Context, message *OwnerMessage) error
	GetMessageByID(ctx context.Context, tenantID, messageID domain.ID) (*OwnerMessage, error)
	GetMessagesByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters MessageFilters) (*PaginatedMessages, error)
	UpdateMessage(ctx context.Context, message *OwnerMessage) error
	DeleteMessage(ctx context.Context, tenantID, messageID domain.ID) error
	MarkMessageAsRead(ctx context.Context, tenantID, messageID domain.ID) error
	GetUnreadMessageCount(ctx context.Context, tenantID, ownerID domain.ID) (int64, error)
	GetMessageThread(ctx context.Context, tenantID, parentMessageID domain.ID) ([]OwnerMessage, error)

	// Owner Activity Operations
	CreateActivity(ctx context.Context, activity *OwnerActivity) error
	GetActivityByID(ctx context.Context, tenantID, activityID domain.ID) (*OwnerActivity, error)
	GetActivitiesByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters ActivityFilters) (*PaginatedActivities, error)
	DeleteActivity(ctx context.Context, tenantID, activityID domain.ID) error
	GetRecentActivities(ctx context.Context, tenantID, ownerID domain.ID, limit int) ([]OwnerActivity, error)
	GetUrgentActivities(ctx context.Context, tenantID, ownerID domain.ID) ([]OwnerActivity, error)

	// Home Dashboard Operation
	GetOwnerHomeDashboard(ctx context.Context, tenantID, ownerID domain.ID) (*OwnerHomeDashboard, error)

	// Property Operations
	GetOwnerProperties(ctx context.Context, tenantID, ownerID domain.ID, filters PropertyFilters) (*PaginatedProperties, error)

	// Financial Operations
	GetOwnerFinancialBalance(ctx context.Context, tenantID, ownerID domain.ID) (*OwnerFinancialBalance, error)
	GetOwnerFinancialSummary(ctx context.Context, tenantID, ownerID domain.ID, filters FinancialSummaryFilters) (*OwnerFinancialSummary, error)
	GetOwnerStatements(ctx context.Context, tenantID, ownerID domain.ID, filters PortalStatementFilters) (*PaginatedPortalStatements, error)
	// GetOwnerPaymentSchedule(ctx context.Context, tenantID, ownerID domain.ID) (*OwnerPaymentSchedule, error) // Skipped per requirement

	// Agreement Operations
	GetOwnerAgreements(ctx context.Context, tenantID, ownerID domain.ID, filters PortalAgreementFilters) (*PaginatedPortalAgreements, error)
	GetOwnerAgreementByID(ctx context.Context, tenantID, ownerID, agreementID domain.ID) (*OwnerAgreementDetail, error)

	// Engagement Operations
	// GetEngagementsByOwner returns the owner's engagements with the agency (rental, sales and tax;
	// drafts left out), newest first, optionally narrowed by type and status.
	GetEngagementsByOwner(ctx context.Context, tenantID, ownerID domain.ID, filter OwnerEngagementFilter) ([]OwnerEngagement, error)

	// Analytics Operations
	GetOwnerAnalytics(ctx context.Context, tenantID, ownerID domain.ID) (*OwnerAnalytics, error)

	// Maintenance Operations
	GetMaintenanceByOwner(ctx context.Context, tenantID, ownerID domain.ID, propertyID *domain.ID) ([]OwnerMaintenanceRequest, error)

	// Annual Statement Operations
	GetAnnualStatement(ctx context.Context, tenantID, ownerID domain.ID, year int) (*AnnualOwnerStatement, error)
}

// Filter types for owner portal entities

type PaymentStatusFilters struct {
	PropertyID    *domain.ID    `json:"property_id"`
	PaymentStatus PaymentStatus `json:"payment_status"`
	MonthYearFrom *time.Time    `json:"month_year_from"`
	MonthYearTo   *time.Time    `json:"month_year_to"`
	SortBy        string        `json:"sort_by"`
	SortOrder     string        `json:"sort_order"`
	Page          int           `json:"page"`
	Limit         int           `json:"limit"`
}

type LegalDocumentFilters struct {
	PropertyID   *domain.ID        `json:"property_id"`
	DocumentType LegalDocumentType `json:"document_type"`
	Tags         []string          `json:"tags"`
	UploadedFrom *time.Time        `json:"uploaded_from"`
	UploadedTo   *time.Time        `json:"uploaded_to"`
	SortBy       string            `json:"sort_by"`
	SortOrder    string            `json:"sort_order"`
	Page         int               `json:"page"`
	Limit        int               `json:"limit"`
}

type MessageFilters struct {
	SenderType MessageParticipantType `json:"sender_type"`
	Unread     *bool                  `json:"unread"`
	PropertyID *domain.ID             `json:"property_id"`
	DateFrom   *time.Time             `json:"date_from"`
	DateTo     *time.Time             `json:"date_to"`
	ParentID   *domain.ID             `json:"parent_id"` // Filter by thread
	SortBy     string                 `json:"sort_by"`
	SortOrder  string                 `json:"sort_order"`
	Page       int                    `json:"page"`
	Limit      int                    `json:"limit"`
}

type ActivityFilters struct {
	ActivityType ActivityType     `json:"activity_type"`
	Severity     ActivitySeverity `json:"severity"`
	PropertyID   *domain.ID       `json:"property_id"`
	DateFrom     *time.Time       `json:"date_from"`
	DateTo       *time.Time       `json:"date_to"`
	SortBy       string           `json:"sort_by"`
	SortOrder    string           `json:"sort_order"`
	Page         int              `json:"page"`
	Limit        int              `json:"limit"`
}

// Pagination result types

type PaginatedPaymentStatuses struct {
	PaymentStatuses []RenterPaymentStatus `json:"payment_statuses"`
	Total           int64                 `json:"total"`
	Page            int                   `json:"page"`
	Limit           int                   `json:"limit"`
	TotalPages      int                   `json:"total_pages"`
	HasNext         bool                  `json:"has_next"`
	HasPrevious     bool                  `json:"has_previous"`
}

type PaginatedLegalDocuments struct {
	Documents   []LegalDocument `json:"documents"`
	Total       int64           `json:"total"`
	Page        int             `json:"page"`
	Limit       int             `json:"limit"`
	TotalPages  int             `json:"total_pages"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}

type PaginatedMessages struct {
	Messages    []OwnerMessage `json:"messages"`
	Total       int64          `json:"total"`
	Page        int            `json:"page"`
	Limit       int            `json:"limit"`
	TotalPages  int            `json:"total_pages"`
	HasNext     bool           `json:"has_next"`
	HasPrevious bool           `json:"has_previous"`
}

type PaginatedActivities struct {
	Activities  []OwnerActivity `json:"activities"`
	Total       int64           `json:"total"`
	Page        int             `json:"page"`
	Limit       int             `json:"limit"`
	TotalPages  int             `json:"total_pages"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}

// OwnerHomeDashboard represents aggregated dashboard data for owner portal home
type OwnerHomeDashboard struct {
	OwnerProfile     OwnerProfileSummary `json:"owner_profile"`
	FinancialSummary FinancialSummary    `json:"financial_summary"`
	RecentActivities []OwnerActivity     `json:"recent_activities"`
	Alerts           DashboardAlerts     `json:"alerts"`
}

// OwnerProfileSummary contains basic owner information for dashboard
type OwnerProfileSummary struct {
	ID              domain.ID `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	TotalProperties int       `json:"total_properties"`
	Status          string    `json:"status"`
}

// FinancialSummary contains financial overview for dashboard
type FinancialSummary struct {
	CurrentBalance  MoneyAmount `json:"current_balance"`
	PendingPayments MoneyAmount `json:"pending_payments"`
	LastPaymentDate *time.Time  `json:"last_payment_date"`
	NextPaymentDate *time.Time  `json:"next_payment_date"`
}

// MoneyAmount represents a monetary value with currency
type MoneyAmount struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
}

// DashboardAlerts contains counts of items requiring attention
type DashboardAlerts struct {
	UnreadMessages     int `json:"unread_messages"`
	OverduePayments    int `json:"overdue_payments"`
	ExpiringAgreements int `json:"expiring_agreements"`
	PendingDocuments   int `json:"pending_documents"`
}

// OwnerProperty represents a property owned by an owner for the owner portal
type OwnerProperty struct {
	PropertyID          domain.ID         `json:"property_id"`
	Title               string            `json:"title"`
	Address             PropertyAddress   `json:"address"`
	PropertyType        string            `json:"property_type"`
	OwnershipPercentage float64           `json:"ownership_percentage"`
	Status              string            `json:"status"`
	CurrentLease        *CurrentLease     `json:"current_lease"`
	ManagementAgreement *AgreementSummary `json:"management_agreement"`
}

// PropertyAddress contains property location information
type PropertyAddress struct {
	Street     string `json:"street"`
	City       string `json:"city"`
	Region     string `json:"region"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}

// CurrentLease contains current tenant and lease information
type CurrentLease struct {
	TenantDisplayName string `json:"tenant_display_name"`
	// TenantSalutation is the renter's title code; empty for a company.
	TenantSalutation string      `json:"tenant_salutation,omitempty"`
	LeaseStartDate   time.Time   `json:"lease_start_date"`
	LeaseEndDate     time.Time   `json:"lease_end_date"`
	MonthlyRent      MoneyAmount `json:"monthly_rent"`
	PaymentStatus    string      `json:"payment_status"`
}

// AgreementSummary contains summary of management agreement
type AgreementSummary struct {
	ID              domain.ID `json:"id"`
	Status          string    `json:"status"`
	CommissionType  string    `json:"commission_type"`
	CommissionValue float64   `json:"commission_value"`
}

// PropertyFilters contains filtering options for properties
type PropertyFilters struct {
	Page   int
	Limit  int
	Status string // active, inactive, pending
}

// PaginatedProperties contains paginated property results
type PaginatedProperties struct {
	Properties  []OwnerProperty `json:"properties"`
	Total       int64           `json:"total"`
	Page        int             `json:"page"`
	Limit       int             `json:"limit"`
	TotalPages  int             `json:"total_pages"`
	HasNext     bool            `json:"has_next"`
	HasPrevious bool            `json:"has_previous"`
}

// ========== Financial Domain Structures ==========

// OwnerFinancialBalance represents the current financial position
type OwnerFinancialBalance struct {
	CurrentBalance   MoneyAmount `json:"current_balance"`
	PendingCredits   MoneyAmount `json:"pending_credits"`
	PendingDebits    MoneyAmount `json:"pending_debits"`
	ProjectedBalance MoneyAmount `json:"projected_balance"`
	LastUpdated      time.Time   `json:"last_updated"`
}

// OwnerFinancialSummary represents financial summary for a period
type OwnerFinancialSummary struct {
	Period          FinancialPeriod         `json:"period"`
	Income          FinancialIncomeSummary  `json:"income"`
	Expenses        FinancialExpenseSummary `json:"expenses"`
	NetIncome       MoneyAmount             `json:"net_income"`
	PropertiesCount int                     `json:"properties_count"`
}

// FinancialPeriod represents a time period
type FinancialPeriod struct {
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

// FinancialIncomeSummary represents income breakdown
type FinancialIncomeSummary struct {
	RentalIncome MoneyAmount `json:"rental_income"`
	OtherIncome  MoneyAmount `json:"other_income"`
	Total        MoneyAmount `json:"total"`
}

// FinancialExpenseSummary represents expense breakdown
type FinancialExpenseSummary struct {
	Maintenance    MoneyAmount `json:"maintenance"`
	ManagementFees MoneyAmount `json:"management_fees"`
	Taxes          MoneyAmount `json:"taxes"`
	Other          MoneyAmount `json:"other"`
	Total          MoneyAmount `json:"total"`
}

// OwnerStatementSummary represents a summary of an owner statement
type OwnerStatementSummary struct {
	ID              domain.ID   `json:"id"`
	StatementNumber string      `json:"statement_number"`
	PeriodMonth     int         `json:"period_month"`
	PeriodYear      int         `json:"period_year"`
	PeriodStartDate time.Time   `json:"period_start_date"`
	PeriodEndDate   time.Time   `json:"period_end_date"`
	GrossIncome     MoneyAmount `json:"gross_income"`
	TotalExpenses   MoneyAmount `json:"total_expenses"`
	NetAmount       MoneyAmount `json:"net_amount"`
	AmountDue       MoneyAmount `json:"amount_due"`
	Status          string      `json:"status"`
	IssuedDate      time.Time   `json:"issued_date"`
	DueDate         time.Time   `json:"due_date"`
	PaidDate        *time.Time  `json:"paid_date,omitempty"`
}

// PortalStatementFilters contains filtering options for owner portal statements
type PortalStatementFilters struct {
	Year   int
	Month  int
	Status string // draft, finalized, sent, paid
	Page   int
	Limit  int
}

// PaginatedPortalStatements contains paginated owner portal statement results
type PaginatedPortalStatements struct {
	Statements  []OwnerStatementSummary `json:"statements"`
	Total       int64                   `json:"total"`
	Page        int                     `json:"page"`
	Limit       int                     `json:"limit"`
	TotalPages  int                     `json:"total_pages"`
	HasNext     bool                    `json:"has_next"`
	HasPrevious bool                    `json:"has_previous"`
}

// OwnerPaymentSchedule represents the payment schedule for an owner
type OwnerPaymentSchedule struct {
	ScheduleType     string              `json:"schedule_type"` // monthly, quarterly, annually
	PaymentDay       int                 `json:"payment_day"`
	PaymentMethod    string              `json:"payment_method"` // bank_transfer, mobile_money, etc
	BankAccount      *BankAccountSummary `json:"bank_account,omitempty"`
	UpcomingPayments []UpcomingPayment   `json:"upcoming_payments"`
}

// BankAccountSummary contains masked bank account information
type BankAccountSummary struct {
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"` // Masked: ****1234
	AccountHolder string `json:"account_holder"`
}

// UpcomingPayment represents a scheduled payment
type UpcomingPayment struct {
	PaymentDate     time.Time   `json:"payment_date"`
	EstimatedAmount MoneyAmount `json:"estimated_amount"`
	Status          string      `json:"status"` // scheduled, pending, completed
}

// FinancialSummaryFilters contains filtering options for financial summary
type FinancialSummaryFilters struct {
	StartDate time.Time
	EndDate   time.Time
	Period    string // month, quarter, year
}

// ========== Agreement Domain Structures ==========

// OwnerAgreementDetail represents detailed information about a management agreement
type OwnerAgreementDetail struct {
	ID                 domain.ID           `json:"id"`
	AgreementType      string              `json:"agreement_type"` // management, lease, etc.
	Status             string              `json:"status"`         // active, pending, expired, terminated
	StartDate          time.Time           `json:"start_date"`
	EndDate            *time.Time          `json:"end_date,omitempty"`
	SignedDate         *time.Time          `json:"signed_date,omitempty"`
	ManagementFeeType  string              `json:"management_fee_type"` // percentage, fixed
	ManagementFeeValue float64             `json:"management_fee_value"`
	Properties         []AgreementProperty `json:"properties"`
	Terms              AgreementTerms      `json:"terms"`
	RenewalInfo        *RenewalInfo        `json:"renewal_info,omitempty"`
	DocumentURL        string              `json:"document_url,omitempty"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
}

// AgreementProperty contains basic property information for agreements
type AgreementProperty struct {
	PropertyID domain.ID `json:"property_id"`
	Title      string    `json:"title"`
	Address    string    `json:"address"`
}

// AgreementTerms contains key terms of the agreement
type AgreementTerms struct {
	PaymentTerms           string   `json:"payment_terms"` // monthly, quarterly, annually
	NoticePeriodDays       int      `json:"notice_period_days"`
	AutoRenewal            bool     `json:"auto_renewal"`
	ResponsibilitiesOwner  []string `json:"responsibilities_owner"`
	ResponsibilitiesAgency []string `json:"responsibilities_agency"`
}

// RenewalInfo contains information about agreement renewal
type RenewalInfo struct {
	CanRenew           bool       `json:"can_renew"`
	RenewalDeadline    *time.Time `json:"renewal_deadline,omitempty"`
	ProposedNewEndDate *time.Time `json:"proposed_new_end_date,omitempty"`
	ExpiresInDays      int        `json:"expires_in_days"`
}

// PortalAgreementFilters contains filtering options for agreements
type PortalAgreementFilters struct {
	Status     string // active, pending, expired, terminated
	PropertyID *domain.ID
	Page       int
	Limit      int
}

// PaginatedPortalAgreements contains paginated agreement results
type PaginatedPortalAgreements struct {
	Agreements  []OwnerAgreementDetail `json:"agreements"`
	Total       int64                  `json:"total"`
	Page        int                    `json:"page"`
	Limit       int                    `json:"limit"`
	TotalPages  int                    `json:"total_pages"`
	HasNext     bool                   `json:"has_next"`
	HasPrevious bool                   `json:"has_previous"`
}

// ========== Annual Statement Domain Types ==========

// AnnualOwnerStatement is the top-level structure for the annual owner account report.
// It mirrors the traditional "Relevé de Compte Annuel" used by real estate agencies and
// adds property grouping, KPIs, and live data from the database.
// JSON field names use camelCase to match the frontend TypeScript types directly.
type AnnualOwnerStatement struct {
	Year        int       `json:"year"`
	GeneratedAt time.Time `json:"generatedAt"`
	Currency    string    `json:"currency"`

	Owner struct {
		Code string `json:"code"`
		Name string `json:"name"`
		// Salutation is the owner's title code; empty for a company.
		Salutation string `json:"salutation,omitempty"`
		City       string `json:"city"`
		Commune    string `json:"commune"`
		Quarter    string `json:"quarter"`
	} `json:"owner"`

	Properties []PropertyStatement `json:"properties"`

	ArrearsRecovered []ArrearsRecoveredRow `json:"arrearsRecovered"`

	Collections   MonthlyTotals     `json:"collections"`   // Grand total of all collections per month
	Expenses      []ExpenseCategory `json:"expenses"`      // Itemised expense categories
	ExpenseTotals MonthlyTotals     `json:"expenseTotals"` // Month-by-month sum of all expenses

	BalanceToRemit     MonthlyTotals `json:"balanceToRemit"`     // Collections − Expenses per month
	CumulativeRemitted float64       `json:"cumulativeRemitted"` // Already paid to owner
	OutstandingBalance float64       `json:"outstandingBalance"` // Still owed to owner

	KPIs StatementKPIs `json:"kpis"`
}

// PropertyStatement groups all tenant rows and subtotals for a single property.
type PropertyStatement struct {
	PropertyID   domain.ID     `json:"propertyId"`
	PropertyName string        `json:"propertyName"`
	Tenants      []TenantRow   `json:"tenants"`
	Subtotal     MonthlyTotals `json:"subtotal"`
}

// TenantRow holds one row of the collections grid for a single tenant/unit.
// The Months array has exactly 12 entries (Jan=0 ... Dec=11).
// A nil entry means no payment was due (e.g. lease started later in the year or unit vacant).
type TenantRow struct {
	TenantName string `json:"tenantName"`
	// TenantSalutation is the renter's title code; empty for a company.
	TenantSalutation string       `json:"tenantSalutation,omitempty"`
	MonthlyRent      float64      `json:"monthlyRent"`
	Deposit          float64      `json:"deposit"`
	Arrears          float64      `json:"arrears"` // Carried forward from the prior year
	Months           [12]*float64 `json:"months"`  // Pointer allows null vs zero distinction
	Total            float64      `json:"total"`
	IsVacant         bool         `json:"isVacant"`
}

// ArrearsRecoveredRow represents a recovered arrears payment in a specific month.
type ArrearsRecoveredRow struct {
	TenantName string `json:"tenantName"`
	// TenantSalutation is the renter's title code; empty for a company.
	TenantSalutation string  `json:"tenantSalutation,omitempty"`
	OriginPeriod     string  `json:"originPeriod"`   // e.g. "2024"
	RecoveredMonth   int     `json:"recoveredMonth"` // 1-12
	Amount           float64 `json:"amount"`
}

// MonthlyTotals holds an array of 12 monthly values and an annual total.
type MonthlyTotals struct {
	Months [12]float64 `json:"months"`
	Total  float64     `json:"total"`
}

// ExpenseCategory represents one line of the expense grid.
type ExpenseCategory struct {
	Label   string          `json:"label"`
	Months  [12]float64     `json:"months"`
	Total   float64         `json:"total"`
	Details []ExpenseDetail `json:"details,omitempty"` // Expandable sub-items
}

// ExpenseDetail is a single expense line item within a category.
type ExpenseDetail struct {
	Date        string  `json:"date"`
	Description string  `json:"description"`
	Amount      float64 `json:"amount"`
}

// StatementKPIs contains computed performance indicators for the annual statement.
type StatementKPIs struct {
	RecoveryRate      float64 `json:"recoveryRate"`      // % of expected rent actually collected
	NetYield          float64 `json:"netYield"`          // (collections - expenses) / expected rent
	BestMonth         int     `json:"bestMonth"`         // 1-12 index with highest collection
	DelinquentTenants int     `json:"delinquentTenants"` // Tenants with > 1 month arrears
	TotalTenants      int     `json:"totalTenants"`
	OccupancyRate     float64 `json:"occupancyRate"` // Occupied units / total units
}

// ========== Engagement Domain Structures ==========

// OwnerEngagementType describes the kind of engagement between an owner and the agency.
type OwnerEngagementType string

const (
	OwnerEngagementTypeManagement OwnerEngagementType = "management" // Full property management agreement
	OwnerEngagementTypeRental     OwnerEngagementType = "rental"     // Rental-only agreement
	OwnerEngagementTypeAdvisory   OwnerEngagementType = "advisory"   // Advisory / consulting agreement
	OwnerEngagementTypeSales      OwnerEngagementType = "sales"      // Sale of a property
	OwnerEngagementTypeTax        OwnerEngagementType = "tax"        // Property tax management
)

// OwnerEngagement is a lightweight view of an owner's business engagement with the agency.
// It is derived from management agreement data and surfaces the fields most relevant
// to the owner portal home and engagement list screens.
// OwnerEngagementFilter narrows the owner's engagements; empty fields do not filter.
type OwnerEngagementFilter struct {
	Type   string // rental, sales or tax
	Status string // scheduled, active, paused or closed
}

type OwnerEngagement struct {
	ID              domain.ID           `json:"id"`
	EngagementType  OwnerEngagementType `json:"engagement_type"`
	Status          string              `json:"status"`
	StartDate       time.Time           `json:"start_date"`
	EndDate         *time.Time          `json:"end_date,omitempty"`
	FeeType         string              `json:"fee_type"`
	FeeValue        float64             `json:"fee_value"`
	PropertiesCount int                 `json:"properties_count"`
	PropertyID      *domain.ID          `json:"property_id,omitempty"`
	PropertyTitle   string              `json:"property_title,omitempty"`
	Reference       string              `json:"reference,omitempty"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

// ========== Analytics Domain Structures ==========

// MonthlyDataPoint represents a single data point in a monthly trend series.
type MonthlyDataPoint struct {
	Month string  `json:"month"` // "2025-01", "2025-02", etc.
	Value float64 `json:"value"`
}

// OwnerAnalytics contains revenue and occupancy trend data for the owner portal
// and the agency-facing owner analytics endpoint.
type OwnerAnalytics struct {
	RevenueTrend    []MonthlyDataPoint `json:"revenue_trend"`
	OccupancyTrend  []MonthlyDataPoint `json:"occupancy_trend"`
	TotalProperties int                `json:"total_properties"`
	TotalUnits      int                `json:"total_units"`
	OccupiedUnits   int                `json:"occupied_units"`
	AvailableUnits  int                `json:"available_units"`
	OccupancyRate   float64            `json:"occupancy_rate"`
	MonthlyRevenue  float64            `json:"monthly_revenue"`
	CollectionRate  float64            `json:"collection_rate"`
	// Property breakdown (populated for agency analytics)
	ActiveProperties int    `json:"active_properties"`
	TotalValue       int64  `json:"total_value"`
	ForRentCount     int    `json:"for_rent_count"`
	ForSaleCount     int    `json:"for_sale_count"`
	Currency         string `json:"currency"`
}

// ========== Maintenance Domain Structures ==========

// OwnerMaintenanceRequest is a flattened view of a maintenance request scoped to an owner.
type OwnerMaintenanceRequest struct {
	ID            domain.ID `json:"id"`
	PropertyID    domain.ID `json:"property_id"`
	PropertyName  string    `json:"property_name"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Status        string    `json:"status"`
	Priority      string    `json:"priority"`
	Category      string    `json:"category"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	EstimatedCost float64   `json:"estimated_cost"`
	ActualCost    float64   `json:"actual_cost"`
}
