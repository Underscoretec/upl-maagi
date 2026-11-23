package shared

import (
	"maagi/internal/shared/domain"
	propertyv1 "maagi/internal/grpc/generated/proto/property/v1"
	listingv1 "maagi/internal/grpc/generated/proto/listing/v1"
)

// ConvertMoneyToProto converts domain Money to proto Money
func ConvertMoneyToProto(money domain.Money) *propertyv1.Money {
	return &propertyv1.Money{
		Amount:   money.Amount,
		Currency: money.Currency,
	}
}

// ConvertNullableMoneyToProto converts nullable domain Money to proto Money
func ConvertNullableMoneyToProto(money *domain.Money) *propertyv1.Money {
	if money == nil {
		return nil
	}
	return ConvertMoneyToProto(*money)
}

// ConvertNullableMoneyFromProto converts nullable proto Money to domain Money pointer
func ConvertNullableMoneyFromProto(money *propertyv1.Money) *domain.Money {
	if money == nil {
		return nil
	}
	result := ConvertMoneyFromProto(money)
	return &result
}

// ConvertMoneyFromProto converts proto Money to domain Money
func ConvertMoneyFromProto(protoMoney *propertyv1.Money) domain.Money {
	return domain.Money{
		Amount:   protoMoney.Amount,
		Currency: protoMoney.Currency,
	}
}

// ConvertListingMoneyToProto converts domain Money to listing proto Money
func ConvertListingMoneyToProto(money domain.Money) *listingv1.Money {
	return &listingv1.Money{
		Amount:   money.Amount,
		Currency: money.Currency,
	}
}

// ConvertListingMoneyFromProto converts listing proto Money to domain Money
func ConvertListingMoneyFromProto(protoMoney *listingv1.Money) domain.Money {
	return domain.Money{
		Amount:   protoMoney.Amount,
		Currency: protoMoney.Currency,
	}
}