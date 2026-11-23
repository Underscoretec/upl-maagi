package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// TaxPayment represents a tax payment made by a taxpayer
// Note: This entity maps to the consolidated tax.tax_payments table which uses
// split columns for Money fields (e.g., payment_amount_amount, payment_amount_currency)
type TaxPayment struct {
	domain.BaseEntity
	TaxAccountID domain.ID `json:"tax_account_id"`
	PropertyID   domain.ID `json:"property_id"`
	TenantID     domain.ID `json:"tenant_id"`

	// Payment identification - DB has both payment_number (required) and payment_reference (optional)
	PaymentNumber    string `json:"payment_number"`
	PaymentReference string `json:"payment_reference"`
	ReceiptNumber    string `json:"receipt_number"`

	// Tax period
	TaxYear int  `json:"tax_year"`
	Quarter *int `json:"quarter,omitempty"`

	// Payment amount (mapped to split *_amount/*_currency columns by the sqlc repo)
	Amount domain.Money `json:"amount"`

	// Payment details
	PaymentDate   time.Time     `json:"payment_date"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	PaymentType   string        `json:"payment_type"`

	// Payer information - who made the payment
	PaidBy    string     `json:"paid_by"` // owner, agency, tenant, property_manager, other
	PayerName string     `json:"payer_name,omitempty"`
	PayerID   *domain.ID `json:"payer_id,omitempty"`

	// Status - DB column is 'status', not 'payment_status'
	PaymentStatus PaymentStatus `json:"payment_status"`

	// Penalty + interest allocation (mapped to split columns by the sqlc repo)
	PenaltyAmount  domain.Money `json:"penalty_amount"`
	InterestAmount domain.Money `json:"interest_amount"`

	// Late payment tracking
	IsLate   bool `json:"is_late"`
	DaysLate int  `json:"days_late"`

	// Processing info
	ProcessedBy *domain.ID `json:"processed_by"`

	// Notes and metadata
	Notes    string         `json:"notes"`
	Metadata domain.JSONMap `json:"metadata"`
}

// PaymentMethod represents the method used for payment
type PaymentMethod string

const (
	PaymentMethodCash         PaymentMethod = "cash"
	PaymentMethodCheck        PaymentMethod = "check"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodMobileMoney  PaymentMethod = "mobile_money"
	PaymentMethodOnline       PaymentMethod = "online"
	PaymentMethodCreditCard   PaymentMethod = "credit_card"
)

// PaymentStatus represents the status of a tax payment
type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted  PaymentStatus = "completed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunded   PaymentStatus = "refunded"
	PaymentStatusCancelled  PaymentStatus = "cancelled"
)

// TableName for TaxPayment
func (TaxPayment) TableName() string {
	return "tax.tax_payments"
}

// TaxInstallment represents an installment plan for tax payments
type TaxInstallment struct {
	domain.BaseEntity
	TaxAccountID      domain.ID         `json:"tax_account_id"`
	InstallmentNumber int               `json:"installment_number"`
	TaxYear           int               `json:"tax_year"`
	DueDate           time.Time         `json:"due_date"`
	Amount            domain.Money      `json:"amount"`
	PaidAmount        domain.Money      `json:"paid_amount"`
	Status            InstallmentStatus `json:"status"`
	PaymentDate       *time.Time        `json:"payment_date"`
	PaymentReference  *string           `json:"payment_reference"`
	PenaltyAmount     domain.Money      `json:"penalty_amount"`
	Notes             string            `json:"notes"`
	// MarkedDueAt is set by the Phase 6 cron job when the installment transitions to 'due'.
	MarkedDueAt *time.Time `json:"marked_due_at,omitempty"`
}

// InstallmentStatus represents the status of an installment
type InstallmentStatus string

const (
	InstallmentStatusPending InstallmentStatus = "pending"
	// InstallmentStatusDue is set by the daily cron job (Phase 6) when a pending
	// installment's due_date falls within the next 30 days.  The transition emits
	// TaxInstallmentDueEvent which the financial module uses to auto-create a
	// property_tax expense.
	InstallmentStatusDue       InstallmentStatus = "due"
	InstallmentStatusPaid      InstallmentStatus = "paid"
	InstallmentStatusOverdue   InstallmentStatus = "overdue"
	InstallmentStatusPartial   InstallmentStatus = "partial"
	InstallmentStatusCancelled InstallmentStatus = "cancelled"
)

// MarkDue transitions the installment from pending to due.
// Only a pending installment may be transitioned; any other source status
// returns ErrInvalidInstallmentTransition.
// The caller is responsible for persisting the change and flushing events.
func (i *TaxInstallment) MarkDue(actorID domain.ID) error {
	if i.Status != InstallmentStatusPending {
		return domain.NewDomainError(
			"invalid_installment_transition",
			"only pending installments can be transitioned to due (current status: "+string(i.Status)+")",
		)
	}
	now := time.Now().UTC()
	i.Status = InstallmentStatusDue
	i.MarkedDueAt = &now
	i.UpdatedAt = now
	i.UpdatedBy = actorID
	return nil
}

// TableName for TaxInstallment
func (TaxInstallment) TableName() string {
	return "tax.tax_installments"
}

// TaxDeclaration represents a tax declaration/filing
type TaxDeclaration struct {
	domain.BaseEntity
	TaxAccountID      domain.ID         `json:"tax_account_id"`
	PropertyID        *domain.ID        `json:"property_id,omitempty"`
	PropertyCode      string            `json:"property_code,omitempty"`
	TaxCenter         string            `json:"tax_center,omitempty"`      // Centre d'imposition (property-specific)
	AccountingPost    string            `json:"accounting_post,omitempty"` // Poste Comptable (property-specific)
	DeclarationNumber string            `json:"declaration_number"`
	FilingReference   string            `json:"filing_reference"`
	TaxYear           int               `json:"tax_year"`
	PeriodStart       time.Time         `json:"period_start"`
	PeriodEnd         time.Time         `json:"period_end"`
	DeclarationType   DeclarationType   `json:"declaration_type"`
	FilingDate        time.Time         `json:"filing_date"`
	FilingDeadline    time.Time         `json:"filing_deadline"`
	SubmittedDate     *time.Time        `json:"submitted_date"`
	Status            DeclarationStatus `json:"status"`
	DeclaredAmount    domain.Money      `json:"declared_amount"`
	AssessedAmount    domain.Money      `json:"assessed_amount"`
	PreviousArrears   domain.Money      `json:"previous_arrears"`
	Penalties         domain.Money      `json:"penalties"`
	AmendmentOf       *domain.ID        `json:"amendment_of"`
	DocumentURL       string            `json:"document_url"`
	ValidationErrors  domain.JSONMap    `json:"validation_errors"`
	SubmittedBy       *domain.ID        `json:"submitted_by"`
	ReviewedBy        *domain.ID        `json:"reviewed_by"`
	ReviewedAt        *time.Time        `json:"reviewed_at"`
	Notes             string            `json:"notes"`
}

// DeclarationType represents the type of declaration
type DeclarationType string

const (
	DeclarationTypeAnnual    DeclarationType = "annual"
	DeclarationTypeQuarterly DeclarationType = "quarterly"
	DeclarationTypeBiannual  DeclarationType = "biannual"
	DeclarationTypeInitial   DeclarationType = "initial"
	DeclarationTypeFinal     DeclarationType = "final"
	DeclarationTypeAmendment DeclarationType = "amendment"
)

// DeclarationStatus represents the status of a declaration
type DeclarationStatus string

const (
	DeclarationStatusDraft       DeclarationStatus = "draft"
	DeclarationStatusSubmitted   DeclarationStatus = "submitted"
	DeclarationStatusPending     DeclarationStatus = "pending"
	DeclarationStatusUnderReview DeclarationStatus = "under_review"
	DeclarationStatusAccepted    DeclarationStatus = "accepted"
	DeclarationStatusRejected    DeclarationStatus = "rejected"
	DeclarationStatusAmended     DeclarationStatus = "amended"
)

// TableName for TaxDeclaration
func (TaxDeclaration) TableName() string {
	return "tax.tax_declarations"
}

// TaxNotice represents official notices from tax authorities
type TaxNotice struct {
	domain.BaseEntity
	TaxAccountID     domain.ID     `json:"tax_account_id"`
	NoticeNumber     string        `json:"notice_number"`
	NoticeType       TaxNoticeType `json:"notice_type"`
	Status           NoticeStatus  `json:"status"`
	IssueDate        time.Time     `json:"issue_date"`
	DueDate          *time.Time    `json:"due_date"`
	Title            string        `json:"title"`
	Description      string        `json:"description"`
	Amount           *domain.Money `json:"amount"`
	DocumentURL      string        `json:"document_url"`
	ResponseRequired bool          `json:"response_required"`
	ResponseDate     *time.Time    `json:"response_date"`
	IssuedBy         string        `json:"issued_by"`
	ProcessedBy      *domain.ID    `json:"processed_by"`
	Notes            string        `json:"notes"`
}

// TaxNoticeType represents the type of tax notice
type TaxNoticeType string

const (
	TaxNoticeTypeAssessment TaxNoticeType = "assessment"
	TaxNoticeTypeReminder   TaxNoticeType = "reminder"
	TaxNoticeTypePenalty    TaxNoticeType = "penalty"
	TaxNoticeTypeRefund     TaxNoticeType = "refund"
	TaxNoticeTypeAudit      TaxNoticeType = "audit"
	TaxNoticeTypeCompliance TaxNoticeType = "compliance"
)

// NoticeStatus represents the status of a notice
type NoticeStatus string

const (
	NoticeStatusIssued       NoticeStatus = "issued"
	NoticeStatusDelivered    NoticeStatus = "delivered"
	NoticeStatusAcknowledged NoticeStatus = "acknowledged"
	NoticeStatusResponded    NoticeStatus = "responded"
	NoticeStatusResolved     NoticeStatus = "resolved"
	NoticeStatusExpired      NoticeStatus = "expired"
	NoticeStatusPending      NoticeStatus = "pending"
	NoticeStatusProcessed    NoticeStatus = "processed"
	NoticeStatusCancelled    NoticeStatus = "cancelled"
)

// TableName for TaxNotice
func (TaxNotice) TableName() string {
	return "tax.tax_notices"
}

// TaxLegalProceeding represents legal proceedings related to tax matters
// TaxLegalProceeding models a tax dispute/legal case. Fields mirror the tax.tax_legal_proceedings
// table (the authoritative migrated schema); the split-Money, jsonb and text[] columns are mapped
// by the sqlc repository, so they carry (ignored by the legacy AutoMigrate harness).
type TaxLegalProceeding struct {
	domain.BaseEntity
	TaxAccountID        domain.ID      `json:"tax_account_id"`
	CaseNumber          string         `json:"case_number"`
	CaseType            string         `json:"case_type"` // audit|appeal|dispute|collection|criminal|lien|foreclosure
	InitiatedBy         string         `json:"initiated_by"`
	TaxAuthority        string         `json:"tax_authority"`
	LegalRepresentative *string        `json:"legal_representative,omitempty"`
	DisputedAmount      domain.Money   `json:"disputed_amount"`
	PenaltyAmount       domain.Money   `json:"penalty_amount"`
	InterestAmount      domain.Money   `json:"interest_amount"`
	SettlementAmount    domain.Money   `json:"settlement_amount"`
	Status              string         `json:"status"` // open|in_progress|settled|closed|appealed
	FilingDate          time.Time      `json:"filing_date"`
	HearingDate         *time.Time     `json:"hearing_date,omitempty"`
	DecisionDate        *time.Time     `json:"decision_date,omitempty"`
	AppealDeadline      *time.Time     `json:"appeal_deadline,omitempty"`
	Outcome             *string        `json:"outcome,omitempty"`
	PaymentPlan         domain.JSONMap `json:"payment_plan,omitempty"`
	CaseDocuments       []string       `json:"case_documents,omitempty"`
	Notes               *string        `json:"notes,omitempty"`
	Metadata            domain.JSONMap `json:"metadata,omitempty"`
}

// TableName for TaxLegalProceeding
func (TaxLegalProceeding) TableName() string {
	return "tax.tax_legal_proceedings"
}
