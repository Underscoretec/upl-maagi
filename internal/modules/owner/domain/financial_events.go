package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Owner Financial Events
const (
	// Statement Events
	OwnerStatementIssuedEventType    = "owner.financial.statement_issued"
	OwnerStatementSentEventType      = "owner.financial.statement_sent"
	OwnerStatementViewedEventType    = "owner.financial.statement_viewed"
	OwnerStatementPaidEventType      = "owner.financial.statement_paid"
	OwnerStatementDisputedEventType  = "owner.financial.statement_disputed"
	OwnerStatementCancelledEventType = "owner.financial.statement_cancelled"

	// Payment Wave Events
	PaymentWaveScheduledEventType = "owner.financial.payment_wave_scheduled"
	PaymentWaveProcessedEventType = "owner.financial.payment_wave_processed"
	PaymentWaveCompletedEventType = "owner.financial.payment_wave_completed"
	PaymentWaveFailedEventType    = "owner.financial.payment_wave_failed"

	// Financial Entry Events
	RentalIncomeRecordedEventType = "owner.financial.rental_income_recorded"
	ExpenseRecordedEventType      = "owner.financial.expense_recorded"
	ExpenseApprovedEventType      = "owner.financial.expense_approved"
	AdjustmentRecordedEventType   = "owner.financial.adjustment_recorded"
	AdjustmentApprovedEventType   = "owner.financial.adjustment_approved"

	// Balance Events
	OwnerBalanceUpdatedEventType = "owner.financial.balance_updated"
	MinimumBalanceAlertEventType = "owner.financial.minimum_balance_alert"
)

// ========== Statement Events ==========

// OwnerStatementIssuedEvent is fired when a statement is issued
type OwnerStatementIssuedEvent struct {
	domain.BaseDomainEvent
	StatementID     domain.ID          `json:"statement_id"`
	OwnerID         domain.ID          `json:"owner_id"`
	StatementNumber string             `json:"statement_number"`
	StatementType   OwnerStatementType `json:"statement_type"`
	Period          StatementPeriod    `json:"period"`
	GrossIncome     domain.Money       `json:"gross_income"`
	TotalExpenses   domain.Money       `json:"total_expenses"`
	Commission      domain.Money       `json:"commission"`
	NetAmount       domain.Money       `json:"net_amount"`
	AmountDue       domain.Money       `json:"amount_due"`
	IssuedDate      time.Time          `json:"issued_date"`
	DueDate         time.Time          `json:"due_date"`
}

func NewOwnerStatementIssuedEvent(
	statementID, ownerID, tenantID, userID domain.ID,
	statementNumber string,
	statementType OwnerStatementType,
	period StatementPeriod,
	grossIncome, totalExpenses, commission, netAmount, amountDue domain.Money,
	issuedDate, dueDate time.Time,
) OwnerStatementIssuedEvent {
	event := OwnerStatementIssuedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementIssuedEventType, statementID, "owner_statement", userID, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		StatementNumber: statementNumber,
		StatementType:   statementType,
		Period:          period,
		GrossIncome:     grossIncome,
		TotalExpenses:   totalExpenses,
		Commission:      commission,
		NetAmount:       netAmount,
		AmountDue:       amountDue,
		IssuedDate:      issuedDate,
		DueDate:         dueDate,
	}
	event.Payload["owner_id"] = ownerID.String()
	event.Payload["statement_number"] = statementNumber
	event.Payload["amount_due"] = amountDue
	event.Payload["period"] = period
	return event
}

// OwnerStatementSentEvent is fired when a statement is sent to the owner
type OwnerStatementSentEvent struct {
	domain.BaseDomainEvent
	StatementID     domain.ID `json:"statement_id"`
	OwnerID         domain.ID `json:"owner_id"`
	StatementNumber string    `json:"statement_number"`
	RecipientEmail  string    `json:"recipient_email"`
	DeliveryMethod  string    `json:"delivery_method"`
	SentDate        time.Time `json:"sent_date"`
}

func NewOwnerStatementSentEvent(
	statementID, ownerID, tenantID, userID domain.ID,
	statementNumber, recipientEmail, deliveryMethod string,
	sentDate time.Time,
) OwnerStatementSentEvent {
	event := OwnerStatementSentEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerStatementSentEventType, statementID, "owner_statement", userID, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		StatementNumber: statementNumber,
		RecipientEmail:  recipientEmail,
		DeliveryMethod:  deliveryMethod,
		SentDate:        sentDate,
	}
	event.Payload["owner_id"] = ownerID.String()
	event.Payload["delivery_method"] = deliveryMethod
	event.Payload["sent_date"] = sentDate.Format(time.RFC3339)
	return event
}

// OwnerStatementPaidEvent is fired when a statement is marked as paid
type OwnerStatementPaidEvent struct {
	domain.BaseDomainEvent
	StatementID      domain.ID    `json:"statement_id"`
	OwnerID          domain.ID    `json:"owner_id"`
	StatementNumber  string       `json:"statement_number"`
	PaymentID        domain.ID    `json:"payment_id"`
	PaymentMethod    string       `json:"payment_method"`
	PaymentReference string       `json:"payment_reference"`
	AmountPaid       domain.Money `json:"amount_paid"`
	PaidDate         time.Time    `json:"paid_date"`
}

func NewOwnerStatementPaidEvent(
	statementID, ownerID, paymentID, tenantID, userID domain.ID,
	statementNumber, paymentMethod, paymentReference string,
	amountPaid domain.Money,
	paidDate time.Time,
) OwnerStatementPaidEvent {
	event := OwnerStatementPaidEvent{
		BaseDomainEvent:  domain.NewBaseDomainEvent(OwnerStatementPaidEventType, statementID, "owner_statement", userID, tenantID),
		StatementID:      statementID,
		OwnerID:          ownerID,
		StatementNumber:  statementNumber,
		PaymentID:        paymentID,
		PaymentMethod:    paymentMethod,
		PaymentReference: paymentReference,
		AmountPaid:       amountPaid,
		PaidDate:         paidDate,
	}
	event.Payload["owner_id"] = ownerID.String()
	event.Payload["payment_id"] = paymentID.String()
	event.Payload["amount_paid"] = amountPaid
	return event
}

// ========== Payment Wave Events ==========

// PaymentWaveScheduledEvent is fired when a payment wave is scheduled
type PaymentWaveScheduledEvent struct {
	domain.BaseDomainEvent
	WaveNumber  int          `json:"wave_number"`
	Month       int          `json:"month"`
	Year        int          `json:"year"`
	PaymentDate time.Time    `json:"payment_date"`
	TotalOwners int          `json:"total_owners"`
	TotalAmount domain.Money `json:"total_amount"`
	ScheduledBy domain.ID    `json:"scheduled_by"`
}

func NewPaymentWaveScheduledEvent(
	waveNumber, month, year, totalOwners int,
	paymentDate time.Time,
	totalAmount domain.Money,
	tenantID, scheduledBy domain.ID,
) PaymentWaveScheduledEvent {
	event := PaymentWaveScheduledEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(PaymentWaveScheduledEventType, domain.NewID(), "payment_wave", scheduledBy, tenantID),
		WaveNumber:      waveNumber,
		Month:           month,
		Year:            year,
		PaymentDate:     paymentDate,
		TotalOwners:     totalOwners,
		TotalAmount:     totalAmount,
		ScheduledBy:     scheduledBy,
	}
	event.Payload["wave_number"] = waveNumber
	event.Payload["payment_date"] = paymentDate.Format("2006-01-02")
	event.Payload["total_owners"] = totalOwners
	event.Payload["total_amount"] = totalAmount
	return event
}

// PaymentWaveProcessedEvent is fired when a payment wave is processed
type PaymentWaveProcessedEvent struct {
	domain.BaseDomainEvent
	WaveNumber        int          `json:"wave_number"`
	Month             int          `json:"month"`
	Year              int          `json:"year"`
	PaymentDate       time.Time    `json:"payment_date"`
	TotalOwners       int          `json:"total_owners"`
	SuccessfulPayouts int          `json:"successful_payouts"`
	FailedPayouts     int          `json:"failed_payouts"`
	TotalAmount       domain.Money `json:"total_amount"`
	ProcessedBy       domain.ID    `json:"processed_by"`
	ProcessedAt       time.Time    `json:"processed_at"`
}

func NewPaymentWaveProcessedEvent(
	waveNumber, month, year, totalOwners, successfulPayouts, failedPayouts int,
	paymentDate, processedAt time.Time,
	totalAmount domain.Money,
	tenantID, processedBy domain.ID,
) PaymentWaveProcessedEvent {
	event := PaymentWaveProcessedEvent{
		BaseDomainEvent:   domain.NewBaseDomainEvent(PaymentWaveProcessedEventType, domain.NewID(), "payment_wave", processedBy, tenantID),
		WaveNumber:        waveNumber,
		Month:             month,
		Year:              year,
		PaymentDate:       paymentDate,
		TotalOwners:       totalOwners,
		SuccessfulPayouts: successfulPayouts,
		FailedPayouts:     failedPayouts,
		TotalAmount:       totalAmount,
		ProcessedBy:       processedBy,
		ProcessedAt:       processedAt,
	}
	event.Payload["wave_number"] = waveNumber
	event.Payload["successful_payouts"] = successfulPayouts
	event.Payload["failed_payouts"] = failedPayouts
	event.Payload["success_rate"] = float64(successfulPayouts) / float64(totalOwners) * 100
	return event
}

// ========== Financial Entry Events ==========

// RentalIncomeRecordedEvent is fired when rental income is recorded
type RentalIncomeRecordedEvent struct {
	domain.BaseDomainEvent
	IncomeID         domain.ID    `json:"income_id"`
	StatementID      domain.ID    `json:"statement_id"`
	OwnerID          domain.ID    `json:"owner_id"`
	PropertyID       domain.ID    `json:"property_id"`
	RentAmount       domain.Money `json:"rent_amount"`
	CommissionAmount domain.Money `json:"commission_amount"`
	CommissionRate   float64      `json:"commission_rate"`
	PaymentReference string       `json:"payment_reference,omitempty"`
	RecordedAt       time.Time    `json:"recorded_at"`
}

func NewRentalIncomeRecordedEvent(
	incomeID, statementID, ownerID, propertyID, tenantID, userID domain.ID,
	rentAmount, commissionAmount domain.Money,
	commissionRate float64,
	paymentReference string,
) RentalIncomeRecordedEvent {
	event := RentalIncomeRecordedEvent{
		BaseDomainEvent:  domain.NewBaseDomainEvent(RentalIncomeRecordedEventType, incomeID, "rental_income", userID, tenantID),
		IncomeID:         incomeID,
		StatementID:      statementID,
		OwnerID:          ownerID,
		PropertyID:       propertyID,
		RentAmount:       rentAmount,
		CommissionAmount: commissionAmount,
		CommissionRate:   commissionRate,
		PaymentReference: paymentReference,
		RecordedAt:       time.Now().UTC(),
	}
	event.Payload["statement_id"] = statementID.String()
	event.Payload["property_id"] = propertyID.String()
	event.Payload["rent_amount"] = rentAmount
	return event
}

// ExpenseRecordedEvent is fired when an expense is recorded
type ExpenseRecordedEvent struct {
	domain.BaseDomainEvent
	ExpenseID        domain.ID        `json:"expense_id"`
	StatementID      domain.ID        `json:"statement_id"`
	OwnerID          domain.ID        `json:"owner_id"`
	PropertyID       *domain.ID       `json:"property_id,omitempty"`
	ExpenseType      OwnerExpenseType `json:"expense_type"`
	Amount           domain.Money     `json:"amount"`
	Description      string           `json:"description"`
	RequiresApproval bool             `json:"requires_approval"`
	RecordedAt       time.Time        `json:"recorded_at"`
}

func NewExpenseRecordedEvent(
	expenseID, statementID, ownerID, tenantID, userID domain.ID,
	propertyID *domain.ID,
	expenseType OwnerExpenseType,
	amount domain.Money,
	description string,
	requiresApproval bool,
) ExpenseRecordedEvent {
	event := ExpenseRecordedEvent{
		BaseDomainEvent:  domain.NewBaseDomainEvent(ExpenseRecordedEventType, expenseID, "owner_expense", userID, tenantID),
		ExpenseID:        expenseID,
		StatementID:      statementID,
		OwnerID:          ownerID,
		PropertyID:       propertyID,
		ExpenseType:      expenseType,
		Amount:           amount,
		Description:      description,
		RequiresApproval: requiresApproval,
		RecordedAt:       time.Now().UTC(),
	}
	event.Payload["statement_id"] = statementID.String()
	event.Payload["expense_type"] = string(expenseType)
	event.Payload["amount"] = amount
	return event
}

// ExpenseApprovedEvent is fired when an expense is approved
type ExpenseApprovedEvent struct {
	domain.BaseDomainEvent
	ExpenseID   domain.ID    `json:"expense_id"`
	StatementID domain.ID    `json:"statement_id"`
	OwnerID     domain.ID    `json:"owner_id"`
	Amount      domain.Money `json:"amount"`
	ApprovedBy  domain.ID    `json:"approved_by"`
	ApprovedAt  time.Time    `json:"approved_at"`
}

func NewExpenseApprovedEvent(
	expenseID, statementID, ownerID, tenantID, approvedBy domain.ID,
	amount domain.Money,
) ExpenseApprovedEvent {
	event := ExpenseApprovedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(ExpenseApprovedEventType, expenseID, "owner_expense", approvedBy, tenantID),
		ExpenseID:       expenseID,
		StatementID:     statementID,
		OwnerID:         ownerID,
		Amount:          amount,
		ApprovedBy:      approvedBy,
		ApprovedAt:      time.Now().UTC(),
	}
	event.Payload["statement_id"] = statementID.String()
	event.Payload["approved_by"] = approvedBy.String()
	return event
}

// AdjustmentRecordedEvent is fired when an adjustment is recorded
type AdjustmentRecordedEvent struct {
	domain.BaseDomainEvent
	AdjustmentID   domain.ID           `json:"adjustment_id"`
	StatementID    domain.ID           `json:"statement_id"`
	OwnerID        domain.ID           `json:"owner_id"`
	AdjustmentType OwnerAdjustmentType `json:"adjustment_type"`
	Amount         domain.Money        `json:"amount"`
	IsCredit       bool                `json:"is_credit"`
	Description    string              `json:"description"`
	Reason         string              `json:"reason"`
	RecordedAt     time.Time           `json:"recorded_at"`
}

func NewAdjustmentRecordedEvent(
	adjustmentID, statementID, ownerID, tenantID, userID domain.ID,
	adjustmentType OwnerAdjustmentType,
	amount domain.Money,
	isCredit bool,
	description, reason string,
) AdjustmentRecordedEvent {
	event := AdjustmentRecordedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(AdjustmentRecordedEventType, adjustmentID, "owner_adjustment", userID, tenantID),
		AdjustmentID:    adjustmentID,
		StatementID:     statementID,
		OwnerID:         ownerID,
		AdjustmentType:  adjustmentType,
		Amount:          amount,
		IsCredit:        isCredit,
		Description:     description,
		Reason:          reason,
		RecordedAt:      time.Now().UTC(),
	}
	event.Payload["statement_id"] = statementID.String()
	event.Payload["adjustment_type"] = string(adjustmentType)
	event.Payload["amount"] = amount
	event.Payload["is_credit"] = isCredit
	return event
}

// ========== Balance Events ==========

// OwnerBalanceUpdatedEvent is fired when an owner's balance is updated
type OwnerBalanceUpdatedEvent struct {
	domain.BaseDomainEvent
	OwnerID         domain.ID `json:"owner_id"`
	PreviousBalance float64   `json:"previous_balance"`
	NewBalance      float64   `json:"new_balance"`
	BalanceChange   float64   `json:"balance_change"`
	Reason          string    `json:"reason"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func NewOwnerBalanceUpdatedEvent(
	ownerID, tenantID, userID domain.ID,
	previousBalance, newBalance float64,
	reason string,
) OwnerBalanceUpdatedEvent {
	event := OwnerBalanceUpdatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(OwnerBalanceUpdatedEventType, ownerID, "owner", userID, tenantID),
		OwnerID:         ownerID,
		PreviousBalance: previousBalance,
		NewBalance:      newBalance,
		BalanceChange:   newBalance - previousBalance,
		Reason:          reason,
		UpdatedAt:       time.Now().UTC(),
	}
	event.Payload["balance_change"] = event.BalanceChange
	event.Payload["reason"] = reason
	return event
}
