package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// ============================================================================
// Event type constants
// ============================================================================

const (
	// EventTypeTaxInstallmentDue is published when a tax installment becomes due
	// and the financial module should auto-create a property_tax expense.
	// Phase 6 of the expense module subscribes to this event type.
	EventTypeTaxInstallmentDue = "tax.installment.due"
)

// TaxInstallmentDueEvent is emitted when a tax installment transitions to due
// status and an expense should be auto-created by the financial module.
//
// Phase 6 (proposal §6.3): the financial module subscribes to this event to
// auto-create a property_tax Expense so the owner statement can include it.
// This event is emitted from whichever service method marks an installment as
// due (e.g. CreateQuarterlyInstallments, a cron job, or a manual "mark due"
// admin action).
type TaxInstallmentDueEvent struct {
	domain.BaseDomainEvent
	InstallmentID     domain.ID    `json:"installment_id"`
	TaxAccountID      domain.ID    `json:"tax_account_id"`
	PropertyID        *domain.ID   `json:"property_id,omitempty"`
	OwnerID           *domain.ID   `json:"owner_id,omitempty"`
	Amount            domain.Money `json:"amount"`
	DueDate           time.Time    `json:"due_date"`
	TaxYear           int          `json:"tax_year"`
	TaxAuthority      string       `json:"tax_authority"`       // e.g. "Direction Générale des Impôts"
	InstallmentNumber int          `json:"installment_number"`  // 1, 2, 3, 4 for quarterly
	Description       string       `json:"description"`
}

// NewTaxInstallmentDueEvent creates a TaxInstallmentDueEvent.
func NewTaxInstallmentDueEvent(
	installmentID, taxAccountID, tenantID, userID domain.ID,
	propertyID, ownerID *domain.ID,
	amount domain.Money,
	dueDate time.Time,
	taxYear, installmentNumber int,
	taxAuthority, description string,
) TaxInstallmentDueEvent {
	e := TaxInstallmentDueEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			EventTypeTaxInstallmentDue,
			installmentID,
			"TaxInstallment",
			userID,
			tenantID,
		),
		InstallmentID:     installmentID,
		TaxAccountID:      taxAccountID,
		PropertyID:        propertyID,
		OwnerID:           ownerID,
		Amount:            amount,
		DueDate:           dueDate,
		TaxYear:           taxYear,
		TaxAuthority:      taxAuthority,
		InstallmentNumber: installmentNumber,
		Description:       description,
	}

	e.Payload["installment_id"] = installmentID.String()
	e.Payload["tax_account_id"] = taxAccountID.String()
	e.Payload["tax_year"] = taxYear
	e.Payload["installment_number"] = installmentNumber
	e.Payload["tax_authority"] = taxAuthority
	e.Payload["description"] = description
	if propertyID != nil {
		e.Payload["property_id"] = propertyID.String()
	}
	if ownerID != nil {
		e.Payload["owner_id"] = ownerID.String()
	}

	return e
}

// Tax Notice Events

// TaxNoticeReceivedEvent is published when a new tax notice is received
type TaxNoticeReceivedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID   domain.ID     `json:"tax_account_id"`
	NoticeNumber   string        `json:"notice_number"`
	NoticeType     TaxNoticeType `json:"notice_type"`
	AssessedAmount domain.Money  `json:"assessed_amount"`
	DueDate        time.Time     `json:"due_date"`
	IssuingAuthority string      `json:"issuing_authority"`
}

// NewTaxNoticeReceivedEvent creates a new TaxNoticeReceivedEvent
func NewTaxNoticeReceivedEvent(
	taxAccountID, tenantID, userID domain.ID,
	noticeNumber string,
	noticeType TaxNoticeType,
	assessedAmount domain.Money,
	dueDate time.Time,
	issuingAuthority string,
) TaxNoticeReceivedEvent {
	return TaxNoticeReceivedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.notice.received",
			taxAccountID,
			"TaxAccount",
			userID,
			tenantID,
		),
		TaxAccountID:     taxAccountID,
		NoticeNumber:     noticeNumber,
		NoticeType:       noticeType,
		AssessedAmount:   assessedAmount,
		DueDate:          dueDate,
		IssuingAuthority: issuingAuthority,
	}
}

// TaxAssessmentUpdatedEvent is published when tax assessment is updated
type TaxAssessmentUpdatedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID    `json:"tax_account_id"`
	OldAssessment   domain.Money `json:"old_assessment"`
	NewAssessment   domain.Money `json:"new_assessment"`
	EffectiveDate   time.Time    `json:"effective_date"`
	Reason          string       `json:"reason"`
	AssessmentDelta domain.Money `json:"assessment_delta"`
}

// NewTaxAssessmentUpdatedEvent creates a new TaxAssessmentUpdatedEvent
func NewTaxAssessmentUpdatedEvent(
	taxAccountID, tenantID, userID domain.ID,
	oldAssessment, newAssessment domain.Money,
	effectiveDate time.Time,
	reason string,
) TaxAssessmentUpdatedEvent {
	delta := domain.Money{
		Amount:   newAssessment.Amount - oldAssessment.Amount,
		Currency: newAssessment.Currency,
	}

	return TaxAssessmentUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.assessment.updated",
			taxAccountID,
			"TaxAccount",
			userID,
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		OldAssessment:   oldAssessment,
		NewAssessment:   newAssessment,
		EffectiveDate:   effectiveDate,
		Reason:          reason,
		AssessmentDelta: delta,
	}
}

// Payment Events

// TaxPaymentScheduledEvent is published when a tax payment is scheduled
type TaxPaymentScheduledEvent struct {
	domain.BaseDomainEvent
	TaxAccountID  domain.ID    `json:"tax_account_id"`
	InstallmentID domain.ID    `json:"installment_id"`
	Amount        domain.Money `json:"amount"`
	DueDate       time.Time    `json:"due_date"`
	Quarter       int          `json:"quarter"`
	TaxYear       int          `json:"tax_year"`
}

// NewTaxPaymentScheduledEvent creates a new TaxPaymentScheduledEvent
func NewTaxPaymentScheduledEvent(
	taxAccountID, installmentID, tenantID, userID domain.ID,
	amount domain.Money,
	dueDate time.Time,
	quarter, taxYear int,
) TaxPaymentScheduledEvent {
	return TaxPaymentScheduledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.payment.scheduled",
			installmentID,
			"TaxInstallment",
			userID,
			tenantID,
		),
		TaxAccountID:  taxAccountID,
		InstallmentID: installmentID,
		Amount:        amount,
		DueDate:       dueDate,
		Quarter:       quarter,
		TaxYear:       taxYear,
	}
}

// TaxInstallmentPaidEvent is published when a tax installment is paid
type TaxInstallmentPaidEvent struct {
	domain.BaseDomainEvent
	TaxAccountID  domain.ID     `json:"tax_account_id"`
	InstallmentID domain.ID     `json:"installment_id"`
	PaymentID     domain.ID     `json:"payment_id"`
	Amount        domain.Money  `json:"amount"`
	PaymentDate   time.Time     `json:"payment_date"`
	PaymentMethod PaymentMethod `json:"payment_method"`
	IsLate        bool          `json:"is_late"`
	DaysLate      int           `json:"days_late"`
	PenaltyAmount domain.Money  `json:"penalty_amount"`
}

// NewTaxInstallmentPaidEvent creates a new TaxInstallmentPaidEvent
func NewTaxInstallmentPaidEvent(
	taxAccountID, installmentID, paymentID, tenantID, userID domain.ID,
	amount domain.Money,
	paymentDate time.Time,
	paymentMethod PaymentMethod,
	isLate bool,
	daysLate int,
	penaltyAmount domain.Money,
) TaxInstallmentPaidEvent {
	return TaxInstallmentPaidEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.installment.paid",
			paymentID,
			"TaxPayment",
			userID,
			tenantID,
		),
		TaxAccountID:  taxAccountID,
		InstallmentID: installmentID,
		PaymentID:     paymentID,
		Amount:        amount,
		PaymentDate:   paymentDate,
		PaymentMethod: paymentMethod,
		IsLate:        isLate,
		DaysLate:      daysLate,
		PenaltyAmount: penaltyAmount,
	}
}

// TaxPaymentOverdueEvent is published when a tax payment becomes overdue
type TaxPaymentOverdueEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID    `json:"tax_account_id"`
	InstallmentID   domain.ID    `json:"installment_id"`
	OriginalDueDate time.Time    `json:"original_due_date"`
	DaysOverdue     int          `json:"days_overdue"`
	OverdueAmount   domain.Money `json:"overdue_amount"`
	PenaltyAmount   domain.Money `json:"penalty_amount"`
	TotalDue        domain.Money `json:"total_due"`
	GracePeriodEnded time.Time   `json:"grace_period_ended"`
}

// NewTaxPaymentOverdueEvent creates a new TaxPaymentOverdueEvent
func NewTaxPaymentOverdueEvent(
	taxAccountID, installmentID, tenantID, userID domain.ID,
	originalDueDate time.Time,
	daysOverdue int,
	overdueAmount, penaltyAmount domain.Money,
	gracePeriodEnded time.Time,
) TaxPaymentOverdueEvent {
	totalDue := domain.Money{
		Amount:   overdueAmount.Amount + penaltyAmount.Amount,
		Currency: overdueAmount.Currency,
	}

	return TaxPaymentOverdueEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.payment.overdue",
			installmentID,
			"TaxInstallment",
			userID,
			tenantID,
		),
		TaxAccountID:     taxAccountID,
		InstallmentID:    installmentID,
		OriginalDueDate:  originalDueDate,
		DaysOverdue:      daysOverdue,
		OverdueAmount:    overdueAmount,
		PenaltyAmount:    penaltyAmount,
		TotalDue:         totalDue,
		GracePeriodEnded: gracePeriodEnded,
	}
}

// Declaration Events

// TaxDeclarationSubmittedEvent is published when a tax declaration is submitted
type TaxDeclarationSubmittedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID       `json:"tax_account_id"`
	DeclarationID   domain.ID       `json:"declaration_id"`
	DeclarationType DeclarationType `json:"declaration_type"`
	TaxYear         int             `json:"tax_year"`
	DeclaredAmount  domain.Money    `json:"declared_amount"`
	PropertyValue   domain.Money    `json:"property_value"`
	RentalIncome    domain.Money    `json:"rental_income"`
	TaxableAmount   domain.Money    `json:"taxable_amount"`
	FilingDeadline  time.Time       `json:"filing_deadline"`
	IsAmendment     bool            `json:"is_amendment"`
}

// NewTaxDeclarationSubmittedEvent creates a new TaxDeclarationSubmittedEvent
func NewTaxDeclarationSubmittedEvent(
	taxAccountID, declarationID, tenantID, userID domain.ID,
	declarationType DeclarationType,
	taxYear int,
	declaredAmount, propertyValue, rentalIncome, taxableAmount domain.Money,
	filingDeadline time.Time,
	isAmendment bool,
) TaxDeclarationSubmittedEvent {
	return TaxDeclarationSubmittedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.declaration.submitted",
			declarationID,
			"TaxDeclaration",
			userID,
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		DeclarationID:   declarationID,
		DeclarationType: declarationType,
		TaxYear:         taxYear,
		DeclaredAmount:  declaredAmount,
		PropertyValue:   propertyValue,
		RentalIncome:    rentalIncome,
		TaxableAmount:   taxableAmount,
		FilingDeadline:  filingDeadline,
		IsAmendment:     isAmendment,
	}
}

// AmendmentDeclarationFiledEvent is published when an amendment declaration is filed
type AmendmentDeclarationFiledEvent struct {
	domain.BaseDomainEvent
	TaxAccountID        domain.ID    `json:"tax_account_id"`
	DeclarationID       domain.ID    `json:"declaration_id"`
	OriginalDeclarationID domain.ID  `json:"original_declaration_id"`
	OriginalAmount      domain.Money `json:"original_amount"`
	AmendedAmount       domain.Money `json:"amended_amount"`
	AmountDelta         domain.Money `json:"amount_delta"`
	Reason              string       `json:"reason"`
	TaxYear             int          `json:"tax_year"`
}

// NewAmendmentDeclarationFiledEvent creates a new AmendmentDeclarationFiledEvent
func NewAmendmentDeclarationFiledEvent(
	taxAccountID, declarationID, originalDeclarationID, tenantID, userID domain.ID,
	originalAmount, amendedAmount domain.Money,
	reason string,
	taxYear int,
) AmendmentDeclarationFiledEvent {
	delta := domain.Money{
		Amount:   amendedAmount.Amount - originalAmount.Amount,
		Currency: amendedAmount.Currency,
	}

	return AmendmentDeclarationFiledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.declaration.amendment.filed",
			declarationID,
			"TaxDeclaration",
			userID,
			tenantID,
		),
		TaxAccountID:          taxAccountID,
		DeclarationID:         declarationID,
		OriginalDeclarationID: originalDeclarationID,
		OriginalAmount:        originalAmount,
		AmendedAmount:         amendedAmount,
		AmountDelta:           delta,
		Reason:                reason,
		TaxYear:               taxYear,
	}
}

// Legal and Compliance Events

// TaxPenaltyAppliedEvent is published when a tax penalty is applied
type TaxPenaltyAppliedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID  domain.ID    `json:"tax_account_id"`
	PenaltyAmount domain.Money `json:"penalty_amount"`
	Reason        string       `json:"reason"`
	AppliedDate   time.Time    `json:"applied_date"`
	PenaltyType   string       `json:"penalty_type"` // "late_payment", "false_declaration", "non_filing"
	RelatedID     *domain.ID   `json:"related_id"`   // InstallmentID or DeclarationID
}

// NewTaxPenaltyAppliedEvent creates a new TaxPenaltyAppliedEvent
func NewTaxPenaltyAppliedEvent(
	taxAccountID, tenantID, userID domain.ID,
	penaltyAmount domain.Money,
	reason string,
	appliedDate time.Time,
	penaltyType string,
	relatedID *domain.ID,
) TaxPenaltyAppliedEvent {
	return TaxPenaltyAppliedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.penalty.applied",
			taxAccountID,
			"TaxAccount",
			userID,
			tenantID,
		),
		TaxAccountID:  taxAccountID,
		PenaltyAmount: penaltyAmount,
		Reason:        reason,
		AppliedDate:   appliedDate,
		PenaltyType:   penaltyType,
		RelatedID:     relatedID,
	}
}

// TaxClearanceObtainedEvent is published when a tax clearance is obtained
type TaxClearanceObtainedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID `json:"tax_account_id"`
	ClearanceNumber string    `json:"clearance_number"`
	ValidFrom       time.Time `json:"valid_from"`
	ValidUntil      time.Time `json:"valid_until"`
	IssuedBy        string    `json:"issued_by"`
	ClearanceType   string    `json:"clearance_type"` // "annual", "property_transfer", "general"
}

// NewTaxClearanceObtainedEvent creates a new TaxClearanceObtainedEvent
func NewTaxClearanceObtainedEvent(
	taxAccountID, tenantID, userID domain.ID,
	clearanceNumber string,
	validFrom, validUntil time.Time,
	issuedBy, clearanceType string,
) TaxClearanceObtainedEvent {
	return TaxClearanceObtainedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.clearance.obtained",
			taxAccountID,
			"TaxAccount",
			userID,
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		ClearanceNumber: clearanceNumber,
		ValidFrom:       validFrom,
		ValidUntil:      validUntil,
		IssuedBy:        issuedBy,
		ClearanceType:   clearanceType,
	}
}

// LegalProceedingInitiatedEvent is published when legal proceedings are initiated
type LegalProceedingInitiatedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID      domain.ID    `json:"tax_account_id"`
	ProceedingID      domain.ID    `json:"proceeding_id"`
	ProceedingType    string       `json:"proceeding_type"` // "court_summons", "lien", "seizure"
	CaseNumber        string       `json:"case_number"`
	OutstandingAmount domain.Money `json:"outstanding_amount"`
	InitiatedBy       string       `json:"initiated_by"`
	CourtName         string       `json:"court_name,omitempty"`
	Reason            string       `json:"reason"`
}

// NewLegalProceedingInitiatedEvent creates a new LegalProceedingInitiatedEvent
func NewLegalProceedingInitiatedEvent(
	taxAccountID, proceedingID, tenantID, userID domain.ID,
	proceedingType, caseNumber string,
	outstandingAmount domain.Money,
	initiatedBy, courtName, reason string,
) LegalProceedingInitiatedEvent {
	return LegalProceedingInitiatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.legal.proceeding.initiated",
			proceedingID,
			"TaxLegalProceeding",
			userID,
			tenantID,
		),
		TaxAccountID:      taxAccountID,
		ProceedingID:      proceedingID,
		ProceedingType:    proceedingType,
		CaseNumber:        caseNumber,
		OutstandingAmount: outstandingAmount,
		InitiatedBy:       initiatedBy,
		CourtName:         courtName,
		Reason:            reason,
	}
}

// Compliance Events

// TaxComplianceUpdatedEvent is published when tax compliance status changes
type TaxComplianceUpdatedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID         domain.ID `json:"tax_account_id"`
	OldComplianceScore   float64   `json:"old_compliance_score"`
	NewComplianceScore   float64   `json:"new_compliance_score"`
	IsCompliant          bool      `json:"is_compliant"`
	WasCompliant         bool      `json:"was_compliant"`
	PaymentScore         float64   `json:"payment_score"`
	DeclarationScore     float64   `json:"declaration_score"`
	DocumentationScore   float64   `json:"documentation_score"`
	LegalComplianceScore float64   `json:"legal_compliance_score"`
	ScoreChangeReason    string    `json:"score_change_reason"`
}

// NewTaxComplianceUpdatedEvent creates a new TaxComplianceUpdatedEvent
func NewTaxComplianceUpdatedEvent(
	taxAccountID, tenantID, userID domain.ID,
	oldScore, newScore float64,
	isCompliant, wasCompliant bool,
	paymentScore, declarationScore, documentationScore, legalScore float64,
	reason string,
) TaxComplianceUpdatedEvent {
	return TaxComplianceUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.compliance.updated",
			taxAccountID,
			"TaxAccount",
			userID,
			tenantID,
		),
		TaxAccountID:         taxAccountID,
		OldComplianceScore:   oldScore,
		NewComplianceScore:   newScore,
		IsCompliant:          isCompliant,
		WasCompliant:         wasCompliant,
		PaymentScore:         paymentScore,
		DeclarationScore:     declarationScore,
		DocumentationScore:   documentationScore,
		LegalComplianceScore: legalScore,
		ScoreChangeReason:    reason,
	}
}

// PropertyTaxAccount Events

// PropertyTaxAccountCreatedEvent is published when a new property tax account is created
type PropertyTaxAccountCreatedEvent struct {
	domain.BaseDomainEvent
	PropertyTaxAccountID domain.ID `json:"property_tax_account_id"`
	OwnerID              domain.ID `json:"owner_id"`
	JurisdictionCode     string    `json:"jurisdiction_code"`
}

// NewPropertyTaxAccountCreatedEvent creates a new PropertyTaxAccountCreatedEvent
func NewPropertyTaxAccountCreatedEvent(
	propertyTaxAccountID, ownerID, tenantID, userID domain.ID,
	jurisdictionCode string,
) PropertyTaxAccountCreatedEvent {
	return PropertyTaxAccountCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property_tax_account.created",
			propertyTaxAccountID,
			"PropertyTaxAccount",
			userID,
			tenantID,
		),
		PropertyTaxAccountID: propertyTaxAccountID,
		OwnerID:              ownerID,
		JurisdictionCode:     jurisdictionCode,
	}
}

// PropertyTaxAccountUpdatedEvent is published when a property tax account is updated
type PropertyTaxAccountUpdatedEvent struct {
	domain.BaseDomainEvent
	PropertyTaxAccountID domain.ID `json:"property_tax_account_id"`
	OwnerID              domain.ID `json:"owner_id"`
}

// NewPropertyTaxAccountUpdatedEvent creates a new PropertyTaxAccountUpdatedEvent
func NewPropertyTaxAccountUpdatedEvent(
	propertyTaxAccountID, ownerID, tenantID, userID domain.ID,
) PropertyTaxAccountUpdatedEvent {
	return PropertyTaxAccountUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property_tax_account.updated",
			propertyTaxAccountID,
			"PropertyTaxAccount",
			userID,
			tenantID,
		),
		PropertyTaxAccountID: propertyTaxAccountID,
		OwnerID:              ownerID,
	}
}

// PropertyTaxAccountNumberAccessedEvent is published when full tax account number is accessed
// Used for audit logging of sensitive data access
type PropertyTaxAccountNumberAccessedEvent struct {
	domain.BaseDomainEvent
	PropertyTaxAccountID domain.ID `json:"property_tax_account_id"`
	OwnerID              domain.ID `json:"owner_id"`
	AccessedBy           domain.ID `json:"accessed_by"`
	AccessReason         string    `json:"access_reason,omitempty"`
}

// NewPropertyTaxAccountNumberAccessedEvent creates a new PropertyTaxAccountNumberAccessedEvent
func NewPropertyTaxAccountNumberAccessedEvent(
	propertyTaxAccountID, ownerID, tenantID, accessedBy domain.ID,
	accessReason string,
) PropertyTaxAccountNumberAccessedEvent {
	return PropertyTaxAccountNumberAccessedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property_tax_account.number_accessed",
			propertyTaxAccountID,
			"PropertyTaxAccount",
			accessedBy,
			tenantID,
		),
		PropertyTaxAccountID: propertyTaxAccountID,
		OwnerID:              ownerID,
		AccessedBy:           accessedBy,
		AccessReason:         accessReason,
	}
}

// TaxAccountCreatedEvent is published when a new tax account is created
type TaxAccountCreatedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID           `json:"tax_account_id"`
	PropertyID      domain.ID           `json:"property_id"`
	OwnerID         domain.ID           `json:"owner_id"`
	TaxIdentifier   string              `json:"tax_identifier"`
	Country         string              `json:"country"`
	PaymentSchedule PaymentScheduleType `json:"payment_schedule"`
	YearlyTaxAmount domain.Money        `json:"yearly_tax_amount"`
	CurrentTaxYear  int                 `json:"current_tax_year"`
}

// NewTaxAccountCreatedEvent creates a new TaxAccountCreatedEvent
func NewTaxAccountCreatedEvent(
	taxAccountID, propertyID, ownerID, tenantID, userID domain.ID,
	taxIdentifier, country string,
	paymentSchedule PaymentScheduleType,
	yearlyTaxAmount domain.Money,
	currentTaxYear int,
) TaxAccountCreatedEvent {
	return TaxAccountCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.account.created",
			taxAccountID,
			"TaxAccount",
			userID,
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		PropertyID:      propertyID,
		OwnerID:         ownerID,
		TaxIdentifier:   taxIdentifier,
		Country:         country,
		PaymentSchedule: paymentSchedule,
		YearlyTaxAmount: yearlyTaxAmount,
		CurrentTaxYear:  currentTaxYear,
	}
}

// ============================================================================
// Tax Payment Reminder Events
// ============================================================================

// ReminderType represents the type of tax payment reminder
type ReminderType string

const (
	ReminderType7Days  ReminderType = "7_days_before"
	ReminderType3Days  ReminderType = "3_days_before"
	ReminderType1Day   ReminderType = "1_day_before"
	ReminderTypeDueDay ReminderType = "due_day"
	ReminderTypeOverdue ReminderType = "overdue"
)

// TaxPaymentReminderEvent is published when a tax payment reminder should be sent
type TaxPaymentReminderEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID    `json:"tax_account_id"`
	InstallmentID   domain.ID    `json:"installment_id"`
	OwnerID         domain.ID    `json:"owner_id"`
	OwnerName       string       `json:"owner_name"`
	OwnerEmail      string       `json:"owner_email"`
	TaxYear         int          `json:"tax_year"`
	Quarter         int          `json:"quarter"`
	DueDate         time.Time    `json:"due_date"`
	Amount          domain.Money `json:"amount"`
	PaidAmount      domain.Money `json:"paid_amount"`
	RemainingAmount domain.Money `json:"remaining_amount"`
	ReminderType    ReminderType `json:"reminder_type"`
	DaysUntilDue    int          `json:"days_until_due"`
	IsOverdue       bool         `json:"is_overdue"`
}

// NewTaxPaymentReminderEvent creates a new TaxPaymentReminderEvent
func NewTaxPaymentReminderEvent(
	taxAccountID, installmentID, ownerID, tenantID domain.ID,
	ownerName, ownerEmail string,
	taxYear, quarter int,
	dueDate time.Time,
	amount, paidAmount domain.Money,
	reminderType ReminderType,
	daysUntilDue int,
) TaxPaymentReminderEvent {
	remainingAmount := domain.Money{
		Amount:   amount.Amount - paidAmount.Amount,
		Currency: amount.Currency,
	}

	return TaxPaymentReminderEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.payment.reminder",
			installmentID,
			"TaxInstallment",
			domain.ID{}, // System triggered
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		InstallmentID:   installmentID,
		OwnerID:         ownerID,
		OwnerName:       ownerName,
		OwnerEmail:      ownerEmail,
		TaxYear:         taxYear,
		Quarter:         quarter,
		DueDate:         dueDate,
		Amount:          amount,
		PaidAmount:      paidAmount,
		RemainingAmount: remainingAmount,
		ReminderType:    reminderType,
		DaysUntilDue:    daysUntilDue,
		IsOverdue:       daysUntilDue < 0,
	}
}

// TaxPaymentOverdueEscalationEvent is published when overdue payments need escalation
type TaxPaymentOverdueEscalationEvent struct {
	domain.BaseDomainEvent
	TaxAccountID     domain.ID    `json:"tax_account_id"`
	InstallmentID    domain.ID    `json:"installment_id"`
	OwnerID          domain.ID    `json:"owner_id"`
	OwnerName        string       `json:"owner_name"`
	TaxYear          int          `json:"tax_year"`
	Quarter          int          `json:"quarter"`
	OriginalDueDate  time.Time    `json:"original_due_date"`
	DaysOverdue      int          `json:"days_overdue"`
	OverdueAmount    domain.Money `json:"overdue_amount"`
	PenaltyAmount    domain.Money `json:"penalty_amount"`
	TotalDue         domain.Money `json:"total_due"`
	EscalationLevel  int          `json:"escalation_level"` // 1=warning, 2=notice, 3=legal
	PreviousReminders int         `json:"previous_reminders"`
}

// NewTaxPaymentOverdueEscalationEvent creates a new TaxPaymentOverdueEscalationEvent
func NewTaxPaymentOverdueEscalationEvent(
	taxAccountID, installmentID, ownerID, tenantID domain.ID,
	ownerName string,
	taxYear, quarter int,
	originalDueDate time.Time,
	daysOverdue int,
	overdueAmount, penaltyAmount domain.Money,
	escalationLevel, previousReminders int,
) TaxPaymentOverdueEscalationEvent {
	totalDue := domain.Money{
		Amount:   overdueAmount.Amount + penaltyAmount.Amount,
		Currency: overdueAmount.Currency,
	}

	return TaxPaymentOverdueEscalationEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.payment.overdue.escalation",
			installmentID,
			"TaxInstallment",
			domain.ID{}, // System triggered
			tenantID,
		),
		TaxAccountID:      taxAccountID,
		InstallmentID:     installmentID,
		OwnerID:           ownerID,
		OwnerName:         ownerName,
		TaxYear:           taxYear,
		Quarter:           quarter,
		OriginalDueDate:   originalDueDate,
		DaysOverdue:       daysOverdue,
		OverdueAmount:     overdueAmount,
		PenaltyAmount:     penaltyAmount,
		TotalDue:          totalDue,
		EscalationLevel:   escalationLevel,
		PreviousReminders: previousReminders,
	}
}

// TaxReminderSentEvent is published when a reminder notification was actually sent
type TaxReminderSentEvent struct {
	domain.BaseDomainEvent
	TaxAccountID    domain.ID    `json:"tax_account_id"`
	InstallmentID   domain.ID    `json:"installment_id"`
	OwnerID         domain.ID    `json:"owner_id"`
	ReminderType    ReminderType `json:"reminder_type"`
	Channel         string       `json:"channel"` // email, sms, push
	SentAt          time.Time    `json:"sent_at"`
	NotificationID  string       `json:"notification_id"`
}

// NewTaxReminderSentEvent creates a new TaxReminderSentEvent
func NewTaxReminderSentEvent(
	taxAccountID, installmentID, ownerID, tenantID domain.ID,
	reminderType ReminderType,
	channel string,
	notificationID string,
) TaxReminderSentEvent {
	return TaxReminderSentEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.reminder.sent",
			installmentID,
			"TaxInstallment",
			domain.ID{}, // System triggered
			tenantID,
		),
		TaxAccountID:   taxAccountID,
		InstallmentID:  installmentID,
		OwnerID:        ownerID,
		ReminderType:   reminderType,
		Channel:        channel,
		SentAt:         time.Now(),
		NotificationID: notificationID,
	}
}