package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// Payment represents a payment transaction in the system
type Payment struct {
	sharedDomain.AggregateRoot

	// Payment identification
	// Persist as `payment_number` in the DB (legacy column name). Keep JSON name as payment_reference.
	PaymentReference  string `json:"payment_reference"`
	ExternalReference string `json:"external_reference,omitempty"` // Provider's transaction ID

	// Payment details
	// Amount is stored as JSON (amount + currency). Persist to column `amount_json`
	Amount      sharedDomain.Money `json:"amount"`
	Currency    string             `json:"currency"`
	Description string             `json:"description"`

	// Payment parties
	PayerID    sharedDomain.ID `json:"payer_id"`
	PayeeID    sharedDomain.ID `json:"payee_id"`
	PayerEmail string          `json:"payer_email,omitempty"`
	PayerPhone string          `json:"payer_phone,omitempty"`

	// Payment method
	PaymentMethod   PaymentMethod          `json:"payment_method"`
	Provider        string                 `json:"provider"`
	ProviderDetails PaymentProviderDetails `json:"provider_details"`

	// Status and tracking
	Status        PaymentStatus        `json:"status"`
	StatusHistory sharedDomain.JSONRaw `json:"status_history"`

	// Timing
	InitiatedAt time.Time  `json:"initiated_at"`
	ProcessedAt *time.Time `json:"processed_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`

	// Related entities
	PropertyID *sharedDomain.ID `json:"property_id,omitempty"`
	ContractID *sharedDomain.ID `json:"contract_id,omitempty"`
	InvoiceID  *sharedDomain.ID `json:"invoice_id,omitempty"`
	// CollectionAccountID is the agency collection account (party account,
	// holder agency, purpose collection) the payment was received in; nil when
	// not recorded (cash, cheque, imports).
	CollectionAccountID *sharedDomain.ID `json:"collection_account_id,omitempty"`

	// Payment metadata
	PaymentType PaymentType          `json:"payment_type"`
	Category    string               `json:"category,omitempty"`
	Tags        []string             `json:"tags"`
	Metadata    sharedDomain.JSONRaw `json:"metadata"`

	// PaymentMethodDetails holds structured payment-method-specific data (e.g. cheque details).
	// Stored in the `payment_method_details` JSONB column.
	PaymentMethodDetails sharedDomain.JSONRaw `json:"payment_method_details,omitempty"`

	// Security and compliance
	IPAddress         string               `json:"ip_address,omitempty"`
	UserAgent         string               `json:"user_agent,omitempty"`
	DeviceFingerprint string               `json:"device_fingerprint,omitempty"`
	ComplianceChecks  sharedDomain.JSONRaw `json:"compliance_checks"`

	// Error handling
	ErrorCode     string     `json:"error_code,omitempty"`
	ErrorMessage  string     `json:"error_message,omitempty"`
	FailureReason string     `json:"failure_reason,omitempty"`
	RetryCount    int        `json:"retry_count"`
	NextRetryAt   *time.Time `json:"next_retry_at,omitempty"`
}

// PayerInfo represents information about the payer
type PayerInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone,omitempty"`
	// Alias is the payer's instant-payment alias (PI-SPI), used instead of a
	// phone number by request-to-pay rails.
	Alias       string `json:"alias,omitempty"`
	Address     string `json:"address,omitempty"`
	CountryCode string `json:"country_code,omitempty"`
}

// PaymentMethod represents the method used for payment
type PaymentMethod string

const (
	PaymentMethodCard         PaymentMethod = "card"
	PaymentMethodBankTransfer PaymentMethod = "bank_transfer"
	PaymentMethodBankDeposit  PaymentMethod = "bank_deposit"
	PaymentMethodOrangeMoney  PaymentMethod = "orange_money"
	PaymentMethodWave         PaymentMethod = "wave"
	PaymentMethodMoovMoney    PaymentMethod = "moov_money"
	PaymentMethodMTNMoney     PaymentMethod = "mtn_momo"
	// PaymentMethodPISPI is a PI-SPI instant payment (BCEAO), approved by the
	// payer in their own bank or wallet app.
	PaymentMethodPISPI  PaymentMethod = "pispi"
	PaymentMethodCrypto PaymentMethod = "crypto"
	PaymentMethodCash   PaymentMethod = "cash"
	PaymentMethodCheck  PaymentMethod = "check"
	PaymentMethodOther  PaymentMethod = "other"
)

// PaymentStatus represents the current status of a payment
type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusCompleted  PaymentStatus = "completed"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusCancelled  PaymentStatus = "cancelled"
	PaymentStatusRefunded   PaymentStatus = "refunded"
	PaymentStatusDisputed   PaymentStatus = "disputed"
	PaymentStatusExpired    PaymentStatus = "expired"
	PaymentStatusOnHold     PaymentStatus = "on_hold"
)

// PaymentType represents the type/purpose of the payment
type PaymentType string

const (
	PaymentTypeRent        PaymentType = "rent"
	PaymentTypeSale        PaymentType = "sale"
	PaymentTypeDeposit     PaymentType = "deposit"
	PaymentTypeCommission  PaymentType = "commission"
	PaymentTypeFee         PaymentType = "fee"
	PaymentTypeRefund      PaymentType = "refund"
	PaymentTypeMaintenance PaymentType = "maintenance"
	PaymentTypeUtility     PaymentType = "utility"
	PaymentTypeInsurance   PaymentType = "insurance"
	PaymentTypeDocument    PaymentType = "document"
	PaymentTypeOther       PaymentType = "other"
)

// PaymentProviderDetails contains provider-specific information
type PaymentProviderDetails struct {
	ProviderID     string               `json:"provider_id,omitempty"`
	ProviderFee    *sharedDomain.Money  `json:"provider_fee,omitempty"`
	ProcessingTime *time.Duration       `json:"processing_time,omitempty"`
	ProviderData   sharedDomain.JSONRaw `json:"provider_data"`
}

// Value implements the driver.Valuer interface so this struct can be
// persisted into a json/jsonb column via database/sql when used with GORM.
func (p PaymentProviderDetails) Value() (driver.Value, error) {
	// Marshal the struct to JSON bytes
	b, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// Scan implements the sql.Scanner interface to read JSON from the database
// into the struct fields.
func (p *PaymentProviderDetails) Scan(src interface{}) error {
	if src == nil {
		*p = PaymentProviderDetails{}
		return nil
	}
	var b []byte
	switch v := src.(type) {
	case string:
		b = []byte(v)
	case []byte:
		b = v
	default:
		return fmt.Errorf("cannot scan PaymentProviderDetails from %T", src)
	}
	return json.Unmarshal(b, p)
}

// PaymentStatusChange tracks status changes over time
type PaymentStatusChange struct {
	Status    PaymentStatus    `json:"status"`
	Timestamp time.Time        `json:"timestamp"`
	ChangedBy *sharedDomain.ID `json:"changed_by,omitempty"`
	Reason    string           `json:"reason,omitempty"`
	Details   string           `json:"details,omitempty"`
}

// ComplianceCheck represents anti-money laundering and compliance checks
type ComplianceCheck struct {
	CheckType string               `json:"check_type"`
	Result    string               `json:"result"`
	Details   sharedDomain.JSONRaw `json:"details"`
	CheckedAt time.Time            `json:"checked_at"`
	CheckedBy string               `json:"checked_by"`
}

// NewPayment creates a new payment
func NewPayment(
	amount sharedDomain.Money,
	description string,
	payerID, payeeID, tenantID sharedDomain.ID,
	paymentMethod PaymentMethod,
	provider string,
	paymentType PaymentType,
) *Payment {
	now := time.Now().UTC()

	payment := &Payment{
		AggregateRoot:    sharedDomain.NewAggregateRoot(sharedDomain.NewID(), tenantID, payerID),
		PaymentReference: generatePaymentReference(),
		Amount:           amount,
		Currency:         amount.Currency,
		Description:      description,
		PayerID:          payerID,
		PayeeID:          payeeID,
		PaymentMethod:    paymentMethod,
		Provider:         provider,
		Status:           PaymentStatusPending,
		PaymentType:      paymentType,
		InitiatedAt:      now,
		StatusHistory:    sharedDomain.JSONRaw("[]"),
		Tags:             make([]string, 0),
		Metadata:         sharedDomain.JSONRaw("{}"),
		ComplianceChecks: sharedDomain.JSONRaw("[]"),
		RetryCount:       0,
	}

	// Add initial status change
	payment.addStatusChange(PaymentStatusPending, nil, "Payment initiated", "")

	// Emit domain event
	payment.AddEvent(NewPaymentInitiatedEvent(payment.ID, payment.TenantID, payment.Amount, paymentType))

	return payment
}

// UpdateStatus updates the payment status and adds to history
func (p *Payment) UpdateStatus(newStatus PaymentStatus, changedBy *sharedDomain.ID, reason, details string) error {
	if p.Status == newStatus {
		return sharedDomain.NewDomainError("status_unchanged", "Payment status is already "+string(newStatus))
	}

	// Validate status transition
	if !p.isValidStatusTransition(p.Status, newStatus) {
		return sharedDomain.NewDomainError("invalid_status_transition",
			"Cannot change status from "+string(p.Status)+" to "+string(newStatus))
	}

	oldStatus := p.Status
	p.Status = newStatus
	p.addStatusChange(newStatus, changedBy, reason, details)

	// Update timestamps based on status
	now := time.Now().UTC()
	switch newStatus {
	case PaymentStatusProcessing:
		if p.ProcessedAt == nil {
			p.ProcessedAt = &now
		}
	case PaymentStatusCompleted:
		if p.CompletedAt == nil {
			p.CompletedAt = &now
		}
		if p.ProcessedAt == nil {
			p.ProcessedAt = &now
		}
	case PaymentStatusFailed, PaymentStatusCancelled:
		p.clearSensitiveData()
	}

	p.IncrementVersion()

	// Emit status change event
	p.AddEvent(NewPaymentStatusChangedEvent(p.ID, p.TenantID, oldStatus, newStatus, reason))

	return nil
}

// SetCompletionTime backdates the completed/processed timestamps to t — used when
// recording a HISTORICAL payment (import) so completed_at/processed_at reflect the
// real receipt date rather than the import run time. No-op unless the payment is
// completed (staged/pending payments complete later) or t is zero.
func (p *Payment) SetCompletionTime(t time.Time) {
	if p.Status != PaymentStatusCompleted || t.IsZero() {
		return
	}
	tt := t.UTC()
	p.CompletedAt = &tt
	p.ProcessedAt = &tt
	p.IncrementVersion()
}

// SetExternalReference sets the external provider reference
func (p *Payment) SetExternalReference(reference string) {
	p.ExternalReference = reference
	p.IncrementVersion()
}

// MetadataKeyNeedsReconciliation flags a recorded payment that could not be tied
// to an invoice on import (IF-11 record+flag) — money received but unattributed,
// surfaced on the reconciliation worklist. The payment itself is a real
// completed row (never dropped); it simply has no allocation.
const MetadataKeyNeedsReconciliation = "needs_reconciliation"

// MarkNeedsReconciliation flags the payment as unattributed (no invoice), with a
// reason, in Metadata. Non-destructive to existing metadata. Queryable via
// metadata->>'needs_reconciliation' = 'true' (or derivably: a manual payment
// with no payment_allocations).
func (p *Payment) MarkNeedsReconciliation(reason string) {
	m := make(map[string]interface{})
	if len(p.Metadata) > 0 {
		_ = json.Unmarshal(p.Metadata, &m)
	}
	m[MetadataKeyNeedsReconciliation] = true
	m["reconciliation_reason"] = reason
	if b, err := json.Marshal(m); err == nil {
		p.Metadata = sharedDomain.JSONRaw(b)
	}
	p.IncrementVersion()
}

// MetadataKeyGenerateReceipt records, on a payment the agency recorded, that
// its receipt PDF should be rendered as soon as the receipt is issued (the
// "generate the receipt" choice), rather than on first download.
const MetadataKeyGenerateReceipt = "generate_receipt"

// SetGenerateReceipt records the agency's choice to render the receipt PDF at
// issuance. Non-destructive to existing metadata.
func (p *Payment) SetGenerateReceipt(on bool) {
	m := make(map[string]interface{})
	if len(p.Metadata) > 0 {
		_ = json.Unmarshal(p.Metadata, &m)
	}
	m[MetadataKeyGenerateReceipt] = on
	if b, err := json.Marshal(m); err == nil {
		p.Metadata = sharedDomain.JSONRaw(b)
	}
}

// WantsReceiptDocument reports whether the receipt PDF should be rendered at
// issuance (see SetGenerateReceipt).
func (p *Payment) WantsReceiptDocument() bool {
	if len(p.Metadata) == 0 {
		return false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(p.Metadata, &m); err != nil {
		return false
	}
	on, _ := m[MetadataKeyGenerateReceipt].(bool)
	return on
}

// MetadataKeySource marks where a payment came from; MetadataSourceImport is a
// payment loaded by a data import rather than entered by a person.
const (
	MetadataKeySource    = "source"
	MetadataSourceImport = "import"
)

// SetRecordedBy records the user who entered the payment. NewPayment stamps the
// payer as creator; a payment entered by agency staff is recorded by them.
func (p *Payment) SetRecordedBy(by sharedDomain.ID) {
	if by.IsEmpty() {
		return
	}
	p.CreatedBy = by
	p.UpdatedBy = by
}

// MarkImported flags the payment as loaded by a data import.
func (p *Payment) MarkImported() {
	m := make(map[string]interface{})
	if len(p.Metadata) > 0 {
		_ = json.Unmarshal(p.Metadata, &m)
	}
	m[MetadataKeySource] = MetadataSourceImport
	if b, err := json.Marshal(m); err == nil {
		p.Metadata = sharedDomain.JSONRaw(b)
	}
}

// IsImported reports whether the payment was loaded by a data import.
func (p *Payment) IsImported() bool {
	if len(p.Metadata) == 0 {
		return false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(p.Metadata, &m); err != nil {
		return false
	}
	src, _ := m[MetadataKeySource].(string)
	return src == MetadataSourceImport
}

// RecordedBy returns the user who entered the payment, or false when there is
// none to show: an imported payment, or one recorded before the recorder was
// kept (its creator is still the payer).
func (p *Payment) RecordedBy() (sharedDomain.ID, bool) {
	if p.IsImported() || p.CreatedBy.IsEmpty() || p.CreatedBy == p.PayerID {
		return sharedDomain.ID{}, false
	}
	return p.CreatedBy, true
}

// PaidByRenter returns the renter profile id of a payment the renter started
// themselves (renter portal or payment link), or false for any other payment.
func (p *Payment) PaidByRenter() (sharedDomain.ID, bool) {
	if len(p.Metadata) == 0 {
		return sharedDomain.ID{}, false
	}
	var m map[string]interface{}
	if err := json.Unmarshal(p.Metadata, &m); err != nil {
		return sharedDomain.ID{}, false
	}
	via, _ := m["initiated_via"].(string)
	if !strings.HasPrefix(via, "renter_self_service") {
		return sharedDomain.ID{}, false
	}
	raw, _ := m["renter_id"].(string)
	id, err := sharedDomain.ParseID(raw)
	if err != nil || id.IsEmpty() {
		return sharedDomain.ID{}, false
	}
	return id, true
}

// SetProviderDetails sets provider-specific details
func (p *Payment) SetProviderDetails(details PaymentProviderDetails) {
	p.ProviderDetails = details
	p.IncrementVersion()
}

// AddComplianceCheck adds a compliance check result
func (p *Payment) AddComplianceCheck(checkType, result string, details sharedDomain.JSONRaw, checkedBy string) {
	check := ComplianceCheck{
		CheckType: checkType,
		Result:    result,
		Details:   details,
		CheckedAt: time.Now().UTC(),
		CheckedBy: checkedBy,
	}

	// Convert to JSON array for storage
	var checks []ComplianceCheck
	if len(p.ComplianceChecks) > 0 {
		_ = json.Unmarshal(p.ComplianceChecks, &checks)
	}
	checks = append(checks, check)
	if jsonBytes, err := json.Marshal(checks); err == nil {
		p.ComplianceChecks = sharedDomain.JSONRaw(jsonBytes)
	}

	p.IncrementVersion()
}

// MarkAsFailed marks the payment as failed with error details
func (p *Payment) MarkAsFailed(errorCode, errorMessage, failureReason string) error {
	p.ErrorCode = errorCode
	p.ErrorMessage = errorMessage
	p.FailureReason = failureReason

	return p.UpdateStatus(PaymentStatusFailed, nil, "Payment failed", errorMessage)
}

// ScheduleRetry schedules a retry for a failed payment
func (p *Payment) ScheduleRetry(retryAt time.Time) error {
	if p.Status != PaymentStatusFailed {
		return sharedDomain.NewDomainError("invalid_retry_state", "Can only retry failed payments")
	}

	if p.RetryCount >= 3 {
		return sharedDomain.NewDomainError("max_retries_exceeded", "Maximum retry attempts exceeded")
	}

	p.RetryCount++
	p.NextRetryAt = &retryAt
	p.Status = PaymentStatusPending
	p.ErrorCode = ""
	p.ErrorMessage = ""
	p.FailureReason = ""

	p.addStatusChange(PaymentStatusPending, nil, "Scheduled for retry", "")
	p.IncrementVersion()

	return nil
}

// Cancel cancels a pending payment
func (p *Payment) Cancel(reason string, cancelledBy *sharedDomain.ID) error {
	if p.Status != PaymentStatusPending {
		return sharedDomain.NewDomainError("cannot_cancel", "Can only cancel pending payments")
	}

	return p.UpdateStatus(PaymentStatusCancelled, cancelledBy, "Payment cancelled", reason)
}

// IsExpired checks if the payment has expired
func (p *Payment) IsExpired() bool {
	return p.ExpiresAt != nil && time.Now().UTC().After(*p.ExpiresAt)
}

// CanRetry checks if the payment can be retried
func (p *Payment) CanRetry() bool {
	return p.Status == PaymentStatusFailed && p.RetryCount < 3
}

// GetFormattedAmount returns the amount formatted for display
func (p *Payment) GetFormattedAmount() string {
	return formatMoney(p.Amount)
}

// Helper methods

func (p *Payment) addStatusChange(status PaymentStatus, changedBy *sharedDomain.ID, reason, details string) {
	change := PaymentStatusChange{
		Status:    status,
		Timestamp: time.Now().UTC(),
		ChangedBy: changedBy,
		Reason:    reason,
		Details:   details,
	}

	// Convert to JSON array for storage
	var history []PaymentStatusChange
	if len(p.StatusHistory) > 0 {
		_ = json.Unmarshal(p.StatusHistory, &history)
	}
	history = append(history, change)
	if jsonBytes, err := json.Marshal(history); err == nil {
		p.StatusHistory = sharedDomain.JSONRaw(jsonBytes)
	}
}

func (p *Payment) isValidStatusTransition(from, to PaymentStatus) bool {
	validTransitions := map[PaymentStatus][]PaymentStatus{
		PaymentStatusPending: {
			PaymentStatusProcessing,
			PaymentStatusCompleted,
			PaymentStatusFailed,
			PaymentStatusCancelled,
			PaymentStatusExpired,
		},
		PaymentStatusProcessing: {
			PaymentStatusCompleted,
			PaymentStatusFailed,
			PaymentStatusOnHold,
		},
		PaymentStatusCompleted: {
			PaymentStatusRefunded,
			PaymentStatusDisputed,
		},
		PaymentStatusFailed: {
			PaymentStatusPending, // For retries
		},
		PaymentStatusOnHold: {
			PaymentStatusProcessing,
			PaymentStatusCompleted,
			PaymentStatusFailed,
			PaymentStatusCancelled,
		},
		PaymentStatusDisputed: {
			PaymentStatusCompleted,
			PaymentStatusRefunded,
		},
	}

	allowedTransitions, exists := validTransitions[from]
	if !exists {
		return false
	}

	for _, allowed := range allowedTransitions {
		if allowed == to {
			return true
		}
	}

	return false
}

func (p *Payment) clearSensitiveData() {
	// Clear sensitive provider data if payment failed/cancelled
	// For now, just reset to empty JSON - in a real implementation
	// you'd unmarshal, modify sensitive fields, and remarshal
	p.ProviderDetails.ProviderData = sharedDomain.JSONRaw("{}")
}

func generatePaymentReference() string {
	// Generate unique payment reference
	timestamp := time.Now().Unix()
	return sharedDomain.GenerateUniqueCode("PAY", timestamp)
}

func formatMoney(money sharedDomain.Money) string {
	amount := float64(money.Amount) / 100.0 // Convert from cents
	switch money.Currency {
	case "XOF": // West African CFA franc
		return sharedDomain.FormatCurrency(amount, "FCFA", " ")
	case "EUR":
		return sharedDomain.FormatCurrency(amount, "€", "")
	case "USD":
		return sharedDomain.FormatCurrency(amount, "$", "")
	default:
		return sharedDomain.FormatCurrency(amount, money.Currency, " ")
	}
}

// ChequeDetails holds structured cheque payment data stored in payment_method_details JSONB.
type ChequeDetails struct {
	Bank       string  `json:"cheque_bank"`
	Number     string  `json:"cheque_number"`
	ScanFileID *string `json:"cheque_scan_id,omitempty"`
}

// GetChequeDetails extracts cheque-specific data from the PaymentMethodDetails JSONB field.
// Returns nil when the payment has no cheque details or the fields are empty.
func (p *Payment) GetChequeDetails() *ChequeDetails {
	if len(p.PaymentMethodDetails) == 0 {
		return nil
	}
	var details ChequeDetails
	if err := json.Unmarshal(p.PaymentMethodDetails, &details); err != nil {
		return nil
	}
	if details.Bank == "" && details.Number == "" {
		return nil
	}
	return &details
}

// SetChequeDetails encodes cheque information into the PaymentMethodDetails JSONB field.
func (p *Payment) SetChequeDetails(bank, number string, scanFileID *string) error {
	d := ChequeDetails{
		Bank:       bank,
		Number:     number,
		ScanFileID: scanFileID,
	}
	b, err := json.Marshal(d)
	if err != nil {
		return fmt.Errorf("failed to marshal cheque details: %w", err)
	}
	p.PaymentMethodDetails = sharedDomain.JSONRaw(b)
	return nil
}

// ValidPaymentMethods returns all supported payment method values.
// Callers building error messages should use this instead of hardcoding the list.
func ValidPaymentMethods() []PaymentMethod {
	return []PaymentMethod{
		PaymentMethodCard,
		PaymentMethodBankTransfer,
		PaymentMethodBankDeposit,
		PaymentMethodOrangeMoney,
		PaymentMethodWave,
		PaymentMethodMoovMoney,
		PaymentMethodMTNMoney,
		PaymentMethodPISPI,
		PaymentMethodCrypto,
		PaymentMethodCash,
		PaymentMethodCheck,
		PaymentMethodOther,
	}
}

// IsValidPaymentMethod reports whether s is a recognised payment method string.
// Comparison is case-sensitive — domain values are lowercase_snake_case.
func IsValidPaymentMethod(s string) bool {
	for _, m := range ValidPaymentMethods() {
		if string(m) == s {
			return true
		}
	}
	return false
}

// TableName returns the table name for GORM
func (Payment) TableName() string {
	return "financial.payments"
}
