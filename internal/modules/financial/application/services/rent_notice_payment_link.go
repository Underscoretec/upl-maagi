package services

import (
	"context"
	"errors"

	"maagi/internal/modules/financial/domain"
	sharedDomain "maagi/internal/shared/domain"
)

// rent_notice_payment_link.go — when a rent notice is issued for a new period
// invoice, send the renter a payment link with it (agency setting, on by
// default; see PaymentLinkService.IssueForRentNotice). Imported invoices never
// get one: the caller only calls this for go-forward invoices.

// LeaseGraceDaysReader resolves a lease's effective grace period in days (the
// lease's payment profile, through the platform → country → agency → lease
// ladder).
type LeaseGraceDaysReader interface {
	GraceDays(ctx context.Context, tenantID, leaseID sharedDomain.ID) int
}

// RentNoticePaymentLinks sends a payment link with a newly issued rent notice.
type RentNoticePaymentLinks struct {
	invoices   domain.InvoiceRepository
	statements domain.RenterStatementRepository
	grace      LeaseGraceDaysReader
	links      *PaymentLinkService
}

// NewRentNoticePaymentLinks wires the sender. grace may be nil (no grace days).
func NewRentNoticePaymentLinks(invoices domain.InvoiceRepository, statements domain.RenterStatementRepository,
	grace LeaseGraceDaysReader, links *PaymentLinkService) *RentNoticePaymentLinks {
	return &RentNoticePaymentLinks{invoices: invoices, statements: statements, grace: grace, links: links}
}

// SendForInvoice sends the link for the rent notice of the invoice's period.
// Returns ErrRentNoticeLinkSkipped when nothing is sent (no notice, nothing due,
// turned off, grace period over, already sent); the caller logs it.
func (r *RentNoticePaymentLinks) SendForInvoice(ctx context.Context, tenantID, invoiceID sharedDomain.ID) (*IssuedPaymentLink, error) {
	invoice, err := r.invoices.GetByID(ctx, invoiceID)
	if err != nil || invoice == nil || invoice.TenantID != tenantID {
		return nil, ErrRentNoticeLinkSkipped{Reason: "invoice not found"}
	}
	leaseID := invoice.LeaseID
	if leaseID == nil || leaseID.IsEmpty() {
		leaseID = invoice.ContractID
	}
	if leaseID == nil || leaseID.IsEmpty() || invoice.PeriodStart == nil {
		return nil, ErrRentNoticeLinkSkipped{Reason: "not a lease period invoice"}
	}
	statement, err := r.statements.FindByLeasePeriod(ctx, *leaseID, tenantID, *invoice.PeriodStart)
	if err != nil {
		return nil, err
	}
	if statement == nil {
		return nil, ErrRentNoticeLinkSkipped{Reason: "no rent notice for this period"}
	}
	grace := 0
	if r.grace != nil {
		grace = r.grace.GraceDays(ctx, tenantID, *leaseID)
	}
	return r.links.IssueForRentNotice(ctx, tenantID, *leaseID, RentNoticeLinkInfo{
		StatementID:     statement.ID,
		StatementNumber: statement.StatementNumber,
		PeriodStart:     statement.PeriodStart,
		AmountDue:       statement.TotalDue.Amount,
		Currency:        statement.TotalDue.Currency,
		DueDate:         invoice.DueDate,
		GraceDays:       grace,
	})
}

// IsRentNoticeLinkSkipped reports whether err only means "nothing to send".
func IsRentNoticeLinkSkipped(err error) bool {
	var skipped ErrRentNoticeLinkSkipped
	return errors.As(err, &skipped)
}
