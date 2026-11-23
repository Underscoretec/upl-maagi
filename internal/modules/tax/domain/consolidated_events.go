package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Property Tax Assessment Events

// PropertyTaxAssessmentCreatedEvent is published when a new property tax assessment is created
type PropertyTaxAssessmentCreatedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID     domain.ID    `json:"tax_account_id"`
	AssessmentID     domain.ID    `json:"assessment_id"`
	PropertyID       domain.ID    `json:"property_id"`
	AssessmentNumber string       `json:"assessment_number"`
	TaxYear          int          `json:"tax_year"`
	TaxPeriod        TaxPeriod    `json:"tax_period"`
	AssessedValue    domain.Money `json:"assessed_value"`
	TaxRate          float64      `json:"tax_rate"`
	TaxAmount        domain.Money `json:"tax_amount"`
	DueDate          time.Time    `json:"due_date"`
	TaxAuthority     string       `json:"tax_authority"`
	OwnerID          *domain.ID   `json:"owner_id"`
}

// NewPropertyTaxAssessmentCreatedEvent creates a new PropertyTaxAssessmentCreatedEvent
func NewPropertyTaxAssessmentCreatedEvent(
	taxAccountID, assessmentID, propertyID, tenantID, userID domain.ID,
	assessmentNumber string,
	taxYear int,
	taxPeriod TaxPeriod,
	assessedValue, taxAmount domain.Money,
	taxRate float64,
	dueDate time.Time,
	taxAuthority string,
	ownerID *domain.ID,
) PropertyTaxAssessmentCreatedEvent {
	return PropertyTaxAssessmentCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.assessment.created",
			assessmentID,
			"PropertyTaxAssessment",
			userID,
			tenantID,
		),
		TaxAccountID:     taxAccountID,
		AssessmentID:     assessmentID,
		PropertyID:       propertyID,
		AssessmentNumber: assessmentNumber,
		TaxYear:          taxYear,
		TaxPeriod:        taxPeriod,
		AssessedValue:    assessedValue,
		TaxRate:          taxRate,
		TaxAmount:        taxAmount,
		DueDate:          dueDate,
		TaxAuthority:     taxAuthority,
		OwnerID:          ownerID,
	}
}

// PropertyTaxAssessmentExemptionAppliedEvent is published when an exemption is applied to an assessment
type PropertyTaxAssessmentExemptionAppliedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID     domain.ID    `json:"tax_account_id"`
	AssessmentID     domain.ID    `json:"assessment_id"`
	PropertyID       domain.ID    `json:"property_id"`
	ExemptionType    string       `json:"exemption_type"`
	ExemptionAmount  domain.Money `json:"exemption_amount"`
	OldFinalAmount   domain.Money `json:"old_final_amount"`
	NewFinalAmount   domain.Money `json:"new_final_amount"`
	AmountSaved      domain.Money `json:"amount_saved"`
	AppliedDate      time.Time    `json:"applied_date"`
}

// NewPropertyTaxAssessmentExemptionAppliedEvent creates a new PropertyTaxAssessmentExemptionAppliedEvent
func NewPropertyTaxAssessmentExemptionAppliedEvent(
	taxAccountID, assessmentID, propertyID, tenantID, userID domain.ID,
	exemptionType string,
	exemptionAmount, oldFinalAmount, newFinalAmount domain.Money,
) PropertyTaxAssessmentExemptionAppliedEvent {
	amountSaved := domain.Money{
		Amount:   oldFinalAmount.Amount - newFinalAmount.Amount,
		Currency: oldFinalAmount.Currency,
	}

	return PropertyTaxAssessmentExemptionAppliedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.assessment.exemption.applied",
			assessmentID,
			"PropertyTaxAssessment",
			userID,
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		AssessmentID:    assessmentID,
		PropertyID:      propertyID,
		ExemptionType:   exemptionType,
		ExemptionAmount: exemptionAmount,
		OldFinalAmount:  oldFinalAmount,
		NewFinalAmount:  newFinalAmount,
		AmountSaved:     amountSaved,
		AppliedDate:     time.Now(),
	}
}

// PropertyTaxPaymentRecordedEvent is published when a payment is recorded against an assessment
type PropertyTaxPaymentRecordedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID     domain.ID     `json:"tax_account_id"`
	AssessmentID     domain.ID     `json:"assessment_id"`
	PaymentID        domain.ID     `json:"payment_id"`
	PropertyID       domain.ID     `json:"property_id"`
	PaymentAmount    domain.Money  `json:"payment_amount"`
	PaymentMethod    PaymentMethod `json:"payment_method"`
	PaymentDate      time.Time     `json:"payment_date"`
	PaidBy           string        `json:"paid_by"`
	PayerName        *string       `json:"payer_name"`
	OldBalance       domain.Money  `json:"old_balance"`
	NewBalance       domain.Money  `json:"new_balance"`
	OldPaymentStatus TaxPaymentStatus `json:"old_payment_status"`
	NewPaymentStatus TaxPaymentStatus `json:"new_payment_status"`
	IsFullyPaid      bool          `json:"is_fully_paid"`
}

// NewPropertyTaxPaymentRecordedEvent creates a new PropertyTaxPaymentRecordedEvent
func NewPropertyTaxPaymentRecordedEvent(
	taxAccountID, assessmentID, paymentID, propertyID, tenantID, userID domain.ID,
	paymentAmount, oldBalance, newBalance domain.Money,
	paymentMethod PaymentMethod,
	paymentDate time.Time,
	paidBy string,
	payerName *string,
	oldPaymentStatus, newPaymentStatus TaxPaymentStatus,
) PropertyTaxPaymentRecordedEvent {
	return PropertyTaxPaymentRecordedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.payment.recorded",
			paymentID,
			"TaxPayment",
			userID,
			tenantID,
		),
		TaxAccountID:     taxAccountID,
		AssessmentID:     assessmentID,
		PaymentID:        paymentID,
		PropertyID:       propertyID,
		PaymentAmount:    paymentAmount,
		PaymentMethod:    paymentMethod,
		PaymentDate:      paymentDate,
		PaidBy:           paidBy,
		PayerName:        payerName,
		OldBalance:       oldBalance,
		NewBalance:       newBalance,
		OldPaymentStatus: oldPaymentStatus,
		NewPaymentStatus: newPaymentStatus,
		IsFullyPaid:      newBalance.Amount == 0,
	}
}

// PropertyTaxAppealFiledEvent is published when an appeal is filed for an assessment
type PropertyTaxAppealFiledEvent struct {
	domain.BaseDomainEvent
	TaxAccountID     domain.ID `json:"tax_account_id"`
	AssessmentID     domain.ID `json:"assessment_id"`
	PropertyID       domain.ID `json:"property_id"`
	AppealReference  string    `json:"appeal_reference"`
	AppealDate       time.Time `json:"appeal_date"`
	DisputedAmount   domain.Money `json:"disputed_amount"`
	AppealReason     string    `json:"appeal_reason"`
	FiledBy          string    `json:"filed_by"`
}

// NewPropertyTaxAppealFiledEvent creates a new PropertyTaxAppealFiledEvent
func NewPropertyTaxAppealFiledEvent(
	taxAccountID, assessmentID, propertyID, tenantID, userID domain.ID,
	appealReference string,
	appealDate time.Time,
	disputedAmount domain.Money,
	appealReason, filedBy string,
) PropertyTaxAppealFiledEvent {
	return PropertyTaxAppealFiledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.appeal.filed",
			assessmentID,
			"PropertyTaxAssessment",
			userID,
			tenantID,
		),
		TaxAccountID:    taxAccountID,
		AssessmentID:    assessmentID,
		PropertyID:      propertyID,
		AppealReference: appealReference,
		AppealDate:      appealDate,
		DisputedAmount:  disputedAmount,
		AppealReason:    appealReason,
		FiledBy:         filedBy,
	}
}

// Property Manager Events

// PropertyManagerTaxAccessGrantedEvent is published when a property manager is granted access to tax accounts
type PropertyManagerTaxAccessGrantedEvent struct {
	domain.BaseDomainEvent
	PropertyManagerID domain.ID   `json:"property_manager_id"`
	OwnerID           domain.ID   `json:"owner_id"`
	TaxAccountIDs     []domain.ID `json:"tax_account_ids"`
	PropertyIDs       []domain.ID `json:"property_ids"`
	GrantedBy         domain.ID   `json:"granted_by"`
	GrantedDate       time.Time   `json:"granted_date"`
	AccessLevel       string      `json:"access_level"` // "read", "read_write", "full"
}

// NewPropertyManagerTaxAccessGrantedEvent creates a new PropertyManagerTaxAccessGrantedEvent
func NewPropertyManagerTaxAccessGrantedEvent(
	propertyManagerID, ownerID, tenantID, grantedBy domain.ID,
	taxAccountIDs, propertyIDs []domain.ID,
	accessLevel string,
) PropertyManagerTaxAccessGrantedEvent {
	return PropertyManagerTaxAccessGrantedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.manager.access.granted",
			propertyManagerID,
			"PropertyManager",
			grantedBy,
			tenantID,
		),
		PropertyManagerID: propertyManagerID,
		OwnerID:           ownerID,
		TaxAccountIDs:     taxAccountIDs,
		PropertyIDs:       propertyIDs,
		GrantedBy:         grantedBy,
		GrantedDate:       time.Now(),
		AccessLevel:       accessLevel,
	}
}

// PropertyManagerTaxAccessRevokedEvent is published when property manager access is revoked
type PropertyManagerTaxAccessRevokedEvent struct {
	domain.BaseDomainEvent
	PropertyManagerID domain.ID   `json:"property_manager_id"`
	OwnerID           domain.ID   `json:"owner_id"`
	TaxAccountIDs     []domain.ID `json:"tax_account_ids"`
	PropertyIDs       []domain.ID `json:"property_ids"`
	RevokedBy         domain.ID   `json:"revoked_by"`
	RevokedDate       time.Time   `json:"revoked_date"`
	Reason            string      `json:"reason"`
}

// NewPropertyManagerTaxAccessRevokedEvent creates a new PropertyManagerTaxAccessRevokedEvent
func NewPropertyManagerTaxAccessRevokedEvent(
	propertyManagerID, ownerID, tenantID, revokedBy domain.ID,
	taxAccountIDs, propertyIDs []domain.ID,
	reason string,
) PropertyManagerTaxAccessRevokedEvent {
	return PropertyManagerTaxAccessRevokedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.manager.access.revoked",
			propertyManagerID,
			"PropertyManager",
			revokedBy,
			tenantID,
		),
		PropertyManagerID: propertyManagerID,
		OwnerID:           ownerID,
		TaxAccountIDs:     taxAccountIDs,
		PropertyIDs:       propertyIDs,
		RevokedBy:         revokedBy,
		RevokedDate:       time.Now(),
		Reason:            reason,
	}
}

// Tax Compliance Events

// OwnerTaxComplianceUpdatedEvent is published when an owner's overall tax compliance changes
type OwnerTaxComplianceUpdatedEvent struct {
	domain.BaseDomainEvent
	OwnerID              domain.ID   `json:"owner_id"`
	TaxAccountIDs        []domain.ID `json:"tax_account_ids"`
	PropertyIDs          []domain.ID `json:"property_ids"`
	OldComplianceScore   float64     `json:"old_compliance_score"`
	NewComplianceScore   float64     `json:"new_compliance_score"`
	IsCompliant          bool        `json:"is_compliant"`
	WasCompliant         bool        `json:"was_compliant"`
	OverdueAssessments   int         `json:"overdue_assessments"`
	TotalOutstanding     domain.Money `json:"total_outstanding"`
	ComplianceThreshold  float64     `json:"compliance_threshold"`
	UpdateReason         string      `json:"update_reason"`
	PropertyManagerID    *domain.ID  `json:"property_manager_id,omitempty"`
}

// NewOwnerTaxComplianceUpdatedEvent creates a new OwnerTaxComplianceUpdatedEvent
func NewOwnerTaxComplianceUpdatedEvent(
	ownerID, tenantID, userID domain.ID,
	taxAccountIDs, propertyIDs []domain.ID,
	oldScore, newScore float64,
	isCompliant, wasCompliant bool,
	overdueAssessments int,
	totalOutstanding domain.Money,
	complianceThreshold float64,
	updateReason string,
	propertyManagerID *domain.ID,
) OwnerTaxComplianceUpdatedEvent {
	return OwnerTaxComplianceUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.owner.compliance.updated",
			ownerID,
			"Owner",
			userID,
			tenantID,
		),
		OwnerID:             ownerID,
		TaxAccountIDs:       taxAccountIDs,
		PropertyIDs:         propertyIDs,
		OldComplianceScore:  oldScore,
		NewComplianceScore:  newScore,
		IsCompliant:         isCompliant,
		WasCompliant:        wasCompliant,
		OverdueAssessments:  overdueAssessments,
		TotalOutstanding:    totalOutstanding,
		ComplianceThreshold: complianceThreshold,
		UpdateReason:        updateReason,
		PropertyManagerID:   propertyManagerID,
	}
}

// Tax Reminder and Notification Events

// TaxPaymentReminderScheduledEvent is published when a tax payment reminder is scheduled
type TaxPaymentReminderScheduledEvent struct {
	domain.BaseDomainEvent
	TaxAccountID      domain.ID   `json:"tax_account_id"`
	AssessmentID      domain.ID   `json:"assessment_id"`
	PropertyID        domain.ID   `json:"property_id"`
	OwnerID           domain.ID   `json:"owner_id"`
	ReminderType      string      `json:"reminder_type"` // "payment_due", "overdue", "final_notice"
	DueDate           time.Time   `json:"due_date"`
	Amount            domain.Money `json:"amount"`
	DaysUntilDue      int         `json:"days_until_due"`
	Recipients        []string    `json:"recipients"`
	PropertyManagerID *domain.ID  `json:"property_manager_id,omitempty"`
	ScheduledFor      time.Time   `json:"scheduled_for"`
}

// NewTaxPaymentReminderScheduledEvent creates a new TaxPaymentReminderScheduledEvent
func NewTaxPaymentReminderScheduledEvent(
	taxAccountID, assessmentID, propertyID, ownerID, tenantID, userID domain.ID,
	reminderType string,
	dueDate time.Time,
	amount domain.Money,
	daysUntilDue int,
	recipients []string,
	propertyManagerID *domain.ID,
	scheduledFor time.Time,
) TaxPaymentReminderScheduledEvent {
	return TaxPaymentReminderScheduledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.payment.reminder.scheduled",
			assessmentID,
			"PropertyTaxAssessment",
			userID,
			tenantID,
		),
		TaxAccountID:      taxAccountID,
		AssessmentID:      assessmentID,
		PropertyID:        propertyID,
		OwnerID:           ownerID,
		ReminderType:      reminderType,
		DueDate:           dueDate,
		Amount:            amount,
		DaysUntilDue:      daysUntilDue,
		Recipients:        recipients,
		PropertyManagerID: propertyManagerID,
		ScheduledFor:      scheduledFor,
	}
}

// Tax Delinquency Events

// PropertyTaxDelinquencyInitiatedEvent is published when tax delinquency proceedings begin
type PropertyTaxDelinquencyInitiatedEvent struct {
	domain.BaseDomainEvent
	TaxAccountID       domain.ID    `json:"tax_account_id"`
	AssessmentID       domain.ID    `json:"assessment_id"`
	PropertyID         domain.ID    `json:"property_id"`
	OwnerID            domain.ID    `json:"owner_id"`
	DelinquencyAmount  domain.Money `json:"delinquency_amount"`
	PenaltyAmount      domain.Money `json:"penalty_amount"`
	InterestAmount     domain.Money `json:"interest_amount"`
	TotalOwed          domain.Money `json:"total_owed"`
	OriginalDueDate    time.Time    `json:"original_due_date"`
	DaysDelinquent     int          `json:"days_delinquent"`
	DelinquencyType    string       `json:"delinquency_type"` // "late_payment", "non_payment", "partial_payment"
	NextAction         string       `json:"next_action"`      // "lien", "foreclosure", "collection"
	NextActionDate     time.Time    `json:"next_action_date"`
	PropertyManagerID  *domain.ID   `json:"property_manager_id,omitempty"`
}

// NewPropertyTaxDelinquencyInitiatedEvent creates a new PropertyTaxDelinquencyInitiatedEvent
func NewPropertyTaxDelinquencyInitiatedEvent(
	taxAccountID, assessmentID, propertyID, ownerID, tenantID, userID domain.ID,
	delinquencyAmount, penaltyAmount, interestAmount domain.Money,
	originalDueDate time.Time,
	daysDelinquent int,
	delinquencyType, nextAction string,
	nextActionDate time.Time,
	propertyManagerID *domain.ID,
) PropertyTaxDelinquencyInitiatedEvent {
	totalOwed := domain.Money{
		Amount:   delinquencyAmount.Amount + penaltyAmount.Amount + interestAmount.Amount,
		Currency: delinquencyAmount.Currency,
	}

	return PropertyTaxDelinquencyInitiatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.property.delinquency.initiated",
			assessmentID,
			"PropertyTaxAssessment",
			userID,
			tenantID,
		),
		TaxAccountID:      taxAccountID,
		AssessmentID:      assessmentID,
		PropertyID:        propertyID,
		OwnerID:           ownerID,
		DelinquencyAmount: delinquencyAmount,
		PenaltyAmount:     penaltyAmount,
		InterestAmount:    interestAmount,
		TotalOwed:         totalOwed,
		OriginalDueDate:   originalDueDate,
		DaysDelinquent:    daysDelinquent,
		DelinquencyType:   delinquencyType,
		NextAction:        nextAction,
		NextActionDate:    nextActionDate,
		PropertyManagerID: propertyManagerID,
	}
}

// Multi-Tenant Security Events

// UnauthorizedTaxAccessAttemptedEvent is published when unauthorized access to tax data is attempted
type UnauthorizedTaxAccessAttemptedEvent struct {
	domain.BaseDomainEvent
	AttemptedResourceID   domain.ID `json:"attempted_resource_id"`
	AttemptedResourceType string    `json:"attempted_resource_type"` // "TaxAccount", "PropertyTaxAssessment", "TaxPayment"
	UserID                domain.ID `json:"user_id"`
	AttemptedTenantID     domain.ID `json:"attempted_tenant_id"`
	ActualTenantID        domain.ID `json:"actual_tenant_id"`
	IPAddress             string    `json:"ip_address"`
	UserAgent             string    `json:"user_agent"`
	AttemptedAction       string    `json:"attempted_action"` // "read", "write", "delete"
	AttemptTime           time.Time `json:"attempt_time"`
	AccessDeniedReason    string    `json:"access_denied_reason"`
}

// NewUnauthorizedTaxAccessAttemptedEvent creates a new UnauthorizedTaxAccessAttemptedEvent
func NewUnauthorizedTaxAccessAttemptedEvent(
	attemptedResourceID, userID, attemptedTenantID, actualTenantID domain.ID,
	attemptedResourceType, attemptedAction, accessDeniedReason string,
	ipAddress, userAgent string,
) UnauthorizedTaxAccessAttemptedEvent {
	return UnauthorizedTaxAccessAttemptedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.security.unauthorized.access.attempted",
			attemptedResourceID,
			attemptedResourceType,
			userID,
			actualTenantID, // Use the actual tenant for the event
		),
		AttemptedResourceID:   attemptedResourceID,
		AttemptedResourceType: attemptedResourceType,
		UserID:                userID,
		AttemptedTenantID:     attemptedTenantID,
		ActualTenantID:        actualTenantID,
		IPAddress:             ipAddress,
		UserAgent:             userAgent,
		AttemptedAction:       attemptedAction,
		AttemptTime:           time.Now(),
		AccessDeniedReason:    accessDeniedReason,
	}
}

// Bulk Operations Events

// BulkTaxAssessmentsCreatedEvent is published when multiple tax assessments are created in bulk
type BulkTaxAssessmentsCreatedEvent struct {
	domain.BaseDomainEvent
	OwnerID           domain.ID   `json:"owner_id"`
	PropertyIDs       []domain.ID `json:"property_ids"`
	AssessmentIDs     []domain.ID `json:"assessment_ids"`
	TaxYear           int         `json:"tax_year"`
	TotalAssessments  int         `json:"total_assessments"`
	TotalTaxAmount    domain.Money `json:"total_tax_amount"`
	PropertyManagerID *domain.ID  `json:"property_manager_id,omitempty"`
	CreatedBy         domain.ID   `json:"created_by"`
	BulkOperationID   string      `json:"bulk_operation_id"`
}

// NewBulkTaxAssessmentsCreatedEvent creates a new BulkTaxAssessmentsCreatedEvent
func NewBulkTaxAssessmentsCreatedEvent(
	ownerID, tenantID, createdBy domain.ID,
	propertyIDs, assessmentIDs []domain.ID,
	taxYear int,
	totalTaxAmount domain.Money,
	propertyManagerID *domain.ID,
	bulkOperationID string,
) BulkTaxAssessmentsCreatedEvent {
	return BulkTaxAssessmentsCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(
			"tax.bulk.assessments.created",
			ownerID,
			"Owner",
			createdBy,
			tenantID,
		),
		OwnerID:           ownerID,
		PropertyIDs:       propertyIDs,
		AssessmentIDs:     assessmentIDs,
		TaxYear:           taxYear,
		TotalAssessments:  len(assessmentIDs),
		TotalTaxAmount:    totalTaxAmount,
		PropertyManagerID: propertyManagerID,
		CreatedBy:         createdBy,
		BulkOperationID:   bulkOperationID,
	}
}