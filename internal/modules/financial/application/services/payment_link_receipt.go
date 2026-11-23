package services

import (
	"context"
	"errors"
	"time"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// payment_link_receipt.go — when a payment made through a link completes, the
// renter gets the receipt on the channel the link was sent on: by email with
// the PDF attached, by SMS / WhatsApp as a short confirmation with the receipt
// number (the PDF stays downloadable from the link page and the portal).

// PaymentReceiptMessage is one receipt to deliver.
type PaymentReceiptMessage struct {
	TenantID      sharedDomain.ID
	AgencyName    string
	Contact       LeaseRenterContact
	ReceiptNumber string
	Amount        int64 // minor units
	Currency      string
	PaidAt        time.Time
	// PDF is the receipt document, when it could be loaded (email only).
	PDF []byte
}

// PaymentReceiptNotifier is implemented by the delivery channels that can send
// a receipt (all of them today).
type PaymentReceiptNotifier interface {
	Channel() string
	SendReceipt(ctx context.Context, msg PaymentReceiptMessage) error
}

// PaymentReceiptInfo is the receipt being delivered.
type PaymentReceiptInfo struct {
	PaymentID     sharedDomain.ID
	ReceiptNumber string
	Amount        int64
	Currency      string
	PaidAt        time.Time
}

// ErrReceiptNotDelivered reports why no receipt went out; logged, not a failure.
var ErrReceiptNotDelivered = errors.New("receipt not delivered")

// SendReceipt delivers the receipt of a payment made through a link, on the
// link's channel first, then the agency's other channels the renter can be
// reached on. loadPDF is called at most once, for email. Returns the channel
// used, or ErrReceiptNotDelivered (with a reason) when the payment was not made
// through a link or no channel works.
func (s *PaymentLinkService) SendReceipt(ctx context.Context, tenantID sharedDomain.ID, receipt PaymentReceiptInfo,
	loadPDF func(ctx context.Context) ([]byte, error)) (string, error) {
	link, err := s.links.FindByPayment(ctx, tenantID, receipt.PaymentID)
	if errors.Is(err, domain.ErrPaymentLinkNotFound) {
		return "", errors.Join(ErrReceiptNotDelivered, errors.New("not paid through a payment link"))
	}
	if err != nil {
		return "", err
	}
	contact, err := s.leaseContact(ctx, tenantID, link.LeaseID)
	if err != nil {
		return "", err
	}
	name := ""
	if s.agencyName != nil {
		name = s.agencyName(ctx, tenantID)
	}
	msg := PaymentReceiptMessage{
		TenantID: tenantID, AgencyName: name, Contact: *contact, ReceiptNumber: receipt.ReceiptNumber,
		Amount: receipt.Amount, Currency: receipt.Currency, PaidAt: receipt.PaidAt,
	}

	order := channelOrder(s.Policy(ctx, tenantID).Channel)
	if link.Channel != "" && link.Channel != "none" {
		order = channelOrder(link.Channel)
	}
	pdfLoaded := false
	lastErr := errors.Join(ErrReceiptNotDelivered, errors.New("the renter cannot be reached"))
	for _, ch := range order {
		n, ok := s.notifiers[ch].(PaymentReceiptNotifier)
		if !ok || !reachable(ch, *contact) {
			continue
		}
		if ch == "email" && !pdfLoaded && loadPDF != nil {
			pdfLoaded = true
			if pdf, perr := loadPDF(ctx); perr == nil {
				msg.PDF = pdf
			}
		}
		if err := n.SendReceipt(ctx, msg); err != nil {
			lastErr = err
			continue
		}
		return ch, nil
	}
	return "", lastErr
}
