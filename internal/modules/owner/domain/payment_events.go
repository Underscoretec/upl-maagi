package domain

import (
	"time"

	"maagi/internal/shared/domain"
)

// Owner Payment Events
const (
	PaymentBatchCreatedEventType   = "owner.payment.batch_created"
	PaymentBatchProcessedEventType = "owner.payment.batch_processed"
	PaymentBatchCompletedEventType = "owner.payment.batch_completed"
	TransferOrderCreatedEventType  = "owner.payment.transfer_created"
	TransferOrderApprovedEventType = "owner.payment.transfer_approved"
	TransferOrderExecutedEventType = "owner.payment.transfer_executed"
	CommissionCalculatedEventType  = "owner.payment.commission_calculated"
	StatementGeneratedEventType    = "owner.payment.statement_generated"
	BankAccountVerifiedEventType   = "owner.payment.bank_verified"
)

// PaymentBatchCreatedEvent is fired when a new payment batch is created
type PaymentBatchCreatedEvent struct {
	domain.BaseDomainEvent
	BatchID       domain.ID           `json:"batch_id"`
	ScheduleType  PaymentScheduleType `json:"schedule_type"`
	BatchDate     string              `json:"batch_date"`
	TotalAmount   domain.Money        `json:"total_amount"`
	OwnerCount    int                 `json:"owner_count"`
	PropertyCount int                 `json:"property_count"`
	RequestedBy   domain.ID           `json:"requested_by"`
}

func NewPaymentBatchCreatedEvent(batchID, tenantID, userID domain.ID, scheduleType PaymentScheduleType, totalAmount domain.Money, ownerCount, propertyCount int, batchDate string) PaymentBatchCreatedEvent {
	event := PaymentBatchCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(PaymentBatchCreatedEventType, batchID, "payment_batch", userID, tenantID),
		BatchID:         batchID,
		ScheduleType:    scheduleType,
		BatchDate:       batchDate,
		TotalAmount:     totalAmount,
		OwnerCount:      ownerCount,
		PropertyCount:   propertyCount,
		RequestedBy:     userID,
	}
	event.Payload["schedule_type"] = string(scheduleType)
	event.Payload["total_amount"] = totalAmount
	event.Payload["owner_count"] = ownerCount
	event.Payload["property_count"] = propertyCount
	return event
}

// PaymentBatchProcessedEvent is fired when a payment batch is processed
type PaymentBatchProcessedEvent struct {
	domain.BaseDomainEvent
	BatchID            domain.ID `json:"batch_id"`
	SuccessfulPayments int       `json:"successful_payments"`
	FailedPayments     int       `json:"failed_payments"`
	TotalProcessed     int       `json:"total_processed"`
	ProcessingDuration int64     `json:"processing_duration_ms"`
}

func NewPaymentBatchProcessedEvent(batchID, tenantID, userID domain.ID, successful, failed, total int, duration int64) PaymentBatchProcessedEvent {
	event := PaymentBatchProcessedEvent{
		BaseDomainEvent:    domain.NewBaseDomainEvent(PaymentBatchProcessedEventType, batchID, "payment_batch", userID, tenantID),
		BatchID:            batchID,
		SuccessfulPayments: successful,
		FailedPayments:     failed,
		TotalProcessed:     total,
		ProcessingDuration: duration,
	}
	event.Payload["success_rate"] = float64(successful) / float64(total) * 100
	event.Payload["processing_duration_ms"] = duration
	return event
}

// CommissionCalculatedEvent is fired when commission is calculated
type CommissionCalculatedEvent struct {
	domain.BaseDomainEvent
	PropertyID       domain.ID      `json:"property_id"`
	OwnerID          domain.ID      `json:"owner_id"`
	RentAmount       domain.Money   `json:"rent_amount"`
	CommissionAmount domain.Money   `json:"commission_amount"`
	CommissionRate   float64        `json:"commission_rate"`
	CommissionType   CommissionType `json:"commission_type"`
	CalculationDate  string         `json:"calculation_date"`
}

func NewCommissionCalculatedEvent(propertyID, ownerID, tenantID, userID domain.ID, rentAmount, commissionAmount domain.Money, rate float64, commissionType CommissionType) CommissionCalculatedEvent {
	event := CommissionCalculatedEvent{
		BaseDomainEvent:  domain.NewBaseDomainEvent(CommissionCalculatedEventType, ownerID, "owner", userID, tenantID),
		PropertyID:       propertyID,
		OwnerID:          ownerID,
		RentAmount:       rentAmount,
		CommissionAmount: commissionAmount,
		CommissionRate:   rate,
		CommissionType:   commissionType,
		CalculationDate:  time.Now().UTC().Format("2006-01-02"),
	}
	event.Payload["property_id"] = propertyID.String()
	event.Payload["rent_amount"] = rentAmount
	event.Payload["commission_amount"] = commissionAmount
	return event
}

// TransferOrderCreatedEvent is fired when a transfer order is created
type TransferOrderCreatedEvent struct {
	domain.BaseDomainEvent
	TransferOrderID domain.ID    `json:"transfer_order_id"`
	BatchID         domain.ID    `json:"batch_id"`
	BankAccountID   domain.ID    `json:"bank_account_id"`
	TransferAmount  domain.Money `json:"transfer_amount"`
	TransferDate    string       `json:"transfer_date"`
	Status          string       `json:"status"`
}

func NewTransferOrderCreatedEvent(transferID, batchID, bankAccountID, tenantID, userID domain.ID, amount domain.Money, transferDate string) TransferOrderCreatedEvent {
	event := TransferOrderCreatedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(TransferOrderCreatedEventType, transferID, "transfer_order", userID, tenantID),
		TransferOrderID: transferID,
		BatchID:         batchID,
		BankAccountID:   bankAccountID,
		TransferAmount:  amount,
		TransferDate:    transferDate,
		Status:          "PENDING_APPROVAL",
	}
	event.Payload["batch_id"] = batchID.String()
	event.Payload["transfer_amount"] = amount
	event.Payload["transfer_date"] = transferDate
	return event
}

// StatementGeneratedEvent is fired when an owner statement is generated
type StatementGeneratedEvent struct {
	domain.BaseDomainEvent
	StatementID     domain.ID       `json:"statement_id"`
	OwnerID         domain.ID       `json:"owner_id"`
	StatementNumber string          `json:"statement_number"`
	Period          StatementPeriod `json:"period"`
	TotalAmount     domain.Money    `json:"total_amount"`
	DocumentPath    string          `json:"document_path"`
}

func NewStatementGeneratedEvent(statementID, ownerID, tenantID, userID domain.ID, statementNumber string, period StatementPeriod, totalAmount domain.Money, docPath string) StatementGeneratedEvent {
	event := StatementGeneratedEvent{
		BaseDomainEvent: domain.NewBaseDomainEvent(StatementGeneratedEventType, statementID, "owner_statement", userID, tenantID),
		StatementID:     statementID,
		OwnerID:         ownerID,
		StatementNumber: statementNumber,
		Period:          period,
		TotalAmount:     totalAmount,
		DocumentPath:    docPath,
	}
	event.Payload["owner_id"] = ownerID.String()
	event.Payload["statement_number"] = statementNumber
	event.Payload["total_amount"] = totalAmount
	return event
}

// BankAccountVerifiedEvent is fired when a bank account is verified
type BankAccountVerifiedEvent struct {
	domain.BaseDomainEvent
	BankAccountID      domain.ID `json:"bank_account_id"`
	OwnerID            domain.ID `json:"owner_id"`
	AccountNumber      string    `json:"account_number"`
	BankCode           string    `json:"bank_code"`
	VerificationMethod string    `json:"verification_method"`
}

func NewBankAccountVerifiedEvent(accountID, ownerID, tenantID, userID domain.ID, accountNumber, bankCode, method string) BankAccountVerifiedEvent {
	event := BankAccountVerifiedEvent{
		BaseDomainEvent:    domain.NewBaseDomainEvent(BankAccountVerifiedEventType, accountID, "bank_account", userID, tenantID),
		BankAccountID:      accountID,
		OwnerID:            ownerID,
		AccountNumber:      accountNumber,
		BankCode:           bankCode,
		VerificationMethod: method,
	}
	event.Payload["owner_id"] = ownerID.String()
	event.Payload["account_number"] = accountNumber
	event.Payload["verification_method"] = method
	return event
}
