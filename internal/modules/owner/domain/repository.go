package domain

import (
	"context"
	"errors"
	"time"

	"maagi/internal/shared/domain"
)

// OwnerRepository defines the interface for owner data operations
type OwnerRepository interface {
	// Owner CRUD operations
	Create(ctx context.Context, owner *Owner) error
	GetByID(ctx context.Context, tenantID, ownerID domain.ID) (*Owner, error)
	GetByUserID(ctx context.Context, tenantID, userID domain.ID) (*Owner, error)
	GetByEmail(ctx context.Context, tenantID domain.ID, email string) (*Owner, error)
	GetByPhone(ctx context.Context, tenantID domain.ID, phone string) (*Owner, error)
	GetByEmailOrOriginalEmail(ctx context.Context, tenantID domain.ID, email string) (*Owner, error)
	GetByOwnerCode(ctx context.Context, tenantID domain.ID, ownerCode string) (*Owner, error)
	OwnerCodeExists(ctx context.Context, tenantID domain.ID, ownerCode string) (bool, error)
	Update(ctx context.Context, owner *Owner) error
	Delete(ctx context.Context, tenantID, ownerID domain.ID) error
	List(ctx context.Context, tenantID domain.ID, filters OwnerFilters) (*PaginatedOwners, error)

	// Bank account operations
	CreateBankAccount(ctx context.Context, bankAccount *BankAccount) error
	UpdateBankAccount(ctx context.Context, bankAccount *BankAccount) error
	DeleteBankAccount(ctx context.Context, tenantID, accountID domain.ID) error
	GetBankAccounts(ctx context.Context, tenantID, ownerID domain.ID) ([]BankAccount, error)
	SetPrimaryBankAccount(ctx context.Context, tenantID, ownerID, accountID domain.ID) error

	// Property ownership operations
	CreatePropertyOwnership(ctx context.Context, propertyOwner *PropertyOwner) error
	UpdatePropertyOwnership(ctx context.Context, propertyOwner *PropertyOwner) error
	DeletePropertyOwnership(ctx context.Context, tenantID, propertyOwnershipID domain.ID) error
	GetPropertyOwnerships(ctx context.Context, tenantID, ownerID domain.ID) ([]PropertyOwner, error)
	GetOwnersByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]Owner, error)

	// Insurance operations
	CreateInsurance(ctx context.Context, insurance *Insurance) error
	UpdateInsurance(ctx context.Context, insurance *Insurance) error
	DeleteInsurance(ctx context.Context, tenantID, insuranceID domain.ID) error
	GetInsurances(ctx context.Context, tenantID, ownerID domain.ID) ([]Insurance, error)
	GetExpiringInsurances(ctx context.Context, tenantID domain.ID, days int) ([]Insurance, error)

	// Document operations
	CreateDocument(ctx context.Context, document *Document) error
	UpdateDocument(ctx context.Context, document *Document) error
	DeleteDocument(ctx context.Context, tenantID, documentID domain.ID) error
	GetDocuments(ctx context.Context, tenantID, ownerID domain.ID, documentType string) ([]Document, error)
	GetExpiringDocuments(ctx context.Context, tenantID domain.ID, days int) ([]Document, error)

	// LinkUserByEmail backfills owner.user_id when a tenant membership is created
	// for an email that already matches an owner record in that tenant.
	// Returns the number of rows updated (0 or 1 — email + tenant uniqueness assumed).
	// No-op when there's no owner with that email, or when user_id is already set.
	LinkUserByEmail(ctx context.Context, tenantID, userID domain.ID, email string) (int, error)
}

// FinancialRepository defines the interface for financial statement operations
type FinancialRepository interface {
	// Owner Statements
	CreateStatement(ctx context.Context, statement *OwnerStatement) error
	GetStatementByID(ctx context.Context, tenantID, statementID domain.ID) (*OwnerStatement, error)
	GetStatementsByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters StatementFilters) (*PaginatedStatements, error)
	// GetStatementsByTenant mirrors GetStatementsByOwner but lists across the whole
	// tenant (no owner_id predicate). Backs the shared read-only statements.Source
	// seam's tenant-wide listing (statements.Filter with no PartyID).
	GetStatementsByTenant(ctx context.Context, tenantID domain.ID, filters StatementFilters) (*PaginatedStatements, error)
	UpdateStatement(ctx context.Context, statement *OwnerStatement) error
	UpdateStatementDocumentPath(ctx context.Context, statementID domain.ID, documentPath string) error
	DeleteStatement(ctx context.Context, tenantID, ownerID, statementID domain.ID) error
	GetStatementsByPeriod(ctx context.Context, tenantID domain.ID, period StatementPeriod) ([]OwnerStatement, error)

	// Rental Income
	CreateRentalIncome(ctx context.Context, income *OwnerRentalIncome) error
	GetRentalIncomes(ctx context.Context, tenantID, statementID domain.ID) ([]OwnerRentalIncome, error)
	GetRentalIncomesByPeriod(ctx context.Context, tenantID, ownerID domain.ID, startDate, endDate time.Time) ([]OwnerRentalIncome, error)

	// Expenses
	CreateExpense(ctx context.Context, expense *OwnerExpense) error
	GetExpenses(ctx context.Context, tenantID, statementID domain.ID) ([]OwnerExpense, error)
	GetExpensesByPeriod(ctx context.Context, tenantID, ownerID domain.ID, startDate, endDate time.Time) ([]OwnerExpense, error)
	ApproveExpense(ctx context.Context, tenantID, expenseID, approvedBy domain.ID) error

	// Adjustments
	CreateAdjustment(ctx context.Context, adjustment *OwnerAdjustment) error
	GetAdjustments(ctx context.Context, tenantID, statementID domain.ID) ([]OwnerAdjustment, error)
	GetAdjustmentsByPeriod(ctx context.Context, tenantID, ownerID domain.ID, startDate, endDate time.Time) ([]OwnerAdjustment, error)
	ApproveAdjustment(ctx context.Context, tenantID, adjustmentID, approvedBy domain.ID) error

	// Payment Schedules
	CreatePaymentSchedule(ctx context.Context, schedule *PaymentSchedule) error
	GetPaymentSchedule(ctx context.Context, tenantID, ownerID domain.ID) (*PaymentSchedule, error)
	UpdatePaymentSchedule(ctx context.Context, schedule *PaymentSchedule) error
	GetSchedulesDueForExecution(ctx context.Context, tenantID domain.ID, executionDate time.Time) ([]PaymentSchedule, error)

	// Financial operations
	GetOwnerBalance(ctx context.Context, tenantID, ownerID domain.ID) (*OwnerBalance, error)
	GetPendingStatements(ctx context.Context, tenantID domain.ID) ([]OwnerStatement, error)
	ProcessPaymentBatch(ctx context.Context, tenantID domain.ID, paymentBatch *PaymentBatch) error

	// FindIssuedStatementForLeasePayment returns the ID of the first issued,
	// sent, viewed, or finalized owner statement whose period covers paidDate
	// for the given leaseID. Returns nil, nil when no such statement exists
	// (payment was not included in any published statement).
	// Used by PaymentService.Reverse to decide whether to supersede a statement.
	FindIssuedStatementForLeasePayment(ctx context.Context, tenantID, leaseID domain.ID, paidDate time.Time) (*domain.ID, error)
}

// CommunicationRepository defines the interface for communication operations
type CommunicationRepository interface {
	Create(ctx context.Context, communication *Communication) error
	GetByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters CommunicationFilters) (*PaginatedCommunications, error)
	Update(ctx context.Context, communication *Communication) error
	Delete(ctx context.Context, tenantID, communicationID domain.ID) error
	MarkAsRead(ctx context.Context, tenantID, communicationID domain.ID) error
}

// AgreementRepository defines the interface for management agreement operations
// ErrNotSupported marks an OwnerRepository method whose legacy storage was
// retired (owner GORM-exit): the owner-scoped bank-account path
// (financial.bank_accounts has no owner_id — superseded by owner_financial_accounts)
// and the insurance/document paths (owner.insurances / owner.documents tables were
// never created). These methods erroring at runtime with swallowed errors was the
// pre-exit behavior; returning this typed error is the honest equivalent.
var ErrNotSupported = errors.New("owner: operation not supported (legacy storage retired)")

type AgreementRepository interface {
	// Agreement CRUD operations
	Create(ctx context.Context, agreement *ManagementAgreement) error
	GetByID(ctx context.Context, tenantID, agreementID domain.ID) (*ManagementAgreement, error)
	GetByNumber(ctx context.Context, tenantID domain.ID, agreementNumber string) (*ManagementAgreement, error)
	Update(ctx context.Context, agreement *ManagementAgreement) error
	Delete(ctx context.Context, tenantID, agreementID domain.ID) error
	List(ctx context.Context, tenantID domain.ID, filters AgreementFilters) (*PaginatedAgreements, error)

	// Agreement by owner
	GetByOwner(ctx context.Context, tenantID, ownerID domain.ID, filters AgreementFilters) (*PaginatedAgreements, error)
	GetActiveByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]ManagementAgreement, error)

	// Agreement lifecycle
	GetExpiringAgreements(ctx context.Context, tenantID domain.ID, days int) ([]ManagementAgreement, error)
	GetPendingSignature(ctx context.Context, tenantID domain.ID) ([]ManagementAgreement, error)
	GetByProperty(ctx context.Context, tenantID, propertyID domain.ID) ([]ManagementAgreement, error)

	// Amendment operations
	CreateAmendment(ctx context.Context, amendment *AgreementAmendment) error
	GetAmendments(ctx context.Context, tenantID, agreementID domain.ID) ([]AgreementAmendment, error)
	UpdateAmendment(ctx context.Context, amendment *AgreementAmendment) error

	// Template operations
	CreateTemplate(ctx context.Context, template *AgreementTemplate) error
	GetTemplates(ctx context.Context, tenantID domain.ID, templateType AgreementType) ([]AgreementTemplate, error)
	GetDefaultTemplate(ctx context.Context, tenantID domain.ID, templateType AgreementType) (*AgreementTemplate, error)
	UpdateTemplate(ctx context.Context, template *AgreementTemplate) error

	// Notification operations
	CreateNotification(ctx context.Context, notification *AgreementNotification) error
	GetPendingNotifications(ctx context.Context, tenantID domain.ID) ([]AgreementNotification, error)
	UpdateNotification(ctx context.Context, notification *AgreementNotification) error

	// Metrics operations
	CreateMetrics(ctx context.Context, metrics *AgreementMetrics) error
	GetMetrics(ctx context.Context, tenantID, agreementID domain.ID, period string) ([]AgreementMetrics, error)
	UpdateMetrics(ctx context.Context, metrics *AgreementMetrics) error
}

// OwnerGroupRepository defines the interface for owner group operations
type OwnerGroupRepository interface {
	Create(ctx context.Context, group *OwnerGroup) error
	GetByID(ctx context.Context, tenantID, groupID domain.ID) (*OwnerGroup, error)
	Update(ctx context.Context, group *OwnerGroup) error
	Delete(ctx context.Context, tenantID, groupID domain.ID) error
	List(ctx context.Context, tenantID domain.ID, filters OwnerGroupFilters) (*PaginatedOwnerGroups, error)

	// Member operations
	AddMember(ctx context.Context, member *OwnerGroupMember) error
	RemoveMember(ctx context.Context, groupID, ownerID domain.ID) error
	GetMembers(ctx context.Context, groupID domain.ID) ([]OwnerGroupMember, error)
	GetGroupsByOwner(ctx context.Context, tenantID, ownerID domain.ID) ([]OwnerGroup, error)
}

// AuditRepository defines the interface for audit log operations
type AuditRepository interface {
	LogAction(ctx context.Context, log *AuditLog) error
	GetAuditLogs(ctx context.Context, tenantID domain.ID, filters AuditFilters) (*PaginatedAuditLogs, error)
	GetOwnerAuditLogs(ctx context.Context, tenantID, ownerID domain.ID, filters AuditFilters) (*PaginatedAuditLogs, error)
}

// Filter and pagination types
// OwnerStatsRow is the number of owners with one status and owner type: Current
// now, Previous among those who already existed before the cut-off.
type OwnerStatsRow struct {
	Status    string
	OwnerType string
	Current   int64
	Previous  int64
}

// OwnerStatsReader is implemented by repositories that can count owners by status
// and type (optional capability of OwnerRepository).
type OwnerStatsReader interface {
	// OwnerStatsRows counts the tenant's owners (deleted ones left out) by status
	// and owner type; Previous counts those created before cutoff.
	OwnerStatsRows(ctx context.Context, tenantID domain.ID, cutoff time.Time) ([]OwnerStatsRow, error)
}

type OwnerFilters struct {
	Search               string     `json:"search"`
	OwnerType            OwnerType  `json:"owner_type"`
	Status               string     `json:"status"`
	VerificationStatus   string     `json:"verification_status"`
	IDVerificationStatus string     `json:"id_verification_status"`
	City                 string     `json:"city"`
	Country              string     `json:"country"`
	CreatedAfter         *time.Time `json:"created_after"`
	CreatedBefore        *time.Time `json:"created_before"`
	SortBy               string     `json:"sort_by"`
	SortOrder            string     `json:"sort_order"`
	Page                 int        `json:"page"`
	Limit                int        `json:"limit"`

	// Owner directory filters (owner and renter onboarding redesign §3.8).
	// Categories keeps owners of any of these categories (owner types).
	Categories []string `json:"categories,omitempty"`
	// HasProperties keeps owners with (true) or without (false) an active property.
	HasProperties *bool `json:"has_properties,omitempty"`
	// ContactState keeps owners whose primary contact is "assigned" or "missing" (no active primary contact
	// or legal representative); ContactName keeps owners whose representatives' names contain it.
	ContactState string `json:"contact_state,omitempty"`
	ContactName  string `json:"contact_name,omitempty"`
	// HasIdentityDocuments keeps owners with (true) or without (false) a national ID or passport.
	HasIdentityDocuments *bool `json:"has_identity_documents,omitempty"`
	// IncludeIDs: each set must contain the owner; ExcludeIDs: no set may contain it (owner id sets from
	// other modules: engagements, tax profiles, payout accounts).
	IncludeIDs [][]domain.ID `json:"-"`
	ExcludeIDs [][]domain.ID `json:"-"`
}

// OwnerSummary counts the agency's whole owner portfolio (not a filtered list): all, active, inactive and
// per category.
type OwnerSummary struct {
	Total      int64            `json:"total"`
	Active     int64            `json:"active"`
	Inactive   int64            `json:"inactive"`
	ByCategory map[string]int64 `json:"by_category"`
}

// OwnerDirectoryRepository reads the portfolio counts of the owner directory.
type OwnerDirectoryRepository interface {
	Summary(ctx context.Context, tenantID domain.ID) (*OwnerSummary, error)
}

// PrimaryContact is who an owner's routine communications go to: the primary contact role, else the
// primary legal representative.
type PrimaryContact struct {
	Salutation string `json:"salutation,omitempty"`
	FullName   string `json:"full_name"`
	Phone      string `json:"phone,omitempty"`
	Role       string `json:"role"`
}

type StatementFilters struct {
	StatementType string `json:"statement_type"`
	PaymentStatus string `json:"payment_status"`
	// ExcludePaymentStatuses lists statuses to exclude from results.
	// Used by the owner-portal listing to hide drafts when no explicit status is requested.
	ExcludePaymentStatuses []string   `json:"exclude_payment_statuses,omitempty"`
	PeriodStart            *time.Time `json:"period_start"`
	PeriodEnd              *time.Time `json:"period_end"`
	MinAmount              *float64   `json:"min_amount"`
	MaxAmount              *float64   `json:"max_amount"`
	Currency               string     `json:"currency"` // currency for amount filter conversion (default: tenant currency)
	SortBy                 string     `json:"sort_by"`
	SortOrder              string     `json:"sort_order"`
	Page                   int        `json:"page"`
	Limit                  int        `json:"limit"`
}

type CommunicationFilters struct {
	CommunicationType string     `json:"communication_type"`
	Direction         string     `json:"direction"`
	Status            string     `json:"status"`
	DateFrom          *time.Time `json:"date_from"`
	DateTo            *time.Time `json:"date_to"`
	SortBy            string     `json:"sort_by"`
	SortOrder         string     `json:"sort_order"`
	Page              int        `json:"page"`
	Limit             int        `json:"limit"`
}

type AgreementFilters struct {
	AgreementType  AgreementType   `json:"agreement_type"`
	Status         AgreementStatus `json:"status"`
	OwnerID        *domain.ID      `json:"owner_id"`
	PropertyID     *domain.ID      `json:"property_id"`
	StartDateFrom  *time.Time      `json:"start_date_from"`
	StartDateTo    *time.Time      `json:"start_date_to"`
	EndDateFrom    *time.Time      `json:"end_date_from"`
	EndDateTo      *time.Time      `json:"end_date_to"`
	SignedOnly     *bool           `json:"signed_only"`
	ExpiringInDays *int            `json:"expiring_in_days"`
	Search         string          `json:"search"`
	SortBy         string          `json:"sort_by"`
	SortOrder      string          `json:"sort_order"`
	Page           int             `json:"page"`
	Limit          int             `json:"limit"`
}

type AuditFilters struct {
	Action      string     `json:"action"`
	EntityType  string     `json:"entity_type"`
	EntityID    *domain.ID `json:"entity_id"`
	PerformedBy *domain.ID `json:"performed_by"`
	DateFrom    *time.Time `json:"date_from"`
	DateTo      *time.Time `json:"date_to"`
	SortBy      string     `json:"sort_by"`
	SortOrder   string     `json:"sort_order"`
	Page        int        `json:"page"`
	Limit       int        `json:"limit"`
}

// Pagination result types
type PaginatedOwners struct {
	Owners      []Owner `json:"owners"`
	Total       int64   `json:"total"`
	Page        int     `json:"page"`
	Limit       int     `json:"limit"`
	TotalPages  int     `json:"total_pages"`
	HasNext     bool    `json:"has_next"`
	HasPrevious bool    `json:"has_previous"`
}

type PaginatedStatements struct {
	Statements  []OwnerStatement `json:"statements"`
	Total       int64            `json:"total"`
	Page        int              `json:"page"`
	Limit       int              `json:"limit"`
	TotalPages  int              `json:"total_pages"`
	HasNext     bool             `json:"has_next"`
	HasPrevious bool             `json:"has_previous"`
}

type PaginatedCommunications struct {
	Communications []Communication `json:"communications"`
	Total          int64           `json:"total"`
	Page           int             `json:"page"`
	Limit          int             `json:"limit"`
	TotalPages     int             `json:"total_pages"`
	HasNext        bool            `json:"has_next"`
	HasPrevious    bool            `json:"has_previous"`
}

type PaginatedAgreements struct {
	Agreements  []ManagementAgreement `json:"agreements"`
	Total       int64                 `json:"total"`
	Page        int                   `json:"page"`
	Limit       int                   `json:"limit"`
	TotalPages  int                   `json:"total_pages"`
	HasNext     bool                  `json:"has_next"`
	HasPrevious bool                  `json:"has_previous"`
}

type PaginatedAuditLogs struct {
	AuditLogs   []AuditLog `json:"audit_logs"`
	Total       int64      `json:"total"`
	Page        int        `json:"page"`
	Limit       int        `json:"limit"`
	TotalPages  int        `json:"total_pages"`
	HasNext     bool       `json:"has_next"`
	HasPrevious bool       `json:"has_previous"`
}

// Financial types
type Statement struct {
	ID                   domain.ID `json:"id" db:"id"`
	OwnerID              domain.ID `json:"owner_id" db:"owner_id"`
	StatementNumber      string    `json:"statement_number" db:"statement_number"`
	StatementType        string    `json:"statement_type" db:"statement_type"`
	StatementPeriodStart time.Time `json:"statement_period_start" db:"statement_period_start"`
	StatementPeriodEnd   time.Time `json:"statement_period_end" db:"statement_period_end"`

	// Financial Summary
	TotalRentCollected float64 `json:"total_rent_collected" db:"total_rent_collected"`
	TotalExpenses      float64 `json:"total_expenses" db:"total_expenses"`
	TotalMaintenance   float64 `json:"total_maintenance" db:"total_maintenance"`
	TotalTaxes         float64 `json:"total_taxes" db:"total_taxes"`
	CommissionAmount   float64 `json:"commission_amount" db:"commission_amount"`
	PreviousBalance    float64 `json:"previous_balance" db:"previous_balance"`
	Adjustments        float64 `json:"adjustments" db:"adjustments"`
	NetAmount          float64 `json:"net_amount" db:"net_amount"`
	Currency           string  `json:"currency" db:"currency"`

	// Payment Information
	PaymentStatus     string     `json:"payment_status" db:"payment_status"`
	PaymentDate       *time.Time `json:"payment_date,omitempty" db:"payment_date"`
	PaymentMethod     string     `json:"payment_method,omitempty" db:"payment_method"`
	TransferReference string     `json:"transfer_reference,omitempty" db:"transfer_reference"`
	BankAccountID     *domain.ID `json:"bank_account_id,omitempty" db:"bank_account_id"`

	// Properties Included
	PropertyIDs []domain.ID `json:"property_ids" db:"property_ids"`

	// Document References
	StatementDocumentID *domain.ID `json:"statement_document_id,omitempty" db:"statement_document_id"`
	TransferOrderID     *domain.ID `json:"transfer_order_id,omitempty" db:"transfer_order_id"`

	// Approval Workflow
	PreparedBy *domain.ID `json:"prepared_by,omitempty" db:"prepared_by"`
	PreparedAt *time.Time `json:"prepared_at,omitempty" db:"prepared_at"`
	ReviewedBy *domain.ID `json:"reviewed_by,omitempty" db:"reviewed_by"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty" db:"reviewed_at"`
	ApprovedBy *domain.ID `json:"approved_by,omitempty" db:"approved_by"`
	ApprovedAt *time.Time `json:"approved_at,omitempty" db:"approved_at"`

	// Metadata
	Notes     string                 `json:"notes,omitempty" db:"notes"`
	Metadata  map[string]interface{} `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt time.Time              `json:"updated_at" db:"updated_at"`

	// Related data (loaded separately)
	Items       []StatementItem `json:"items,omitempty"`
	BankAccount *BankAccount    `json:"bank_account,omitempty"`
}

type StatementItem struct {
	ID              domain.ID  `json:"id" db:"id"`
	StatementID     domain.ID  `json:"statement_id" db:"statement_id"`
	ItemType        string     `json:"item_type" db:"item_type"` // 'income' or 'expense'
	Category        string     `json:"category" db:"category"`
	Description     string     `json:"description" db:"description"`
	PropertyID      *domain.ID `json:"property_id,omitempty" db:"property_id"`
	Amount          float64    `json:"amount" db:"amount"`
	Quantity        int        `json:"quantity" db:"quantity"`
	UnitPrice       *float64   `json:"unit_price,omitempty" db:"unit_price"`
	TaxAmount       float64    `json:"tax_amount" db:"tax_amount"`
	ReferenceNumber string     `json:"reference_number,omitempty" db:"reference_number"`
	TransactionDate time.Time  `json:"transaction_date" db:"transaction_date"`
	CreatedAt       time.Time  `json:"created_at" db:"created_at"`
}

type Communication struct {
	ID                domain.ID                `json:"id" db:"id"`
	OwnerID           domain.ID                `json:"owner_id" db:"owner_id"`
	CommunicationType string                   `json:"communication_type" db:"communication_type"`
	Direction         string                   `json:"direction" db:"direction"` // 'inbound' or 'outbound'
	Subject           string                   `json:"subject,omitempty" db:"subject"`
	Content           string                   `json:"content,omitempty" db:"content"`
	Status            string                   `json:"status" db:"status"`
	RelatedEntityType string                   `json:"related_entity_type,omitempty" db:"related_entity_type"`
	RelatedEntityID   *domain.ID               `json:"related_entity_id,omitempty" db:"related_entity_id"`
	Attachments       []map[string]interface{} `json:"attachments,omitempty" db:"attachments"`
	SentAt            *time.Time               `json:"sent_at,omitempty" db:"sent_at"`
	DeliveredAt       *time.Time               `json:"delivered_at,omitempty" db:"delivered_at"`
	ReadAt            *time.Time               `json:"read_at,omitempty" db:"read_at"`
	CreatedBy         *domain.ID               `json:"created_by,omitempty" db:"created_by"`
	CreatedAt         time.Time                `json:"created_at" db:"created_at"`
}

type AuditLog struct {
	ID          domain.ID              `json:"id" db:"id"`
	OwnerID     domain.ID              `json:"owner_id" db:"owner_id"`
	Action      string                 `json:"action" db:"action"`
	EntityType  string                 `json:"entity_type" db:"entity_type"`
	EntityID    *domain.ID             `json:"entity_id,omitempty" db:"entity_id"`
	OldValues   map[string]interface{} `json:"old_values,omitempty" db:"old_values"`
	NewValues   map[string]interface{} `json:"new_values,omitempty" db:"new_values"`
	IPAddress   string                 `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent   string                 `json:"user_agent,omitempty" db:"user_agent"`
	SessionID   string                 `json:"session_id,omitempty" db:"session_id"`
	PerformedBy *domain.ID             `json:"performed_by,omitempty" db:"performed_by"`
	PerformedAt time.Time              `json:"performed_at" db:"performed_at"`
	TenantID    domain.ID              `json:"tenant_id" db:"tenant_id"`
}

type OwnerBalance struct {
	OwnerID                domain.ID  `json:"owner_id"`
	CurrentBalance         float64    `json:"current_balance"`
	PendingIncome          float64    `json:"pending_income"`
	PendingExpenses        float64    `json:"pending_expenses"`
	LastStatementDate      *time.Time `json:"last_statement_date"`
	NextPaymentDate        *time.Time `json:"next_payment_date"`
	Currency               string     `json:"currency"`
	TotalPropertiesManaged int        `json:"total_properties_managed"`
}

type PaymentBatch struct {
	ID                domain.ID   `json:"id"`
	BatchDate         time.Time   `json:"batch_date"`
	PaymentDate       time.Time   `json:"payment_date"` // 11th or 20th
	StatementIDs      []domain.ID `json:"statement_ids"`
	TotalAmount       float64     `json:"total_amount"`
	Currency          string      `json:"currency"`
	ProcessedBy       domain.ID   `json:"processed_by"`
	Status            string      `json:"status"`
	TransferReference string      `json:"transfer_reference"`
	BankReference     string      `json:"bank_reference"`
	CreatedAt         time.Time   `json:"created_at"`
	ProcessedAt       *time.Time  `json:"processed_at"`
}
