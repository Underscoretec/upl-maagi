package server

import (
	commonpb "maagi/internal/grpc/generated/proto/common/v1"
	pb "maagi/internal/grpc/generated/proto/owner/v1"
	ownerDomain "maagi/internal/modules/owner/domain"
	"maagi/internal/shared/domain"
)

// convertMoneyToProto converts domain.Money to protobuf Money
func convertMoneyToProto(money domain.Money) *commonpb.Money {
	return &commonpb.Money{
		Amount:   money.Amount,
		Currency: money.Currency,
	}
}

// convertFloat64ToMoneyProto converts a float64 amount (in major units) to protobuf Money.
// Uses currency-aware conversion via NewMoney so that zero-decimal currencies like XOF
// (exponent=0) are not incorrectly multiplied by 100.
func convertFloat64ToMoneyProto(amount float64, currency string) *commonpb.Money {
	m, _ := domain.NewMoney(amount, currency)
	return &commonpb.Money{
		Amount:   m.Amount,
		Currency: m.Currency,
	}
}

// convertStatementTypeToProto converts domain statement type to protobuf
func convertStatementTypeToProto(stmtType ownerDomain.OwnerStatementType) pb.StatementType {
	switch stmtType {
	case ownerDomain.StatementTypeMonthly:
		return pb.StatementType_STATEMENT_TYPE_MONTHLY
	case ownerDomain.StatementTypeQuarterly:
		return pb.StatementType_STATEMENT_TYPE_QUARTERLY
	case ownerDomain.StatementTypeAnnual:
		return pb.StatementType_STATEMENT_TYPE_ANNUAL
	case ownerDomain.StatementTypeOnDemand:
		return pb.StatementType_STATEMENT_TYPE_ADHOC
	default:
		return pb.StatementType_STATEMENT_TYPE_UNSPECIFIED
	}
}

// convertProtoToStatementType converts protobuf statement type to domain
func convertProtoToStatementType(protoType pb.StatementType) ownerDomain.OwnerStatementType {
	switch protoType {
	case pb.StatementType_STATEMENT_TYPE_MONTHLY:
		return ownerDomain.StatementTypeMonthly
	case pb.StatementType_STATEMENT_TYPE_QUARTERLY:
		return ownerDomain.StatementTypeQuarterly
	case pb.StatementType_STATEMENT_TYPE_ANNUAL:
		return ownerDomain.StatementTypeAnnual
	case pb.StatementType_STATEMENT_TYPE_ADHOC:
		return ownerDomain.StatementTypeOnDemand
	default:
		return ownerDomain.StatementTypeMonthly // Default
	}
}

// convertStatementStatusToProto converts domain statement status to protobuf
func convertStatementStatusToProto(status ownerDomain.OwnerStatementStatus) pb.StatementStatus {
	switch status {
	case ownerDomain.StatementStatusDraft:
		return pb.StatementStatus_STATEMENT_STATUS_DRAFT
	case ownerDomain.StatementStatusIssued, ownerDomain.OwnerStatementStatusPendingReview, ownerDomain.OwnerStatementStatusReopened:
		return pb.StatementStatus_STATEMENT_STATUS_PENDING_APPROVAL
	case ownerDomain.OwnerStatementStatusFinalized:
		return pb.StatementStatus_STATEMENT_STATUS_APPROVED
	case ownerDomain.StatementStatusSent:
		return pb.StatementStatus_STATEMENT_STATUS_SENT
	case ownerDomain.StatementStatusViewed:
		return pb.StatementStatus_STATEMENT_STATUS_APPROVED
	case ownerDomain.StatementStatusPaid:
		return pb.StatementStatus_STATEMENT_STATUS_PAID
	case ownerDomain.StatementStatusDisputed:
		return pb.StatementStatus_STATEMENT_STATUS_PARTIALLY_PAID
	case ownerDomain.StatementStatusCancelled:
		return pb.StatementStatus_STATEMENT_STATUS_CANCELLED
	default:
		return pb.StatementStatus_STATEMENT_STATUS_UNSPECIFIED
	}
}

// convertProtoToPayoutMethod converts protobuf payout method to string
func convertProtoToPayoutMethod(protoMethod pb.PayoutMethod) string {
	switch protoMethod {
	case pb.PayoutMethod_PAYOUT_METHOD_BANK_TRANSFER:
		return "bank_transfer"
	case pb.PayoutMethod_PAYOUT_METHOD_CHECK:
		return "check"
	case pb.PayoutMethod_PAYOUT_METHOD_ACH:
		return "ach"
	case pb.PayoutMethod_PAYOUT_METHOD_WIRE:
		return "wire"
	case pb.PayoutMethod_PAYOUT_METHOD_PAYPAL:
		return "paypal"
	default:
		return "bank_transfer"
	}
}

// convertProtoToPayoutFrequency converts protobuf payout frequency to string
func convertProtoToPayoutFrequency(protoFreq pb.PayoutFrequency) string {
	switch protoFreq {
	case pb.PayoutFrequency_PAYOUT_FREQUENCY_WEEKLY:
		return "weekly"
	case pb.PayoutFrequency_PAYOUT_FREQUENCY_BIWEEKLY:
		return "biweekly"
	case pb.PayoutFrequency_PAYOUT_FREQUENCY_MONTHLY:
		return "monthly"
	case pb.PayoutFrequency_PAYOUT_FREQUENCY_QUARTERLY:
		return "quarterly"
	case pb.PayoutFrequency_PAYOUT_FREQUENCY_ANNUAL:
		return "annual"
	default:
		return "monthly"
	}
}

// convertPayoutScheduleToProto converts domain payout schedule to protobuf
func convertPayoutScheduleToProto(schedule interface{}) *pb.PayoutScheduleInfo {
	// Placeholder implementation - would need actual schedule type from domain
	return &pb.PayoutScheduleInfo{
		OwnerId:              &commonpb.ID{Value: ""},
		Frequency:            pb.PayoutFrequency_PAYOUT_FREQUENCY_MONTHLY,
		CutoffDay:            15,
		PaymentDay:           1,
		DefaultMethod:        pb.PayoutMethod_PAYOUT_METHOD_BANK_TRANSFER,
		AutoPayoutEnabled:    true,
		MinimumPayoutAmount:  &commonpb.Money{Amount: 100, Currency: "USD"},
		NextScheduledPayout:  nil,
		CreatedAt:            nil,
		UpdatedAt:            nil,
	}
}
