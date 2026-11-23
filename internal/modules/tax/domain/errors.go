package domain

import "errors"

// Domain-specific errors for the tax module

// Tax Account Errors
var (
	ErrTaxAccountNotFound        = errors.New("tax account not found")
	ErrTaxAccountAlreadyExists   = errors.New("tax account already exists for this property")
	ErrTaxAccountInactive        = errors.New("tax account is not active")
	ErrInvalidTaxIdentifier      = errors.New("invalid tax identifier")
	ErrInvalidPaymentSchedule    = errors.New("invalid payment schedule for country")
	ErrCurrencyMismatch          = errors.New("currency does not match country configuration")
	ErrInvalidComplianceStatus   = errors.New("invalid compliance status")
	ErrInvalidLegalSystem        = errors.New("legal system does not match country")
	ErrInvalidAssessmentAmount   = errors.New("invalid assessment amount")
)

// Payment Errors
var (
	ErrPaymentNotFound           = errors.New("payment not found")
	ErrInvalidPaymentAmount      = errors.New("invalid payment amount")
	ErrInvalidCurrency           = errors.New("invalid currency")
	ErrInvalidPaymentMethod      = errors.New("invalid payment method")
	ErrPaymentAlreadyProcessed   = errors.New("payment already processed")
	ErrInvalidPaymentStatus      = errors.New("invalid payment status")
	ErrPaymentCancelled          = errors.New("payment has been cancelled")
	ErrInsufficientAmount        = errors.New("insufficient payment amount")
	ErrDuplicatePayment          = errors.New("duplicate payment detected")
	ErrFuturePaymentDate         = errors.New("payment date cannot be in future")
)

// Installment Errors
var (
	ErrInstallmentNotFound       = errors.New("installment not found")
	ErrInstallmentAlreadyPaid    = errors.New("installment already paid")
	ErrInstallmentCancelled      = errors.New("installment has been cancelled")
	ErrInvalidQuarter            = errors.New("invalid quarter number")
	ErrInvalidInstallmentAmount  = errors.New("invalid installment amount")
	ErrInstallmentOverdue        = errors.New("installment is overdue")
	ErrInvalidPenaltyCalculation = errors.New("invalid penalty calculation")
	ErrMissingPenalty            = errors.New("late payment should have penalty")
)

// Declaration Errors
var (
	ErrDeclarationNotFound       = errors.New("declaration not found")
	ErrDeclarationAlreadyExists  = errors.New("declaration already exists for this year")
	ErrDeclarationNotDraft       = errors.New("declaration is not in draft status")
	ErrDeclarationNotSubmitted   = errors.New("declaration is not submitted")
	ErrDeclarationOverdue        = errors.New("declaration is overdue")
	ErrInvalidDeclarationType    = errors.New("invalid declaration type")
	ErrUnsupportedDeclarationType = errors.New("declaration type not supported in this country")
	ErrInvalidPropertyValue      = errors.New("invalid property value")
	ErrInvalidRentalIncome       = errors.New("invalid rental income")
	ErrInvalidDeductions         = errors.New("invalid deductions")
	ErrAmendmentPeriodExpired    = errors.New("amendment period has expired")
	ErrMissingAmendmentReason    = errors.New("amendment reason is required")
	ErrMissingOriginalDeclaration = errors.New("original declaration reference is required for amendment")
)

// Notice Errors
var (
	ErrNoticeNotFound            = errors.New("tax notice not found")
	ErrNoticeAlreadyProcessed    = errors.New("notice already processed")
	ErrNoticeNotPending          = errors.New("notice is not in pending status")
	ErrInvalidNoticeType         = errors.New("invalid notice type")
	ErrInvalidNoticeNumber       = errors.New("invalid notice number")
	ErrNoticeOverdue             = errors.New("notice response is overdue")
	ErrInvalidAssessedAmount     = errors.New("invalid assessed amount")
	ErrInvalidPenaltyAmount      = errors.New("invalid penalty amount")
)

// Country Configuration Errors
var (
	ErrCountryNotSupported       = errors.New("country not supported")
	ErrInvalidCountryCode        = errors.New("invalid country code")
	ErrInvalidTaxRate            = errors.New("invalid tax rate")
	ErrMissingTaxConfiguration   = errors.New("tax configuration not found for country")
	ErrInvalidPaymentDeadlines   = errors.New("invalid payment deadlines configuration")
	ErrInvalidGracePeriod        = errors.New("invalid grace period")
)

// Legal Proceeding Errors
var (
	ErrLegalProceedingNotFound   = errors.New("legal proceeding not found")
	ErrInvalidProceedingType     = errors.New("invalid proceeding type")
	ErrProceedingAlreadyActive   = errors.New("legal proceeding already active for this account")
	ErrProceedingAlreadyResolved = errors.New("legal proceeding already resolved")
	ErrInvalidCaseNumber         = errors.New("invalid case number")
	ErrMissingCourtInformation   = errors.New("court information is required")
)

// Compliance Errors
var (
	ErrInvalidComplianceScore    = errors.New("compliance score must be between 0 and 100")
	ErrComplianceScoreCalculation = errors.New("error calculating compliance score")
	ErrComplianceDataIncomplete  = errors.New("insufficient data to calculate compliance score")
)

// Business Rule Errors
var (
	ErrTaxYearInvalid            = errors.New("invalid tax year")
	ErrTaxYearNotCurrent         = errors.New("tax year is not current")
	ErrTaxYearAlreadyClosed      = errors.New("tax year is already closed")
	ErrDuplicateQuarterPayment   = errors.New("payment already exists for this quarter")
	ErrOverduePaymentsExist      = errors.New("cannot be compliant with overdue payments")
	ErrInsufficientDocumentation = errors.New("insufficient documentation for compliance")
	ErrMultipleActiveAccounts    = errors.New("multiple active tax accounts for same property")
)

// Authorization Errors
var (
	ErrUnauthorizedTaxAccess     = errors.New("unauthorized access to tax account")
	ErrUnauthorizedPayment       = errors.New("unauthorized to process payment")
	ErrUnauthorizedDeclaration   = errors.New("unauthorized to submit declaration")
	ErrUnauthorizedNoticeAccess  = errors.New("unauthorized access to tax notice")
	ErrInsufficientPermissions   = errors.New("insufficient permissions for this operation")
)

// Integration Errors
var (
	ErrPropertyServiceUnavailable = errors.New("property service unavailable")
	ErrFinancialServiceUnavailable = errors.New("financial service unavailable")
	ErrPaymentGatewayError        = errors.New("payment gateway error")
	ErrTaxAuthorityAPIError       = errors.New("tax authority API error")
	ErrDocumentStorageError       = errors.New("document storage error")
	ErrNotificationServiceError   = errors.New("notification service error")
)

// Validation Errors
var (
	ErrInvalidValue              = errors.New("invalid value")
	ErrRequiredFieldMissing      = errors.New("required field is missing")
	ErrFieldTooLong              = errors.New("field value is too long")
	ErrFieldTooShort             = errors.New("field value is too short")
	ErrInvalidFormat             = errors.New("invalid format")
	ErrInvalidDateRange          = errors.New("invalid date range")
	ErrFutureDateNotAllowed      = errors.New("future date not allowed")
	ErrPastDateNotAllowed        = errors.New("past date not allowed")
)

// System Errors
var (
	ErrDatabaseConnection        = errors.New("database connection error")
	ErrDatabaseTransaction       = errors.New("database transaction error")
	ErrCacheUnavailable          = errors.New("cache service unavailable")
	ErrEventPublishingFailed     = errors.New("failed to publish domain event")
	ErrConcurrentModification    = errors.New("concurrent modification detected")
)

// Error Categories for better error handling

// IsNotFoundError checks if an error is a "not found" type error
func IsNotFoundError(err error) bool {
	return err == ErrTaxAccountNotFound ||
		   err == ErrPaymentNotFound ||
		   err == ErrInstallmentNotFound ||
		   err == ErrDeclarationNotFound ||
		   err == ErrNoticeNotFound ||
		   err == ErrLegalProceedingNotFound
}

// IsValidationError checks if an error is a validation type error
func IsValidationError(err error) bool {
	return err == ErrInvalidValue ||
		   err == ErrRequiredFieldMissing ||
		   err == ErrFieldTooLong ||
		   err == ErrFieldTooShort ||
		   err == ErrInvalidFormat ||
		   err == ErrInvalidDateRange ||
		   err == ErrInvalidPaymentAmount ||
		   err == ErrInvalidCurrency ||
		   err == ErrInvalidComplianceScore
}

// IsBusinessRuleError checks if an error is a business rule violation
func IsBusinessRuleError(err error) bool {
	return err == ErrOverduePaymentsExist ||
		   err == ErrInvalidPaymentSchedule ||
		   err == ErrCurrencyMismatch ||
		   err == ErrAmendmentPeriodExpired ||
		   err == ErrTaxYearAlreadyClosed ||
		   err == ErrDuplicateQuarterPayment
}

// IsAuthorizationError checks if an error is an authorization type error
func IsAuthorizationError(err error) bool {
	return err == ErrUnauthorizedTaxAccess ||
		   err == ErrUnauthorizedPayment ||
		   err == ErrUnauthorizedDeclaration ||
		   err == ErrUnauthorizedNoticeAccess ||
		   err == ErrInsufficientPermissions
}

// IsSystemError checks if an error is a system type error
func IsSystemError(err error) bool {
	return err == ErrDatabaseConnection ||
		   err == ErrDatabaseTransaction ||
		   err == ErrCacheUnavailable ||
		   err == ErrEventPublishingFailed ||
		   err == ErrConcurrentModification
}

// IsIntegrationError checks if an error is an integration type error
func IsIntegrationError(err error) bool {
	return err == ErrPropertyServiceUnavailable ||
		   err == ErrFinancialServiceUnavailable ||
		   err == ErrPaymentGatewayError ||
		   err == ErrTaxAuthorityAPIError ||
		   err == ErrDocumentStorageError ||
		   err == ErrNotificationServiceError
}