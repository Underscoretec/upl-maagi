package domain

import (
	"context"
	"strings"
	"time"

	sharedDomain "maagi/internal/shared/domain"
)

// DisbursementPayment is one payment that settles part or all of a
// Disbursement. A payout works out what the payee is due; paying it can take
// several payments, each with its own channel (a payment-method code from the
// agency's catalog), recipient, date and reference, and each posting its own
// ledger transaction. Payments are append-only: a payment that went out is
// never edited.
type DisbursementPayment struct {
	ID             sharedDomain.ID    `json:"id"`
	TenantID       sharedDomain.ID    `json:"tenant_id"`
	DisbursementID sharedDomain.ID    `json:"disbursement_id"`
	Amount         sharedDomain.Money `json:"amount"`
	Channel        string             `json:"channel"`
	ChannelDetail  string             `json:"channel_detail,omitempty"`
	RecipientType  PaymentRecipient   `json:"recipient_type"`
	RecipientName  string             `json:"recipient_name,omitempty"`
	PaidAt         time.Time          `json:"paid_at"`
	Reference      string             `json:"reference,omitempty"`
	DocumentID     *sharedDomain.ID   `json:"document_id,omitempty"`
	TransactionID  *sharedDomain.ID   `json:"transaction_id,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
	CreatedBy      sharedDomain.ID    `json:"created_by"`
}

// PaymentRecipient says who received a disbursement payment.
type PaymentRecipient string

const (
	PaymentRecipientOwner      PaymentRecipient = "owner"
	PaymentRecipientThirdParty PaymentRecipient = "third_party" // on the payee's instruction
	PaymentRecipientVendor     PaymentRecipient = "vendor"
	PaymentRecipientRenter     PaymentRecipient = "renter"
	PaymentRecipientOther      PaymentRecipient = "other"
)

// IsValid reports whether r is a known recipient.
func (r PaymentRecipient) IsValid() bool {
	switch r {
	case PaymentRecipientOwner, PaymentRecipientThirdParty, PaymentRecipientVendor,
		PaymentRecipientRenter, PaymentRecipientOther:
		return true
	}
	return false
}

// DefaultPaymentRecipient is who receives a payment when none is given: the payee.
func DefaultPaymentRecipient(p PayeeType) PaymentRecipient {
	switch p {
	case PayeeTypeOwner:
		return PaymentRecipientOwner
	case PayeeTypeVendor:
		return PaymentRecipientVendor
	case PayeeTypeRenter:
		return PaymentRecipientRenter
	}
	return PaymentRecipientOther
}

// PaymentInput carries what an operator records for one payment.
type PaymentInput struct {
	Amount        sharedDomain.Money
	Channel       string
	ChannelDetail string
	RecipientType PaymentRecipient
	RecipientName string
	PaidAt        time.Time
	Reference     string
	DocumentID    *sharedDomain.ID
}

// payableStatuses are the states in which a disbursement can receive payments:
// signed (pending_signature) and not yet fully paid.
func (d *Disbursement) acceptsPayments() bool {
	return d.Status == DisbursementStatusPendingSignature
}

// NewPayment validates a payment against what is still owed on the
// disbursement and returns it. paidSoFar is the sum of the payments already
// recorded. When the payment completes the disbursement, the disbursement is
// marked deposited (with this payment's date and reference); callers persist
// both. The ledger transaction is posted by the caller, one per payment.
func (d *Disbursement) NewPayment(in PaymentInput, paidSoFar int64, by sharedDomain.ID) (*DisbursementPayment, error) {
	if !d.acceptsPayments() {
		return nil, sharedDomain.NewDomainError("disbursement_not_payable",
			"payments can only be recorded on a signed disbursement that is not fully paid")
	}
	if in.Amount.Amount <= 0 {
		return nil, sharedDomain.NewDomainError("invalid_payment_amount", "payment amount must be greater than zero")
	}
	if in.Amount.Currency != d.Amount.Currency {
		return nil, sharedDomain.NewDomainError("payment_currency_mismatch", "payment currency must match the disbursement")
	}
	if paidSoFar+in.Amount.Amount > d.Amount.Amount {
		return nil, sharedDomain.NewDomainError("payment_exceeds_remaining", "payment is more than what is still owed")
	}
	channel := strings.TrimSpace(in.Channel)
	if channel == "" {
		return nil, sharedDomain.NewDomainError("payment_channel_required", "payment channel is required")
	}
	recipient := in.RecipientType
	if recipient == "" {
		recipient = DefaultPaymentRecipient(d.PayeeType)
	}
	if !recipient.IsValid() {
		return nil, sharedDomain.NewDomainError("invalid_recipient_type", "payment recipient type is not valid")
	}
	paidAt := in.PaidAt.UTC()
	if paidAt.IsZero() {
		paidAt = time.Now().UTC()
	}

	p := &DisbursementPayment{
		ID:             sharedDomain.NewID(),
		TenantID:       d.TenantID,
		DisbursementID: d.ID,
		Amount:         in.Amount,
		Channel:        channel,
		ChannelDetail:  strings.TrimSpace(in.ChannelDetail),
		RecipientType:  recipient,
		RecipientName:  strings.TrimSpace(in.RecipientName),
		PaidAt:         paidAt,
		Reference:      strings.TrimSpace(in.Reference),
		DocumentID:     in.DocumentID,
		CreatedAt:      time.Now().UTC(),
		CreatedBy:      by,
	}

	if paidSoFar+in.Amount.Amount == d.Amount.Amount {
		if err := d.MarkDeposited(paidAt, in.DocumentID, p.Reference, by); err != nil {
			return nil, err
		}
	}
	return p, nil
}

// FullPayment builds the single payment of a disbursement paid in one go: a
// deposit through mark_deposited, or an imported payout that was already
// settled (see NewImportedDisbursement). Full amount, by the disbursement's
// method, on the deposit date, linked to its ledger transaction.
func (d *Disbursement) FullPayment(by sharedDomain.ID) *DisbursementPayment {
	paidAt := d.CreatedAt
	if d.DepositedAt != nil {
		paidAt = *d.DepositedAt
	}
	reference := d.DepositReference
	if reference == "" {
		reference = d.Reference
	}
	return &DisbursementPayment{
		ID:             sharedDomain.NewID(),
		TenantID:       d.TenantID,
		DisbursementID: d.ID,
		Amount:         d.Amount,
		Channel:        string(d.Method),
		RecipientType:  DefaultPaymentRecipient(d.PayeeType),
		PaidAt:         paidAt,
		Reference:      reference,
		DocumentID:     d.DepositDocumentID,
		TransactionID:  d.LedgerTransactionID,
		CreatedAt:      paidAt,
		CreatedBy:      by,
	}
}

// SumPayments adds up payment amounts in minor units.
func SumPayments(ps []*DisbursementPayment) int64 {
	var total int64
	for _, p := range ps {
		total += p.Amount.Amount
	}
	return total
}

// DisbursementPaymentRepository persists disbursement payments. Create and
// ListByDisbursement enlist in the ambient unit-of-work transaction when the
// context carries one, so a payment, its ledger transaction and the
// disbursement update commit together.
type DisbursementPaymentRepository interface {
	Create(ctx context.Context, p *DisbursementPayment) error
	ListByDisbursement(ctx context.Context, disbursementID, tenantID sharedDomain.ID) ([]*DisbursementPayment, error)
}
