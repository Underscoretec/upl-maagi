package services

import (
	"context"
	"fmt"
	"time"

	"maagi/internal/modules/tax/domain"
	"maagi/internal/modules/tax/infrastructure/repositories"
	sharedDomain "maagi/internal/shared/domain"
)

// ConsolidatedTaxService provides comprehensive tax management with tenant separation
// and property manager access control following DDD and EDA principles. All DB
// access is delegated to the store (infrastructure), keeping this service free of
// a persistence driver.
type ConsolidatedTaxService struct {
	store *repositories.ConsolidatedTaxStore
	// installmentPayments records the payments applied to an instalment and recomputes its paid amount
	// (consolidated_tax_installments.go); the store's repository in production.
	installmentPayments installmentPaymentStore
}

func NewConsolidatedTaxService(store *repositories.ConsolidatedTaxStore) *ConsolidatedTaxService {
	s := &ConsolidatedTaxService{store: store}
	if store != nil && store.InstallmentPayment != nil {
		s.installmentPayments = store.InstallmentPayment
	}
	return s
}

// Tax Account Service Methods

type CreateTaxAccountRequest struct {
	PropertyID        sharedDomain.ID            `json:"property_id" validate:"required"`
	OwnerID           sharedDomain.ID            `json:"owner_id" validate:"required"`
	TaxIdentifier     string                     `json:"tax_identifier" validate:"required,max=100"`
	Country           string                     `json:"country" validate:"required,len=2"`
	TaxJurisdiction   *string                    `json:"tax_jurisdiction,omitempty" validate:"omitempty,max=255"`
	LocalTaxCode      *string                    `json:"local_tax_code,omitempty" validate:"omitempty,max=255"`
	PaymentSchedule   domain.PaymentScheduleType `json:"payment_schedule" validate:"required,oneof=quarterly biannual annual monthly"`
	YearlyTaxAmount   sharedDomain.Money         `json:"yearly_tax_amount" validate:"required"`
	CurrentTaxYear    int                        `json:"current_tax_year" validate:"required,min=2020,max=2050"`
	PropertyManagerID *sharedDomain.ID           `json:"property_manager_id,omitempty"`
}

type TaxAccountResponse struct {
	ID                 sharedDomain.ID            `json:"id"`
	PropertyID         sharedDomain.ID            `json:"property_id"`
	OwnerID            sharedDomain.ID            `json:"owner_id"`
	TaxIdentifier      string                     `json:"tax_identifier"`
	Status             domain.TaxAccountStatus    `json:"status"`
	Country            string                     `json:"country"`
	TaxJurisdiction    *string                    `json:"tax_jurisdiction"`
	LocalTaxCode       *string                    `json:"local_tax_code"`
	PaymentSchedule    domain.PaymentScheduleType `json:"payment_schedule"`
	Currency           string                     `json:"currency"`
	Language           string                     `json:"language"`
	LegalSystem        domain.LegalSystemType     `json:"legal_system"`
	CurrentAssessment  sharedDomain.Money         `json:"current_assessment"`
	YearlyTaxAmount    sharedDomain.Money         `json:"yearly_tax_amount"`
	CurrentTaxYear     int                        `json:"current_tax_year"`
	TaxPeriodStart     time.Time                  `json:"tax_period_start"`
	TaxPeriodEnd       time.Time                  `json:"tax_period_end"`
	LastAssessmentDate *time.Time                 `json:"last_assessment_date"`
	NextPaymentDue     *time.Time                 `json:"next_payment_due"`
	IsCompliant        bool                       `json:"is_compliant"`
	ComplianceScore    float64                    `json:"compliance_score"`
	LastAuditDate      *time.Time                 `json:"last_audit_date"`
	PropertyManagerID  *sharedDomain.ID           `json:"property_manager_id"`
	CreatedAt          time.Time                  `json:"created_at"`
	UpdatedAt          time.Time                  `json:"updated_at"`
}

// Property Tax Assessment Service Methods

type CreatePropertyTaxAssessmentRequest struct {
	TaxAccountID          sharedDomain.ID        `json:"tax_account_id" validate:"required"`
	PropertyID            sharedDomain.ID        `json:"property_id" validate:"required"`
	AssessmentNumber      string                 `json:"assessment_number" validate:"required,max=100"`
	TaxYear               int                    `json:"tax_year" validate:"required,min=2020,max=2050"`
	TaxPeriod             domain.TaxPeriod       `json:"tax_period" validate:"required,oneof=annual semi_annual quarterly monthly"`
	AssessedValue         sharedDomain.Money     `json:"assessed_value" validate:"required"`
	TaxRate               float64                `json:"tax_rate" validate:"required,gte=0,lte=1"`
	TaxAuthority          string                 `json:"tax_authority" validate:"required,max=255"`
	TaxAuthorityReference *string                `json:"tax_authority_reference,omitempty"`
	TaxJurisdiction       *string                `json:"tax_jurisdiction,omitempty"`
	PropertyTaxID         *string                `json:"property_tax_id,omitempty"`
	AssessmentDate        time.Time              `json:"assessment_date" validate:"required"`
	IssuedDate            time.Time              `json:"issued_date" validate:"required"`
	DueDate               time.Time              `json:"due_date" validate:"required"`
	DelinquentDate        *time.Time             `json:"delinquent_date,omitempty"`
	OwnerID               *sharedDomain.ID       `json:"owner_id,omitempty"`
	PropertyType          *string                `json:"property_type,omitempty"`
	PropertyUse           *string                `json:"property_use,omitempty"`
	LandArea              *float64               `json:"land_area,omitempty"`
	BuildingArea          *float64               `json:"building_area,omitempty"`
	Notes                 *string                `json:"notes,omitempty"`
	Metadata              map[string]interface{} `json:"metadata,omitempty"`
}

type PropertyTaxAssessmentResponse struct {
	ID                    sharedDomain.ID         `json:"id"`
	TaxAccountID          sharedDomain.ID         `json:"tax_account_id"`
	PropertyID            sharedDomain.ID         `json:"property_id"`
	AssessmentNumber      string                  `json:"assessment_number"`
	TaxYear               int                     `json:"tax_year"`
	TaxPeriod             domain.TaxPeriod        `json:"tax_period"`
	AssessedValue         sharedDomain.Money      `json:"assessed_value"`
	TaxRate               float64                 `json:"tax_rate"`
	TaxAmount             sharedDomain.Money      `json:"tax_amount"`
	TaxAuthority          string                  `json:"tax_authority"`
	TaxAuthorityReference *string                 `json:"tax_authority_reference"`
	TaxJurisdiction       *string                 `json:"tax_jurisdiction"`
	PropertyTaxID         *string                 `json:"property_tax_id"`
	AssessmentDate        time.Time               `json:"assessment_date"`
	IssuedDate            time.Time               `json:"issued_date"`
	DueDate               time.Time               `json:"due_date"`
	DelinquentDate        *time.Time              `json:"delinquent_date"`
	ExemptionAmount       sharedDomain.Money      `json:"exemption_amount"`
	AdjustmentAmount      sharedDomain.Money      `json:"adjustment_amount"`
	FinalTaxAmount        sharedDomain.Money      `json:"final_tax_amount"`
	PaymentStatus         domain.TaxPaymentStatus `json:"payment_status"`
	TotalPaid             sharedDomain.Money      `json:"total_paid"`
	BalanceDue            sharedDomain.Money      `json:"balance_due"`
	OwnerID               *sharedDomain.ID        `json:"owner_id"`
	OwnerSharePercentage  *float64                `json:"owner_share_percentage"`
	AppealStatus          *domain.AppealStatus    `json:"appeal_status"`
	AppealDate            *time.Time              `json:"appeal_date"`
	AppealReference       *string                 `json:"appeal_reference"`
	Notes                 *string                 `json:"notes"`
	CreatedAt             time.Time               `json:"created_at"`
	UpdatedAt             time.Time               `json:"updated_at"`
}

// Property Manager Dashboard Methods

type PropertyManagerDashboardResponse struct {
	TotalOwners        int               `json:"total_owners"`
	TotalProperties    int               `json:"total_properties"`
	TotalAssessments   int               `json:"total_assessments"`
	TotalOutstanding   int64             `json:"total_outstanding"`
	TotalOverdue       int64             `json:"total_overdue"`
	OverdueAssessments int               `json:"overdue_assessments"`
	AverageCompliance  float64           `json:"average_compliance"`
	UpcomingPayments   int               `json:"upcoming_payments"`
	OwnerSummaries     []OwnerTaxSummary `json:"owner_summaries"`
}

type OwnerTaxSummary struct {
	OwnerID         sharedDomain.ID `json:"owner_id"`
	TotalAssessed   int64           `json:"total_assessed"`
	TotalPaid       int64           `json:"total_paid"`
	TotalOwed       int64           `json:"total_owed"`
	PropertyCount   int             `json:"property_count"`
	OverdueCount    int             `json:"overdue_count"`
	ComplianceScore float64         `json:"compliance_score"`
}

// Helper methods

func (s *ConsolidatedTaxService) mapTaxAccountToResponse(account *domain.TaxAccount) *TaxAccountResponse {
	return &TaxAccountResponse{
		ID:                 account.ID,
		PropertyID:         account.PropertyID,
		OwnerID:            account.OwnerID,
		TaxIdentifier:      account.TaxIdentifier,
		Status:             account.Status,
		Country:            account.Country,
		TaxJurisdiction:    &account.TaxJurisdiction,
		LocalTaxCode:       &account.LocalTaxCode,
		PaymentSchedule:    account.PaymentSchedule,
		Currency:           account.Currency,
		Language:           account.Language,
		LegalSystem:        account.LegalSystem,
		CurrentAssessment:  account.CurrentAssessment,
		YearlyTaxAmount:    account.YearlyTaxAmount,
		CurrentTaxYear:     account.CurrentTaxYear,
		TaxPeriodStart:     account.TaxPeriodStart,
		TaxPeriodEnd:       account.TaxPeriodEnd,
		LastAssessmentDate: account.LastAssessmentDate,
		NextPaymentDue:     account.NextPaymentDue,
		IsCompliant:        account.IsCompliant,
		ComplianceScore:    account.ComplianceScore,
		LastAuditDate:      account.LastAuditDate,
		PropertyManagerID:  account.PropertyManagerID,
		CreatedAt:          account.CreatedAt,
		UpdatedAt:          account.UpdatedAt,
	}
}

func (s *ConsolidatedTaxService) mapPropertyTaxAssessmentToResponse(assessment *domain.PropertyTaxAssessment) *PropertyTaxAssessmentResponse {
	return &PropertyTaxAssessmentResponse{
		ID:                    assessment.ID,
		TaxAccountID:          assessment.TaxAccountID,
		PropertyID:            assessment.PropertyID,
		AssessmentNumber:      assessment.AssessmentNumber,
		TaxYear:               assessment.TaxYear,
		TaxPeriod:             assessment.TaxPeriod,
		AssessedValue:         assessment.AssessedValue,
		TaxRate:               assessment.TaxRate,
		TaxAmount:             assessment.TaxAmount,
		TaxAuthority:          assessment.TaxAuthority,
		TaxAuthorityReference: assessment.TaxAuthorityReference,
		TaxJurisdiction:       assessment.TaxJurisdiction,
		PropertyTaxID:         assessment.PropertyTaxID,
		AssessmentDate:        assessment.AssessmentDate,
		IssuedDate:            assessment.IssuedDate,
		DueDate:               assessment.DueDate,
		DelinquentDate:        assessment.DelinquentDate,
		ExemptionAmount:       assessment.ExemptionAmount,
		AdjustmentAmount:      assessment.AdjustmentAmount,
		FinalTaxAmount:        assessment.FinalTaxAmount,
		PaymentStatus:         assessment.PaymentStatus,
		TotalPaid:             assessment.TotalPaid,
		BalanceDue:            assessment.BalanceDue,
		OwnerID:               assessment.OwnerID,
		OwnerSharePercentage:  assessment.OwnerSharePercentage,
		AppealStatus:          assessment.AppealStatus,
		AppealDate:            assessment.AppealDate,
		AppealReference:       assessment.AppealReference,
		Notes:                 assessment.Notes,
		CreatedAt:             assessment.CreatedAt,
		UpdatedAt:             assessment.UpdatedAt,
	}
}

// ValidatePropertyManagerAccess validates that a property manager has access to a tax account
func (s *ConsolidatedTaxService) ValidatePropertyManagerAccess(ctx context.Context, taxAccountID, propertyManagerID, tenantID sharedDomain.ID) error {
	account, err := s.store.Tax.GetTaxAccountByID(ctx, taxAccountID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to get tax account: %w", err)
	}

	if !account.HasPropertyManagerAccess(propertyManagerID) {
		return fmt.Errorf("property manager does not have access to this tax account")
	}

	return nil
}

// ============================================================================
// Tax Declaration Service Methods
// ============================================================================

// CreateTaxDeclarationRequest represents the request to create a tax declaration
type CreateTaxDeclarationRequest struct {
	TaxAccountID    sharedDomain.ID    `json:"tax_account_id" validate:"required"`
	TaxYear         int                `json:"tax_year" validate:"required,min=2020,max=2050"`
	DeclaredAmount  sharedDomain.Money `json:"declared_amount" validate:"required"`
	PreviousArrears sharedDomain.Money `json:"previous_arrears"`
	Penalties       sharedDomain.Money `json:"penalties"`
	FilingDeadline  time.Time          `json:"filing_deadline"`
	Notes           string             `json:"notes"`
	// Property linking (optional - for auto-linking during import)
	PropertyID   *sharedDomain.ID `json:"property_id,omitempty"`
	PropertyCode string           `json:"property_code,omitempty"`
	// Tax authority details (property-specific)
	TaxCenter      string `json:"tax_center,omitempty"`      // Centre d'imposition
	AccountingPost string `json:"accounting_post,omitempty"` // Poste Comptable
}

// TaxDeclarationResponse represents a tax declaration response
type TaxDeclarationResponse struct {
	ID              sharedDomain.ID          `json:"id"`
	TaxAccountID    sharedDomain.ID          `json:"tax_account_id"`
	PropertyID      *sharedDomain.ID         `json:"property_id,omitempty"`
	PropertyCode    string                   `json:"property_code,omitempty"`
	PropertyName    string                   `json:"property_name,omitempty"`
	FilingReference string                   `json:"filing_reference"`
	TaxYear         int                      `json:"tax_year"`
	DeclarationType domain.DeclarationType   `json:"declaration_type"`
	FilingDeadline  time.Time                `json:"filing_deadline"`
	SubmittedDate   *time.Time               `json:"submitted_date"`
	Status          domain.DeclarationStatus `json:"status"`
	DeclaredAmount  sharedDomain.Money       `json:"declared_amount"`
	PreviousArrears sharedDomain.Money       `json:"previous_arrears"`
	Penalties       sharedDomain.Money       `json:"penalties"`
	AssessedAmount  sharedDomain.Money       `json:"assessed_amount"`
	TotalDue        sharedDomain.Money       `json:"total_due"`
	TotalPaid       sharedDomain.Money       `json:"total_paid"`
	Balance         sharedDomain.Money       `json:"balance"`
	OwnerCode       string                   `json:"owner_code,omitempty"`
	OwnerName       string                   `json:"owner_name,omitempty"`
	OwnerSalutation string                   `json:"owner_salutation,omitempty"`
	TaxCenter       string                   `json:"tax_center,omitempty"`
	Notes           string                   `json:"notes"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
}

func (s *ConsolidatedTaxService) mapTaxDeclarationToResponse(decl *domain.TaxDeclaration, totalPaid, balance sharedDomain.Money) *TaxDeclarationResponse {
	return &TaxDeclarationResponse{
		ID:              decl.ID,
		TaxAccountID:    decl.TaxAccountID,
		PropertyID:      decl.PropertyID,
		PropertyCode:    decl.PropertyCode,
		FilingReference: decl.FilingReference,
		TaxYear:         decl.TaxYear,
		DeclarationType: decl.DeclarationType,
		FilingDeadline:  decl.FilingDeadline,
		SubmittedDate:   decl.SubmittedDate,
		Status:          decl.Status,
		DeclaredAmount:  decl.DeclaredAmount,
		PreviousArrears: decl.PreviousArrears,
		Penalties:       decl.Penalties,
		AssessedAmount:  decl.AssessedAmount,
		TotalDue:        decl.AssessedAmount,
		TotalPaid:       totalPaid,
		Balance:         balance,
		Notes:           decl.Notes,
		CreatedAt:       decl.CreatedAt,
		UpdatedAt:       decl.UpdatedAt,
	}
}

// mapTaxDeclarationToResponseBasic creates a basic response without calculating totals
// Used for checking existence in GetOrCreateTaxDeclaration
func (s *ConsolidatedTaxService) mapTaxDeclarationToResponseBasic(decl *domain.TaxDeclaration) *TaxDeclarationResponse {
	return &TaxDeclarationResponse{
		ID:              decl.ID,
		TaxAccountID:    decl.TaxAccountID,
		PropertyID:      decl.PropertyID,
		PropertyCode:    decl.PropertyCode,
		FilingReference: decl.FilingReference,
		TaxYear:         decl.TaxYear,
		DeclarationType: decl.DeclarationType,
		FilingDeadline:  decl.FilingDeadline,
		SubmittedDate:   decl.SubmittedDate,
		Status:          decl.Status,
		DeclaredAmount:  decl.DeclaredAmount,
		PreviousArrears: decl.PreviousArrears,
		Penalties:       decl.Penalties,
		AssessedAmount:  decl.AssessedAmount,
		TotalDue:        decl.AssessedAmount,
		TotalPaid:       sharedDomain.Money{Amount: 0, Currency: decl.DeclaredAmount.Currency},
		Balance:         decl.AssessedAmount, // Balance = TotalDue when TotalPaid is 0
		Notes:           decl.Notes,
		CreatedAt:       decl.CreatedAt,
		UpdatedAt:       decl.UpdatedAt,
	}
}

// ============================================================================
// Tax Installment Service Methods
// ============================================================================

// TaxInstallmentResponse represents a tax installment response
type TaxInstallmentResponse struct {
	ID                sharedDomain.ID          `json:"id"`
	TaxAccountID      sharedDomain.ID          `json:"tax_account_id"`
	InstallmentNumber int                      `json:"installment_number"` // Quarter 1-4
	TaxYear           int                      `json:"tax_year"`
	DueDate           time.Time                `json:"due_date"`
	Amount            sharedDomain.Money       `json:"amount"`
	PaidAmount        sharedDomain.Money       `json:"paid_amount"`
	Status            domain.InstallmentStatus `json:"status"`
	PaymentDate       *time.Time               `json:"payment_date"`
	PaymentReference  *string                  `json:"payment_reference"`
	PenaltyAmount     sharedDomain.Money       `json:"penalty_amount"`
	Notes             string                   `json:"notes"`
	CreatedAt         time.Time                `json:"created_at"`
	UpdatedAt         time.Time                `json:"updated_at"`
}

func (s *ConsolidatedTaxService) mapTaxInstallmentToResponse(inst *domain.TaxInstallment) *TaxInstallmentResponse {
	resp := &TaxInstallmentResponse{
		ID:                inst.ID,
		TaxAccountID:      inst.TaxAccountID,
		InstallmentNumber: inst.InstallmentNumber,
		TaxYear:           inst.TaxYear,
		DueDate:           inst.DueDate,
		Amount:            inst.Amount,
		PaidAmount:        inst.PaidAmount,
		Status:            inst.Status,
		PaymentDate:       inst.PaymentDate,
		PaymentReference:  inst.PaymentReference,
		PenaltyAmount:     inst.PenaltyAmount,
		Notes:             inst.Notes,
	}
	return resp
}

// ============================================================================
// Tax Payment Service Methods
// ============================================================================

// CreateTaxPaymentRequest represents the request to record a tax payment
type CreateTaxPaymentRequest struct {
	TaxAccountID  sharedDomain.ID      `json:"tax_account_id" validate:"required"`
	PropertyID    *sharedDomain.ID     `json:"property_id,omitempty"` // Optional: link payment to specific property
	TaxYear       int                  `json:"tax_year" validate:"required"`
	Amount        sharedDomain.Money   `json:"amount" validate:"required"`
	PaymentDate   time.Time            `json:"payment_date" validate:"required"`
	PaymentMonth  int                  `json:"payment_month"` // 1-12 for monthly tracking
	PaymentMethod domain.PaymentMethod `json:"payment_method"`
	Reference     string               `json:"reference"`
	Notes         string               `json:"notes"`
}

// TaxPaymentResponse represents a tax payment response
type TaxPaymentResponse struct {
	ID               sharedDomain.ID      `json:"id"`
	TaxAccountID     sharedDomain.ID      `json:"tax_account_id"`
	PropertyID       sharedDomain.ID      `json:"property_id,omitempty"`
	PaymentReference string               `json:"payment_reference"`
	ReceiptNumber    string               `json:"receipt_number"`
	TaxYear          int                  `json:"tax_year"`
	Amount           sharedDomain.Money   `json:"amount"`
	PaymentDate      time.Time            `json:"payment_date"`
	PaymentMonth     int                  `json:"payment_month"`
	PaymentMethod    domain.PaymentMethod `json:"payment_method"`
	PaymentStatus    domain.PaymentStatus `json:"payment_status"`
	PenaltyAmount    sharedDomain.Money   `json:"penalty_amount"`
	Notes            string               `json:"notes"`
	CreatedAt        time.Time            `json:"created_at"`
}

// ListTaxPaymentsFilters contains filters for listing tax payments
type ListTaxPaymentsFilters struct {
	TaxYear       *int    `json:"tax_year"`
	StartDate     *string `json:"start_date"`
	EndDate       *string `json:"end_date"`
	PaymentMethod *string `json:"payment_method"`
	Limit         int     `json:"limit"`
	Offset        int     `json:"offset"`
}

// ListTaxPaymentsResponse represents the paginated list of payments
type ListTaxPaymentsResponse struct {
	Payments  []*TaxPaymentResponse `json:"payments"`
	Total     int64                 `json:"total"`
	TotalPaid int64                 `json:"total_paid"`
	ThisMonth int64                 `json:"this_month"`
	Average   int64                 `json:"average"`
}

func (s *ConsolidatedTaxService) mapTaxPaymentToResponse(payment *domain.TaxPayment, paymentMonth int) *TaxPaymentResponse {
	return &TaxPaymentResponse{
		ID:               payment.ID,
		TaxAccountID:     payment.TaxAccountID,
		PropertyID:       payment.PropertyID,
		PaymentReference: payment.PaymentReference,
		ReceiptNumber:    payment.ReceiptNumber,
		TaxYear:          payment.TaxYear,
		Amount:           payment.Amount,
		PaymentDate:      payment.PaymentDate,
		PaymentMonth:     paymentMonth,
		PaymentMethod:    payment.PaymentMethod,
		PaymentStatus:    payment.PaymentStatus,
		PenaltyAmount:    payment.PenaltyAmount,
		Notes:            payment.Notes,
		CreatedAt:        payment.CreatedAt,
	}
}

// getQuarterForMonth returns the quarter (1-4) for a given month (1-12)
func getQuarterForMonth(month int) int {
	if month < 1 || month > 12 {
		return 1
	}
	return ((month - 1) / 3) + 1
}

// ============================================================================
// Dashboard & List Service Methods (for API endpoints)
// ============================================================================

// TaxDashboardSummary represents the agency-wide tax dashboard summary
type TaxDashboardSummary struct {
	TotalAssessed     int64                    `json:"total_assessed"`
	TotalCollected    int64                    `json:"total_collected"`
	Outstanding       int64                    `json:"outstanding"`
	PenaltiesApplied  int64                    `json:"penalties_applied"`
	PropertiesTracked int                      `json:"properties_tracked"`
	QuarterlyStatus   []QuarterlyStatusSummary `json:"quarterly_status"`
	Year              int                      `json:"year"`
}

// QuarterlyStatusSummary represents quarterly collection status
type QuarterlyStatusSummary struct {
	Quarter        int     `json:"quarter"`
	Paid           int     `json:"paid"`
	Partial        int     `json:"partial"`
	Overdue        int     `json:"overdue"`
	Pending        int     `json:"pending"`
	CollectionRate float64 `json:"collection_rate"`
	DueDate        string  `json:"due_date"`
}

// TaxDeclarationWithInstallments is one row of the Declarations screen: a declaration with the
// quarterly installments of its tax account for the year. owner_name and owner_salutation are
// always present (salutation empty for a company or other non-individual owner).
type TaxDeclarationWithInstallments struct {
	ID                    sharedDomain.ID           `json:"id"`
	TaxAccountID          sharedDomain.ID           `json:"tax_account_id"`
	AccountNumber         string                    `json:"account_number,omitempty"`       // NCC/Tax account number (masked: ****1234)
	HasAccountNumber      bool                      `json:"has_account_number"`             // Whether account has a number set
	AccountNumberLast4    string                    `json:"account_number_last4,omitempty"` // Last 4 digits for masked display
	DeclarationNumber     string                    `json:"declaration_number,omitempty"`
	FilingReference       string                    `json:"filing_reference"`
	TaxYear               int                       `json:"tax_year"`
	DeclaredAmount        sharedDomain.Money        `json:"declared_amount"`
	PreviousArrears       sharedDomain.Money        `json:"previous_arrears"`
	Penalties             sharedDomain.Money        `json:"penalties"`
	TotalDue              sharedDomain.Money        `json:"total_due"`
	TotalPaid             sharedDomain.Money        `json:"total_paid"`
	Balance               sharedDomain.Money        `json:"balance"`
	Status                domain.DeclarationStatus  `json:"status"`
	PaymentStatus         string                    `json:"payment_status"` // paid | partial | due | overdue (domain.DeclarationPaymentStatus)
	OwnerCode             string                    `json:"owner_code,omitempty"`
	OwnerName             string                    `json:"owner_name"`
	OwnerSalutation       string                    `json:"owner_salutation"`
	OwnerDeclarationCount int64                     `json:"owner_declaration_count"` // declarations of this owner matching the filters
	TaxCenter             string                    `json:"tax_center,omitempty"`
	PropertyID            *sharedDomain.ID          `json:"property_id,omitempty"`
	PropertyCode          string                    `json:"property_code,omitempty"`
	PropertyName          string                    `json:"property_name,omitempty"`
	HasLegalProceeding    bool                      `json:"has_legal_proceeding"`
	LegalProceedingType   string                    `json:"legal_proceeding_type,omitempty"` // case type of the latest active proceeding
	Installments          []*TaxInstallmentResponse `json:"installments"`
	CreatedAt             time.Time                 `json:"created_at"`
}

// ListTaxDeclarationsFilters selects one page of the Declarations screen. Empty strings and a
// zero Quarter mean "not filtered"; a zero AsOf means now.
type ListTaxDeclarationsFilters struct {
	Year        int       `json:"year"`
	Limit       int       `json:"limit"`
	Offset      int       `json:"offset"`
	Search      string    `json:"search,omitempty"`
	Status      string    `json:"status,omitempty"`       // paid | partial | due | overdue
	Quarter     int       `json:"quarter,omitempty"`      // 1-4
	TaxCenter   string    `json:"tax_center,omitempty"`   // exact match
	LegalStatus string    `json:"legal_status,omitempty"` // none | a legal proceeding case type
	OwnerCode   string    `json:"owner_code,omitempty"`   // exact match
	AsOf        time.Time `json:"-"`
}

// ListTaxDeclarationsResult is one page plus the numbers the screen's summary needs.
type ListTaxDeclarationsResult struct {
	Items        []*TaxDeclarationWithInstallments
	Total        int64
	StatusCounts DeclarationStatusCounts
	TaxCenters   []string
}

// DeclarationStatusCounts counts the year's declarations per payment status over every filter
// except status (the screen's summary chips).
type DeclarationStatusCounts struct {
	Paid    int64 `json:"paid"`
	Partial int64 `json:"partial"`
	Due     int64 `json:"due"`
	Overdue int64 `json:"overdue"`
}

// lookupOwnerNameByCode looks up owner name by owner code from the owner schema.
func (s *ConsolidatedTaxService) lookupOwnerNameByCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) string {
	if ownerCode == "" {
		return ""
	}
	return s.store.LookupOwnerName(ctx, tenantID, ownerCode)
}

// lookupOwnerSalutationByCode looks up the owner's title code (none for a company).
func (s *ConsolidatedTaxService) lookupOwnerSalutationByCode(ctx context.Context, tenantID sharedDomain.ID, ownerCode string) string {
	if ownerCode == "" {
		return ""
	}
	return s.store.LookupOwnerSalutation(ctx, tenantID, ownerCode)
}

// lookupPropertyNameByID looks up property name by property ID from the property schema.
func (s *ConsolidatedTaxService) lookupPropertyNameByID(ctx context.Context, tenantID sharedDomain.ID, propertyID sharedDomain.ID) string {
	return s.store.LookupPropertyName(ctx, tenantID, propertyID)
}

// ============================================================================
// Legal Proceeding Service Methods
// ============================================================================

// LegalProceedingResponse represents a legal proceeding response
type LegalProceedingResponse struct {
	ID                  sharedDomain.ID      `json:"id"`
	TaxAccountID        sharedDomain.ID      `json:"tax_account_id"`
	CaseNumber          string               `json:"case_number"`
	CaseType            string               `json:"case_type"`
	InitiatedBy         string               `json:"initiated_by"`
	TaxAuthority        string               `json:"tax_authority"`
	LegalRepresentative *string              `json:"legal_representative,omitempty"`
	DisputedAmount      sharedDomain.Money   `json:"disputed_amount"`
	PenaltyAmount       sharedDomain.Money   `json:"penalty_amount"`
	InterestAmount      sharedDomain.Money   `json:"interest_amount"`
	SettlementAmount    sharedDomain.Money   `json:"settlement_amount"`
	Status              string               `json:"status"`
	FilingDate          time.Time            `json:"filing_date"`
	HearingDate         *time.Time           `json:"hearing_date,omitempty"`
	DecisionDate        *time.Time           `json:"decision_date,omitempty"`
	AppealDeadline      *time.Time           `json:"appeal_deadline,omitempty"`
	Outcome             *string              `json:"outcome,omitempty"`
	PaymentPlan         sharedDomain.JSONMap `json:"payment_plan,omitempty"`
	CaseDocuments       []string             `json:"case_documents,omitempty"`
	Notes               *string              `json:"notes,omitempty"`
	Metadata            sharedDomain.JSONMap `json:"metadata,omitempty"`
	CreatedAt           time.Time            `json:"created_at"`
	UpdatedAt           time.Time            `json:"updated_at"`
}

// CreateLegalProceedingRequest represents the request to create a legal proceeding
type CreateLegalProceedingRequest struct {
	TaxAccountID        sharedDomain.ID      `json:"tax_account_id" validate:"required"`
	CaseNumber          string               `json:"case_number,omitempty" validate:"max=100"`
	CaseType            string               `json:"case_type" validate:"required,oneof=audit appeal dispute collection criminal lien foreclosure"`
	InitiatedBy         string               `json:"initiated_by" validate:"required,max=255"`
	TaxAuthority        string               `json:"tax_authority" validate:"required,max=255"`
	LegalRepresentative *string              `json:"legal_representative,omitempty" validate:"omitempty,max=255"`
	DisputedAmount      sharedDomain.Money   `json:"disputed_amount"`
	PenaltyAmount       sharedDomain.Money   `json:"penalty_amount"`
	InterestAmount      sharedDomain.Money   `json:"interest_amount"`
	FilingDate          time.Time            `json:"filing_date" validate:"required"`
	HearingDate         *time.Time           `json:"hearing_date,omitempty"`
	AppealDeadline      *time.Time           `json:"appeal_deadline,omitempty"`
	PaymentPlan         sharedDomain.JSONMap `json:"payment_plan,omitempty"`
	CaseDocuments       []string             `json:"case_documents,omitempty"`
	Notes               *string              `json:"notes,omitempty" validate:"omitempty,max=2000"`
	Metadata            sharedDomain.JSONMap `json:"metadata,omitempty"`
}

// UpdateLegalProceedingRequest represents the request to update a legal proceeding
type UpdateLegalProceedingRequest struct {
	Status              *string              `json:"status,omitempty" validate:"omitempty,oneof=open in_progress settled closed appealed"`
	CaseType            *string              `json:"case_type,omitempty" validate:"omitempty,oneof=audit appeal dispute collection criminal lien foreclosure"`
	LegalRepresentative *string              `json:"legal_representative,omitempty" validate:"omitempty,max=255"`
	DisputedAmount      *sharedDomain.Money  `json:"disputed_amount,omitempty"`
	PenaltyAmount       *sharedDomain.Money  `json:"penalty_amount,omitempty"`
	InterestAmount      *sharedDomain.Money  `json:"interest_amount,omitempty"`
	SettlementAmount    *sharedDomain.Money  `json:"settlement_amount,omitempty"`
	HearingDate         *time.Time           `json:"hearing_date,omitempty"`
	DecisionDate        *time.Time           `json:"decision_date,omitempty"`
	AppealDeadline      *time.Time           `json:"appeal_deadline,omitempty"`
	Outcome             *string              `json:"outcome,omitempty" validate:"omitempty,max=500"`
	PaymentPlan         sharedDomain.JSONMap `json:"payment_plan,omitempty"`
	CaseDocuments       []string             `json:"case_documents,omitempty"`
	Notes               *string              `json:"notes,omitempty" validate:"omitempty,max=2000"`
}

// ListLegalProceedingsFilters defines filters for listing legal proceedings
type ListLegalProceedingsFilters struct {
	TaxAccountID *sharedDomain.ID `json:"tax_account_id,omitempty"`
	Status       string           `json:"status,omitempty"`
	CaseType     string           `json:"case_type,omitempty"`
	Limit        int              `json:"limit,omitempty"`
	Offset       int              `json:"offset,omitempty"`
}

// === Entity Resolver Lookup Methods ===

// ============================================================================
// Phase 6 — pending→due transition
// ============================================================================
