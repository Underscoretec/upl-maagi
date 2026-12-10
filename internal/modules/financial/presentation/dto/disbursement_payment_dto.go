package dto

import (
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// RecordDisbursementPaymentRequest is the body of POST /disbursements/:id/payments.
// channel is a payment-method code from the agency's payment methods.
type RecordDisbursementPaymentRequest struct {
	Amount        MoneyDTO `json:"amount" binding:"required"`
	Channel       string   `json:"channel" binding:"required"`
	ChannelDetail string   `json:"channel_detail,omitempty"`
	RecipientType string   `json:"recipient_type,omitempty"` // owner | third_party | vendor | renter | other; default: the payee
	RecipientName string   `json:"recipient_name,omitempty"`
	PaidAt        string   `json:"paid_at,omitempty"` // RFC3339 or YYYY-MM-DD; default: now
	Reference     string   `json:"reference,omitempty"`
	DocumentID    *string  `json:"document_id,omitempty"`
}

// DisbursementPaymentResponse is one payment of a payout.
type DisbursementPaymentResponse struct {
	ID             string           `json:"id"`
	DisbursementID string           `json:"disbursement_id"`
	Amount         MoneyResponseDTO `json:"amount"`
	Channel        string           `json:"channel"`
	ChannelDetail  string           `json:"channel_detail,omitempty"`
	RecipientType  string           `json:"recipient_type"`
	RecipientName  string           `json:"recipient_name,omitempty"`
	PaidAt         string           `json:"paid_at"`
	Reference      string           `json:"reference,omitempty"`
	DocumentID     *string          `json:"document_id,omitempty"`
	TransactionID  *string          `json:"transaction_id,omitempty"`
	CreatedAt      string           `json:"created_at"`
}

// DisbursementPaymentsResponse lists a payout's payments with what is still owed.
type DisbursementPaymentsResponse struct {
	Payments  []DisbursementPaymentResponse `json:"payments"`
	Paid      MoneyResponseDTO              `json:"paid"`
	Remaining MoneyResponseDTO              `json:"remaining"`
}

// RecordDisbursementPaymentResponse returns the payment and the updated payout.
type RecordDisbursementPaymentResponse struct {
	Payment      DisbursementPaymentResponse `json:"payment"`
	Disbursement DisbursementResponse        `json:"disbursement"`
}

// DisbursementPaymentToResponse maps one payment.
func DisbursementPaymentToResponse(p *domain.DisbursementPayment) DisbursementPaymentResponse {
	r := DisbursementPaymentResponse{
		ID:             p.ID.String(),
		DisbursementID: p.DisbursementID.String(),
		Amount:         moneyToResponseDTO(p.Amount),
		Channel:        p.Channel,
		ChannelDetail:  p.ChannelDetail,
		RecipientType:  string(p.RecipientType),
		RecipientName:  p.RecipientName,
		PaidAt:         p.PaidAt.UTC().Format(time.RFC3339),
		Reference:      p.Reference,
		CreatedAt:      p.CreatedAt.UTC().Format(time.RFC3339),
	}
	if p.DocumentID != nil {
		s := p.DocumentID.String()
		r.DocumentID = &s
	}
	if p.TransactionID != nil {
		s := p.TransactionID.String()
		r.TransactionID = &s
	}
	return r
}

// DisbursementPaymentsToResponse maps a payout's payments with paid and remaining totals.
func DisbursementPaymentsToResponse(d *domain.Disbursement, ps []*domain.DisbursementPayment) DisbursementPaymentsResponse {
	out := make([]DisbursementPaymentResponse, 0, len(ps))
	for _, p := range ps {
		out = append(out, DisbursementPaymentToResponse(p))
	}
	paid := domain.SumPayments(ps)
	return DisbursementPaymentsResponse{
		Payments:  out,
		Paid:      moneyToResponseDTO(sharedDomain.NewMoneyFromMinorUnits(paid, d.Amount.Currency)),
		Remaining: moneyToResponseDTO(sharedDomain.NewMoneyFromMinorUnits(d.Amount.Amount-paid, d.Amount.Currency)),
	}
}
